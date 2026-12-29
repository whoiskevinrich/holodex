package writequeue_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"holodex/internal/db"
	"holodex/internal/model"
	"holodex/internal/repo"
	"holodex/internal/writeback"
	"holodex/internal/writequeue"
)

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func newRepo(t *testing.T) *repo.Repo {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return repo.New(database)
}

// seedVideo inserts a video with the given container so TagForField resolves.
func seedVideo(t *testing.T, r *repo.Repo, container string) int64 {
	t.Helper()
	id, err := r.UpsertVideo(context.Background(), &model.Video{
		FilePath: filepath.Join(t.TempDir(), "v.mp4"), FileSize: 1, Title: "t",
		Container: container, FileMtime: time.Now().UTC().Truncate(time.Second),
	}, nil)
	if err != nil {
		t.Fatalf("seed video: %v", err)
	}
	return id
}

// waitFor polls until cond or the deadline.
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before deadline")
}

func TestQueue_WritesAndAudits(t *testing.T) {
	r := newRepo(t)
	id := seedVideo(t, r, "MP4")

	var gotPath atomic.Value
	var gotFields atomic.Int32
	write := func(_ context.Context, path string, fields []writeback.FieldWrite) error {
		gotPath.Store(path)
		gotFields.Store(int32(len(fields)))
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := writequeue.New(r, write, testLogger(), 1, "")
	q.Start(ctx)

	if _, err := q.Enqueue(ctx, id, []writequeue.JobField{
		{Field: "title", Values: []string{"My Film"}, Source: "manual:title"},
		{Field: "genres", Values: []string{"Drama", "Sci-Fi"}, Source: "tmdb:genres"},
	}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	// Worker drains: the file write runs, the queue empties, a job_run is recorded.
	waitFor(t, func() bool {
		n, _ := r.PendingWritebackCount(ctx)
		return n == 0 && gotFields.Load() == 2
	})

	runs, err := r.ListJobRuns(ctx, 30)
	if err != nil {
		t.Fatalf("list job runs: %v", err)
	}
	var wb *model.JobRun
	for i := range runs {
		if runs[i].Kind == model.JobKindWriteback {
			wb = &runs[i]
		}
	}
	if wb == nil || wb.Status != model.JobStatusOK || wb.Updated != 2 {
		t.Fatalf("want a successful writeback job_run with 2 fields, got %+v", wb)
	}
	// Attribution (ADR-071): the run names the video it wrote.
	if wb.EntityType != model.EnrichEntityVideo || wb.EntityID != id {
		t.Errorf("attribution = %q/#%d, want video/#%d", wb.EntityType, wb.EntityID, id)
	}
}

// The post-write hook runs for every successful write, whatever was written
// (ADR-073). It used to be gated to actors/studio writes from non-merge/revert
// sources (ADR-068 D1), so a plain `title` write never re-read the file —
// leaving the DB's copy of its tags, the baseline `in_sync` is computed against,
// describing the pre-write file until an unrelated rescan. Merge-sourced writes
// were excluded too, which is the same bug across every video in a merge.
func TestQueue_PostWriteHookRunsForEveryWrite(t *testing.T) {
	cases := []struct {
		name  string
		field writequeue.JobField
	}{
		{"plain replace field", writequeue.JobField{Field: "title", Values: []string{"My Film"}, Source: "tmdb:title"}},
		{"entity field", writequeue.JobField{Field: "actors", Values: []string{"A Person"}, Source: "manual:actors"}},
		{"merge propagation", writequeue.JobField{Field: "actors", Values: []string{"Canonical"}, Source: writequeue.SourceMerge}},
		{"revert", writequeue.JobField{Field: "title", Values: []string{"Prior"}, Source: writequeue.SourceRevert}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRepo(t)
			id := seedVideo(t, r, "MP4")

			var hookCalls atomic.Int32
			var hookVideo atomic.Int64
			write := func(context.Context, string, []writeback.FieldWrite) error { return nil }

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			q := writequeue.New(r, write, testLogger(), 1, "")
			q.SetPostWrite(func(_ context.Context, videoID int64, _ string, _ *repo.WrittenPoster) {
				hookVideo.Store(videoID)
				hookCalls.Add(1)
			})
			q.Start(ctx)

			if _, err := q.Enqueue(ctx, id, []writequeue.JobField{tc.field}); err != nil {
				t.Fatalf("enqueue: %v", err)
			}
			waitFor(t, func() bool {
				n, _ := r.PendingWritebackCount(ctx)
				return n == 0 && hookCalls.Load() == 1
			})
			if got := hookVideo.Load(); got != id {
				t.Errorf("post-write hook got video %d, want %d", got, id)
			}
		})
	}
}

// R23: the On writeback rename runs after the write and before the read-back, which gets the new
// path. A refused rename leaves the write successful and the read-back on the old path.
func TestQueue_WritebackRenameBeforeReadBack(t *testing.T) {
	for _, refused := range []bool{false, true} {
		t.Run(map[bool]string{false: "renamed", true: "refused"}[refused], func(t *testing.T) {
			r := newRepo(t)
			id := seedVideo(t, r, "MP4")
			old, _ := r.PathByID(context.Background(), id)
			renamed := filepath.Join(filepath.Dir(old), "New.mp4")

			var order []string
			var mu sync.Mutex
			var hookPath string
			log := func(s string) { mu.Lock(); order = append(order, s); mu.Unlock() }
			write := func(context.Context, string, []writeback.FieldWrite) error { log("write"); return nil }

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			q := writequeue.New(r, write, testLogger(), 1, "")
			q.SetWritebackRename(func(context.Context, int64) (string, error) {
				log("rename")
				if refused {
					return old, errors.New("the name is taken")
				}
				return renamed, nil
			})
			q.SetPostWrite(func(_ context.Context, _ int64, path string, _ *repo.WrittenPoster) {
				mu.Lock()
				hookPath = path
				mu.Unlock()
				log("read-back")
			})
			q.Start(ctx)
			if _, err := q.Enqueue(ctx, id, []writequeue.JobField{{Field: "title", Values: []string{"New"}, Source: "manual:title"}}); err != nil {
				t.Fatalf("enqueue: %v", err)
			}
			waitFor(t, func() bool {
				n, _ := r.PendingWritebackCount(ctx)
				mu.Lock()
				defer mu.Unlock()
				return n == 0 && len(order) == 3
			})
			want := renamed
			if refused {
				want = old
			}
			mu.Lock()
			if strings.Join(order, ",") != "write,rename,read-back" || hookPath != want {
				t.Errorf("refused=%v: order %v, read-back path %q, want %q", refused, order, hookPath, want)
			}
			mu.Unlock()
			runs, _ := r.ListJobRuns(ctx, 30)
			if len(runs) == 0 || runs[0].Status != model.JobStatusOK {
				t.Errorf("refused=%v: the write did not succeed: %+v", refused, runs)
			}
		})
	}
}

// A merge propagates under a shared, non-numeric batch id (api.mergeBatchID:
// "merge-person-N-M"). The run must carry it verbatim in batch_id, because that
// is what the Revert control now reads. Previously the id was only recoverable
// from the free-text detail line via `/· batch (\d+)/`, which requires digits —
// so Revert never appeared for a merge batch, the exact multi-video case the
// shared batch id (migration 0027) exists for.
func TestQueue_RecordsSharedMergeBatchID(t *testing.T) {
	r := newRepo(t)
	id := seedVideo(t, r, "MP4")
	const mergeBatch = "merge-person-7-9"

	write := func(context.Context, string, []writeback.FieldWrite) error { return nil }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := writequeue.New(r, write, testLogger(), 1, "")
	q.Start(ctx)

	// Pre-seed the snapshot for (batch, video) so snapshotBeforeWrite takes its
	// already-captured early return — the crash-retry path — instead of reading
	// the real container. Keeps this a unit test with no ffmpeg/exiftool
	// dependency; the full I/O path is covered in snapshot_test.go.
	if err := r.InsertWritebackSnapshots(ctx, id, mergeBatch, map[string]string{"title": "Original"}); err != nil {
		t.Fatalf("seed snapshot: %v", err)
	}
	if _, err := q.EnqueueMany(ctx, []writequeue.BatchJob{{
		VideoID: id,
		Fields:  []writequeue.JobField{{Field: "title", Values: []string{"X"}, Source: "merge:title"}},
	}}, mergeBatch); err != nil {
		t.Fatalf("enqueue many: %v", err)
	}
	waitFor(t, func() bool {
		n, _ := r.PendingWritebackCount(ctx)
		return n == 0
	})

	runs, err := r.ListJobRuns(ctx, 30)
	if err != nil {
		t.Fatalf("list job runs: %v", err)
	}
	var wb *model.JobRun
	for i := range runs {
		if runs[i].Kind == model.JobKindWriteback {
			wb = &runs[i]
		}
	}
	if wb == nil {
		t.Fatalf("no writeback job_run recorded, got %+v", runs)
	}
	if wb.BatchID != mergeBatch {
		t.Errorf("batch id = %q, want %q — Revert reads this field", wb.BatchID, mergeBatch)
	}
}

// A failed pre-write snapshot read must not detach the run from its batch. The
// tag-sync dialog counts done/failed from job_runs by batch_id, so a run filed
// under "" left it at "0 of N" for the whole sync.
func TestQueue_SnapshotReadFailureKeepsBatchID(t *testing.T) {
	r := newRepo(t)
	a := seedVideo(t, r, "MP4")
	b := seedVideo(t, r, "MP4")
	const syncBatch = "tag-writeback-sync-1"

	var calls atomic.Int32
	write := func(context.Context, string, []writeback.FieldWrite) error {
		if calls.Add(1) == 2 {
			return errors.New("boom")
		}
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := writequeue.New(r, write, testLogger(), 1, "")
	writequeue.SetFileReaders(q,
		func(context.Context, string, string) (map[string][]string, error) { return nil, nil },
		func(context.Context, string, []writeback.Mapped) (map[string]string, error) {
			return nil, errors.New("exiftool: exit status 1")
		})
	q.Start(ctx)

	if _, err := q.EnqueueMany(ctx, []writequeue.BatchJob{
		{VideoID: a, Fields: []writequeue.JobField{{Field: "title", Values: []string{"A"}}}},
		{VideoID: b, Fields: []writequeue.JobField{{Field: "title", Values: []string{"B"}}}},
	}, syncBatch); err != nil {
		t.Fatalf("enqueue many: %v", err)
	}
	waitFor(t, func() bool {
		n, _ := r.PendingWritebackCount(ctx)
		return n == 0
	})

	pending, running, done, failed, err := r.GetWritebackBatchStatus(ctx, syncBatch)
	if err != nil {
		t.Fatalf("batch status: %v", err)
	}
	if pending != 0 || running != 0 || done != 1 || failed != 1 {
		t.Errorf("batch status = pending %d running %d done %d failed %d, want 0/0/1/1",
			pending, running, done, failed)
	}
}

// TestQueue_EnqueueMany_OneCallEnqueuesEveryJob is F48.8's bulk enqueue path:
// several videos' jobs, submitted in one EnqueueMany call, all end up
// queued and all drain — the single-transaction insert (EnqueueWritebackBatch)
// doesn't drop or reorder anything. Jobs with no fields are skipped.
func TestQueue_EnqueueMany_OneCallEnqueuesEveryJob(t *testing.T) {
	r := newRepo(t)
	a := seedVideo(t, r, "MP4")
	b := seedVideo(t, r, "MP4")

	var written atomic.Int32
	write := func(context.Context, string, []writeback.FieldWrite) error {
		written.Add(1)
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := writequeue.New(r, write, testLogger(), 1, "")
	q.Start(ctx)

	ids, err := q.EnqueueMany(ctx, []writequeue.BatchJob{
		{VideoID: a, Fields: []writequeue.JobField{{Field: "title", Values: []string{"A"}}}},
		{VideoID: b, Fields: []writequeue.JobField{{Field: "title", Values: []string{"B"}}}},
		{VideoID: seedVideo(t, r, "MP4"), Fields: nil}, // no fields — must be skipped, not enqueued
	}, "shared-batch")
	if err != nil {
		t.Fatalf("enqueue many: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("enqueued job ids = %v, want 2 (the empty-fields job skipped)", ids)
	}

	waitFor(t, func() bool {
		n, _ := r.PendingWritebackCount(ctx)
		return n == 0 && written.Load() == 2
	})
}

// TestQueue_EnqueueMany_EmptyIsNoop confirms an all-empty-fields batch
// enqueues nothing rather than erroring or creating empty rows.
func TestQueue_EnqueueMany_EmptyIsNoop(t *testing.T) {
	r := newRepo(t)
	write := func(context.Context, string, []writeback.FieldWrite) error { return nil }
	q := writequeue.New(r, write, testLogger(), 1, "")

	ids, err := q.EnqueueMany(context.Background(), nil, "batch")
	if err != nil || len(ids) != 0 {
		t.Fatalf("enqueue many (nil) = %v, err=%v, want none", ids, err)
	}
	ids, err = q.EnqueueMany(context.Background(), []writequeue.BatchJob{{VideoID: 1, Fields: nil}}, "batch")
	if err != nil || len(ids) != 0 {
		t.Fatalf("enqueue many (empty fields) = %v, err=%v, want none", ids, err)
	}
}

func TestQueue_FailureMarksFailedAndKeepsRow(t *testing.T) {
	r := newRepo(t)
	id := seedVideo(t, r, "MP4")

	write := func(_ context.Context, _ string, _ []writeback.FieldWrite) error {
		return errors.New("boom")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := writequeue.New(r, write, testLogger(), 1, "")
	q.Start(ctx)

	if _, err := q.Enqueue(ctx, id, []writequeue.JobField{{Field: "title", Values: []string{"X"}}}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	// A failed write keeps the row (status=failed) so it isn't silently lost, and the
	// original file is untouched (the stub never wrote). The pending count is 0 because
	// 'failed' is terminal (not pending/running).
	waitFor(t, func() bool {
		n, _ := r.PendingWritebackCount(ctx)
		return n == 0
	})
	runs, _ := r.ListJobRuns(ctx, 30)
	if len(runs) == 0 || runs[0].Kind != model.JobKindWriteback || runs[0].Status != model.JobStatusErr {
		t.Fatalf("want a failed writeback job_run, got %+v", runs)
	}
}

func TestQueue_RecoverRunningRequeues(t *testing.T) {
	r := newRepo(t)
	id := seedVideo(t, r, "MP4")
	ctx := context.Background()

	// Simulate a crash: enqueue then claim (→ running) but never finish.
	if _, err := r.EnqueueWriteback(ctx, id, `[{"field":"title","values":["X"]}]`, ""); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if _, err := r.ClaimNextWriteback(ctx); err != nil {
		t.Fatalf("claim: %v", err)
	}

	// A fresh queue's boot recovery should requeue the running row and a worker drains it.
	var wrote sync.WaitGroup
	wrote.Add(1)
	var once sync.Once
	write := func(_ context.Context, _ string, _ []writeback.FieldWrite) error {
		once.Do(wrote.Done)
		return nil
	}
	qctx, cancel := context.WithCancel(ctx)
	defer cancel()
	writequeue.New(r, write, testLogger(), 1, "").Start(qctx)

	done := make(chan struct{})
	go func() { wrote.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("recovered job was not re-run")
	}
}
