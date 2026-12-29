import { afterEach, describe, it, expect, vi } from 'vitest';
import { api, ApiError, collisionMessage, ENRICH_ENTITY_BASE } from './api';
import { runEnrichRefresh, runEnrichRefreshAll } from './enrichRefresh';

// Person image serving URLs (F25, ADR-038). The query is the `?v=` cache-buster, appended
// when a version is known — a replaced core slot gets a new version and so a new,
// non-cached URL — and the `?w=` width tier, only when a caller asks for one (HOLODEX-332).
// There is no `?skin=` any more: Cinémathèque is the only look (ADR-115), so the
// empty-slot placeholder never varies.
describe('personImageURL', () => {
	it('stamps the version', () => {
		expect(api.personImageURL(7, 'headshot', { version: 42 })).toBe('/api/v1/people/7/image/headshot?v=42');
	});

	it('appends the width tier after the version', () => {
		expect(api.personImageURL(7, 'poster', { version: 42, width: 320 })).toBe(
			'/api/v1/people/7/image/poster?v=42&w=320'
		);
	});

	it('appends the width alone when there is no version', () => {
		expect(api.personImageURL(7, 'poster', { width: 160 })).toBe('/api/v1/people/7/image/poster?w=160');
	});

	it('omits the query entirely with no opts', () => {
		expect(api.personImageURL(9, 'poster')).toBe('/api/v1/people/9/image/poster');
	});

	it('omits v when version is 0 (an unfilled slot)', () => {
		expect(api.personImageURL(1, 'headshot', { version: 0 })).toBe('/api/v1/people/1/image/headshot');
	});
});

describe('personGalleryImageURL', () => {
	it('stamps the version when present', () => {
		expect(api.personGalleryImageURL(5, 88, { version: 88 })).toBe('/api/v1/people/5/images/88?v=88');
	});

	it('appends the width tier when asked', () => {
		expect(api.personGalleryImageURL(5, 88, { version: 88, width: 640 })).toBe(
			'/api/v1/people/5/images/88?v=88&w=640'
		);
	});

	it('omits the query when no opts', () => {
		expect(api.personGalleryImageURL(5, 88)).toBe('/api/v1/people/5/images/88');
	});
});

