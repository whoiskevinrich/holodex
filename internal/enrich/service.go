package enrich

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"holodex/internal/filmimage"
	"holodex/internal/model"
	"holodex/internal/registry"
	"holodex/internal/repo"
)

// Untrusted-response caps (ADR-033 F22.9b). Provider data is bounded before it is
// stored or displayed so a hostile/buggy provider can't inject huge or malformed
// values into the library.
const (
	maxFieldLen       = 4096
	maxValuesPerField = 50
	maxFields         = 40
	maxCandidates     = 25
)

// EnrichRepo is the shadow-store subset the service needs (satisfied by *repo.Repo).
type EnrichRepo interface {
	UpsertEnrichment(ctx context.Context, entityType string, entityID int64, provider, externalID string, fields map[string][]string) error
	EnrichmentForEntity(ctx context.Context, entityType string, entityID int64) ([]repo.EnrichmentRow, error)
	MatchExternalID(ctx context.Context, entityType string, entityID int64, provider string) (string, bool, error)
	// AttachExternalID records the adopted provider id as the entity's identity row
	// (entity_external_ids, ADR-096 D2) for person/studio/tag/film — never video.
	AttachExternalID(ctx context.Context, entityType string, entityID int64, externalID string) error
	DeleteEnrichmentByProvider(ctx context.Context, entityType string, entityID int64, provider string) (int64, error)
	// EnrichmentDismissed reports the owner's durable "not matched" verdict for a
	// pair (F47 RD4) — the guard RefreshPair consults before ever dialing a provider
	// again for it.
	EnrichmentDismissed(ctx context.Context, entityType string, entityID int64, provider string) (bool, error)
	// RecordJobRun appends an enrich pass to the activity history (F22.6b). Best
	// effort — a recording failure never fails the enrichment.
	RecordJobRun(ctx context.Context, run model.JobRun) error
	// ReplaceProviderFieldHints persists a provider's advertised non-canonical render
	// hints (F39, ADR-056), refreshed whenever /describe is read. Best effort — a
	// persistence failure never fails the provider action.
	ReplaceProviderFieldHints(ctx context.Context, provider string, hints []repo.ProviderFieldHint) error
	// ProviderFieldHints reads every stored hint, keyed by provider then field key —
	// the source for the Service's in-memory cache the read path consults (F39).
	ProviderFieldHints(ctx context.Context) (map[string]map[string]repo.ProviderFieldHint, error)
	// ReplaceProviderLinkTemplates persists a provider's advertised outbound-link
	// templates (HOLODEX-266, ADR-083 D2), refreshed whenever /describe is read. Best
	// effort — a persistence failure never fails the provider action.
	ReplaceProviderLinkTemplates(ctx context.Context, provider string, templates []repo.ProviderLinkTemplate) error
	// ProviderLinkTemplates reads every stored template, keyed by namespace then
	// entity kind — the source for the Service's in-memory cache the read path
	// consults to build outbound badge links (HOLODEX-266, ADR-083 D2).
	ProviderLinkTemplates(ctx context.Context) (map[string]map[string]string, error)
	// ResolveOrCreatePeopleByExternalID resolves-or-creates a Person per (name,
	// external_id) credit in one transaction (F32, ADR-055) — the identity step a
	// video's people[] consumption performs before headshot download and before
	// RelinkVideoPeople's later name-based reconcile runs. Returns person id keyed
	// by external_id.
	ResolveOrCreatePeopleByExternalID(ctx context.Context, credits []repo.PersonCredit) (map[string]int64, error)
	// ApplyProviderAliases writes a provider's alternate names into the identity spine
	// (HOLODEX-306, ADR-088 D3/D5), returning the ones another entity already holds.
	// Best effort — a name conflict must never fail the enrichment around it.
	ApplyProviderAliases(ctx context.Context, entityType string, entityID int64, source string, names []string) ([]repo.SkippedAlias, error)
	// DeleteProviderAliases and DetachExternalID undo ApplyProviderAliases and
	// AttachExternalID when a person's provider is cleared or rematched (HOLODEX-610).
	DeleteProviderAliases(ctx context.Context, entityType string, entityID int64, source string) error
	DetachExternalID(ctx context.Context, entityType string, entityID int64, externalID string) error
}

// ImageSink stores a downloaded, normalized provider asset as an image for an
// entity (F25, ADR-038; entity-generic since F51/ADR-079, widened to Film by
// F56/ADR-086). It is satisfied by an adapter over
// personimage/studioimage/filmimage + the repo, wired in main; nil disables asset
// download (the v1-without-images path). Kept an interface so the enrich package
// needn't import personimage/studioimage/filmimage/repo for the image write and so
// tests can assert what would be stored with no disk. entityType is one of
// model.EnrichEntityPerson / model.EnrichEntityStudio / model.EnrichEntityFilm — the
// adapter dispatches on it to the right table/disk root; Person's behavior is
// unchanged by this widening.
type ImageSink interface {
	// StoreAsset normalizes raw image bytes (metadata strip) and stores them under the
	// given role for an entity, recording provenance (provider + externalID) and the
	// upstream asset URL (for delete-suppression, F25/ADR-043 — person only; a studio
	// has no suppression store). overCap, set for an owner/admin enrichment run
	// (HOLODEX-174), lets a person gallery 'extra' bypass repo.GalleryCap the same way
	// an owner's manual "Add anyway" upload does; studio roles are all core, so overCap
	// has no effect there.
	StoreAsset(ctx context.Context, entityType string, entityID int64, role, provider, externalID, url string, raw []byte, overCap bool) error
	// StoreAssetIfAbsent stores under a core role only when that slot is currently empty
	// (no-op otherwise), so a person poster can be seeded from the headshot portrait
	// without clobbering an existing owner/provider image (F25.29). Person-only — the
	// adapter errors on any other entity type.
	StoreAssetIfAbsent(ctx context.Context, entityType string, entityID int64, role, provider, externalID, url string, raw []byte) error
	// SuppressedAssetURLs returns asset URLs the owner deleted for this entity, so a
	// re-enrich skips re-adding them (F25, ADR-043). A studio has no gallery/suppression
	// store and always returns an empty set — deleting a core slot simply empties it.
	SuppressedAssetURLs(ctx context.Context, entityType string, entityID int64) (map[string]struct{}, error)
	// LockedCoreRoles returns the core roles the owner set by hand (upload/promoted for
	// a person; upload for a studio, which has no promote), which enrichment must never
	// overwrite (F33/ADR-049, generalized to studio by F51/ADR-079). An empty or
	// provider-set slot is absent from the set and stays refreshable.
	LockedCoreRoles(ctx context.Context, entityType string, entityID int64) (map[string]struct{}, error)
	// ExistingAssetURLs returns asset URLs already stored for this entity, so a gallery
	// asset whose URL we already hold is skipped before any download (F34/ADR-050 URL
	// fast-path). The content-hash check (in StoreAsset) remains the authoritative
	// guard for the same image under a different URL. Always empty for a studio (no
	// gallery to dedup against).
	ExistingAssetURLs(ctx context.Context, entityType string, entityID int64) (map[string]struct{}, error)
	// RemoveProviderAssets deletes every image a provider's enrichment stored for an
	// entity, rows and files, keeping the owner's uploads and promotions (HOLODEX-610).
	// Person only; a no-op for every other entity type.
	RemoveProviderAssets(ctx context.Context, entityType string, entityID int64, provider string) error
}

