package api

import (
	"context"
	"net/http"
	"sort"
	"sync"

	"holodex/internal/model"
	"holodex/internal/registry"
	"holodex/internal/repo"
	"holodex/internal/resolver"
)

// QueueRow is one (entity, missing facet) pair in the remediation queue
// (F55.7, design handoff docs/design/entity-completeness-handoff.md §1 DD2) —
// carries enough entity data for the frontend to build a thumbnail/link
// without a second fetch. Exactly one of ThumbnailURL/HeadshotVersion/IconURL
// is populated, matching EntityType.
type QueueRow struct {
	EntityType      string `json:"entity_type"` // model.EnrichEntityVideo | Person | Studio
	EntityID        int64  `json:"entity_id"`
	Name            string `json:"name"`
	ThumbnailURL    string `json:"thumbnail_url,omitempty"`    // video
	HeadshotVersion int64  `json:"headshot_version,omitempty"` // person
	IconURL         string `json:"icon_url,omitempty"`         // studio
	// IconHalo is the palette modes the owner turned the icon's halo on for
	// (HOLODEX-463, ADR-109); empty = off. Studio rows only.
	IconHalo []string `json:"icon_halo,omitempty"`
	// LogoURL and ImageHalo (role → halo modes, model.Studio's shape) let the studio
	// hover card (F94) render the logo box without a second fetch. Studio rows only.
	LogoURL   string              `json:"logo_url,omitempty"`
	ImageHalo map[string][]string `json:"image_halo,omitempty"`
	// Provider is the candidate's namespace (e.g. "tmdb") — set only on
	// candidate-ready rows, mirroring FacetScore.Provider.
	Provider string `json:"provider,omitempty"`
	// Source is the decision Apply saves, mirroring FacetScore.Source.
	Source string `json:"source,omitempty"`
}

// FacetGroup is one missing-facet group in the remediation queue, pre-split
// into candidate-ready and needs-research rows (DD1/DD3) so the frontend
// renders the queue with zero client-side grouping logic.
type FacetGroup struct {
	Canonical      string     `json:"canonical"`
	Label          string     `json:"label"`
	Criticality    string     `json:"criticality"`
	CandidateReady []QueueRow `json:"candidate_ready"`
	NeedsResearch  []QueueRow `json:"needs_research"`
	// Total is the group's row count across every page (HOLODEX-587); the two lists
	// above hold only the requested page's rows.
	Total int `json:"total"`
}

func (g FacetGroup) count() int { return len(g.CandidateReady) + len(g.NeedsResearch) }

// window narrows g to p's rows of its candidate-ready-then-needs-research order (each
// list name-sorted), recording the full count in Total. Rows page within a group, not
// across groups: group order follows group size, which every resolve changes, so an
// offset into a cross-group order would skip rows; a group's own name order holds.
func (g FacetGroup) window(p page) FacetGroup {
	g.Total = g.count()
	ready := len(g.CandidateReady)
	// end is start plus what is left, never Offset+Limit, which overflows on a huge offset.
	start := min(p.Offset, g.Total)
	end := start + min(p.Limit, g.Total-start)
	g.CandidateReady = g.CandidateReady[min(start, ready):min(end, ready)]
	g.NeedsResearch = g.NeedsResearch[max(start-ready, 0):max(end-ready, 0)]
	return g
}

