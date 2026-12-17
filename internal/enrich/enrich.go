// Package enrich implements the metadata source plugin seam (F22, ADR-033):
// external providers (sidecar containers) speaking a small HTTP/JSON contract
// enrich local entities with data the files don't carry. A provider is "just
// another source" feeding the field layer; its data is stored in a shadow layer
// (repo.entity_enrichment) kept distinct from file-extracted metadata, merged for
// display with provenance.
//
// The package is split so the orchestration (Service) is unit-testable against an
// injected ProviderClient with no network: client.go is the HTTP transport,
// fake.go an in-process implementation, service.go the orchestration over the
// repo, and this file the config registry + wire types.
package enrich

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync/atomic"
	"unicode"

	"gopkg.in/yaml.v3"

	"holodex/internal/model"
	"holodex/internal/registry"
)

// ProtocolVersion is the provider contract major version this build speaks
// (ADR-033 F22.1e). A provider whose /describe reports a different major is
// refused loudly rather than mis-parsed.
const ProtocolVersion = 1

// Source is one configured provider (a sidecar). Declared in metadata-sources.yaml
// — mirroring metadata-mappings.yaml — never compiled in (ADR-033).
type Source struct {
	Name        string   `yaml:"name"`
	BaseURL     string   `yaml:"base_url"`
	EntityTypes []string `yaml:"entity_types"`
	// AssetHosts is the operator-configured CDN host allowlist for asset URLs (ADR-039).
	// The provider's own base_url host is always implicitly allowed. Asset URLs whose
	// host is neither the base host nor in this list are refused.
	AssetHosts []string `yaml:"asset_hosts"`
	Enabled    bool     `yaml:"enabled"`
	// SearchPattern is an optional operator override of this provider's /resolve
	// search-query shape (ADR-080 D2 tier 1, highest precedence — outranks both the
	// provider's own advertised preference and the global default). See query.go for
	// the {name}/{name?} grammar. Validated at config-load time by parse(); an
	// unknown token name drops just this value (logged, provider unaffected).
	SearchPattern string `yaml:"search_pattern"`
	// SendFilename is the operator's per-source deny for hint.filename (ADR-095 D1):
	// `send_filename: false` withholds the media basename from this provider even
	// when its /describe opts into it. A pointer so "unset" is distinguishable from
	// an explicit false — unset means ALLOW. The default is the recall-preserving
	// one on purpose: the deny exists for an operator who doesn't want basenames
	// leaving the box, not as a fleet posture. Read through FilenameAllowed.
	SendFilename *bool `yaml:"send_filename"`
	// RateLimit is the operator's override of the pace Holodex holds its calls to
	// this provider at (ADR-103 D3, tier 1 — outranks the provider's own /describe
	// declaration and the default, the same precedence as SearchPattern). Normalized
	// at config-load time by parse(); a malformed value drops just this key (logged).
	RateLimit *RateLimit `yaml:"rate_limit"`
}

// FilenameAllowed reports whether the operator permits hint.filename for this source
// (ADR-095 D1) — true unless `send_filename: false` was set explicitly.
func (s Source) FilenameAllowed() bool {
	return s.SendFilename == nil || *s.SendFilename
}

// Supports reports whether the source advertises an entity type (case-insensitive).
func (s Source) Supports(entityType string) bool {
	return entityTypesSupport(s.EntityTypes, entityType)
}

// entityTypesSupport reports whether entityType (case-insensitive) is among types —
// the shared check behind both Source.Supports and SourceInfo.Supports.
func entityTypesSupport(types []string, entityType string) bool {
	for _, t := range types {
		if strings.EqualFold(strings.TrimSpace(t), entityType) {
			return true
		}
	}
	return false
}

type fileConfig struct {
	Sources []Source `yaml:"sources"`
	// DefaultSearchPattern is the fleet-wide fallback search-query pattern (ADR-080 D2
	// tier 3), applied to any enabled provider that sets neither its own
	// SearchPattern nor advertises a preferred_search_pattern. Same grammar and
	// config-load validation as Source.SearchPattern.
	DefaultSearchPattern string `yaml:"default_search_pattern"`
}

