package api

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"holodex/internal/fieldsource"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/registry"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// Entity completeness (F55; v2 F65, ADR-099). The three completenessFor*
// functions below resolve and score a set of entities exactly as their detail
// handlers do — the one backend predicate the design handoff (§9/§1) requires.
// Two consumers remain on the live pass: the remediation queue (it needs each facet's
// actionable candidate, which is not stored) and the dirty-set drain (drainCompleteness),
// which fills entity_completeness_missing (ADR-099 D3) alongside resolved_values and
// entity_field_state. The list surfaces — the "Missing facet" chip and its counts, has:,
// the enriched sorts — read those caches in SQL instead. The score was retired (F90 P0-6).

// VideoCompleteness pairs one video with its computed completeness.
type VideoCompleteness struct {
	Video        model.Video           `json:"video"`
	Completeness resolver.Completeness `json:"completeness"`
	// Resolved is the same pass's field list, which the drain also indexes (F89 P0-6).
	Resolved []resolver.ResolvedField `json:"-"`
	// Fields is the drain's entity_field_state rows (F90); nil outside the drain.
	Fields []repo.FieldState `json:"-"`
}

// PersonCompleteness pairs one person with its computed completeness.
type PersonCompleteness struct {
	Person       model.Person          `json:"person"`
	Completeness resolver.Completeness `json:"completeness"`
	Fields       []repo.FieldState     `json:"-"` // F90, as VideoCompleteness.Fields
	// Values are the same pass's person index rows, which the drain writes (F87 P0-11).
	Values []repo.ResolvedValue `json:"-"`
}

// StudioCompleteness pairs one studio with its computed completeness.
type StudioCompleteness struct {
	Studio       model.Studio          `json:"studio"`
	Completeness resolver.Completeness `json:"completeness"`
	Fields       []repo.FieldState     `json:"-"` // F90, as VideoCompleteness.Fields
}

// injectSyntheticFacet appends a synthetic field/resolved-row pair for a scored facet
// that has no row from the normal resolve pipeline by construction — either because it
// is delivered as an image asset rather than a field value (person `photo`, studio
// `branding_image`) or because it lives in the identity spine rather than in the field
// model at all (`alternate_names`, F58/ADR-088 D7). Every registry.go doc comment for
// these says so explicitly. Named for the shape rather than for assets, since the
// asset-ness was always incidental to what this does. Mirrors
// Derive's computed-row shape (the pattern the D3 flightplan entry calls for
// branding_image specifically). present is stamped as a "manual:" winning source
// so classifyTier scores it at the curated tier: an asset is a binary present/
// absent state with no unapplied-candidate concept for the actionability signal
// to target, unlike a text field's provider/curated split — curated is the only
// tier that makes sense once the asset exists. Absent stays unrepresented in
// resolved (Complete's own missing-row convention), not a placeholder row.
func injectSyntheticFacet(fields []mapping.Field, resolved []resolver.ResolvedField, canonical, label string, present bool) ([]mapping.Field, []resolver.ResolvedField) {
	fields = append(fields, mapping.Field{Canonical: canonical, Label: label})
	if present {
		resolved = append(resolved, resolver.ResolvedField{
			Canonical:     canonical,
			Label:         label,
			WinningSource: fieldsource.Manual + ":" + canonical,
		})
	}
	return fields, resolved
}

