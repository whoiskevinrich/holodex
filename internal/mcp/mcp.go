// Package mcp exposes the Holodex library over the Model Context Protocol
// (F10, ADR-005): four read-only tools (search_videos, get_video, list_people,
// list_tags) backed by the same repository the REST API uses — no duplication.
// Transports are stdio (local, via `holodex -mcp-transport stdio`) and
// Streamable HTTP at /mcp with a legacy SSE stream at /mcp/sse.
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"holodex/internal/api"
	"holodex/internal/mapping"
	"holodex/internal/metadata"
	"holodex/internal/model"
	"holodex/internal/query"
	"holodex/internal/repo"
)

const serverVersion = "0.2.0"

// Server wraps the MCP server and the repository its tools read from.
type Server struct {
	repo         *repo.Repo
	log          *slog.Logger
	mappings     *mapping.Store // configurable mapped fields (F20.6); nil disables them
	auth         *api.Auth      // owner gate for file-metadata redaction (HOLODEX-114 follow-up)
	filmsEnabled bool           // gates RD6 full-film hiding on search_videos (HOLODEX-282)
	index        QueryIndex     // the server's catalogue and drain; nil over stdio
	mcp          *mcpserver.MCPServer
}

// QueryIndex is the in-process server's query catalogue, drain and shown titles
// (*api.Handlers), so search_videos answers has:, updated:, released: and mapped-field
// conditions as /media does (F90 P0-9), and both video tools give the title the pages show.
// The stdio process has none: draining there would make it a second writer on the database,
// so it refuses those conditions instead, and gives the title stored from the file.
type QueryIndex interface {
	QueryFields(ctx context.Context) query.Fields
	DrainForQuery(ctx context.Context, expr query.Node, mapped ...repo.MappedFilter)
	ShowTitles(ctx context.Context, items []model.Video) error
}

// WithIndex gives the HTTP transport the server's catalogue and drain.
func (s *Server) WithIndex(ix QueryIndex) *Server {
	s.index = ix
	return s
}

// New builds the MCP server and registers the four Phase 2 tools. mappings may be
// nil (no configurable filterable fields on search_videos). auth is the same owner
// gate the REST API uses; a nil/empty-token Auth leaves the gate open, matching the
// zero-config single-user default. filmsEnabled mirrors the REST API's Films entity
// flag (F56, ADR-085) so search_videos hides full-film videos consistently with the
// browse/search/RelatedShelf/entity-page surfaces (RD6, HOLODEX-282).
func New(r *repo.Repo, log *slog.Logger, mappings *mapping.Store, auth *api.Auth, filmsEnabled bool) *Server {
	s := &Server{repo: r, log: log, mappings: mappings, auth: auth, filmsEnabled: filmsEnabled}
	m := mcpserver.NewMCPServer("holodex", serverVersion)
	s.register(m)
	s.mcp = m
	return s
}

// ownerContextKey carries the caller's owner status (from the REST API's auth gate)
// through an MCP request's context, so tool handlers can decide whether to redact
// file metadata (get_video's file_path/codec/bitrate/container).
type ownerContextKey struct{}

func withOwner(ctx context.Context, owner bool) context.Context {
	return context.WithValue(ctx, ownerContextKey{}, owner)
}

func isOwner(ctx context.Context) bool {
	owner, _ := ctx.Value(ownerContextKey{}).(bool)
	return owner
}

// ServeStdio runs the MCP server over stdin/stdout, blocking until stdin closes.
// This is the `docker exec -i holodex holodex -mcp-transport stdio` entrypoint —
// reaching it already requires host/container access, so it's treated as owner.
func (s *Server) ServeStdio() error {
	return mcpserver.ServeStdio(s.mcp, mcpserver.WithStdioContextFunc(func(ctx context.Context) context.Context {
		return withOwner(ctx, true)
	}))
}