// F37 person clients (RD7 endpoint parity). fetch is stubbed so the paths, verbs, and the
// rename 409→conflict contract are pinned without a server.
describe('person source-of-truth clients (F37)', () => {
	afterEach(() => vi.unstubAllGlobals());

	function stub(status: number, body?: unknown) {
		const fetchMock = vi
			.fn()
			.mockResolvedValue(
				new Response(body === undefined ? null : JSON.stringify(body), { status })
			);
		vi.stubGlobal('fetch', fetchMock);
		return fetchMock;
	}

	it('setPersonFieldDecision PUTs the person decision path with the record source', async () => {
		const fetchMock = stub(204);
		await api.setPersonFieldDecision(7, 'bio', { source: 'record' });
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/7/fields/bio/decision',
			expect.objectContaining({ method: 'PUT', body: JSON.stringify({ source: 'record' }) })
		);
	});

	it('clearPersonFieldDecision DELETEs the same path', async () => {
		const fetchMock = stub(204);
		await api.clearPersonFieldDecision(7, 'bio');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/7/fields/bio/decision',
			expect.objectContaining({ method: 'DELETE' })
		);
	});

	it('curatePerson / clearPersonCuration POST the person curation paths', async () => {
		const req = { field: 'aliases', value: 'J Law', action: 'suppress' as const };
		let fetchMock = stub(204);
		await api.curatePerson(7, req);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/7/curation',
			expect.objectContaining({ method: 'POST', body: JSON.stringify(req) })
		);
		fetchMock = stub(204);
		await api.clearPersonCuration(7, req);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/7/curation/clear',
			expect.objectContaining({ method: 'POST' })
		);
	});

	// HOLODEX-269: person rename now goes through the shared renameEntity trio (retiring
	// the person-only renamePerson, whose 409 handling didn't unwrap `body.conflict` and
	// was masked by a mock using the wrong, flat response shape — the real backend always
	// wraps it, pinned below).
	it('renameEntity(person) POSTs the name and resolves empty on 204', async () => {
		const fetchMock = stub(204);
		await expect(api.renameEntity('person', 3, 'New Name')).resolves.toEqual({});
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/3/rename',
			expect.objectContaining({ method: 'POST', body: JSON.stringify({ name: 'New Name' }) })
		);
	});

	it('renameEntity(person) surfaces the colliding person on 409 instead of throwing', async () => {
		const colliding = { id: 9, name: 'Existing Person', video_count: 14 };
		stub(409, { conflict: colliding });
		await expect(api.renameEntity('person', 3, 'Existing Person')).resolves.toEqual({
			conflict: colliding
		});
	});

	it('renameEntity(person) throws ApiError on other failures', async () => {
		stub(400);
		await expect(api.renameEntity('person', 3, 'x')).rejects.toMatchObject({ status: 400 });
	});

	// F78 RD6: a film in Trash still holds its name and year; both the rename and the
	// create 409s name it under `trashed` so the UI offers its restore, not a merge.
	const trashed = { film_id: 4, film_name: 'Heat', year: 1995, trashed: true };

	it('renameEntity(film) surfaces a trashed holder as `trashed`, not `conflict`', async () => {
		stub(409, { error: 'Heat (1995) is in Trash', trashed });
		await expect(api.renameEntity('film', 3, 'Heat')).resolves.toEqual({ trashed });
	});

	it('createFilm returns the film on 201 and a trashed holder on 409', async () => {
		const film = { id: 8, name: 'Fire', year: 1995 };
		const fetchMock = stub(201, { film });
		await expect(api.createFilm('Fire', 1995)).resolves.toEqual({ film });
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films',
			expect.objectContaining({ method: 'POST', body: JSON.stringify({ name: 'Fire', year: 1995 }) })
		);
		stub(409, { error: 'Heat (1995) is in Trash', trashed });
		await expect(api.createFilm('Heat', 1995)).resolves.toEqual({ trashed });
		stub(500, { error: 'boom' });
		await expect(api.createFilm('x')).rejects.toMatchObject({ status: 500 });
	});

	it('deleteFilm / restoreFilm hit the film routes', async () => {
		let fetchMock = stub(204);
		await api.deleteFilm(4, { purge: true });
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/4?purge=true',
			expect.objectContaining({ method: 'DELETE' })
		);
		fetchMock = stub(200, { film: { id: 4, name: 'Heat', year: 1995 } });
		await api.restoreFilm(4);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/4/restore',
			expect.objectContaining({ method: 'POST' })
		);
	});
});

// HOLODEX-127: when the upstream Authentik ForwardAuth session lapses, an authed
// request is 302-redirected cross-origin to the IdP. `redirect: 'manual'` turns that
// into an opaque redirect (not a CORS-blocked follow); we detect it, raise
// ReauthError (distinct from a 401 owner-expiry), and recover with one top-level
// reload. A fresh module per test resets the one-shot reauth guard.
// A `redirect: 'manual'` fetch returns an opaque redirect for a cross-origin 302;
// there's no public constructor, so fake the shape checkRedirect() reads.
function opaqueRedirect(): Response {
	return {
		type: 'opaqueredirect',
		ok: false,
		status: 0,
		json: () => Promise.reject(new Error('opaque'))
	} as unknown as Response;
}

function stubWindow(href = 'https://barclay.example/owner/status') {
	const assign = vi.fn();
	vi.stubGlobal('window', { location: { href, assign } });
	return assign;
}

describe('ForwardAuth re-auth handling (HOLODEX-127)', () => {
	afterEach(() => vi.unstubAllGlobals());

	async function freshApi() {
		vi.resetModules();
		return import('./api');
	}

	it('sends authed reads with redirect:manual and raises ReauthError on a ForwardAuth 302', async () => {
		const { api, ReauthError } = await freshApi();
		stubWindow();
		const fetchMock = vi.fn().mockResolvedValue(opaqueRedirect());
		vi.stubGlobal('fetch', fetchMock);

		await expect(api.activity()).rejects.toBeInstanceOf(ReauthError);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/admin/activity',
			expect.objectContaining({ redirect: 'manual', credentials: 'same-origin' })
		);
	});

	it('raises ReauthError on an authed write too (not just the poll)', async () => {
		const { api, ReauthError } = await freshApi();
		stubWindow();
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaqueRedirect()));
		await expect(api.rescan()).rejects.toBeInstanceOf(ReauthError);
	});

	it('recovers via exactly one top-level reload across concurrent authed failures', async () => {
		const { api } = await freshApi();
		const assign = stubWindow('https://barclay.example/x');
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaqueRedirect()));

		await Promise.allSettled([api.activity(), api.capabilities(), api.trash()]);
		expect(assign).toHaveBeenCalledTimes(1);
		expect(assign).toHaveBeenCalledWith('https://barclay.example/x');
	});

	it('a normal 200 is unaffected by redirect:manual', async () => {
		const { api } = await freshApi();
		stubWindow();
		vi.stubGlobal(
			'fetch',
			vi.fn().mockResolvedValue(new Response(JSON.stringify({ owner: true }), { status: 200 }))
		);
		await expect(api.capabilities()).resolves.toEqual({ owner: true });
	});
});