// Registry is an immutable, parsed provider list (swapped atomically on reload,
// never mutated in place — like the mapping config).
type Registry struct {
	sources        []Source
	defaultPattern string
}

// Empty is the no-providers configuration (the default when no file is present).
func Empty() *Registry { return &Registry{} }

// DefaultSearchPattern returns the global fallback search-query pattern (ADR-080 D2
// tier 3), or "" when unconfigured or invalid.
func (reg *Registry) DefaultSearchPattern() string { return reg.defaultPattern }

// validatedPattern trims pattern and returns it unchanged when empty (no tier
// configured, not an error) or well-formed. A malformed pattern — an unknown token
// name, or anything not a space-joined {name}/{name?} list (ADR-080 D3) — is logged
// and dropped (returns ""), so BuildQuery never has to re-validate or re-warn on
// every render; what named this pattern (e.g. "tmdb.search_pattern") is logged so a
// warning is actionable. log may be nil (tests that don't care about warnings).
func validatedPattern(pattern, what string, log *slog.Logger) string {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" || ValidatePattern(pattern) {
		return pattern
	}
	if log != nil {
		log.Warn("invalid search query pattern, ignoring", "field", what, "pattern", pattern)
	}
	return ""
}

// validatedRateLimit normalizes an operator rate_limit (clamped and logged, or
// dropped when malformed) so the Source carries only a usable value.
func validatedRateLimit(rl *RateLimit, what string, log *slog.Logger) *RateLimit {
	if rl == nil {
		return nil
	}
	out, clamped, ok := rl.Normalize()
	if !ok {
		if log != nil {
			log.Warn("malformed rate_limit, ignoring", "field", what, "rate_limit", *rl)
		}
		return nil
	}
	if clamped && log != nil {
		log.Warn("rate_limit out of range, clamped", "field", what, "declared", *rl, "applied", out)
	}
	return &out
}

func parse(data []byte, log *slog.Logger) (*Registry, error) {
	var fc fileConfig
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return nil, fmt.Errorf("parse metadata sources: %w", err)
	}
	reg := &Registry{defaultPattern: validatedPattern(fc.DefaultSearchPattern, "default_search_pattern", log)}
	for _, s := range fc.Sources {
		s.Name = strings.TrimSpace(s.Name)
		s.BaseURL = strings.TrimSpace(s.BaseURL)
		if s.Name == "" || s.BaseURL == "" {
			continue // skip malformed entries rather than failing the whole load
		}
		s.SearchPattern = validatedPattern(s.SearchPattern, s.Name+".search_pattern", log)
		s.RateLimit = validatedRateLimit(s.RateLimit, s.Name+".rate_limit", log)
		reg.sources = append(reg.sources, s)
	}
	return reg, nil
}

