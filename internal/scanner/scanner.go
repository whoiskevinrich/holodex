// Package scanner walks MEDIA_PATH, extracts metadata, and reconciles the index.
//
// Design (ADR-011, ADR-018):
//   - Walk recursively; if FollowSymlinks, resolve each entry to its canonical
//     path (filepath.EvalSymlinks) and dedup via a visited-set — this also makes
//     symlink-loop detection automatic.
//   - For each file compare (size, mtime) against the stored row:
//     no row            -> extract + insert
//     unchanged         -> skip (no extraction subprocess)
//     size/mtime differ -> re-extract + update
//   - Files modified within MinAge are skipped this cycle (mid-copy guard).
//   - Active rows not seen during the walk are marked active=false.
package scanner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"holodex/internal/metadata"
	"holodex/internal/model"
	"holodex/internal/repo"
)

type Config struct {
	MediaPath      string
	FollowSymlinks bool
	MaxDepth       int
	MinAge         time.Duration
	Workers        int
}

// Repository is the subset of the data layer the scanner needs (ADR-018).
type Repository interface {
	StatByPath(ctx context.Context, path string) (stat repo.VideoStat, ok bool, err error)
	UpsertVideo(ctx context.Context, v *model.Video, extra []model.ExtraMetadata) (int64, error)
	DeactivateExcept(ctx context.Context, seenIDs []int64, spare []string) (int64, error)
	Reactivate(ctx context.Context, id int64) error
	SetContentFingerprint(ctx context.Context, id int64, fp string) error
	HasSizeTwin(ctx context.Context, size int64) (bool, error)
	MoveCandidates(ctx context.Context, v *model.Video) ([]repo.MoveCandidate, error)
	RepointVideo(ctx context.Context, id int64, v *model.Video, extra []model.ExtraMetadata) error
	FoldPairs(ctx context.Context) ([]repo.FoldPair, []int64, error)
	FoldMovedVideo(ctx context.Context, older, newer int64) error
	// The F86 rename journal: a pending rename's target belongs to its video, and a repoint
	// finishes a pending rename or locks a hand-edited name.
	PendingRenameTarget(ctx context.Context, path string) (int64, bool, error)
	NoteRepointed(ctx context.Context, id int64, oldPath, newPath string) error
	PathByID(ctx context.Context, id int64) (string, error)
	LibraryCounts(ctx context.Context) (repo.LibraryCounts, error)
}

// Extractor reads embedded metadata for one file.
type Extractor interface {
	Extract(ctx context.Context, path string) (metadata.Extracted, error)
}

// Thumbnailer is the thumbnail pipeline seam (ADR-009). After indexing a file the
// scanner extracts embedded cover art (Tier 1) or, failing that, enqueues the
// file for background frame generation (Tier 2). Optional — nil disables both.
type Thumbnailer interface {
	ExtractEmbedded(ctx context.Context, id int64, path string) (bool, error)
	Enqueue(id int64)
}

// Metrics is the observability seam (F13.2): each completed pass reports its
// duration and how many files it (re)indexed. Optional — nil disables it.
type Metrics interface {
	ObserveScan(d time.Duration, indexed int)
}

// JobRecorder durably records a completed pass for the activity history (F21.3,
// ADR-028). Optional — nil disables recording. Best-effort: a failure here is
// logged and never affects the scan (ADR-019 NFR).
type JobRecorder interface {
	RecordJobRun(ctx context.Context, run model.JobRun) error
}

type Scanner struct {
	cfg      Config
	log      *slog.Logger
	repo     Repository
	ext      Extractor
	thumbs   Thumbnailer
	metrics  Metrics
	recorder JobRecorder
	relink   func(context.Context, int64) error // F38: re-derive studio links post-upsert
	extract  func(context.Context, int64) error // F48.5c: filename extraction post-upsert
	scanMu   sync.Mutex                         // ensures only one reconciliation pass runs at a time
	baseCtx  context.Context                    // server-lifetime ctx for manual rescans (F13.3)

	// Live status for the activity surface (F21.2), independent of scanMu so a
	// status read never blocks behind a running pass.
	statusMu  sync.Mutex
	running   bool
	curTrig   string
	startedAt time.Time
	lastRun   *model.ScanSummary
	nextSched time.Time
}

func New(cfg Config, log *slog.Logger, repo Repository, ext Extractor) *Scanner {
	if cfg.Workers <= 0 {
		cfg.Workers = 4
	}
	return &Scanner{cfg: cfg, log: log, repo: repo, ext: ext}
}