// Service orchestrates on-demand enrichment (ADR-033). It is the only thing that
// dials a provider, and only from an explicit owner action — there is no
// scheduler and no enrich-on-scan (F22.6); opening a person's page is the one action
// that isn't a click (F22.6c). newClient is injectable so tests run against a fake with
// no network.
type Service struct {
	store       *Store
	repo        EnrichRepo
	log         *slog.Logger
	newClient   func(Source) ProviderClient
	images      ImageSink // F25 asset download; nil = disabled
	newAssetGet func(Source) assetFetcher
	// fieldHints caches the persisted provider render hints (F39, ADR-056) behind an
	// atomic pointer — lazily loaded and refreshed on /describe, so the visitor read
	// path never queries the table (mirrors the mapping/registry store idiom).
	fieldHints atomic.Pointer[map[string]map[string]repo.ProviderFieldHint]
	// preferredPatterns caches each provider's most-recently-observed /describe
	// preferred_search_pattern (ADR-080 D2 tier 2, FR2), keyed by provider name.
	// Refreshed opportunistically alongside fieldHints on every owner-initiated
	// resolve/enrich (verifiedClient already calls Describe for the protocol-version
	// check, so this piggybacks on an existing round trip — no new outbound call).
	// Unlike fieldHints there is no DB table: this tier is a "nice to have, works out
	// of the box once warmed" bonus over the FR1/FR3 operator-default/sanitized-floor
	// tiers, which have no dependency on it — an empty cache (e.g. right after a
	// restart, before any owner has acted on this provider) simply falls through to
	// them, exactly as if the provider advertised nothing.
	preferredPatterns atomic.Pointer[map[string]string]
	// describedLimits caches each provider's most-recently-observed, normalized
	// /describe rate_limit (ADR-103 D3 tier 2), keyed by provider name — the same
	// in-memory, warmed-on-/describe posture as preferredPatterns.
	describedLimits atomic.Pointer[map[string]RateLimit]
	// pacers holds one token bucket per provider name (ADR-103 D1), created on first
	// use and never re-created, so tokens and an active 429 pause survive a
	// reload-config. Guarded by pacersMu; the pacer itself is safe for concurrent use.
	pacers   map[string]*pacer
	pacersMu sync.Mutex
	// linkTemplates caches the persisted provider outbound-link templates
	// (HOLODEX-266, ADR-083 D2) behind an atomic pointer, keyed by namespace then
	// entity kind — lazily loaded and refreshed on /describe. Unlike
	// preferredPatterns this IS backed by a DB table (provider_link_templates,
	// mirroring fieldHints): a person/studio badge is visitor-visible, unrelated to
	// any owner action, so its link must survive a restart rather than resetting to
	// the degraded no-link state until an owner happens to act again.
	linkTemplates atomic.Pointer[map[string]map[string]string]
	// linkTemplatesMu serializes persistLinkTemplates's write-then-reload sequence.
	// Without it, two providers' concurrent /describe calls (e.g. the owner's "Refresh
	// All") can interleave their unlocked reload SELECTs and atomic.Pointer.Store
	// calls out of commit order, losing one provider's templates from the cache even
	// though the DB has both.
	linkTemplatesMu sync.Mutex
	// afterPersonStored runs once a person's fetched fields are stored (F100).
	afterPersonStored func(ctx context.Context, personID int64)
}

// assetFetcher is the SSRF-guarded asset transport (satisfied by *AssetClient);
// injectable so tests fetch from an httptest server without a real provider host.
type assetFetcher interface {
	Fetch(ctx context.Context, rawURL string) ([]byte, error)
}

// NewService wires the enrichment service over the provider registry and the
// shadow store. The default client is the HTTP transport.
func NewService(store *Store, r EnrichRepo, log *slog.Logger) *Service {
	return &Service{
		store:       store,
		repo:        r,
		log:         log,
		newClient:   func(s Source) ProviderClient { return newHTTPClient(s) },
		newAssetGet: func(s Source) assetFetcher { return newAssetClient(s) },
	}
}

// SetImageSink wires entity image asset download (F25, ADR-038; entity-generic since
// F51, ADR-079). With a sink set, a person or studio enrich run that returns image
// assets fetches and stores them; without one, assets are ignored (the field-only
// path). Called once at startup.
func (s *Service) SetImageSink(sink ImageSink) { s.images = sink }

// SetAfterPersonStored wires what runs each time a provider's answer for a person is
// stored. Every enrich and refresh goes through it, the background sweep's too. Called once
// at startup before serving.
func (s *Service) SetAfterPersonStored(fn func(ctx context.Context, personID int64)) {
	s.afterPersonStored = fn
}

// NewServiceWithClient is NewService with an injected client factory — used by
// tests and a future in-process provider to run with no network.
func NewServiceWithClient(store *Store, r EnrichRepo, log *slog.Logger, newClient func(Source) ProviderClient) *Service {
	s := NewService(store, r, log)
	s.newClient = newClient
	return s
}

// Store exposes the provider registry store so the reload endpoint can swap it
// atomically alongside the mapping config (F22.2d).
func (s *Service) Store() *Store { return s.store }

// ImageURLAllowed reports whether a provider-hinted image_url value may render as an
// <img> — i.e. its host is on that provider's asset-host allowlist (base_url host or
// an operator asset_hosts entry, ADR-039). Used by F39 auto-registration to gate an
// image_url render mode; a disallowed value falls back to text. An unknown/disabled
// provider is not allowed.
func (s *Service) ImageURLAllowed(provider, rawURL string) bool {
	src, ok := s.store.Current().ByName(provider)
	if !ok {
		return false
	}
	return assetHostAllowed(src, rawURL)
}

// SourceInfo is the registry view the SPA needs to offer enrich actions (no
// base_url or secrets — F22.9d).
type SourceInfo struct {
	Name        string   `json:"name"`
	EntityTypes []string `json:"entity_types"`
}

// Supports reports whether this provider advertises an entity type (case-insensitive)
// — used by refresh-all (ADR-066 RD8) to fan out over only the providers that
// actually apply to the entity being refreshed.
func (si SourceInfo) Supports(entityType string) bool {
	return entityTypesSupport(si.EntityTypes, entityType)
}

// Sources lists the enabled providers (names + entity types only).
func (s *Service) Sources() []SourceInfo {
	srcs := s.store.Current().Enabled()
	out := make([]SourceInfo, 0, len(srcs))
	for _, src := range srcs {
		out = append(out, SourceInfo{Name: src.Name, EntityTypes: src.EntityTypes})
	}
	return out
}

// client resolves an enabled provider by name (the SSRF allowlist) and returns a
// client for it. An unknown/disabled name is an error, never a dialed URL.
func (s *Service) client(provider string) (Source, ProviderClient, error) {
	src, ok := s.store.Current().ByName(provider)
	if !ok {
		return Source{}, nil, fmt.Errorf("unknown provider %q", provider)
	}
	return src, s.paced(provider, s.newClient(src)), nil
}

// paced wraps a provider client with its pacer (ADR-103 D1). The limit closure is
// re-evaluated on every admission, so a changed yaml or /describe value applies on
// the next call.
func (s *Service) paced(provider string, c ProviderClient) ProviderClient {
	s.pacersMu.Lock()
	p, ok := s.pacers[provider]
	if !ok {
		if s.pacers == nil {
			s.pacers = map[string]*pacer{}
		}
		p = newPacer(provider, s.rateLimitFor(provider))
		s.pacers[provider] = p
	}
	s.pacersMu.Unlock()
	return &pacedClient{inner: c, p: p, limit: func() RateLimit { return s.rateLimitFor(provider) }}
}

// rateLimitFor resolves a provider's pace with ADR-103 D3's precedence: operator
// yaml rate_limit → the provider's cached /describe declaration → DefaultRateLimit.
// Every tier is already normalized, so the result is always in range.
func (s *Service) rateLimitFor(provider string) RateLimit {
	if src, ok := s.store.Current().ByName(provider); ok && src.RateLimit != nil {
		return *src.RateLimit
	}
	if p := s.describedLimits.Load(); p != nil {
		if rl, ok := (*p)[provider]; ok {
			return rl
		}
	}
	return DefaultRateLimit
}

// verifyProtocol refuses a provider whose contract major version this build does
// not speak (F22.1e) — fail loud, don't mis-parse.
func verifyProtocol(m Manifest) error {
	if m.ProtocolVersion != ProtocolVersion {
		return fmt.Errorf("provider protocol v%d unsupported (need v%d)", m.ProtocolVersion, ProtocolVersion)
	}
	return nil
}

// verifiedClient resolves an enabled provider (the SSRF allowlist), checks it
// supports the entity type, and verifies its protocol version — the shared
// preamble for every provider action. The Source and the just-fetched Manifest come
// back with the client so Resolve can gate ADR-095's structured hints against the
// provider's current opt-in rather than a cache that may not be warm yet.
func (s *Service) verifiedClient(ctx context.Context, provider, entityType string) (Source, ProviderClient, Manifest, error) {
	src, c, err := s.client(provider)
	if err != nil {
		return Source{}, nil, Manifest{}, err
	}
	if !src.Supports(entityType) {
		return Source{}, nil, Manifest{}, fmt.Errorf("provider %q does not support %q", provider, entityType)
	}
	m, err := c.Describe(ctx)
	if err != nil {
		return Source{}, nil, Manifest{}, err
	}
	if err := verifyProtocol(m); err != nil {
		return Source{}, nil, Manifest{}, err
	}
	s.persistFieldHints(ctx, provider, m)
	s.persistPreferredPattern(provider, m)
	s.persistRateLimit(provider, m)
	s.persistLinkTemplates(ctx, provider, m)
	return src, c, m, nil
}

// DescribeProvider fetches and protocol-verifies a provider's /describe manifest
// (ADR-059) — the accessor the provider-icon relink uses to read `brand_icon` without
// running a resolve/enrich. An unknown/disabled provider is an error, never a dialed
// URL (the SSRF allowlist). Does not persist field hints; icon relink is a boot /
// config-reload concern, not part of the owner enrich hot path. It does cache the
// provider's rate_limit declaration (ADR-103 D3) — that one is a boot concern.
func (s *Service) DescribeProvider(ctx context.Context, provider string) (Manifest, error) {
	_, c, err := s.client(provider)
	if err != nil {
		return Manifest{}, err
	}
	m, err := c.Describe(ctx)
	if err != nil {
		return Manifest{}, err
	}
	if err := verifyProtocol(m); err != nil {
		return Manifest{}, err
	}
	// The traffic contract is re-read on every /describe, boot and reload included
	// (§4.13), so a declared pace is live before any owner acts on the provider.
	s.persistRateLimit(provider, m)
	return m, nil
}

