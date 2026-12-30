// Package resolver implements unified field resolution (F27) and granular
// curation/merge (F30): it merges file-metadata, enrichment, and manual-curation
// sources into a per-canonical-field value, as configured in metadata-mappings.yaml.
//
// Two resolution modes (F30.1):
//
//   - precedence (scalar fields): the first non-empty source wins a single value;
//     an owner manual value overrides it.
//   - merge (multi/merge fields): the value is the deduplicated UNION of every
//     configured source plus the manual source, with per-value provenance.
//
// Value-level curation (F30.2) layers on top: manual additions join the union,
// suppression removes a value (by normalized key) everywhere, and "no-write"
// flags a value as display-only (excluded from file writeback).
//
// The resolver does no I/O — callers supply pre-loaded data, so changing config or
// curation takes effect without re-fetching providers or re-scanning files.
//
// The baseline (file) layer is reached through a BaselineSource, which keeps the
// merge core entity-agnostic: a video supplies the file layer, while a future
// person/studio entity supplies its own scan-derived baseline (ADR-052).
package resolver

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"holodex/internal/fieldsource"
	"holodex/internal/mapping"
	"holodex/internal/model"
	"holodex/internal/registry"
)

// ResolvedValue is one surviving value of a field with its provenance and curation
// flags (F30). A value present in multiple sources is reported once, with every
// contributing source namespace listed in Sources.
type ResolvedValue struct {
	Value   string   `json:"value"`
	Sources []string `json:"sources"`            // contributing namespaces, e.g. ["tmdb","file"]
	Manual  bool     `json:"manual,omitempty"`   // owner-added value
	NoWrite bool     `json:"no_write,omitempty"` // shown but excluded from file write
	// OnFile is set on the genres write-set row only (HOLODEX-401, ADR-111 D3):
	// whether this value is in the file's recorded tag set; nil when that is unknown.
	OnFile *bool `json:"on_file,omitempty"`
}

// ResolvedField is one canonical field resolved for one video. Values holds the
// surviving display values (suppressed ones removed) for back-compat; Items carries
// the richer per-value provenance + curation state the curation UI consumes (F30).
type ResolvedField struct {
	Canonical     string          `json:"canonical"`
	Label         string          `json:"label"`
	Display       string          `json:"display,omitempty"` // "" | "long_text" | "image_url" | "url"
	Values        []string        `json:"values"`
	Items         []ResolvedValue `json:"items,omitempty"`
	Multi         bool            `json:"multi,omitempty"`          // merge-mode (set) field: UI shows add + per-value remove
	WinningSource string          `json:"winning_source,omitempty"` // e.g. "tmdb:title", "file:Title", "manual:genres"

	// AutoRegistered marks a display-only non-canonical field surfaced by F39
	// auto-registration (ADR-056): rendered read-only (label + values + provenance)
	// with no source-decision or curation controls. Canonical/mapped fields leave it
	// false. The SPA renders these in the "Additional details" group.
	AutoRegistered bool `json:"auto_registered,omitempty"`

	// EntityKind marks a field whose resolved value(s) name a linkable entity (F40,
	// ADR-072): "" (not entity-typed), "person", or "studio" — mirrors
	// registry.FieldDef.EntityKind. The SPA's "+ Add" affordance uses it to decide
	// whether to open the entity search/create LinkPicker instead of a bare text
	// input on a merge field row.
	EntityKind string `json:"entity_kind,omitempty"`

	// Promoted marks a non-canonical field that became first-class curatable via an
	// in-app promotion (F44, ADR-062) rather than a native mapping. It is otherwise a
	// normal mapped field (AutoRegistered=false, full Decision/Candidates/curation); the
	// flag only tells the SPA to offer the owner-only Edit / Remove-promotion affordance.
	// The resolver never sets it — the API layer stamps it after resolve for the keys it
	// materialized from a promotion row.
	Promoted bool `json:"promoted,omitempty"`

	// Computed marks a derived, source-less, read-only row appended by the Derive
	// post-pass (F45, ADR-063): computed-on-read from other resolved fields, never a
	// stored value. Like an auto-registered row it carries no Decision/Candidates
	// (structurally non-adoptable) and its WinningSource is "computed:<canonical>".
	// DerivedFrom holds the human labels of the input fields (e.g. ["Born"]) for the
	// transitive "calculated from …" provenance badge.
	Computed    bool     `json:"computed,omitempty"`
	DerivedFrom []string `json:"derived_from,omitempty"`

	// F36 (ADR-051) — per-field source-of-truth, populated on replace (scalar)
	// fields only. Decision is the standing source choice (Standing=false for the
	// implicit file-first default); Candidates feed the SourceSelect segments + the
	// candidates line. Merge fields leave all three nil (replace-only, RD1).
	//
	// InSync is tri-state (HOLODEX-335, ADR-093): true when the decided value matches
	// the file-embedded value, false when it differs, and nil when the field declares
	// no baseline source at all — there is then no file value to compare against, so
	// the answer is unknown rather than "differs." Reporting nil (omitted) instead of
	// false is what keeps a field the writeback can write but the mapping can never
	// read back from lighting the out-of-sync pill forever. Image and read-back-gap
	// fields compare against the write ledger instead of the file (ADR-101, ADR-119),
	// and are nil only while nothing has been written.
	Decision   *FieldDecision   `json:"decision,omitempty"`
	InSync     *bool            `json:"in_sync,omitempty"`
	Candidates []FieldCandidate `json:"candidates,omitempty"`

	// ReadbackGap is set, on the owner's detail read only, when the field is a
	// writeback read-back gap (ADR-119 D4): the tag this container writes and the
	// `file:` source keys that would let Holodex read it back. The API stamps it after
	// markWriteTargets; the resolver never sets it.
	ReadbackGap *ReadbackGapHint `json:"readback_gap,omitempty"`

	// ToDecide is set, on the owner's detail read only, when the field counts toward the
	// video's decisions left (F91; HOLODEX-675 P0-8), so the writeback dialog's To decide
	// group is exactly the list's count. The API stamps it; the resolver never sets it.
	ToDecide bool `json:"to_decide,omitempty"`

	// WriteTarget names the destination file tag this field maps to for the video's
	// current container (HOLODEX-216) — e.g. "QuickTime:Artist" — empty when the
	// container has no writeback mapping for this canonical field. Video-only: the
	// resolver has no container (ADR-052 keeps it entity-agnostic), so this is
	// never resolver-set — like Promoted, the API layer stamps it after resolve.
	WriteTarget string `json:"write_target,omitempty"`

	// FileOnly lists the file's recorded tags a genres write would drop — on the
	// file, not in the write set — in file spelling (HOLODEX-401, ADR-111 D3). Set
	// on the genres row only, never by the resolver; the API stamps it alongside a
	// set-valued InSync.
	FileOnly []string `json:"file_only,omitempty"`

	// Removed lists a merge field's removed values, on the owner's detail read only
	// (Options.ListRemoved, F30.3g). nil for every visitor read.
	Removed []RemovedValue `json:"removed,omitempty"`

	// Filterable lists the values the People list can be filtered by (F101), on a person's
	// detail read only, for every reader. The API stamps it; the resolver never sets it.
	Filterable []string `json:"filterable,omitempty"`
}