// SetThumbnailer wires the thumbnail pipeline. Called once at startup before Run.
func (s *Scanner) SetThumbnailer(t Thumbnailer) { s.thumbs = t }

// SetBaseContext supplies the server-lifetime context used by manually-triggered
// rescans (TriggerRescan), so an admin rescan is cancelled on shutdown rather than
// when the HTTP request returns. Call once at startup before Run; without it
// manual rescans fall back to context.Background().
func (s *Scanner) SetBaseContext(ctx context.Context) { s.baseCtx = ctx }

// SetMetrics wires scan-duration / indexed-files instrumentation (F13.2). Called
// once at startup before Run; nil leaves the scanner uninstrumented.
func (s *Scanner) SetMetrics(m Metrics) { s.metrics = m }

// SetRelinker wires studio-link derivation (F38, ADR-053): after each video upsert
// the scanner re-derives the video's studio links from its resolved `studio` field.
// Called once at startup before Run; nil disables it (links then rely on the startup
// backfill + owner actions). Best-effort — a relink error is logged, never failing
// the scan.
func (s *Scanner) SetRelinker(fn func(context.Context, int64) error) { s.relink = fn }

// SetExtractionRunner wires the filename-extraction pipeline (F48.5c,
// ADR-067): after each video upsert the scanner runs F48.1-F48.4 for that
// video, so a freshly scanned file with a matching filename pattern gets its
// high-confidence fields populated automatically. Called once at startup
// before Run; nil disables it (extraction then only runs via the on-demand
// or batch triggers). Best-effort — an extraction error is logged, never
// failing the scan, mirroring SetRelinker.
func (s *Scanner) SetExtractionRunner(fn func(context.Context, int64) error) { s.extract = fn }

// SetJobRecorder wires durable job-history recording (F21.3). Called once at
// startup before Run; nil disables recording.
func (s *Scanner) SetJobRecorder(rec JobRecorder) { s.recorder = rec }

// Status reports the scanner's current state for the activity surface (F21.2).
// It is lock-light: it never contends with a running pass (which holds scanMu,
// not statusMu).
func (s *Scanner) Status() model.ScanStatus {
	s.statusMu.Lock()
	defer s.statusMu.Unlock()
	st := model.ScanStatus{State: "idle"}
	if s.running {
		st.State = "running"
		st.Trigger = s.curTrig
		started := s.startedAt
		st.StartedAt = &started
	} else if s.lastRun != nil {
		st.Trigger = s.lastRun.Trigger
	}
	if s.lastRun != nil {
		lr := *s.lastRun
		st.LastRun = &lr
	}
	if !s.nextSched.IsZero() {
		next := s.nextSched
		st.NextScheduledAt = &next
	}
	return st
}

func (s *Scanner) markRunning(trigger string, start time.Time) {
	s.statusMu.Lock()
	s.running, s.curTrig, s.startedAt = true, trigger, start
	s.statusMu.Unlock()
}

func (s *Scanner) markDone(sum model.ScanSummary) {
	s.statusMu.Lock()
	s.running = false
	cp := sum
	s.lastRun = &cp
	s.statusMu.Unlock()
}

func (s *Scanner) setNextScheduled(t time.Time) {
	s.statusMu.Lock()
	s.nextSched = t
	s.statusMu.Unlock()
}

var mediaExts = map[string]struct{}{".mp4": {}, ".mkv": {}}

func isMedia(name string) bool {
	_, ok := mediaExts[strings.ToLower(filepath.Ext(name))]
	return ok
}

// stats accumulates a scan-cycle summary (ADR-019).
type stats struct {
	mu                                    sync.Mutex
	seen, added, updated, skipped, errors int
	repointed, folded, ambiguous          int // moves recognised / healed / declined (F79)
	seenIDs                               []int64
	failures                              []string // first maxReportedFailures per-file failures
	// held are new files with a size twin, extracted but not inserted until the
	// walk ends and the missing rows are known (matchHeld).
	held []heldFile
	// ambiguousIDs are rows matchHeld inserted after declining an ambiguous
	// match, so foldMoves doesn't count the same file a second time.
	ambiguousIDs map[int64]bool
	// unreadable are directories below the root the walk couldn't resolve or read,
	// each ending in a path separator. Their rows are spared from deactivation, so a
	// read error never makes a video missing (F95 P0-3). Written only by the walk.
	unreadable []string
	// root is the canonical media root, set by the walk before it sends any path
	// (so workers read it after the channel handoff, without the lock).
	root string
}

// maxReportedFailures caps how many failing files a scan's job row names; the
// rest are counted as "+N more" (HOLODEX-560).
const maxReportedFailures = 3