// StartHTTP serves Streamable HTTP at /mcp and the legacy SSE transport at
// /mcp/sse (+ /mcp/message) on addr, shutting down when ctx is cancelled.
func (s *Server) StartHTTP(ctx context.Context, addr string) error {
	// Same owner gate as the REST API (X-Admin-Token header or session cookie):
	// this HTTP transport shares the REST API's bind address (main.go) and, unlike
	// it, has no auth of its own otherwise.
	ownerFromRequest := func(c context.Context, r *http.Request) context.Context {
		return withOwner(c, s.auth.Authorized(r))
	}
	streamable := mcpserver.NewStreamableHTTPServer(s.mcp,
		mcpserver.WithEndpointPath("/mcp"),
		mcpserver.WithHTTPContextFunc(ownerFromRequest),
	)
	sse := mcpserver.NewSSEServer(s.mcp,
		mcpserver.WithStaticBasePath("/mcp"),
		mcpserver.WithSSEContextFunc(ownerFromRequest),
	)

	mux := http.NewServeMux()
	mux.Handle("/mcp", streamable)
	mux.Handle("/mcp/sse", sse.SSEHandler())
	mux.Handle("/mcp/message", sse.MessageHandler())

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		// Short drain: MCP holds no long-running requests (tools return promptly),
		// unlike the web server's 15s graceful window.
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	s.log.Info("mcp http listening", "addr", addr, "endpoints", "/mcp, /mcp/sse")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) register(m *mcpserver.MCPServer) {
	m.AddTool(mcp.NewTool("search_videos",
		mcp.WithDescription("Search the video library by title, people, tags, duration, resolution, and recorded date. Returns a page of matching videos with pagination."),
		mcp.WithString("query", mcp.Description("Case-insensitive title substring to match")),
		mcp.WithArray("people", mcp.Description("Person names; a video must include every one (AND)"), mcp.WithStringItems()),
		mcp.WithArray("tags", mcp.Description("Tag names; a video must include every one (AND)"), mcp.WithStringItems()),
		mcp.WithNumber("duration_min", mcp.Description("Minimum duration in seconds")),
		mcp.WithNumber("duration_max", mcp.Description("Maximum duration in seconds")),
		mcp.WithString("resolution", mcp.Description("Resolution tier"), mcp.Enum("SD", "HD", "FHD", "4K")),
		mcp.WithString("date_from", mcp.Description("Earliest recorded date, ISO YYYY-MM-DD")),
		mcp.WithString("date_to", mcp.Description("Latest recorded date, ISO YYYY-MM-DD")),
		mcp.WithNumber("page", mcp.Description("1-based page number"), mcp.DefaultNumber(1)),
		mcp.WithNumber("page_size", mcp.Description("Results per page, 1-100"), mcp.DefaultNumber(20)),
		mcp.WithObject("fields", mcp.Description(`Filterable configurable metadata fields keyed by canonical name, e.g. {"studio":"Acme"} (F20.6). Matches the value the pages show. Fields other than studio need the HTTP endpoint.`)),
		mcp.WithString("expr", mcp.Description(`An F87 query, ANDed with the other arguments. Conditions are field:value with fields tag, person, studio, category, resolution (SD|HD|FHD|4K), year and duration (<, <=, >, >=, or a..b; durations take s, m or h), plus matched:any or matched:<provider> for the owner. Over the HTTP endpoint updated:, released: and mapped fields also work, and for the owner has:<field> (the video shows a value for it; -has: for missing). Adjacent parts must all match; OR, a leading - (or NOT) and parentheses combine them; quote names with spaces. In tag, person, studio, category and mapped text fields a * outside quotes stands for any text: tag:sci* starts with, person:*ford ends with. A bare word matches the title or the Tag of exactly that name. Names may be aliases. Example: ((tag:science-fiction tag:fantasy) OR tag:action) -tag:comedy person:"Harrison Ford". The response's expr is the canonical form, with ids in place of names.`)),
	), s.searchVideos)

	m.AddTool(mcp.NewTool("get_video",
		mcp.WithDescription("Fetch full metadata for one video by id, including people and tags, and for the owner the file path, size, technical stream details, and raw file tags."),
		mcp.WithString("id", mcp.Required(), mcp.Description("Video id, bare (`42`) or as the `video:42` reference every result carries")),
	), s.getVideo)

	m.AddTool(mcp.NewTool("list_people",
		mcp.WithDescription("List people with their video counts, optionally filtered by a name substring."),
		mcp.WithString("query", mcp.Description("Case-insensitive name substring filter")),
		mcp.WithString("sort", mcp.Description("Sort order"), mcp.Enum("name", "count"), mcp.DefaultString("name")),
	), s.listPeople)

	m.AddTool(mcp.NewTool("list_tags",
		mcp.WithDescription("List tags with how many videos (video_count) and people (people_count) have each, optionally filtered by a name substring."),
		mcp.WithString("query", mcp.Description("Case-insensitive name substring filter")),
		mcp.WithString("sort", mcp.Description("Sort order"), mcp.Enum("name", "count"), mcp.DefaultString("name")),
	), s.listTags)
}

// ---- tool handlers ----