// completenessForVideos resolves and scores every active video matching f —
// the drain's dirty ids (f.IDs) or the queue's whole library. Mirrors getMedia's
// resolve pipeline per video, batch-loading each input instead of the detail
// handler's per-entity queries. Critically,
// unlike applyBrowseTitles, it loads ExtraMetadataForVideos: studio/actors
// (both critical facets) resolve from file tags that live only in
// ExtraMetadata, not on model.Video, so skipping it would misreport them as
// missing.
//
// f carries the caller's existing browse filters (tags/person/studio/query/
// duration/year/mapped); f.Limit/Offset are ignored (ListAllVideos).
//
// forDrain also resolves each poster as the owner's detail page does, from the video's poster
// slots (one batched query) and whether its file has cover art (a stat, not the page's hash),
// and fills Fields (F90). The queue's whole-library scan leaves it off.
func (h *Handlers) completenessForVideos(ctx context.Context, f repo.VideoFilter, forDrain bool) ([]VideoCompleteness, error) {
	if h.mappings == nil {
		return nil, nil
	}
	videos, err := h.repo.ListAllVideos(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list all videos: %w", err)
	}
	if len(videos) == 0 {
		return nil, nil
	}
	ids := make([]int64, len(videos))
	for i, v := range videos {
		ids[i] = v.ID
	}

	extraByVideo, err := h.repo.ExtraMetadataForVideos(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("extra metadata for videos: %w", err)
	}
	enrByVideo, err := h.repo.EnrichmentForVideos(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("enrichment for videos: %w", err)
	}
	curByVideo, err := h.repo.CurationForVideos(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("curation for videos: %w", err)
	}
	decByVideo, err := h.repo.DecisionsForVideos(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("decisions for videos: %w", err)
	}
	notApplicableByVideo, err := h.repo.FacetsNotApplicableForEntities(ctx, model.EnrichEntityVideo, ids)
	if err != nil {
		return nil, fmt.Errorf("facets not applicable for videos: %w", err)
	}
	// ADR-122: score with the same film sources the media page resolves with, or
	// a video whose Film/Title comes from its linked film scores as missing them.
	var filmsByVideo map[int64][]repo.FilmAttachment
	if h.filmsEnabled {
		if filmsByVideo, err = h.repo.FilmsForVideos(ctx, ids); err != nil {
			return nil, fmt.Errorf("films for videos: %w", err)
		}
	}
	var postersByVideo map[int64]map[string]repo.PosterSource
	if forDrain {
		if postersByVideo, err = h.repo.PosterSourcesForVideos(ctx, ids); err != nil {
			return nil, fmt.Errorf("poster sources for videos: %w", err)
		}
	}

	m := h.mappings.Current()
	baseFields := m.Fields()
	declared := h.repo.DeclaredProviders()
	out := make([]VideoCompleteness, len(videos))
	for i, v := range videos {
		rows := enrByVideo[v.ID]
		cur := curationFromRows(curByVideo[v.ID])
		dec := decisionsFromRows(decByVideo[v.ID])

		fields, promoted := h.mergePromotions(ctx, model.EnrichEntityVideo, baseFields, rows)
		fields = h.mergeClaims(ctx, model.EnrichEntityVideo, fields)
		opts := h.resolveOptions(dec)
		if forDrain {
			opts = posterOptions(opts, h.heldLocalPosters(v.ID, postersByVideo[v.ID]), h.fileCoverMarker(v.ID))
		}
		resolved := resolver.Resolve(&v, extraByVideo[v.ID], injectFilmSources(enrichmentFromRows(rows), filmsByVideo[v.ID]), cur, fields, opts)
		h.markPromoted(resolved, promoted)
		resolved = h.appendAutoRegistered(ctx, rows, fields, resolved)
		// P0-10 (F50, ADR-075 RD9): same genre-writeback union getMedia applies
		// (handlers.go) — without it, a video whose only genre source is
		// manually-attached tags scores as missing genres despite its detail
		// page showing them (see applyGenreWriteback's doc comment).
		if field, ok := m.ByCanonical("genres"); ok {
			rawGenres, rawOK := resolvedByCanonical(resolved, "genres")
			if items, gerr := h.genreWritebackItemsFrom(ctx, v.ID, rawGenres, rawOK); gerr != nil {
				h.log.Warn("genre writeback items for completeness", "id", v.ID, "err", gerr)
			} else {
				resolved = applyGenreWriteback(resolved, field, items)
			}
		}

		out[i] = VideoCompleteness{
			Video:        v,
			Completeness: resolver.Complete(fields, resolved, notApplicableByVideo[v.ID]),
			Resolved:     resolved,
		}
		if forDrain {
			states := fieldStates(fields, resolved, rows, declared)
			markUndecided(states, resolved, cur)
			out[i].Fields = append(states, repo.FieldState{Key: posterStateKey, Shown: posterShown(resolved)})
		}
	}
	return out, nil
}

// entityCompletenessBatch bundles the per-entity-type batch loads
// completenessForPeople and completenessForStudios both need (D4) — factored
// out so the two functions do not repeat the same fetch prologue.
type entityCompletenessBatch struct {
	enrichment    map[int64][]repo.EnrichmentRow
	curation      map[int64][]repo.CurationRow
	decisions     map[int64][]repo.DecisionRow
	notApplicable map[int64]map[string]bool
	aliases       map[int64][]model.EntityAlias
}