// HOLODEX-502: a reload that would lose something is held instead. A redirected
// write never reached Holodex, and unsaved input would be wiped, so both leave the
// page in place with `reauth.hold` set for the banner. A pass-through response ends
// the hold; a failed write stays owed ('resubmit') until a write succeeds.
describe('held re-auth (HOLODEX-502)', () => {
	afterEach(() => vi.unstubAllGlobals());

	// A fresh api module and the reauth state that copy imports.
	async function fresh() {
		vi.resetModules();
		const mod = await import('./api');
		const { reauth } = await import('./reauth.svelte');
		const assign = stubWindow('https://barclay.example/media/1');
		return { ...mod, reauth, assign };
	}

	const opaque = opaqueRedirect;
	const ok = (body: unknown = {}) => new Response(JSON.stringify(body), { status: 200 });

	it('a redirected write holds the reload and records that the change was not saved', async () => {
		const { api, ReauthError, reauth, assign } = await fresh();
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaque()));
		await expect(api.renameEntity('person', 3, 'x')).rejects.toBeInstanceOf(ReauthError);
		expect(assign).not.toHaveBeenCalled();
		expect(reauth.hold).toBe('write');
	});

	// F22.6c: the page sends it, not the owner, so it must never pass for their change.
	it('enrichRefreshStale is a background call: no owed write, and lists go stale only on a refresh', async () => {
		const { api, ReauthError, reauth, assign } = await fresh();
		const nav = await import('./navSnapshot.svelte');
		const changed = vi.spyOn(nav, 'markDataChanged');
		const fetchMock = vi.fn().mockResolvedValueOnce(ok({ refreshed: [] }));
		vi.stubGlobal('fetch', fetchMock);
		reauth.dirty = true;
		await api.enrichRefreshStale(7);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/7/enrich/refresh-stale',
			expect.objectContaining({ method: 'POST', credentials: 'same-origin', redirect: 'manual' })
		);
		expect(changed).not.toHaveBeenCalled();
		expect(reauth.dirty).toBe(true);
		fetchMock.mockResolvedValueOnce(ok({ refreshed: ['provider-1'] }));
		await api.enrichRefreshStale(7);
		expect(changed).toHaveBeenCalledTimes(1);
		reauth.dirty = false;
		fetchMock.mockResolvedValueOnce(opaque());
		await expect(api.enrichRefreshStale(7)).rejects.toBeInstanceOf(ReauthError);
		expect(reauth.hold).toBeNull();
		expect(assign).toHaveBeenCalledTimes(1);
	});

	it('a redirected read holds the reload while the page has unsaved input', async () => {
		const { api, ReauthError, reauth, assign } = await fresh();
		reauth.dirty = true;
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaque()));
		await expect(api.activity()).rejects.toBeInstanceOf(ReauthError);
		expect(assign).not.toHaveBeenCalled();
		expect(reauth.hold).toBe('edit');
	});

	it('a later redirected read never downgrades a failed write to a plain edit hold', async () => {
		const { api, reauth } = await fresh();
		reauth.dirty = true;
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaque()));
		await api.rescan().catch(() => {});
		await api.activity().catch(() => {});
		expect(reauth.hold).toBe('write');
	});

	it('a failed write with no input event is not reloaded away by the next poll', async () => {
		const { api, reauth, assign } = await fresh();
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaque()));
		await api.rescan().catch(() => {});
		await api.activity().catch(() => {});
		expect(assign).not.toHaveBeenCalled();
		expect(reauth.hold).toBe('write');
	});

	it('a second lapse after signing back in owes the change again', async () => {
		const { api, reauth, assign } = await fresh();
		reauth.hold = 'resubmit';
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaque()));
		await api.activity().catch(() => {});
		expect(assign).not.toHaveBeenCalled();
		expect(reauth.hold).toBe('write');
	});

	it('an open dialog holds the reload even without an input event', async () => {
		const { api, reauth, assign } = await fresh();
		vi.stubGlobal('document', { querySelector: (sel: string) => (sel === '[role="dialog"]' ? {} : null) });
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(opaque()));
		await api.activity().catch(() => {});
		expect(assign).not.toHaveBeenCalled();
		expect(reauth.hold).toBe('edit');
	});

	it('regenerateThumbnail goes through the same redirect handling', async () => {
		const { api, ReauthError, reauth } = await fresh();
		const fetchMock = vi.fn().mockResolvedValue(opaque());
		await expect(api.regenerateThumbnail(7, fetchMock)).rejects.toBeInstanceOf(ReauthError);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/media/7/thumbnail',
			expect.objectContaining({ method: 'POST', redirect: 'manual', credentials: 'same-origin' })
		);
		expect(reauth.hold).toBe('write');
	});

	it('an edit hold clears once a request gets through again', async () => {
		const { api, reauth } = await fresh();
		reauth.hold = 'edit';
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(ok()));
		await api.activity();
		expect(reauth.hold).toBeNull();
	});

	it('a failed write stays owed after sign-in until a write succeeds', async () => {
		const { api, reauth } = await fresh();
		reauth.hold = 'write';
		reauth.dirty = true;
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(ok()));
		await api.activity();
		expect(reauth.hold).toBe('resubmit');
		expect(reauth.dirty).toBe(true);
		await api.rescan();
		expect(reauth.hold).toBeNull();
		expect(reauth.dirty).toBe(false);
	});

	it('a rejected write leaves the input counted as unsaved', async () => {
		const { api, reauth } = await fresh();
		reauth.dirty = true;
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('{}', { status: 400 })));
		await expect(api.rescan()).rejects.toMatchObject({ status: 400 });
		expect(reauth.dirty).toBe(true);
	});
});