func (s *Server) searchVideos(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	page := req.GetInt("page", 1)
	if page < 1 {
		page = 1
	}
	pageSize := req.GetInt("page_size", 20)
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	f := repo.VideoFilter{
		Query:              req.GetString("query", ""),
		DurationMinSec:     req.GetInt("duration_min", 0),
		DurationMaxSec:     req.GetInt("duration_max", 0),
		DateFrom:           req.GetString("date_from", ""),
		DateTo:             req.GetString("date_to", ""),
		Limit:              pageSize,
		Offset:             (page - 1) * pageSize,
		HideFullFilmVideos: s.filmsEnabled,
	}
	if b, ok := metadata.ParseResolutionBucket(req.GetString("resolution", "")); ok {
		f.WidthMin, f.WidthMax = metadata.ResolutionWidthRange(b)
	}

	// An F87 expr goes through the same parse, caps, owner check and canonicalisation
	// as /media (security-perimeter.md): this tool builds its filter without
	// mediaFilterFor, so it calls the shared path itself.
	var canonical string
	if src := req.GetString("expr", ""); strings.TrimSpace(src) != "" {
		fields := api.MappedQueryFields(s.mappings)
		if s.index != nil {
			fields = s.index.QueryFields(ctx)
		}
		q, err := api.ParseExpr(ctx, s.repo, src, fields, isOwner(ctx))
		var qe *query.Error
		if errors.As(err, &qe) {
			return mcp.NewToolResultError(exprErrorText(src, qe)), nil
		}
		if err != nil {
			return nil, err
		}
		// This tool has no playlist expansion (the api layer's playlist_refs.go), and an
		// unexpanded `playlist:` compiles to false, which would widen a NOT. Refuse it.
		if len(query.EntityIDs(q.Root)[query.FieldPlaylist]) > 0 {
			return mcp.NewToolResultError("playlist: conditions aren't available in search_videos; open the playlist instead."), nil
		}
		// Over HTTP the server drains the index these read first, as /media does. Over
		// stdio nothing can drain it, so it would answer from stale values: refuse.
		if query.NeedsIndex(q.Root) {
			if s.index == nil {
				return mcp.NewToolResultError("updated:, released:, has: and mapped-field conditions need the HTTP endpoint (/mcp); this stdio tool can't bring their data up to date."), nil
			}
			s.index.DrainForQuery(ctx, q.Root)
		}
		f.Expr, canonical = q.Root, q.String()
	}

	empty := searchResponse{Results: []searchItem{}, Page: page, PageSize: pageSize, Expr: canonical}
	// Resolve people/tag names to ids (AND semantics). An unknown name can match
	// no video, so allFound=false short-circuits the whole search to empty — the
	// caller asked for someone or something not in the library.
	resolve := func(names []string, lookup func(context.Context, string) (int64, bool, error)) (ids []int64, allFound bool, err error) {
		for _, name := range names {
			id, ok, lerr := lookup(ctx, name)
			if lerr != nil || !ok {
				return nil, ok, lerr
			}
			ids = append(ids, id)
		}
		return ids, true, nil
	}
	pids, ok, err := resolve(req.GetStringSlice("people", nil), s.repo.PersonIDByName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return jsonResult(empty)
	}
	tids, ok, err := resolve(req.GetStringSlice("tags", nil), s.repo.TagIDByName)
	if err != nil {
		return nil, err
	}
	if !ok {
		return jsonResult(empty)
	}
	f.PersonIDs, f.TagIDs = pids, tids

	// Filterable mapped fields (F20.6): {canonical: value}, resolved via the config.
	if s.mappings != nil {
		if raw, ok := req.GetArguments()["fields"].(map[string]any); ok {
			for canonical, v := range raw {
				val := strings.TrimSpace(fmt.Sprintf("%v", v))
				if val == "" {
					continue
				}
				canonical = strings.ToLower(strings.TrimSpace(canonical))
				for _, fld := range api.FilterFields(s.mappings) {
					if fld.Canonical != canonical {
						continue
					}
					// As for expr: nothing over stdio can bring the values up to date. A
					// studio is a link, which is always current.
					if s.index == nil && canonical != query.FieldStudio {
						return mcp.NewToolResultError("fields other than studio need the HTTP endpoint (/mcp); this stdio tool can't bring their data up to date."), nil
					}
					f.MappedFilters = append(f.MappedFilters, api.NewMappedFilter(fld, val))
				}
			}
		}
	}
	if s.index != nil && len(f.MappedFilters) > 0 {
		s.index.DrainForQuery(ctx, nil, f.MappedFilters...)
	}

	f.SkipOutOfDate = !isOwner(ctx)
	vids, total, err := s.repo.ListVideos(ctx, f)
	if err != nil {
		return nil, err
	}
	if s.index != nil {
		if err := s.index.ShowTitles(ctx, vids); err != nil && !isOwner(ctx) {
			return nil, err
		}
	}
	resp := searchResponse{Results: make([]searchItem, 0, len(vids)), Total: total, Page: page, PageSize: pageSize, Expr: canonical}
	for i := range vids {
		resp.Results = append(resp.Results, toSearchItem(&vids[i]))
	}
	return jsonResult(resp)
}