func (h *Handlers) loadEntityCompletenessBatch(ctx context.Context, entityType string, ids []int64) (entityCompletenessBatch, error) {
	var b entityCompletenessBatch
	var err error
	if b.enrichment, err = h.repo.EnrichmentForEntities(ctx, entityType, ids); err != nil {
		return b, fmt.Errorf("enrichment for %s: %w", entityType, err)
	}
	if b.curation, err = h.repo.CurationForEntities(ctx, entityType, ids); err != nil {
		return b, fmt.Errorf("curation for %s: %w", entityType, err)
	}
	if b.decisions, err = h.repo.DecisionsForEntities(ctx, entityType, ids); err != nil {
		return b, fmt.Errorf("decisions for %s: %w", entityType, err)
	}
	if b.notApplicable, err = h.repo.FacetsNotApplicableForEntities(ctx, entityType, ids); err != nil {
		return b, fmt.Errorf("facets not applicable for %s: %w", entityType, err)
	}
	// alternate_names scores off the identity spine, which no resolve pass reads
	// (F58/ADR-088 D7). AliasesForEntities is the existing batch read, so this stays
	// one query for the whole page rather than a per-entity N+1.
	if b.aliases, err = h.repo.AliasesForEntities(ctx, entityType, ids); err != nil {
		return b, fmt.Errorf("aliases for %s: %w", entityType, err)
	}
	return b, nil
}

// completenessForPeople resolves and scores every person with at least one
// active video matching f (the drain's dirty ids, or the queue's whole set).
// Mirrors personResolved's pipeline per person, batch-loading each input
// instead of personResolved's per-entity queries.
func (h *Handlers) completenessForPeople(ctx context.Context, f repo.NamedListFilter) ([]PersonCompleteness, error) {
	people, err := h.repo.ListPeopleFiltered(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}
	if len(people) == 0 {
		return nil, nil
	}
	ids := make([]int64, len(people))
	for i, p := range people {
		ids[i] = p.ID
	}

	batch, err := h.loadEntityCompletenessBatch(ctx, model.EnrichEntityPerson, ids)
	if err != nil {
		return nil, err
	}

	declared := h.repo.DeclaredProviders()
	photoLabel := registry.Lookup("photo").Label
	aliasLabel := registry.Lookup("alternate_names").Label
	out := make([]PersonCompleteness, len(people))
	for i, p := range people {
		rows := batch.enrichment[p.ID]
		cur := curationFromRows(batch.curation[p.ID])
		dec := decisionsFromRows(batch.decisions[p.ID])

		fields := personFields(h.personProviders(rows))
		fields, promoted := h.mergePromotions(ctx, model.EnrichEntityPerson, fields, rows)
		fields = h.mergeClaims(ctx, model.EnrichEntityPerson, fields)
		resolved := resolver.ResolveFields(resolver.NewPersonBaseline(&p), enrichmentFromRows(rows), cur, fields, h.resolveOptions(dec))
		h.markPromoted(resolved, promoted)
		resolved = h.appendAutoRegistered(ctx, rows, fields, personizeResolved(resolved))
		resolved = resolver.Derive(resolved, h.clock())
		states := append(fieldStates(fields, resolved, rows, declared), repo.FieldState{Key: photoStateKey, Shown: p.HeadshotVersion != 0})
		// Indexed before the synthetic facets below, which are scoring-only rows.
		values := personResolvedValueRows(fields, resolved)
		// photo is delivered as an asset (person_images), never a field value
		// (personFields deliberately excludes it) — score it off HeadshotVersion,
		// the default-avatar role the singular "Portrait image" facet maps to.
		fields, resolved = injectSyntheticFacet(fields, resolved, "photo", photoLabel, p.HeadshotVersion != 0)
		// alternate_names replaces the retired `aliases` field facet (F58/ADR-088 D1/D7):
		// scored off entity_aliases directly, and blind to `source` — a name the owner
		// typed and one a provider supplied count exactly the same.
		fields, resolved = injectSyntheticFacet(fields, resolved, "alternate_names", aliasLabel, len(batch.aliases[p.ID]) > 0)

		out[i] = PersonCompleteness{
			Person:       p,
			Completeness: resolver.Complete(fields, resolved, batch.notApplicable[p.ID]),
			Fields:       states,
			Values:       values,
		}
	}
	return out, nil
}