// Every successful write marks list snapshots stale (HOLODEX-190); a read or a rejected
// write leaves them fresh.
describe('writes stale the list snapshots (HOLODEX-190)', () => {
	afterEach(() => vi.unstubAllGlobals());

	async function fresh() {
		vi.resetModules();
		const { api } = await import('./api');
		const { createNavSnapshot } = await import('./navSnapshot.svelte');
		const snap = createNavSnapshot<{ key: string }>();
		snap.save({ key: 'k' });
		return { api, stale: () => snap.take('k')?.stale };
	}

	it('a successful write', async () => {
		const { api, stale } = await fresh();
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
		await api.deleteMedia(4, { purge: false });
		expect(stale()).toBe(true);
	});

	it('not a read', async () => {
		const { api, stale } = await fresh();
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('{}', { status: 200 })));
		await api.activity();
		expect(stale()).toBe(false);
	});

	it('not a rejected write', async () => {
		const { api, stale } = await fresh();
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('{}', { status: 400 })));
		await expect(api.rescan()).rejects.toMatchObject({ status: 400 });
		expect(stale()).toBe(false);
	});
});

// Alias clients (F23/F43, extended by F58/ADR-088). Untested until now, unlike their
// curatePerson/renameEntity neighbours above — and the collapse makes them the only
// remaining write path for alternate names, so the 409-conflict contract and the
// entity-generic path mapping are worth pinning.
describe('entity alias clients', () => {
	afterEach(() => vi.unstubAllGlobals());

	function stub(status: number, body?: unknown) {
		const fetchMock = vi
			.fn()
			.mockResolvedValue(
				new Response(body === undefined ? null : JSON.stringify(body), { status })
			);
		vi.stubGlobal('fetch', fetchMock);
		return fetchMock;
	}

	it('addEntityAlias POSTs the alias and returns the updated list', async () => {
		const fetchMock = stub(200, { aliases: [{ id: 1, alias: 'J Law' }] });
		const res = await api.addEntityAlias('person', 7, 'J Law');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/7/aliases',
			expect.objectContaining({ method: 'POST', body: JSON.stringify({ alias: 'J Law' }) })
		);
		expect(res.aliases).toEqual([{ id: 1, alias: 'J Law' }]);
		expect(res.conflict).toBeUndefined();
	});

	it('carries source through, so the chip badge has provenance to render', async () => {
		stub(200, { aliases: [{ id: 2, alias: '宮崎駿', source: 'tmdb' }] });
		const res = await api.addEntityAlias('person', 7, '宮崎駿');
		expect(res.aliases?.[0].source).toBe('tmdb');
	});

	it('surfaces a 409 as a conflict rather than throwing — never a silent merge', async () => {
		stub(409, { conflict: { id: 42, name: 'Jennifer Lawrence' } });
		const res = await api.addEntityAlias('person', 7, 'J Law');
		expect(res.conflict).toEqual({ id: 42, name: 'Jennifer Lawrence' });
		expect(res.aliases).toBeUndefined();
	});

	it('throws on a non-409 error instead of reporting a phantom conflict', async () => {
		stub(500);
		await expect(api.addEntityAlias('person', 7, 'J Law')).rejects.toThrow();
	});

	it('deleteEntityAlias DELETEs the scoped alias path', async () => {
		const fetchMock = stub(204);
		await api.deleteEntityAlias('person', 7, 3);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/people/7/aliases/3',
			expect.objectContaining({ method: 'DELETE' })
		);
	});

	it('maps studio to its own base — AliasPanel is reused verbatim there', async () => {
		const fetchMock = stub(200, { aliases: [] });
		await api.addEntityAlias('studio', 4, 'Ghibli');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/studios/4/aliases',
			expect.objectContaining({ method: 'POST' })
		);
	});
});