// RemovedValue is one value the owner removed from a merge field (F30.3g). NotSent
// is true when lifting the removal would bring nothing back: no source sends the
// value now and no manual add holds it.
type RemovedValue struct {
	Value   string `json:"value"`
	NotSent bool   `json:"not_sent,omitempty"`
}

// ReadbackGapHint is ResolvedField.ReadbackGap's payload (ADR-119 D4).
type ReadbackGapHint struct {
	WriteTag string   `json:"write_tag"`
	AddOneOf []string `json:"add_one_of"`
}

// FieldDecision is the per-field source-of-truth marker on a replace field (F36,
// ADR-051). Source is "file" | "provider:<name>" | "manual"; Standing is true for an
// explicit stored decision and false for the implicit file-first default (where
// Source names whichever source currently wins). ManualValue is set only when
// Source == "manual".
type FieldDecision struct {
	Source      string `json:"source"`
	Standing    bool   `json:"standing"`
	ManualValue string `json:"manual_value,omitempty"`
}

// FieldCandidate is one selectable source value for a replace field — the file
// baseline value or a matched provider's value (F36, ADR-051). It feeds the
// SourceSelect `Adopt` segments and the candidates line. The file candidate is
// always present (its Value may be ""); a provider candidate is included only when
// it has a non-empty value (you cannot adopt an empty value).
type FieldCandidate struct {
	Source   string `json:"source"`             // "file" | "provider:<name>[#<key>]" | "local:<kind>"
	Provider string `json:"provider,omitempty"` // provider name when Source is a provider's
	// AttachedKey is the provider key the owner attached to this field (F49), set only on
	// a candidate that comes from one. Source then ends in "#<key>".
	AttachedKey string `json:"attached_key,omitempty"`
	Value       string `json:"value"`
	// FrameAt is the picked time in seconds of a local:frame candidate (F85 P1-1).
	FrameAt *float64 `json:"frame_at,omitempty"`
	// ImageURL is where the chooser loads a poster_url tile's image when Value is
	// not itself a URL — the file's cover art or a held local slot (F85). Never
	// resolver-set: the API stamps it on the owner's read.
	ImageURL string `json:"image_url,omitempty"`
	// NoPick is set, on the owner's detail read only, on a provider value the writeback
	// dialog must not pick for the owner (F36 P1-7): they removed it (F30 suppression), or
	// their saved choices couldn't be read. It stays on offer. The API stamps it; the
	// resolver never sets it.
	NoPick bool `json:"no_pick,omitempty"`
}

// Default-source modes (F36, ADR-051). A decision pins a replace field to one
// source (grammar in internal/fieldsource); the global DefaultSource governs the
// *undecided* winner — file-first (the bug fix, RD4) or legacy mapping order.
const (
	DefaultSourceFile    = "file"    // undecided fields resolve file-first (default)
	DefaultSourceMapping = "mapping" // undecided fields keep first-non-empty mapping order
)

// Decision is one pre-loaded standing decision (the resolver's input form): a
// pinned Source plus the frozen ManualValue (only when Source == "manual").
type Decision struct {
	Source      string // "file" | "provider:<name>" | "manual"
	ManualValue string
}

// Decisions is the pre-loaded standing decision map for one entity, keyed by
// canonical field (lower-cased). Built from repo.DecisionsForEntity. The resolver
// consults it before mapping order — no per-field query, resolution stays pure.
type Decisions map[string]Decision

// Options carries the F36 resolution inputs. The zero value means "no standing
// decisions, file-first default, mapping-order among providers" — the F36 default
// behavior (RD4).
type Options struct {
	Decisions     Decisions
	DefaultSource string // DefaultSourceFile ("" default) | DefaultSourceMapping

	// ProviderTrustOrder ranks providers for the *undecided* winner among them on a
	// replace field (F36 P1-2, ADR-051 §8): when several matched providers supply a
	// value and no per-field decision exists, the first-listed provider wins. The
	// file/baseline layer still wins overall under the file-first default, and a
	// per-field decision always overrides. Unlisted providers keep mapping order
	// behind the listed ones; empty means today's mapping-order fallback.
	ProviderTrustOrder []string

	// LastWritten is the write-ledger witness for image fields (ADR-101): canonical →
	// the value of the newest successful file_writebacks row for this entity, as loaded
	// by repo.LastWrittenValues. Nothing reads embedded cover art back, so for a field
	// whose Display is image_url and which carries a standing decision, in_sync is
	// decided-value == LastWritten[canonical] when a row exists, and unknown (nil) when
	// none does — never the file read-back the text fields use. Text fields ignore it.
	// nil (the zero value) means "no ledger loaded": every decided image field reads
	// unknown, which is exactly ADR-093's posture before this witness existed.
	LastWritten map[string]string

	// ReadbackGaps names the text fields writeback writes but the mapping cannot read
	// back (writeback.ReadbackGaps over the same field list — ADR-119 D2, the one
	// definition). Such a field is witnessed by LastWritten exactly as an image field
	// is, even when some other `file:` source is declared: that source reads a
	// different tag than the one written, so it can say nothing about the write. nil
	// leaves every text field on the file read-back.
	ReadbackGaps map[string]bool

	// ImageURLAllowed reports whether a provider's declared image_url value's host
	// is on that provider's asset-host allowlist (ADR-039). ResolveFields consults
	// it for every field whose Display resolves to image_url and whose winning
	// source is a provider — file/manual sources are trusted (operator/file
	// controlled, not the untrusted vector this perimeter protects) and are never
	// checked. A disallowed value's Display degrades to text rather than rendering
	// an unvetted <img> src (HOLODEX-212). nil is treated as "deny" for a
	// provider-sourced image_url field — every production caller must set this
	// once enrichment is wired; leaving it nil fails closed, not open.
	ImageURLAllowed func(provider, rawURL string) bool

	// Offer names the replace fields kept in the output when they would otherwise be
	// dropped for having no value, no standing decision and no film candidate
	// (ADR-113 D1). An offered field keeps the undecided shape replaceMarkers builds
	// (file candidate "", non-standing decision), which is the owner's File "No value"
	// + Custom row. nil offers nothing. Callers set it only for the owner (D3).
	Offer func(canonical string) bool

	// ListRemoved fills each merge field's Removed list and keeps a merge field whose
	// every value was removed (F30.3g). Callers set it only for the owner, like Offer.
	ListRemoved bool

	// LocalPosters is the video's held poster source slots (F85,
	// field-resolution.md "A poster Holodex holds"), keyed by local kind, pre-loaded
	// from repo.PosterSources in one query so the resolver never reads disk. A
	// local:<kind> poster_url decision resolves to local:<kind>#<Hash>, and each held
	// slot is listed as a poster_url candidate. Never a layer: a slot never wins
	// undecided. nil (every visitor read) holds nothing, so a local decision falls
	// through to the undecided default and no local candidate is listed.
	LocalPosters map[string]LocalPoster

	// FileCover is the sha256 of the file's embedded cover art (its file source
	// slot), "" when the file has none or it was not loaded. It is poster_url's
	// baseline: the file candidate's value, the undecided file-first winner and a
	// file pin's value, as fieldsource.FileCoverToken — so an undecided Poster row
	// on a file with cover art reads `·file`, in sync, not a pending provider (F85).
	// A pass that reads only whether a poster is shown (the F90 field-state drain) may pass
	// any non-empty marker instead of the hash.
	FileCover string
}

