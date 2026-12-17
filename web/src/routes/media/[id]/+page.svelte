<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { page } from '$app/state';
	import { PlayCounter } from '#lib/playCount.ts';
	import { afterNavigate, goto } from '$app/navigation';
	import { exitAfterRemoval } from '#lib/listState.ts';
	import { suggestTitleCase } from '#lib/titleCase.ts';
	import { api, ApiError, collisionMessage } from '#lib/api.ts';
	import { activity } from '#lib/activity.svelte.ts';
	import type { Completeness, DecisionSource, EnrichedField, EnrichSource, ExternalLink, ExtraMetadata, EntityRef, FilmAttachment, MappedField, MediaDetailResponse, Person, RefreshReport, RelatedResponse, ResolvedField, Studio, Tag, Video, VideoCollisionRef, VideoWritebackStatus } from '#lib/types.ts';
	import {
		formatBitrate,
		formatBytes,
		formatDuration,
		formatYear,
		monogram,
		personKey,
		providerFromWinningSource,
		resolutionBucket,
		toMessage,
		videoCount
	} from '#lib/format.ts';
	import { dismissable } from '#lib/actions/dismissable.ts';
	import { enrichedLine, runEnrichRefresh } from '#lib/enrichRefresh.ts';
	import { StatusLine } from '#lib/statusLine.svelte.ts';
	import { isReplaceField, matchesFile, outOfSyncCount } from '#lib/f36.ts';
	import { expandedField } from '#lib/expandedField.svelte.ts';
	import RelatedShelf from '#lib/components/video/RelatedShelf.svelte';
	import NextUpStrip from '#lib/components/video/NextUpStrip.svelte';
	import MontageStatus from '#lib/components/video/MontageStatus.svelte';
	import FileNameRow from '#lib/components/rename/FileNameRow.svelte';
	import ThumbnailFramePicker from '#lib/components/video/ThumbnailFramePicker.svelte';
	import TrimPicker from '#lib/components/video/TrimPicker.svelte';
	import type { TrimChoice } from '#lib/components/video/trimPicker.ts';
	import { thumbnailButtonLabel } from './thumbnailButton.ts';
	import PlaylistPicker from '#lib/components/video/PlaylistPicker.svelte';
	import { setPlayIntent, takePlayIntent } from '#lib/playlistContext.ts';
	import { neighbours, newSeed, nextPass, parseRunParam, runHref, sameSource, setMode, type Run } from '#lib/run.ts';
	import { fetchSourceIds, resolveRun, storeRun } from '#lib/runContext.ts';
	import type { Playlist } from '#lib/types.ts';
	import UrlValueList from '#lib/components/curation/UrlValueList.svelte';
	import AutoFieldRows from '#lib/components/curation/AutoFieldRows.svelte';
	import PromotedFieldEdit from '#lib/components/curation/PromotedFieldEdit.svelte';
	import ConfirmDialog from '#lib/components/shared/ConfirmDialog.svelte';
	import ExpandableText from '#lib/components/shared/ExpandableText.svelte';
	import EnrichPicker from '#lib/components/enrichment/EnrichPicker.svelte';
	import EnrichSourcesSummary from '#lib/components/enrichment/EnrichSourcesSummary.svelte';
	import SourceDataDisclosure from '#lib/components/enrichment/SourceDataDisclosure.svelte';
	import NoProviderHint from '#lib/components/enrichment/NoProviderHint.svelte';
	import ProvenanceBadge from '#lib/components/enrichment/ProvenanceBadge.svelte';
	import ProviderLinkBadge from '#lib/components/enrichment/ProviderLinkBadge.svelte';
	import WritebackFormDialog from '#lib/components/writeback/WritebackFormDialog.svelte';
	import { hotkey } from '#lib/actions/hotkey.svelte.ts';
	import CurationFieldRow from '#lib/components/curation/CurationFieldRow.svelte';
	import SourceBadge from '#lib/components/curation/SourceBadge.svelte';
	import SourceEditModal from '#lib/components/curation/SourceEditModal.svelte';
	import CompletenessPanel from '#lib/components/completeness/CompletenessPanel.svelte';
	import NameEditControl from '#lib/components/entity/NameEditControl.svelte';
	import CollisionOfferCard from '#lib/components/entity/CollisionOfferCard.svelte';
	import StudioPicker from '#lib/components/entity/StudioPicker.svelte';
	import StudioLinkCard from '#lib/components/entity/StudioLinkCard.svelte';
	import StudioLinkChip from '#lib/components/entity/StudioLinkChip.svelte';
	import PeopleGrid from '#lib/components/entity/PeopleGrid.svelte';
	import PosterTile from '#lib/components/entity/PosterTile.svelte';
	import { filmsPeopleLayout } from '#lib/filmsPeopleLayout.ts';
	import { sceneBadgeLabel } from '#lib/components/film/sceneNumber.ts';
	import { partBadgeLabel } from '#lib/components/video/partBadge.ts';
	import TagLinkChip from '#lib/components/entity/TagLinkChip.svelte';
	import TagAddInput from '#lib/components/entity/TagAddInput.svelte';
	import { sortTagsByStatus } from '#lib/tagInput.ts';
	import FilmAttachDialog from '#lib/components/film/FilmAttachDialog.svelte';
	import EditSceneNumberDialog from '#lib/components/film/EditSceneNumberDialog.svelte';
	import ExtractionQueueRow from '#lib/components/extraction/ExtractionQueueRow.svelte';
	import ExtractionPreviewDialog from '#lib/components/extraction/ExtractionPreviewDialog.svelte';
	import {
		buildPreviewItems,
		isEntityField,
		makeFieldLabel,
		sortRows,
		stagePick,
		unstagePick,
		type StagedPicks
	} from '#lib/extraction.ts';
	import type { ExtractionQueueRow as QueueRow, ExtractionResolveAction } from '#lib/types.ts';
	import { waitForWritebackJob, waitForVideoWriteback } from '#lib/writebackJob.ts';
	import {
		MAINTENANCE_IDLE,
		editionOutcomeCopy,
		heldVerb,
		skippedCopy,
		clockTime,
		failureCopy,
		fileName,
		pillLabel,
		refusalCopy,
		shortDate,
		type MaintenanceOp,
		type MaintenancePreflight,
		type MaintenanceState
	} from '#lib/maintenance.ts';

	let video = $state<Video | null>(null);
	// Bumped on every applied detail, so a child that derives from the video server-side (the
	// File name row's rename plan) reloads after each edit.
	let detailVersion = $state(0);
	let extra = $state<ExtraMetadata[]>([]);
	let fields = $state<MappedField[]>([]);
	let resolved = $state<ResolvedField[]>([]);
	let enriched = $state<EnrichedField[]>([]);
	// Studio entities linked to this video (F38): the resolved studio value links to its
	// /studios/{id} page; the link always matches the displayed value (RD1).
	let studios = $state<Studio[]>([]);
	// Provider-link badge (HOLODEX-394, ADR-098 D4): 0 or 1 pill from the resolver's
	// winning external_provider_id, mounted on the header meta row (handoff DD5).
	let externalLinks = $state<ExternalLink[]>([]);
	// Films this video is attached to (F56, design handoff §3a) — read-only badge (scene
	// number or "Full film") + owner-only detach; asserted links, so no relink/prune ever
	// touches these regardless of films_enabled state (ADR-085).
	let films = $state<FilmAttachment[]>([]);
	// Playlists this video is in (F69 P0-7), visibility-filtered by the server; the
	// picker is per-video transient UI and closes on navigation like the tag form.
	let playlists = $state<Playlist[]>([]);
	let pickerOpen = $state(false);
	let completeness = $state<Completeness | null>(null); // F55.13, owner-gated
	let related = $state<RelatedResponse | null>(null);
	let loading = $state(true);
	let error = $state('');
	let playFailed = $state(false);
	let regenerating = $state(false);
	// Thumbnail frame picker (F84): open, and the player position it opens at.
	let framePickerAt = $state<number | null>(null);
	let savingFrame = $state(false);
	let thumbVersion = $state(0); // cache-bust the preview after a regenerate
	// Poster upload (F52, HOLODEX-252): a new highest-precedence tier on the same
	// thumbnail pipeline regenerate/thumbVersion already drive.
	let posterUploading = $state(false);
	let posterError = $state('');
	let posterInput = $state<HTMLInputElement | null>(null);

	// Owner-only delete (F24, ADR-037). confirmMode drives which confirm dialog shows.
	let confirmMode = $state<'soft' | 'purge' | null>(null);
	let deleteBusy = $state(false);
	let deleteError = $state('');
	// Manage split button (HOLODEX-362): the chevron's menu, holding the purge path so it is
	// never adjacent to the soft-delete it used to sit beside. Local $state rather than
	// PopoverMenu — that class is keyed by row id and carries an inline value/busy/error form
	// slot, neither of which a single instance with no form has any use for.
	let deleteMenuOpen = $state(false);
	let deleteMenuTrigger = $state<HTMLButtonElement | null>(null);
	let deleteMenuFirstItem = $state<HTMLButtonElement | null>(null);
	// Whether this page was reached via in-app navigation vs. a fresh/direct load — decides
	// whether Delete can pop browser history back to the referring list (HOLODEX-41).
	let cameFromInApp = $state(false);
	afterNavigate(({ type }) => {
		cameFromInApp = type !== 'enter';
		expandedField.reset(); // no per-entity scope of its own (F56.9) — clear on nav between videos
	});

	// SvelteKit does not run afterNavigate for a same-page hash change (/media/8 →
	// /media/8#field-part — the header's "+ Set part" link), and that navigation
	// re-fetches nothing, so the deep-link landing keys on the hash itself. It also
	// fires once on entry when `loading` flips, where the load effect's own call has
	// already done the work — expand + scrollIntoView are idempotent.
	$effect(() => {
		const hash = page.url.hash;
		if (!hash || loading) return;
		// untrack: the landing's own reads (hasPageAnchor → overviewField) must not become
		// dependencies, or a reloadDetail() after Confirm would re-expand the badge just closed.
		untrack(() => void expandDeepLinkedField());
	});

	// Film enrichment (F26). sources loaded once; picker drives resolve→apply.
	// pickerProvider holds the provider whose EnrichPicker is open ('' = closed);
	// enrichBusy holds the provider name currently being cleared or refreshed
	// (HOLODEX-119, F47 RD7).
	let sources = $state<EnrichSource[]>([]);
	// Set once /enrich/sources answers, so an empty list means "none configured" rather
	// than "not loaded yet" or "the fetch failed" (HOLODEX-88).
	let sourcesLoaded = $state(false);
	let pickerProvider = $state('');
	// pickerRematch: the open picker is a ⋯ "Re-match…" — RD1 auto-apply is off so the
	// owner always sees the list (HOLODEX-418); false for a first match / Refresh-all.
	let pickerRematch = $state(false);
	function openPicker(p: string, opts?: { rematch: boolean }) {
		pickerRematch = !!opts?.rematch; // before pickerProvider: the picker mounts on it
		pickerProvider = p;
	}
	let enrichBusy = $state('');
	let enrichError = $state('');
	// The enrich success line (HOLODEX-86) — beside enrichError, cleared after 4 s.
	const enrichStatus = new StatusLine();
	// enrichQueries holds the server-rendered per-provider search query (F54,
	// ADR-080 D5) — seeds EnrichPicker's search box in place of the raw title.
	let enrichQueries = $state<Record<string, string>>({});

	// Metadata writeback (F28, ADR-041; ADR-091/HOLODEX-323 fire-and-forget revision).
	// writebackOpen drives the confirm dialog. writebackStatus is the page-level
	// pending/failed signal near Metadata — sourced from the server (writeback_queue
	// by video_id, spec R2.1) rather than a job id this component holds, so it
	// survives reload, another tab, and a restart. The poll effect below shares
	// pageGeneration (declared further down) with the extraction feature's own
	// poll/wait — a poll started for one video must never resolve into a different
	// one's badge after in-place /media/A -> /media/B navigation, and that
	// invalidation moment is identical for every async feature on this page.
	let writebackOpen = $state(false);
	let writebackStatus = $state<VideoWritebackStatus>({ pending: false, failed: false });
	// retrying/dismissing are mutually exclusive by construction (each guards against
	// re-entry and both disable the same two buttons), so one variable suffices.
	let writebackAction = $state<'retry' | 'dismiss' | null>(null);
	let writebackActionError = $state('');

	// Video file maintenance (F77, docs/design/video-file-maintenance-handoff.md). The lane's
	// state comes from the payload's owner-only `maintenance` block. One dialog at a time:
	// the flip confirm (which loads its preflight on open), Keep change, or Restore.
	let maintenance = $state<MaintenanceState>(MAINTENANCE_IDLE);
	let maintDialog = $state<'flip' | 'keep' | 'restore' | null>(null);
	let preflight = $state<MaintenancePreflight | null>(null);
	let preflightError = $state('');
	let maintBusy = $state(false);
	let maintError = $state('');
	let maintAction = $state<'retry' | 'dismiss' | null>(null);
	let maintActionError = $state('');
	// The video the trim dialog was opened on. Navigating away leaves it behind, so a dialog can never
	// queue one video's frames against another.
	let trimVideoId = $state<number | null>(null);
	let trimDismissing = $state(false);
	// The stream URL's version (file_mtime). Pinned per video and advanced only when a
	// maintenance job settles: a tag write also changes the mtime, and re-versioning the
	// <video> src on every reload would restart playback mid-watch.
	let streamVersion = $state<string | undefined>(undefined);
	let streamVersionFor = -1;
	// Each flip-dialog open gets a token, so a slow preflight from an earlier open can't
	// overwrite a newer answer.
	let preflightToken = 0;

	// Per-item metadata refresh (F31, ADR-047). refreshing drives the spinner/disable;
	// refreshStatus is the inline aria-live outcome line (no toast system).
	let refreshing = $state(false);
	let refreshStatus = $state<{ tone: 'muted' | 'warn'; text: string } | null>(null);

	// HOLODEX-370: the provider whose values Clear / "None of these match" just dropped
	// from the DB but which the file still carries (written_back on the response). Clear
	// and Dismiss never touch the file, so re-extract keeps showing those values until
	// the owner reverts the write batch from Status → Recent jobs → Log.
	let writtenBackProvider = $state('');

	// Video↔tag attach/detach (F50, ADR-075 P0-8) — the owner-only add/remove chips.
	// tagAddOpen reveals the add-tag input (a UI-only toggle, not a mutation).
	// tagJustAdded remembers the tag the last successful add resolved to, so "Use
	// existing" (below) knows which link to drop when swapping onto the near-miss.
	let tagAddOpen = $state(false);
	let tagAddValue = $state('');
	let tagInput = $state<TagAddInput | null>(null);
	let tagAddButton = $state<HTMLButtonElement | null>(null);
	let tagBusy = $state(false);
	let tagError = $state('');
	let tagNearMiss = $state<EntityRef | null>(null);
	let tagJustAdded = $state<EntityRef | null>(null);

	// Title composite-key collision verdict (HOLODEX-270). pendingTitleValue remembers the
	// value that collided so "Save anyway" can resubmit it with override — NameEditControl
	// clears its own input state as soon as the conflict comes back, so the page must hold it.
	let pendingTitleValue = $state('');
	let titleCollisionBusy = $state(false);
	let titleCollisionError = $state('');

	// Studio composite-key collision verdict (HOLODEX-271, reusing HOLODEX-270's mechanism).
	// Unlike Title, a Studio pick isn't manual-only, so the pending source is remembered too
	// (not just the value) so "Save anyway" resubmits the exact same decision with override.
	let pendingStudioSource = $state<DecisionSource | null>(null);
	let pendingStudioValue = $state<string | undefined>(undefined);
	// The pending pick was a clear (ADR-120): "Save anyway" resubmits it as clear, never manual:''.
	let pendingStudioClear = $state(false);
	let studioCollisionBusy = $state(false);
	let studioCollisionError = $state('');

	// People composite-key collision verdict (HOLODEX-272, reusing HOLODEX-270/271's
	// mechanism). Attach/detach both flow through the curation model (F30/ADR-048;
	// actors/director are multi/merge fields the field-decision model structurally
	// rejects, worklog HOLODEX-272) rather than SetDecision, so the pending value is a
	// curation field+value+action triple. Shared by both call sites — the grid's own
	// remove control and PersonPicker's search/attached-list — since a detach from
	// either produces the identical curation call.
	let pendingPersonField = $state<'actors' | 'director' | null>(null);
	let pendingPersonValue = $state('');
	let pendingPersonAction = $state<'add' | 'suppress'>('add');
	let personConflict = $state<VideoCollisionRef | null>(null);
	let personCollisionBusy = $state(false);
	let personCollisionError = $state('');
	let personBusyKey = $state<string | null>(null);
	let personRemoveError = $state('');

	// Films (F56): detach busy-keyed by film_id (the other half of the film_videos PK
	// alongside this video's id), same shape as personBusyKey.
	let filmBusyKey = $state<number | null>(null);
	let filmRemoveError = $state('');
	let filmAttachOpen = $state(false);

	const id = $derived(Number(page.params.id));
	const isOwner = $derived(activity.effectiveOwner); // owner AND Owner view on (F29)
	// The owner reads tag chips pending-writeback-first (HOLODEX-519 D4); visitors see no
	// status glyph, so a status order would look random to them — name order stays.
	const tagChips = $derived(isOwner ? sortTagsByStatus(video?.tags ?? []) : (video?.tags ?? []));
	const tagIds = $derived(new Set((video?.tags ?? []).map((t) => t.id)));
	// Prefer the resolved title (may come from an enrichment provider) over the
	// filename-derived video.title. Falls back gracefully when no mapping is configured.
	const displayTitle = $derived(
		resolved.find((f) => f.canonical === 'title')?.values[0] ?? video?.title ?? ''
	);
	// F92: the owner's Title Case suggestion, for a one-case title with no manual title
	// decision — saving a title by hand is the owner's answer, so it never nags after (RD4).
	let titleControl = $state<{ open: (start?: string) => void } | null>(null);
	let titleEditing = $state(false);
	const titleSuggestion = $derived(
		isOwner && resolved.find((f) => f.canonical === 'title')?.decision?.source !== 'manual'
			? suggestTitleCase(displayTitle)
			: null
	);
	// F39 (ADR-056): split the curatable canonical/mapped fields from the display-only
	// auto-registered non-canonical fields, which render read-only after them.
	// Canonical fields the Metadata list must NOT render, because the page already
	// surfaces each one somewhere richer. Kept as one list rather than a condition per
	// render site so "every field is shown exactly once" stays auditable in one place:
	//   studio      → StudioLinkCard/StudioPicker under the header (F52)
	//   title       → edited in place on the header <h1> (HOLODEX-269)
	//   overview    → the rail's first block, above Tags (see overviewField)
	//   poster_url  → the player's own poster + upload/remove/regenerate controls
	//   genres      → materialized into real Tag rows, curated in the Tags section
	//   actors      → the People grid (video_people), attach/detach per person
	const METADATA_ELSEWHERE = ['studio', 'title', 'overview', 'poster_url', 'genres', 'actors'];
	const canonicalResolved = $derived(
		resolved.filter((f) => !f.auto_registered && !METADATA_ELSEWHERE.includes(f.canonical))
	);
	const studioField = $derived(resolved.find((f) => f.canonical === 'studio'));
	// Edition (F60 RD6) reads next to the title when present — a pill in the header, visitors
	// included, the same pill the film page's Full film rows carry. The Metadata row stays the
	// full curation mount (SourceBadge, deep-link landing); the header offers "+ Set edition"
	// when empty (HOLODEX-491) and, for the owner, edit-in-place and a × once set (HOLODEX-659).
	const editionValue = $derived(resolved.find((f) => f.canonical === 'edition')?.values[0]?.trim() ?? '');
	// Part (HOLODEX-389 RD9) is the same pill, after edition: "which cut", then "which slice",
	// with the same owner controls (media-parts.md RD8a).
	const partValue = $derived(resolved.find((f) => f.canonical === 'part')?.values[0]?.trim() ?? '');
	// Inline "+ Set edition" / "+ Set part" editor in the header pill slot (part: RD8
	// found-in-build, human QA 4.3; edition joined it in HOLODEX-491). Enter commits a manual
	// decision through decideField — the same call the Metadata row's Custom chip makes — so
	// the pill and the chip row agree; Escape/blur cancels. One slot open at a time.
	type HeaderSlot = 'edition' | 'part';
	// Only offered on a field this instance registers as curatable — the completeness facets
	// name them, the same source deepLinkedMissing trusts. Edition is mapping-dependent: on an
	// instance without it, the decision PUT 404s ("unknown field").
	const slotSettable = (field: HeaderSlot) =>
		!!completeness?.facets.some((f) => f.canonical === field && f.curatable);
	let slotEditing = $state<HeaderSlot | null>(null);
	let slotDraft = $state('');
	// The value the input opened on: '' for "+ Set", the current value when the owner clicked a
	// set pill to edit it (HOLODEX-659).
	let slotOriginal = $state('');
	let slotBusy = $state(false);
	let slotError = $state('');
	// The slot the error belongs to — a failed × leaves the pill (not the input) showing it.
	let slotErrorField = $state<HeaderSlot | null>(null);
	function startSlot(field: HeaderSlot, current = '') {
		slotDraft = current;
		slotOriginal = current;
		slotError = '';
		slotErrorField = null;
		slotEditing = field;
	}
	function cancelSlot() {
		slotEditing = null;
		slotError = '';
		slotErrorField = null;
	}
	// An input opened from a set pill hands keyboard focus back to that pill's label when the
	// keyboard closes it (Enter, Escape), rather than dropping it to <body>. Never on blur: the
	// owner clicked somewhere else, and focus belongs there.
	async function refocusPill(field: HeaderSlot) {
		if (!slotOriginal) return;
		await tick();
		document.querySelector<HTMLElement>(`[data-slot-edit="${field}"]`)?.focus();
	}
	async function commitSlot() {
		const field = slotEditing;
		const v = slotDraft.trim();
		if (!field) return;
		// Emptying a set value removes it, the same as its ×; an empty "+ Set" or an unchanged
		// value saves nothing.
		if (!v && slotOriginal) {
			await clearSlot(field);
			return;
		}
		if (!v || v === slotOriginal) {
			cancelSlot();
			void refocusPill(field);
			return;
		}
		slotBusy = true;
		try {
			await decideField(field, 'manual', v);
			slotEditing = null;
			void refocusPill(field);
		} catch (e) {
			slotError = toMessage(e); // stays open for a retry
			slotErrorField = field;
		} finally {
			slotBusy = false;
		}
	}
	// The pill's × (HOLODEX-659, media-parts.md RD8a): an explicit clear, like the studio chip's
	// (ADR-120). Neither field is on the composite key, so no collision can come back. On success
	// the slot shows "+ Set …" and focus lands on it; on failure the pill stays with the error.
	let slotClearing = $state<HeaderSlot | null>(null);
	async function clearSlot(field: HeaderSlot) {
		slotClearing = field;
		slotBusy = true;
		slotError = '';
		slotErrorField = null;
		try {
			await api.setFieldDecision(id, field, { source: 'manual', clear: true });
			slotEditing = null;
			await reloadDetail();
			await tick();
			document.querySelector<HTMLElement>(`[data-slot-set="${field}"]`)?.focus();
		} catch (e) {
			slotError = toMessage(e);
			slotErrorField = field;
		} finally {
			slotBusy = false;
			slotClearing = null;
		}
	}
	function onSlotKey(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			e.preventDefault();
			void commitSlot();
		} else if (e.key === 'Escape') {
			e.preventDefault();
			const field = slotEditing;
			cancelSlot();
			if (field) void refocusPill(field);
		}
	}
	const overviewField = $derived(resolved.find((f) => f.canonical === 'overview'));
	// Overview edit modal (HOLODEX-365, the Person-bio pattern from HOLODEX-303) — owner-only
	// pencil in the section heading opens this; SourceEditModal owns its own staged-selection/
	// Confirm state, this just tracks open/closed.
	let overviewEditOpen = $state(false);
	const extraFields = $derived(resolved.filter((f) => f.auto_registered && f.values.length > 0));
	// Metadata fold (media-detail-entity-ux): the field list collapses the same way the
	// Completeness panel does. Collapsed is the resting state, and — as there the score
	// stays visible — the field count is the summary that keeps the fold honest.
	let metadataExpanded = $state(false);
	// Visitors get the resolved values, not the machinery (HOLODEX-363, routes/CLAUDE.md).
	// A field with no value is retained for the owner so its pin stays changeable
	// (internal/resolver/resolver.go) but is nothing to a visitor, so it is dropped from
	// their list rather than rendered as an empty label. Owners see canonicalResolved whole.
	const visibleResolved = $derived(
		isOwner ? canonicalResolved : canonicalResolved.filter((f) => f.values.some((v) => v?.trim()))
	);
	// Owner rows with nothing to decide (matchesFile) fold into one summary line naming them
	// (HOLODEX-220 Part B). A visitor has no decisions to make, so their list stays whole.
	const matchingResolved = $derived(isOwner ? visibleResolved.filter(matchesFile) : []);
	const listedResolved = $derived(visibleResolved.filter((f) => !matchingResolved.includes(f)));
	let showMatching = $state(false);
	// The file-only `fields` list is a fallback for NO resolver output, not for "the resolved
	// list came up empty": a visitor whose every resolved field is either shown elsewhere or
	// valueless must not drop into it, or the raw file tags for overview/actors/studio
	// reappear as a second copy of blocks the page already renders.
	const metadataFieldCount = $derived(
		visibleResolved.length + extraFields.length || (resolved.length ? 0 : fields.length)
	);
	// The fold is owner noise control: collapsed at rest because the controls above it are
	// what an owner comes to the section for. A visitor has no controls — the values ARE the
	// section — so their list is always open and the chevron does not render.
	const metadataListOpen = $derived(isOwner ? metadataExpanded : true);
	// Canonicals whose `#field-<canonical>` anchor is rendered elsewhere on an owner's page,
	// so the hidden completeness fallback below must not emit a second element with the same
	// id. studio/title/genres/actors are unconditional for an owner (their containers gate on
	// `isOwner || …`). overview is not: its header block keys off `overviewField`, and a field
	// existing is NOT the same as it having a value — a decided-or-film-candidate field with
	// zero values is deliberately retained so its pin stays changeable
	// (internal/resolver/resolver.go), and that field reports tier `missing`. So it is tested,
	// not listed.
	// A `#field-<canonical>` deep link to a field the resolver dropped for having no value and
	// no decision (F60 RD11 — the film page's "+ Set edition"; the completeness queue's
	// "missing" rows link the same way) still needs somewhere for the owner to land. The
	// completeness facets already name every such field, so the row renders empty and
	// curatable from that: SourceBadge over an empty baseline plus the Custom chip. Confirming
	// a value creates the standing decision, after which the resolver keeps the field itself.
	const deepLinkedMissing = $derived.by((): ResolvedField | null => {
		if (!isOwner || !completeness) return null;
		const m = /^#field-([\w-]+)$/.exec(page.url.hash);
		if (!m) return null;
		const facet = completeness.facets.find(
			(f) => f.canonical === m[1] && f.tier === 'missing' && f.curatable
		);
		if (!facet || canonicalResolved.some((f) => f.canonical === facet.canonical)) return null;
		return {
			canonical: facet.canonical,
			label: facet.label,
			values: [],
			candidates: [{ source: 'file', value: '' }],
			decision: { source: 'file', standing: false }
		};
	});

	function hasPageAnchor(canonical: string): boolean {
		// Must mirror the Overview section's own gate exactly (it is owner-only here, so the
		// isOwner term is implied): the section renders for a replace field regardless of
		// value, or for any field with a value. Diverging leaves a #field-overview deep link
		// with no target in the gap between the two.
		if (canonical === 'overview')
			return !!overviewField && (isReplaceField(overviewField) || !!overviewField.values[0]?.trim());
		return canonical === 'studio' || canonical === 'title' || canonical === 'genres' || canonical === 'actors';
	}
	// Films + People (HOLODEX-328, docs/design/media-detail-films-people-handoff.md §2).
	// The four-state rule lives in #lib/filmsPeopleLayout so its matrix can be unit-tested
	// — the old filmsVisible/peopleVisible booleans conflated "has content" with "shows
	// the owner's empty CTA", which are now different layout positions.
	const layout = $derived(
		filmsPeopleLayout({
			filmsEnabled: !!activity.caps?.films_enabled,
			isOwner,
			filmCount: films.length,
			peopleCount: video?.people?.length ?? 0
		})
	);
	// HOLODEX-119: every video-capable provider gets its own match/enrich/clear
	// affordance (the backend is already per-provider — entity_enrichment keyed by
	// provider). Was collapsed to the first capable provider, so a second matched
	// provider could never be enriched or cleared from the UI.
	const videoProviders = $derived(
		sources.filter((s) => s.entity_types.includes('video')).map((s) => s.name)
	);
	// Stored enrichment grouped by provider — drives the per-provider Clear button
	// (has(p)) and the per-provider raw disclosures at the foot of the page.
	const enrichedByProvider = $derived.by(() => {
		const m = new Map<string, EnrichedField[]>();
		for (const f of enriched) {
			const arr = m.get(f.provider);
			if (arr) arr.push(f);
			else m.set(f.provider, [f]);
		}
		return m;
	});
	// F36: "Write decisions to file" is available whenever the owner has resolved fields — a
	// decided file value is just as writable as an adopted provider value (RD5/P0-4). The count
	// of out-of-sync fields rides alongside it (RD2).
	const canWriteback = $derived(isOwner && resolved.length > 0);
	const outOfSyncN = $derived(outOfSyncCount(resolved));

	// Filename extraction on this video (F48.5a/F48.6i, ADR-090 layer 1 at entity
	// scope). The trigger alone would look inert — extraction auto-apply defaults
	// off, so nearly every candidate lands as logged_only/queued and its whole
	// outcome would otherwise be on /owner/extraction. The panel below is what makes
	// the button honest.
	//
	// Deliberately NOT fetched on mount: an always-on panel for any video with
	// pending rows is the deferred option D (see the handoff's Non-goals), so the
	// panel appears only once the owner runs extraction here.
	let extracting = $state(false);
	let extractRows = $state<QueueRow[]>([]);
	// null until a run completes here; `.matched` then distinguishes "no pattern
	// matched" from "matched, nothing to review" (F48.6l). One nullable beats two
	// booleans, whose fourth state (not run, but matched) is unrepresentable anyway.
	let extractRun = $state<{ matched: boolean } | null>(null);
	let extractError = $state('');
	let extractLabels = $state<Record<string, string>>({});
	let extractStaged = $state<StagedPicks>({});
	let extractPreviewOpen = $state(false);
	let extractApplying = $state(false); // waiting on the queued write + its re-extract
	// Bumped by resetExtraction on every video change, and on unmount. Shared by every
	// feature on this page that runs an async poll or wait (extraction below, writeback
	// above) — each captures it and bails if it no longer matches, so work started on
	// one video never writes state back onto another (the component is reused across
	// /media/A -> /media/B, so unmount alone is not the boundary that matters). One
	// counter for the whole page rather than one per feature, since every feature needs
	// to invalidate at exactly the same two moments (video change, unmount).
	let pageGeneration = 0;
	let unmounted = false;
	$effect(() => () => {
		unmounted = true;
		pageGeneration += 1;
	});

	// Labels, ordering, staging and preview-item construction all come from
	// #lib/extraction — the same module the owner tab uses, so the two surfaces
	// cannot drift (ADR-090 D2).
	const extractLabel = $derived(makeFieldLabel(extractLabels));
	const extractSorted = $derived(sortRows(extractRows));
	// Counted off the preview items, not the raw staged map: a pick whose row has left
	// the queue (resolved or dismissed elsewhere, then Re-extract) is dropped by
	// buildPreviewItems, and a commit bar promising more writes than the dialog performs
	// is a lie about what the button will do.
	// Indexed once per rows change, not per staged click.
	const extractRowsById = $derived(new Map(extractRows.map((r) => [r.id, r])));
	const extractPreviewItems = $derived(buildPreviewItems(extractStaged, extractRowsById, extractLabel));
	const extractStagedCount = $derived(extractPreviewItems.length);
	// Rows are only ever assigned by a run, so a run having happened is the whole
	// condition — `extractRows.length > 0` would be an unreachable second disjunct.
	const extractPanelVisible = $derived(isOwner && extractRun !== null);

	const graceDays = $derived(
		activity.caps?.delete_grace_period_seconds
			? Math.round(activity.caps.delete_grace_period_seconds / 86400)
			: 0
	);

	function openConfirm(mode: 'soft' | 'purge') {
		deleteError = '';
		confirmMode = mode;
		// Bypasses closeDeleteMenu deliberately: that one restores focus to the chevron, and
		// ConfirmDialog is about to claim focus for its Cancel button. Unifying the two would
		// put them in a focus fight over the same tick.
		deleteMenuOpen = false;
	}

	async function openDeleteMenu() {
		deleteMenuOpen = true;
		await tick();
		deleteMenuFirstItem?.focus();
	}

	// viaEscape distinguishes keyboard dismissal (focus returns to the trigger, so the tab
	// position survives) from an outside click (the pointer has already moved on; yanking
	// focus back would scroll the page to a control the owner just navigated away from).
	function closeDeleteMenu(viaEscape = true) {
		if (!deleteMenuOpen) return;
		deleteMenuOpen = false;
		if (viaEscape) deleteMenuTrigger?.focus();
	}

	async function confirmDelete() {
		if (!video || deleteBusy) return;
		deleteBusy = true;
		deleteError = '';
		const gen = pageGeneration;
		try {
			await api.deleteMedia(video.id, { purge: confirmMode === 'purge' });
			// A run can advance while the request is in flight; the load effect has already
			// closed the dialog, so leave the item now on screen alone.
			if (gen !== pageGeneration) return;
			// The item is gone — return to wherever it was opened from (a filtered list, a
			// person's filmography, a studio page) rather than always resetting to the
			// unfiltered browse root (HOLODEX-41). Falls back to '/' when there's no in-app
			// history to pop (direct link / new tab). ADR-114 D4's shared exit.
			exitAfterRemoval(cameFromInApp, '/');
		} catch (e) {
			if (gen !== pageGeneration) return;
			deleteError = toMessage(e);
			deleteBusy = false; // keep the dialog open so the message is visible
		}
	}

	async function regenerateThumbnail() {
		if (!video) return;
		regenerating = true;
		try {
			const status = await api.regenerateThumbnail(video.id);
			if (status === 200) {
				thumbVersion += 1; // embedded art extracted synchronously; bust now
			} else {
				setTimeout(() => (thumbVersion += 1), 4000); // queued; give the worker a moment
			}
		} catch (e) {
			// Generation may be disabled (503) or the request may fail; non-fatal.
			console.warn('thumbnail regenerate failed', e);
		} finally {
			regenerating = false;
		}
	}

	// Pick a frame opens the frame picker (F84) at the player's position, with the player
	// paused so nothing on the page sounds while the owner scrubs. The picked frame is stored
	// in its own slot and decided as the poster (`local:frame`, F85), so the page shows it at
	// once; "Reset to automatic" is the old one-click regenerate.
	function openFramePicker() {
		videoEl?.pause();
		framePickerAt = videoEl?.currentTime ?? 0;
	}
	async function useFrame(file: File, at: number) {
		if (!video) return;
		savingFrame = true;
		try {
			await api.saveVideoPosterFrame(video.id, file, at);
		} finally {
			savingFrame = false;
		}
		framePickerAt = null;
		thumbVersion += 1;
		// The picker is gone by now, so a failed refetch reports where a poster upload's does.
		try {
			await reloadDetail();
		} catch (e) {
			posterError = toMessage(e);
		}
	}
	function resetToAutomatic() {
		framePickerAt = null;
		void regenerateThumbnail();
	}

	// Poster upload (F52, HOLODEX-252): a new highest-precedence tier on the same
	// thumbnail pipeline regenerateThumbnail already drives, so it shares its
	// cache-bust mechanism (thumbVersion).
	function triggerPosterUpload() {
		posterInput?.click();
	}
	async function runPosterAction(action: () => Promise<unknown>) {
		if (!video || posterUploading) return;
		posterUploading = true;
		posterError = '';
		try {
			await action();
			thumbVersion += 1;
			await reloadDetail();
		} catch (err) {
			posterError = toMessage(err);
		} finally {
			posterUploading = false;
		}
	}
	function onPosterFileChosen(e: Event) {
		const file = (e.target as HTMLInputElement).files?.[0];
		(e.target as HTMLInputElement).value = ''; // allow re-choosing the same file
		if (!file) return;
		const vid = video;
		if (!vid) return;
		runPosterAction(() => api.uploadVideoPoster(vid.id, file));
	}
	function removePoster() {
		const vid = video;
		if (!vid) return;
		runPosterAction(() => api.deleteVideoPoster(vid.id));
	}

	// Apply a freshly-fetched media detail to the page state (shared by the initial
	// load, post-enrich, and post-refresh refetches).
	function applyMediaDetail(res: MediaDetailResponse) {
		detailVersion++;
		video = res.video;
		extra = res.metadata ?? [];
		fields = res.fields ?? [];
		resolved = res.resolved ?? [];
		enriched = res.enriched ?? [];
		studios = res.studios ?? [];
		films = res.films ?? [];
		playlists = res.playlists ?? [];
		enrichQueries = res.enrich_queries ?? {};
		completeness = res.completeness ?? null;
		writebackStatus = res.writeback_status ?? { pending: false, failed: false };
		maintenance = res.maintenance ?? MAINTENANCE_IDLE;
		if (streamVersionFor !== res.video.id) {
			streamVersionFor = res.video.id;
			streamVersion = res.video.file_mtime;
		}
		externalLinks = res.external_links ?? [];
	}

	// Poll while a write is pending (ADR-091, HOLODEX-323, spec R2.5): reacts to
	// writebackStatus.pending going true — set by applyMediaDetail on initial load (a
	// page opened mid-write) or after the dialog's onenqueued reload (a write just
	// submitted) — and keeps checking until it clears, so the badge and the per-field
	// "file differs" pills clear without a manual refresh. Reuses
	// waitForVideoWriteback's backoff loop rather than a bespoke interval; extracts
	// just writeback_status from each tick's getMedia response rather than calling
	// applyMediaDetail on every poll (which would repeatedly reassign resolved/video
	// mid-poll), applying the full detail only once, on settlement.
	//
	// pollingGeneration guards against a real re-entrancy bug: applyMediaDetail
	// reassigns writebackStatus to a NEW object on every reloadDetail() call, and this
	// page has ~20 unrelated call sites for reloadDetail() (decisions, tags, enrich,
	// poster upload, completeness, ...). Since this $effect depends on writebackStatus
	// by reference, any one of those unrelated reloads re-runs the effect while a write
	// is still pending — without this guard, each re-run would start a brand-new,
	// fully independent poll loop with nothing to cancel the ones already in flight.
	//
	// Keyed by pageGeneration rather than a bare boolean: a cancelled loop only
	// notices at its next tick (up to 5 s at the backoff ceiling, the steady state
	// of a long write), and this route component is reused across /media/[id]
	// changes. A boolean still set by the previous video's winding-down loop would
	// make the next video's effect return without polling, and nothing re-runs it.
	let pollingGeneration: number | null = null;
	$effect(() => {
		if (!writebackStatus.pending || pollingGeneration === pageGeneration) return;
		const gen = pageGeneration;
		pollingGeneration = gen;
		const videoId = id;
		waitForVideoWriteback(
			async () => (await api.getMedia(videoId)).writeback_status ?? { pending: false, failed: false },
			{
				cancelled: () => unmounted || gen !== pageGeneration,
				// No cap. The helper's default JOB_POLL_TIMEOUT_MS is sized for a dialog
				// that refetches on timeout, but this page has nothing to hand off to: a
				// multi-GB MKV goes through copy + ffmpeg remux and outruns 120 s, and
				// giving up left the badge on "writing to file" and the poster stale
				// until a manual refresh (HOLODEX-419). Unmount/navigation still cancels
				// above, and the backoff caps the cost at one request per 5 s.
				timeoutMs: Infinity
			}
		).then((settled) => {
			// The helper never rejects (an HTTP-status refusal settles as not-pending,
			// HOLODEX-420), so this is the one place the guard clears — a .catch here
			// would be guarding a path that does not exist.
			if (pollingGeneration === gen) pollingGeneration = null;
			if (unmounted || gen !== pageGeneration || settled.pending) return;
			// Apply the settled state now rather than waiting on the reload: if the
			// reload fails (reloadDetail swallows its error and the 404 that stopped
			// the poll will fail it too), the badge would otherwise keep saying
			// "writing to file" on the stale pending object.
			writebackStatus = settled;
			// The job landed or failed — re-resolve the full detail so in_sync
			// recomputes against the post-write baseline (ADR-073 D1) and the
			// out-of-sync pills clear alongside the badge.
			void reloadDetail();
		});
	});

	// Shared by retryWriteback/dismissWriteback below — both are guard/set-action/
	// clear-error/call/reload/catch/finally with only the action name and the API call
	// differing. optimisticStatus applies the known outcome to writebackStatus BEFORE
	// reloadDetail() runs: reloadDetail() swallows its own fetch errors by design
	// ("non-fatal, caller's optimistic state stands" — see its own comment), so without
	// this, a successful retry/dismiss whose follow-up reload hits a transient network
	// blip would leave the stale failed badge and buttons rendering as if the action
	// never happened, even though the server-side state already changed.
	// Poll while a maintenance job is queued or running (F77): the same backoff loop and
	// generation guard as the writeback poll above, for the same reasons. A re-encode can
	// run for an hour, so no cap; on settlement the full detail reloads, which brings the new
	// file_mtime (the player's stream URL changes with it), the held block and the thumbnail.
	let maintPollingGeneration: number | null = null;
	$effect(() => {
		if (!maintenance.pending || maintPollingGeneration === pageGeneration) return;
		const gen = pageGeneration;
		maintPollingGeneration = gen;
		const videoId = id;
		waitForVideoWriteback(async () => (await api.getMedia(videoId)).maintenance ?? MAINTENANCE_IDLE, {
			cancelled: () => unmounted || gen !== pageGeneration,
			timeoutMs: Infinity
		}).then(() => {
			if (maintPollingGeneration === gen) maintPollingGeneration = null;
			if (unmounted || gen !== pageGeneration) return;
			// The file changed in place: reload, then move the player onto the new bytes.
			void reloadDetail().then(() => {
				if (gen === pageGeneration) streamVersion = video?.file_mtime;
			});
		});
	});

	// Opening the flip dialog runs the preflight; the dialog shows "Checking…" with no confirm
	// button until it answers, then either the confirm or the refusal (handoff §4).
	function openFlip() {
		maintDialog = 'flip';
		preflight = null;
		preflightError = '';
		maintError = '';
		const token = ++preflightToken;
		const current = () => token === preflightToken && maintDialog === 'flip';
		api.maintenancePreflight(id).then(
			(pf) => {
				if (current()) preflight = pf;
			},
			(e) => {
				if (current()) preflightError = toMessage(e);
			}
		);
	}

	function closeMaint() {
		if (!maintBusy) maintDialog = null;
	}

	// Trim… (F88) pauses the page player, like the frame picker, and opens the dialog.
	function openTrim() {
		videoEl?.pause();
		trimVideoId = id;
	}

	// Resolves to the refusal when the re-run check refused, so the dialog can show it. On success
	// the row moves to the pill at once and the poll takes it from there.
	async function confirmTrim(t: TrimChoice): Promise<MaintenancePreflight | void> {
		const target = trimVideoId;
		if (target === null) return;
		const res = await api.trimMedia(target, t);
		if (res.refused) return res.refused;
		trimVideoId = null;
		if (target === id) {
			maintenance = { ...maintenance, pending: true, running: false, failed: false, error: undefined, op: 'trim' };
		}
	}

	async function dismissTrimOutcome() {
		if (trimDismissing) return;
		trimDismissing = true;
		maintActionError = '';
		try {
			await api.dismissTrimOutcome(id);
			maintenance = { ...maintenance, trim: undefined };
		} catch (e) {
			maintActionError = toMessage(e);
		} finally {
			trimDismissing = false;
		}
	}

	// Queue an operation; on success the dialog closes and the section shows the pill at once
	// (optimistic), and the poll takes it from there. A refusal from the re-run preflight
	// turns the open dialog into its refused state.
	async function queueMaint(op: MaintenanceOp, call: () => Promise<{ refused?: MaintenancePreflight }>) {
		if (maintBusy) return;
		maintBusy = true;
		maintError = '';
		const gen = pageGeneration;
		try {
			const res = await call();
			if (gen !== pageGeneration) return;
			if (res.refused) {
				if (op === 'hflip') {
					maintDialog = 'flip';
					preflight = res.refused;
				} else {
					// Keep change / Restore stay in their own dialog with the reason as its error.
					maintError = refusalCopy(res.refused);
				}
				return;
			}
			maintDialog = null;
			maintenance = { ...maintenance, pending: true, running: false, failed: false, error: undefined, op };
		} catch (e) {
			maintError = toMessage(e);
		} finally {
			maintBusy = false;
		}
	}

	async function runMaintAction(action: 'retry' | 'dismiss') {
		if (maintAction) return;
		maintAction = action;
		maintActionError = '';
		try {
			if (action === 'retry') {
				await api.retryMaintenance(id);
				maintenance = { ...maintenance, pending: true, running: false, failed: false, error: undefined };
			} else {
				await api.dismissMaintenance(id);
				maintenance = { ...maintenance, failed: false, error: undefined };
			}
			await reloadDetail();
		} catch (e) {
			maintActionError = toMessage(e);
		} finally {
			maintAction = null;
		}
	}

	async function runWritebackAction(
		action: 'retry' | 'dismiss',
		call: () => Promise<unknown>,
		optimisticStatus: VideoWritebackStatus
	) {
		if (writebackAction) return;
		writebackAction = action;
		writebackActionError = '';
		try {
			await call();
			writebackStatus = optimisticStatus;
			await reloadDetail();
		} catch (e) {
			writebackActionError = toMessage(e);
		} finally {
			writebackAction = null;
		}
	}

	// Retry (spec R3.3): resets the failed job back to pending and lets the poll
	// effect above pick it up. A safe no-op server-side when nothing is failed.
	function retryWriteback() {
		return runWritebackAction('retry', () => api.retryWriteback(id), { pending: true, failed: false });
	}

	// Dismiss (spec R3.4/RD2): deletes the failed row without retrying. job_runs
	// keeps the permanent audit record — this only clears the page-level badge.
	// Preserves `pending` rather than assuming false: a dismiss only ever touches the
	// failed row, and an unrelated write could already be in flight for this video.
	function dismissWriteback() {
		return runWritebackAction('dismiss', () => api.dismissWriteback(id), {
			pending: writebackStatus.pending,
			failed: false
		});
	}

	// F36: persist a per-field source decision then refetch so resolved[] reflects it. DB-only
	// (RD5) — no file write here; the file changes only via "Write decisions to file". Selecting
	// Keep file clears the decision (reverts to the file default), so it maps to DELETE.
	async function decideField(canonical: string, source: DecisionSource, manualValue?: string) {
		if (source === 'file') {
			await api.clearFieldDecision(id, canonical);
		} else {
			const res = await api.setFieldDecision(id, canonical, {
				source,
				...(source === 'manual' ? { manual_value: manualValue ?? '' } : {})
			});
			// decideField has no verdict UI to hand a collision to — SourceSelect/SourceBadge and
			// WritebackFormDialog only expect ok-or-throw, so surface it as a thrown error instead
			// of silently proceeding to reloadDetail() (HOLODEX-270 review fix).
			if (res.conflict) {
				throw new Error(collisionMessage(canonical, manualValue, res.conflict));
			}
		}
		await reloadDetail();
	}

	// Title rename (HOLODEX-269, docked-pencil NameEditControl on the header <h1>). Video
	// isn't on the identity spine (no alias/merge concept), but a manual title edit can still
	// collide on the composite key {title, people, date, studio} (HOLODEX-270) — that 409
	// resolves to {conflict} the same way a Person/Studio/Tag rename does, rendering
	// CollisionOfferCard via NameEditControl's verdict slot instead of MergeOfferCard.
	async function commitTitle(value: string): Promise<{ ok: true } | { conflict: VideoCollisionRef }> {
		const res = await api.setFieldDecision(id, 'title', { source: 'manual', manual_value: value });
		if (res.conflict) {
			pendingTitleValue = value;
			return { conflict: res.conflict };
		}
		await reloadDetail();
		return { ok: true };
	}

	// "Save anyway, keep both" — resubmits the same pending value with override, bypassing
	// the collision gate. `resolve` is NameEditControl's own dismiss callback.
	async function saveTitleAnyway(resolve: () => void) {
		titleCollisionBusy = true;
		titleCollisionError = '';
		try {
			await api.setFieldDecision(id, 'title', {
				source: 'manual',
				manual_value: pendingTitleValue,
				override: true
			});
			resolve();
			await reloadDetail();
		} catch (e) {
			titleCollisionError = toMessage(e);
		} finally {
			titleCollisionBusy = false;
		}
	}

	// Studio reassignment (HOLODEX-271, StudioPicker). Unlike Title, every source pick
	// (known-candidate chip, searched, or created) runs through this same collision-checked
	// path — a chip pick changes the composite key exactly as much as a manual one does.
	async function decideStudio(
		source: DecisionSource,
		manualValue?: string
	): Promise<{ ok: true } | { conflict: VideoCollisionRef }> {
		const res = await api.setFieldDecision(id, 'studio', {
			source,
			...(source === 'manual' ? { manual_value: manualValue ?? '' } : {})
		});
		if (res.conflict) {
			pendingStudioSource = source;
			pendingStudioValue = manualValue;
			pendingStudioClear = false;
			return { conflict: res.conflict };
		}
		await reloadDetail();
		return { ok: true };
	}

	// Studio clear (HOLODEX-493, ADR-120): the Linked now chip's ×. A clear changes the
	// composite key like any studio pick, so it can conflict exactly the same way.
	async function clearStudio(): Promise<{ ok: true } | { conflict: VideoCollisionRef }> {
		const res = await api.setFieldDecision(id, 'studio', { source: 'manual', clear: true });
		if (res.conflict) {
			pendingStudioSource = 'manual';
			pendingStudioValue = undefined;
			pendingStudioClear = true;
			return { conflict: res.conflict };
		}
		await reloadDetail();
		return { ok: true };
	}

	// "Save anyway, keep both" — resubmits the exact same pending decision with override.
	async function saveStudioAnyway(resolve: () => void) {
		if (!pendingStudioSource) return;
		studioCollisionBusy = true;
		studioCollisionError = '';
		try {
			await api.setFieldDecision(id, 'studio', {
				source: pendingStudioSource,
				...(pendingStudioClear
					? { clear: true }
					: pendingStudioSource === 'manual'
						? { manual_value: pendingStudioValue ?? '' }
						: {}),
				override: true
			});
			resolve();
			await reloadDetail();
		} catch (e) {
			studioCollisionError = toMessage(e);
		} finally {
			studioCollisionBusy = false;
		}
	}

	function roleField(role: 'actor' | 'director'): 'actors' | 'director' {
		return role === 'actor' ? 'actors' : 'director';
	}

	// People attach/detach (HOLODEX-272, PersonPicker + grid remove control). Both commit
	// through the curation model (F30/ADR-048) — actors/director are multi/merge fields
	// SetDecision structurally rejects (worklog HOLODEX-272) — rather than the field-decision
	// model Title/Studio use. A person-typed add/suppress may 409 on the People composite-key
	// collision gate; conflict handling is shared across both call sites since detaching from
	// either the grid or the picker produces the identical curation call.
	async function curatePerson(
		field: 'actors' | 'director',
		value: string,
		action: 'add' | 'suppress'
	): Promise<{ ok: true } | { conflict: VideoCollisionRef }> {
		const res = await api.curateMedia(id, { field, value, action });
		if (res.conflict) {
			pendingPersonField = field;
			pendingPersonValue = value;
			pendingPersonAction = action;
			personConflict = res.conflict;
			return { conflict: res.conflict };
		}
		await reloadDetail();
		return { ok: true };
	}

	const attachPerson = (name: string, role: 'actor' | 'director') => curatePerson(roleField(role), name, 'add');
	const detachPerson = (name: string, role: 'actor' | 'director') => curatePerson(roleField(role), name, 'suppress');

	// "Save anyway, keep both" — resubmits the exact same pending curation with override.
	async function savePersonAnyway(resolve: () => void) {
		if (!pendingPersonField) return;
		personCollisionBusy = true;
		personCollisionError = '';
		try {
			await api.curateMedia(id, {
				field: pendingPersonField,
				value: pendingPersonValue,
				action: pendingPersonAction,
				override: true
			});
			resolve();
			await reloadDetail();
		} catch (e) {
			personCollisionError = toMessage(e);
		} finally {
			personCollisionBusy = false;
		}
	}

	function resolvePersonConflict() {
		personConflict = null;
		pendingPersonField = null;
		personCollisionError = '';
	}

	async function removeGridPerson(p: Person) {
		if (personBusyKey) return;
		// A legacy pre-migration-0037 link can still carry the unset-role sentinel
		// ('') — roleField('') would silently fall through to 'director', suppressing
		// the wrong field's link (HOLODEX-272 review fix).
		if (p.role !== 'actor' && p.role !== 'director') {
			personRemoveError = `${p.display_name ?? p.name} has no role set on this video — can't determine which field to remove.`;
			return;
		}
		personBusyKey = personKey(p);
		personRemoveError = '';
		try {
			await detachPerson(p.name, p.role);
		} catch (e) {
			personRemoveError = toMessage(e);
		} finally {
			personBusyKey = null;
		}
	}

	async function removeFilm(f: FilmAttachment) {
		if (filmBusyKey || !video) return;
		filmBusyKey = f.film_id;
		filmRemoveError = '';
		try {
			await api.detachFilmVideo(f.film_id, video.id);
			films = films.filter((fa) => fa.film_id !== f.film_id);
			// The linked film decides the Film/Title rows (ADR-122): re-resolve so
			// they fall back to the file now, not on the next visit.
			await reloadDetail();
		} catch (e) {
			filmRemoveError = toMessage(e);
		} finally {
			filmBusyKey = null;
		}
	}

	// Edit scene number (HOLODEX-326): the Films chip row's badge opens this dialog
	// instead of detach+reattach. editingSceneFilm holds the attachment being
	// renumbered (null = none open).
	let editingSceneFilm = $state<FilmAttachment | null>(null);

	async function saveFilmSceneNumber(value: number | null) {
		if (!editingSceneFilm || !video) throw new Error('no film selected');
		const filmId = editingSceneFilm.film_id;
		const res = await api.updateFilmVideoScene(filmId, video.id, value);
		if (res.conflict) return { conflict: res.conflict };
		films = films.map((fa) => (fa.film_id === filmId ? { ...fa, scene_number: value } : fa));
		return { ok: true as const };
	}

	// Refresh metadata (F31): force re-extract the file + re-enrich linked providers,
	// then refetch the detail so resolved[] reflects the new data and bust the cover.
	async function refreshMetadata() {
		if (!video || refreshing) return;
		refreshing = true;
		refreshStatus = null;
		try {
			const report = await api.refreshMedia(id);
			applyMediaDetail(await api.getMedia(id));
			thumbVersion += 1; // a re-extract may surface new embedded cover art
			refreshStatus = summarizeRefresh(report);
		} catch (e) {
			refreshStatus = { tone: 'warn', text: toMessage(e) };
		} finally {
			refreshing = false;
		}
	}

	// Run extraction for this video only (F48.5a). Synchronous: the endpoint applies
	// or queues per field and returns the outcome, so refetching the scoped queue
	// straight after gives the panel its rows.
	async function runExtract() {
		if (!video || extracting) return;
		const gen = pageGeneration;
		extracting = true;
		extractError = '';
		try {
			const res = await api.extractVideo(id);
			const rows = await fetchExtractionRows();
			if (gen !== pageGeneration) return; // navigated away mid-run
			extractRows = rows;
			extractRun = { matched: res.matched };
		} catch (e) {
			if (gen === pageGeneration) extractError = toMessage(e);
		} finally {
			if (gen === pageGeneration) extracting = false;
		}
	}

	// Facets are fetched once, and only when the panel is actually used — the media
	// page has no other need for the registry, so an unused video never pays for it.
	async function fetchExtractionRows(): Promise<QueueRow[]> {
		const needLabels = Object.keys(extractLabels).length === 0;
		const [queue, facets] = await Promise.all([
			api.extractionQueue(id),
			needLabels ? api.facets() : Promise.resolve(null)
		]);
		// Labels are video-independent, so they survive navigation and are still worth
		// caching across it.
		if (facets) extractLabels = Object.fromEntries(facets.facets.map((f) => [f.canonical, f.label]));
		// One video is one group, and the queue pages by group, so the first page is all of it.
		return queue.items ?? [];
	}

	function dropExtractRow(reviewId: number) {
		extractRows = extractRows.filter((r) => r.id !== reviewId);
		extractStaged = unstagePick(extractStaged, reviewId);
	}

	// Clears everything scoped to one video. Bumping the generation also strands any
	// in-flight run or job wait: those check it before writing state back, so a wait
	// started on the previous video can neither resurrect its panel nor overwrite the
	// new one's detail.
	function resetExtraction() {
		pageGeneration += 1;
		extracting = false;
		extractApplying = false;
		extractRows = [];
		extractRun = null;
		extractStaged = {};
		extractPreviewOpen = false;
		extractError = '';
	}

	// ADR-090 D3: an adopted value has to visibly land in the field list below,
	// otherwise the panel just empties and the owner is left to infer that something
	// happened somewhere.
	//
	// Getting there is indirect. Resolving a row enqueues a *file* write, and only the
	// queue's post-write re-extract (ADR-073) puts the new value back into the `file`
	// baseline the resolver reads. Both steps are off-request, so refetching straight
	// away shows the old value. But the queue already exposes exactly this: it runs the
	// re-extract *before* marking the job done (`writequeue.go:275`), so waiting on the
	// job is waiting on the value being readable. `resolveExtractionReview` now returns
	// that job id, and `waitForWritebackJob` is the same tested waiter
	// `WritebackFormDialog` uses — backoff, unmount cancellation, and a real error
	// channel, so a *failed* write surfaces as an error instead of reading "written".
	//
	// The value lands as `file`, not `filename`: adoption writes the file tag, and
	// `filename` stays the candidate namespace.
	async function onExtractSubmitted(resolvedIds: number[], jobIds: number[]) {
		const gen = pageGeneration;
		resolvedIds.forEach(dropExtractRow);
		extractApplying = true;
		try {
			await Promise.all(
				jobIds.map((jobId) =>
					waitForWritebackJob(jobId, api.writebackJobStatus, {
						cancelled: () => unmounted || gen !== pageGeneration
					})
				)
			);
			if (gen !== pageGeneration) return; // this video is no longer on screen
			applyMediaDetail(await api.getMedia(id));
		} catch (e) {
			if (gen === pageGeneration) extractError = toMessage(e);
		} finally {
			if (gen === pageGeneration) extractApplying = false;
		}
	}

	// Build the inline status line from the report. A failed source reads as a warn
	// line (the file still updated); otherwise muted "synced" / "already in sync".
	function summarizeRefresh(r: RefreshReport): { tone: 'muted' | 'warn'; text: string } {
		const failed = r.sources.filter((s) => !s.ok).map((s) => s.source);
		if (failed.length) {
			return { tone: 'warn', text: `${failed.join(', ')} lookup failed — file metadata still updated` };
		}
		if (!r.changed) {
			return { tone: 'muted', text: 'Already in sync — nothing changed' };
		}
		const providers = r.sources.filter((s) => s.source !== 'file' && s.ok).map((s) => s.source);
		return {
			tone: 'muted',
			text: providers.length ? `Synced from file and ${providers.join(', ')}` : 'Synced from file'
		};
	}

	// Hide the full-viewport atmosphere overlay (.app-atmosphere::after, z-40) while a
	// video plays so the grain/vignette flourishes don't sit on top of the picture.
	// Pure-CSS-gated: we only toggle the class; app.css owns the rule.
	function setPlaying(on: boolean) {
		document.body?.classList.toggle('is-playing', on);
	}
	// Restore the atmosphere on teardown (navigate away mid-play). The data-load effect
	// below also resets it per id — this route's component is REUSED across /media/[id]
	// param changes, so a play state from the previous item would otherwise linger.
	$effect(() => () => setPlaying(false));

	// Run playback (F69 P0-9 / ADR-104 D4, generalised by F75 / ADR-121 D7). `?run=` with a
	// source — `from=<query>` for a grid's Play all, `playlist=<id>` for a playlist (and
	// F69's older `?playlist=` links) — puts the page in a run: its play order, the
	// next-up strip under the player, `ended` → the next item, and Media Session
	// next/previous (what gives a PiP window its ⏮ ⏭). Without the params none of this
	// runs — behaviour is exactly today's. An unreadable source (a visitor on a private
	// playlist) leaves `run` null and the params inert: the video still plays, no error.
	let videoEl = $state<HTMLVideoElement | null>(null);

	// The owner's plays (F89 P0-7): signed in is what counts, with Owner view on or off. One
	// post per counted play; a lost one isn't retried.
	const playCounter = new PlayCounter(
		() => activity.isOwner,
		(progress) => {
			if (video) void api.recordPlay(video.id, progress).catch(() => {});
		}
	);
	// Keyed on the id alone: a reload of the same video mustn't drop its watched time.
	const playingId = $derived(video?.id);
	$effect(() => {
		void playingId;
		playCounter.reset();
	});

	// The watched toggle (F89 P0-9): flips at once, and back if the save fails.
	let watchedBusy = $state(false);
	let watchedError = $state('');
	async function toggleWatched() {
		if (!video) return;
		const v = video;
		const next = !v.watched;
		v.watched = next;
		watchedBusy = true;
		watchedError = '';
		try {
			await api.setWatched(v.id, next);
		} catch {
			v.watched = !next;
			watchedError = 'Couldn’t update watched';
		} finally {
			watchedBusy = false;
		}
	}

	let run = $state<Run | null>(null);
	const runParam = $derived(parseRunParam(page.url));
	$effect(() => {
		const p = runParam;
		// A hop within the run keeps it mounted — the in-memory run is authoritative (it
		// carries any toggles) — so no flicker. A different run is dropped at once, so its
		// strip never shows under another's params while the new one loads. untrack: this
		// effect keys on the params only; reading the run it writes would re-run it forever.
		const held = untrack(() => run);
		// An old F69 `?playlist=` link has no run id until its first hop, so it is held by
		// source; otherwise any URL change on this page would rebuild it and drop toggles.
		if (held && p && (p.run ? p.run === held.id : sameSource(held.source, p))) return;
		run = null;
		if (!p) return;
		let cancelled = false;
		resolveRun(p).then((r) => {
			if (!cancelled) run = r;
		});
		return () => (cancelled = true);
	});

	function updateRun(next: Run) {
		run = next;
		storeRun(next);
	}

	// Strip toggles (spec RD11/RD12): view state only, nothing is written to the server.
	function toggleShuffle() {
		if (!run || !video) return;
		updateRun(setMode(run, video.id, run.mode === 'shuffled' ? 'in-order' : 'shuffled', newSeed()));
	}
	function toggleRepeat() {
		if (run) updateRun({ ...run, repeat: !run.repeat });
	}

	function jumpTo(target: number, r: Run) {
		setPlayIntent(target);
		if (target === video?.id && videoEl) {
			// A one-item repeat: the "next" item is this one, and a goto to the same URL
			// wouldn't reload it, so restart it in place.
			videoEl.currentTime = 0;
			void videoEl.play().catch(() => {});
			takePlayIntent(target);
			return;
		}
		void goto(runHref(target, r));
	}

	// The one place the run navigates on its own: `ended`. With a next item it goes
	// there; at the end of the pass it stops (the strip says so) unless repeat is on,
	// which starts a new pass over the re-read source (spec RD12).
	async function onEnded() {
		setPlaying(false);
		const r = run;
		const v = video;
		if (!r || !v) return;
		const { index, next } = neighbours(r.order, v.id);
		if (next != null) return jumpTo(next, r);
		if (!r.repeat || index === -1) return;
		try {
			const fresh = await fetchSourceIds(r.source, true);
			const pass = nextPass(r, fresh.ids, v.id, newSeed());
			if (run?.id !== r.id || !pass.order.length) return;
			updateRun(pass);
			jumpTo(pass.order[0], pass);
		} catch {
			// The source can't be re-read (gone private, offline): stop, as without repeat.
		}
	}
	// Play-on-load: once the item the intent names is the one that has loaded — checked
	// against the route id, never the element — play it, once. `src` is already swapped
	// by then (template effects flush before this runs), so the spike's stale-element
	// AbortError cannot happen. Any other id consumes and drops the intent (spec RD6).
	$effect(() => {
		if (loading || !video || video.id !== id || !videoEl) return;
		if (takePlayIntent(video.id)) void videoEl.play().catch(() => {});
	});
	// Media Session while in a run: title metadata plus next/previous handlers, bound to
	// the neighbours of the current item; cleared when the run ends.
	$effect(() => {
		const r = run;
		const v = video;
		if (!r || !v || loading || !('mediaSession' in navigator)) return;
		const ms = navigator.mediaSession;
		const { prev, next } = neighbours(r.order, v.id);
		const jump = (target: number) => () => {
			setPlayIntent(target);
			void goto(runHref(target, r));
		};
		ms.metadata = new MediaMetadata({ title: v.title });
		ms.setActionHandler('nexttrack', next == null ? null : jump(next));
		ms.setActionHandler('previoustrack', prev == null ? null : jump(prev));
		return () => {
			ms.setActionHandler('nexttrack', null);
			ms.setActionHandler('previoustrack', null);
			ms.metadata = null;
		};
	});

	$effect(() => {
		const current = id;
		let cancelled = false; // ignore a stale response if id changes before it resolves
		loading = true;
		error = '';
		playFailed = false;
		refreshStatus = null; // a freshly-opened item starts with no refresh outcome
		enrichStatus.show(''); // nor another video's enrich line
		writtenBackProvider = '';
		setPlaying(false); // a freshly-opened item starts with the atmosphere visible
		// A pending title-collision verdict is scoped to the video that produced it — carrying
		// it across navigation would let "Save anyway" commit the old value onto the new id.
		pendingTitleValue = '';
		titleCollisionBusy = false;
		titleCollisionError = '';
		// Same reasoning as the collision verdict above, and the same consequence if
		// skipped: SvelteKit reuses this component across /media/A -> /media/B, so an
		// extraction panel left open would keep A's review rows and staged picks while
		// the header renders B's file path — and "Review & write" would resolve A's
		// review ids, writing to A's file, from B's page. Extraction is per-video state.
		resetExtraction();
		// resetExtraction already bumped the shared pageGeneration above, which is what
		// stops a poll from the previous video resolving into this one's badge.
		// writebackOpen/Action are per-action transient UI state, not per-video data,
		// so they reset like the extraction panel does rather than needing to survive
		// navigation.
		writebackOpen = false;
		writebackAction = null;
		writebackActionError = '';
		pickerOpen = false;
		// The delete confirm is per-video too, and the most dangerous to carry over: in a run,
		// playback continues behind the modal and `ended` advances to the next item, so a
		// dialog left open would name — and on Confirm delete — the item it advanced to.
		// deleteBusy too: a successful delete never clears it (it exits instead), and in a run
		// that exit's history.back() lands on another /media item in this same component.
		confirmMode = null;
		deleteBusy = false;
		deleteError = '';
		deleteMenuOpen = false;
		api
			.getMedia(current)
			.then((res) => {
				if (cancelled) return;
				applyMediaDetail(res);
			})
			.catch((e) => {
				if (!cancelled) error = toMessage(e);
			})
			.finally(() => {
				if (cancelled) return;
				loading = false;
				// After `loading` flips: the field rows only exist once the article renders.
				if (!error) void expandDeepLinkedField();
			});
		return () => (cancelled = true);
	});

	// Load providers once the client is confirmed owner.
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

	// `/media/{id}#field-<canonical>` lands with that field's SourceBadge already expanded
	// (F60 RD11 — the film page's "+ Set edition" link; the completeness queue's rows deep-link
	// the same way), so the owner is one Confirm from done. Runs once the detail has rendered:
	// afterNavigate's reset() has fired by then, and a key no mounted badge listens on (visitor,
	// merge field) expands nothing. scrollIntoView because the hash was set before the row existed.
	async function expandDeepLinkedField() {
		const m = /^#field-([\w-]+)$/.exec(location.hash);
		if (!m) return;
		// Every field row that is not anchored elsewhere on the page lives inside the Metadata
		// fold, which is collapsed at rest for the owner and `inert` while closed — so the
		// link must open the fold first, or it scrolls to a clipped row nothing can focus
		// (HOLODEX-389 human QA 4.3: "could not find where to enter the part"; the film
		// page's "+ Set edition" had landed the same way since the fold arrived).
		if (!hasPageAnchor(m[1])) metadataExpanded = true;
		// A file-matching row only renders once its summary line is open.
		if (matchingResolved.some((f) => f.canonical === m[1])) showMatching = true;
		await tick();
		expandedField.expand(m[1]);
		const row = document.getElementById(`field-${m[1]}`);
		row?.scrollIntoView({ block: 'center' });
		// An empty row opens its Custom input on expand (SourceBadge), but SvelteKit's own
		// post-navigation focus reset runs after that mount and leaves focus on <body>, so
		// hand it to the input once the reset has had its frame — the owner lands typing.
		await tick();
		requestAnimationFrame(() => row?.querySelector<HTMLInputElement>('input')?.focus());
	}

	// reloadDetail re-fetches the detail so resolved[] reflects new enrichment or
	// curation (the resolver re-runs server-side on each GET). Non-fatal on error.
	async function reloadDetail() {
		try {
			applyMediaDetail(await api.getMedia(id));
		} catch {
			// Non-fatal — caller's optimistic state stands.
		}
		// Any other successful commit invalidates a still-open People collision
		// verdict — resubmitting its forgotten field/value/action with override:true
		// via "Save anyway" would silently clobber unrelated state (HOLODEX-272
		// review fix). curatePerson never calls reloadDetail on the branch that sets
		// personConflict, so this only ever clears an already-stale card.
		if (personConflict) resolvePersonConflict();
	}

	// Video↔tag attach/detach (F50, ADR-075 P0-8/P0-7).

	function resetTagForm() {
		tagAddValue = '';
		tagError = '';
		tagNearMiss = null;
		tagJustAdded = null;
	}

	async function openTagAdd() {
		resetTagForm();
		tagAddOpen = true;
		await tick();
		tagInput?.focus();
	}

	// Done or Esc: the form closes and focus goes back to "+ Add tag".
	async function closeTagAdd() {
		// Esc reaches here too, so honour Done's disabled-while-busy: an add in flight
		// would otherwise land its near-miss nudge on a closed form.
		if (tagBusy) return;
		resetTagForm();
		tagAddOpen = false;
		await tick();
		tagAddButton?.focus();
	}

	function dismissTagNearMiss() {
		tagNearMiss = null;
		tagJustAdded = null;
	}

	// Shared busy/error/finally scaffolding for the three tag mutations below.
	// formatError lets a caller (submitTagAdd) turn a specific status into its own
	// copy; everything else falls back to the page's usual toMessage(err).
	async function runTagAction(fn: () => Promise<void>, formatError?: (err: unknown) => string) {
		if (tagBusy) return;
		tagBusy = true;
		tagError = '';
		try {
			await fn();
		} catch (err) {
			tagError = formatError ? formatError(err) : toMessage(err);
		} finally {
			tagBusy = false;
		}
	}

	// The form stays open for the next tag (HOLODEX-519 D1): a successful add clears the
	// input and a failed one keeps the text to correct. Resolves to the attached tag.
	async function addTag(raw: string): Promise<Tag | undefined> {
		const name = raw.trim();
		if (!name || tagBusy) return;
		// Text typed while the add is in flight is the next tag, not this one — keep it.
		const typed = tagAddValue;
		let added: Tag | undefined;
		dismissTagNearMiss();
		await runTagAction(
			async () => {
				const { tag } = await api.addVideoTag(id, name);
				added = tag;
				tagJustAdded = { id: tag.id, name: tag.name };
				if (tagAddValue === typed) tagAddValue = '';
				// Fire-and-forget: the detail refetch and the near-miss check are
				// independent, so don't serialize them (mirrors /tags' reload()-then-
				// nearMiss() concurrency).
				void reloadDetail();
				// Non-blocking near-miss (mirrors /tags' actionNearMiss, F43 P1-5): advisory,
				// shown after the attach already succeeded.
				const nm = await api.nearMiss('tag', tag.id, name).then((r) => r.near_miss);
				if (nm) tagNearMiss = nm;
			},
			(err) =>
				err instanceof ApiError && err.status === 422
					? `'${name}' is on the deny-list.`
					: toMessage(err)
		);
		return added;
	}

	function submitTagAdd(e: SubmitEvent) {
		e.preventDefault();
		// Through the input, so the Add button refreshes suggestions and announces like Enter.
		tagInput?.addTyped();
	}

	// "Use existing": swap this video's just-added tag for the near-miss it looks
	// like — attach-by-name resolves the near-miss's exact name to its existing id
	// (no new row), then detach the tag the add just created/resolved. Sequenced,
	// not concurrent: if the add fails, the just-added tag is left alone (no
	// data loss); only once the add has actually succeeded does the swap remove
	// it, so a failure here leaves both tags attached instead of neither.
	async function useTagNearMiss() {
		if (!tagNearMiss || !tagJustAdded) return;
		const nearMissName = tagNearMiss.name;
		const justAddedId = tagJustAdded.id;
		await runTagAction(async () => {
			await api.addVideoTag(id, nearMissName);
			await api.removeVideoTag(id, justAddedId);
			await reloadDetail();
			// The swap only settles the nudge; anything typed since is the next tag.
			dismissTagNearMiss();
		});
	}

	function removeTag(tagId: number) {
		runTagAction(async () => {
			await api.removeVideoTag(id, tagId);
			await reloadDetail();
		});
	}

	async function onApplied(f: EnrichedField[], provider: string) {
		enriched = f;
		await reloadDetail();
		enrichStatus.show(enrichedLine(provider, f.length));
	}

	async function clearProvider(p: string) {
		enrichBusy = p;
		enrichError = '';
		enrichStatus.show(''); // an "Enriched from p" line would contradict the clear
		writtenBackProvider = '';
		try {
			const res = await api.enrichVideoClear(id, p);
			if (res.written_back) writtenBackProvider = p;
			// Refetch so the resolved chips drop this provider's candidates too, not just
			// the raw disclosure — clearing removes it as an adoptable source (F36).
			await reloadDetail();
		} catch (e) {
			enrichError = toMessage(e);
		} finally {
			enrichBusy = '';
		}
	}

	// Per-provider "Refresh" (RD7/P0-5), shared with the person/studio detail pages via
	// #lib/enrichRefresh. This page has no "Refresh all": Sync is its superset (HOLODEX-220).
	async function refreshProvider(p: string) {
		await runEnrichRefresh(
			'video',
			id,
			p,
			(v) => (enrichBusy = v),
			(v) => (enrichError = v),
			reloadDetail,
			(v) => enrichStatus.show(v)
		);
	}

	// Related "More with …" shelves (QW2/QW3). Non-blocking and tracks ONLY `id`, so it
	// fetches once per page view and the shelves don't reshuffle on incidental re-renders
	// (skin switch, thumbnail regenerate) — "stable per page view" (ADR-031). A fresh
	// item id draws anew; an error just omits the shelves. The cancel guard prevents a
	// slow response for a previous item from landing on the current one.
	$effect(() => {
		const current = id;
		let cancelled = false;
		related = null;
		api
			.related(current)
			.then((res) => {
				if (!cancelled) related = res;
			})
			.catch(() => {
				if (!cancelled) related = null;
			});
		return () => (cancelled = true);
	});