// completenessForStudios resolves and scores every studio with at least one
// active video matching f (the drain's dirty ids, or the queue's whole set).
// Mirrors resolveStudio's pipeline per studio, batch-loading each input
// instead of resolveStudio's per-entity queries.
func (h *Handlers) completenessForStudios(ctx context.Context, f repo.NamedListFilter) ([]StudioCompleteness, error) {
	studios, err := h.repo.ListStudiosFiltered(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("list studios: %w", err)
	}
	if len(studios) == 0 {
		return nil, nil
	}
	ids := make([]int64, len(studios))
	for i, s := range studios {
		ids[i] = s.ID
	}

	batch, err := h.loadEntityCompletenessBatch(ctx, model.EnrichEntityStudio, ids)
	if err != nil {
		return nil, err
	}

	declared := h.repo.DeclaredProviders()
	brandingLabel := registry.Lookup("branding_image").Label
	aliasLabel := registry.Lookup("alternate_names").Label
	out := make([]StudioCompleteness, len(studios))
	for i, s := range studios {
		rows := batch.enrichment[s.ID]
		cur := curationFromRows(batch.curation[s.ID])
		dec := decisionsFromRows(batch.decisions[s.ID])

		fields := studioFields(h.studioProviders(rows))
		fields, promoted := h.mergePromotions(ctx, model.EnrichEntityStudio, fields, rows)
		fields = h.mergeClaims(ctx, model.EnrichEntityStudio, fields)
		resolved := resolver.ResolveFields(resolver.NewStudioBaseline(&s), enrichmentFromRows(rows), cur, fields, h.resolveOptions(dec))
		h.markPromoted(resolved, promoted)
		resolved = h.appendAutoRegistered(ctx, rows, fields, recordizeResolved(resolved))
		states := append(fieldStates(fields, resolved, rows, declared), repo.FieldState{Key: brandingStateKey, Shown: len(s.ImageVersions) > 0})
		// branding_image is delivered as an asset (studio_images), never a field
		// value — resolved if any of the icon/logo/poster roles is set (spec
		// F55.13), which ListStudios already batches onto s.ImageVersions.
		fields, resolved = injectSyntheticFacet(fields, resolved, "branding_image", brandingLabel, len(s.ImageVersions) > 0)
		fields, resolved = injectSyntheticFacet(fields, resolved, "alternate_names", aliasLabel, len(batch.aliases[s.ID]) > 0)
		// Every other studio-serializing path (listStudios, listStudiosByCompleteness,
		// getStudio) populates the derived IconURL/LogoURL/PosterURL before returning
		// the Studio; do the same here so queue/browse consumers don't always see it empty.
		setStudioImageURLs(&s)

		out[i] = StudioCompleteness{
			Studio:       s,
			Completeness: resolver.Complete(fields, resolved, batch.notApplicable[s.ID]),
			Fields:       states,
		}
	}
	return out, nil
}

// wantsCompleteness reports whether a listMedia/listPeople/listStudios request
// touches an owner-only store-backed surface — an enriched sort (F90 P0-4), a To decide sort
// (F91 P0-3) or any missing_facet (F55.6) — so a visitor is rejected rather than silently
// served the default order. The Size sorts (HOLODEX-675) ride along: they need no cache, but
// a file's size is owner-only (redactFileMetadataForVisitor), so its order is too. A retired
// Completeness sort key is no longer one: it reads as the list's default for anyone (F90 P0-6).
func wantsCompleteness(sort string, missingFacets []string) bool {
	switch sort {
	case repo.SortEnrichedDesc, repo.SortEnrichedAsc, repo.SortDecisionsDesc, repo.SortDecisionsAsc,
		repo.SortSizeDesc, repo.SortSizeAsc:
		return true
	}
	return len(missingFacets) > 0
}

// drainCompleteness recomputes every entity in completeness_dirty and writes
// the store (ADR-099 D4): the triggers in migration 0049 fill the set on every
// input-table write, and the owner-gated store readers (listMedia, listPeople,
// listStudios, completenessFacets) call this first, so a badge or sort never
// reflects a stale row. Cost is O(entities mutated since the last owner read);
// the repo holds writeMu for each chunk's read, resolve, write and releases it
// between chunks (HOLODEX-658), so a write waits for one chunk, not the whole
// drain. Two owner requests in flight together (the SPA fires /media and
// /completeness/facets side by side) share the work: each skips the ids the
// other already cleared.
//
// Best-effort by design: the caches are not the page. A failure is logged and the
// caller serves the list from whatever the caches hold
// rather than turning every owner browse page into a 500 over one entity whose
// resolve blew up; the ids stay dirty, so the next owner read retries.
//
// While the boot drain runs (DrainCompletenessInBackground, ADR-112 D2) a
// request skips the drain entirely and serves the store as it stands: waiting
// on writeMu would hand the boot re-score's cost straight back to the page.
func (h *Handlers) drainCompleteness(ctx context.Context) {
	if h.bootDrain.Load() {
		return
	}
	if err := h.drainCompletenessStrict(ctx); err != nil {
		h.log.Warn("completeness drain", "err", err)
	}
}

