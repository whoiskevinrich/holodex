package enrich

import (
	"context"
	"time"

	"holodex/internal/model"
)

// Match is a persisted provider link for an entity: the provider name and the
// external record id it was confirmed against (F31, ADR-047). A refresh re-fetches
// each match without re-prompting for identity.
type Match struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
	// FetchedAt is when the provider's rows were last stored — RefreshPair's
	// staleness input (F66 RD2). Not part of the API payload.
	FetchedAt time.Time `json:"-"`
}

// ProviderMatches returns the providers an entity is currently linked to, each with
// the external id it was confirmed against, so a refresh can re-fetch them with no
// picker (F31.3). Derived from the shadow store; a provider whose rows carry no
// external id is skipped (re-enrich needs the id). Order is stable — the store
// returns rows ordered by provider, and the first row per provider wins the id.
// FetchedAt is the newest of the provider's rows: the store is additive, so a key
// the provider stopped sending keeps its older row, which must not make a freshly
// refreshed pair look stale.
func (s *Service) ProviderMatches(ctx context.Context, entityType string, entityID int64) ([]Match, error) {
	rows, err := s.repo.EnrichmentForEntity(ctx, entityType, entityID)
	if err != nil {
		return nil, err
	}
	index := map[string]int{}
	var out []Match
	for _, row := range rows {
		if row.ExternalID == "" {
			continue
		}
		i, ok := index[row.Provider]
		if !ok {
			index[row.Provider] = len(out)
			out = append(out, Match{Provider: row.Provider, ExternalID: row.ExternalID, FetchedAt: row.FetchedAt})
			continue
		}
		if row.FetchedAt.After(out[i].FetchedAt) {
			out[i].FetchedAt = row.FetchedAt
		}
	}
	return out, nil
}

// ReEnrich re-fetches and stores one provider's data for an entity using a known
// external id, WITHOUT recording its own activity row — a refresh records a single
// combined row for the whole operation (F31, ADR-047). It is the non-recording
// twin of Enrich; the identity is reused, never re-prompted. It writes only the
// provider's shadow-store layer, never the file-extracted fields (the
// non-destructive layering invariant).
func (s *Service) ReEnrich(ctx context.Context, entityType string, entityID int64, provider, externalID string) ([]model.EnrichedField, error) {
	// ReEnrich's only caller (POST /media/{id}/refresh, mounted inside requireOwner)
	// is video-only — downloadAssets only runs for EnrichEntityPerson, so the gallery
	// cap bypass (HOLODEX-174) is inert here today. Left true rather than plumbed
	// from an actual auth check because refresh.Service has no request/auth
	// awareness to derive it from; revisit if ReEnrich ever gains a person caller.
	fields, _, err := s.runEnrich(ctx, entityType, entityID, provider, externalID, true, false)
	return fields, err
}