func (s *Server) getVideo(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	idStr, err := req.RequireString("id")
	if err != nil {
		return mcp.NewToolResultError("id is required"), nil
	}
	id, err := api.ParseRef(model.KindVideo, idStr)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	v, extra, err := s.repo.GetVideo(ctx, id)
	if errors.Is(err, repo.ErrNotFound) {
		return mcp.NewToolResultError(fmt.Sprintf("video %d not found", id)), nil
	}
	if err != nil {
		return nil, err
	}
	if s.index != nil {
		shown := []model.Video{*v}
		if err := s.index.ShowTitles(ctx, shown); err != nil && !isOwner(ctx) {
			return nil, err
		}
		v.Title = shown[0].Title
	}
	d := toVideoDetail(v, extra)
	if !isOwner(ctx) {
		redactFileMetadataForVisitor(&d)
	}
	return jsonResult(d)
}

func (s *Server) listPeople(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	people, err := s.repo.ListPeople(ctx, req.GetString("sort", "name") == "count")
	if err != nil {
		return nil, err
	}
	counts := mapSlice(people, func(p model.Person) namedCount {
		return namedCount{ID: p.ID, Ref: model.Ref(model.KindPerson, p.ID), Name: p.Name, VideoCount: p.VideoCount}
	})
	return jsonResult(filterNamed(counts, req.GetString("query", "")))
}

func (s *Server) listTags(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tags, err := s.repo.ListTags(ctx, req.GetString("sort", "name") == "count")
	if err != nil {
		return nil, err
	}
	counts := mapSlice(tags, func(t model.Tag) namedCount {
		return namedCount{ID: t.ID, Ref: model.Ref(model.KindTag, t.ID), Name: t.Name, VideoCount: t.VideoCount, PeopleCount: &t.PeopleCount}
	})
	return jsonResult(filterNamed(counts, req.GetString("query", "")))
}

// ---- response shapes (MCP Tool Response Schemas, phase-2 spec) ----

type searchItem struct {
	ID           string   `json:"id"`
	Ref          string   `json:"ref"`
	Title        string   `json:"title"`
	DurationSec  int      `json:"duration_sec"`
	Resolution   string   `json:"resolution"`
	RecordedAt   string   `json:"recorded_at,omitempty"`
	People       []string `json:"people"`
	Tags         []string `json:"tags"`
	ThumbnailURL *string  `json:"thumbnail_url"`
}

type searchResponse struct {
	Results  []searchItem `json:"results"`
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
	Expr     string       `json:"expr,omitempty"` // the canonical F87 query that ran
}

// exprErrorText words a refused expr for a tool: the message, the part it points at,
// and any names to try instead.
func exprErrorText(src string, e *query.Error) string {
	msg := e.Code + ": " + e.Message
	u := utf16.Encode([]rune(src))
	if e.Start < e.End && e.End <= len(u) {
		msg += fmt.Sprintf(" (at %q)", string(utf16.Decode(u[e.Start:e.End])))
	}
	if len(e.Suggestions) > 0 {
		msg += " Did you mean: " + strings.Join(e.Suggestions, ", ") + "?"
	}
	for _, c := range e.Candidates {
		msg += fmt.Sprintf(" Candidate: %s (id %d).", c.Name, c.ID)
	}
	return msg
}

type idName struct {
	ID   string `json:"id"`
	Ref  string `json:"ref"`
	Name string `json:"name"`
}

type namedCount struct {
	ID         int64  `json:"id"`
	Ref        string `json:"ref"`
	Name       string `json:"name"`
	VideoCount int    `json:"video_count"`
	// PeopleCount is set by list_tags only, 0 included; nil keeps it out of list_people.
	PeopleCount *int `json:"people_count,omitempty"`
}