// DrainCompletenessInBackground drains the dirty set off the request path
// (ADR-112 D2). main calls it once at boot, before the server listens, so the
// flag is up before any request can look at it; requests skip their own drain
// until it clears. The returned channel closes once the drain finishes.
func (h *Handlers) DrainCompletenessInBackground(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	h.bootDrain.Store(true)
	go func() {
		defer func() {
			h.bootDrain.Store(false)
			close(done)
		}()
		start := time.Now()
		if err := h.drainCompletenessStrict(ctx); err != nil {
			if ctx.Err() == nil { // a shutdown mid-drain is not a failure: the ids stay dirty for next boot
				h.log.Warn("background completeness drain", "err", err)
			}
			return
		}
		h.log.Info("background completeness drain finished", "took", time.Since(start).Round(time.Millisecond))
	}()
	return done
}

func (h *Handlers) drainCompletenessStrict(ctx context.Context) error {
	return h.repo.DrainCompleteness(ctx, func(entityType string, ids []int64) ([]repo.CompletenessRow, error) {
		var rows []repo.CompletenessRow
		switch entityType {
		case model.EnrichEntityVideo:
			scored, err := h.completenessForVideos(ctx, repo.VideoFilter{IDs: ids}, true)
			if err != nil {
				return nil, err
			}
			fields := h.queryFields(ctx)
			for _, vc := range scored {
				row := completenessRow(entityType, vc.Video.ID, vc.Completeness)
				row.Values = resolvedValueRows(fields, vc.Resolved)
				row.Fields = vc.Fields
				rows = append(rows, row)
			}
		case model.EnrichEntityPerson:
			scored, err := h.completenessForPeople(ctx, repo.NamedListFilter{IDs: ids})
			if err != nil {
				return nil, err
			}
			for _, pc := range scored {
				row := completenessRow(entityType, pc.Person.ID, pc.Completeness)
				row.Fields = pc.Fields
				row.Values = pc.Values
				rows = append(rows, row)
			}
		case model.EnrichEntityStudio:
			scored, err := h.completenessForStudios(ctx, repo.NamedListFilter{IDs: ids})
			if err != nil {
				return nil, err
			}
			for _, sc := range scored {
				row := completenessRow(entityType, sc.Studio.ID, sc.Completeness)
				row.Fields = sc.Fields
				rows = append(rows, row)
			}
			// default: nothing scores this entity type (a film's shadow-store
			// write lands here) — no rows, and the drain clears the flags.
		}
		return rows, nil
	})
}

// completenessRow projects a live Completeness onto the store's shape: the missing
// scored facets with their band.
func completenessRow(entityType string, id int64, c resolver.Completeness) repo.CompletenessRow {
	row := repo.CompletenessRow{EntityType: entityType, EntityID: id}
	for _, f := range c.Missing() {
		row.Missing = append(row.Missing, repo.MissingFacet{Canonical: f.Canonical, Band: f.Criticality})
	}
	return row
}

// selfHealCompleteness is the detail page's belt-and-braces over the triggers
// (ADR-099 D3): the page always computes live, and when its missing facets differ
// from the stored ones it rewrites them, so the queue and missing_facet can never
// outlive a look at the entity. The dirty flag is left to the drain (see
// repo.StoreCompleteness). Best-effort: a store failure logs and the page is served
// regardless.
func (h *Handlers) selfHealCompleteness(ctx context.Context, entityType string, id int64, c resolver.Completeness) {
	want := completenessRow(entityType, id, c)
	have, err := h.repo.StoredMissing(ctx, entityType, id)
	if err != nil {
		h.log.Warn("completeness self-heal read", "type", entityType, "id", id, "err", err)
		return
	}
	if missingKey(have) == missingKey(want.Missing) {
		return
	}
	if err := h.repo.StoreCompleteness(ctx, want); err != nil {
		h.log.Warn("completeness self-heal write", "type", entityType, "id", id, "err", err)
	}
}