func (s *stats) recordSeen(id int64) {
	s.mu.Lock()
	s.seenIDs = append(s.seenIDs, id)
	s.mu.Unlock()
}

// heldFile is a new file waiting for the post-walk move match.
type heldFile struct {
	path string
	v    *model.Video
	ex   metadata.Extracted
}

func (s *stats) hold(h heldFile) { s.mu.Lock(); s.held = append(s.held, h); s.mu.Unlock() }

func (s *stats) incSeen()    { s.mu.Lock(); s.seen++; s.mu.Unlock() }
func (s *stats) incAdded()   { s.mu.Lock(); s.added++; s.mu.Unlock() }
func (s *stats) incUpdated() { s.mu.Lock(); s.updated++; s.mu.Unlock() }
func (s *stats) incSkipped() { s.mu.Lock(); s.skipped++; s.mu.Unlock() }

func (s *stats) incRepointed() { s.mu.Lock(); s.repointed++; s.mu.Unlock() }
func (s *stats) incAmbiguous() { s.mu.Lock(); s.ambiguous++; s.mu.Unlock() }
func (s *stats) incFolded()    { s.mu.Lock(); s.folded++; s.mu.Unlock() }

func (s *stats) fail(failure string) {
	s.mu.Lock()
	s.errors++
	if len(s.failures) < maxReportedFailures {
		s.failures = append(s.failures, failure)
	}
	s.mu.Unlock()
}

// ScanOnce performs a single reconciliation pass over MediaPath. Concurrent
// callers (the periodic ticker and the fs-watcher) are serialized so two passes
// never race on the seen-set / removal reconciliation.
func (s *Scanner) ScanOnce(ctx context.Context) error {
	return s.scanTriggered(ctx, model.TriggerPeriodic)
}

// scanTriggered runs one pass tagged with its trigger, guarding the MEDIA_PATH
// and single-pass invariants shared by every entry point.
func (s *Scanner) scanTriggered(ctx context.Context, trigger string) error {
	if s.cfg.MediaPath == "" {
		s.log.Warn("MEDIA_PATH not set; skipping scan")
		return nil
	}
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	return s.scanLocked(ctx, trigger)
}

// ErrNoMediaPath is returned by TriggerRescan when no media path is configured,
// so the caller can say so instead of reporting a scan as already running
// (HOLODEX-563).
var ErrNoMediaPath = errors.New("no media path is configured (MEDIA_PATH)")

// TriggerRescan starts a full reconciliation pass in the background (F13.3),
// returning true if it started one and false if a scan was already running — in
// which case the in-flight pass already satisfies the request — or
// ErrNoMediaPath when there is nothing to scan. It is the seam behind
// POST /api/v1/admin/rescan: the handler returns 202 immediately while the
// scan proceeds. Concurrent triggers are deduplicated by the same scanMu that
// serializes the periodic and watch-driven passes, so spamming the endpoint can
// never stack up passes.
func (s *Scanner) TriggerRescan() (bool, error) {
	if s.cfg.MediaPath == "" {
		return false, ErrNoMediaPath
	}
	if !s.scanMu.TryLock() {
		return false, nil
	}
	ctx := s.baseCtx
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		defer s.scanMu.Unlock()
		if err := s.scanLocked(ctx, model.TriggerManual); err != nil {
			s.log.Error("admin rescan failed", "err", err)
		}
	}()
	return true, nil
}