// FieldHints returns the cached provider render-hint map (F39, ADR-056), keyed by
// provider then field key. It is lazily loaded from the store on first use and
// refreshed whenever /describe is persisted, so the visitor read path never queries
// the table. Nil-safe for callers; the map is treated as immutable.
func (s *Service) FieldHints(ctx context.Context) map[string]map[string]repo.ProviderFieldHint {
	if p := s.fieldHints.Load(); p != nil {
		return *p
	}
	return s.reloadFieldHints(ctx)
}

// reloadFieldHints reads the hint table and swaps it into the cache atomically. A
// read error logs and caches an empty map (auto-registration then falls back to the
// title-case floor) rather than failing the page.
func (s *Service) reloadFieldHints(ctx context.Context) map[string]map[string]repo.ProviderFieldHint {
	m, err := s.repo.ProviderFieldHints(ctx)
	if err != nil {
		s.log.Warn("load provider field hints", "err", err)
		m = map[string]map[string]repo.ProviderFieldHint{}
	}
	s.fieldHints.Store(&m)
	return m
}

// persistFieldHints refreshes the stored non-canonical render hints for a provider
// from its /describe manifest (F39, ADR-056). /describe is read on every owner
// resolve/enrich, so the write is skipped when the provider's hints are unchanged
// from the cache — avoiding writeMu contention on a no-op. Best effort: a failure
// logs and is swallowed so it never blocks the owner's action.
func (s *Service) persistFieldHints(ctx context.Context, provider string, m Manifest) {
	sanitized := SanitizeFieldHints(m.FieldHints)
	desired := make(map[string]repo.ProviderFieldHint, len(sanitized))
	hints := make([]repo.ProviderFieldHint, 0, len(sanitized))
	for key, h := range sanitized {
		ph := repo.ProviderFieldHint{FieldKey: key, Label: h.Label, Render: h.Render, Group: h.Group, Order: h.Order}
		desired[key] = ph
		hints = append(hints, ph)
	}
	if cur := s.fieldHints.Load(); cur != nil && maps.Equal((*cur)[provider], desired) {
		return // unchanged since the last /describe — no write needed
	}
	if err := s.repo.ReplaceProviderFieldHints(ctx, provider, hints); err != nil {
		s.log.Warn("persist provider field hints", "provider", provider, "err", err)
		return
	}
	s.reloadFieldHints(ctx) // reflect the new state in the cache
}

// persistPreferredPattern refreshes the in-memory cache of a provider's advertised
// preferred_search_pattern from its /describe manifest (ADR-080 D2 tier 2, FR2). An
// invalid pattern (ValidatePattern) is logged and treated as absent — untrusted
// provider input never reaches BuildQuery unvalidated. An absent/empty value clears
// any previously cached one (a provider that stops advertising a preference falls
// back to the lower tiers, same as one that never did).
func (s *Service) persistPreferredPattern(provider string, m Manifest) {
	cur := map[string]string{}
	if p := s.preferredPatterns.Load(); p != nil {
		cur = maps.Clone(*p)
	}
	pattern := strings.TrimSpace(m.PreferredSearchPattern)
	switch {
	case pattern == "":
		delete(cur, provider)
	case !ValidatePattern(pattern):
		s.log.Warn("invalid preferred_search_pattern, ignoring", "provider", provider, "pattern", pattern)
		delete(cur, provider)
	default:
		cur[provider] = pattern
	}
	s.preferredPatterns.Store(&cur)
}

// persistRateLimit refreshes the in-memory cache of a provider's advertised
// rate_limit from its /describe manifest (ADR-103 D3 tier 2). Out-of-range values
// are clamped and logged; a malformed object is logged and treated as absent; an
// absent key clears any previously cached one (the provider falls back to the
// default, same as one that never declared).
func (s *Service) persistRateLimit(provider string, m Manifest) {
	cur := map[string]RateLimit{}
	if p := s.describedLimits.Load(); p != nil {
		cur = maps.Clone(*p)
	}
	if rl := validatedRateLimit(m.RateLimit, provider+"./describe.rate_limit", s.log); rl != nil {
		cur[provider] = *rl
	} else {
		delete(cur, provider)
	}
	s.describedLimits.Store(&cur)
}

// PreferredSearchPattern returns provider's last-observed, validated /describe
// preferred_search_pattern, if any owner action has warmed the cache for it since
// boot (ADR-080 D2 tier 2). ok is false when nothing is cached yet — callers fall
// through to the next precedence tier exactly as if the provider advertised nothing.
func (s *Service) PreferredSearchPattern(provider string) (pattern string, ok bool) {
	p := s.preferredPatterns.Load()
	if p == nil {
		return "", false
	}
	pattern, ok = (*p)[provider]
	return pattern, ok
}

// reloadLinkTemplates reads the link-template table and swaps it into the cache
// atomically (HOLODEX-266, ADR-083 D2). A read error logs and keeps the last
// known-good cache (falling back to an empty map only if nothing has ever loaded
// successfully) rather than wiping every provider's badges to the degraded no-link
// state over one transient read failure.
func (s *Service) reloadLinkTemplates(ctx context.Context) map[string]map[string]string {
	m, err := s.repo.ProviderLinkTemplates(ctx)
	if err != nil {
		s.log.Warn("load provider link templates", "err", err)
		if p := s.linkTemplates.Load(); p != nil {
			return *p
		}
		return map[string]map[string]string{}
	}
	s.linkTemplates.Store(&m)
	return m
}

// persistLinkTemplates refreshes the stored outbound-link templates for a provider
// from its /describe manifest (HOLODEX-266, ADR-083 D2). Mirrors persistFieldHints's
// delete-then-insert-under-one-provider write, but always writes rather than
// skipping on an unchanged-since-last-describe check: fieldHints' skip compares
// against its own provider-partitioned cache, but linkTemplates is cached by
// namespace (not provider, per ADR-055 D2 — see the struct field comment), so a
// cheap per-provider diff isn't available the same way. Owner-triggered /describe
// calls are low-frequency, so the extra write is an acceptable trade for the
// simpler cache shape. Best effort: a failure logs and is swallowed so it never
// blocks the owner's action.
//
// The write and the reload that follows it are held under linkTemplatesMu so two
// providers' concurrent calls (e.g. "Refresh All") can't interleave their reload
// reads out of commit order and lose one provider's templates from the cache.
func (s *Service) persistLinkTemplates(ctx context.Context, provider string, m Manifest) {
	sanitized := SanitizeLinkTemplates(m.LinkTemplates)
	var templates []repo.ProviderLinkTemplate
	for namespace, byKind := range sanitized {
		for kind, tmpl := range byKind {
			templates = append(templates, repo.ProviderLinkTemplate{Namespace: namespace, EntityType: kind, Template: tmpl})
		}
	}
	s.linkTemplatesMu.Lock()
	defer s.linkTemplatesMu.Unlock()
	if err := s.repo.ReplaceProviderLinkTemplates(ctx, provider, templates); err != nil {
		s.log.Warn("persist provider link templates", "provider", provider, "err", err)
		return
	}
	s.reloadLinkTemplates(ctx) // reflect the new state in the cache
}

// LinkTemplates returns the cached provider-declared link-template map (HOLODEX-266,
// ADR-083 D2), keyed by namespace then entity kind — from whichever provider most
// recently advertised a link_templates entry for that pair (ADR-055 D2: a namespace
// is a shared identity space across providers, so the row isn't provider-scoped). It
// is lazily loaded from the store on first use and refreshed whenever /describe is
// persisted, so the visitor read path never queries the table. Nil-safe for callers;
// the map is treated as immutable.
func (s *Service) LinkTemplates(ctx context.Context) map[string]map[string]string {
	if p := s.linkTemplates.Load(); p != nil {
		return *p
	}
	return s.reloadLinkTemplates(ctx)
}

// idLinkTemplates narrows the stored page-link templates to this provider's own
// namespaces for one entity kind (namespace → template), so a pasted link is read
// only as an ID the provider declared (F96 P0-1).
func (s *Service) idLinkTemplates(ctx context.Context, namespaces []string, entityKind string) map[string]string {
	all := s.LinkTemplates(ctx)
	out := make(map[string]string, len(namespaces))
	for _, ns := range namespaces {
		ns = strings.ToLower(strings.TrimSpace(ns))
		if t := all[ns][entityKind]; t != "" {
			out[ns] = t
		}
	}
	return out
}

// BuildProviderLink renders the outbound URL for a namespace-qualified external id
// (HOLODEX-266, ADR-083 D2) — e.g. namespace "imdb", entityKind "person", id
// "nm0000001". ok is false when no provider has advertised a template for this pair
// (e.g. a freshly booted instance before any owner action has warmed this provider's
// row, or a namespace with no declared template) — the caller (the person/studio/
// video badge projection) treats that as the ADR-083 D2 degraded no-link state, not
// an error.
func (s *Service) BuildProviderLink(ctx context.Context, namespace, entityKind, id string) (link string, ok bool) {
	namespace = strings.ToLower(strings.TrimSpace(namespace))
	entityKind = strings.ToLower(strings.TrimSpace(entityKind))
	if namespace == "" || entityKind == "" || id == "" {
		return "", false
	}
	tmpl, ok := s.LinkTemplates(ctx)[namespace][entityKind]
	if !ok {
		return "", false
	}
	return BuildLink(tmpl, id), true
}