// missingKey renders a missing-facet set order-independently for comparison.
func missingKey(m []repo.MissingFacet) string {
	parts := make([]string, len(m))
	for i, f := range m {
		parts[i] = f.Canonical + "=" + f.Band
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

// attachEnriched stamps the owner-only enriched count (F90 P0-4) onto one page of list
// items, 0 where nothing was contributed. The caller gates on the owner, so a visitor's
// items never carry the field.
func attachEnriched[T any](ctx context.Context, h *Handlers, entityType string, items []T, id func(*T) int64, slot func(*T) **int) error {
	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = id(&items[i])
	}
	counts, err := h.repo.EnrichedCounts(ctx, entityType, ids)
	if err != nil {
		return err
	}
	for i := range items {
		n := counts[id(&items[i])]
		*slot(&items[i]) = &n
	}
	return nil
}

func (h *Handlers) attachVideoEnriched(ctx context.Context, items []model.Video) error {
	return attachEnriched(ctx, h, model.EnrichEntityVideo, items,
		func(v *model.Video) int64 { return v.ID }, func(v *model.Video) **int { return &v.Enriched })
}

// attachVideoDecisions stamps the owner-only decisions-left summary (F91 P0-5, P0-6) onto one
// page of videos. The caller gates on the owner, so a visitor's items never carry it.
func (h *Handlers) attachVideoDecisions(ctx context.Context, items []model.Video) error {
	ids := make([]int64, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	sums, err := h.videoDecisions(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].Decisions = sums[items[i].ID]
	}
	return nil
}

// videoDecisions is each of ids' decisions-left summary (F91), read from the field-state
// cache, which it drains first, and the live link tables. Owner-only: every caller gates on
// the owner, so every card the owner sees carries the same chip (P0-6).
func (h *Handlers) videoDecisions(ctx context.Context, ids []int64) (map[int64]*model.VideoDecisions, error) {
	h.drainCompleteness(ctx)
	left, err := h.repo.DecisionsLeft(ctx, ids)
	if err != nil {
		return nil, err
	}
	var supporting []string
	if h.enrich != nil {
		for _, src := range h.enrich.Sources() {
			if src.Supports(model.EnrichEntityVideo) {
				supporting = append(supporting, src.Name)
			}
		}
	}
	links, err := h.repo.VideoLinkStates(ctx, ids, h.repo.DeclaredProviders(), supporting)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*model.VideoDecisions, len(ids))
	for _, id := range ids {
		out[id] = &model.VideoDecisions{Left: left[id], Link: links[id]}
	}
	return out, nil
}

func (h *Handlers) attachPersonEnriched(ctx context.Context, items []model.Person) error {
	return attachEnriched(ctx, h, model.EnrichEntityPerson, items,
		func(p *model.Person) int64 { return p.ID }, func(p *model.Person) **int { return &p.Enriched })
}

func (h *Handlers) attachStudioEnriched(ctx context.Context, items []model.Studio) error {
	return attachEnriched(ctx, h, model.EnrichEntityStudio, items,
		func(s *model.Studio) int64 { return s.ID }, func(s *model.Studio) **int { return &s.Enriched })
}

// FacetSummary is one scored facet's metadata plus how many entities of the
// type are currently missing it — the "Missing facet" filter chip's option
// list and counts (F55.6). Read from entity_completeness_missing (F65.7), the
// same rows the missing_facet filter selects on, so the chip's counts can
// never disagree with what the filter itself returns. A facet nobody is
// missing has no row and is not offered — there is nothing to filter to.
type FacetSummary struct {
	Canonical    string `json:"canonical"`
	Label        string `json:"label"`
	Criticality  string `json:"criticality"`
	MissingCount int    `json:"missing_count"`
}

func facetSummaries(counts []repo.MissingFacetCount) []FacetSummary {
	out := make([]FacetSummary, 0, len(counts)) // non-nil: `[]`, never `null`
	for _, c := range counts {
		out = append(out, FacetSummary{
			Canonical:    c.Canonical,
			Label:        registry.Lookup(c.Canonical).Label,
			Criticality:  c.Band,
			MissingCount: c.Count,
		})
	}
	return out
}