// Film enrichment clients (F59/ADR-089 D5, HOLODEX-309). The routes have existed since
// ADR-086 but nothing in the SPA called them, so these pin the paths and verbs the film
// detail page and the owner enrich queue now depend on. The `runEnrichRefresh` cases are
// the load-bearing ones: they prove films ride the *generic* helper, so a future
// film-specific branch in enrichRefresh.ts would be a regression, not a fix.
describe('film enrichment clients (F59)', () => {
	afterEach(() => vi.unstubAllGlobals());

	function stub(status: number, body?: unknown) {
		const fetchMock = vi
			.fn()
			.mockResolvedValue(
				new Response(body === undefined ? null : JSON.stringify(body), { status })
			);
		vi.stubGlobal('fetch', fetchMock);
		return fetchMock;
	}

	it('ENRICH_ENTITY_BASE maps film to /films, alongside the three older kinds', () => {
		expect(ENRICH_ENTITY_BASE.film).toBe('films');
		// Pinned as a set: this record is exhaustive over EnrichEntityKind, so a new kind
		// that forgets its base segment silently 404s every refresh for that entity.
		expect(Object.keys(ENRICH_ENTITY_BASE).sort()).toEqual(['film', 'person', 'studio', 'video']);
	});

	it('enrichFilmResolve POSTs the film resolve path with provider and query', async () => {
		const fetchMock = stub(200, { candidates: [] });
		await api.enrichFilmResolve(12, 'tmdb', 'The Matrix');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich/resolve',
			expect.objectContaining({
				method: 'POST',
				body: JSON.stringify({ provider: 'tmdb', query: 'The Matrix' })
			})
		);
	});

	it('enrichFilmApply POSTs the external id under the snake_case key the API expects', async () => {
		const fetchMock = stub(200, { enriched: [] });
		await api.enrichFilmApply(12, 'tmdb', '603');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich',
			expect.objectContaining({
				method: 'POST',
				body: JSON.stringify({ provider: 'tmdb', external_id: '603' })
			})
		);
	});

	it('enrichFilmClear DELETEs the provider-scoped path, encoding the provider name', async () => {
		const fetchMock = stub(204);
		await api.enrichFilmClear(12, 'my provider');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich/my%20provider',
			expect.objectContaining({ method: 'DELETE' })
		);
	});

	it('enrich*Resolve sends retry only when set (HOLODEX-467)', async () => {
		let fetchMock = stub(200, { candidates: [] });
		await api.enrichVideoResolve(7, 'tmdb', 'clip');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/media/7/enrich/resolve',
			expect.objectContaining({ body: JSON.stringify({ provider: 'tmdb', query: 'clip' }) })
		);

		fetchMock = stub(200, { candidates: [] });
		await api.enrichFilmResolve(12, 'tmdb', 'clip', true);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich/resolve',
			expect.objectContaining({
				body: JSON.stringify({ provider: 'tmdb', query: 'clip', retry: true })
			})
		);
	});

	it('enrichDismiss/enrichRefresh route films through the generic kind dispatch', async () => {
		let fetchMock = stub(204);
		await api.enrichDismiss('film', 12, 'tmdb');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich/tmdb/dismiss',
			expect.objectContaining({ method: 'POST' })
		);

		fetchMock = stub(200, { results: [] });
		await api.enrichRefresh('film', 12, 'tmdb');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich/tmdb/refresh',
			expect.objectContaining({ method: 'POST' })
		);
	});

	it('runEnrichRefresh drives the film path with no film-specific branch of its own', async () => {
		const fetchMock = stub(200, { results: [] });
		const reload = vi.fn().mockResolvedValue(undefined);
		const busy: string[] = [];
		const errors: string[] = [];

		await runEnrichRefresh(
			'film',
			12,
			'tmdb',
			(v) => busy.push(v),
			(v) => errors.push(v),
			reload,
			() => {}
		);

		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich/tmdb/refresh',
			expect.objectContaining({ method: 'POST' })
		);
		// Busy is set to the provider then cleared, and the detail reload runs once — the
		// same contract the person/studio/video pages already rely on.
		expect(busy).toEqual(['tmdb', '']);
		expect(errors).toEqual(['']);
		expect(reload).toHaveBeenCalledTimes(1);
	});

	it('runEnrichRefreshAll opens the picker on a needs_review film result', async () => {
		const fetchMock = stub(200, { results: [{ provider: 'tmdb', status: 'needs_review' }] });
		const opened: string[] = [];

		await runEnrichRefreshAll(
			'film',
			12,
			() => {},
			() => {},
			async () => {},
			(p) => opened.push(p),
			() => {}
		);

		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/enrich/refresh-all',
			expect.objectContaining({ method: 'POST' })
		);
		// An ambiguous provider must never be silently dropped for films either.
		expect(opened).toEqual(['tmdb']);
	});

	// F66 RD8 / ADR-103 D4: a paused provider fails fast and the owner reads why.
	it('runEnrichRefreshAll reports a rate_limited row on the inline error slot', async () => {
		stub(200, {
			results: [
				{ provider: 'tmdb', status: 'rate_limited', retry_after: 42 },
				{ provider: 'other', status: 'refreshed' }
			]
		});
		const errors: string[] = [];
		const status: string[] = [];
		const reload = vi.fn().mockResolvedValue(undefined);

		await runEnrichRefreshAll(
			'person',
			3,
			() => {},
			(v) => errors.push(v),
			reload,
			() => {},
			(v) => status.push(v)
		);

		expect(reload).toHaveBeenCalledTimes(1); // the other provider's refresh still landed
		expect(errors.at(-1)).toBe('tmdb is rate-limiting — try again in 42 s');
		// The paused provider stays off the success line; the one that ran is on it.
		expect(status.at(-1)).toBe('No values came back from other');
	});

	it('runEnrichRefresh surfaces the 503 body line for a paused provider', async () => {
		stub(503, { error: 'tmdb is rate-limiting — try again in 17 s', provider: 'tmdb', retry_after: 17 });
		const errors: string[] = [];
		const status: string[] = [];

		await runEnrichRefresh(
			'person',
			3,
			'tmdb',
			() => {},
			(v) => errors.push(v),
			async () => {},
			(v) => status.push(v)
		);

		expect(errors.at(-1)).toBe('tmdb is rate-limiting — try again in 17 s');
		expect(status).toEqual(['']); // cleared at the start, never set to a success
	});

	// HOLODEX-86: a landed enrich says so inline, after the reload shows the fields.
	it('runEnrichRefresh reports the provider and field count on the status line', async () => {
		stub(200, { enriched: [{ canonical: 'birthdate' }, { canonical: 'birthplace' }] });
		const order: string[] = [];

		await runEnrichRefresh(
			'person',
			3,
			'tmdb',
			() => {},
			() => {},
			async () => {
				order.push('reload');
			},
			(v) => order.push(v)
		);

		expect(order).toEqual(['', 'reload', 'Enriched from tmdb · 2 fields']);
	});

	it('runEnrichRefreshAll lists only the providers that landed values', async () => {
		stub(200, {
			results: [
				{ provider: 'tmdb', status: 'refreshed', enriched: [{ canonical: 'a' }] },
				{ provider: 'p2', status: 'auto_applied', enriched: [{ canonical: 'a' }, { canonical: 'b' }] },
				{ provider: 'p3', status: 'no_candidates' },
				{ provider: 'p4', status: 'needs_review' },
				{ provider: 'p5', status: 'refreshed' }
			]
		});
		const status: string[] = [];

		await runEnrichRefreshAll(
			'person',
			3,
			() => {},
			() => {},
			async () => {},
			() => {},
			(v) => status.push(v)
		);

		// One clause for the providers that landed, one for those that ran but came back empty.
		expect(status.at(-1)).toBe('Enriched from tmdb, p2 · 3 fields; No values came back from p5');
	});

	it('surfaces a films-disabled 404 as an error instead of a silent no-op', async () => {
		// Film enrich routes are unregistered when films_enabled is off, so the only honest
		// client behaviour is to report the failure — the page renders it inline.
		stub(404);
		const errors: string[] = [];
		const reload = vi.fn().mockResolvedValue(undefined);

		await runEnrichRefresh('film', 12, 'tmdb', () => {}, (v) => errors.push(v), reload, () => {});

		expect(errors.at(-1)).toBeTruthy();
		expect(reload).not.toHaveBeenCalled();
	});
});