// remediationQueue builds the F55.7 remediation queue: every video/person/
// studio's missing (non-not-applicable) scored facets, grouped by facet and
// split candidate-ready vs needs-research. Reads the same completenessFor*
// pass the browse completeness sort/filter and the Missing-facet chip use
// (F55.6's "one backend predicate" requirement) — this just reshapes
// Completeness.Facets by facet instead of by entity, across the whole
// library rather than the caller's current browse filters, since the queue
// is a standalone remediation surface, not a filtered view of one list.
func (h *Handlers) remediationQueue(ctx context.Context) ([]FacetGroup, error) {
	// The three scans are independent, read-only queries over disjoint tables
	// (SQLite WAL reads don't serialize under writeMu) and this endpoint scans
	// the whole library, not a filtered view — run them concurrently rather
	// than paying the sum of three full scans.
	var (
		videos                           []VideoCompleteness
		people                           []PersonCompleteness
		studios                          []StudioCompleteness
		errVideos, errPeople, errStudios error
	)
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		videos, errVideos = h.completenessForVideos(ctx, repo.VideoFilter{HideFullFilmVideos: h.filmsEnabled}, false)
	}()
	go func() {
		defer wg.Done()
		people, errPeople = h.completenessForPeople(ctx, repo.NamedListFilter{})
	}()
	go func() {
		defer wg.Done()
		studios, errStudios = h.completenessForStudios(ctx, repo.NamedListFilter{})
	}()
	wg.Wait()
	if errVideos != nil {
		return nil, errVideos
	}
	if errPeople != nil {
		return nil, errPeople
	}
	if errStudios != nil {
		return nil, errStudios
	}

	groups := make(map[string]*FacetGroup)
	var order []string
	// addRow skips resolved/not-applicable facets and files everything else
	// into its facet group, split candidate-ready vs needs-research.
	addRow := func(f resolver.FacetScore, row QueueRow) {
		if f.Tier != resolver.TierMissing || f.NotApplicable || f.Criticality == registry.CriticalityOptional {
			return
		}
		g, ok := groups[f.Canonical]
		if !ok {
			g = &FacetGroup{
				Canonical:      f.Canonical,
				Label:          f.Label,
				Criticality:    f.Criticality,
				CandidateReady: []QueueRow{},
				NeedsResearch:  []QueueRow{},
			}
			groups[f.Canonical] = g
			order = append(order, f.Canonical)
		}
		if f.Actionable {
			row.Provider = f.Provider
			row.Source = f.Source
			g.CandidateReady = append(g.CandidateReady, row)
		} else {
			g.NeedsResearch = append(g.NeedsResearch, row)
		}
	}

	for _, vc := range videos {
		// completenessForVideos hands back bare repo rows; the browse consumer runs
		// prepareThumbnails on its page, and the queue row needs the same versioned
		// URL (HOLODEX-415) — without it the SPA fell back to the bare route.
		h.setThumbnailURL(&vc.Video)
		for _, f := range vc.Completeness.Facets {
			addRow(f, QueueRow{
				EntityType:   model.EnrichEntityVideo,
				EntityID:     vc.Video.ID,
				Name:         vc.Video.Title,
				ThumbnailURL: vc.Video.ThumbnailURL,
			})
		}
	}
	for _, pc := range people {
		for _, f := range pc.Completeness.Facets {
			addRow(f, QueueRow{
				EntityType:      model.EnrichEntityPerson,
				EntityID:        pc.Person.ID,
				Name:            pc.Person.Name,
				HeadshotVersion: pc.Person.HeadshotVersion,
			})
		}
	}
	for _, sc := range studios {
		for _, f := range sc.Completeness.Facets {
			addRow(f, QueueRow{
				EntityType: model.EnrichEntityStudio,
				EntityID:   sc.Studio.ID,
				Name:       sc.Studio.Name,
				IconURL:    sc.Studio.IconURL,
				IconHalo:   sc.Studio.ImageHalo[model.StudioImageIcon],
				LogoURL:    sc.Studio.LogoURL,
				ImageHalo:  sc.Studio.ImageHalo,
			})
		}
	}

	out := make([]FacetGroup, len(order))
	for i, c := range order {
		g := groups[c]
		sortRowsByName(g.CandidateReady)
		sortRowsByName(g.NeedsResearch)
		out[i] = *g
	}
	sortFacetGroups(out)
	return out, nil
}

func sortRowsByName(rows []QueueRow) {
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
}

// sortFacetGroups orders groups critical-first, then larger groups first
// within the same criticality (design handoff §1 DD1) — mirrors
// ExtractionQueueRow's "most pending fields sort first, clears the most
// backlog per click" idiom, applied to which kind of gap matters most rather
// than which entity has the most gaps. Stable, so groups tied on both keys
// keep first-seen order.
func sortFacetGroups(groups []FacetGroup) {
	sort.SliceStable(groups, func(i, j int) bool {
		ci, cj := groups[i].Criticality == registry.CriticalityCritical, groups[j].Criticality == registry.CriticalityCritical
		if ci != cj {
			return ci
		}
		return groups[i].count() > groups[j].count()
	})
}

// completenessQueue handles GET /owner/completeness-queue (F55.7): the
// facet-first remediation queue. Owner-gated: mounted in the requireOwner
// group (Mount), same as extraction-queue.
//
// Paged per group (HOLODEX-587): every group carries its first ?limit rows
// and its Total; ?facet=<canonical> returns that one group alone, windowed by
// ?limit/offset, for its Load more. Offset applies only with facet. A facet
// with nothing left missing returns no group.
func (h *Handlers) completenessQueue(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := pageFromQuery(q)
	facet := q.Get("facet")
	if facet == "" {
		p.Offset = 0
	}
	groups, err := h.remediationQueue(r.Context())
	if err != nil {
		h.fail(w, "completeness queue", err)
		return
	}
	out := []FacetGroup{}
	for _, g := range groups {
		if facet == "" || g.Canonical == facet {
			out = append(out, g.window(p))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": out, "limit": p.Limit, "offset": p.Offset})
}
