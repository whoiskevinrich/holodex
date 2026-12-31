<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { beforeNavigate, snapshot } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '#lib/api.ts';
	import { toMessage, aliasHint, personKey } from '#lib/format.ts';
	import { enrichedLine, runEnrichRefresh, runEnrichRefreshAll } from '#lib/enrichRefresh.ts';
	import { StatusLine } from '#lib/statusLine.svelte.ts';
	import { activity } from '#lib/activity.svelte.ts';
	import type {
		Completeness,
		DecisionSource,
		EnrichedField,
		EnrichSource,
		EntityRef,
		ExternalLink,
		Person,
		PersonAlias,
		SkippedAlias,
		PersonDetailResponse,
		PersonImageRole,
		PersonImageSet,
		ResolvedField,
		Video
	} from '#lib/types.ts';
	import { providerOf } from '#lib/f36.ts';
	import { expandedField } from '#lib/expandedField.svelte.ts';
	import AsyncState from '#lib/components/shared/AsyncState.svelte';
	import ExpandableText from '#lib/components/shared/ExpandableText.svelte';
	import CurationFieldRow from '#lib/components/curation/CurationFieldRow.svelte';
	import EntityVideos from '#lib/components/entity/EntityVideos.svelte';
	import FilmsRow from '#lib/components/entity/FilmsRow.svelte';
	import PeopleGrid from '#lib/components/entity/PeopleGrid.svelte';
	import AddPersonButton from '#lib/components/entity/AddPersonButton.svelte';
	import SimilarPeoplePicker from '#lib/components/entity/SimilarPeoplePicker.svelte';
	import { valueHref } from '#lib/valueLinks.ts';
	import { reloadedValue, saveForReload } from '#lib/detailsReturn.ts';
	import { filmsRow } from '#lib/filmsRow.svelte.ts';
	import ProvenanceBadge from '#lib/components/enrichment/ProvenanceBadge.svelte';
	import EntityVideoMeta from '#lib/components/entity/EntityVideoMeta.svelte';
	import EnrichPicker from '#lib/components/enrichment/EnrichPicker.svelte';
	import EnrichProviderChips from '#lib/components/enrichment/EnrichProviderChips.svelte';
	import NoProviderHint from '#lib/components/enrichment/NoProviderHint.svelte';
	import AliasPanel from '#lib/components/person/AliasPanel.svelte';
	import PersonBanner from '#lib/components/person/PersonBanner.svelte';
	import CoreImageEditButton from '#lib/components/person/CoreImageEditButton.svelte';
	import PersonImageFrame from '#lib/components/person/PersonImageFrame.svelte';
	import NationalityFlags from '#lib/components/person/NationalityFlags.svelte';
	import PersonGallery from '#lib/components/person/PersonGallery.svelte';
	import SourceBadge from '#lib/components/curation/SourceBadge.svelte';
	import SourceEditModal from '#lib/components/curation/SourceEditModal.svelte';
	import UrlValueList from '#lib/components/curation/UrlValueList.svelte';
	import ValueLinks from '#lib/components/curation/ValueLinks.svelte';
	import AutoFieldRows from '#lib/components/curation/AutoFieldRows.svelte';
	import PromotedFieldEdit from '#lib/components/curation/PromotedFieldEdit.svelte';
	import TagMappingEditor from '#lib/components/curation/TagMappingEditor.svelte';
	import TagMappingPill from '#lib/components/curation/TagMappingPill.svelte';
	import { TagMappingRows } from '#lib/tagMappingRows.svelte.ts';
	import CompletenessPanel from '#lib/components/completeness/CompletenessPanel.svelte';
	import TagEditor from '#lib/components/entity/TagEditor.svelte';
	import NameEditControl from '#lib/components/entity/NameEditControl.svelte';
	import DisplayNameLine from '#lib/components/entity/DisplayNameLine.svelte';
	import MergeOfferCard from '#lib/components/entity/MergeOfferCard.svelte';
	import { providerFromWinningSource, calculatedFrom } from '#lib/format.ts';

	let person = $state<Person | null>(null);
	// The grid's unfiltered count, bound up from EntityVideos (HOLODEX-501).
	let videoTotal = $state<number | null>(null);
	// Bumped by reloadDetail so a mutation that changes the set (a merge-in) re-reads the grid.
	let gridRefresh = $state(0);
	// F37: the unified resolved view (baseline `record`, no in_sync) — same shape the media
	// page consumes; the raw enriched[] block is retired.
	let resolved = $state<ResolvedField[]>([]);
	let images = $state<PersonImageSet>({ roles: {}, gallery: [] });
	let completeness = $state<Completeness | null>(null); // F55.13, owner-gated
	let externalLinks = $state<ExternalLink[]>([]); // HOLODEX-266, ADR-083 D1
	let loading = $state(true);
	let error = $state('');

	// Similar people (F99). The tiles and the dialog's chips share one busy gate, but each
	// shows its own failure.
	let similar = $state<Person[]>([]);
	let similarBusy = $state<string | null>(null);
	let similarWrites = 0; // finished writes, so an older re-read can't undo one on screen
	let similarOpen = $state(false);
	let similarRemoveError = $state('');
	let similarAddButton = $state<HTMLButtonElement | null>(null);

	// Owner core-slot upload (F25): one hidden file input, retargeted per role.
	let coreInput = $state<HTMLInputElement | null>(null);
	let uploadRole = $state<PersonImageRole>('headshot');
	let uploadBusy = $state('');
	let imageError = $state('');

	// Alternate names (F23, ADR-036) — search & scan routing. Since F58 (ADR-088) this is
	// the ONLY set of alternate names on the page: provider `also_known_as` values are
	// written into the same store and arrive here carrying `source`, rather than rendering
	// as a second, display-only "Also known as" row that could neither search nor route.
	// Read from the person payload and bound into AliasPanel (F43), which owns add/delete/
	// merge. `conflict` is the collision offer AliasPanel renders — set either by an added
	// alias (inside the panel) or by a rename collision (F37 RD1, routed in from below).
	let aliases = $state<PersonAlias[]>([]);
	// Provider names a collision kept off this person (ADR-088 D5) — the panel's review
	// line. Owner-gated server-side: the key is absent from a visitor's payload.
	let skippedAliases = $state<SkippedAlias[]>([]);
	let conflict = $state<EntityRef | null>(null);

	// Enrichment controls (owner-only, F22). sources is loaded once when the client
	// is confirmed owner; the picker drives a provider resolve→apply. pickerProvider
	// holds the provider whose EnrichPicker is open ('' = closed); busy holds the
	// provider name currently being cleared or refreshed (HOLODEX-119, F47 RD7);
	// refreshingAll is Refresh-all's own busy flag (F47 RD8 — it isn't one provider).
	let sources = $state<EnrichSource[]>([]);
	// Set once /enrich/sources answers, so an empty list means "none configured" rather
	// than "not loaded yet" or "the fetch failed" (HOLODEX-88).
	let sourcesLoaded = $state(false);
	let pickerProvider = $state('');
	function openPicker(p: string) {
		pickerProvider = p;
	}
	let busy = $state('');
	let refreshingAll = $state(false);
	// Action errors render inline in the panel — never via the page-level `error`,
	// which AsyncState uses to replace the whole page.
	let actionError = $state('');
	// The enrich success line (HOLODEX-86) — beside actionError, cleared after 4 s.
	const enrichStatus = new StatusLine();

	// Rename flow (HOLODEX-269, docked-pencil NameEditControl on the hero name — replaces
	// the F37 RD1 SourceSelect/onadopt intercept). A 409 shows the merge offer inline; these
	// two only cover the inline verdict's own busy/error (NameEditControl owns the rest).
	let renameMergeBusy = $state(false);
	let renameMergeError = $state('');

	// Bio edit modal (HOLODEX-303) — owner-only pencil next to the header bio opens this;
	// SourceEditModal owns its own staged-selection/Confirm state, this just tracks open/closed.
	let bioEditOpen = $state(false);

	const id = $derived(Number(page.params.id));
	const isOwner = $derived(activity.effectiveOwner); // owner AND Owner view on (F29)
	// Banner renders only when a real one is set — for everyone, including the owner
	// (F25.30). Not every person has a banner-sized image; an empty 8:3 placeholder band
	// would dominate the page with generic art. Mirrors the poster rule (F25.27).
	const hasBanner = $derived(images.roles.banner?.present ?? false);
	// F25.31: when a poster exists it leads the hero (see the hero snippet below) — hoisted
	// so the margin class and the branch pick share one source of truth instead of two
	// textually-identical `images.roles.poster?.present` reads that could drift.
	const posterLed = $derived(images.roles.poster?.present ?? false);
	const heroMarginClass = $derived(
		!hasBanner ? (isOwner ? 'mt-3' : '') : posterLed ? '-mt-12 sm:-mt-14' : '-mt-10 sm:-mt-12'
	);
	// HOLODEX-119: every person-capable provider gets its own match/enrich/clear
	// affordance (the backend is already per-provider). Was collapsed to the first.
	const personProviders = $derived(
		sources.filter((s) => s.entity_types.includes('person')).map((s) => s.name)
	);
	// A provider is "linked" (Clear offered) when a resolved field carries one of its
	// candidates or merge values — the F37 replacement for scanning the retired enriched[].
	function providerLinked(p: string): boolean {
		return resolved.some(
			(f) =>
				(f.candidates ?? []).some((c) => providerOf(c.source) === p) ||
				(f.items ?? []).some((it) => it.sources.includes(p))
		);
	}

	// The heading renders the resolved name — a display decision may pick a provider or
	// custom spelling (F60 RD9, HOLODEX-378) — and falls back to the canonical column when
	// the row is absent. DisplayNameLine carries the name field's own SourceBadge, so
	// `name` stays out of the field list below.
	const nameField = $derived(resolved.find((f) => f.canonical === 'name'));
	let nameControl = $state<NameEditControl | null>(null);
	const displayName = $derived(nameField?.values[0] || person?.name || '');
	// Field partitions (F37 handoff): the replace fields, then the merge fields ("Also
	// known as"). Name is excluded (rendered via NameEditControl in the hero, HOLODEX-269),
	// as is a field with no value and no candidates; visitors additionally see only fields
	// that resolved to a value.
	// HOLODEX-139: the resolved `nationality` values feed the hero flag beside the name.
	// Free text (TMDB place of birth, or a plain nationality word) → country → flag,
	// derived client-side; visitors see it too since resolved carries surviving values.
	const nationalityValues = $derived(
		resolved.find((f) => f.canonical === 'nationality')?.values ?? []
	);
	const replaceFields = $derived(
		resolved.filter(
			(f) =>
				f.canonical !== 'name' &&
				!f.multi &&
				!f.auto_registered &&
				(isOwner
					? f.values.length > 0 || (f.candidates ?? []).length > 0
					: f.values.some((v) => v.trim() !== ''))
		)
	);
	// Split the compact single-line vitals from the long-text prose (bio): the vitals
	// tile the two-column grid, and the long-text field renders in the hero header
	// instead (HOLODEX-303) — never in both places.
	const compactFields = $derived(replaceFields.filter((f) => f.display !== 'long_text'));
	const longFields = $derived(replaceFields.filter((f) => f.display === 'long_text'));
	// The header's long-text field is always bio specifically (HOLODEX-303), never
	// "whichever long_text field is first" — an owner-promoted long_text field (see
	// PromoteFieldEditor's "Long text" render option) must not be able to displace bio
	// from the header just because it happened to resolve first. Any long_text field
	// OTHER than bio still needs a home; see extraLongFields below.
	//
	// The resolver omits a replace field entirely once it has zero candidates and no standing
	// decision (internal/resolver/resolver.go) — so a person with no bio anywhere (no record
	// value, no provider match) never gets a `bio` entry in `resolved` at all. Falling through
	// to `undefined` there would silently drop the "Bio" label + pencil for the owner (the
	// handoff's edge case: "owner still gets the pencil, to set one"), so synthesize a minimal
	// placeholder when nothing resolved and there's an owner around to use the pencil.
	const bioField = $derived(
		longFields.find((f) => f.canonical === 'bio') ??
			(isOwner ? { canonical: 'bio', label: 'Bio', display: 'long_text' as const, values: [] } : undefined)
	);
	// A long_text field other than bio (e.g. an owner-promoted field) doesn't move to the
	// header — only bio does — but still needs to render somewhere, or it silently
	// disappears from the page (value, provenance, AND the promotion edit/demote control).
	const extraLongFields = $derived(longFields.filter((f) => f.canonical !== 'bio'));
	const mergeFields = $derived(
		resolved.filter((f) => !!f.multi && !f.auto_registered && (isOwner || f.values.length > 0))
	);
	// F39 (ADR-056): display-only auto-registered non-canonical fields — the provider's
	// extra attributes, rendered read-only after the curatable fields under an
	// "Additional details" divider. Same for owner and visitor (no controls).
	const extraFields = $derived(resolved.filter((f) => f.auto_registered && f.values.length > 0));
	let attachConfirming = $state(false); // AutoFieldRows shows a confirmation with Undo

	// Mapping a row's value to a tag (F100). One editor is open at a time, and never beside a
	// row's open source choices.
	const tagRows = new TagMappingRows(() => reloadDetail(false));
	$effect(() => {
		if (expandedField.key || !isOwner) tagRows.close();
	});

	// Details fold (HOLODEX-539): the field list is closed at rest for owner AND visitor —
	// unlike the media Metadata fold, which stays open for visitors; the owner chose this
	// deliberately. The header (label, field count, Enrich chips) stays visible; the count
	// is the summary that keeps the fold honest.
	let detailsExpanded = $state(false);
	const detailsFieldCount = $derived(
		compactFields.length + mergeFields.length + extraLongFields.length + extraFields.length
	);

	// A `#field-<canonical>` landing (completeness queue rows) must open the fold first, or
	// it lands on a row clipped and `inert` (HOLODEX-398's hazard on the media page). Keyed
	// on the hash itself because SvelteKit runs no afterNavigate for a same-page hash change.
	$effect(() => {
		const hash = page.url.hash;
		if (!hash || loading || returnTo) return;
		untrack(() => void openDeepLinkedDetail(hash));
	});

	async function openDeepLinkedDetail(hash: string) {
		if (!/^#field-[\w-]+$/.test(hash)) return;
		const row = document.getElementById(hash.slice(1));
		// Only rows inside the fold — `#field-photo-upload` and friends live elsewhere.
		if (!row?.closest('#person-details-fields')) return;
		detailsExpanded = true;
		await tick();
		row.scrollIntoView({ block: 'center' });
	}

	// Back and reload return to the value that was clicked (F101 P0-4). `clicked` is the query
	// of the link left by; SvelteKit's snapshot keeps it for that history entry alone, so
	// opening the page any other way still finds Details folded. A reload has its own store.
	let clicked: string | null = null;
	let returnTo = $state<string | null>(null);
	let foldMotion = $state(true); // off while Details opens for a return
	let detailsButton = $state<HTMLButtonElement | null>(null);
	beforeNavigate(({ to, type }) => {
		if (type === 'leave') return saveForReload(id, detailsExpanded ? clicked : null);
		if (to?.url.pathname === '/people' && to.url.searchParams.has('attr')) clicked = to.url.search;
	});
	$effect(() => {
		if (returnTo && !loading && person) untrack(() => void openAtValue(returnTo!));
	});

	async function openAtValue(search: string) {
		returnTo = null;
		clicked = search;
		foldMotion = false;
		detailsExpanded = true;
		await tick();
		const fold = document.getElementById('person-details-fields');
		const link = [...(fold?.querySelectorAll('a') ?? [])].find((a) => a.search === search);
		const key = CSS.escape(new URLSearchParams(search).get('attr') ?? '');
		const row = fold?.querySelector(`#field-${key}, [data-field="${key}"]`);
		(link ?? detailsButton)?.focus({ preventScroll: true });
		const target = link ?? row ?? detailsButton;
		const box = target?.getBoundingClientRect();
		if (box && (box.top < 0 || box.bottom > window.innerHeight)) target!.scrollIntoView({ block: 'center' });
		// The next frame, so the opened height is already painted when the motion is back.
		requestAnimationFrame(() => (foldMotion = true));
	}

	// The provider name behind a visitor row's ProvenanceBadge — the winning namespace
	// unless it is a baseline source (record/file/manual). Shared with AutoFieldRows.
	const winnerProvider = (f: ResolvedField): string => providerFromWinningSource(f.winning_source);

	function applyPersonDetail(res: PersonDetailResponse) {
		person = res.person;
		resolved = res.resolved ?? [];
		images = res.images ?? { roles: {}, gallery: [] };
		aliases = res.person.aliases ?? [];
		skippedAliases = res.skipped_aliases ?? [];
		completeness = res.completeness ?? null;
		externalLinks = res.external_links ?? [];
		similar = res.similar_people ?? [];
		tagRows.fields = res.tag_mapping_fields ?? [];
	}

	function load(current: number) {
		loading = true;
		error = '';
		api
			.getPerson(current)
			.then((res) => {
				// Like reloadDetail: an answer for a person already left isn't about this one.
				if (current === id) applyPersonDetail(res);
			})
			.catch((e) => {
				if (current === id) error = toMessage(e);
			})
			.finally(() => {
				if (current === id) loading = false;
			});
	}

	$effect(() => {
		expandedField.reset(); // no per-entity scope of its own (F56.9) — clear on nav between people
		clicked = null;
		returnTo = reloadedValue(id);
		detailsExpanded = false; // the route component is reused across /people/A → /people/B
		similarOpen = false;
		similarBusy = null;
		similarRemoveError = '';
		staleChecked = false;
		tagRows.reset();
		load(id);
	});
	// After the effect above, which forgets the value of the person before.
	snapshot<string | null>({
		id: 'person-details',
		capture: () => (detailsExpanded ? clicked : null),
		restore: (v) => (returnTo = v)
	});

	// Refresh on open (F22.6c): once the saved data is showing, ask the server to refresh
	// the linked providers whose data is old. One attempt per page open, so a reload, a
	// merge or toggling Owner view never asks again. Waits for `isOwner` because the
	// layout's capabilities can land after the person does.
	let staleChecked = false;
	$effect(() => {
		if (!isOwner || loading || person?.id !== id || staleChecked) return;
		staleChecked = true;
		void refreshStale(id);
	});

	async function refreshStale(current: number) {
		try {
			const { refreshed } = await api.enrichRefreshStale(current);
			// The person's own data only; their video list can't have changed.
			if (refreshed.length && current === id) await reloadDetail(false);
		} catch {
			// Nobody clicked, so there is nothing to report: the saved data stays, and the
			// activity history has the failed call.
		}
	}

	// Load providers once the client is confirmed owner (the layout polls caps).
	$effect(() => {
		if (isOwner && !sourcesLoaded) {
			api
				.enrichSources()
				.then((res) => {
					sources = res.sources ?? [];
					sourcesLoaded = true;
				})
				.catch(() => {});
		}
	});

	// Films row (F56, design handoff §5) — see filmsRow.svelte.ts.
	const filmsState = filmsRow(() => id, 'personId');

	// Refetch-after-mutate (cf. the media page's applyMediaDetail idiom): re-read the
	// person so resolved[] reflects a new decision/curation/enrichment without flashing
	// the whole page through the AsyncState loading view. Non-fatal on error.
	// refreshGrid is false for a change that can't touch the video set (the person's own tags).
	let detailReloads = 0;
	let shownReload = 0; // the newest reload applied so far
	async function reloadDetail(refreshGrid = true) {
		const current = id;
		const writes = similarWrites;
		const reload = ++detailReloads;
		try {
			const res = await api.getPerson(current);
			// The owner moved to another person meanwhile: this answer isn't about them.
			if (current !== id) return;
			if (refreshGrid) gridRefresh++;
			// A later reload may already have shown newer values: the refresh on open can
			// overlap an owner's edit.
			if (reload < shownReload) return;
			shownReload = reload;
			applyPersonDetail(writes === similarWrites ? res : { ...res, similar_people: similar });
		} catch {
			// Non-fatal — the mutation already succeeded; a full reload reconciles.
		}
	}

	async function changeSimilar(write: typeof api.addSimilarPerson, p: Person) {
		if (similarBusy) return;
		const current = id;
		similarBusy = personKey(p);
		similarRemoveError = '';
		try {
			const res = await write(current, p.id);
			if (current !== id) return;
			similar = res.similar_people;
			similarWrites++;
		} finally {
			if (current === id) similarBusy = null;
		}
	}

	async function removeSimilarTile(p: Person) {
		const current = id;
		try {
			await changeSimilar(api.removeSimilarPerson, p);
		} catch (e) {
			if (current === id) similarRemoveError = toMessage(e);
		}
	}

	// The first add and the last removal swap the add control for another, so the dialog has
	// nothing to give focus back to; the one there now takes it.
	async function closeSimilar() {
		if (similarBusy) return; // a failure still on its way would have nowhere to show
		similarOpen = false;
		await tick();
		if (document.activeElement === document.body) similarAddButton?.focus();
	}

	async function clearProvider(p: string) {
		busy = p;
		actionError = '';
		enrichStatus.show(''); // an "Enriched from p" line would contradict the clear
		try {
			await api.enrichClear(id, p);
			// The clear also removes the provider's images (HOLODEX-610).
			await Promise.all([reloadDetail(), reloadImages()]);
		} catch (e) {
			actionError = toMessage(e);
		} finally {
			busy = '';
		}
	}

	// "Refresh" (RD7/P0-5) and "Refresh all" (RD8/P1-2) — shared with the video/studio
	// detail pages via #lib/enrichRefresh; only the busy/error state and reload differ.
	async function refreshProvider(p: string) {
		await runEnrichRefresh(
			'person',
			id,
			p,
			(v) => (busy = v),
			(v) => (actionError = v),
			reloadDetail,
			(v) => enrichStatus.show(v)
		);
	}

	async function refreshAll() {
		await runEnrichRefreshAll(
			'person',
			id,
			(v) => (refreshingAll = v),
			(v) => (actionError = v),
			reloadDetail,
			openPicker,
			(v) => enrichStatus.show(v)
		);
	}

	// EnrichPicker confirm: the dialog closes, so the page says
	// what landed once the reload shows it (HOLODEX-86).
	async function onApplied(fields: EnrichedField[], provider: string) {
		// A rematch swaps the provider's images too (HOLODEX-610).
		await Promise.all([reloadDetail(), reloadImages()]);
		enrichStatus.show(enrichedLine(provider, fields.length));
	}

	// F37: persist a per-field source decision then refetch so resolved[] reflects it.
	// DB-only — a person has no file, so there is no writeback and no sync state. Unlike
	// the media page, selecting the record chip is a STANDING blank-pin decision (RD3:
	// `{source:"record"}` suppresses a provider value until re-decided), so every chip
	// maps to PUT. `name` never reaches here (the SourceSelect intercept owns it, RD1).
	async function decideField(canonical: string, source: DecisionSource, manualValue?: string) {
		await api.setPersonFieldDecision(id, canonical, {
			source,
			...(source === 'manual' ? { manual_value: manualValue ?? '' } : {})
		});
		await reloadDetail();
	}

	// Rename flow (HOLODEX-269). NameEditControl performs the rename call itself via
	// onCommit; a 409 resolves to {conflict} and NameEditControl renders the `verdict`
	// snippet below inline (no navigation into the Aliases card).
	async function commitPersonRename(value: string): Promise<{ ok: true } | { conflict: EntityRef }> {
		const res = await api.renameEntity('person', id, value);
		if (res.conflict) return { conflict: res.conflict };
		await reloadDetail();
		return { ok: true };
	}

	// The owner confirmed the colliding entity is the same person — fold it in (never
	// auto-merge, F23 invariant). `resolve` is NameEditControl's own dismiss callback.
	async function mergeRenameConflict(mergeConflict: EntityRef, resolve: () => void) {
		renameMergeBusy = true;
		renameMergeError = '';
		try {
			await api.mergeEntities('person', id, mergeConflict.id);
			resolve();
			await reloadDetail();
		} catch (e) {
			renameMergeError = toMessage(e);
		} finally {
			renameMergeBusy = false;
		}
	}

	// After any merge (via AliasPanel or the rename verdict), reload so the (now larger)
	// video list + new alias show.
	function onMerged() {
		load(id);
	}

	// Version stamp for a core role's serving URL, or undefined (empty slot → the
	// backend serves the themed placeholder; no ?v= needed).
	function roleVersion(role: PersonImageRole): number | undefined {
		return images.roles[role]?.version || undefined;
	}

	// Owner: open the file picker targeting a specific core role (F25.7).
	function pickCore(role: PersonImageRole) {
		uploadRole = role;
		coreInput?.click();
	}

	async function onCorePick(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file || uploadBusy) return;
		uploadBusy = uploadRole;
		imageError = '';
		try {
			await api.uploadPersonImage(id, file, uploadRole);
			// Refresh just the image set — the new ?v= stamp busts the cache for the
			// uploaded role — without flashing the whole page through the AsyncState
			// loading view (a full load() would). Awaited so the busy label holds until
			// the new image is in hand, giving a clean swap (e.g. add-banner → banner).
			await reloadImages();
		} catch (err) {
			imageError = toMessage(err);
		} finally {
			uploadBusy = '';
		}
	}

	// Owner: empty a core slot (HOLODEX-610). A slot's version is its image id, so the
	// gallery's delete endpoint serves it. Core deletes don't suppress, so a later
	// enrichment refresh may fill the slot again.
	async function removeCore(role: PersonImageRole) {
		const imageId = images.roles[role]?.version;
		if (!imageId || uploadBusy) return;
		uploadBusy = role;
		imageError = '';
		try {
			await api.deletePersonImage(id, imageId);
			await reloadImages();
		} catch (err) {
			imageError = toMessage(err);
		} finally {
			uploadBusy = '';
		}
	}

	// Re-read the image set after a gallery change without refetching the whole person.
	async function reloadImages() {
		try {
			images = await api.getPersonImages(id);
		} catch (err) {
			// Non-fatal (the mutation already succeeded; a full reload reconciles), but log
			// it so a persistently failing refresh is debuggable rather than silent.
			console.error('reloadImages: image set refresh failed', err);
		}
	}