// LocalPoster is one held poster source slot, as the resolver needs it.
type LocalPoster struct {
	Hash    string
	FrameAt *float64 // picked time in seconds, frame only
}

// fileFirst reports whether undecided fields resolve file-first (the default) vs.
// legacy mapping order.
func (o Options) fileFirst() bool { return o.DefaultSource != DefaultSourceMapping }

// trustRank returns a provider namespace's position in the configured inter-provider
// trust order, or a sentinel past the end for an unranked provider — so ranked
// providers sort ahead of unranked ones, which keep their mapping order.
func (o Options) trustRank(ns string) int {
	if i := slices.Index(o.ProviderTrustOrder, ns); i >= 0 {
		return i
	}
	return len(o.ProviderTrustOrder)
}

// sortByTrust stably orders provider sources by the configured trust order (a no-op
// when none is configured: every source ranks equal, so the stable sort preserves
// mapping order).
func (o Options) sortByTrust(srcs []mapping.Source) {
	if len(o.ProviderTrustOrder) == 0 {
		return
	}
	slices.SortStableFunc(srcs, func(a, b mapping.Source) int {
		return o.trustRank(a.Namespace) - o.trustRank(b.Namespace)
	})
}

// lookup returns the standing decision for a canonical field, if any.
func (o Options) lookup(canonical string) (Decision, bool) {
	if o.Decisions == nil {
		return Decision{}, false
	}
	d, ok := o.Decisions[normKey(canonical)]
	return d, ok
}

// decision is lookup for a field in hand. A decision naming an attached key the field no
// longer lists doesn't stand: the owner restored the key to its own row, so the field
// resolves as undecided instead of blank. The stored row stays, so attaching the key again
// brings the choice back (HOLODEX-706).
func (o Options) decision(f mapping.Field) (Decision, bool) {
	d, ok := o.lookup(f.Canonical)
	if !ok {
		return d, false
	}
	if key := fieldsource.ProviderKey(d.Source); key != "" && attachedSource(f, fieldsource.Provider(d.Source), key) == "" {
		return Decision{}, false
	}
	return d, true
}

// attachedSource returns the decision source of an attached key of f, or "" when f has no
// such key attached.
func attachedSource(f mapping.Field, provider, key string) string {
	for _, s := range f.ParsedSources {
		if s.Attached && s.Namespace == provider && s.Key == key {
			return fieldsource.ForProviderKey(s.Namespace, s.Key)
		}
	}
	return ""
}

// winnerAttachedSource is attachedSource for a "<namespace>:<key>" winning source.
func winnerAttachedSource(f mapping.Field, winner string) string {
	for _, s := range f.ParsedSources {
		if s.Attached && winner == s.Namespace+":"+s.Key {
			return fieldsource.ForProviderKey(s.Namespace, s.Key)
		}
	}
	return ""
}

// Enrichment holds the pre-loaded enrichment shadow data for one video, keyed by
// provider then field key.  Built from repo.EnrichmentForVideos.
//
//	enrichment["tmdb"]["title"] = []string{"Fight Club"}
//	enrichment["tmdb"]["genres"] = []string{"Drama", "Thriller"}
type Enrichment map[string]map[string][]string

// FieldCuration is the pre-loaded value-level curation for one canonical field
// (F30.2). Suppress/NoWrite are keyed by the normalized value so they apply
// regardless of which source re-supplies the value on a later scan/enrich.
type FieldCuration struct {
	Add      []string        // owner-added manual values (display form)
	Suppress map[string]bool // normalized value → suppressed (tombstone)
	// SuppressedAs is each suppressed value as the owner removed it (normalized →
	// stored spelling), for the owner's removed list (F30.3g). Matching uses Suppress.
	SuppressedAs map[string]string
	NoWrite      map[string]bool // normalized value → excluded from file write
}

// Curation is the pre-loaded curation for one video, keyed by canonical field.
type Curation map[string]FieldCuration

// normKey is the dedup/match key: trim + case-fold. Kept consistent with
// mapping.Dedupe so behavior matches the file-only path.
func normKey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// NormKey exports normKey's fold rule for other packages that need the identical
// dedup key without duplicating it (e.g. genre writeback's tag/raw-genres union,
// internal/api/genre_writeback.go) — the one place this convention is computed.
func NormKey(s string) string { return normKey(s) }

// BaselineSource supplies an entity's baseline ("intrinsic") field values — the
// layer that is the default source of truth before enrichment and curation are
// layered on. For a video the baseline is the file layer: the file-tag columns
// (video_metadata) plus the filename-derived videos.title. A future person or
// studio entity supplies its own scan-derived baseline; only the baseline's
// identity differs, so the merge core stays entity-agnostic (ADR-052, realizing
// ADR-051 §9 fast-follow ①).
//
// Baseline reports (vals, true) when src targets this entity's baseline layer —
// even when it carries no value, so resolution does not fall through to a provider
// for a baseline source — and (nil, false) when src names a provider/enrichment
// namespace. Deciding "which namespace is intrinsic" belongs to the baseline, not
// the resolver, which is what keeps the merge core free of any "file" special-casing.
type BaselineSource interface {
	Baseline(src mapping.Source) (vals []string, ok bool)
}