</script>

<!-- The <video> below is rendered outside every {#if} on this page (F69 P0-9, ADR-104 D4):
     this route's component is reused across /media/A -> /media/B, so keeping the element
     out of the loading gate makes it the SAME node across items — a `src` swap, never a
     teardown — which is what lets a Picture-in-Picture window survive next-up. The gated
     regions (rest of the subject column, the rail, the post-stage sections, the dialogs)
     each carry their own {#if} instead. -->
	<article class="space-y-6">
		<!-- Three zones, two widths (HOLODEX-363, design handoff §2). The stage and the
		     bottom audit group each sit in their own max-w-stage wrapper; the More-with band
		     between them does NOT, because `.stage-band`'s max-width: 100% has to resolve
		     against the window to break the 2600px cap — inside the wrapper it never could. -->
		<div class="mx-auto max-w-stage">
		<!-- Player column + metadata rail (HOLODEX-331). The ratio, the rail's 320px floor
		     and the stacking breakpoint live in `stage-grid` (app.css), shared with the film
		     detail page so the two cannot drift. -->
		<div class="stage-grid">
			<div class="space-y-6">
				<!-- Hidden (never unmounted) while there is nothing to play: a fresh entry that
				     is still loading, or an error / not-found — today's look for those states.
				     During /media/A -> /media/B the box stays up showing A until B's src lands. -->
				<div
					class="group relative overflow-hidden rounded-theme border border-rule bg-black"
					class:hidden={!video || !!error}
					id="field-poster_url-upload"
				>
					<!-- svelte-ignore a11y_media_has_caption -->
					<!-- The larger poster tier (F53/HOLODEX-253) is the player's poster, so
					     it shows a sharp cover instead of a black box until play — the small
					     list thumbnail (VideoCard) is a separate, unaffected derivative. -->
					<video
						bind:this={videoEl}
						src={video ? api.streamURL(video.id, streamVersion) : undefined}
						poster={video?.poster_url
							? api.thumbnailReload(video.poster_url, thumbVersion)
							: undefined}
						controls
						preload="metadata"
						class="aspect-video w-full bg-black"
						onplay={() => setPlaying(true)}
						onpause={() => setPlaying(false)}
						onended={onEnded}
						ontimeupdate={(e) => playCounter.timeupdate(e.currentTarget.currentTime, e.currentTarget.duration)}
						onseeking={() => playCounter.seeking()}
						onerror={() => (playFailed = true)}
					></video>
					{#if playFailed}
						<!-- Codec failure is an overlay over the element, not a replacement for it. -->
						<div class="absolute inset-0 z-10 flex flex-col items-center justify-center gap-3 bg-surface text-center">
							<p class="text-sm text-muted">This browser can't decode this file's codec.</p>
							{#if video}
								<a href={api.streamURL(video.id, streamVersion)} download class="rounded-theme bg-accent px-4 py-2 text-sm font-medium text-accent-ink">
									Download / open file
								</a>
							{/if}
						</div>
					{:else}
						{#if isOwner}
							<input
								bind:this={posterInput}
								type="file"
								accept="image/*"
								class="sr-only"
								onchange={onPosterFileChosen}
							/>
							<button
								onclick={triggerPosterUpload}
								disabled={posterUploading}
								title="Upload poster"
								aria-label="Upload poster"
								class="absolute right-16 top-2 z-10 rounded-theme bg-black/60 p-1.5 text-muted opacity-0 transition hover:text-ink focus-visible:opacity-100 group-hover:opacity-100"
							>
								<svg
									class="h-4 w-4 {posterUploading ? 'animate-spin' : ''}"
									fill="none"
									stroke="currentColor"
									stroke-width="2"
									viewBox="0 0 24 24"
									aria-hidden="true"
								>
									<path stroke-linecap="round" stroke-linejoin="round" d="M12 16V4m0 0L7 9m5-5l5 5M5 20h14" />
								</svg>
							</button>
							{#if video?.poster_uploaded}
								<button
									onclick={removePoster}
									disabled={posterUploading}
									title="Remove uploaded poster"
									aria-label="Remove uploaded poster"
									class="absolute right-9 top-2 z-10 rounded-theme bg-black/60 p-1.5 text-muted opacity-0 transition hover:text-ink focus-visible:opacity-100 group-hover:opacity-100"
								>
									<svg class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true">
										<path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
									</svg>
								</button>
							{/if}
						{/if}
					{/if}
				</div>
				<!-- Next-up strip (F69 handoff §5, F75 handoff §3): a sibling of the player box,
				     never a wrapper. Stays mounted across a hop within the run (video is still
				     the previous item until the next one lands); gone on an error. -->
				{#if run && video && !error}
					<NextUpStrip {run} videoId={video.id} onshuffle={toggleShuffle} onrepeat={toggleRepeat} />
				{/if}
				{#if loading}
					<p class="py-16 text-center text-sm text-muted">Loading…</p>
				{:else if error || !video}
					<p class="rounded-theme border border-accent bg-surface px-3 py-2 text-sm text-ink">
						{error || 'Not found.'}
					</p>
				{:else}
				{#if posterError}
					<p class="text-xs text-warn" aria-live="polite">{posterError}</p>
				{/if}

				<header class="space-y-2">
					<!-- Title + edition (F60 RD6, owner ruling): the edition reads beside the title when
					     it fits and drops beneath it when it doesn't — never truncated, never squeezing
					     the title. NameEditControl's own heading row is deliberately non-wrapping
					     (HOLODEX-356: the name breaks words, the pencil stays docked), so the wrap happens
					     out here: the title control is a shrinkable flex item (`min-w-0`, its h1 still
					     breaks words), the pill is `shrink-0` so it wraps to its own line instead of
					     stealing width, and `max-w-full` + `wrap-anywhere` keep a value wider than the
					     viewport wrapping inside the pill rather than widening the page. -->
					<!-- While the Title Case suggestion sits under the title (F92), the title item is two
					     lines tall; baseline keeps the pills level with the title instead of centred
					     between the two lines. -->
					<div class="flex flex-wrap gap-2 {titleSuggestion && !titleEditing ? 'items-baseline' : 'items-center'}">
						<!-- `has-[form]:basis-full`: while the title is being edited the control takes
						     the whole row, so its wrapping field shows the full title and the pill
						     drops beneath it (HOLODEX-512). At rest it shrinks to fit, as above. -->
						<div class="min-w-0 max-w-full has-[form]:basis-full">
					{#key id}
						<NameEditControl
							bind:this={titleControl}
							bind:editing={titleEditing}
							multiline
							titleCase
							id="field-title"
							name={displayTitle}
							{isOwner}
							onCommit={commitTitle}
							label="video"
							headingClass="skin-title text-2xl font-semibold text-ink"
							pencilAlwaysVisible
						>
							{#snippet verdict(c, resolve)}
								<CollisionOfferCard
									video={c}
									proposedTitle={pendingTitleValue}
									busy={titleCollisionBusy}
									error={titleCollisionError}
									onviewexisting={() => goto(`/media/${c.id}`)}
									onsaveanyway={() => saveTitleAnyway(resolve)}
									oncancel={resolve}
								/>
							{/snippet}
						</NameEditControl>
					{/key}
						<!-- Title Case suggestion (F92, docs/design/video-title-case-handoff.md): owner-only,
						     under a one-case title with no manual title decision. Opens the edit form
						     already converted; saves nothing. In the title's wrapper so it stays directly
						     under the title on a phone; not the control's `trailing` slot, which never wraps. -->
						{#if titleSuggestion && !titleEditing}
							<button
								type="button"
								class="btn-quiet wrap-anywhere text-left text-sm text-muted"
								onclick={() => titleControl?.open(titleSuggestion)}
							>
								<span aria-hidden="true">Aa</span>&nbsp; Use “<span class="text-ink">{titleSuggestion}</span>”
							</button>
						{/if}
						</div>
						<!-- Empty slot + owner: the "+ Set …" text CTA (HOLODEX-490 rule), which swaps in
						     place for an input. Part needed this because its empty Metadata row is only the
						     F60 deep-link landing and `optional` facets never enter the completeness queue
						     (RD7). Owner ruling 2026-09-16, human QA 4.3: "no control near the link that
						     is editable" — so the control sits in the slot the pill takes once set. Edition
						     joined it on the owner's ask (HOLODEX-491), relaxing F60 RD6's display-only
						     header for this one gesture; the Metadata row stays the full curation mount. -->
						{#snippet slotEditor(field: HeaderSlot, label: string, width: string, numeric: boolean)}
							{#if slotEditing === field}
								<!-- svelte-ignore a11y_autofocus -->
								<input
									bind:value={slotDraft}
									autofocus
									inputmode={numeric ? 'numeric' : undefined}
									aria-label={label}
									placeholder={label}
									disabled={slotBusy}
									onkeydown={onSlotKey}
									onblur={() => {
										if (!slotBusy) cancelSlot();
									}}
									class="{width} shrink-0 rounded-full border border-accent bg-bg px-2 py-0.5 text-xs text-ink placeholder-muted focus:outline-none focus:ring-1 focus:ring-accent"
								/>
								{#if slotError && slotErrorField === field}<span class="text-xs text-warn">{slotError}</span>{/if}
							{:else}
								<button
									type="button"
									data-slot-set={field}
									class="btn-quiet shrink-0 px-3 py-1.5 text-sm"
									onclick={() => startSlot(field)}>+ Set {field}</button
								>
							{/if}
						{/snippet}
						<!-- A set value (HOLODEX-659, handoff §1): the visitor's pill is the plain value; the
						     owner's is the control — its label edits in place through slotEditor, its ×
						     clears. One chrome for both branches, so the value renders the same either way. -->
						{#snippet slotPill(field: HeaderSlot, value: string, shown: string, label: string, width: string, numeric: boolean, extra: string)}
							{#if isOwner && slotSettable(field) && slotEditing === field}
								{@render slotEditor(field, label, width, numeric)}
							{:else}
								{@const owner = isOwner && slotSettable(field)}
								<span
									class="{extra} inline-flex max-w-full shrink-0 items-center gap-1 wrap-anywhere rounded-full border border-rule bg-surface px-2 py-0.5 text-xs text-muted"
									class:pointer-events-none={slotClearing === field}
								>
									<!-- One rendering of the value (routes/CLAUDE.md): a button for the owner, text otherwise. -->
									<svelte:element
										this={owner ? 'button' : 'span'}
										type={owner ? 'button' : undefined}
										role={owner ? 'button' : undefined}
											data-slot-edit={owner ? field : undefined}
										class={owner ? 'text-left hover:text-ink focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent' : undefined}
										aria-label={owner ? `Edit ${field}: ${shown}` : undefined}
										disabled={owner ? slotBusy : undefined}
										onclick={owner ? () => startSlot(field, value) : undefined}>{shown}</svelte:element
									>
									{#if owner}
										<button
											type="button"
											class="shrink-0 leading-none hover:text-warn focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent"
											aria-label="Remove {field}"
											disabled={slotBusy}
											onclick={() => clearSlot(field)}>{slotClearing === field ? '…' : '×'}</button
										>
									{/if}
								</span>
								{#if slotError && slotErrorField === field}<span class="text-xs text-warn">{slotError}</span>{/if}
							{/if}
						{/snippet}
						{#if editionValue}
							{@render slotPill('edition', editionValue, editionValue, 'Edition', 'w-40', false, '')}
						{:else if isOwner && slotSettable('edition')}
							{@render slotEditor('edition', 'Edition', 'w-40', false)}
						{/if}
						{#if partValue}
							{@render slotPill('part', partValue, partBadgeLabel(partValue), 'Part number', 'w-28', true, 'part-pill')}
						{:else if isOwner && slotSettable('part')}
							{@render slotEditor('part', 'Part number', 'w-28', true)}
						{/if}
						{#if isOwner}
							<button
								type="button"
								class="btn-ghost inline-flex shrink-0 items-center gap-1.5 px-3 py-1.5 text-sm {video.watched
									? 'border-accent text-accent'
									: ''}"
								aria-pressed={!!video.watched}
								disabled={watchedBusy}
								onclick={toggleWatched}
							>
								<svg class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true">
									<path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
								</svg>
								{video.watched ? 'Watched' : 'Mark watched'}
							</button>
							{#if watchedError}<span class="text-xs text-warn" role="alert">{watchedError}</span>{/if}
						{/if}
					</div>
					<div class="flex flex-wrap items-center gap-2 text-sm text-muted">
						<span class="rounded-theme bg-accent px-2 py-0.5 text-accent-ink">{resolutionBucket(video.width)}</span>
						<span>{video.width}×{video.height}</span>
						<span>·</span>
						<span>{formatDuration(video.duration_sec)}</span>
						{#if formatYear(video.recorded_at)}
							<span>·</span><span>{formatYear(video.recorded_at)}</span>
						{/if}
						<!-- Provider link badge after the year (F63 P0-7, handoff DD5): the same
						     `· [pill]` fragment EntityVideoMeta appends to a person's video count.
						     Video resolves 0 or 1 pill; nothing renders — no separator either —
						     when external_provider_id has no value. -->
						{#if externalLinks.length}
							<span aria-hidden="true">·</span>
							{#each externalLinks as link (link.provider)}
								<ProviderLinkBadge {link} entityName={displayTitle} />
							{/each}
						{/if}
					</div>
				</header>

				{#if isOwner || studioField?.values?.length}
					<div class="flex flex-wrap items-center gap-3" id="field-studio">
						{#each studios as s (s.id)}
							<StudioLinkChip id={s.id} name={s.display_name ?? s.name}><StudioLinkCard studio={s} /></StudioLinkChip>
						{/each}
						{#if isOwner}
							<StudioPicker
								field={studioField}
								hasStudio={studios.length > 0}
								linked={studios}
								{isOwner}
								decide={decideStudio}
								clear={clearStudio}
							>
								{#snippet verdict(c, resolve)}
									<CollisionOfferCard
										video={c}
										busy={studioCollisionBusy}
										error={studioCollisionError}
										onviewexisting={() => goto(`/media/${c.id}`)}
										onsaveanyway={() => saveStudioAnyway(resolve)}
										oncancel={resolve}
									/>
								{/snippet}
							</StudioPicker>
						{:else if !studios.length && studioField?.values?.length}
							<span class="text-ink">{studioField.values[0]}</span>
						{/if}
					</div>
				{/if}
				{/if}
			</div>

			{#if !loading && !error && video}
			<div class="space-y-6">
				<!-- Overview: the rail's first block (HOLODEX-363; column contract in
				     routes/CLAUDE.md). The synopsis is a resolved field; owner and visitor share
				     one ExpandableText rendering and the owner's source decision lives in the
				     SourceEditModal behind the heading pencil (HOLODEX-365). It stays its own
				     block above Tags rather than rejoining the Metadata list — the
				     media-detail-entity-ux point that it reads as page content, not a
				     data-management row, still holds; only its column changed. Unconditional
				     on purpose: a viewport-keyed move could not be a
				     second render (#field-overview is a deep link) and would have forced
				     stage-grid into named areas for one block. -->
				{#if overviewField && ((isReplaceField(overviewField) && isOwner) || overviewField.values[0]?.trim())}
					<section id="field-overview" class="space-y-1.5">
						<h2 class="flex items-center gap-1 text-xs uppercase tracking-wide text-muted">
							Overview
							{#if isReplaceField(overviewField) && isOwner}
								<!-- Owner-only pencil (HOLODEX-365): the long_text tier-2 control is the
								     SourceEditModal, not SourceBadge's inline chip row (HOLODEX-303 — the
								     Person bio pattern, of which Video overview was the named follow-up).
								     Owner and visitor now share the ExpandableText rendering below. -->
								<button
									type="button"
									onclick={() => (overviewEditOpen = true)}
									aria-label={`Edit ${overviewField.label}`}
									class="ml-1 inline-flex rounded-theme align-middle text-muted hover:text-accent focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent"
								>
									<svg class="h-3 w-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
										/>
									</svg>
								</button>
							{/if}
						</h2>
						{#if overviewField.values[0]?.trim()}
							<!-- Visitors get the value plus its ProvenanceBadge (routes/CLAUDE.md); the
							     Person bio and Film description do this too (HOLODEX-364 converged the
							     three long_text blocks). The owner has the pencil instead. -->
							{@const provider = !isOwner ? providerFromWinningSource(overviewField.winning_source) : ''}
							<ExpandableText text={overviewField.values[0]} chevronLabel="overview" />
							{#if provider}
								<ProvenanceBadge {provider} label={provider} />
							{/if}
						{:else if isOwner}
							<!-- HOLODEX-471 (ADR-113): no source has an overview, so the owner-offered
							     empty row lands here. The same text CTA as "+ Add tag" (HOLODEX-490
							     replaced the handoff's dashed pill); opens the same dialog as the pencil,
							     which starts on Custom when nothing is on offer. -->
							<button
								type="button"
								onclick={() => (overviewEditOpen = true)}
								class="btn-quiet px-3 py-1.5 text-sm">+ Add overview</button
							>
						{/if}
					</section>
				{/if}

				{#if isOwner || video.tags?.length}
					<!-- id="field-genres": resolved genres materialize into Tag rows, so the
					     completeness queue's #field-genres deep link lands here now that the
					     Metadata list no longer carries a Genres row. -->
					<section id="field-genres" class="space-y-1.5">
						<h2 class="text-xs uppercase tracking-wide text-muted">Tags</h2>
						<div class="flex flex-wrap items-center gap-2">
							{#each tagChips as t (t.id)}
								<TagLinkChip tag={t} busy={tagBusy} onremove={isOwner ? removeTag : undefined} />
							{/each}

							{#if isOwner}
								{#if tagAddOpen}
									<form onsubmit={submitTagAdd} class="inline-flex items-center gap-2">
										<TagAddInput
											bind:this={tagInput}
											bind:value={tagAddValue}
											exclude={tagIds}
											onadd={addTag}
											onclose={closeTagAdd}
										/>
										<button type="submit" disabled={tagBusy} class="btn-accent px-3 py-1.5 text-sm">Add</button>
										<button type="button" onclick={closeTagAdd} disabled={tagBusy} class="btn-quiet px-3 py-1.5 text-sm">
											Done
										</button>
									</form>
								{:else}
									<button
										type="button"
										bind:this={tagAddButton}
										onclick={openTagAdd}
										class="btn-quiet px-3 py-1.5 text-sm">+ Add tag</button
									>
								{/if}
							{/if}
						</div>

						{#if tagNearMiss}
							<!-- Non-blocking near-miss nudge (F43 P1-5, verbatim copy from /tags'
							     actionNearMiss card) — the attach already succeeded; this only offers
							     to consolidate onto the look-alike instead. -->
							<div class="flex flex-wrap items-center gap-2 rounded-theme border border-rule bg-surface-2 px-3 py-2">
								<p class="text-sm text-ink">
									Looks a lot like <span class="font-semibold">{tagNearMiss.name}</span>
									({videoCount(tagNearMiss.video_count ?? 0)}) — use that instead?
								</p>
								<button
									type="button"
									onclick={useTagNearMiss}
									disabled={tagBusy}
									class="btn-accent px-3 py-1.5 text-sm"
								>
									Use existing
								</button>
								<button type="button" onclick={dismissTagNearMiss} disabled={tagBusy} class="btn-ghost px-3 py-1.5 text-sm">
									Add as new anyway
								</button>
							</div>
						{/if}
						{#if tagError}
							<p class="text-sm text-warn">{tagError}</p>
						{/if}
					</section>
				{/if}

				<!-- Playlists (F69 P0-7, design handoff §3): content for everyone (a visitor
				     sees the public memberships), the picker for the owner. Chips are plain
				     links — removal is the picker's or the playlist page's job. The row wraps
				     trigger + panel so use:dismissable counts both as inside. -->
				{#if isOwner || playlists.length}
					<section
						id="field-playlists"
						class="space-y-1.5"
						use:dismissable={{ enabled: pickerOpen, inside: '#field-playlists', onclose: () => (pickerOpen = false) }}
					>
						<h2 class="text-xs uppercase tracking-wide text-muted">Playlists</h2>
						<div class="flex flex-wrap items-center gap-2">
							{#each playlists as p (p.id)}
								<a
									href={`/playlists/${p.id}`}
									class="rounded-full border border-rule bg-surface-2 px-2.5 py-1 text-sm text-ink hover:text-accent focus-visible:text-accent"
								>
									{p.name}
								</a>
							{/each}
							{#if isOwner}
								<button
									type="button"
									onclick={() => (pickerOpen = !pickerOpen)}
									aria-expanded={pickerOpen}
									class="btn-quiet px-3 py-1.5 text-sm"
								>
									+ Add to playlist
								</button>
							{/if}
						</div>
						{#if isOwner && pickerOpen}
							<PlaylistPicker videoId={id} members={playlists} onchange={(m) => (playlists = m)} />
						{/if}
					</section>
				{/if}

				<!-- Films + People (HOLODEX-328, docs/design/media-detail-films-people-handoff.md).
				     One rule drives all four link states: a section renders its heading and tiles only
				     when it has content, an empty side degrades to a bare "+ Add …" text CTA with no
				     heading and no dashed box, and the two stack vertically unless BOTH are populated
				     -- only then do they sit side by side, at equal tile size. Order is always Films
				     then People. A visitor with neither linked gets nothing at all: every branch is
				     gated on real content or on an owner-only CTA. -->
				{#snippet filmsSection()}
					<!-- Films (F56, design handoff §3a): poster-tile chips mirroring the People grid,
					     not Studio's read-only pills — film_videos is many-to-many like video_people. -->
					<section class="space-y-1.5">
						<h2 class="text-xs uppercase tracking-wide text-muted">Films</h2>
						<ul class="flex flex-wrap gap-3">
							{#each films as f (f.film_id)}
								<!-- The scene number rides the poster as a corner pill (HOLODEX-328), the same
								     shape and vocabulary as the film detail page's Scenes grid
								     (video/VideoCard.svelte): "#N" for a numbered scene, a dim em-dash for an
								     unnumbered one, a dim "Full" for a full-film link. It replaces the old
								     below-poster badge block, which is what made a film chip taller than a
								     person chip. Owner-editable except on a full film, which carries no scene
								     number to edit (HOLODEX-326) -- and, exactly as VideoCard does it, the
								     non-editable case is a pointer-events-none <span> so a click falls through
								     to the <a> beneath and navigates instead of dying on the badge.

								     The dim variant is `bg-bg` (an opaque token), as VideoCard's is since
								     HOLODEX-330: a translucent `bg-black/70` lets the light `bg-logo-plate`
								     poster bleed through and drags text-muted to a measured ~2.9:1 in
								     Cinémathèque -- an AA failure on 10px text. Opaque restores it. -->
								{@const editable = isOwner && !f.is_full_film}
								{@const dimPill = f.is_full_film || f.scene_number === null}
								{#snippet filmPoster()}
									<!-- The film's own poster when it has one, monogram plate otherwise —
									     same served URL the film detail page uses, so the two agree on
									     which image wins for a film carrying both an upload and a
									     provider poster. `cover` (not the film header's `contain`) matches
									     the People chips this row sits beside: at chip size, letterboxing
									     an almost-2:3 source against the plate reads as a bug. -->
									<div
										class="flex aspect-[2/3] items-center justify-center overflow-hidden rounded-theme bg-logo-plate transition group-hover:opacity-90"
									>
										{#if f.poster_url}
											<img src={f.poster_url} alt="" loading="lazy" class="h-full w-full object-cover" />
										{:else}
											<span class="font-display text-lg font-semibold text-logo-plate-ink" aria-hidden="true"
												>{monogram(f.film_name)}</span
											>
										{/if}
									</div>
								{/snippet}
								<!-- Remove docks top-LEFT here, unlike People's top-right (HOLODEX-328):
								     the scene pill owns the top-right corner the Scenes grid trained the
								     eye to check. The two only share the tile while it is hovered or
								     focused, since remove stays inside .curation-actions. -->
								<PosterTile
									href={`/films/${f.film_id}`}
									name={f.film_name}
									poster={filmPoster}
									onRemove={isOwner ? () => removeFilm(f) : undefined}
									busy={filmBusyKey === f.film_id}
									removeSide="left"
								>
									<!-- `role` is semantically redundant on a real <button>, but svelte-check cannot
									     see what <svelte:element> resolves to and fails a11y without it. Keep it. -->
									<svelte:element
										this={editable ? 'button' : 'span'}
										type={editable ? 'button' : undefined}
										role={editable ? 'button' : undefined}
										onclick={editable ? () => (editingSceneFilm = f) : undefined}
										aria-label={editable ? `Edit scene number in ${f.film_name}` : undefined}
										class="absolute right-1.5 top-1.5 z-[2] rounded-theme px-1.5 py-0.5 text-[10px] font-semibold shadow-xs ring-1 ring-black/20 {editable
											? 'hover:ring-accent focus-visible:ring-accent'
											: 'pointer-events-none'} {dimPill ? 'bg-bg text-muted' : 'bg-accent text-accent-ink'}"
									>
										{sceneBadgeLabel(f.scene_number, f.is_full_film)}
									</svelte:element>
								</PosterTile>
							{/each}
							{#if isOwner}
								<li class="w-20 shrink-0">
									<button
										type="button"
										aria-haspopup="dialog"
										onclick={() => (filmAttachOpen = true)}
										class="flex aspect-[2/3] w-full flex-col items-center justify-center gap-1 rounded-theme border border-dashed border-rule text-muted hover:border-accent hover:text-accent"
									>
										<span class="text-2xl leading-none">+</span>
										<!-- "Add", not "Attach": the same affordance as the empty "+ Add film" CTA
										     and PersonPicker's "Add person" tile, at tile density (HOLODEX-328 §1). -->
										<span class="text-xs">Add film</span>
									</button>
								</li>
							{/if}
						</ul>
						{#if filmRemoveError}
							<p class="text-sm text-warn" aria-live="polite">{filmRemoveError}</p>
						{/if}
					</section>
				{/snippet}
				{#snippet addFilmCta()}
					<!-- Matches PersonPicker's empty-grid CTA exactly (btn-quiet, same size): the two
					     are the same affordance for the same kind of nothing and must not look like two
					     different ones, which is what the old dashed-box-vs-text-link split did. -->
					<button type="button" aria-haspopup="dialog" onclick={() => (filmAttachOpen = true)} class="btn-quiet px-3 py-1.5 text-sm">
						+ Add film
					</button>
				{/snippet}
				{#snippet peopleSection()}
					<!-- id="field-actors": the actors facet's deep link. Rendered in exactly one branch
					     below, so the id is never duplicated. PeopleGrid itself collapses to the bare
					     "+ Add person" CTA (no heading) when the grid is empty. -->
					<div id="field-actors" class="min-w-0">
						<PeopleGrid
							title="People"
							people={video?.people ?? []}
							{isOwner}
							attach={attachPerson}
							detach={detachPerson}
							bind:busyKey={personBusyKey}
							onRemove={removeGridPerson}
							removeError={personRemoveError}
						/>
					</div>
				{/snippet}

				{#if layout.row === 'side-by-side'}
					<div class="flex items-start gap-6">
						<div class="max-w-[50%] flex-none">{@render filmsSection()}</div>
						<div class="min-w-0 flex-1">{@render peopleSection()}</div>
					</div>
				{:else if layout.row !== 'hidden'}
					<!-- Stacked, except when BOTH sides are just a CTA: two bare text buttons share one
					     line rather than burning two rows on a video that links nothing yet. -->
					<div class={layout.row === 'inline-ctas' ? 'flex flex-wrap items-center gap-4' : 'space-y-4'}>
						{#if layout.films === 'section'}
							{@render filmsSection()}
						{:else if layout.films === 'cta'}
							{@render addFilmCta()}
						{/if}
						{#if layout.people !== 'hidden'}
							{@render peopleSection()}
						{/if}
					</div>
				{/if}

				{#if personConflict}
					{@const conflict = personConflict}
					<CollisionOfferCard
						video={conflict}
						busy={personCollisionBusy}
						error={personCollisionError}
						onviewexisting={() => goto(`/media/${conflict.id}`)}
						onsaveanyway={() => savePersonAnyway(resolvePersonConflict)}
						oncancel={resolvePersonConflict}
					/>
				{/if}

				<!-- Metadata section (F27): resolved fields (merged file + enrichment) with
				     enrichment controls and writeback inline in the header. Falls back to
				     file-only fields when no resolver output is present. Visitors see the
				     values (HOLODEX-363, reversing media-detail-reorder's owner-only gate):
				     every control inside is already gated on isOwner individually, so
				     un-gating the section exposes the values and nothing else. -->
				{#if isOwner || metadataFieldCount > 0}
					<section class="space-y-1.5">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<div class="flex items-baseline gap-2">
								<h2 class="text-xs uppercase tracking-wide text-muted">Metadata</h2>
								<span class="text-xs text-muted">{metadataFieldCount} field{metadataFieldCount === 1 ? '' : 's'}</span>
							</div>
							<div class="flex flex-wrap items-center gap-2" role="toolbar" aria-label="Metadata actions">
								{#if isOwner}
									{#if !videoProviders.length && sourcesLoaded}
										<NoProviderHint />
									{/if}
									<!-- HOLODEX-220 Part A: provider status collapses to one summary whose
									     popover holds the per-provider exceptions, and the one-shot extras ride
									     its footer. Extraction stays ghost text, never chip chrome (ADR-090 D2).
									     With no provider configured the trigger reads "More" and holds only them. -->
									<EnrichSourcesSummary
										providers={videoProviders}
										linked={(p) => enrichedByProvider.has(p)}
										syncedAt={(p) =>
											enrichedByProvider
												.get(p)
												?.map((f) => f.fetched_at ?? '')
												.reduce((a, b) => (b > a ? b : a), '') || undefined}
										busy={enrichBusy}
										syncing={refreshing}
										onenrich={openPicker}
										onrefresh={refreshProvider}
										onclear={clearProvider}
									>
										{#snippet footer()}
											<button
												onclick={runExtract}
												disabled={extracting}
												title="Read this file's name for metadata (title, studio, people, year)"
												class="btn-quiet rounded-theme px-3 py-1.5 text-left text-xs"
											>
												{extracting ? 'Extracting…' : 'Extract from filename'}
											</button>
										{/snippet}
									</EnrichSourcesSummary>
									<!-- The one sync verb: re-extract the file and re-enrich every linked
									     provider (F31). It is a strict superset of the retired "Refresh all",
									     so it takes that control's hotkey. -->
									<button
										use:hotkey={'e'}
										onclick={refreshMetadata}
										disabled={refreshing}
										title="Re-read the file and re-pull every linked provider"
										class="btn-quiet flex items-center gap-1 rounded-theme px-2 py-0.5 text-xs"
									>
										<svg
											class="h-3.5 w-3.5 {refreshing ? 'animate-spin' : ''}"
											fill="currentColor"
											viewBox="0 0 24 24"
											aria-hidden="true"
										>
											<path
												d="M17.65 6.35A7.96 7.96 0 0 0 12 4a8 8 0 1 0 7.74 10h-2.08A6 6 0 1 1 12 6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z"
											/>
										</svg>
										{refreshing ? 'Syncing…' : 'Sync'}
									</button>
								{/if}
								{#if canWriteback}
									<!-- Writeback badges (ADR-091, HOLODEX-323, spec R2.3): sit beside the write
									     action they're all about, not the section label — see the design
									     handoff. The out-of-sync count rides the write button (HOLODEX-220) and is
									     never hidden by pending/failed (R2.4/RD6) — the file genuinely still
									     differs until a queued write lands, and a write can sit behind a
									     large batch. Pending/failed are events (filled). RD5 clears a
									     video's failed row only when a NEW write is submitted through this
									     dialog — merge propagation, tag sync, and film-studio cascade
									     enqueue via Queue.Enqueue/EnqueueMany directly and don't clear a
									     prior failure first, so pending and failed CAN coexist for one video
									     (TestGetVideoWritebackStatus asserts exactly this). The badge favors
									     pending here since a write is actively in flight; the failed-detail
									     line below is gated on `!pending` too, so a stale failure's Retry/
									     Dismiss never renders next to an unrelated write that's already
									     running. No counts anywhere here — the write is atomic per job
									     (RD1/RD4). -->
									{#if writebackStatus.pending}
										<span
											class="inline-flex items-center gap-1 rounded-full bg-accent px-2 py-0.5 text-[0.65rem] text-accent-ink"
											aria-live="polite"
										>
											<svg class="h-3 w-3 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
												<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
												<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v4a4 4 0 00-4 4H4z" />
											</svg>
											writing to file
										</span>
									{:else if writebackStatus.failed}
										<span class="inline-flex items-center gap-1 rounded-full bg-warn px-2 py-0.5 text-[0.65rem] text-warn-ink">
											<svg class="h-3 w-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
												<path stroke-linecap="round" stroke-linejoin="round" d="M12 9v4m0 4h.01M10.29 3.86L1.82 18a1 1 0 00.86 1.5h18.64a1 1 0 00.86-1.5L13.71 3.86a1 1 0 00-1.72 0z" />
											</svg>
											couldn't write
										</span>
									{/if}
									<!-- The page's one primary action (HOLODEX-220 Part A): solid accent and a
									     count of the fields that differ from the file, which replaces the old
									     "out of sync" pill. With nothing to write it stays, demoted to quiet. -->
									<button
										use:hotkey={'f'}
										onclick={() => (writebackOpen = true)}
										class="flex items-center gap-1 rounded-theme px-2 py-0.5 text-xs {outOfSyncN > 0
											? 'bg-accent font-medium text-accent-ink'
											: 'btn-quiet'}"
										title="Write decided field values to the file tags"
									>
										<svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3v13m0 0l-4-4m4 4l4-4M5 20h14"/></svg>
										{outOfSyncN > 0 ? `Write ${outOfSyncN} change${outOfSyncN === 1 ? '' : 's'}` : 'Write to file'}
									</button>
								{/if}
								{#if isOwner}
									<button
										type="button"
										onclick={() => (metadataExpanded = !metadataExpanded)}
										aria-expanded={metadataExpanded}
										aria-controls="metadata-fields"
										aria-label={metadataExpanded ? 'Hide metadata fields' : 'Show metadata fields'}
										title={metadataExpanded ? 'Hide fields' : 'Show fields'}
										class="btn-quiet flex h-7 w-7 shrink-0 items-center justify-center rounded-theme hover:bg-surface-2"
									>
										<svg
											class="h-4 w-4 transition-transform duration-200 motion-reduce:transition-none"
											class:rotate-180={metadataExpanded}
											viewBox="0 0 24 24"
											fill="none"
											stroke="currentColor"
											stroke-width="2"
											aria-hidden="true"
										>
											<path stroke-linecap="round" stroke-linejoin="round" d="M6 9l6 6 6-6" />
										</svg>
									</button>
								{/if}
							</div>
						</div>
						{#if canWriteback && writebackStatus.failed && !writebackStatus.pending}
							<!-- Failed-writeback detail line (spec R3.2): job-level, not per-field — the
							     write is one exiftool/mkvpropedit invocation, so it lands whole or not at
							     all (RD4). Persists until retried or dismissed (R3.1) — a failure that
							     cleared itself would break "absence means nothing to report" everywhere
							     else on this page. The extra `!pending` guard matters because pending and
							     failed CAN coexist for one video (see the badge block's comment above) —
							     without it, a stale failure's Retry/Dismiss controls would render right
							     next to an unrelated write that's already in flight, inviting the owner to
							     "retry" a write that isn't the one failing. -->

							<p class="flex flex-wrap items-center gap-2 text-xs text-warn" aria-live="polite">
								{#if writebackStatus.error?.startsWith('writeback_unsupported_container')}
									<!-- HOLODEX-479: a fragmented MP4 is refused before exiftool runs, and
									     Retry fails the same way until the file itself is remuxed — so say
									     what the file needs, not the raw refusal string. -->
									<span
										>This file is a fragmented MP4, which can't be tagged in place. Remux it,
										replace the file, then retry:
										<code class="font-mono text-ink wrap-anywhere"
											>ffmpeg -i in.mp4 -map 0 -c copy -movflags +faststart out.mp4</code
										></span
									>
								{:else}
									<span
										>{writebackStatus.error ||
											"Couldn't write to the file — it may be locked or read-only."}</span
									>
								{/if}
								<button
									onclick={retryWriteback}
									disabled={writebackAction !== null}
									class="text-accent underline hover:no-underline disabled:cursor-not-allowed"
								>
									{writebackAction === 'retry' ? 'Retrying…' : 'Retry'}
								</button>
								<button
									onclick={dismissWriteback}
									disabled={writebackAction !== null}
									class="text-muted underline hover:no-underline disabled:cursor-not-allowed"
								>
									{writebackAction === 'dismiss' ? 'Dismissing…' : 'Dismiss'}
								</button>
							</p>
							{#if writebackActionError}
								<p class="text-xs text-warn" aria-live="polite">{writebackActionError}</p>
							{/if}
						{/if}
						{#if extractPanelVisible}
							<!-- ADR-090 layer 1 at entity scope: adoption only — the filename value against the
							     file's own tag. A provider's competing value never appears here; that is layer
							     2's question and the SourceBadge chip row below already owns it. -->
							<section class="rounded-theme border border-rule bg-surface" aria-labelledby="extract-panel-heading">
								<div class="flex flex-wrap items-baseline justify-between gap-2 px-3 pb-1.5 pt-2.5">
									<h3 id="extract-panel-heading" class="text-xs font-medium text-ink">
										From filename{#if extractSorted.length}<span class="text-muted"> · {extractSorted.length} to review</span>{/if}
									</h3>
									<button onclick={runExtract} disabled={extracting} class="btn-quiet px-2 py-0.5 text-xs">
										{extracting ? 'Extracting…' : 'Re-extract'}
									</button>
								</div>
								{#if video}
									<p class="truncate px-3 pb-2 text-xs text-muted" title={video.file_path}>{video.file_path}</p>
								{/if}

								<!-- A failed write must not take the rest of the panel with it: the remaining rows
								     are still pending and actionable, so the error sits above them rather than
								     replacing the chain (which stranded them until a full Re-extract). -->
								{#if extractError}
									<p class="border-t border-rule px-3 py-2 text-xs text-warn" role="alert">{extractError}</p>
								{/if}
								{#if extractApplying}
									<p class="border-t border-rule px-3 py-2 text-xs text-muted" aria-live="polite">
										Written to the file — waiting for it to be read back…
									</p>
								{:else if extractSorted.length === 0}
									<!-- F48.6l: "no pattern matched" and "matched, nothing to review" are different
									     outcomes and must read differently. Never an empty panel, never a zero count. -->
									<p class="border-t border-rule px-3 py-2 text-xs text-muted" aria-live="polite">
										{#if !extractRun?.matched}
											No filename pattern matched this file.
										{:else}
											Nothing needs review — matched values are in the list below.
										{/if}
									</p>
								{:else}
									{#each extractSorted as row (row.id)}
										<ExtractionQueueRow
											{row}
											fieldLabel={extractLabel(row.field_key)}
											isEntityField={isEntityField(row.field_key)}
											staged={extractStaged[row.id]}
											onstage={(action, value) => (extractStaged = stagePick(extractStaged, row.id, action, value))}
											onunstage={() => (extractStaged = unstagePick(extractStaged, row.id))}
											resolveTag={() => api.resolveExtractionReview(row.id, 'tag')}
											dismiss={() => api.dismissExtractionReview(row.id)}
											onhandled={() => dropExtractRow(row.id)}
										/>
									{/each}
									<div class="flex flex-wrap items-center justify-between gap-2 border-t border-rule px-3 py-2">
										<p class="text-xs text-muted" aria-live="polite">{extractStagedCount} staged · nothing written yet</p>
										<div class="flex items-center gap-2">
											<button onclick={() => (extractStaged = {})} disabled={extractStagedCount === 0} class="btn-quiet px-2 py-0.5 text-xs">
												Clear
											</button>
											<button onclick={() => (extractPreviewOpen = true)} disabled={extractStagedCount === 0} class="btn-accent px-2.5 py-1 text-xs">
												Review &amp; write {extractStagedCount}
											</button>
										</div>
									</div>
								{/if}
							</section>
						{/if}
						<!-- Live regions render unconditionally, empty when idle: a region created in
						     the same tick as its text is not announced by most screen readers. -->
						<p class="text-xs text-warn empty:hidden" role="alert">{enrichError}</p>
						{#if enrichStatus.text}
							<p class="text-xs text-muted" aria-live="polite">{enrichStatus.text}</p>
						{/if}
						{#if writtenBackProvider}
							<p class="text-xs text-warn" aria-live="polite">
								Values from {writtenBackProvider} were also written into this file earlier, so the file
								still carries them. To undo that write, revert its batch under
								<a href="/owner/status" class="text-accent hover:underline">Status → Recent jobs → Log</a>.
							</p>
						{/if}
						<p
							class="text-xs empty:hidden {refreshStatus?.tone === 'warn' ? 'text-warn' : 'text-muted'}"
							aria-live="polite"
						>{refreshStatus?.text ?? ''}</p>
						<!-- The fold covers the field list only: Refresh / Extract / provider chips /
						     writeback stay reachable while collapsed, and the extraction review panel
						     above stays visible because it is transient work waiting on the owner. -->
						<div
							id="metadata-fields"
							class="overflow-hidden transition-[max-height] duration-200 ease-out motion-reduce:transition-none"
							style="max-height: {metadataListOpen ? '6000px' : '0px'}"
							inert={!metadataListOpen}
						>
						{#if visibleResolved.length || extraFields.length || deepLinkedMissing}
						<dl class="field-grid gap-3 rounded-theme border border-rule bg-surface p-4 text-sm">
							<!-- One row's markup, shared by the listed rows and the folded file-matching ones. -->
							{#snippet fieldRow(f: ResolvedField)}
								{@const winnerProvider = f.winning_source && !f.winning_source.startsWith('file:') ? f.winning_source.split(':')[0] : ''}
								{#if f.display === 'image_url'}
									<div class="col-span-full" id={`field-${f.canonical}`}>
										<dt class="mb-1 text-muted">{f.label}:</dt>
										<dd>
											<img
												src={f.values[0]}
												alt={f.label}
												class="max-h-64 rounded-theme border border-rule object-contain"
											/>
										</dd>
										{#if winnerProvider}<ProvenanceBadge provider={winnerProvider} label={winnerProvider} />{/if}
									</div>
								{:else if f.display === 'long_text'}
									<div class="col-span-full" id={`field-${f.canonical}`}>
										<dt class="inline text-muted">{f.label}:</dt>
										{#if isReplaceField(f) && isOwner}
											<dd class="mt-1 block leading-relaxed">
												<SourceBadge field={f} decide={(s, mv) => decideField(f.canonical, s, mv)} />
											</dd>
										{:else if f.values[0]?.trim()}
											<dd class="mt-1 block leading-relaxed text-ink">{f.values[0]}</dd>
											{#if winnerProvider}<ProvenanceBadge provider={winnerProvider} label={winnerProvider} />{/if}
										{/if}
									</div>
								{:else if f.display === 'url'}
									<div id={`field-${f.canonical}`}>
										<dt class="inline text-muted">{f.label}:</dt>
										<!-- HOLODEX-137: provider icon + host in the link folds in provenance. -->
										<dd class="inline"><UrlValueList values={f.values} provider={winnerProvider} /></dd>
									</div>
								{:else}
									<!-- Curatable text/set field (F30): per-value chips with provenance,
									     edit/remove/no-write, and an add affordance for set fields. -->
									<div id={`field-${f.canonical}`}>
										<dt class="mb-1 text-muted">{f.label}:</dt>
										<dd>
											{#if isReplaceField(f) && isOwner}
												<!-- Tier-2 replace field (F56): SourceBadge — collapsed
												     ProvenanceBadge at rest, click-to-expand chip row + Confirm/
												     Cancel. Merge fields and the visitor view keep the F30
												     CurationFieldRow read-only render. -->
												<SourceBadge field={f} decide={(s, mv) => decideField(f.canonical, s, mv)} />
											{:else}
												<CurationFieldRow
													field={f}
													videoId={id}
													{isOwner}
													people={video?.people ?? []}
													personStyle={f.canonical === 'actors' || f.canonical === 'director'}
													onchanged={reloadDetail}
												/>
											{/if}
										</dd>
									</div>
								{/if}
								<PromotedFieldEdit {isOwner} field={f} entityType="video" entityNoun="videos" onchanged={reloadDetail} />
							{/snippet}
							{#each listedResolved as f (f.canonical)}
								{@render fieldRow(f)}
							{/each}
							{#if matchingResolved.length}
								<!-- HOLODEX-220 Part B: fields with nothing to decide fold into one line naming them.
								     A #field-* deep link to one of them opens it (expandDeepLinkedField). -->
								<div class="col-span-full">
									<dt class="sr-only">Fields that match the file</dt>
									<dd>
										<button
											type="button"
											onclick={() => (showMatching = !showMatching)}
											aria-expanded={showMatching}
											class="text-left text-xs text-muted hover:text-ink"
										>
											{showMatching ? '▾' : '▸'} {matchingResolved.map((m) => m.label).join(' · ')} — {matchingResolved.length === 1 ? 'matches' : 'all match'} the file
										</button>
									</dd>
								</div>
								{#if showMatching}
									{#each matchingResolved as f (f.canonical)}
										{@render fieldRow(f)}
									{/each}
								{/if}
							{/if}
							{#if deepLinkedMissing}
								{@const df = deepLinkedMissing}
								<!-- Empty, deep-linked replace field (see deepLinkedMissing): the same row shape
								     as the default branch above, with nothing to show but the badge. -->
								<div id={`field-${df.canonical}`}>
									<dt class="mb-1 text-muted">{df.label}:</dt>
									<dd>
										<SourceBadge field={df} decide={(s, mv) => decideField(df.canonical, s, mv)} />
									</dd>
								</div>
							{/if}

							<!-- F39 (ADR-056): display-only auto-registered non-canonical fields. -->
							<AutoFieldRows
								fields={extraFields}
								{isOwner}
								entityType="video"
								entityNoun="videos"
								onchanged={reloadDetail}
							/>
						</dl>
						{:else if !resolved.length && fields.length}
						<dl class="field-grid gap-2 rounded-theme border border-rule bg-surface p-4 text-sm">
							{#each fields as f (f.canonical)}
								<div>
									<dt class="inline text-muted">{f.label}:</dt>
									<dd class="inline">{f.values.join(', ')}</dd>
								</div>
							{/each}
						</dl>
						{:else}
						<p class="rounded-theme border border-rule bg-surface px-4 py-3 text-sm text-muted">
							No metadata extracted yet.
						</p>
						{/if}
						</div>
					</section>
				{/if}

				<!-- Owner-only Maintenance block (F77, docs/design/video-file-maintenance-handoff.md):
				     repairs to the file's picture and its derived images, apart from Manage's
				     deletes. Labelled rows: the still thumbnail, the hover montage (F83,
				     moving-thumbnails-handoff.md), then the File row's operations (flip, trim),
				     where aspect-ratio operations will stack. While a job runs its buttons are
				     replaced, not disabled, by the status pill. -->
				{#if isOwner}
					<section class="space-y-3 border-t border-rule pt-4" aria-labelledby="maintenance-heading">
						<h2 id="maintenance-heading" class="text-xs uppercase tracking-wide text-muted">Maintenance</h2>
						<div class="flex flex-wrap items-start gap-x-3 gap-y-2">
							<span class="w-28 shrink-0 pt-1.5 text-sm text-muted">Thumbnail</span>
							<button
								type="button"
								onclick={openFramePicker}
								disabled={regenerating || savingFrame}
								class="btn-ghost rounded-theme px-3 py-1.5 text-sm"
							>
								{thumbnailButtonLabel({ savingFrame, regenerating })}
							</button>
						</div>
						{#if video && framePickerAt !== null}
							<ThumbnailFramePicker
								src={api.streamURL(video.id, streamVersion)}
								currentSrc={video.poster_url ? api.thumbnailReload(video.poster_url, thumbVersion) : undefined}
								startAt={framePickerAt}
								onuse={useFrame}
								onreset={resetToAutomatic}
								onclose={() => (framePickerAt = null)}
							/>
						{/if}
						{#if video}
							<MontageStatus videoId={video.id} />
						{/if}
						<div class="flex flex-wrap items-start gap-x-3 gap-y-2">
						<span class="w-28 shrink-0 pt-1.5 text-sm text-muted">File</span>
						<div class="flex flex-col items-start gap-2" aria-live="polite">
							{#if maintenance.pending}
								<span
									class="inline-flex items-center gap-1 rounded-full bg-accent px-2 py-0.5 text-[0.65rem] text-accent-ink"
								>
									<svg class="h-3 w-3 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
										<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
										<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v4a4 4 0 00-4 4H4z" />
									</svg>
									{pillLabel(maintenance.op, maintenance.running)}
								</span>
								<p class="text-xs text-muted">
									{#if maintenance.started_at}Started {clockTime(maintenance.started_at)}.{/if} You can leave this page.
								</p>
							{:else}
								{#if maintenance.held}
									<div class="rounded-theme border border-rule bg-surface px-3 py-2 text-sm text-ink">
										<p>
											{heldVerb(maintenance.held.op)} {shortDate(maintenance.held.created_at)}. Original kept until
											{shortDate(maintenance.held.expires_at)}, then deleted.
										</p>
										{#if maintenance.trim?.mode === 'replace' && skippedCopy(maintenance.trim.skipped)}
											<p class="mt-1 text-xs text-muted">{skippedCopy(maintenance.trim.skipped)}</p>
										{/if}
										<div class="mt-2 flex flex-wrap gap-2">
											<button
												type="button"
												class="btn-ghost rounded-theme px-3 py-1.5 text-sm text-ink"
												onclick={() => ((maintError = ''), (maintDialog = 'keep'))}>Keep change</button
											>
											<button
												type="button"
												class="btn-quiet px-3 py-1.5 text-sm"
												onclick={() => ((maintError = ''), (maintDialog = 'restore'))}>Restore original</button
											>
										</div>
									</div>
								{/if}
								{#if maintenance.trim?.mode === 'edition'}
									<div class="rounded-theme border border-rule bg-surface px-3 py-2 text-sm text-ink">
										<p>Saved as the {maintenance.trim.edition_name} edition.</p>
										<p class="mt-1 text-xs text-muted">{editionOutcomeCopy(maintenance.trim.skipped)}</p>
										<div class="mt-2 flex flex-wrap gap-3 text-sm">
											{#if maintenance.trim.edition_video_id}
												<a href={`/media/${maintenance.trim.edition_video_id}`} class="text-accent underline hover:no-underline">Open edition</a>
											{/if}
											<button
												type="button"
												onclick={dismissTrimOutcome}
												disabled={trimDismissing}
												class="text-muted underline hover:no-underline disabled:cursor-not-allowed"
											>
												{trimDismissing ? 'Dismissing…' : 'Dismiss'}
											</button>
										</div>
									</div>
								{/if}
								{#if maintenance.failed}
									<p class="flex flex-wrap items-center gap-2 text-xs text-warn">
										<span>{failureCopy(maintenance.op, maintenance.error)}</span>
										<button
											type="button"
											onclick={() => runMaintAction('retry')}
											disabled={maintAction !== null}
											class="text-accent underline hover:no-underline disabled:cursor-not-allowed"
										>
											{maintAction === 'retry' ? 'Retrying…' : 'Retry'}
										</button>
										<button
											type="button"
											onclick={() => runMaintAction('dismiss')}
											disabled={maintAction !== null}
											class="text-muted underline hover:no-underline disabled:cursor-not-allowed"
										>
											{maintAction === 'dismiss' ? 'Dismissing…' : 'Dismiss'}
										</button>
									</p>
								{/if}
								{#if maintActionError}
									<p class="text-xs text-warn">{maintActionError}</p>
								{/if}
								<div class="flex flex-wrap gap-2">
								<button
									type="button"
									onclick={openFlip}
									class="btn-ghost inline-flex items-center gap-1.5 rounded-theme px-3 py-1.5 text-sm"
								>
									<svg class="h-4 w-4" viewBox="0 0 18 16" aria-hidden="true">
										<path d="M7 2 L7 14 L1 14 Z" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round" />
										<path d="M11 2 L11 14 L17 14 Z" fill="currentColor" />
										<line x1="9" y1="0" x2="9" y2="16" stroke="currentColor" stroke-width="1" stroke-dasharray="2 2" />
									</svg>
									Flip horizontally…
								</button>
								<button type="button" onclick={openTrim} class="btn-ghost rounded-theme px-3 py-1.5 text-sm">Trim…</button>
								</div>
							{/if}
							{#if maintenance.trimmed_from}
								<p class="text-xs text-muted">
									Trimmed from
									<a href={`/media/${maintenance.trimmed_from.video_id}`} class="text-accent underline hover:no-underline">{maintenance.trimmed_from.title}</a>
								</p>
							{/if}
						</div>
						</div>
						{#if video && trimVideoId === video.id}
							<TrimPicker
								src={api.streamURL(video.id, streamVersion)}
								filename={fileName(video.file_path)}
								preflight={(t) => api.trimPreflight(id, t)}
								onconfirm={confirmTrim}
								onclose={() => (trimVideoId = null)}
							/>
						{/if}
						<!-- F86: re-keyed on the held original, which blocks a rename while it lasts. -->
						{#key maintenance.held?.expires_at}
							<FileNameRow videoId={video.id} heldUntil={maintenance.held?.expires_at} refresh={detailVersion} />
						{/key}
					</section>
				{/if}

				<!-- Owner-only Manage block (F24): destructive actions, kept apart from the
				     content and the Back link so a delete is never adjacent to navigation.
				     Effective gate (F29) so visitor view hides it. -->
				{#if isOwner}
					<section class="space-y-2 border-t border-rule pt-4">
						<h2 class="text-xs uppercase tracking-wide text-muted">Manage</h2>
						<!-- Split button (HOLODEX-362, docs/design/manage-split-button-handoff.md). Only
						     the reversible path is on screen at rest; the purge lives behind the chevron
						     and, when revealed, is a SOLID warn fill -- heavier than the outline segment
						     it drops from, never equal to it, which is what the old side-by-side pair got
						     wrong. The default segment stays warn-outlined: moving a file to Trash is
						     still destructive (it leaves the library and purges on a timer), so demoting
						     it to a neutral border would undersell it. Shape is EnrichProviderChips'
						     (inline-flex items-stretch + border-l trigger + an absolutely-positioned
						     role="menu"), with a chevron instead of the overflow glyph because the menu
						     holds a *variant of the action to its left*, not more actions of the same kind. -->
						<div
							class="relative inline-flex items-stretch rounded-theme border border-warn text-sm text-warn"
							data-delete-split
							use:dismissable={{
								enabled: deleteMenuOpen,
								inside: '[data-delete-split]',
								onclose: closeDeleteMenu
							}}
						>
							<button
								type="button"
								onclick={() => openConfirm('soft')}
								class="rounded-theme px-3 py-1.5 hover:bg-warn/10"
							>
								Move to Trash
							</button>
							<button
								type="button"
								bind:this={deleteMenuTrigger}
								onclick={() => (deleteMenuOpen ? closeDeleteMenu() : openDeleteMenu())}
								aria-haspopup="menu"
								aria-expanded={deleteMenuOpen}
								aria-label="More delete options"
								class="inline-flex items-center rounded-theme border-l border-warn px-2 hover:bg-warn/10"
							>
								<svg
									class="h-4 w-4 transition-transform duration-200 motion-reduce:transition-none"
									class:rotate-180={deleteMenuOpen}
									viewBox="0 0 24 24"
									fill="none"
									stroke="currentColor"
									stroke-width="2"
									aria-hidden="true"
								>
									<path stroke-linecap="round" stroke-linejoin="round" d="M6 9l6 6 6-6" />
								</svg>
							</button>
							{#if deleteMenuOpen}
								<div
									role="menu"
									class="absolute left-0 top-full z-10 mt-1 min-w-max rounded-theme border border-rule bg-surface p-1"
								>
									<!-- Ellipsis: this opens a dialog rather than purging on click. The default
									     segment opens one too but keeps its bare label -- an ellipsis on the
									     control owners click most would dilute the signal here. -->
									<button
										type="button"
										role="menuitem"
										bind:this={deleteMenuFirstItem}
										onclick={() => openConfirm('purge')}
										class="block w-full rounded-theme bg-warn px-3 py-1.5 text-left text-warn-ink"
									>
										Delete permanently…
									</button>
								</div>
							{/if}
						</div>
					</section>
				{/if}

				{#if isOwner && completeness}
					{#each completeness.facets as cf (cf.canonical)}
						{#if cf.tier === 'missing' && !canonicalResolved.some((f) => f.canonical === cf.canonical) && !hasPageAnchor(cf.canonical) && deepLinkedMissing?.canonical !== cf.canonical}
							<div id={`field-${cf.canonical}`} class="hidden" aria-hidden="true"></div>
						{/if}
					{/each}
				{/if}

				{#if isOwner}
					<CompletenessPanel {completeness} videoId={id} onchanged={reloadDetail} />
				{/if}
			</div>
			{/if}
		</div>
		</div>

		{#if !loading && !error && video}
		<!-- "More with …" shelves (QW3): person first, then tag. Each self-omits when its
		     block is null or empty, so an item with no siblings shows no rail. A sibling of
		     the capped wrappers, not a child — see the article comment. Leaving the subject
		     column also lifts Tags/Films/People above the shelves in the one-column stack
		     below lg, where the rail follows the subject in DOM order. -->
		{#if related?.person}
			<RelatedShelf
				title={related.person.display_name ?? related.person.name}
				href={`/people/${related.person.id}`}
				items={related.person.items}
				personId={related.person.id}
			/>
		{/if}
		{#if related?.tag}
			<RelatedShelf title={related.tag.name} href={`/tags/${related.tag.id}`} items={related.tag.items} />
		{/if}

		<!-- Owner-only audit group (HOLODEX-363): File, then the Enrichment data disclosures,
		     in that order and never separated. File left the rail because a 320px column is
		     the worst home for a col-span-full file path; here field-grid gets the stage.
		     The wrapper itself is gated, not just its children: an empty div would still
		     collect the article's space-y-6 margin and leave a visitor 24px of dead space. -->
		{#if isOwner}
		<div class="mx-auto max-w-stage space-y-6">
		<section class="space-y-1.5">
			<h2 class="text-xs uppercase tracking-wide text-muted">File</h2>
			<div class="field-grid gap-2 rounded-theme border border-rule bg-surface p-4 text-sm">
			<div><span class="text-muted">File size:</span> {formatBytes(video.file_size)}</div>
			{#if video.container}<div><span class="text-muted">Container:</span> {video.container}</div>{/if}
			{#if video.video_codec}<div><span class="text-muted">Video codec:</span> {video.video_codec}</div>{/if}
			{#if video.audio_codec}<div><span class="text-muted">Audio codec:</span> {video.audio_codec}</div>{/if}
			{#if video.bitrate_kbps}
				<div><span class="text-muted">Bitrate:</span> {formatBitrate(video.bitrate_kbps)}</div>
			{/if}
			<div class="col-span-full truncate" title={video.file_path}>
				<span class="text-muted">Path:</span> {video.file_path}
			</div>
		</div>
		</section>

		<!-- Full width beneath both zones: the raw source payloads (F29), owner-only and
		     kept as an audit view. One disclosure with a source switcher (HOLODEX-97). -->
		<SourceDataDisclosure file={extra} providers={enrichedByProvider} />
		</div>
		{/if}
		{/if}
	</article>

{#if !loading && !error && video}
	{#if extractPreviewOpen}
		<ExtractionPreviewDialog
			items={extractPreviewItems}
			onclose={() => (extractPreviewOpen = false)}
			onsubmitted={onExtractSubmitted}
			resolve={(reviewId, action, value) => api.resolveExtractionReview(reviewId, action, value)}
		/>
	{/if}
	{#if writebackOpen && video}
		<WritebackFormDialog
			fields={resolved}
			videoId={id}
			filePath={video.file_path}
			providers={videoProviders.filter((p) => enrichedByProvider.has(p))}
			writeback={api.writebackMedia}
			decide={async (canonical, source, manualValue, clear) => {
				// `clear`: the dialog's None (HOLODEX-659) — an explicit clear, ADR-120.
				const res = await api.setFieldDecision(
					id,
					canonical,
					clear
						? { source: 'manual', clear: true }
						: { source, ...(source === 'manual' ? { manual_value: manualValue ?? '' } : {}) }
				);
				// ensureDecision doesn't inspect this return value — a collision must throw so
				// submit() aborts before writeback() commits the colliding value to the file
				// (HOLODEX-270 review fix).
				if (res.conflict) {
					throw new Error(collisionMessage(canonical, manualValue, res.conflict));
				}
			}}
			onclose={() => (writebackOpen = false)}
			onenqueued={async () => {
				// Fire-and-forget (ADR-091): the dialog has already closed by the time this
				// fires. One reload picks up the fresh pending writeback_status row (the
				// enqueue commits before the 202 is sent, so it's already visible) plus any
				// decisions ensureDecision() created, and the $effect above takes it from
				// there — polling until the job settles, then reloading again so resolved[]
				// recomputes in_sync against the post-write baseline (ADR-073 D1). Same
				// reason decideField/clearProvider/onApplied reload.
				thumbVersion += 1;
				await reloadDetail();
			}}
		/>
	{/if}

	{#if filmAttachOpen && video}
		<FilmAttachDialog
			videoId={video.id}
			onclose={() => (filmAttachOpen = false)}
			onattached={reloadDetail}
		/>
	{/if}

	{#if editingSceneFilm}
		<EditSceneNumberDialog
			contextLabel={editingSceneFilm.film_name}
			currentScene={editingSceneFilm.scene_number}
			onsave={saveFilmSceneNumber}
			onclose={() => (editingSceneFilm = null)}
		/>
	{/if}

	{#if pickerProvider && video}
		<EnrichPicker
			entityType="video"
			idSearch
			entityName={enrichQueries[pickerProvider] ?? displayTitle}
			provider={pickerProvider}
			resolve={(prov, q, retry) => api.enrichVideoResolve(id, prov, q, retry)}
			apply={(prov, extId) => api.enrichVideoApply(id, prov, extId)}
			dismiss={async (prov) => {
				const res = await api.enrichDismiss('video', id, prov);
				writtenBackProvider = res.written_back ? prov : '';
				return res;
			}}
			autoApply={!pickerRematch}
			onclose={() => (pickerProvider = '')}
			onapplied={onApplied}
		/>
	{/if}

	{#if confirmMode === 'soft'}
		<ConfirmDialog
			title="Move to Trash?"
			confirmLabel="Move to Trash"
			busy={deleteBusy}
			error={deleteError}
			onconfirm={confirmDelete}
			oncancel={() => (confirmMode = null)}
		>
			{#snippet body()}
				<p>
					<span class="font-semibold">{video?.title}</span> will be hidden from your library{graceDays
						? ` and permanently deleted in ${graceDays} ${graceDays === 1 ? 'day' : 'days'}`
						: ''}. You can restore it from Trash{graceDays ? ' until then' : ''}.
				</p>
			{/snippet}
		</ConfirmDialog>
	{:else if confirmMode === 'purge'}
		<ConfirmDialog
			title="Delete permanently?"
			confirmLabel="Delete permanently"
			busy={deleteBusy}
			error={deleteError}
			onconfirm={confirmDelete}
			oncancel={() => (confirmMode = null)}
		>
			{#snippet body()}
				<p>
					<span class="font-semibold">{video?.title}</span> and its file will be
					<span class="font-semibold">permanently removed</span> from disk. This cannot be undone.
				</p>
				<p class="truncate font-mono text-xs text-muted" title={video?.file_path}>{video?.file_path}</p>
			{/snippet}
		</ConfirmDialog>
	{/if}

	{#if maintDialog === 'flip'}
		<!-- Flip confirm (handoff §2 states 4–5). Checking and refused states carry no confirm
		     button: it never appears and then gets pulled away. -->
		{#if preflight?.ok}
			<ConfirmDialog
				title="Flip horizontally?"
				confirmLabel="Flip"
				variant="accent"
				busy={maintBusy}
				error={maintError}
				onconfirm={() => queueMaint('hflip', () => api.flipMedia(id))}
				oncancel={closeMaint}
			>
				{#snippet body()}
					<p>
						The picture in <span class="font-semibold">{fileName(video?.file_path)}</span> is mirrored left to
						right. The video is re-encoded; audio, subtitles, chapters, cover art and every tag are kept as they are.
					</p>
					<p class="text-xs text-muted">
						Needs {formatBytes(preflight!.need_bytes)} free · {formatBytes(preflight!.free_bytes)} available
					</p>
					<p class="text-xs text-muted">
						Original kept until {shortDate(preflight!.expires_at)}, then deleted. Restore it before then.
					</p>
				{/snippet}
			</ConfirmDialog>
		{:else if preflight}
			<ConfirmDialog title="Can't flip this file" cancelLabel="Close" oncancel={closeMaint}>
				{#snippet body()}
					<p>{refusalCopy(preflight!)}</p>
				{/snippet}
			</ConfirmDialog>
		{:else if preflightError}
			<ConfirmDialog title="Can't check this file" cancelLabel="Close" oncancel={closeMaint}>
				{#snippet body()}
					<p>Holodex couldn't read this file to check it. It may be damaged or unreadable.</p>
					<p class="text-xs text-muted">{preflightError}</p>
				{/snippet}
			</ConfirmDialog>
		{:else}
			<ConfirmDialog title="Flip horizontally?" oncancel={closeMaint}>
				{#snippet body()}
					<p class="text-muted">Checking…</p>
				{/snippet}
			</ConfirmDialog>
		{/if}
	{:else if maintDialog === 'keep' && maintenance.held}
		<!-- Keep change (handoff §2 state 7): deletes the only copy of the original. Warn
		     variant; focus starts on Cancel, as for Purge. -->
		<ConfirmDialog
			title="Delete the original?"
			confirmLabel="Delete original"
			busy={maintBusy}
			error={maintError}
			onconfirm={() => queueMaint('discard', () => api.discardOriginal(id))}
			oncancel={closeMaint}
		>
			{#snippet body()}
				<p>
					The original of <span class="font-semibold">{fileName(video?.file_path)}</span> is deleted now instead
					of on {shortDate(maintenance.held!.expires_at)}. You won't be able to restore it.
				</p>
				<p class="truncate font-mono text-xs text-muted" title={video?.file_path}>{video?.file_path}</p>
			{/snippet}
		</ConfirmDialog>
	{:else if maintDialog === 'restore' && maintenance.held}
		<!-- Restore original (handoff §2 state 8). -->
		<ConfirmDialog
			title="Restore the original?"
			confirmLabel="Restore"
			variant="accent"
			busy={maintBusy}
			error={maintError}
			onconfirm={() => queueMaint('restore', () => api.restoreOriginal(id))}
			oncancel={closeMaint}
		>
			{#snippet body()}
				<p>
					<span class="font-semibold">{fileName(video?.file_path)}</span> goes back to how it was before
					{shortDate(maintenance.held!.created_at)}. Tags written to this file since then are undone in the file; the
					library keeps its values.
				</p>
			{/snippet}
		</ConfirmDialog>
	{/if}
{/if}

{#if overviewEditOpen && overviewField}
	<SourceEditModal
		field={overviewField}
		decide={(s, mv) => decideField('overview', s, mv)}
		onclose={() => (overviewEditOpen = false)}
	/>
{/if}
