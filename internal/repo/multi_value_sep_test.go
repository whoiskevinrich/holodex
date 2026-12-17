package repo_test

import (
	"context"
	"slices"
	"testing"

	"holodex/internal/repo"
)

// TestEnrichmentMultiValueSeparator covers HOLODEX-668: a long-text value's line
// breaks are content and read back as one value, while a multi-value field still
// splits back into its values.
func TestEnrichmentMultiValueSeparator(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	id := seedVideo(t, r, "/m/a.mkv")
	if err := r.UpsertEnrichment(ctx, "video", id, "provider-1", "x", map[string][]string{
		"overview": {"One.\n\nTwo."},
		"actors":   {"Ann", "Bo"},
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := r.EnrichmentForEntity(ctx, "video", id)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, row := range rows {
		got[row.FieldKey] = row.Values
	}
	if !slices.Equal(got["overview"], []string{"One.\n\nTwo."}) {
		t.Errorf("overview = %q, want one value with its line breaks", got["overview"])
	}
	if !slices.Equal(got["actors"], []string{"Ann", "Bo"}) {
		t.Errorf("actors = %q, want [Ann Bo]", got["actors"])
	}
}

// TestChangeSigIgnoresSeparatorMigration covers the code-review finding on HOLODEX-668:
// migration 0082 rewrites a multi-value row from newline-joined to unit-separator-joined.
// That is no change made in Holodex, so the video's fingerprint and changed_at must not move.
func TestChangeSigIgnoresSeparatorMigration(t *testing.T) {
	r, database := newRepoWithDB(t)
	ctx := context.Background()
	id := seedVideo(t, r, "/m/a.mkv")
	if _, err := database.Exec(`INSERT INTO entity_enrichment (entity_type, entity_id, provider, field_key, value, external_id, fetched_at)
		VALUES ('video', ?, 'provider-1', 'actors', 'Ann'||char(10)||'Bo', 'x:1', '2026-01-01T00:00:00Z')`, id); err != nil {
		t.Fatal(err)
	}
	store := func() (sig, changed string) {
		t.Helper()
		// The enrichment write dirtied the video; the drain is what stamps the fingerprint.
		if err := r.DrainCompleteness(ctx, func(et string, ids []int64) ([]repo.CompletenessRow, error) {
			out := make([]repo.CompletenessRow, len(ids))
			for i, v := range ids {
				out[i] = repo.CompletenessRow{EntityType: et, EntityID: v}
			}
			return out, nil
		}); err != nil {
			t.Fatal(err)
		}
		if err := database.QueryRow(`SELECT change_sig, changed_at FROM videos WHERE id = ?`, id).Scan(&sig, &changed); err != nil {
			t.Fatal(err)
		}
		return sig, changed
	}
	store() // first fingerprint
	// A later real change stamps a non-null changed_at; the rewrite below must not.
	sig1, changed1 := store()
	if _, err := database.Exec(`UPDATE entity_enrichment SET value = replace(value, char(10), char(31))`); err != nil {
		t.Fatal(err)
	}
	sig2, changed2 := store()
	if sig1 != sig2 || changed1 != changed2 {
		t.Errorf("separator rewrite moved the fingerprint: sig %q -> %q, changed_at %q -> %q", sig1, sig2, changed1, changed2)
	}
}