// videoBaseline is the video implementation of BaselineSource: the file layer.
type videoBaseline struct {
	title     string              // filename-derived videos.title
	byFileTag map[string][]string // normalized file-tag key → values (video_metadata)
}

// NewVideoBaseline builds the file-layer BaselineSource for a video from its row
// and pre-loaded file-tag rows. v may be nil (an empty baseline).
func NewVideoBaseline(v *model.Video, extra []model.ExtraMetadata) BaselineSource {
	b := videoBaseline{byFileTag: indexExtra(extra)}
	if v != nil {
		b.title = v.Title
	}
	return b
}

// Baseline resolves a file-namespace source against the video's file layer:
// file:title → videos.title, file:<tag> → the matching video_metadata values.
func (b videoBaseline) Baseline(src mapping.Source) ([]string, bool) {
	switch {
	case src.IsFileTitle():
		if b.title != "" {
			return []string{b.title}, true
		}
		return nil, true
	case src.Namespace == "file":
		return b.byFileTag[normKey(src.Key)], true
	}
	return nil, false
}

// Resolve applies the configured fields to the supplied video data and returns the
// merged, curated result in field declaration order. curation may be nil. It is the
// video wrapper over ResolveFields, supplying the file layer as the baseline. opts
// carries the F36 standing decisions + default-source mode (the zero value is the
// file-first default with no decisions).
func Resolve(
	v *model.Video,
	extra []model.ExtraMetadata,
	enrichment Enrichment,
	curation Curation,
	fields []mapping.Field,
	opts Options,
) []ResolvedField {
	return ResolveFields(NewVideoBaseline(v, extra), enrichment, curation, fields, opts)
}

// ResolveFields is the entity-agnostic resolution core: it merges the supplied
// baseline with enrichment + curation and returns the result in field declaration
// order. Resolve wraps it with the video file layer; a person/studio entity wraps
// it with its own BaselineSource — so they inherit the source model without
// reopening this function (ADR-052). curation may be nil. opts carries the F36
// standing decisions + default-source mode.
func ResolveFields(
	baseline BaselineSource,
	enrichment Enrichment,
	curation Curation,
	fields []mapping.Field,
	opts Options,
) []ResolvedField {
	out := make([]ResolvedField, 0, len(fields))
	filmNS := filmNamespaces(enrichment)
	for _, f := range fields {
		items, winner := resolveField(baseline, enrichment, curation[f.Canonical], opts, f, filmNS)
		var removed []RemovedValue
		if opts.ListRemoved && (f.Multi || f.Merge) {
			removed = removedValues(fieldGather(baseline, enrichment, f), curation[f.Canonical], f)
		}
		if len(items) == 0 {
			// A replace field with a *standing* decision stays in the output even
			// when the decided value is empty (e.g. a blank-pin to an empty person
			// baseline, F37 RD3) — dropping it would hide the pin and leave no
			// control to change or clear it. Likewise, a field with an available
			// but undecided film candidate (F56/ADR-085 §4) must stay: a sole film
			// wins by default (ADR-122), but two or more are ambiguous and leave
			// items empty until the owner decides — dropping the field here would
			// hide the only chips that let them do so. Other
			// undecided empty fields (no file/provider/film value at all) still drop,
			// unless the caller offers the field to the owner (ADR-113 D1). A merge
			// field whose every value the owner removed stays too when removals are
			// listed, so they remain reachable (F30.3g).
			_, decided := opts.decision(f)
			replace := !f.Multi && !f.Merge
			hasFilmCand := replace && hasFilmCandidate(enrichment, filmNS, f.Canonical)
			offered := replace && opts.Offer != nil && opts.Offer(f.Canonical)
			if !decided && !hasFilmCand && !offered && len(removed) == 0 {
				continue
			}
		}
		values := make([]string, len(items))
		for i, it := range items {
			values[i] = it.Value
		}
		label, display := LabelAndDisplay(f)
		display = gateImageDisplay(display, items, opts.ImageURLAllowed)
		rf := ResolvedField{
			Canonical:     f.Canonical,
			Label:         label,
			Display:       display,
			Values:        values,
			Items:         items,
			Multi:         f.Multi || f.Merge,
			WinningSource: winner,
			EntityKind:    registry.Lookup(f.Canonical).EntityKind,
			Removed:       removed,
		}
		// F36 markers are replace-only (RD1): merge fields keep F30 per-value
		// curation and carry no source decision.
		if !rf.Multi {
			// The witness is consulted on the field's *declared* display, not the gated
			// one: a provider poster degraded to text by the allowlist is still an image
			// field whose sync the file cannot answer. A read-back-gap text field is the
			// same case for a different reason (ADR-119 D1).
			var witness *ledgerWitness
			if _, declared := LabelAndDisplay(f); declared == registry.DisplayImageURL || opts.ReadbackGaps[f.Canonical] {
				w, ok := opts.LastWritten[f.Canonical]
				witness = &ledgerWitness{value: w, present: ok}
			}
			rf.Decision, rf.Candidates, rf.InSync = replaceMarkers(baseline, enrichment, optDecision(opts, f), f, items, winner, filmNS, witness)
			if normKey(f.Canonical) == fieldsource.LocalField {
				rf.Candidates = append(rf.Candidates, localCandidates(opts.LocalPosters)...)
				if cover := fileCoverItem(opts, f); cover != nil {
					// The file candidate is the file's cover art (replaceMarkers reads only
					// tag baselines, which hold none). When it is the resolved value, the
					// file already holds it: in sync, nothing to write.
					rf.Candidates[0].Value = cover[0].Value
					if len(items) > 0 && items[0].Value == cover[0].Value {
						inSync := true
						rf.InSync = &inSync
					}
				}
			}
		}
		out = append(out, rf)
	}
	return out
}

// LabelAndDisplay resolves a mapping.Field's display label and mode: an explicit
// mapping override wins over the registry.Lookup default for each independently (a
// field can set one without the other). F39: this also covers a synthesized
// auto-registered field's provider-hinted Display. Exported so a caller that
// synthesizes a ResolvedField outside ResolveFields (e.g. the API layer's
// genre-writeback display override, internal/api/genre_writeback.go) derives the
// same label/display a normal resolve pass would, rather than re-deriving the
// fallback rule and risking the two diverging.
func LabelAndDisplay(f mapping.Field) (label, display string) {
	def := registry.Lookup(f.Canonical)
	label = f.Label
	if label == "" {
		label = def.Label
	}
	display = def.Display
	if f.Display != "" {
		display = f.Display
	}
	return label, display
}