// scanLocked runs one reconciliation pass tagged with its trigger. The caller
// must hold scanMu.
func (s *Scanner) scanLocked(ctx context.Context, trigger string) error {
	start := time.Now()
	s.markRunning(trigger, start)
	st := &stats{}

	jobs := make(chan string, s.cfg.Workers*2)
	var wg sync.WaitGroup
	for i := 0; i < s.cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				s.index(ctx, path, st)
			}
		}()
	}

	walkErr := s.walk(ctx, jobs, st)
	close(jobs)
	wg.Wait()

	// The seen set is complete only now, so held files are matched against the
	// missing rows here, before deactivation can hide a row about to be repointed.
	s.matchHeld(ctx, st)

	// Guard against mass-deactivation from a transiently empty/unreadable media
	// root (issue #26): a single walk that sees zero media files would otherwise
	// deactivate the entire library. A genuinely-empty root is indistinguishable
	// from a mount glitch, so err toward keeping rows — a later walk that sees the
	// files reactivates them, whereas a wrongful sweep hides everything until manual
	// recovery. (When the library is truly empty there are no active rows to sweep.)
	//
	// An empty walk over a library that still has active videos is most likely an
	// unmounted share, so it is also recorded as a failed run (HOLODEX-560).
	var removed int64
	var activeWhenEmpty int
	if st.seen == 0 {
		s.log.Warn("scan saw zero media files; skipping deactivation to avoid hiding a transiently-empty media root",
			"media_path", s.cfg.MediaPath)
		if walkErr == nil {
			if c, err := s.repo.LibraryCounts(ctx); err != nil {
				s.log.Warn("library count after empty walk failed", "err", err)
			} else {
				activeWhenEmpty = c.VideosActive
			}
		}
	} else if n, err := s.repo.DeactivateExcept(ctx, st.seenIDs, st.unreadable); err != nil {
		s.log.Error("reconcile removed files failed", "err", err)
	} else {
		removed = n
		s.foldMoves(ctx, st)
	}

	dur := time.Since(start)
	if s.metrics != nil {
		s.metrics.ObserveScan(dur, st.added+st.updated)
	}

	sum := model.ScanSummary{
		Trigger:    trigger,
		FinishedAt: time.Now().UTC(),
		DurationMs: dur.Milliseconds(),
		Seen:       st.seen, Added: st.added, Updated: st.updated,
		Removed: int(removed), Skipped: st.skipped, Errors: st.errors,
		Moved: st.repointed + st.folded, Ambiguous: st.ambiguous,
	}
	s.markDone(sum)
	s.recordRun(start, sum, scanFailure(walkErr, activeWhenEmpty, st), moveDetail(st))

	s.log.Info("scan complete",
		"media_path", s.cfg.MediaPath,
		"trigger", trigger, // initial | periodic | watch | manual — explains off-cadence passes
		"seen", st.seen, "added", st.added, "updated", st.updated,
		"removed", removed, "skipped", st.skipped, "errors", st.errors,
		"repointed", st.repointed, "folded", st.folded, "ambiguous", st.ambiguous,
		"duration_ms", dur.Milliseconds())
	return walkErr
}

// moveDetail is the scan row's detail line for move recognition (F79 P0-7):
// moves recognised this pass, found during the scan or healed from earlier, and
// matches declined as ambiguous. Empty when both are zero.
func moveDetail(st *stats) string {
	var parts []string
	if n := st.repointed + st.folded; n > 0 {
		parts = append(parts, plural(n, "moved file recognised", "moved files recognised"))
	}
	if st.ambiguous > 0 {
		parts = append(parts, plural(st.ambiguous, "ambiguous match skipped", "ambiguous matches skipped"))
	}
	return strings.Join(parts, "; ")
}