// The film year edit (F59/HOLODEX-317). The contract that matters here is that a
// (name, year) clash arrives as a 200 carrying {conflict} — NameEditControl routes a
// resolved conflict to its inline verdict card, and a *rejected* promise to a red
// error string. Mapping this to a 4xx would resurrect the error presentation the story
// exists to remove, so the shape is pinned on the client side too.
describe('film year edit (F59)', () => {
	afterEach(() => vi.unstubAllGlobals());

	function stub(status: number, body?: unknown) {
		const fetchMock = vi
			.fn()
			.mockResolvedValue(
				new Response(body === undefined ? null : JSON.stringify(body), { status })
			);
		vi.stubGlobal('fetch', fetchMock);
		return fetchMock;
	}

	it('PUTs the year to the film year path', async () => {
		const fetchMock = stub(200, { year: 1999 });
		const res = await api.setFilmYear(12, 1999);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/films/12/year',
			expect.objectContaining({ method: 'PUT', body: JSON.stringify({ year: 1999 }) })
		);
		expect(res.year).toBe(1999);
		expect(res.conflict).toBeUndefined();
	});

	it('surfaces a collision as a resolved conflict, never a throw', async () => {
		stub(200, { conflict: { film_id: 4, film_name: 'Dune', year: 2021 } });
		const res = await api.setFilmYear(12, 2021);
		// A throw here would render red inline-error text instead of the verdict card.
		expect(res.conflict).toEqual({ film_id: 4, film_name: 'Dune', year: 2021 });
		expect(res.year).toBeUndefined();
	});

	it('still throws on a real failure, so the control can show an error', async () => {
		stub(400, { error: 'year must be a positive number' });
		await expect(api.setFilmYear(12, 0)).rejects.toBeInstanceOf(ApiError);
	});
});

