-- HOLODEX-522 / F95: when the scanner last saw a video go missing (media-ingest.md, "Missing videos
-- stamped by the scanner, trashed by the purge pass"). NULL = present, or trashed while present.
ALTER TABLE videos ADD COLUMN missing_since TEXT;

-- P0-5: nobody recorded when today's missing videos went missing, so their clock starts now.
UPDATE videos SET missing_since = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
 WHERE active = 0 AND deleted_at IS NULL;

-- The purge pass's trash step selects stamped rows older than the limit.
CREATE INDEX idx_videos_missing_since ON videos(missing_since) WHERE missing_since IS NOT NULL;

-- The clock follows `active`, whatever code path flips it: a row going missing is stamped (only on
-- the 1 -> 0 edge, so a re-deactivation never resets an older stamp), and a row shown again is
-- cleared. Triggers rather than per-call-site writes, so a new reactivation path can't forget.
CREATE TRIGGER videos_missing_since_stamp AFTER UPDATE OF active ON videos
WHEN OLD.active = 1 AND NEW.active = 0
BEGIN
    UPDATE videos SET missing_since = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = NEW.id;
END;

CREATE TRIGGER videos_missing_since_clear AFTER UPDATE OF active ON videos
WHEN NEW.active = 1 AND NEW.missing_since IS NOT NULL
BEGIN
    UPDATE videos SET missing_since = NULL WHERE id = NEW.id;
END;