// SourceURLs reads an entity's stored provider page URLs (ADR-098 D2, contract
// §4.12), keyed by lowercased provider name — one read per request, shared by every
// pill ProviderLink then builds for that entity. A provider whose row was cleared to
// empty (it last sent garbage) is absent from the map.
func (s *Service) SourceURLs(ctx context.Context, entityType string, entityID int64) (map[string]string, error) {
	rows, err := s.repo.EnrichmentForEntity(ctx, entityType, entityID)
	if err != nil {
		return nil, err
	}
	return SourceURLsFromRows(rows), nil
}

// SourceURLsFromRows is SourceURLs over rows the caller already holds — getMedia
// fetches an entity's enrichment once for the resolver and the per-provider table,
// and the video pill (ADR-098 D4) reads the same rows rather than a third time.
func SourceURLsFromRows(rows []repo.EnrichmentRow) map[string]string {
	out := map[string]string{}
	for _, row := range rows {
		if row.FieldKey != model.SourceURLField || len(row.Values) == 0 || row.Values[0] == "" {
			continue
		}
		out[strings.ToLower(row.Provider)] = row.Values[0]
	}
	return out
}

// ProviderLink is the per-pill precedence of ADR-098 D3:
// template(namespace, kind) ?? stored[namespace] ?? degraded. stored is the entity's
// SourceURLs map, keyed by provider — looking it up by the pill's namespace is what
// confines a provider's stored page to its own pill (F63 RD3): a TMDB row is keyed
// "tmdb", so the "imdb" pill on the same entity can only ever take an imdb template.
// ok is false in the degraded state (no template, no own-provider URL) — the badge
// still renders, just without an href.
func (s *Service) ProviderLink(ctx context.Context, namespace, entityKind, id string, stored map[string]string) (link string, ok bool) {
	if link, ok = s.BuildProviderLink(ctx, namespace, entityKind, id); ok {
		return link, true
	}
	if id == "" {
		return "", false
	}
	if u := stored[strings.ToLower(strings.TrimSpace(namespace))]; u != "" {
		return u, true
	}
	return "", false
}

// Resolve asks a provider for identity candidates (F22.5b). hint carries any
// embedded external ids (deterministic path) and/or a name query (fallback), plus
// ADR-095's structured keys, which gateHint trims to what this provider's manifest
// opted into (and the operator allowed) before the call. The caller always confirms
// a candidate before Enrich — nothing is applied here. The result's Searched is the
// provider's own report of what it asked upstream, sanitized like candidate labels.
func (s *Service) Resolve(ctx context.Context, provider, entityType string, hint Hint) (ResolveResult, error) {
	src, c, m, err := s.verifiedClient(ctx, provider, entityType)
	if err != nil {
		return ResolveResult{}, err
	}
	lookedUp := ""
	if hint.ParseID {
		if id, ok := ParseIDQuery(hint.Query, m.IDNamespaces, s.idLinkTemplates(ctx, m.IDNamespaces, entityType)); ok {
			// F96 RD3: the ID replaces the words — a lookup, never also a search, so
			// the video search hints go too (HOLODEX-671). The ID also goes as the
			// query: providers find a record from "<ns>:<id>" typed text, and many
			// read only the query (HOLODEX-672).
			hint = Hint{Query: id, ExternalIDs: []string{id}}
			lookedUp = id
		}
	}
	res, err := c.Resolve(ctx, entityType, gateHint(hint, src, m))
	if err != nil {
		return ResolveResult{}, err
	}
	res.Candidates = sanitizeCandidates(src, res.Candidates)
	if lookedUp != "" {
		res.Candidates = exactIDCandidates(res.Candidates, lookedUp)
	}
	res.Searched = sanitizeSearched(res.Searched)
	if lookedUp != "" && len(res.Searched) == 0 {
		res.Searched = sanitizeSearched([]string{lookedUp}) // F96 P0-3; owner text, same bound
	}
	return res, nil
}

// exactIDCandidates keeps only the candidates carrying the looked-up id when the
// provider returned it (F96 P0-7, HOLODEX-671): a provider that also searched must not
// bury the exact record. With no exact hit — an imdb: id answered as its tmdb: record —
// every candidate stays.
func exactIDCandidates(cands []Candidate, id string) []Candidate {
	var exact []Candidate
	for _, c := range cands {
		if strings.EqualFold(c.ExternalID, id) {
			exact = append(exact, c)
		}
	}
	if len(exact) == 0 {
		return cands
	}
	return exact
}

// ExistingMatch returns the external id a provider was last confirmed against for
// an entity (F22.4b), so the handler can re-enrich without re-showing the picker.
func (s *Service) ExistingMatch(ctx context.Context, entityType string, entityID int64, provider string) (string, bool, error) {
	return s.repo.MatchExternalID(ctx, entityType, entityID, provider)
}

// Enrich fetches an external record's fields for an entity, sanitizes and stores
// them in the shadow layer, and returns the entity's resolved fields with
// provenance (F22.5/F22.7). It records the pass in the activity history (F22.6b).
// For a person, any image assets are fetched and stored as person images (F25).
// bypassGalleryCap, set when the caller is the owner/admin (HOLODEX-174), lets the
// gallery auto-fill keep adding provider assets past repo.GalleryCap; every current
// caller is behind requireOwner, so it is always true today, but the enrich service
// itself must not assume that — it takes the caller's privilege as an explicit input
// rather than inferring it.
func (s *Service) Enrich(ctx context.Context, entityType string, entityID int64, provider, externalID string, bypassGalleryCap bool) ([]model.EnrichedField, error) {
	return s.enrichRecorded(ctx, entityType, entityID, provider, externalID, bypassGalleryCap, false, "")
}

// enrichRecorded is Enrich with the activity row stamped with batchID (ADR-103 D9)
// — the sweep's audit key; a click passes "".
func (s *Service) enrichRecorded(ctx context.Context, entityType string, entityID int64, provider, externalID string, bypassGalleryCap, onlyIfLinked bool, batchID string) ([]model.EnrichedField, error) {
	started := time.Now()
	fields, notes, err := s.runEnrich(ctx, entityType, entityID, provider, externalID, bypassGalleryCap, onlyIfLinked)
	s.recordEnrichJob(started, provider, entityType, entityID, len(fields), notes, err, batchID)
	return fields, err
}

// errLinkChanged stops an onlyIfLinked enrich whose link went away during the fetch.
var errLinkChanged = errors.New("provider link changed during the fetch")