// gateImageDisplay enforces the ADR-039 asset-host allowlist on a resolved
// image_url field (HOLODEX-212): every item whose contributing sources are all
// providers not on their own allowlist degrades the whole field to text rather
// than rendering an unvetted <img> src. Checked per item, not just the winner's
// first value: a merge/multi field (F30) can carry values from more than one
// provider, and gating only the winner would leave every other merged value
// unchecked (a provider could smuggle an unvetted URL in as a second merged
// value). file/manual sources are trusted and pass through unchecked — they are
// operator/file controlled, not the untrusted provider vector the perimeter
// protects, and blocking them would break a legitimate file-embedded or
// owner-typed value. Non-image displays pass through unchanged. Mirrors the API
// layer's gateImageURL (internal/api/field_promotions.go), which applies the
// same rule to F39 auto-registered/F44 promoted fields that never flow through
// ResolveFields.
func gateImageDisplay(display string, items []ResolvedValue, allowed func(provider, rawURL string) bool) string {
	if display != registry.DisplayImageURL || len(items) == 0 {
		return display
	}
	for _, it := range items {
		if !imageValueAllowed(it, allowed) {
			return registry.DisplayText
		}
	}
	return display
}

// imageValueAllowed reports whether a single merged image_url value is safe to
// render: trusted outright if any contributing source is file/manual, else
// allowed if at least one contributing provider's own allowlist covers the
// value's host (HOLODEX-212).
func imageValueAllowed(it ResolvedValue, allowed func(provider, rawURL string) bool) bool {
	for _, src := range it.Sources {
		if src == "" || src == fieldsource.File || src == fieldsource.Manual || fieldsource.Local(src) != "" {
			return true // a local poster is an image Holodex holds, never a provider URL
		}
	}
	if allowed == nil {
		return false
	}
	for _, src := range it.Sources {
		if allowed(src, it.Value) {
			return true
		}
	}
	return false
}

// optDecision returns the standing decision for a field as a pointer (nil when
// undecided) so the marker helper can distinguish a standing choice from the
// implicit default.
func optDecision(opts Options, f mapping.Field) *Decision {
	if d, ok := opts.decision(f); ok {
		return &d
	}
	return nil
}

// BrowseTitle returns the highest-precedence title for a video given the configured
// fields, honoring curation. It is a targeted helper for the list-media handler:
// rather than resolving all fields for every list item, it only resolves fields
// marked browse:true.
//
// Returns ("", "") when no browse field resolves, meaning the caller should keep
// the existing video.Title unchanged.
func BrowseTitle(
	v *model.Video,
	extra []model.ExtraMetadata,
	enrichment Enrichment,
	curation Curation,
	fields []mapping.Field,
	opts Options,
) (title, source string) {
	baseline := NewVideoBaseline(v, extra)
	filmNS := filmNamespaces(enrichment)
	for _, f := range fields {
		if !f.Browse {
			continue
		}
		items, winner := resolveField(baseline, enrichment, curation[f.Canonical], opts, f, filmNS)
		if len(items) > 0 {
			return items[0].Value, winner
		}
	}
	return "", ""
}

// fieldGather returns the raw values one mapping source supplies for f: the entity's
// baseline, a linked film's value, or a provider's enrichment.
func fieldGather(baseline BaselineSource, enrichment Enrichment, f mapping.Field) func(mapping.Source) []string {
	return func(src mapping.Source) []string {
		if vals, ok := baseline.Baseline(src); ok {
			return vals
		}
		if vals, ok := filmSourceValue(enrichment, src.Namespace, f.Canonical); ok {
			return vals
		}
		if pFields, ok := enrichment[src.Namespace]; ok {
			return pFields[src.Key]
		}
		return nil
	}
}

func resolveField(
	baseline BaselineSource,
	enrichment Enrichment,
	fc FieldCuration,
	opts Options,
	f mapping.Field,
	filmNS []string,
) (items []ResolvedValue, winner string) {
	gather := fieldGather(baseline, enrichment, f)

	if f.Multi || f.Merge {
		// Merge fields keep F30 per-value curation, untouched by F36 (RD1).
		return resolveMerge(gather, fc, f)
	}
	// Replace field: a standing decision short-circuits mapping order (F36); else
	// the configured default-source order decides the undecided winner.
	// The file's own cover art is poster_url's baseline (F85): it wins file-first
	// when undecided, as the file's value does for any field, and backs a file pin.
	if item := fileCoverItem(opts, f); item != nil {
		dec, decided := opts.decision(f)
		emptyLocal := decided && fieldsource.Local(dec.Source) != "" && !localHeld(opts, dec.Source)
		if (!decided && opts.fileFirst()) || (decided && dec.Source == fieldsource.File) || emptyLocal {
			return item, fieldsource.File + ":" + f.Canonical
		}
	}
	if dec, ok := opts.decision(f); ok {
		kind := fieldsource.Local(dec.Source)
		if kind == "" {
			return resolveDecided(baseline, enrichment, fc, dec, f)
		}
		// A local poster decision (F85) resolves to its slot's content token; a
		// decision whose slot is empty — or a local source on any other field —
		// resolves through the undecided default below.
		if lp, held := opts.LocalPosters[kind]; held && normKey(f.Canonical) == fieldsource.LocalField {
			return []ResolvedValue{{Value: fieldsource.LocalToken(kind, lp.Hash), Sources: []string{dec.Source}}},
				dec.Source + ":" + f.Canonical
		}
	}
	sources := orderedSources(baseline, f.ParsedSources, opts)
	// The linked film decides by default (ADR-122, superseding ADR-085 §4's "never
	// auto-wins"): a sole attached film offering a value goes ahead of the file, so
	// the film entity's current name flows to the video on every read and a detach
	// falls back to the file. Two or more films stay ambiguous — record-first, and
	// the owner picks a chip. A manual add or suppression still beats it (gather
	// already reads "film:" namespaces keyed by canonical).
	if ns := soleFilmNamespace(enrichment, filmNS, f.Canonical); ns != "" {
		sources = append([]mapping.Source{{Namespace: ns, Key: f.Canonical}}, sources...)
	}
	return resolvePrecedence(gather, fc, f, sources)
}

// soleFilmNamespace returns the one "film:<id>" namespace (of filmNS, collected once
// per video by filmNamespaces) offering a non-empty value for canonical, or "" when
// none or several do (ADR-122).
func soleFilmNamespace(enrichment Enrichment, filmNS []string, canonical string) string {
	sole := ""
	for _, ns := range filmNS {
		if firstNonEmpty(enrichment[ns][canonical]) == "" {
			continue
		}
		if sole != "" {
			return ""
		}
		sole = ns
	}
	return sole
}