// scanFailure says why a pass should be recorded as a failed run, or "" when it
// ran clean (HOLODEX-560). Per-file failures still never abort the pass, but they
// mark it failed so the digest's Recent Failures surfaces them, naming the first
// few files relative to the media root.
func scanFailure(walkErr error, activeWhenEmpty int, st *stats) string {
	var parts []string
	if walkErr != nil {
		parts = append(parts, walkErr.Error())
	}
	if activeWhenEmpty > 0 {
		parts = append(parts, fmt.Sprintf(
			"media root has no media files while %s active; is it mounted?",
			plural(activeWhenEmpty, "video is", "videos are")))
	}
	if n := len(st.unreadable); n > 0 {
		parts = append(parts, plural(n, "folder couldn't be read; its videos are kept",
			"folders couldn't be read; their videos are kept"))
	}
	if st.errors > 0 {
		msg := fmt.Sprintf("%s failed: %s", plural(st.errors, "file", "files"), strings.Join(st.failures, "; "))
		if more := st.errors - len(st.failures); more > 0 {
			msg += fmt.Sprintf("; +%d more", more)
		}
		parts = append(parts, msg)
	}
	return strings.Join(parts, "; ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// recordRun persists a completed pass to the activity history (F21.3). A non-empty
// failure (see scanFailure) marks the run "error". The write uses a detached,
// bounded context so a pass that finished during shutdown still records.
// Best-effort: errors are logged, never propagated.
func (s *Scanner) recordRun(start time.Time, sum model.ScanSummary, failure, detail string) {
	if s.recorder == nil {
		return
	}
	status := model.JobStatusOK
	if failure != "" {
		status = model.JobStatusErr
	}
	run := model.JobRun{
		Kind: model.JobKindScan, Trigger: sum.Trigger, Status: status,
		StartedAt: start.UTC(), FinishedAt: sum.FinishedAt, DurationMs: sum.DurationMs,
		Seen: sum.Seen, Added: sum.Added, Updated: sum.Updated,
		Removed: sum.Removed, Skipped: sum.Skipped, Errors: sum.Errors,
		ErrorMessage: failure, Detail: detail,
	}
	recCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.recorder.RecordJobRun(recCtx, run); err != nil {
		s.log.Warn("record job run failed", "err", err)
	}
}

// fileFailed counts and logs one per-file failure, keeping it for the scan's job
// row under its media-root-relative path — a job row never carries the absolute
// path (HOLODEX-560).
func (s *Scanner) fileFailed(st *stats, path, msg string, err error) {
	s.log.Warn(msg, "path", path, "err", err)
	rel := relPath(st.root, path)
	st.fail(rel + ": " + strings.ReplaceAll(err.Error(), path, rel))
}

// relPath returns a canonical path relative to the canonical media root, falling
// back to the bare file name for a file reached through a symlink pointing
// outside the root.
func relPath(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return filepath.Base(path)
}

// index handles one media file: change-detect, extract, upsert.
func (s *Scanner) index(ctx context.Context, path string, st *stats) {
	info, err := os.Stat(path)
	if err != nil {
		s.fileFailed(st, path, "stat failed", err)
		return
	}
	mtime := info.ModTime().UTC().Truncate(time.Second)

	// Look up the existing row before the MinAge check so we can call recordSeen
	// even when we skip — otherwise DeactivateExcept will flip active=false for
	// recently-modified files (e.g. after a metadata writeback changes mtime).
	prev, ok, err := s.repo.StatByPath(ctx, path)
	if err != nil {
		s.fileFailed(st, path, "stat lookup failed", err)
		return
	}
	if !ok {
		// A file a pending rename is writing belongs to that video: never held, never new
		// (F86, file-rename.md "The scanner reads the journal").
		if id, renaming, err := s.repo.PendingRenameTarget(ctx, path); err != nil {
			s.fileFailed(st, path, "rename journal lookup failed", err)
			return
		} else if renaming {
			st.recordSeen(id)
			st.incSkipped()
			return
		}
	}

	// Owner soft-delete (F24, ADR-037) is orthogonal to disk presence: leave a
	// soft-deleted row exactly as-is and record it as seen so end-of-scan
	// reconciliation never deactivates it — and crucially so the #26 reactivation
	// fast-path below can't resurrect it. The purge job (not the scanner) is the
	// only thing that removes a soft-deleted row.
	if ok && prev.Deleted {
		st.incSkipped()
		st.recordSeen(prev.ID)
		return
	}

	// Mid-copy guard: skip files that changed within MinAge (F1.9). Record the
	// row as seen so the end-of-scan reconciliation does not deactivate it.
	if s.cfg.MinAge > 0 && time.Since(info.ModTime()) < s.cfg.MinAge {
		st.incSkipped()
		if ok {
			st.recordSeen(prev.ID)
		}
		return
	}
	unchanged := ok && prev.Size == info.Size() && prev.Mtime.Equal(mtime)
	// A row whose file_tags was never read (it predates migration 0054) is not
	// skipped: re-extracting it once fills file_tags, which is never NULL after
	// an upsert, so the next scan takes the fast-path again (HOLODEX-468).
	if unchanged && prev.FileTagsKnown {
		// Lazy fingerprint backfill (F79): an unchanged file whose row predates
		// migration 0064 is fingerprinted without re-extraction. A failure is
		// logged, never fatal to the file; the next pass retries.
		if !prev.FingerprintKnown {
			if fp, err := contentFingerprint(path); err != nil {
				s.log.Warn("fingerprint failed", "path", path, "err", err)
			} else if err := s.repo.SetContentFingerprint(ctx, prev.ID, fp); err != nil {
				s.log.Warn("store fingerprint failed", "id", prev.ID, "err", err)
			}
		}
		// Unchanged but still present. If a prior pass deactivated the row (e.g. a
		// transient empty/unreadable walk), reactivate it cheaply — the metadata is
		// already current, so there's no need to re-extract (issue #26).
		if prev.Active {
			st.incSkipped()
		} else if err := s.repo.Reactivate(ctx, prev.ID); err != nil {
			s.fileFailed(st, path, "reactivate failed", err)
			return
		} else {
			st.incUpdated()
		}
		st.recordSeen(prev.ID)
		return
	}

	ex, err := s.ext.Extract(ctx, path)
	if err != nil {
		s.fileFailed(st, path, "extract failed; skipping", err)
		return
	}

	v := buildVideo(path, info, mtime, ex)
	// A fingerprint failure must not hide a file that extracted fine: it is
	// stored as unknown (NULL) and the fast-path backfill retries next pass.
	if v.ContentFP, err = contentFingerprint(path); err != nil {
		s.log.Warn("fingerprint failed; stored as unknown", "path", path, "err", err)
	}
	// A new path whose size some existing row shares may be a move: hold it until
	// the walk ends (F79). Every other new file inserts now, so a first scan of a
	// fresh library holds nothing.
	if !ok && v.ContentFP != "" {
		if twin, err := s.repo.HasSizeTwin(ctx, v.FileSize); err != nil {
			s.log.Warn("size twin lookup failed; indexing as new", "path", path, "err", err)
		} else if twin {
			st.hold(heldFile{path: path, v: v, ex: ex})
			return
		}
	}
	s.commit(ctx, st, path, v, ex, ok, unchanged)
}

// commit upserts an extracted file and runs the post-index hooks. It returns the
// row id, or 0 when the upsert failed.
func (s *Scanner) commit(ctx context.Context, st *stats, path string, v *model.Video, ex metadata.Extracted, ok, unchanged bool) int64 {
	id, err := s.repo.UpsertVideo(ctx, v, ex.Extra)
	if err != nil {
		s.fileFailed(st, path, "upsert failed", err)
		return 0
	}
	st.recordSeen(id)
	if ok {
		st.incUpdated()
	} else {
		st.incAdded()
	}
	// A file_tags fill on an unchanged file (HOLODEX-468) has the same filename
	// and pixels as before, so filename extraction and the thumbnail would only
	// redo their earlier work — across the whole pre-0054 library at once.
	if unchanged {
		s.relinkVideo(ctx, id)
		return id
	}
	// Import-time filename extraction (F48.5c, ADR-067). Best-effort: a failure
	// here never affects indexing, mirroring the relink hook below.
	if s.extract != nil {
		if err := s.extract(ctx, id); err != nil {
			s.log.Warn("filename extraction failed", "id", id, "err", err)
		}
	}
	// Relink after extraction, so a person or studio the filename supplies is
	// linked in the same pass (HOLODEX-663).
	s.relinkVideo(ctx, id)
	s.handleThumbnail(ctx, id, path, ex.HasCoverArt)
	return id
}

// relinkVideo derives the video's studio and person links from its resolved fields
// (F38, ADR-053). Best-effort: a failure is logged and the link is left for the next
// trigger / startup backfill.
func (s *Scanner) relinkVideo(ctx context.Context, id int64) {
	if s.relink == nil {
		return
	}
	if err := s.relink(ctx, id); err != nil {
		s.log.Warn("entity relink failed", "id", id, "err", err)
	}
}

// handleThumbnail runs Tier 1 (embedded cover art) for a freshly indexed file,
// falling back to enqueuing it for Tier 2 background generation. Best-effort: a
// failure here never affects indexing.
func (s *Scanner) handleThumbnail(ctx context.Context, id int64, path string, hasCoverArt bool) {
	if s.thumbs == nil {
		return
	}
	if hasCoverArt {
		if ok, err := s.thumbs.ExtractEmbedded(ctx, id, path); err != nil {
			s.log.Warn("cover art extract failed; will generate", "path", path, "err", err)
		} else if ok {
			return
		}
	}
	s.thumbs.Enqueue(id)
}

// BuildVideoFromFile re-reads one file's embedded metadata and builds the
// model.Video + extra rows WITHOUT touching the database (F31, ADR-047). It is
// the read half of a forced per-item refresh: the caller (internal/refresh) owns
// the subsequent UpsertVideo, keeping extract (plan) separable from persist
// (apply). Unlike the periodic index path it does NO (size, mtime)
// change-detection — the file is always re-extracted, which is what lets a
// refresh catch an in-place edit that preserved the file's mtime.
func (s *Scanner) BuildVideoFromFile(ctx context.Context, path string) (*model.Video, []model.ExtraMetadata, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	mtime := info.ModTime().UTC().Truncate(time.Second)
	ex, err := s.ext.Extract(ctx, path)
	if err != nil {
		return nil, nil, err
	}
	v := buildVideo(path, info, mtime, ex)
	if v.ContentFP, err = contentFingerprint(path); err != nil {
		return nil, nil, err
	}
	return v, ex.Extra, nil
}

func buildVideo(path string, info os.FileInfo, mtime time.Time, ex metadata.Extracted) *model.Video {
	v := &model.Video{
		FilePath:    path,
		FileSize:    info.Size(),
		Title:       ex.Title,
		Duration:    ex.DurationSec,
		Width:       ex.Width,
		Height:      ex.Height,
		VideoCodec:  ex.VideoCodec,
		AudioCodec:  ex.AudioCodec,
		BitrateKbps: ex.BitrateKbps,
		Container:   ex.Container,
		RecordedAt:  ex.RecordedAt,
		FileMtime:   mtime,
	}
	// Fall back to file mtime when no embedded date (F2.7).
	if v.RecordedAt == nil {
		v.RecordedAt = &mtime
	}
	// Title falls back to the filename stem so untagged files remain findable.
	if strings.TrimSpace(v.Title) == "" {
		v.Title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	for _, name := range ex.People {
		v.People = append(v.People, model.Person{Name: name})
	}
	for _, name := range ex.Tags {
		v.Tags = append(v.Tags, model.Tag{Name: name})
	}
	return v
}

// walk traverses MediaPath, sending canonical media-file paths to jobs. It
// follows symlinks (when configured) with loop detection via a visited-set and
// honors MaxDepth (ADR-011).
func (s *Scanner) walk(ctx context.Context, jobs chan<- string, st *stats) error {
	visitedDirs := make(map[string]struct{})
	visitedFiles := make(map[string]struct{})
	return s.walkDir(ctx, s.cfg.MediaPath, 0, visitedDirs, visitedFiles, jobs, st)
}

// readDir is os.ReadDir, a variable so a test can fail one directory on any OS.
var readDir = os.ReadDir

// dirPrefix is dir with a trailing separator, so sparing /a/b never spares /a/bc.
func dirPrefix(dir string) string {
	if strings.HasSuffix(dir, string(filepath.Separator)) {
		return dir
	}
	return dir + string(filepath.Separator)
}

// unresolvedPrefixes names, as stored file_path prefixes, a subdirectory whose own path
// couldn't be resolved. Rows hold canonical paths, so the walk's path is no use: the
// parent (which did resolve) joined with the name covers a plain folder, and a link's
// target, read without following it, covers a stitched drive behind it. Best effort:
// a target that is itself a chain of links is spared only at its first hop.
func (s *Scanner) unresolvedPrefixes(dir string) []string {
	var out []string
	parent := filepath.Dir(dir)
	if canonParent, err := s.canonical(parent); err == nil {
		out = append(out, dirPrefix(filepath.Join(canonParent, filepath.Base(dir))))
		parent = canonParent
	} else {
		out = append(out, dirPrefix(filepath.Clean(dir)))
	}
	if target, err := os.Readlink(dir); err == nil {
		if !filepath.IsAbs(target) {
			target = filepath.Join(parent, target)
		}
		out = append(out, dirPrefix(filepath.Clean(target)))
	}
	return out
}

func (s *Scanner) walkDir(ctx context.Context, dir string, depth int, visitedDirs, visitedFiles map[string]struct{}, jobs chan<- string, st *stats) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if s.cfg.MaxDepth > 0 && depth > s.cfg.MaxDepth {
		return nil
	}
	// A subdirectory that can't be resolved or read is skipped (never-abort), but
	// the media root itself failing fails the pass (HOLODEX-560).
	canonDir, err := s.canonical(dir)
	if err != nil {
		s.log.Warn("resolve dir failed", "path", dir, "err", err)
		if depth == 0 {
			return rootFailure("resolve", err)
		}
		// A dangling link (ErrNotExist) is a gone folder; anything else is a folder we
		// couldn't look into, so its rows must not go missing.
		if !errors.Is(err, fs.ErrNotExist) {
			st.unreadable = append(st.unreadable, s.unresolvedPrefixes(dir)...)
		}
		return nil
	}
	if depth == 0 {
		st.root = canonDir
	}
	if _, seen := visitedDirs[canonDir]; seen {
		return nil // symlink loop or already-visited real dir
	}
	visitedDirs[canonDir] = struct{}{}

	entries, err := readDir(dir)
	if err != nil {
		s.log.Warn("read dir failed", "path", dir, "err", err)
		if depth == 0 {
			return rootFailure("read", err)
		}
		st.unreadable = append(st.unreadable, dirPrefix(canonDir))
		return nil
	}
	for _, e := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		full := filepath.Join(dir, e.Name())
		info, err := s.entryInfo(full, e)
		if err != nil {
			continue
		}
		switch {
		case info.IsDir():
			if err := s.walkDir(ctx, full, depth+1, visitedDirs, visitedFiles, jobs, st); err != nil {
				return err
			}
		case info.Mode().IsRegular() && isMedia(e.Name()):
			canon, err := s.canonical(full)
			if err != nil {
				continue
			}
			if _, dup := visitedFiles[canon]; dup {
				continue // same real file reached via two paths (ADR-011 dedup)
			}
			visitedFiles[canon] = struct{}{}
			st.incSeen()
			select {
			case jobs <- canon:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return nil
}

// rootFailure reports the media root failing to resolve or read. It keeps the
// OS reason but drops the path: MEDIA_PATH is configuration, and the error is
// recorded on the scan's job row.
func rootFailure(op string, err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("%s media root: %w", op, err)
}

// entryInfo resolves an entry's info, following symlinks only when configured.
func (s *Scanner) entryInfo(full string, e os.DirEntry) (os.FileInfo, error) {
	if e.Type()&os.ModeSymlink == 0 {
		return e.Info()
	}
	if !s.cfg.FollowSymlinks {
		return nil, os.ErrInvalid // skip symlinks when disabled (F1.7)
	}
	return os.Stat(full) // follow to target
}

// canonical resolves symlinks to a real path when following is enabled; with
// following disabled it returns a cleaned absolute path.
func (s *Scanner) canonical(path string) (string, error) {
	if !s.cfg.FollowSymlinks {
		return filepath.Clean(path), nil
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return resolved, nil
}

// Run does the initial scan, starts the OS-level fs-watcher (F1.5, primary), and
// runs the periodic scan loop (the reliable fallback if events are missed).
func (s *Scanner) Run(ctx context.Context, interval time.Duration) {
	if err := s.scanTriggered(ctx, model.TriggerInitial); err != nil {
		s.log.Error("initial scan failed", "err", err)
	}
	go s.runWatcher(ctx)

	if interval <= 0 {
		interval = 300 * time.Second
	}
	// next_scheduled_at is a best-effort estimate (spec Open Q4): the tick fires
	// ~interval from now, re-armed after each pass. Only meaningful when scanning.
	if s.cfg.MediaPath != "" {
		s.setNextScheduled(time.Now().Add(interval))
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.ScanOnce(ctx); err != nil {
				s.log.Error("scan failed", "err", err)
			}
			if s.cfg.MediaPath != "" {
				s.setNextScheduled(time.Now().Add(interval))
			}
		}
	}
}

// runWatcher watches MediaPath (and subdirs) for changes and, on relevant events,
// nudges a debounced full ScanOnce (F1.5) — the watcher carries no event detail
// into the scan; it just makes the next reconciliation happen sooner than the
// periodic tick. fsnotify is per-directory and non-recursive, so we watch every
// directory and add new ones as they appear. Best-effort: any failure falls back
// to the periodic scan.
func (s *Scanner) runWatcher(ctx context.Context) {
	if s.cfg.MediaPath == "" {
		return
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		s.log.Warn("fs-watch unavailable; periodic scan only", "err", err)
		return
	}
	defer w.Close()
	s.addWatchesRecursive(w, s.cfg.MediaPath)
	s.log.Info("fs-watch active", "media_path", s.cfg.MediaPath)

	// Debounce bursts of events (e.g. a large copy) into a single rescan.
	var debounce *time.Timer
	trigger := func() {
		if debounce != nil {
			debounce.Stop()
		}
		debounce = time.AfterFunc(2*time.Second, func() {
			if err := s.scanTriggered(ctx, model.TriggerWatch); err != nil {
				s.log.Error("watch-triggered scan failed", "err", err)
			}
		})
	}

	for {
		select {
		case <-ctx.Done():
			if debounce != nil {
				debounce.Stop()
			}
			return
		case event, ok := <-w.Events:
			if !ok {
				return
			}
			// Watch a newly-created subdirectory (just this one — its own children
			// fire their own Create events once it's watched, so no re-walk needed).
			if event.Op&fsnotify.Create != 0 {
				if fi, err := os.Stat(event.Name); err == nil && fi.IsDir() {
					if err := w.Add(event.Name); err != nil {
						s.log.Debug("watch add failed", "path", event.Name, "err", err)
					}
				}
			}
			// Re-index on any media-file change, or any create (covers new dirs/files).
			if isMedia(event.Name) || event.Op&fsnotify.Create != 0 {
				trigger()
			}
		case err, ok := <-w.Errors:
			if !ok {
				return
			}
			s.log.Warn("fs-watch error", "err", err)
		}
	}
}

func (s *Scanner) addWatchesRecursive(w *fsnotify.Watcher, root string) {
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // skip unreadable entries, keep walking
		}
		if d.IsDir() {
			if err := w.Add(path); err != nil {
				s.log.Debug("watch add failed", "path", path, "err", err)
			}
		}
		return nil
	})
}