// runEnrich is the core fetch → sanitize → store → re-read; Enrich wraps it with
// activity-history recording. onlyIfLinked stores nothing unless the entity is still
// linked to externalID once the fetch returns (RefreshOpts.OnlyIfLinked).
func (s *Service) runEnrich(ctx context.Context, entityType string, entityID int64, provider, externalID string, bypassGalleryCap, onlyIfLinked bool) ([]model.EnrichedField, []string, error) {
	_, c, _, err := s.verifiedClient(ctx, provider, entityType)
	if err != nil {
		return nil, nil, err
	}
	res, err := c.Enrich(ctx, entityType, externalID)
	if err != nil {
		return nil, nil, err
	}
	if onlyIfLinked {
		matches, err := s.ProviderMatches(ctx, entityType, entityID)
		if err != nil {
			return nil, nil, err
		}
		if !slices.ContainsFunc(matches, func(m Match) bool {
			return m.Provider == provider && m.ExternalID == externalID
		}) {
			return nil, nil, errLinkChanged
		}
	}
	fields := sanitizeFields(res.Fields)
	// HOLODEX-258: unlike _person_external_ids (synthesized by core below, never
	// provider-authored), _studio_external_ids is emitted by the provider directly as one
	// self-describing string — sanitizeFields' generic SanitizeValue pass lets any string
	// through as the "id" with no shape validation. Reject malformed entries here, the
	// same way sanitizePeople already does for the person channel. Only act when the
	// provider actually sent this key (raw/ok) — sanitizeFields drops it entirely when
	// every raw value fails its own sanitization, so ok distinguishes "provider omitted
	// it" (leave any previously-stored row alone, ADR-033's additive shadow store) from
	// "provider sent it and it was garbage" (overwrite with empty so UpsertEnrichment's
	// per-key upsert actually clears a stale/pre-fix-poisoned row instead of leaving it,
	// since UpsertEnrichment never deletes a key merely absent from this map).
	if raw, ok := fields[model.StudioExternalIDsField]; ok {
		fields[model.StudioExternalIDsField] = sanitizeStudioExternalIDs(raw)
	}
	// ADR-098 D2: the provider's own page URL (contract §4.12) rides the same sidecar
	// channel with the same raw/ok rule — sent-but-garbage overwrites (clears a stale
	// row), omitted leaves the last good URL alone. Single-valued: first http(s) survivor.
	if raw, ok := fields[model.SourceURLField]; ok {
		fields[model.SourceURLField] = sanitizeSourceURL(raw)
	}
	// F32 (contract §4.5): a video's structured people[] credits become an internal
	// _person_external_ids sidecar field, synthesized here (unlike _studio_external_ids,
	// never provider-authored — people[] arrives as a separate array). Unconditionally
	// discard whatever sanitizeFields let through under this key before rebuilding it
	// below: otherwise a provider could smuggle a raw, unvalidated-by-sanitizePeople
	// value through res.Fields whenever res.People yields zero valid credits. Also
	// deliberately exempt from sanitizeFields' maxFields cap, which bounds an
	// attacker-controlled field *count* — this is always exactly one core-owned key.
	delete(fields, model.PersonExternalIDsField)
	people := sanitizePeople(res.People)
	if entityType == model.EnrichEntityVideo {
		if sidecar := personExternalIDsField(people); len(sidecar) > 0 {
			fields[model.PersonExternalIDsField] = sidecar
		}
	}
	// Alternate names arrive through the shadow store like any other provider value but
	// do not live in it (HOLODEX-306, ADR-088 D1) — they belong to the identity spine,
	// where they are searchable and route scans. Take them out of the map before the
	// upsert: leaving them in would store a row that, now that `aliases` is no longer a
	// canonical key, F39 auto-registration renders as a display-only "Aliases" field —
	// the exact second list this feature exists to remove, arriving through a different
	// door. Pre-existing rows are cleared once by repo.PromoteEnrichmentAliases at boot.
	//
	// Known gap: the provider match id is stamped onto entity_enrichment ROWS, so a
	// payload whose only field was `aliases` now stores nothing and MatchExternalID
	// reports the entity unmatched. No provider does that today (TMDB always sends at
	// least `website`), and closing it needs a match record independent of field rows —
	// a change well outside this one.
	aliasNames := fields[model.ProviderAliasesField]
	delete(fields, model.ProviderAliasesField)

	// A person rematched to a different record of the same provider starts clean: the
	// old match's fields, images, aliases and external id go first, so nothing the new
	// record left out survives under the old id (HOLODEX-610). Only after the fetch
	// above succeeded, so a failed rematch keeps the old match intact.
	if entityType == model.EnrichEntityPerson {
		prev, matched, err := s.repo.MatchExternalID(ctx, entityType, entityID, provider)
		if err != nil {
			return nil, nil, err
		}
		if matched && prev != externalID {
			if err := s.clearPersonMatch(ctx, entityID, provider, prev); err != nil {
				return nil, nil, err
			}
		}
	}

	if err := s.repo.UpsertEnrichment(ctx, entityType, entityID, provider, externalID, fields); err != nil {
		return nil, nil, err
	}
	if entityType == model.EnrichEntityPerson && s.afterPersonStored != nil {
		s.afterPersonStored(ctx, entityID)
	}
	// The adopted id is also the entity's identity (ADR-096 D2): record it so a later
	// scan credit / film lookup carrying the same "<namespace>:<id>" resolves to this
	// entity. Videos have no identity row (their id stays the re-enrich memo above);
	// an id that is not namespace-qualified is skipped. Best-effort like the alias
	// write below: the shadow rows are already committed, so a failed identity row
	// must not turn a stored pass into a 500.
	if identityEntityType(entityType) && identityShaped(externalID) {
		if err := s.repo.AttachExternalID(ctx, entityType, entityID, externalID); err != nil {
			slog.Warn("attach external id", "entity_type", entityType, "entity_id", entityID,
				"external_id", externalID, "err", err)
		}
	}
	// Best-effort on purpose, alongside the asset download below: one awkward alternate
	// name must never cost the entity the bio, birthdate, and photo this pass already
	// stored. Collisions are not errors at all — ApplyProviderAliases queues those for
	// the owner and reports them; only an actual write failure reaches this log.
	if aliasEntityType(entityType) && len(aliasNames) > 0 {
		if skipped, err := s.repo.ApplyProviderAliases(ctx, entityType, entityID, provider, aliasNames); err != nil {
			slog.Warn("apply provider aliases", "entity_type", entityType, "entity_id", entityID,
				"provider", provider, "err", err)
		} else if len(skipped) > 0 {
			slog.Info("provider aliases skipped: already held by another entity",
				"entity_type", entityType, "entity_id", entityID, "provider", provider,
				"count", len(skipped))
		}
	}
	// Download any image assets the provider returned (F25/ADR-038, entity-generic
	// since F51/ADR-079: person and studio). Best-effort — a failed fetch/normalize is
	// logged and skipped, never failing the field enrichment that already succeeded.
	// The notes it returns are the owner-visible refusals for the activity row.
	var notes []string
	if s.images != nil && imageBackedEntityType(entityType) && len(res.Assets) > 0 {
		notes = s.downloadAssets(ctx, entityType, entityID, provider, externalID, res.Assets, bypassGalleryCap)
	} else if !imageBackedEntityType(entityType) && len(res.Assets) > 0 {
		// No image sink for any other entity type (e.g. video) — its asset-worthy
		// values must come back as a plain field (`fields["poster_url"]`), not an
		// Assets[] entry. Log loudly rather than silently discard, since a provider
		// author mirroring the person/studio asset pattern would otherwise see no error
		// and no image, with no signal as to why (docs/specs/metadata-provider-contract.md).
		kinds := make([]string, len(res.Assets))
		for i, a := range res.Assets {
			kinds[i] = a.Kind
		}
		s.log.Warn("discarding assets for an entity type with no image sink: use a fields entry instead",
			"provider", provider, "entity_type", entityType, "entity_id", entityID, "asset_kinds", kinds)
	}
	if entityType == model.EnrichEntityVideo {
		s.resolvePeopleCredits(ctx, provider, people)
	}
	resolved, err := s.Fields(ctx, entityType, entityID)
	return resolved, notes, err
}

// maxPeopleCredits caps a video enrich response's people[] (contract §4.5's own ~50
// ceiling) — a defensive bound independent of whatever cap the provider itself
// claims to apply, mirroring sanitizeFields/sanitizeCandidates' own caps.
const maxPeopleCredits = 50

// sanitizePeople bounds an untrusted provider people[] array (F32, contract §4.5):
// sanitizes name, and requires a namespace-qualified external_id with NO embedded
// whitespace (ADR-055 — an entry without a well-formed id is refused, not
// name-matched; HOLODEX-124 tracks building a shared namespace parser across the
// whole contract, so this is a local, ADR-055-scoped check, not a reusable one).
// The whitespace rejection is load-bearing, not cosmetic: personExternalIDsField
// below round-trips external_id through the "_person_external_ids" sidecar as
// "<external_id> <name>", parsed back by splitting on the FIRST space
// (externalIDsFromRows, internal/api/studios.go) — an external_id containing a
// space would let a malicious provider smuggle an attacker-chosen id/name pair past
// that split, resolving a video's credit onto an unrelated existing Person instead
// of the one it claims to be. SanitizeValue alone doesn't close this: it collapses
// \n/\r/\t to a literal space rather than rejecting it, so the space check runs
// after sanitizing, not instead of it. Then caps the list. Role and Order are
// carried through unsanitized-but-unused today: nothing in this slice persists or
// acts on either (the video↔person link's role comes from the resolved
// actors/director field the name is drawn from, not from people[].role — see
// docs/specs/video-credits-people.md).
func sanitizePeople(in []ProviderPerson) []ProviderPerson {
	if len(in) > maxPeopleCredits {
		in = in[:maxPeopleCredits]
	}
	out := make([]ProviderPerson, 0, len(in))
	for _, p := range in {
		p.Name = SanitizeValue(p.Name)
		externalID := SanitizeValue(p.ExternalID)
		ns, id, ok := strings.Cut(externalID, ":")
		if p.Name == "" || !ok || ns == "" || id == "" || strings.Contains(externalID, " ") {
			continue
		}
		p.ExternalID = externalID
		out = append(out, p)
	}
	return out
}

// sanitizeSourceURL reduces a provider's _source_url values (ADR-098 D2) to at most
// one absolute http(s) URL — the first that passes validHTTPURL — or an empty slice
// when none does. It becomes an outbound href on the entity page, never dialed
// server-side, so the posture is sanitizeProfileURL's: a bad value is dropped, never
// an error.
func sanitizeSourceURL(values []string) []string {
	for _, v := range values {
		if u := sanitizeProfileURL(v); u != "" {
			return []string{u}
		}
	}
	return []string{}
}