// resolveDecided returns the value of the decided source for a replace field (F36):
// the file/baseline value, a matched provider's current value, or the frozen manual
// literal. It pins the *source*, not the value, so a later refresh re-extract or
// re-enrich flows straight through. A decided source with no current value yields no
// item (the field drops), exactly as an undecided empty field would.
func resolveDecided(baseline BaselineSource, enrichment Enrichment, fc FieldCuration, dec Decision, f mapping.Field) ([]ResolvedValue, string) {
	if name := fieldsource.Provider(dec.Source); name != "" {
		// A film source ("provider:film:<id>", F56/ADR-085 §4) has no
		// YAML-declared ParsedSources entry, by design (a film attachment is
		// asserted per-video at runtime, not statically configured) — skip the
		// scan below and read the synthetic candidate directly, keyed by the
		// field's own canonical name. films_enabled=false or a since-detached
		// film simply omits this namespace from enrichment, so this falls
		// through to nil exactly like a decided-but-currently-unmatched
		// provider does (ADR-085 §5's suspend mechanism — no new state needed).
		if vals, ok := filmSourceValue(enrichment, name, f.Canonical); ok {
			if cand := firstNonEmpty(vals); cand != "" {
				return decidedItem(cand, name, fc, f, false), name + ":" + f.Canonical
			}
			return nil, ""
		}
		pFields := enrichment[name]
		key := fieldsource.ProviderKey(dec.Source)
		for _, src := range f.ParsedSources {
			if src.Namespace != name || (key != "" && src.Key != key) {
				continue
			}
			if cand := firstNonEmpty(pFields[src.Key]); cand != "" {
				return decidedItem(cand, name, fc, f, false), name + ":" + src.Key
			}
		}
		return nil, ""
	}
	switch dec.Source {
	case fieldsource.File:
		if cand, src, ok, _ := baselineValue(baseline, f); ok {
			return decidedItem(cand, src.Namespace, fc, f, false), src.Namespace + ":" + src.Key
		}
		return nil, ""
	default: // manual
		if cand := strings.TrimSpace(dec.ManualValue); cand != "" {
			return decidedItem(cand, fieldsource.Manual, fc, f, true), fieldsource.Manual + ":" + f.Canonical
		}
		return nil, ""
	}
}

// baselineValue returns the first baseline (file) source of the field that carries
// a non-empty value, plus that value. It is the single "which file value backs this
// field" scan shared by the decided-file path and the candidate/in-sync markers, so
// the two never diverge on which source wins.
//
// ok and declared are different answers and must not be collapsed: ok means "a
// baseline source carried a value", declared means "the field names a baseline
// source at all". Treating an undeclared field as an empty one is the HOLODEX-335
// bug — a declared-but-empty file tag really is out of sync with a differing
// decision, while an undeclared field has no file value to compare against.
func baselineValue(baseline BaselineSource, f mapping.Field) (val string, src mapping.Source, ok, declared bool) {
	for _, s := range f.ParsedSources {
		vals, isBaseline := baseline.Baseline(s)
		if !isBaseline {
			continue
		}
		declared = true
		if v := firstNonEmpty(vals); v != "" {
			return v, s, true, true
		}
	}
	return "", mapping.Source{}, false, declared
}

// FileValue returns the file value backing a video's field f, "" when the file has none.
func FileValue(v *model.Video, extra []model.ExtraMetadata, f mapping.Field) string {
	val, _, _, _ := baselineValue(NewVideoBaseline(v, extra), f)
	return val
}

// decidedItem builds the single ResolvedValue for a decided replace field, applying
// the field's output casing and carrying any F30 no-write flag for the value.
func decidedItem(raw, ns string, fc FieldCuration, f mapping.Field, manual bool) []ResolvedValue {
	val := applyCasing(strings.TrimSpace(raw), f.Casing)
	return []ResolvedValue{{
		Value:   val,
		Sources: []string{ns},
		Manual:  manual,
		NoWrite: fc.NoWrite[normKey(val)],
	}}
}

// orderedSources returns the field's sources in resolution order. Under the
// file-first default (RD4) baseline sources are tried before provider sources (so a
// provider no longer masks the file — the F31 bug fix), and the provider partition
// is ranked by the configured inter-provider trust order (F36 P1-2); under
// DefaultSourceMapping the configured order is preserved unchanged. Source identity
// ("which namespace is the baseline") is asked of the BaselineSource, keeping this
// entity-agnostic.
func orderedSources(baseline BaselineSource, srcs []mapping.Source, opts Options) []mapping.Source {
	if !opts.fileFirst() {
		return srcs
	}
	// Count first so a single-namespace field returns unchanged with no allocation:
	// all-baseline never reorders, and all-provider only reorders when a trust order
	// is configured (otherwise it is already in mapping order).
	nBase := 0
	for _, s := range srcs {
		if _, ok := baseline.Baseline(s); ok {
			nBase++
		}
	}
	if nBase == len(srcs) || (nBase == 0 && len(opts.ProviderTrustOrder) == 0) {
		return srcs
	}
	base := make([]mapping.Source, 0, nBase)
	other := make([]mapping.Source, 0, len(srcs)-nBase)
	for _, s := range srcs {
		if _, ok := baseline.Baseline(s); ok {
			base = append(base, s)
		} else {
			other = append(other, s)
		}
	}
	opts.sortByTrust(other) // rank matched providers among themselves (P1-2)
	return append(base, other...)
}

// resolvePrecedence resolves an undecided scalar field: a manual value overrides;
// otherwise the first non-empty, non-suppressed source in the supplied order wins a
// single value. The order is file-first or mapping order per the default-source mode.
func resolvePrecedence(gather func(mapping.Source) []string, fc FieldCuration, f mapping.Field, sources []mapping.Source) ([]ResolvedValue, string) {
	for _, mv := range fc.Add {
		mv = strings.TrimSpace(mv)
		if mv == "" || fc.Suppress[normKey(mv)] {
			continue
		}
		val := applyCasing(mv, f.Casing)
		return []ResolvedValue{{Value: val, Sources: []string{"manual"}, Manual: true, NoWrite: fc.NoWrite[normKey(mv)]}},
			"manual:" + f.Canonical
	}
	for _, src := range sources {
		vals := gather(src)
		if len(vals) == 0 {
			continue
		}
		cand := strings.TrimSpace(vals[0])
		if cand == "" || fc.Suppress[normKey(cand)] {
			continue
		}
		val := applyCasing(cand, f.Casing)
		return []ResolvedValue{{Value: val, Sources: []string{src.Namespace}, NoWrite: fc.NoWrite[normKey(cand)]}},
			src.Namespace + ":" + src.Key
	}
	return nil, ""
}