</script>

{#snippet pencilIcon(sizeClass = 'h-3 w-3')}
	<svg class={sizeClass} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
		<path
			stroke-linecap="round"
			stroke-linejoin="round"
			d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
		/>
	</svg>
{/snippet}

<!-- Owner Edit overlay for a core image slot; the lock marks one the owner set (HOLODEX-43). -->
{#snippet editBtn(role: PersonImageRole, position: string, compact = false)}
	<CoreImageEditButton
		{role}
		{position}
		{compact}
		{isOwner}
		locked={images.roles[role]?.locked ?? false}
		busy={uploadBusy === role}
		onclick={() => pickCore(role)}
		onremove={images.roles[role]?.present ? () => removeCore(role) : undefined}
	/>
{/snippet}

<!-- Owner-only pencil after the header bio text (HOLODEX-303) — opens SourceEditModal, the
     modal variant of the tier-2 source control (replaces SourceBadge's inline chip row for
     this long_text field; see the design handoff for why). -->
{#snippet bioEditBtn()}
	<button
		type="button"
		onclick={() => (bioEditOpen = true)}
		aria-label={`Edit ${bioField?.label}`}
		class="ml-1 inline-flex rounded-theme align-middle text-muted hover:text-accent focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent"
	>
		{@render pencilIcon()}
	</button>
{/snippet}

<AsyncState {loading} error={error || (!person ? 'Not found.' : '')}>
	<EntityVideos
		name={person?.display_name ?? person?.name ?? ''}
		facet={{ person: [id] }}
		bind:total={videoTotal}
		refreshKey={gridRefresh}
		empty="No videos for this person."
		scrollKey={`person:${id}`}
	>
		{#snippet hero()}
			<!-- F25 hero, ratio + hierarchy corrected by the 2026-07-12 design-critique pass: an
			     8:3 (1600×600) parallax banner with the overlap row pulled up into its lower-left
			     so the name reads as one unit with the face (not stranded above the banner). When a
			     poster exists it leads as the primary avatar (poster art fits this app's
			     film-archive framing better than a same-height headshot sliver), with the 1:1
			     headshot as a small identity badge on the poster's lower-left corner; with no
			     poster, the headshot alone is the primary avatar as before. The poster shows only
			     when a real one exists: an empty poster slot would just duplicate the headshot's
			     placeholder. Owners set a missing poster from the gallery below (promote-with-crop).
			     F25.30's decision to show no banner placeholder (owner-only "Add banner" affordance,
			     nothing for visitors) was reviewed and kept — its reasoning (an empty band would
			     dominate the page with generic art) applies just as much at 8:3 as it did at 5:2. -->
			<div class="relative">
				{#if hasBanner}
					<PersonBanner personId={id} name={person?.name ?? ''} version={roleVersion('banner')} eager />
					{@render editBtn('banner', 'right-2 top-2')}
				{:else if isOwner}
					<!-- No banner set: the owner gets an explicit add path here, since the band was the
					     only entry point for setting one. Visitors see nothing — the row below sits flush
					     at the top with no overhang. Reuses the core-slot upload (F25.30). -->
					<button
						onclick={() => pickCore('banner')}
						disabled={uploadBusy === 'banner'}
						title="Add banner"
						class="flex w-full items-center justify-center gap-2 rounded-theme border border-dashed border-rule bg-surface px-3 py-4 text-sm font-semibold text-muted hover:border-accent hover:text-accent"
					>
						{uploadBusy === 'banner' ? 'Adding…' : '+ Add banner'}
					</button>
				{/if}
				<!-- The headshot+name row overhangs the banner only when there is one; with no band it
				     sits flush (a small gap below the owner's add-banner control). (F25.30)
				     HOLODEX-303: bio joins this row as a third column on sm+ (divider, clamped to
				     the row's height so a long bio never grows it); below sm it drops out and stacks
				     full-width beneath the name/meta block instead (unclamped — allowed to grow the
				     header there, a deliberate mobile tradeoff). The row itself carries `relative`
				     so it (and every child, including the bio column) paints above the banner
				     (a positioned z-index:0 element) in the overhang band — the same stacking trick
				     `.media-lift` already gives the avatar. Without it, the bio's top lines
				     were unreadable: an unpositioned element paints under a positioned z-index:0
				     sibling regardless of DOM order. -->
				<div
					class="relative flex flex-col gap-4 pl-3 sm:flex-row sm:items-stretch {heroMarginClass} {hasBanner
						? 'sm:rounded-theme sm:bg-black/55 sm:py-1.5 sm:pr-2'
						: ''}"
				>
					<!-- `min-w-0` (HOLODEX-356): this column is a flex item of the row above, so without it
					     its automatic minimum size is its min-content — which an unbreakable 60-character
					     name makes wider than the page. The `truncate` on the h1 inside cannot help, because
					     the column never shrinks far enough to clip anything. -->
					<div class="flex min-w-0 items-end gap-4">
					{#if posterLed}
						<!-- Poster-led: the poster is the primary avatar; the headshot rides as a small
						     identity badge on its lower-left corner (the bg-bg padding stands in for a
						     separating ring so the badge reads as its own layer over the poster art). -->
						<div class="relative shrink-0">
							<div class="media-lift">
								<PersonImageFrame
									personId={id}
									role="poster"
									name={person?.name ?? ''}
									alt={`${person?.name ?? ''}'s poster`}
									version={roleVersion('poster')}
									frameClass="portrait-frame--2x3 h-36 w-auto sm:h-44"
									sizes="(min-width: 640px) 118px, 96px"
									eager
								/>
								{@render editBtn('poster', 'right-1 top-1')}
							</div>
							<div class="absolute -bottom-2 -left-2 rounded-theme bg-bg p-0.5">
								<div class="media-lift" id="field-photo-upload">
									<PersonImageFrame
										personId={id}
										role="headshot"
										name={person?.name ?? ''}
										version={roleVersion('headshot')}
										frameClass="portrait-frame--1x1 h-16 w-16 sm:h-20 sm:w-20"
										sizes="(min-width: 640px) 80px, 64px"
										eager
									/>
									{@render editBtn('headshot', '-bottom-1 -right-1', true)}
								</div>
							</div>
						</div>
					{:else}
						<div class="media-lift shrink-0" id="field-photo-upload">
							<PersonImageFrame
								personId={id}
								role="headshot"
								name={person?.name ?? ''}
								version={roleVersion('headshot')}
								frameClass="portrait-frame--1x1 h-28 w-auto sm:h-36"
								sizes="(min-width: 640px) 144px, 112px"
								eager
							/>
							{@render editBtn('headshot', 'bottom-1 right-1')}
						</div>
					{/if}
					<div class="min-w-0 flex-1 pb-1">
						<NameEditControl
							bind:this={nameControl}
							name={displayName}
							editValue={person?.name ?? ''}
							{isOwner}
							onCommit={commitPersonRename}
							label="person"
							headingClass="skin-title min-w-0 truncate text-3xl font-semibold text-ink sm:text-4xl"
							hint={person ? aliasHint(person.name) : undefined}
						>
							{#snippet trailing()}
								<NationalityFlags values={nationalityValues} />
							{/snippet}
							{#snippet verdict(c, resolve)}
								<MergeOfferCard
									noun="person"
									entityName={person?.name ?? ''}
									conflict={c}
									busy={renameMergeBusy}
									error={renameMergeError}
									onmerge={() => mergeRenameConflict(c, resolve)}
									onkeepseparate={() => {
										renameMergeError = '';
										resolve();
									}}
								/>
							{/snippet}
						</NameEditControl>
						<DisplayNameLine
							field={nameField}
							canonical={person?.name ?? ''}
							{isOwner}
							decide={(s, mv) => decideField('name', s, mv)}
							onRename={() => nameControl?.open()}
							renameLabel="Rename this person"
						/>
						<EntityVideoMeta
							count={videoTotal}
							links={externalLinks}
							entityName={person?.name ?? ''}
						/>
					</div>
					</div>
					{#if isOwner || person?.tags?.length || bioField}
						<div class="hidden w-px shrink-0 bg-rule sm:block" aria-hidden="true"></div>
						<!-- Tags, then bio (F97 D1). The wrapper doesn't clip: the add form's suggestion
						     list hangs below it. Only the bio block does. -->
						<div class="flex min-w-0 flex-1 flex-col gap-3">
							{#if isOwner || person?.tags?.length}
								<section class="space-y-1.5">
									<h3 class="text-xs uppercase tracking-wide text-muted">Tags</h3>
									{#key id}
										<TagEditor
											entityId={id}
											tags={person?.tags ?? []}
											{isOwner}
											attach={api.addPersonTag}
											detach={api.removePersonTag}
											onmove={isOwner ? api.setPersonTagAlways : undefined}
											onchanged={() => reloadDetail(false)}
											limit={8}
										/>
									{/key}
								</section>
							{/if}
							{#if bioField}
								<div class="flex min-w-0 flex-1 flex-col overflow-hidden" id={`field-${bioField.canonical}`}>
									<h3 class="flex items-center gap-1 text-xs uppercase tracking-wide text-muted">
										{bioField.label}
										{#if isOwner}
											{@render bioEditBtn()}
										{/if}
									</h3>
									<div class="mt-1 flex-1 overflow-hidden">
										{#if bioField.values[0]?.trim()}
											{@const provider = !isOwner ? winnerProvider(bioField) : ''}
											<ExpandableText text={bioField.values[0]} lines={4} chevronLabel="bio" />
											{#if provider}
												<ProvenanceBadge {provider} label={provider} />
											{/if}
										{/if}
									</div>
								</div>
							{/if}
						</div>
					{/if}
				</div>
				{#if isOwner}
					<input
						bind:this={coreInput}
						onchange={onCorePick}
						type="file"
						accept="image/*"
						class="hidden"
						aria-hidden="true"
						tabindex="-1"
					/>
				{/if}
				{#if imageError}
					<p class="mt-2 text-sm text-warn">{imageError}</p>
				{/if}
			</div>
		{/snippet}

		{#snippet detail()}
			<!-- The one Aliases card (F43, collapsed onto by F58/ADR-088): every alternate
			     name lives here, owner-typed and provider-supplied alike, and all of them
			     drive search + scan routing. Rename stays on the Name chip row (RD1), so the
			     panel's own rename is off; the rename collision is routed in via `conflict`. -->
			{#if person}
				<AliasPanel
					entityType="person"
					entityId={id}
					entityName={person.name}
					bind:aliases
					{isOwner}
					bind:conflict
					{skippedAliases}
					onmerged={onMerged}
				/>
			{/if}

			{#if images.gallery.length || isOwner}
				<section class="rounded-theme border border-rule bg-surface p-4">
					<PersonGallery
						personId={id}
						name={person?.name ?? ''}
						items={images.gallery}
						owner={isOwner}
						onchanged={reloadImages}
					/>
				</section>
			{/if}

			<!-- Details (F37): every replace field on the F36 source-chip radiogroup with the
			     `record` baseline. Alternate names are NOT here — they are the Aliases panel
		     above, one list, since F58 (ADR-088).
			     Deliberate absences vs. the media page: no Write button, no out-of-sync pill
			     (a person has no file), and the Name row RENAMES (RD1) instead of pinning. -->
			{#if resolved.length || (isOwner && sourcesLoaded)}
				<section class="rounded-theme border border-rule bg-surface p-4">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<h2 class="text-xs uppercase tracking-wide text-muted" id="enrich-providers">
							{#if detailsFieldCount}
								<!-- HOLODEX-539: the label is the disclosure button (heading-wraps-button);
								     only the field list folds, so the Enrich chips stay reachable. -->
								<button
									bind:this={detailsButton}
									type="button"
									onclick={() => (detailsExpanded = !detailsExpanded)}
									aria-expanded={detailsExpanded}
									aria-controls="person-details-fields"
									class="btn-quiet -mx-1 -my-0.5 flex items-center gap-1.5 rounded-theme px-1 py-0.5 uppercase hover:bg-surface-2"
								>
									<svg
										class="h-3.5 w-3.5 transition-transform duration-200 motion-reduce:transition-none"
										class:rotate-90={detailsExpanded}
										viewBox="0 0 24 24"
										fill="none"
										stroke="currentColor"
										stroke-width="2"
										aria-hidden="true"
									>
										<path stroke-linecap="round" stroke-linejoin="round" d="M9 6l6 6-6 6" />
									</svg>
									Details
									<span class="normal-case tracking-normal">· {detailsFieldCount} field{detailsFieldCount === 1 ? '' : 's'}</span>
								</button>
							{:else}
								Details
							{/if}
						</h2>
						{#if isOwner && personProviders.length}
							<!-- HOLODEX-136: one compact chip per person-capable provider (icon +
							     name + Enrich), Clear in a ⋯ overflow once linked. Each opens its
							     own EnrichPicker and clears independently. -->
							<EnrichProviderChips
								providers={personProviders}
								linked={providerLinked}
								{busy}
								{refreshingAll}
								onenrich={openPicker}
								onrefresh={refreshProvider}
								onclear={clearProvider}
								onrefreshall={refreshAll}
							/>
						{:else if isOwner && sourcesLoaded}
							<NoProviderHint />
						{/if}
					</div>

					{#if detailsFieldCount || attachConfirming}
						<!-- Clipped, not unmounted, while closed: `#field-*` ids must exist for the
						     deep-link landing to find them; `inert` keeps the clipped rows out of tab order. -->
						<!-- Unclipped while the tag editor is open: its suggestions can hang below the last row. -->
						<div
							id="person-details-fields"
							class="{detailsExpanded && tagRows.openKey
								? 'overflow-visible'
								: 'overflow-hidden'} {foldMotion
								? 'transition-[max-height] duration-200 ease-out motion-reduce:transition-none'
								: ''}"
							style="max-height: {detailsExpanded ? '6000px' : '0px'}"
							inert={!detailsExpanded}
						>
						<dl class="mt-3 grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
							{#snippet promotedEdit(f: ResolvedField)}
								<PromotedFieldEdit {isOwner} field={f} entityType="person" entityNoun="people" onchanged={reloadDetail} />
							{/snippet}

							{#snippet tagPill(f: ResolvedField)}
								{@const mappable = isOwner ? tagRows.field(f.canonical) : undefined}
								{#if mappable}
									<TagMappingPill
										label={f.label}
										values={mappable.values}
										open={tagRows.openKey === f.canonical}
										onclick={() => tagRows.toggle(f.canonical)}
									/>
								{/if}
							{/snippet}
							{#snippet tagLine(f: ResolvedField)}
								{#if isOwner && tagRows.field(f.canonical)}
									<div aria-live="polite" class="text-xs text-muted">{tagRows.lines[f.canonical] ?? ''}</div>
								{/if}
							{/snippet}
							{#snippet tagEditor(f: ResolvedField)}
								{@const mappable = isOwner ? tagRows.field(f.canonical) : undefined}
								{#if mappable && tagRows.openKey === f.canonical}
									<TagMappingEditor
										fieldKey={f.canonical}
										label={f.label}
										values={mappable.values}
										bind:busy={tagRows.busy}
										ondone={tagRows.done(f.canonical)}
										onclose={() => tagRows.close()}
									/>
								{/if}
							{/snippet}

							{#each compactFields as f (f.canonical)}
								{#if f.computed}
									<!-- F45 (ADR-063): derived read-only row (Age / Age at death) — identical
									     for owner and visitor, no controls. Branches ahead of the owner/visitor
									     split so a computed field never reaches SourceSelect or promotedEdit. The
									     "calculated from …" provenance is a hover tooltip on the value itself —
									     no separate badge/icon. aria-label restates value + provenance for SR. -->
									{@const provenance = calculatedFrom(f.derived_from ?? [])}
									<div>
										<dt class="inline text-muted">{f.label}:</dt>
										<dd
											class="inline text-ink"
											title={provenance}
											aria-label={`${f.values[0]}, ${provenance}`}
										>
											{f.values[0]}
										</dd>
									</div>
								{:else if isOwner}
									<!-- Tier-2 replace field, owner (F56): SourceBadge renders the resolved
									     value + a click-to-expand ProvenanceBadge, byte-identical to the
									     visitor branch at rest. -->
									<div id={`field-${f.canonical}`}>
										<dt class="mb-1 text-muted">{f.label}:</dt>
										<dd>
											<SourceBadge
												field={f}
												baselineKey="record"
												decide={(s, mv) => decideField(f.canonical, s, mv)}
											>
												{#snippet value()}<ValueLinks values={f.values} label={f.label} href={(v) => valueHref(f, v)} />{/snippet}
												{#snippet trailing()}{@render tagPill(f)}{/snippet}
											</SourceBadge>
										</dd>
										{@render tagLine(f)}
									</div>
									{@render tagEditor(f)}
								{:else}
									<!-- Visitor: read-only resolved value, exactly like the old rows. -->
									<div id={`field-${f.canonical}`}>
										<dt class="inline text-muted">{f.label}:</dt>
										{#if f.display === 'url'}
											<!-- HOLODEX-137: the link leads with the provider icon + host,
											     folding provenance in — so no separate badge on url rows. -->
											<dd class="inline"><UrlValueList values={f.values} provider={winnerProvider(f)} /></dd>
										{:else}
											<dd class="inline text-ink"><ValueLinks values={f.values} label={f.label} href={(v) => valueHref(f, v)} /></dd>
											{#if winnerProvider(f)}
												<ProvenanceBadge provider={winnerProvider(f)} label={winnerProvider(f)} />
											{/if}
										{/if}
									</div>
								{/if}
								{#if !f.computed}{@render promotedEdit(f)}{/if}
							{/each}

							{#each mergeFields as f (f.canonical)}
								<!-- Merge-field curation (✕ suppress / + Add). Empty in the default
								     configuration since F58 retired `aliases`, which was the person's
								     only merge field — the loop stays because an operator can create
								     one by promoting a provider key with the chips renderer. No
								     nowrite toggle: persons have no writeback. -->
								<div class="sm:col-span-2" id={`field-${f.canonical}`}>
									<dt class="mb-1 text-muted">{f.label}:</dt>
									<dd class={isOwner && tagRows.field(f.canonical) ? 'flex flex-wrap items-center gap-2' : undefined}>
										<CurationFieldRow
											field={f}
											{isOwner}
											showWriteToggle={false}
											curate={(req) => api.curatePerson(id, req)}
											clearCuration={(req) => api.clearPersonCuration(id, req)}
											href={(v) => valueHref(f, v)}
											onchanged={reloadDetail}
										/>
										{@render tagPill(f)}
									</dd>
									{@render tagLine(f)}
								</div>
								{@render tagEditor(f)}
								{@render promotedEdit(f)}
							{/each}

							{#each extraLongFields as f (f.canonical)}
								<!-- A long_text field other than bio (e.g. an owner-promoted field) —
								     bio itself renders in the hero header instead (HOLODEX-303), but any
								     other long_text field still needs a row here or it vanishes from
								     the page entirely. -->
								<div class="sm:col-span-2" id={`field-${f.canonical}`}>
									{#if isOwner}
										<dt class="mb-1 text-muted">{f.label}:</dt>
										<dd>
											<SourceBadge
												field={f}
												baselineKey="record"
												decide={(s, mv) => decideField(f.canonical, s, mv)}
											/>
										</dd>
									{:else}
										<dt class="inline text-muted">{f.label}:</dt>
										<dd class="inline text-ink">{f.values.join(', ')}</dd>
										{#if winnerProvider(f)}
											<ProvenanceBadge provider={winnerProvider(f)} label={winnerProvider(f)} />
										{/if}
									{/if}
								</div>
								{@render promotedEdit(f)}
							{/each}

							<!-- F39 (ADR-056): display-only auto-registered non-canonical fields —
							     read-only rows under an "Additional details" divider (shared component). -->
							<AutoFieldRows
								fields={extraFields}
								{isOwner}
								entityType="person"
								entityNoun="people"
								{resolved}
								bind:confirming={attachConfirming}
								tags={tagRows}
								{valueHref}
								onchanged={reloadDetail}
							/>
						</dl>
						</div>
					{:else}
						<p class="mt-3 text-sm text-muted">No details yet.</p>
					{/if}

					{#if actionError}
						<p class="mt-3 text-sm text-warn">{actionError}</p>
					{/if}
					{#if enrichStatus.text}
						<p class="mt-3 text-sm text-muted" aria-live="polite">{enrichStatus.text}</p>
					{/if}
				</section>
			{/if}

			{#if isOwner}
				<CompletenessPanel {completeness} onchanged={reloadDetail} />
			{/if}

			<!-- Last before the videos (F99 D1): they run on in one long list. -->
			{#key id}
				<PeopleGrid
					title={`Similar to ${displayName}`}
					people={similar}
					{isOwner}
					busyKey={similarBusy}
					onRemove={removeSimilarTile}
					removeError={similarRemoveError}
					oneRow="similar people"
				>
					{#snippet add(hasPeople)}
						<AddPersonButton
							{hasPeople}
							cta="+ Add similar person"
							onclick={() => (similarOpen = true)}
							bind:button={similarAddButton}
						/>
					{/snippet}
				</PeopleGrid>
			{/key}
		{/snippet}
		{#snippet footer()}
			<FilmsRow films={filmsState.films} />
		{/snippet}
	</EntityVideos>
</AsyncState>

{#if isOwner && similarOpen}
	<SimilarPeoplePicker
		personId={id}
		personName={displayName}
		people={similar}
		busyKey={similarBusy}
		add={(p) => changeSimilar(api.addSimilarPerson, p)}
		remove={(p) => changeSimilar(api.removeSimilarPerson, p)}
		onclose={closeSimilar}
	/>
{/if}

{#if bioEditOpen && bioField}
	<SourceEditModal
		field={bioField}
		baselineKey="record"
		decide={(s, mv) => decideField(bioField.canonical, s, mv)}
		attachable={{ entityType: 'person', noun: 'people', onchanged: () => reloadDetail(false) }}
		onclose={() => (bioEditOpen = false)}
	/>
{/if}

{#if pickerProvider}
	<EnrichPicker
		entityType="person"
		entityName={person?.name ?? ''}
		provider={pickerProvider}
		resolve={(prov, q, retry) => api.enrichResolve(id, prov, q, retry)}
		apply={(prov, extId) => api.enrichApply(id, prov, extId)}
		dismiss={(prov) => api.enrichDismiss('person', id, prov)}
		onclose={() => (pickerProvider = '')}
		onapplied={onApplied}
	/>
{/if}