// F75 smart playlist and run clients (testing-strategy §23.4). Every one goes through
// `redirect: 'manual'` so a lapsed ForwardAuth session is a ReauthError, not a CORS
// failure (HOLODEX-127); this also closes §14's gap for the F69 calls they extend.
describe('smart playlist and run clients (F75)', () => {
	afterEach(() => vi.unstubAllGlobals());

	function stub(body: unknown) {
		const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status: 200 }));
		vi.stubGlobal('fetch', fetchMock);
		return fetchMock;
	}

	it('createPlaylist sends a smart query with redirect:manual', async () => {
		const fetchMock = stub({ playlist: { id: 1 } });
		await api.createPlaylist({ name: 'Noir', query: 'tag=3' });
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/playlists',
			expect.objectContaining({
				method: 'POST',
				redirect: 'manual',
				body: JSON.stringify({ name: 'Noir', query: 'tag=3' })
			})
		);
	});

	it('updatePlaylist sends query and play_shuffled with redirect:manual', async () => {
		for (const patch of [{ query: 'tag=4' }, { play_shuffled: true }]) {
			const fetchMock = stub({ playlist: { id: 2 } });
			await api.updatePlaylist(2, patch);
			expect(fetchMock).toHaveBeenCalledWith(
				'/api/v1/playlists/2',
				expect.objectContaining({ method: 'PATCH', redirect: 'manual', body: JSON.stringify(patch) })
			);
		}
	});

	it('freezePlaylist POSTs the freeze path with redirect:manual', async () => {
		const fetchMock = stub({ playlist: { id: 3 } });
		await api.freezePlaylist(3);
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/playlists/3/freeze',
			expect.objectContaining({ method: 'POST', redirect: 'manual' })
		);
	});

	it('mediaIds reads /media/ids with redirect:manual, sort and seed appended', async () => {
		const fetchMock = stub({ ids: [1, 2], seed: 7 });
		await expect(api.mediaIds('tag=3', 'random', 7)).resolves.toEqual({ ids: [1, 2], seed: 7 });
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/media/ids?tag=3&sort=random&seed=7',
			expect.objectContaining({ redirect: 'manual' })
		);
	});
});