// filmSourceValue reads a film source's ("film:<id>", F56/ADR-085 §4) raw values for
// canonical, keyed by the field's own canonical name since the synthetic per-video
// namespace has no YAML-declared source key. ok is false when ns isn't a film
// namespace, so callers fall through to their normal (non-film) handling. Shared by
// gather and resolveDecided, the two places a field's value is resolved from a
// specific source.
func filmSourceValue(enrichment Enrichment, ns, canonical string) (vals []string, ok bool) {
	if !strings.HasPrefix(ns, "film:") {
		return nil, false
	}
	return enrichment[ns][canonical], true
}

// filmNamespaces collects and sorts every "film:<id>" namespace present in enrichment
// (F56/ADR-085 §4). Computed once per video by ResolveFields and threaded into
// replaceMarkers for each of the video's replace fields, rather than rescanning the
// full enrichment map on every one of them.
func filmNamespaces(enrichment Enrichment) []string {
	var ns []string
	for k := range enrichment {
		if strings.HasPrefix(k, "film:") {
			ns = append(ns, k)
		}
	}
	slices.Sort(ns)
	return ns
}

// hasFilmCandidate reports whether any of the video's "film:<id>" namespaces
// (F56/ADR-085 §4) offers a non-empty value for canonical — used by ResolveFields
// to keep an otherwise-empty replace field from being dropped, since a film
// candidate needs a field row to attach its chip to (see call site comment).
func hasFilmCandidate(enrichment Enrichment, filmNS []string, canonical string) bool {
	for _, ns := range filmNS {
		if firstNonEmpty(enrichment[ns][canonical]) != "" {
			return true
		}
	}
	return false
}

// replaceMarkers computes the F36 source-of-truth markers for a replace field: the
// candidate list (file value + each matched provider's value), the decision marker
// (standing or the implicit file-first default winner), and the in-sync flag. A
// field is out of sync only when a *standing* decision's value differs from the
// file-embedded value — an undecided (file-default) field is in sync by construction,
// and a field with no baseline source at all reports nil (unknown, ADR-093).
// ledgerWitness is the ADR-101 sync witness for one image field: whether the write
// ledger holds a row for it, and that row's value. nil means "not an image field —
// use the file read-back".
type ledgerWitness struct {
	value   string
	present bool
}

func replaceMarkers(baseline BaselineSource, enrichment Enrichment, dec *Decision, f mapping.Field, items []ResolvedValue, winner string, filmNS []string, witness *ledgerWitness) (*FieldDecision, []FieldCandidate, *bool) {
	// File baseline candidate (always present; Value may be "").
	fileRaw, _, _, fileDeclared := baselineValue(baseline, f)
	fileVal := applyCasing(fileRaw, f.Casing)
	candidates := []FieldCandidate{{Source: fieldsource.File, Value: fileVal}}

	// One provider candidate per matched provider that supplies a non-empty value, plus one
	// for each key the owner attached: a provider that also supplies the field under its own
	// name must not hide the attached value (F49, HOLODEX-706).
	seen := map[string]bool{}
	for _, src := range f.ParsedSources {
		if _, ok := baseline.Baseline(src); ok {
			continue // baseline source, already handled
		}
		name := src.Namespace
		if seen[name] && !src.Attached {
			continue
		}
		pv := applyCasing(firstNonEmpty(enrichment[name][src.Key]), f.Casing)
		if pv == "" {
			continue // can't adopt an empty value
		}
		if src.Attached {
			candidates = append(candidates, FieldCandidate{
				Source: fieldsource.ForProviderKey(name, src.Key), Provider: name, AttachedKey: src.Key, Value: pv,
			})
			continue
		}
		seen[name] = true
		candidates = append(candidates, FieldCandidate{Source: fieldsource.ForProvider(name), Provider: name, Value: pv})
	}

	// Film-source candidates (F56, ADR-085 §4): "film:<id>" namespaces are injected
	// synthetically per-video (injectFilmSources) rather than declared in
	// f.ParsedSources, so they need their own scan here — without it, a video
	// attached to a film would resolve the film's value correctly (resolveField's
	// gather already handles the "film:" namespace) but SourceBadge would have no
	// chip to offer it through, since sourceChips is built entirely from this
	// candidate list. Provider is the film's own name (the injected value, not the
	// raw "film:<id>" key) so the chip/provenance label reads as the film's title.
	// filmNS is collected once per video by the caller (ResolveFields), not
	// rescanned here on every one of a video's replace fields.
	for _, ns := range filmNS {
		if seen[ns] {
			continue
		}
		pv := applyCasing(firstNonEmpty(enrichment[ns][f.Canonical]), f.Casing)
		if pv == "" {
			continue
		}
		seen[ns] = true
		candidates = append(candidates, FieldCandidate{Source: fieldsource.ForProvider(ns), Provider: pv, Value: pv})
	}

	// Decision marker: a standing decision, else the implicit default winner so the
	// SourceSelect highlights whichever source currently supplies the value.
	marker := &FieldDecision{}
	inSync := true
	if dec != nil {
		marker.Source = dec.Source
		if fieldsource.Provider(dec.Source) != "" {
			// A choice saved as the provider alone can resolve to an attached key; name the
			// candidate it shows.
			marker.Source = cmp.Or(winnerAttachedSource(f, winner), dec.Source)
		}
		marker.Standing = true
		if dec.Source == fieldsource.Manual {
			marker.ManualValue = strings.TrimSpace(dec.ManualValue)
		}
		if witness != nil {
			// Image or read-back-gap field (ADR-101 D1, ADR-119 D1): the file cannot be
			// read back, the ledger can. A
			// newest successful write of exactly the decided value is "in sync"; a write
			// of something else is "out of sync"; no write on record is unknown — the
			// ADR-093 tri-state with a different witness.
			if !witness.present {
				return marker, candidates, nil
			}
			decided := ""
			if len(items) > 0 {
				decided = items[0].Value
			}
			inSync = decided == witness.value
			return marker, candidates, &inSync
		}
		if !fileDeclared {
			// fileVal is "" for want of anywhere to read it, not because the file is
			// empty — the sync state is unknown, not false (see InSync, ADR-093).
			return marker, candidates, nil
		}
		decided := ""
		if len(items) > 0 {
			decided = items[0].Value
		}
		inSync = decided == fileVal
	} else {
		marker.Source = cmp.Or(winnerAttachedSource(f, winner), winnerToDecisionSource(items))
		// A film default winner (ADR-122) is not the file's value, so it is in sync
		// only when the file already carries it — otherwise writeback has work to do.
		if len(items) > 0 && len(items[0].Sources) > 0 && strings.HasPrefix(items[0].Sources[0], "film:") {
			if !fileDeclared {
				return marker, candidates, nil
			}
			inSync = items[0].Value == fileVal
		}
	}
	return marker, candidates, &inSync
}

