package repo_test

import (
	"context"
	"database/sql"
	"slices"
	"sync"
	"testing"
	"time"

	"holodex/internal/model"
	"holodex/internal/repo"
)

// ADR-099 D4: DrainCompleteness hands each dirty (type, ids) chunk to compute
// and stores what comes back; a drained id compute does not return (soft-
// deleted, or a person with no active video) loses its store rows and its
// dirty flag — never a stale queue row, never a tombstone the drain re-runs
// forever. StoreCompleteness (the detail self-heal) leaves the flag alone.
func TestDrainCompleteness_StoresComputedAndClearsUnscored(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	id, err := r.UpsertVideo(ctx, sampleVideo("/m/a.mkv", "A", nil, nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	// The insert trigger flagged it; the drain scores it.
	var seen []string
	err = r.DrainCompleteness(ctx, func(entityType string, ids []int64) ([]repo.CompletenessRow, error) {
		seen = append(seen, entityType)
		if entityType != "video" || !slices.Equal(ids, []int64{id}) {
			t.Errorf("compute(%s, %v), want (video, [%d])", entityType, ids, id)
		}
		return []repo.CompletenessRow{{
			EntityType: "video", EntityID: id,
			Missing: []repo.MissingFacet{{Canonical: "poster_url", Band: "critical"}},
		}}, nil
	})
	if err != nil || !slices.Equal(seen, []string{"video"}) {
		t.Fatalf("drain: err=%v, compute called for %v", err, seen)
	}
	if got, err := r.StoredMissing(ctx, "video", id); err != nil || len(got) != 1 {
		t.Fatalf("stored = %+v, %v; want one missing facet", got, err)
	}
	if counts, _ := r.MissingFacetCounts(ctx, "video"); len(counts) != 1 || counts[0].Canonical != "poster_url" || counts[0].Count != 1 {
		t.Errorf("missing counts = %+v, want poster_url ×1", counts)
	}
	if dirty, _ := r.DirtyCompleteness(ctx); len(dirty["video"]) != 0 {
		t.Errorf("dirty after drain = %v, want empty", dirty)
	}

	// Self-heal rewrites the row but must not touch the dirty flag.
	if err := r.MarkAllCompletenessDirty(ctx); err != nil {
		t.Fatal(err)
	}
	if err := r.StoreCompleteness(ctx, repo.CompletenessRow{EntityType: "video", EntityID: id}); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.StoredMissing(ctx, "video", id); len(got) != 0 {
		t.Errorf("stored after self-heal = %+v, want no missing", got)
	}
	dirty, _ := r.DirtyCompleteness(ctx)
	if !slices.Equal(dirty["video"], []int64{id}) {
		t.Fatalf("dirty after self-heal = %v, want video %d still flagged", dirty, id)
	}

	// Drain with an empty compute result: the id was drained but not scored.
	if err := r.DrainCompleteness(ctx, func(string, []int64) ([]repo.CompletenessRow, error) { return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if dirty, _ := r.DirtyCompleteness(ctx); len(dirty["video"]) != 0 {
		t.Errorf("dirty after drain = %v, want empty", dirty)
	}
}

// seedDirtyVideos flags n video ids (1..n) dirty without creating the videos: the
// drain handles ids compute doesn't return, so the chunking can be exercised cheaply.
func seedDirtyVideos(t *testing.T, database *sql.DB, n int) {
	t.Helper()
	if _, err := database.Exec(`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?)
		INSERT OR IGNORE INTO completeness_dirty (entity_type, entity_id) SELECT 'video', i FROM s`, n); err != nil {
		t.Fatal(err)
	}
}

// HOLODEX-658: the drain releases writeMu between chunks, so a write waits for one
// chunk, never the whole drain. A write started during chunk 1 has finished before
// chunk 3 is computed, and the id it re-dirtied after chunk 1 was cleared stays dirty
// for the next drain.
func TestDrainCompleteness_WritesInterleaveBetweenChunks(t *testing.T) {
	r, database := newRepoDB(t)
	ctx := context.Background()
	seedDirtyVideos(t, database, 1200) // three chunks of ≤500

	writeDone := make(chan struct{})
	calls := 0
	err := r.DrainCompleteness(ctx, func(_ string, ids []int64) ([]repo.CompletenessRow, error) {
		calls++
		switch calls {
		case 1:
			go func() {
				defer close(writeDone)
				// StoreCompleteness takes writeMu: it is the stand-in for any write.
				if err := r.StoreCompleteness(ctx, repo.CompletenessRow{EntityType: "video", EntityID: ids[0]}); err != nil {
					t.Error(err)
				}
				if _, err := database.Exec(`INSERT INTO completeness_dirty (entity_type, entity_id) VALUES ('video', ?)`, ids[0]); err != nil {
					t.Error(err)
				}
			}()
		case 3:
			select {
			case <-writeDone:
			default:
				t.Error("a write started during chunk 1 was still waiting at chunk 3: the drain held writeMu across chunks")
			}
		}
		// Hold each chunk long enough that the waiting writer pushes sync.Mutex into
		// starvation mode, which hands the lock to it at the next Unlock.
		time.Sleep(20 * time.Millisecond)
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	<-writeDone
	if calls != 3 {
		t.Errorf("compute called %d times, want 3 chunks", calls)
	}
	if dirty, _ := r.DirtyCompleteness(ctx); !slices.Equal(dirty["video"], []int64{1}) {
		t.Errorf("dirty after drain = %v, want video 1 re-dirtied by the interleaved write", dirty["video"])
	}
}

// HOLODEX-658: two drains in flight together each skip the ids the other already
// cleared, so every dirty id is computed once.
func TestDrainCompleteness_ConcurrentDrainsScoreEachIDOnce(t *testing.T) {
	r, database := newRepoDB(t)
	ctx := context.Background()
	seedDirtyVideos(t, database, 1200)

	var mu sync.Mutex
	computed := map[int64]int{}
	var wg sync.WaitGroup
	var compute func(string, []int64) ([]repo.CompletenessRow, error)
	drain := func() {
		defer wg.Done()
		if err := r.DrainCompleteness(ctx, compute); err != nil {
			t.Error(err)
		}
	}
	var second sync.Once
	compute = func(_ string, ids []int64) ([]repo.CompletenessRow, error) {
		// The second drain starts inside the first one's chunk 1, so its snapshot
		// holds chunk 1's ids before the first drain clears them.
		second.Do(func() { wg.Add(1); go drain() })
		mu.Lock()
		for _, id := range ids {
			computed[id]++
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond) // time for the second drain to take its snapshot
		return nil, nil
	}
	wg.Add(1)
	drain()
	wg.Wait()
	if len(computed) != 1200 {
		t.Errorf("computed %d distinct ids, want 1200", len(computed))
	}
	for id, n := range computed {
		if n != 1 {
			t.Errorf("id %d computed %d times, want once", id, n)
		}
	}
	if dirty, _ := r.DirtyCompleteness(ctx); len(dirty) != 0 {
		t.Errorf("dirty after drains = %v, want empty", dirty)
	}
}

// NamedListFilter: the missing-facet predicate and id restriction compose
// with the people list's own active-video join.
func TestListPeopleFiltered_MissingFacetAndIDs(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	id, err := r.UpsertVideo(ctx, sampleVideo("/m/a.mkv", "A", nil, nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ReconcileVideoPeople(ctx, id, []repo.PersonRoleName{{Name: "Ada", Role: "actor"}, {Name: "Bob", Role: "actor"}}, nil); err != nil {
		t.Fatal(err)
	}
	people, err := r.ListPeople(ctx, false)
	if err != nil || len(people) != 2 {
		t.Fatalf("people = %v, %v", people, err)
	}
	ada, bob := people[0].ID, people[1].ID
	for _, row := range []repo.CompletenessRow{
		{EntityType: model.EnrichEntityPerson, EntityID: ada, Missing: []repo.MissingFacet{{Canonical: "photo", Band: "critical"}}},
		{EntityType: model.EnrichEntityPerson, EntityID: bob},
	} {
		if err := r.StoreCompleteness(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	names := func(f repo.NamedListFilter) []string {
		got, err := r.ListPeopleFiltered(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, len(got))
		for i, p := range got {
			out[i] = p.Name
		}
		return out
	}
	if got := names(repo.NamedListFilter{MissingFacets: []string{"photo"}}); !slices.Equal(got, []string{"Ada"}) {
		t.Errorf("missing photo = %v, want [Ada]", got)
	}
	if got := names(repo.NamedListFilter{IDs: []int64{bob}}); !slices.Equal(got, []string{"Bob"}) {
		t.Errorf("ids = %v, want [Bob]", got)
	}
}
