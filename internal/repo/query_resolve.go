package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"holodex/internal/model"
	"holodex/internal/query"
)

// queryKinds maps an F87 entity field to its table and entity type. Categories have no
// aliases (entity_type "").
var queryKinds = map[string]struct{ table, entityType string }{
	query.FieldTag:      {"tags", model.EntityTag},
	query.FieldPerson:   {"people", model.EnrichEntityPerson},
	query.FieldStudio:   {"studios", model.EnrichEntityStudio},
	query.FieldCategory: {"categories", ""},
}

func queryKind(kind string) (table, entityType, keyType string, err error) {
	k, ok := queryKinds[kind]
	if !ok {
		return "", "", "", fmt.Errorf("query: unknown entity kind %q", kind)
	}
	keyType = k.entityType
	if keyType == "" { // categories key like tags (ux_categories_namekey)
		keyType = model.EntityTag
	}
	return k.table, k.entityType, keyType, nil
}

// QueryLookup returns every entity a name means for an F87 condition: the one whose
// canonical name key matches and every one carrying it as an alias, by the identity
// lookup's own name key (entity-identity.md). More than one is ambiguous (P0-7).
func (r *Repo) QueryLookup(ctx context.Context, kind, name string) ([]query.Candidate, error) {
	table, entityType, keyType, err := queryKind(kind)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if keyType != model.EntityTag {
		// The tag key already drops spaces; a person or studio key only trims, so a
		// typed run of spaces would miss the one-space name (P0-1).
		name = strings.Join(strings.Fields(name), " ")
	}
	if name == "" {
		return nil, nil
	}
	q := fmt.Sprintf(`SELECT id, name FROM %s WHERE %s = %s`, table, nameKeyExpr(keyType, "name"), nameKeyExpr(keyType, "?"))
	args := []any{name}
	if entityType != "" {
		q += fmt.Sprintf(` UNION SELECT e.id, e.name FROM entity_aliases a JOIN %s e ON e.id = a.entity_id
			WHERE a.entity_type = ? AND a.alias_key = %s`, table, nameKeyExpr(keyType, "?"))
		args = append(args, entityType, name)
	}
	rows, err := r.db.QueryContext(ctx, q+` ORDER BY 1`, args...)
	if err != nil {
		return nil, fmt.Errorf("query lookup %s: %w", kind, err)
	}
	defer rows.Close()
	var out []query.Candidate
	for rows.Next() {
		var c query.Candidate
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// QueryNameOf returns an entity's current name; ok is false when it no longer exists.
func (r *Repo) QueryNameOf(ctx context.Context, kind string, id int64) (string, bool, error) {
	table, _, _, err := queryKind(kind)
	if err != nil {
		return "", false, err
	}
	var name string
	err = r.db.QueryRowContext(ctx, `SELECT name FROM `+table+` WHERE id = ?`, id).Scan(&name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("query name of %s %d: %w", kind, id, err)
	}
	return name, true, nil
}

// QueryNames returns every name and alias of kind, deduplicated: the pool an unknown
// name's suggestions are ranked from. query.PersonTag is the Tags people have.
func (r *Repo) QueryNames(ctx context.Context, kind string) ([]string, error) {
	onPeople := kind == query.PersonTag
	if onPeople {
		kind = query.FieldTag
	}
	table, entityType, _, err := queryKind(kind)
	if err != nil {
		return nil, err
	}
	q := `SELECT name FROM ` + table
	var args []any
	const tagged = ` IN (SELECT t.id FROM tags t JOIN ` + personHasTag + `)`
	if onPeople {
		q += ` WHERE id` + tagged
	}
	if entityType != "" {
		q += ` UNION SELECT alias FROM entity_aliases WHERE entity_type = ?`
		args = append(args, entityType)
		if onPeople {
			q += ` AND entity_id` + tagged
		}
	}
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query names %s: %w", kind, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// personHasTag is one Tag's link to a person the People list shows, the people
// tagPeopleCounts counts, so a suggestion never tells a visitor of a hidden one.
const personHasTag = `person_tags pt ON pt.tag_id = t.id AND EXISTS (
	SELECT 1 FROM video_people vp JOIN videos v ON v.id = vp.video_id
	WHERE vp.person_id = pt.person_id AND v.active = 1 AND v.deleted_at IS NULL)`

// QueryPersonTags returns up to limit Tags people have, each with its people count and
// aliases: what `tag:` suggests inside `person:( … )` (F87 P0-15). text matches names and
// aliases as Search does, a name match before an alias one; empty text lists every such Tag.
func (r *Repo) QueryPersonTags(ctx context.Context, text string, limit int) ([]model.Tag, error) {
	where, order, args := "", "", []any{}
	if text = strings.TrimSpace(text); text != "" {
		const named = `t.id IN (SELECT rowid FROM tags_fts WHERE tags_fts MATCH ?)`
		match := ftsPrefixQuery(text)
		where = ` WHERE ` + named + ` OR t.id IN (SELECT a.entity_id FROM entity_aliases_fts f
			JOIN entity_aliases a ON a.id = f.rowid AND a.entity_type = '` + model.EntityTag + `'
			WHERE entity_aliases_fts MATCH ?)`
		order = `t.name = ? COLLATE NOCASE DESC, ` + named + ` DESC, `
		args = append(args, match, match, text, match)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT t.id, t.name, COUNT(*) FROM tags t JOIN `+personHasTag+where+`
		GROUP BY t.id ORDER BY `+order+`t.name COLLATE NOCASE LIMIT ?`, append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("query person tags: %w", err)
	}
	defer rows.Close()
	out := []model.Tag{}
	var ids []int64
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.PeopleCount); err != nil {
			return nil, err
		}
		out, ids = append(out, t), append(ids, t.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	aliases, err := r.AliasesForEntities(ctx, model.EntityTag, ids)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Aliases = aliases[out[i].ID]
	}
	return out, nil
}

// QueryLookupPlaylists returns every playlist a name means for a `playlist:` condition
// (F89 P0-3): its name ignoring case and runs of spaces. Playlists carry no aliases.
// publicOnly hides private playlists, so a visitor's reference to one reads as an
// unknown name (SEC-1).
func (r *Repo) QueryLookupPlaylists(ctx context.Context, name string, publicOnly bool) ([]query.Candidate, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return nil, nil
	}
	// Compared in Go, not SQL: SQLite's lower() folds ASCII only, and a stored name keeps
	// its own spacing. A library holds few playlists.
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name FROM playlists WHERE 1 = 1`+playlistVisibleClause(publicOnly)+` ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query lookup playlist: %w", err)
	}
	defer rows.Close()
	var out []query.Candidate
	for rows.Next() {
		var c query.Candidate
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		if strings.EqualFold(strings.Join(strings.Fields(c.Name), " "), name) {
			out = append(out, c)
		}
	}
	return out, rows.Err()
}

// QueryPlaylistName returns a playlist's current name; ok is false when it no longer
// exists, or is private and publicOnly is set (SEC-1).
func (r *Repo) QueryPlaylistName(ctx context.Context, id int64, publicOnly bool) (string, bool, error) {
	var name string
	err := r.db.QueryRowContext(ctx, `SELECT name FROM playlists WHERE id = ?`+playlistVisibleClause(publicOnly), id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("query name of playlist %d: %w", id, err)
	}
	return name, true, nil
}

// QueryPlaylistNames is the suggestion pool for an unknown playlist name.
func (r *Repo) QueryPlaylistNames(ctx context.Context, publicOnly bool) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT name FROM playlists WHERE 1 = 1`+playlistVisibleClause(publicOnly))
	if err != nil {
		return nil, fmt.Errorf("query names playlist: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func playlistVisibleClause(publicOnly bool) string {
	if publicOnly {
		return ` AND visibility = '` + model.PlaylistPublic + `'`
	}
	return ""
}

// QueryProviders returns the declared providers any video is matched to: the names a
// `matched:` condition may use and suggests. Filename parsing's rows never count
// (F90 P0-1).
func (r *Repo) QueryProviders(ctx context.Context) ([]string, error) {
	declared := r.DeclaredProviders()
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT provider FROM entity_enrichment WHERE entity_type = ? ORDER BY provider`, model.EnrichEntityVideo)
	if err != nil {
		return nil, fmt.Errorf("query providers: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		if slices.Contains(declared, p) {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}