// fileCoverItem is the file's cover art as poster_url's resolved value, nil when the
// field is not poster_url or the caller loaded no cover art (FileCover "").
func fileCoverItem(opts Options, f mapping.Field) []ResolvedValue {
	if opts.FileCover == "" || normKey(f.Canonical) != fieldsource.LocalField {
		return nil
	}
	return []ResolvedValue{{Value: fieldsource.FileCoverToken(opts.FileCover), Sources: []string{fieldsource.File}}}
}

// localHeld reports whether a local:<kind> source names a held slot.
func localHeld(opts Options, source string) bool {
	_, ok := opts.LocalPosters[fieldsource.Local(source)]
	return ok
}

// localCandidates lists each held poster slot as a poster_url candidate, in the
// closed kind order, valued with its content token — so the chooser can offer it
// before any decision, and its value is the one a decision would resolve to (F85).
func localCandidates(locals map[string]LocalPoster) []FieldCandidate {
	var out []FieldCandidate
	for _, kind := range fieldsource.LocalKinds {
		lp, ok := locals[kind]
		if !ok {
			continue
		}
		out = append(out, FieldCandidate{
			Source:  fieldsource.ForLocal(kind),
			Value:   fieldsource.LocalToken(kind, lp.Hash),
			FrameAt: lp.FrameAt,
		})
	}
	return out
}

// winnerToDecisionSource maps the winning value's namespace to a decision source so
// an undecided field reports its implicit selection ("file" / "provider:<name>" /
// "manual"). Defaults to "file" when nothing resolved.
func winnerToDecisionSource(items []ResolvedValue) string {
	if len(items) == 0 || len(items[0].Sources) == 0 {
		return fieldsource.File
	}
	return fieldsource.ForNamespace(items[0].Sources[0])
}

// firstNonEmpty returns the first trimmed non-empty value, or "".
func firstNonEmpty(vals []string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

// resolveMerge resolves a set field: the deduplicated union of all sources plus the
// manual source, with per-value provenance. Suppressed values are dropped.
func resolveMerge(gather func(mapping.Source) []string, fc FieldCuration, f mapping.Field) ([]ResolvedValue, string) {
	var order []string            // normkeys, first-seen order
	disp := map[string]string{}   // normkey → display value (first occurrence)
	srcs := map[string][]string{} // normkey → contributing namespaces (ordered, unique)
	manual := map[string]bool{}   // normkey → manual-contributed
	winner := ""

	add := func(raw, ns string) {
		for _, part := range mapping.SplitMulti(raw) {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			nk := normKey(part)
			if fc.Suppress[nk] {
				continue
			}
			if _, ok := disp[nk]; !ok {
				disp[nk] = part
				order = append(order, nk)
			}
			if !slices.Contains(srcs[nk], ns) {
				srcs[nk] = append(srcs[nk], ns)
			}
			if ns == "manual" {
				manual[nk] = true
			}
		}
	}

	for _, src := range f.ParsedSources {
		vals := gather(src)
		if len(vals) == 0 {
			continue
		}
		if winner == "" {
			winner = src.Namespace + ":" + src.Key
		}
		for _, raw := range vals {
			add(raw, src.Namespace)
		}
	}
	for _, mv := range fc.Add {
		add(mv, "manual")
	}

	if len(order) == 0 {
		return nil, ""
	}
	if winner == "" {
		winner = "manual:" + f.Canonical // manual-only field
	}
	items := make([]ResolvedValue, 0, len(order))
	for _, nk := range order {
		items = append(items, ResolvedValue{
			Value:   applyCasing(disp[nk], f.Casing),
			Sources: srcs[nk],
			Manual:  manual[nk],
			NoWrite: fc.NoWrite[nk],
		})
	}
	return items, winner
}

// removedValues lists a merge field's removals for the owner (F30.3g): one entry per
// suppress row, in the spelling it was stored with, sorted case-insensitively. NotSent
// marks a removal nothing would bring back if it were lifted: no source sends it now
// and no manual add holds it.
func removedValues(gather func(mapping.Source) []string, fc FieldCuration, f mapping.Field) []RemovedValue {
	if len(fc.Suppress) == 0 {
		return nil
	}
	sent := map[string]bool{}
	for _, src := range f.ParsedSources {
		for _, raw := range gather(src) {
			for _, part := range mapping.SplitMulti(raw) {
				sent[normKey(part)] = true
			}
		}
	}
	for _, mv := range fc.Add {
		sent[normKey(mv)] = true
	}
	out := make([]RemovedValue, 0, len(fc.Suppress))
	for nk := range fc.Suppress {
		v := fc.SuppressedAs[nk]
		if v == "" {
			v = nk
		}
		out = append(out, RemovedValue{Value: applyCasing(v, f.Casing), NotSent: !sent[nk]})
	}
	slices.SortFunc(out, func(a, b RemovedValue) int {
		return strings.Compare(strings.ToLower(a.Value), strings.ToLower(b.Value))
	})
	return out
}

// applyCasing applies a field's configured output casing (F30, decision #4). Dedup
// is always case-insensitive; this only sets the displayed/written form.
func applyCasing(s, mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "lower":
		return strings.ToLower(s)
	case "upper":
		return strings.ToUpper(s)
	case "title":
		return titleCase(s)
	default: // "" / "preserve"
		return s
	}
}

// titleCase upper-cases the first rune of each whitespace-separated word, leaving
// the remainder untouched so acronyms/mixed-case (e.g. "iMac") survive.
func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

// indexExtra builds a case-insensitive lookup map from ExtraMetadata.
// Returns nil (not an empty map) when extra is empty, avoiding a heap allocation
// in the list-media path where BrowseTitle is always called with nil extra.
func indexExtra(extra []model.ExtraMetadata) map[string][]string {
	if len(extra) == 0 {
		return nil
	}
	m := make(map[string][]string, len(extra))
	for _, e := range extra {
		k := normKey(e.SourceKey)
		m[k] = append(m[k], e.Value)
	}
	return m
}