// Load reads the provider registry from path. A missing file yields Empty
// (providers are optional), not an error. log receives config-validation warnings
// (e.g. a malformed search_pattern) and may be nil.
func Load(path string, log *slog.Logger) (*Registry, error) {
	if path == "" {
		return Empty(), nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Empty(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read metadata sources %s: %w", path, err)
	}
	return parse(data, log)
}

// Enabled returns the configured providers that are switched on.
func (reg *Registry) Enabled() []Source {
	out := make([]Source, 0, len(reg.sources))
	for _, s := range reg.sources {
		if s.Enabled {
			out = append(out, s)
		}
	}
	return out
}

// Names returns every declared provider's name, switched on or not: what makes an
// entity linked (F90 P0-1). Switching a provider off stops new fetches, not its links.
func (reg *Registry) Names() []string {
	out := make([]string, 0, len(reg.sources))
	for _, s := range reg.sources {
		out = append(out, s.Name)
	}
	return out
}

// ByName resolves an enabled source by name (case-insensitive). A disabled or
// unknown name returns ok=false — the allowlist that prevents an arbitrary
// base_url from being dialed (ADR-033 F22.2b SSRF guard).
func (reg *Registry) ByName(name string) (Source, bool) {
	name = strings.TrimSpace(name)
	for _, s := range reg.sources {
		if s.Enabled && strings.EqualFold(s.Name, name) {
			return s, true
		}
	}
	return Source{}, false
}

// Store holds the current Registry behind an atomic pointer so reads are
// lock-free and reload (POST /admin/reload-config) swaps atomically — the same
// atomic-swap shape as mapping.Store, plus a held logger (mapping.Store has none)
// so config-validation warnings (e.g. an invalid search_pattern) have somewhere to
// go on both the initial load and every subsequent Reload.
type Store struct {
	path string
	log  *slog.Logger
	cur  atomic.Pointer[Registry]
}

// NewStore loads the initial registry from path (missing file is fine). log receives
// config-validation warnings on load and every subsequent Reload; may be nil.
func NewStore(path string, log *slog.Logger) (*Store, error) {
	s := &Store{path: path, log: log}
	reg, err := Load(path, log)
	if err != nil {
		return nil, err
	}
	s.cur.Store(reg)
	return s, nil
}

// Current returns the live registry; callers treat the result as immutable.
func (s *Store) Current() *Registry { return s.cur.Load() }

// Reload re-reads the config file and swaps it in atomically.
func (s *Store) Reload() error {
	reg, err := Load(s.path, s.log)
	if err != nil {
		return err
	}
	s.cur.Store(reg)
	return nil
}

// ---- provider protocol wire types (ADR-033 F22.1) ----

// Manifest is the provider capability description (`GET /describe`).
type Manifest struct {
	Provider        string   `json:"provider"`
	Version         string   `json:"version"`
	ProtocolVersion int      `json:"protocol_version"`
	EntityTypes     []string `json:"entity_types"`
	IDNamespaces    []string `json:"id_namespaces"`
	Fields          []string `json:"fields"`
	// AssetKinds advertises the asset kinds this provider may return in /enrich assets[].
	// Advisory/display only; Holodex does not gate fetching on it (ADR-039 §2).
	AssetKinds []string `json:"asset_kinds,omitempty"`
	// FieldHints carries optional per-field presentation hints (label / render mode /
	// ordering group) for the provider's advertised *non-canonical* keys (F39,
	// ADR-056), keyed by field key. Additive and forward-compatible: an older Holodex
	// ignores it, and a provider that omits it is unaffected. Hints are untrusted and
	// sanitized on ingest (SanitizeFieldHints); a hint for a canonical or `_`-prefixed
	// key is dropped, and only the render/group vocabulary in internal/registry is
	// honored.
	FieldHints map[string]FieldHint `json:"field_hints,omitempty"`
	// BrandIcon is the provider's optional self-brand icon (ADR-059): one
	// provider-level image URL Holodex downloads, normalizes, self-hosts, and shows in
	// place of the repeated "from <provider>" provenance text. Additive/forward-
	// compatible (an older Holodex ignores it; a provider that omits it is unaffected).
	// A pointer so an absent key (drop any cached icon) is distinguishable from an empty
	// object. The URL is fetched through the same ADR-039 asset perimeter as portraits.
	BrandIcon *IconRef `json:"brand_icon,omitempty"`
	// PreferredSearchPattern is the provider's advertised /resolve search-query shape
	// (ADR-080 D2 tier 2, FR2): a {name}/{name?} pattern over studio/title/performers/
	// year (query.go), consulted only when the operator has set no search_pattern
	// override for this provider. Additive/forward-compatible: an older provider that
	// omits it, or an older Holodex that doesn't parse it, both work unchanged — no
	// protocol version bump. Untrusted provider input; validated (ValidatePattern) and
	// cached by the Service on every /describe, same posture as FieldHints/BrandIcon.
	PreferredSearchPattern string `json:"preferred_search_pattern,omitempty"`
	// RateLimit is the pace the provider asks Holodex to hold all its calls at
	// (ADR-103 D3, tier 2; contract §4.13). Consulted only when the operator has set
	// no rate_limit override for this provider. Additive/forward-compatible, same
	// posture as PreferredSearchPattern. Untrusted provider input: normalized
	// (clamped, or dropped when malformed) and cached by the Service on every
	// /describe. A pointer so an absent key is distinguishable from a partial object.
	RateLimit *RateLimit `json:"rate_limit,omitempty"`
	// LinkTemplates lets a provider declare how a namespace-qualified external id
	// becomes an outbound link (HOLODEX-266, ADR-083 D2): namespace -> entity kind ->
	// URL template containing exactly one "{id}" placeholder, e.g. {"imdb": {"video":
	// "https://www.imdb.com/title/{id}/", "person": "https://www.imdb.com/name/{id}/"}}.
	// Additive/forward-compatible, same posture as FieldHints/PreferredSearchPattern:
	// an older provider that omits it, or an older Holodex that doesn't parse it, both
	// work unchanged. Keyed by namespace rather than provider because a namespace is a
	// shared identity space across providers (ADR-055 D2) — the link a namespace
	// resolves to is provider-independent, so on conflict whichever provider's
	// /describe was read most recently wins that namespace's row. A namespace's
	// display LABEL (e.g. "IMDb") is deliberately NOT carried here either, for the
	// same reason: it comes from a small Holodex-owned namespace lookup in the api
	// package, not a provider declaration, since a value's namespace can differ from
	// whichever provider matched/emitted it (TMDB emits "imdb:"-namespaced ids).
	// Untrusted provider input; validated (ValidateLinkTemplate) and cached by the
	// Service on every /describe, same posture as FieldHints/PreferredSearchPattern.
	LinkTemplates map[string]map[string]string `json:"link_templates,omitempty"`
	// ResolveHints is the provider's opt-in to ADR-095's structured /resolve hints —
	// any of ResolveHintFields / ResolveHintFilename. Holodex sends hint.fields only to
	// a provider that lists "fields", hint.filename only to one that lists "filename",
	// and hint.query_source with either; a provider that omits the key receives a
	// request byte-identical to pre-ADR-095 (§2.3 promises nothing about unknown
	// request keys, so this is the only honest way to add them without a protocol
	// bump). Unknown entries are ignored — same additive posture as FieldHints /
	// PreferredSearchPattern. Video only; gated in Service.Resolve (gateHint).
	ResolveHints []string `json:"resolve_hints,omitempty"`
}

// IconRef is a single provider-level image reference — currently only the brand icon
// (ADR-059). Separate from Asset (which carries a per-entity Kind) because a brand icon
// belongs to the provider, not to any entity or external_id.
type IconRef struct {
	URL string `json:"url"`
}

// FieldHint is one provider-advertised presentation hint for a non-canonical field
// (F39, ADR-056). Every field is optional; absent/invalid values fall back to safe
// defaults (title-cased label, text render, extended group, order 0).
type FieldHint struct {
	Label  string `json:"label,omitempty"`
	Render string `json:"render,omitempty"`
	Group  string `json:"group,omitempty"`
	Order  int    `json:"order,omitempty"`
}

// maxHintLabelLen bounds an untrusted provider-supplied label (F39). Field values
// are capped at maxFieldLen; a label is a short display string, capped tighter.
const maxHintLabelLen = 64

// SanitizeFieldHints coerces an untrusted /describe.field_hints map to storable,
// display-safe hints (F39, ADR-056): it drops hints for canonical or `_`-prefixed
// keys (a provider may not relabel a canonical field, and reserved sidecars never
// display), strips control characters and caps the label, and normalizes the render
// mode and ordering group to the known vocabulary. Returns nil when nothing survives.
func SanitizeFieldHints(in map[string]FieldHint) map[string]FieldHint {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]FieldHint, len(in))
	for key, h := range in {
		k := strings.ToLower(strings.TrimSpace(key))
		if k == "" || strings.HasPrefix(k, model.InternalFieldPrefix) || registry.IsKnown(k) {
			continue // reserved sidecar, or canonical (registry owns it) — hint is inert
		}
		out[k] = FieldHint{
			Label:  sanitizeHintLabel(h.Label),
			Render: registry.NormalizeDisplay(h.Render),
			Group:  registry.NormalizeGroup(h.Group),
			Order:  h.Order,
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// SanitizeFieldLabel exposes the F39 label sanitizer for the in-app field-promotion
// ingest (F44, ADR-062): an owner-supplied promotion label is owner-authored but still
// bounded and control-char-stripped on the way in (defense in depth), sharing one
// sanitizer with the provider-hint path so the two stay in lockstep.
func SanitizeFieldLabel(s string) string { return sanitizeHintLabel(s) }

// sanitizeHintLabel strips control characters (collapsing to spaces), trims, and
// caps a provider-supplied label. Rendering escapes it, so this only bounds size and
// removes control noise.
func sanitizeHintLabel(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	if len(s) > maxHintLabelLen {
		s = strings.TrimSpace(s[:maxHintLabelLen])
	}
	return s
}

// Hint is the identity input to a resolve call: embedded external ids (the
// deterministic path) and/or a free-text name query (the fallback).
//
// Fields, Filename and QuerySource are ADR-095's structured hints (video only).
// Callers populate them unconditionally; Service.Resolve gates each against the
// provider's /describe.resolve_hints opt-in and the operator's Source.SendFilename
// deny (gateHint) before anything reaches the wire, so a provider that did not ask
// receives exactly the pre-ADR-095 request.
type Hint struct {
	Query       string   `json:"query,omitempty"`
	ExternalIDs []string `json:"external_ids,omitempty"`
	// Fields carries the video's RESOLVED values (post-decision, post-curation) for
	// the SearchFieldKeys vocabulary, /enrich-shaped ({canonical: [values…]}), as-is —
	// no sanitizer, no redundancy filtering, every surviving value (no performersCap):
	// the point of structure is that the provider decides what to use (D2).
	Fields map[string][]string `json:"fields,omitempty"`
	// Filename is the media basename verbatim — extension, brackets, parens and
	// commas intact, never a directory component (D3). The one input a written-back
	// wrong match cannot poison: Holodex never renames media.
	Filename string `json:"filename,omitempty"`
	// QuerySource is QuerySourcePattern when Query is Holodex's own ADR-080 render and
	// QuerySourceUser when the owner typed it — derived server-side, never trusted
	// from the client (D4).
	QuerySource string `json:"query_source,omitempty"`
	// ParseID asks Service.Resolve to read Query as one provider ID first (F96): set
	// only for owner-typed picker text, never a seeded or swept query (RD1). Never on
	// the wire.
	ParseID bool `json:"-"`
}

// Hint.QuerySource values (ADR-095 D4).
const (
	QuerySourcePattern = "pattern"
	QuerySourceUser    = "user"
)

// ResolveResult is a provider's `POST /resolve` reply: the ranked candidates plus,
// optionally, the upstream queries it actually issued (ADR-095 D6, contract §2.3).
// Searched is nil when the provider omitted the key — callers render nothing, not an
// empty slot. Not gated by resolve_hints: the decoder ignores unknown response keys,
// so a provider may emit it before Holodex reads it.
type ResolveResult struct {
	Candidates []Candidate `json:"candidates"`
	Searched   []string    `json:"searched,omitempty"`
}

// Candidate is one ranked match from `POST /resolve`. Confidence stays
// provider-native and non-normalized (ADR-033 §2.3). AutoApply is set once in
// sanitizeCandidates (see StrongMatchThreshold) — every other consumer, in this
// package and the frontend, reads AutoApply rather than re-deriving it.
type Candidate struct {
	ExternalID     string  `json:"external_id"`
	Namespace      string  `json:"namespace"`
	Label          string  `json:"label"`
	Confidence     float64 `json:"confidence"`
	Disambiguation string  `json:"disambiguation,omitempty"`
	AutoApply      bool    `json:"auto_apply"`
	// ProfileURL is an optional provider-supplied link to its own page for this
	// candidate (e.g. a TMDB person/company page), rendered as "view source ↗" in
	// the picker (F47, RD6/P1-1). sanitizeCandidates drops anything that isn't
	// http(s) before this ever reaches an API response — it becomes an `href`.
	ProfileURL string `json:"profile_url,omitempty"`
	// Detail is the provider's optional per-record summary (F61, contract §2.3):
	// short verbatim lines the picker reveals behind a toggle so the owner can tell
	// apart same-label candidates (one release catalogued once per outlet).
	// Presentation only — never stored, never written back; the only durable trace
	// is the auto-applied candidate's lines on the unattended resolve entry
	// (RecordSearched). sanitizeCandidates bounds it (sanitizeDetail); nil when the
	// provider omitted the key or sent [].
	Detail []string `json:"detail,omitempty"`
	// ImageURL is the provider's optional list-row thumbnail for this candidate
	// (F64, contract §2.3): a portrait, poster, or logo the picker renders in a
	// fixed 2:3 slot. Rendered by the owner's browser, never fetched or stored —
	// so sanitizeCandidates keeps it only when its host passes the same
	// asset-host allowlist that gates a render:image_url field (ADR-056/ADR-039);
	// anything else is cleared and the row falls back to a monogram.
	ImageURL string `json:"image_url,omitempty"`
}

// StrongMatchThreshold is the auto-apply confidence cutoff (ADR-066 D1) — the sole
// source of truth for Candidate.AutoApply, computed once in sanitizeCandidates.
const StrongMatchThreshold = 0.85

// SingleStrongMatch reports the sole candidate an auto-apply should apply (ADR-066 D1):
// exactly one candidate with AutoApply=true. Zero, or two-or-more, strong candidates
// return ok=false — ambiguity always stops at the owner. Callers must pass candidates
// that already went through sanitizeCandidates (every h.enrich.Resolve result does).
func SingleStrongMatch(cands []Candidate) (Candidate, bool) {
	var strong Candidate
	n := 0
	for _, c := range cands {
		if c.AutoApply {
			strong = c
			n++
		}
	}
	if n == 1 {
		return strong, true
	}
	return Candidate{}, false
}

// EnrichResult is the payload of `POST /enrich`: canonical field -> value(s), and
// optional asset URLs. For a person, image assets are fetched through the SSRF-guarded
// asset client and stored as person images (F25, ADR-038/039). For a video, People
// carries structured cast/crew credits (F32, contract §4.5) alongside the flat
// actors/director text in Fields.
type EnrichResult struct {
	Fields map[string][]string `json:"fields"`
	Assets []Asset             `json:"assets,omitempty"`
	People []ProviderPerson    `json:"people,omitempty"`
}

// ProviderPerson is one entry in a video enrich response's structured `people[]`
// credits (contract §4.5, F32) — a cast/crew member with a stable provider identity
// and an optional headshot, consumed alongside the flat actors/director fields. Name
// is display-only, never an identity key (ADR-055); ExternalID is the required,
// namespace-qualified identity a credit without one is refused for, not name-matched.
type ProviderPerson struct {
	Name       string `json:"name"`
	Role       string `json:"role"`
	ExternalID string `json:"external_id"`
	Order      int    `json:"order,omitempty"`
	Headshot   *Asset `json:"headshot,omitempty"`
}

// Asset is a binary the provider can supply (e.g. a portrait). Kind maps to a
// person-image role via assetRoleFor (F25); an unknown kind is skipped.
type Asset struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

// ProviderClient is the transport-agnostic provider contract. The HTTP client
// (client.go) is the production impl; tests inject a fake.
type ProviderClient interface {
	Describe(ctx context.Context) (Manifest, error)
	Resolve(ctx context.Context, entityType string, hint Hint) (ResolveResult, error)
	Enrich(ctx context.Context, entityType, externalID string) (EnrichResult, error)
}