// F90 P0-3: People and Studios send the owner's filters as repeated params, so the server
// sees every field, not only the last.
describe('entity list filters', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('repeats has and missing, and sends link', async () => {
		const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({ items: [], total: 0 }), { status: 200 }));
		vi.stubGlobal('fetch', fetchMock);
		await api.listStudios({ sort: 'enriched_desc', link: 'unlinked', has: ['country', 'website'], missing: ['branding'] });
		const url = new URL(String(fetchMock.mock.calls[0][0]), 'http://x');
		expect(url.pathname).toBe('/api/v1/studios');
		expect(url.searchParams.get('sort')).toBe('enriched_desc');
		expect(url.searchParams.get('link')).toBe('unlinked');
		expect(url.searchParams.getAll('has')).toEqual(['country', 'website']);
		expect(url.searchParams.getAll('missing')).toEqual(['branding']);
	});
});

// A source pick has no Custom text to quote, so the collision names the field instead of
// printing "undefined" (production report: writing a film part's studio to file).
describe('collisionMessage', () => {
	const conflict = { id: 2, title: 'Other', people: [], recorded_at: null, studios: [] };
	it('quotes a Custom value', () => {
		expect(collisionMessage('title', 'Ada', conflict)).toBe('"Ada" already matches another video: Other');
	});
	it('names the field for a source pick', () => {
		expect(collisionMessage('studio', undefined, conflict)).toBe('This studio already matches another video: Other');
	});
});

// HOLODEX-699: the dialog shows whatever this throws, so a refusal keeps the server's reason.
describe('writebackMedia', () => {
	afterEach(() => vi.unstubAllGlobals());
	const answer = (status: number, body?: unknown) =>
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(body === undefined ? null : JSON.stringify(body), { status })));
	const req = { decisions: [{ field: 'title', source: 'manual' as const, manual_value: 'Harbor Light' }], fields: [] };

	it('resolves when the choices are saved, with or without a queued write', async () => {
		answer(204);
		await expect(api.writebackMedia(7, req)).resolves.toBeUndefined();
		answer(202, { job_id: 1 });
		await expect(api.writebackMedia(7, req)).resolves.toBeUndefined();
	});

	it('names the video a choice would duplicate', async () => {
		answer(409, { error: 'x', conflict: { id: 2, title: 'Harbor Light', people: [], studios: [] } });
		await expect(api.writebackMedia(7, req)).rejects.toThrow('"Harbor Light" already matches another video: Harbor Light');
	});

	it("passes on the server's own reason for any other refusal", async () => {
		answer(400, { error: 'provider is not matched to this item' });
		await expect(api.writebackMedia(7, req)).rejects.toThrow('provider is not matched to this item');
		answer(409, { error: 'item is deleted' });
		await expect(api.writebackMedia(7, req)).rejects.toThrow('item is deleted');
	});
});
