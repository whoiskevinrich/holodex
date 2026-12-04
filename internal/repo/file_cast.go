package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"holodex/internal/metadata"
	"holodex/internal/model"
)

// recordFileCast stores the names read from the file's cast write tag as
// videos.file_cast (F72 P0-6, HOLODEX-650): the actors set row's file side. It reads
// the tag itself, not the owner's actors mapping, so a write is always witnessed by
// the tag it wrote. Runs in UpsertVideo's transaction beside recordFileTags; a file
// with no cast tag records "[]", never NULL (NULL means "never read").
func recordFileCast(ctx context.Context, tx *sql.Tx, videoID int64, extra []model.ExtraMetadata) error {
	names := metadata.CastFromExtra(extra)
	if names == nil {
		names = []string{}
	}
	raw, err := json.Marshal(names)
	if err != nil {
		return fmt.Errorf("encode file cast: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE videos SET file_cast = ? WHERE id = ?`, string(raw), videoID); err != nil {
		return fmt.Errorf("record file cast: %w", err)
	}
	return nil
}

// FileCast returns the file's cast as last read. known is false when the video has
// not been read since file_cast shipped — the caller must then report "unknown",
// never "not on the file".
func (r *Repo) FileCast(ctx context.Context, videoID int64) (names []string, known bool, err error) {
	var raw sql.NullString
	switch err := r.db.QueryRowContext(ctx, `SELECT file_cast FROM videos WHERE id = ?`, videoID).Scan(&raw); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, false, ErrNotFound
	case err != nil:
		return nil, false, fmt.Errorf("file cast: %w", err)
	}
	if !raw.Valid {
		return nil, false, nil
	}
	if err := json.Unmarshal([]byte(raw.String), &names); err != nil {
		return nil, false, fmt.Errorf("decode file cast: %w", err)
	}
	return names, true, nil
}

// PersonNameKey mirrors the person name key SQL (nameKeyExpr: lowercased, trimmed).
func PersonNameKey(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// PersonIdentityKeys maps each name's PersonNameKey to its person identity: "id:<n>"
// when the name resolves to a person (canonical name, then alias), else "key:<name
// key>". Two names are the same person iff their identities are equal — the F72
// "same person" rule the actors set row's on-file diff uses.
func (r *Repo) PersonIdentityKeys(ctx context.Context, names []string) (map[string]string, error) {
	return r.identityKeys(ctx, model.EnrichEntityPerson, PersonNameKey, names)
}