type videoDetail struct {
	ID           string                `json:"id"`
	Ref          string                `json:"ref"`
	Title        string                `json:"title"`
	FilePath     string                `json:"file_path"`
	FileSize     int64                 `json:"file_size,omitempty"`
	DurationSec  int                   `json:"duration_sec"`
	Width        int                   `json:"width"`
	Height       int                   `json:"height"`
	Resolution   string                `json:"resolution"`
	VideoCodec   string                `json:"video_codec,omitempty"`
	AudioCodec   string                `json:"audio_codec,omitempty"`
	BitrateKbps  int                   `json:"bitrate_kbps,omitempty"`
	Container    string                `json:"container,omitempty"`
	RecordedAt   *string               `json:"recorded_at"`
	IndexedAt    string                `json:"indexed_at"`
	People       []idName              `json:"people"`
	Tags         []idName              `json:"tags"`
	Metadata     []model.ExtraMetadata `json:"metadata,omitempty"`
	ThumbnailURL *string               `json:"thumbnail_url"`
}

func toSearchItem(v *model.Video) searchItem {
	item := searchItem{
		ID:           strconv.FormatInt(v.ID, 10),
		Ref:          model.Ref(model.KindVideo, v.ID),
		Title:        v.Title,
		DurationSec:  v.Duration,
		Resolution:   string(metadata.ClassifyResolution(v.Width)),
		People:       mapSlice(v.People, func(p model.Person) string { return p.Name }),
		Tags:         mapSlice(v.Tags, func(t model.Tag) string { return t.Name }),
		ThumbnailURL: thumbnailURL(v),
	}
	if v.RecordedAt != nil {
		item.RecordedAt = v.RecordedAt.UTC().Format("2006-01-02")
	}
	return item
}

func toIDName(kind model.Kind, id int64, name string) idName {
	return idName{ID: strconv.FormatInt(id, 10), Ref: model.Ref(kind, id), Name: name}
}

func toVideoDetail(v *model.Video, extra []model.ExtraMetadata) videoDetail {
	d := videoDetail{
		ID:           strconv.FormatInt(v.ID, 10),
		Ref:          model.Ref(model.KindVideo, v.ID),
		Title:        v.Title,
		FilePath:     v.FilePath,
		FileSize:     v.FileSize,
		DurationSec:  v.Duration,
		Width:        v.Width,
		Height:       v.Height,
		Resolution:   string(metadata.ClassifyResolution(v.Width)),
		VideoCodec:   v.VideoCodec,
		AudioCodec:   v.AudioCodec,
		BitrateKbps:  v.BitrateKbps,
		Container:    v.Container,
		IndexedAt:    v.IndexedAt.UTC().Format(time.RFC3339),
		People:       mapSlice(v.People, func(p model.Person) idName { return toIDName(model.KindPerson, p.ID, p.Name) }),
		Tags:         mapSlice(v.Tags, func(t model.Tag) idName { return toIDName(model.KindTag, t.ID, t.Name) }),
		Metadata:     extra,
		ThumbnailURL: thumbnailURL(v),
	}
	if v.RecordedAt != nil {
		rec := v.RecordedAt.UTC().Format(time.RFC3339)
		d.RecordedAt = &rec
	}
	return d
}

// redactFileMetadataForVisitor blanks the technical file fields and the raw file tags on a
// videoDetail for a non-owner MCP caller — mirrors internal/api/handlers.go's
// redactFileMetadataForVisitor for the REST API (F52, HOLODEX-114): "hide file
// metadata unless in owner mode" must hold for MCP clients too, not just the SPA.
func redactFileMetadataForVisitor(d *videoDetail) {
	d.FilePath = ""
	d.VideoCodec = ""
	d.AudioCodec = ""
	d.BitrateKbps = 0
	d.Container = ""
	d.FileSize = 0
	d.Metadata = nil // raw tags hold values the owner replaced or removed (SEC-21)
}

// thumbnailURL returns the REST serving path when an image exists, else nil. The
// path is relative; an MCP client on the same host resolves it against :7800.
func thumbnailURL(v *model.Video) *string {
	if !model.HasThumbnailImage(v.ThumbnailState) {
		return nil
	}
	u := fmt.Sprintf("/api/v1/media/%d/thumbnail", v.ID)
	return &u
}

// mapSlice projects each element of xs through f — one generic in place of the
// per-type people/tag mappers.
func mapSlice[T, R any](xs []T, f func(T) R) []R {
	out := make([]R, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// filterNamed keeps the rows whose name contains query (case-insensitive); an
// empty query passes everything. Shared by list_people and list_tags.
func filterNamed(items []namedCount, query string) []namedCount {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return items
	}
	out := make([]namedCount, 0, len(items))
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Name), q) {
			out = append(out, it)
		}
	}
	return out
}

func jsonResult(v any) (*mcp.CallToolResult, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal mcp result: %w", err)
	}
	return mcp.NewToolResultText(string(b)), nil
}