// sanitizeStudioExternalIDs rejects any _studio_external_ids value whose id token (the text
// before the first space) is not a well-formed "<namespace>:<id>" pair — mirrors sanitizePeople's
// ADR-055 guard (F32/HOLODEX-102) for the studio sidecar (ADR-054). Unlike the person channel, a
// provider emits this sidecar directly as one self-describing string — there is no separate
// structured external_id field to validate before construction — so sanitizeFields' generic
// SanitizeValue pass alone lets any string through as the "id". This closes that gap the same way
// sanitizePeople does: reject malformed entries rather than merely trimming them. Unlike
// sanitizePeople, no explicit "contains a space" check is needed on the id token itself — it's
// defined as v[:sep], the text before the first space, so it cannot contain one by construction.
// A local, ADR-055-scoped check (HOLODEX-124 tracks a shared cross-contract parser eventually).
func sanitizeStudioExternalIDs(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		extID, name, found := strings.Cut(v, " ")
		if !found || extID == "" {
			continue
		}
		name = strings.TrimSpace(name)
		ns, id, ok := strings.Cut(extID, ":")
		if name == "" || !ok || ns == "" || id == "" {
			continue
		}
		out = append(out, v)
	}
	return out
}

// personExternalIDsField builds the _person_external_ids sidecar values (F32,
// ADR-055) from already-sanitized people credits — mirrors
// buildMovieEnrichResponse's own _studio_external_ids sidecar shape (one
// self-describing "<external_id> <name>" value per entry; the id token has no
// space, so the name is the unambiguous remainder), so relinkVideoPeople's
// personExternalIDsFromRows can recover a name→external_id map from persisted
// enrichment rows the same way studio already does.
func personExternalIDsField(people []ProviderPerson) []string {
	out := make([]string, 0, len(people))
	for _, p := range people {
		out = append(out, p.ExternalID+" "+p.Name)
	}
	return out
}

// resolvePeopleCredits is F32's identity step for a video's structured people[]
// credits: resolve-or-create each credited Person by external_id (ADR-055, one
// transaction — mirrors resolveOrCreateStudio's batching, not a transaction per
// person) and download each one's headshot. This runs BEFORE RelinkVideoPeople's
// later name-based reconcile (triggered by the caller once enrichment completes), so
// that reconcile's own resolveOrCreatePerson-by-name resolves onto the Person this
// step already created and attached the external_id + headshot to, instead of a bare
// placeholder. Best-effort throughout: a failure is logged, never failing the field
// enrichment that already succeeded.
func (s *Service) resolvePeopleCredits(ctx context.Context, provider string, people []ProviderPerson) {
	credits := make([]repo.PersonCredit, 0, len(people))
	for _, p := range people {
		credits = append(credits, repo.PersonCredit{Name: p.Name, ExternalID: p.ExternalID})
	}
	personIDs, err := s.repo.ResolveOrCreatePeopleByExternalID(ctx, credits)
	if err != nil {
		s.log.Warn("resolve people credits failed", "provider", provider, "err", err)
		return
	}
	if s.images == nil {
		return
	}
	// A person can appear more than once in one video's credits (e.g. actor AND
	// director, or two crew roles) but personIDs already collapsed every such entry
	// onto the same Person row keyed by external_id — download each distinct
	// external_id's headshot at most once rather than once per credit entry, or a
	// repeat credit re-fetches and re-stores the identical image.
	seen := make(map[string]bool, len(people))
	// Bounded so a large credits list (up to maxPeopleCredits) can't fire dozens of
	// concurrent outbound fetches from one enrich call; downloadAssets touches no
	// shared state across calls (writes serialize inside the repo/image store).
	const maxConcurrentHeadshots = 8
	sem := make(chan struct{}, maxConcurrentHeadshots)
	var wg sync.WaitGroup
	for _, p := range people {
		if p.Headshot == nil || p.Headshot.URL == "" || seen[p.ExternalID] {
			continue
		}
		seen[p.ExternalID] = true
		personID, ok := personIDs[p.ExternalID]
		if !ok {
			continue
		}
		// Kind is forced to personHeadshotKind rather than passed through as the
		// provider sent it: people[].headshot is contractually a single fixed-purpose
		// portrait (contract §4.5), not a member of the heterogeneous assets[] list
		// assetRoleFor's kind-based dispatch exists to disambiguate. A conformant
		// provider could otherwise send kind:"gallery" here (§4.3's general Asset
		// shape doesn't constrain this field's kind beyond "photo" as an example) and
		// silently divert the headshot into the capped gallery role instead of the
		// single-occupancy headshot slot — bypassGalleryCap:false then relies on
		// that slot being genuinely uncappable, which only holds once Kind is forced.
		headshot := Asset{Kind: personHeadshotKind, URL: p.Headshot.URL}
		wg.Add(1)
		sem <- struct{}{}
		go func(personID int64, externalID string) {
			defer wg.Done()
			defer func() { <-sem }()
			s.downloadAssets(ctx, model.EnrichEntityPerson, personID, provider, externalID, []Asset{headshot}, false)
		}(personID, p.ExternalID)
	}
	wg.Wait()
}

// imageBackedEntityType reports whether entityType has an image sink table backing
// it (F51/ADR-079, widened to Film by F56/ADR-086). Video and any future non-image
// entity type are not — their asset-worthy values stay plain fields.
func imageBackedEntityType(entityType string) bool {
	return entityType == model.EnrichEntityPerson || entityType == model.EnrichEntityStudio || entityType == model.EnrichEntityFilm
}

// aliasEntityType reports whether entityType rides the entity_aliases identity spine
// with an owner-facing Aliases panel, and so can receive a provider's alternate names
// (HOLODEX-306, spec F58 RD8). Tag is on the spine but has no panel and no provider
// alias source (F43 RD7); video is not a name-identity entity at all. Film joined the
// spine in HOLODEX-376 (ADR-096 D3): its provider alternative titles land here too.
func aliasEntityType(entityType string) bool {
	return entityType == model.EnrichEntityPerson || entityType == model.EnrichEntityStudio || entityType == model.EnrichEntityFilm
}

// identityEntityType reports whether entityType has a row in entity_external_ids
// (ADR-096 D2's type set) — every enrichable kind except video.
func identityEntityType(entityType string) bool {
	return entityType != model.EnrichEntityVideo
}

// identityShaped reports whether externalID is a namespace-qualified "<ns>:<id>"
// with both halves present — the only shape entity_external_ids stores (ADR-082) and
// the badge projection (api.externalLinksForEntity) can read back.
func identityShaped(externalID string) bool {
	ns, id, ok := strings.Cut(externalID, ":")
	return ok && ns != "" && id != ""
}

// downloadAssets fetches provider image assets through the SSRF-guarded asset client
// and stores them via the image sink (F25/ADR-038/039; entity-generic since
// F51/ADR-079). Assets are preference-ordered. Core roles fill on first success and
// then skip further entries of the same role (ADR-039 §5). A person's gallery role
// (extra) is unbounded on the provider side but capped at repo.GalleryCap by the
// store; once that cap is hit, remaining gallery assets are skipped — unless
// bypassGalleryCap is set (owner/admin enrichment run, HOLODEX-174), in which case a
// cap hit is treated as a per-asset skip rather than a role-wide stop, so later
// assets still get a shot at the store. A studio has no gallery role, so the cap
// branch never triggers for it. The returned notes are owner-facing refusals for the
// activity row (HOLODEX-386): a provider asset the store turned away on purpose, as
// opposed to a fetch/normalize failure, which is a log line only.
func (s *Service) downloadAssets(ctx context.Context, entityType string, entityID int64, provider, externalID string, assets []Asset, bypassGalleryCap bool) (notes []string) {
	src, ok := s.store.Current().ByName(provider)
	if !ok { // unreachable after verifiedClient, but keep the allowlist explicit
		return
	}
	// Asset URLs the owner has deleted before — skip them so a re-enrich doesn't
	// silently re-add an image the owner removed (F25, ADR-043; person only — a
	// studio's SuppressedAssetURLs always returns empty). A lookup failure fails open
	// (logs, treats nothing as suppressed) rather than blocking enrichment.
	suppressed, err := s.images.SuppressedAssetURLs(ctx, entityType, entityID)
	if err != nil {
		s.log.Warn("suppressed asset urls lookup failed", "provider", provider, "entity_type", entityType, "entity_id", entityID, "err", err)
		suppressed = nil
	}
	// Core roles the owner set by hand: enrichment never overwrites them (F33/ADR-049,
	// generalized to studio by F51/ADR-079). Like the suppression lookup this fails
	// open — a lookup error locks nothing rather than blocking enrichment.
	locked, err := s.images.LockedCoreRoles(ctx, entityType, entityID)
	if err != nil {
		s.log.Warn("locked core roles lookup failed", "provider", provider, "entity_type", entityType, "entity_id", entityID, "err", err)
		locked = nil
	}
	// Asset URLs already stored for this entity — skip re-fetching a gallery URL we
	// already hold (F34/ADR-050 URL fast-path), so a re-enrich doesn't re-download and
	// re-dedup the same image. Fails open like the lookups above. The content-hash
	// check in the store still catches the same image under a *different* URL. Always
	// empty for a studio (no gallery to dedup against).
	existingURLs, err := s.images.ExistingAssetURLs(ctx, entityType, entityID)
	if err != nil {
		s.log.Warn("existing asset urls lookup failed", "provider", provider, "entity_type", entityType, "entity_id", entityID, "err", err)
		existingURLs = nil
	}
	fetcher := s.newAssetGet(src)
	done := make(map[string]bool)  // role → filled (core roles) or capped (extra)
	noted := make(map[string]bool) // role → a refusal already on the activity row (HOLODEX-386)
	// The portrait we stored as the headshot, kept so an empty poster can be seeded from
	// it after the loop (F25.29, person only) — provider profiles are 2:3, a natural
	// poster. Nothing about a studio logo implies a poster, so studio skips this seed.
	var headshotRaw []byte
	var headshotURL string
	for _, a := range assets {
		role, ok := assetRoleFor(entityType, a.Kind)
		if !ok || done[role] {
			continue
		}
		if _, owned := locked[role]; owned {
			continue // owner set this core slot by hand; never overwrite (F33, ADR-049)
		}
		if _, skip := suppressed[a.URL]; skip {
			continue // owner deleted this exact image before; don't bring it back
		}
		// URL fast-path (F34/ADR-050): a gallery asset whose URL we already store is a
		// guaranteed duplicate — skip without downloading. Scoped to extra; core roles
		// replace in place, so re-fetching their URL is harmless and the seed logic below
		// relies on a fresh headshot fetch.
		if role == model.PersonImageExtra {
			if _, have := existingURLs[a.URL]; have {
				continue
			}
		}
		raw, err := fetcher.Fetch(ctx, a.URL)
		if err != nil {
			s.log.Warn("asset fetch refused/failed", "provider", provider, "kind", a.Kind, "err", err)
			continue
		}
		if err := s.images.StoreAsset(ctx, entityType, entityID, role, provider, externalID, a.URL, raw, bypassGalleryCap); err != nil {
			var portrait *filmimage.PortraitBannerError
			if errors.Is(err, repo.ErrGalleryFull) {
				done[role] = true // cap reached; skip remaining gallery assets
			} else if errors.As(err, &portrait) {
				// A portrait image under the banner role is refused, not failed
				// (HOLODEX-386): surface it on the activity row so the missing banner is
				// explainable, and leave the role open — a later, landscape banner in the
				// provider's preference order can still fill it. One note per role (the
				// first refusal), so a provider listing many portrait backdrops cannot
				// grow the row without bound — res.Assets has no count cap.
				if !noted[role] {
					noted[role] = true
					notes = append(notes, "banner skipped: "+portrait.Error())
				}
			} else {
				s.log.Warn("asset store failed", "provider", provider, "kind", a.Kind, "err", err)
			}
			continue
		}
		if entityType == model.EnrichEntityPerson && role == model.PersonImageHeadshot {
			headshotRaw, headshotURL = raw, a.URL
		}
		// Every studio and film role is core; for person, only the three named core
		// roles are.
		isCoreRole := entityType == model.EnrichEntityStudio || entityType == model.EnrichEntityFilm ||
			(entityType == model.EnrichEntityPerson && model.CorePersonImageRole(role))
		if isCoreRole {
			done[role] = true // core slots are single-occupancy; first success wins
		}
		// person 'extra'/gallery: don't mark done — allow additional items up to the cap
	}
	// Seed a poster from the headshot portrait when this run filled a headshot but no
	// poster (F25.29, person only) — the same image reused with no extra download, so
	// people read richly on video-credit surfaces. Only fills an EMPTY slot; never
	// overwrites an existing owner/provider poster. Like other core roles it refills on
	// re-enrich (core deletes don't suppress, ADR-043 F25.25). Best-effort.
	if entityType == model.EnrichEntityPerson {
		if _, posterLocked := locked[model.PersonImagePoster]; headshotRaw != nil && !done[model.PersonImagePoster] && !posterLocked {
			if err := s.images.StoreAssetIfAbsent(ctx, entityType, entityID, model.PersonImagePoster, provider, externalID, headshotURL, headshotRaw); err != nil {
				s.log.Warn("poster seed from headshot failed", "provider", provider, "entity_id", entityID, "err", err)
			}
		}
	}
	return notes
}

// recordEnrichJob appends the enrich pass to the 30-day activity history (F22.6b).
// Best effort — a recording failure is logged, never returned. It uses a detached
// context (like the scanner's recordRun) so a failed/cancelled enrich — the case
// the history most needs to capture — still records instead of no-op'ing on a
// cancelled request context. The detail carries provider + entity + field count
// only: no filesystem path, env value, or token (the no-secrets invariant,
// ADR-028); on error the raw provider error is omitted (it can include base_url).
// notes are the asset refusals downloadAssets reports (HOLODEX-386) — each one is a
// ` · `-joined clause on the detail line, RecordSearched's idiom, and counted as
// Skipped so the row reads as "stored less than offered" at a glance.
func (s *Service) recordEnrichJob(started time.Time, provider, entityType string, entityID int64, n int, notes []string, enrichErr error, batchID string) {
	run := newEnrichRun(started, entityType, entityID, batchID)
	if enrichErr != nil {
		run.Status = model.JobStatusErr
		run.Errors = 1
		run.Detail = fmt.Sprintf("%s → %s #%d (failed)", provider, entityType, entityID)
		run.ErrorMessage = "enrichment failed"
	} else {
		field := "fields"
		if n == 1 {
			field = "field"
		}
		run.Detail = fmt.Sprintf("%s → %s #%d (%d %s)", provider, entityType, entityID, n, field)
		if len(notes) > 0 {
			run.Detail += " · " + strings.Join(notes, " · ")
			run.Skipped = len(notes)
		}
	}
	s.recordRun(run)
}

// RecordSearched appends an unattended (refresh-all) resolve pass to the activity
// history when the provider reported what it searched (ADR-095 D6) or when the
// candidate it auto-applied carried detail lines (F61 FR5) — the only trace a
// no-owner-present run leaves of the queries actually tried and of which record it
// bound. applied is the SingleStrongMatch candidate when one applied, else nil.
// Called by RefreshPair only; the interactive picker shows both directly. The
// detail keeps the F22.6b no-path invariant: a basename a provider echoes back is
// not a path, and detail lines are the provider's text about its own record.
// batchID is the sweep's audit key (ADR-103 D9), "" for a click.
func (s *Service) RecordSearched(started time.Time, provider, entityType string, entityID int64, res ResolveResult, applied *Candidate, batchID string) {
	withDetail := applied != nil && len(applied.Detail) > 0
	if len(res.Searched) == 0 && !withDetail {
		return
	}
	run := newEnrichRun(started, entityType, entityID, batchID)
	var b strings.Builder
	fmt.Fprintf(&b, "%s → %s #%d (%d candidates)", provider, entityType, entityID, len(res.Candidates))
	if len(res.Searched) > 0 {
		b.WriteString(" · searched: " + strings.Join(res.Searched, " · "))
	}
	if withDetail {
		b.WriteString(" · applied: " + applied.Label + " — " + strings.Join(applied.Detail, " · "))
	}
	run.Detail = b.String()
	s.recordRun(run)
}

// newEnrichRun is the JobRun skeleton every enrich-kind activity entry shares.
func newEnrichRun(started time.Time, entityType string, entityID int64, batchID string) model.JobRun {
	now := time.Now()
	return model.JobRun{
		Kind:       model.JobKindEnrich,
		Trigger:    model.TriggerManual,
		Status:     model.JobStatusOK,
		StartedAt:  started,
		FinishedAt: now,
		DurationMs: now.Sub(started).Milliseconds(),
		// Attribution (ADR-071): the same entity the detail line names, as
		// columns, so "what touched person #18?" is a query rather than a
		// substring search. Ids only — no new information leaves the process.
		EntityType: entityType,
		EntityID:   entityID,
		BatchID:    batchID,
	}
}

// recordRun writes one activity entry best-effort on a detached context — a
// recording failure is logged, never returned, and a cancelled request context
// (the case the history most needs to capture) still records.
func (s *Service) recordRun(run model.JobRun) {
	recCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.repo.RecordJobRun(recCtx, run); err != nil {
		s.log.Warn("record enrich job", "err", err)
	}
}

// FetchAsset downloads an asset URL through the named provider's SSRF-guarded asset
// client (ADR-039) and returns the raw bytes for the caller to normalize+store. It is
// the seam the studio-logo cache uses (HOLODEX-130, ADR-057): the resolved `logo`
// field's URL is fetched under the winning provider's own host allowlist — the same
// perimeter (host allowlist, https-for-cross-host, redirect refusal, 16 MiB / 15 s
// caps) that person portraits pass. An unknown/disabled provider is an error, never a
// dialed URL; the URL host must still be on that provider's allowlist or Fetch refuses.
func (s *Service) FetchAsset(ctx context.Context, provider, rawURL string) ([]byte, error) {
	src, ok := s.store.Current().ByName(provider)
	if !ok {
		return nil, fmt.Errorf("unknown provider %q", provider)
	}
	return s.newAssetGet(src).Fetch(ctx, rawURL)
}

// FetchAllowedImage downloads rawURL through the SSRF-guarded asset transport of
// whichever enabled provider's allowlist (base_url host ∪ asset_hosts, ADR-039)
// covers this URL's host, trying each enabled provider in turn. Unlike FetchAsset
// it does not take a provider name: it is the writeback cover-art download's
// perimeter (HOLODEX-212, internal/writeback.ImageFetcher) for a canonical
// image_url field (poster_url, photo), which — unlike a person/studio asset — has
// no single owning provider to key off of by the time it reaches WriteBatch.
// Refuses (no dial, no partial match) when no enabled provider's allowlist covers
// the host.
func (s *Service) FetchAllowedImage(ctx context.Context, rawURL string) ([]byte, error) {
	for _, src := range s.store.Current().Enabled() {
		if assetHostAllowed(src, rawURL) {
			return s.newAssetGet(src).Fetch(ctx, rawURL)
		}
	}
	return nil, fmt.Errorf("image host not allowlisted by any enabled provider")
}

// Clear removes a provider's contribution for an entity (F22.7b). For a person it
// also removes what that provider wrote outside the shadow store — its images, its
// alternate names and the external id it adopted — keeping the owner's uploads,
// promotions and own aliases (HOLODEX-610). Studio and film keep their images.
func (s *Service) Clear(ctx context.Context, entityType string, entityID int64, provider string) error {
	if entityType == model.EnrichEntityPerson {
		// Read the match before the rows that carry it are deleted.
		externalID, matched, err := s.repo.MatchExternalID(ctx, entityType, entityID, provider)
		if err != nil {
			return err
		}
		if !matched {
			externalID = ""
		}
		return s.clearPersonMatch(ctx, entityID, provider, externalID)
	}
	_, err := s.repo.DeleteEnrichmentByProvider(ctx, entityType, entityID, provider)
	return err
}

// clearPersonMatch is Clear for a person whose current match id (or "" for none) is
// already known, so a rematch does not read it twice.
func (s *Service) clearPersonMatch(ctx context.Context, personID int64, provider, externalID string) error {
	const person = model.EnrichEntityPerson
	if identityShaped(externalID) {
		if err := s.repo.DetachExternalID(ctx, person, personID, externalID); err != nil {
			return err
		}
	}
	if err := s.repo.DeleteProviderAliases(ctx, person, personID, provider); err != nil {
		return err
	}
	if s.images != nil {
		if err := s.images.RemoveProviderAssets(ctx, person, personID, provider); err != nil {
			return err
		}
	}
	_, err := s.repo.DeleteEnrichmentByProvider(ctx, person, personID, provider)
	return err
}

// Fields returns an entity's stored enrichment as display fields with provenance,
// ordered by label for stable rendering. Safe to call with no providers wired.
func (s *Service) Fields(ctx context.Context, entityType string, entityID int64) ([]model.EnrichedField, error) {
	rows, err := s.repo.EnrichmentForEntity(ctx, entityType, entityID)
	if err != nil {
		return nil, err
	}
	return s.FieldsFromRows(rows), nil
}

// FieldsFromRows converts pre-fetched enrichment rows to display fields. It lets
// callers that already hold the rows (e.g. getMedia, which uses the same rows for
// the resolver) avoid a second repo round-trip.
func (s *Service) FieldsFromRows(rows []repo.EnrichmentRow) []model.EnrichedField {
	if len(rows) == 0 {
		return nil
	}
	out := make([]model.EnrichedField, 0, len(rows))
	for _, r := range rows {
		// Internal sidecar fields (ADR-054, e.g. _studio_external_ids) are provider→core
		// plumbing the core reads directly — never display them.
		if strings.HasPrefix(r.FieldKey, model.InternalFieldPrefix) {
			continue
		}
		def := registry.Lookup(r.FieldKey)
		out = append(out, model.EnrichedField{
			Canonical:  r.FieldKey,
			Label:      def.Label,
			Display:    def.Display,
			Values:     r.Values,
			Provider:   r.Provider,
			ExternalID: r.ExternalID,
			FetchedAt:  r.FetchedAt,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// sanitizeFields bounds an untrusted provider field map (F22.9b): strips control
// characters, caps value length and count per field, and caps the field count.
func sanitizeFields(in map[string][]string) map[string][]string {
	out := make(map[string][]string, len(in))
	for key, vals := range in {
		if len(out) >= maxFields {
			break
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		cleaned := make([]string, 0, len(vals))
		for _, v := range vals {
			if len(cleaned) >= maxValuesPerField {
				break
			}
			if v = SanitizeFieldValue(key, v); v != "" {
				cleaned = append(cleaned, v)
			}
		}
		if len(cleaned) > 0 {
			out[key] = cleaned
		}
	}
	return out
}

// sanitizeCandidates bounds every candidate a provider returned. src is the
// provider's registry entry — the image_url gate needs its asset-host allowlist.
func sanitizeCandidates(src Source, in []Candidate) []Candidate {
	if len(in) > maxCandidates {
		in = in[:maxCandidates]
	}
	for i := range in {
		in[i].Label = SanitizeValue(in[i].Label)
		in[i].Disambiguation = SanitizeValue(in[i].Disambiguation)
		in[i].ExternalID = strings.TrimSpace(in[i].ExternalID)
		in[i].Namespace = strings.TrimSpace(in[i].Namespace)
		in[i].AutoApply = in[i].Confidence >= StrongMatchThreshold
		in[i].ProfileURL = sanitizeProfileURL(in[i].ProfileURL)
		in[i].Detail = sanitizeDetail(in[i].Detail)
		in[i].ImageURL = sanitizeImageURL(src, in[i].ImageURL)
	}
	return in
}

// sanitizeImageURL bounds a candidate's provider-supplied image_url (F64, contract
// §2.3): it becomes an <img src> in the owner's browser, so it must pass the very
// gate a render:image_url field value passes — assetHostAllowed, i.e. checkHost's
// scheme + allowlist + https-off-base policy (ADR-039/ADR-056). Anything else is
// cleared rather than erroring; the candidate stays usable behind a monogram. An
// over-cap URL is cleared, not truncated — a truncated image URL is never useful.
func sanitizeImageURL(src Source, raw string) string {
	if len(raw) > maxFieldLen {
		return ""
	}
	raw = SanitizeValue(raw)
	if raw == "" || !assetHostAllowed(src, raw) {
		return ""
	}
	return raw
}

// sanitizeProfileURL bounds a candidate's provider-supplied profile_url (F47,
// RD6/P1-1): only an http(s) URL survives. It becomes a picker `href` client-side,
// so a hostile scheme (javascript:, data:, …) is dropped rather than erroring —
// the candidate itself is still usable, just without the "view source" link.
func sanitizeProfileURL(raw string) string {
	raw = SanitizeValue(raw)
	if raw == "" || !validHTTPURL(raw) {
		return ""
	}
	return raw
}

// validHTTPURL reports whether raw parses as an absolute http(s) URL with a host —
// shared by sanitizeProfileURL and ValidateLinkTemplate (link_templates.go), both of
// which validate an outbound-link URL the visitor's browser will navigate, never one
// dialed server-side.
func validHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// SanitizeValue removes control characters (keeping normal whitespace), collapses
// surrounding space, and caps length. A line break becomes a space, so a name or id
// can't fake an extra line. Also used by the writeback handler. A value of a known
// field goes through SanitizeFieldValue instead, which lets long text keep its lines.
func SanitizeValue(v string) string {
	return sanitize(v, false)
}

// SanitizeFieldValue is SanitizeValue for a value of canonical field: a long-text
// field (registry Display long_text — overview, description, bio) keeps its line
// breaks, with \r\n and a lone \r turned into \n (metadata-curation spec F30.6d).
// Every other field collapses them exactly as SanitizeValue does.
func SanitizeFieldValue(field, v string) string {
	return sanitize(v, isLongText(field))
}

// SanitizeValues applies SanitizeValue to each input and drops any that are empty
// after cleaning. Shared by the writeback handler and the durable write queue so
// both apply identical input rules (F30).
func SanitizeValues(in []string) []string {
	return SanitizeFieldValues("", in)
}

// SanitizeFieldValues is SanitizeValues for values of canonical field.
func SanitizeFieldValues(field string, in []string) []string {
	keep := isLongText(field)
	out := make([]string, 0, len(in))
	for _, v := range in {
		if s := sanitize(v, keep); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func isLongText(field string) bool {
	return field != "" && registry.Lookup(field).Display == registry.DisplayLongText
}

func sanitize(v string, keepLines bool) string {
	if keepLines {
		v = strings.ReplaceAll(v, "\r\n", "\n")
	}
	v = strings.Map(func(r rune) rune {
		if keepLines && (r == '\n' || r == '\r') {
			return '\n'
		}
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, v)
	v = strings.TrimSpace(v)
	if len(v) > maxFieldLen {
		// Cut on a character boundary, so a long non-Latin value stays valid UTF-8.
		n := maxFieldLen
		for n > 0 && !utf8.RuneStart(v[n]) {
			n--
		}
		v = v[:n]
	}
	return v
}
