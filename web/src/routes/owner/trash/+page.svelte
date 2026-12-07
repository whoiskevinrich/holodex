<script lang="ts">
	// Trash view (F24, ADR-037): owner-only list of soft-deleted items, each with
	// Restore (safe — accent) and Delete permanently (destructive — warn, confirmed).
	// A tab under the Owner hub (F35); the /owner gate hides it from non-owners and the
	// API 401s. Tokens only; QA Cinémathèque.
	//
	// F95 (missing-videos-handoff.md) adds, above the list: A, the rule panel (how long a
	// missing video waits before going to Trash, and what the next check will do); B, the
	// held-back videos that carry the owner's work; and on C, the list, a Missing chip on
	// videos that went to Trash with their file already gone (their purge never touches disk).
	import LoadMoreButton from '#lib/components/shared/LoadMoreButton.svelte';
	import { api } from '#lib/api.ts';
	import { activity } from '#lib/activity.svelte.ts';
	import { formatAgo, formatUntil, toMessage } from '#lib/format.ts';
	import { appendUnique, nextPage, QUEUE_PAGE } from '#lib/queuePaging.ts';
	import { heldBackIntro, missingFor, outlookLine } from '#lib/missingVideos.ts';
	import { workSummary } from '#lib/components/duplicates/videoPairs.ts';
	import type { HeldBackEntry, TrashEntry, TrashMissing } from '#lib/types.ts';
	import AsyncState from '#lib/components/shared/AsyncState.svelte';
	import ConfirmDialog from '#lib/components/shared/ConfirmDialog.svelte';

	let items = $state<TrashEntry[]>([]);
	let total = $state(0); // across every page (HOLODEX-587)
	let loading = $state(true);
	let loadingMore = $state(false);
	let error = $state('');
	let rowError = $state(''); // inline failure for a restore/purge action
	let confirm = $state<TrashEntry | null>(null); // item pending a permanent-delete confirm
	let busy = $state(false);

	// F95. `missing` is null when its read failed: the rule panel hides, the rest stays.
	let missing = $state<TrashMissing | null>(null);
	let held = $state<HeldBackEntry[]>([]);
	let heldTotal = $state(0);
	let loadingMoreHeld = $state(false);
	let daysText = $state('');
	let daysError = $state('');
	let saving = $state(false);
	let sending = $state<HeldBackEntry | null>(null); // held-back video pending Send to Trash

	const savedDays = $derived(missing?.days ?? 0);
	const dirty = $derived(daysText.trim() !== String(savedDays));

	async function load() {
		loading = true;
		error = '';
		try {
			const [res] = await Promise.all([api.trash({ limit: QUEUE_PAGE }), loadMissing()]);
			items = res.items;
			total = res.total;
		} catch (e) {
			error = toMessage(e);
		} finally {
			loading = false;
		}
	}

	async function loadMissing() {
		try {
			const m = await api.trashMissing({ limit: QUEUE_PAGE });
			missing = m;
			held = m.held.items;
			heldTotal = m.held.total;
			daysText = String(m.days);
		} catch {
			missing = null; // the panel hides; Trash itself still works
		}
	}

	// Restore and purge drop their row, so items.length is already the next offset.
	async function loadMore() {
		loadingMore = true;
		rowError = '';
		try {
			const res = await api.trash(nextPage(items.length));
			items = appendUnique(items, res.items, rowKey);
			total = res.total;
		} catch (e) {
			rowError = toMessage(e);
		} finally {
			loadingMore = false;
		}
	}

	async function loadMoreHeld() {
		loadingMoreHeld = true;
		rowError = '';
		try {
			const res = await api.trashMissing(nextPage(held.length));
			held = appendUnique(held, res.held.items, (h) => String(h.id));
			heldTotal = res.held.total;
		} catch (e) {
			rowError = toMessage(e);
		} finally {
			loadingMoreHeld = false;
		}
	}

	function drop(it: TrashEntry) {
		items = items.filter((x) => rowKey(x) !== rowKey(it));
		total = Math.max(total - 1, items.length);
	}

	// Owner-gated: only fetch once we know the caller is the owner. caps load app-wide
	// (layout); re-run when isOwner flips (e.g. after the token is entered). Auto-reveal
	// (F29 P0-6) now fires once at the /owner layout gate (F35), not per page.
	$effect(() => {
		if (activity.isOwner) {
			load();
		} else loading = false;
	});

	// One list holds media and films (F78 RD7); each row restores and purges through
	// its own kind's endpoints. Rows are keyed by kind too — a film and a video can
	// share an id.
	const rowKey = (it: TrashEntry) => `${it.kind}:${it.id}`;

	async function restore(it: TrashEntry) {
		rowError = '';
		try {
			await (it.kind === 'film' ? api.restoreFilm(it.id) : api.restoreMedia(it.id));
			drop(it);
			// A restored missing video counts down again (F95 P0-7).
			if (it.missing) await loadMissing();
		} catch (e) {
			rowError = toMessage(e);
		}
	}

	async function purge() {
		if (!confirm || busy) return;
		busy = true;
		rowError = '';
		const it = confirm;
		try {
			await (it.kind === 'film'
				? api.deleteFilm(it.id, { purge: true })
				: api.deleteMedia(it.id, { purge: true }));
			drop(it);
			confirm = null;
		} catch (e) {
			rowError = toMessage(e); // shown on the page; the item stays in Trash to retry
			confirm = null;
		} finally {
			busy = false;
		}
	}

	async function saveDays() {
		const n = Number(daysText.trim());
		if (!Number.isInteger(n) || n < 0 || n > 3650) {
			daysError = 'Enter 0 to 3650 days.';
			return;
		}
		daysError = '';
		saving = true;
		try {
			await api.putSetting('missing_trash_after_days', String(n));
			await loadMissing();
		} catch (e) {
			rowError = toMessage(e);
		} finally {
			saving = false;
		}
	}

	// Send to Trash is the ordinary soft delete; the video then shows in the list below.
	async function sendToTrash() {
		if (!sending || busy) return;
		busy = true;
		rowError = '';
		const h = sending;
		try {
			await api.deleteMedia(h.id);
			sending = null;
			const [res] = await Promise.all([api.trash({ limit: Math.max(QUEUE_PAGE, items.length) }), loadMissing()]);
			items = res.items;
			total = res.total;
		} catch (e) {
			rowError = toMessage(e);
			sending = null;
		} finally {
			busy = false;
		}
	}

	// Meta lines are joined in script: Svelte trims whitespace at {#if} edges, which ate the
	// spaces around ' · ' when these were written inline.
	const join = (parts: (string | false | null | undefined)[]) => parts.filter(Boolean).join(' · ');
	const heldMeta = (h: HeldBackEntry) => join([missingFor(h.missing_since), workSummary(h.work)]);
	const rowMeta = (it: TrashEntry) =>
		it.missing
			? join([missingFor(it.missing_since), it.purge_at && `purges ${formatUntil(it.purge_at)}`, "the file isn't touched"])
			: join([`deleted ${formatAgo(it.deleted_at)}`, it.purge_at && `purges ${formatUntil(it.purge_at)}`]);

	// The confirm's sentence, worded by the duplicates page's shared "Your work" summary.
	const carriesSentence = (h: HeldBackEntry) =>
		`Your work on it goes when Trash empties: ${workSummary(h.work).split(' · ').join(', ')}.`;
</script>

<!-- Kept narrower than the stage, same reasoning as owner/keys: these rows are
     `flex` with a `flex-1` title and `shrink-0` buttons, so full stage width would put a
     row's Delete button ~2400px from its title (HOLODEX-331). -->
<section class="mx-auto max-w-4xl space-y-4">
	<header class="space-y-1">
		<h1 class="skin-title text-2xl font-semibold text-ink">Trash</h1>
		<p class="text-sm text-muted">
			Deleted items are hidden from your library and can be restored here
			{#if items.length && items[0].purge_at}until they are permanently removed{:else}until you delete them permanently{/if}.
		</p>
	</header>

	{#if !activity.isOwner}
		<p class="text-sm text-muted">Owner only.</p>
	{:else}
		<AsyncState {loading} {error} loadingText="Loading Trash…">
			{#if rowError}
				<p class="rounded-theme border border-warn bg-surface px-3 py-2 text-sm text-warn" aria-live="polite">
					{rowError}
				</p>
			{/if}

			<!-- A · the rule panel (F95 P0-2, P0-6). -->
			{#if missing}
				<div class="rounded-theme border border-rule bg-surface p-3">
					<form
						class="flex flex-wrap items-center gap-2 text-sm text-ink"
						onsubmit={(e) => {
							e.preventDefault();
							saveDays();
						}}
					>
						<span id="missing-rule-lead">Missing videos go to Trash after</span>
						<input
							type="text"
							inputmode="numeric"
							aria-labelledby="missing-rule-lead missing-rule-unit"
							aria-invalid={daysError ? 'true' : undefined}
							bind:value={daysText}
							class="w-16 rounded-theme border bg-bg px-2 py-1 text-right text-sm text-ink {daysError
								? 'border-warn'
								: 'border-rule'}"
						/>
						<span id="missing-rule-unit">days</span>
						<button type="submit" class="btn-ghost ml-auto px-3 py-1.5 text-sm" disabled={!dirty || saving}>
							Save
						</button>
					</form>
					{#if daysError}
						<p class="mt-1 text-xs text-warn" role="alert">{daysError}</p>
					{/if}
					<p class="mt-1.5 text-xs text-muted">
						0 means never. Only videos Holodex is sure are gone count, and the files themselves are never touched.
					</p>
					<p class="mt-2.5 border-t border-rule pt-2.5 text-sm text-ink" aria-live="polite">
						{outlookLine(missing)}
					</p>
				</div>
			{/if}

			<!-- B · held back (F95 P0-4): hidden at 0 or with the rule off. -->
			{#if held.length > 0 && (missing?.days ?? 0) > 0}
				<div class="space-y-2">
					<div>
						<h2 class="text-sm font-semibold text-ink">Held back · {heldTotal}</h2>
						<p class="text-xs text-muted">{heldBackIntro(missing?.days)}</p>
					</div>
					<ul class="space-y-2">
						{#each held as h (h.id)}
							<li class="flex flex-wrap items-center gap-3 rounded-theme border border-rule bg-surface p-3">
								<div class="min-w-0 flex-1">
									<p class="truncate text-sm text-ink" title={h.title}>{h.title}</p>
									<p class="text-xs text-muted">{heldMeta(h)}</p>
								</div>
								<button
									onclick={() => {
										rowError = '';
										sending = h;
									}}
									aria-label="Send {h.title} to Trash"
									class="shrink-0 rounded-theme border border-warn px-3 py-1.5 text-sm text-warn hover:bg-warn/10"
								>
									Send to Trash
								</button>
							</li>
						{/each}
					</ul>
					<LoadMoreButton left={heldTotal - held.length} loading={loadingMoreHeld} onclick={loadMoreHeld} class="pt-2" />
				</div>
			{/if}

			<!-- C · the Trash list. -->
			{#if total === 0}
				<p class="py-12 text-center text-sm text-muted">Trash is empty.</p>
			{:else}
				<ul class="space-y-2" aria-live="polite">
					{#each items as it (rowKey(it))}
						<li class="flex flex-wrap items-center gap-3 rounded-theme border border-rule bg-surface p-3">
							<div class="min-w-0 flex-1">
								<!-- Kind label (F78 RD7): a status encoding, not an affordance. -->
								<p class="flex min-w-0 items-center gap-2 text-sm text-ink">
									<span class="shrink-0 rounded-theme border border-rule px-1.5 text-xs text-muted"
										>{it.kind === 'film' ? 'Film' : 'Media'}</span
									>
									{#if it.missing}
										<!-- F95 P0-7: a status encoding (dashed), not an add affordance. -->
										<span class="shrink-0 rounded-theme border border-dashed border-rule px-1.5 text-xs text-muted"
											>Missing</span
										>
									{/if}
									<span class="truncate" title={it.title}>{it.title}</span>
								</p>
								<p class="text-xs text-muted">{rowMeta(it)}</p>
							</div>
							<div class="flex shrink-0 gap-2">
								<button
									onclick={() => restore(it)}
									class="rounded-theme border border-accent px-3 py-1.5 text-sm text-accent hover:bg-accent/10"
								>
									Restore
								</button>
								<button
									onclick={() => {
										rowError = '';
										confirm = it;
									}}
									class="rounded-theme border border-warn px-3 py-1.5 text-sm text-warn hover:bg-warn/10"
								>
									Delete permanently
								</button>
							</div>
						</li>
					{/each}
				</ul>
				<LoadMoreButton left={total - items.length} loading={loadingMore} onclick={loadMore} class="pt-2" />
			{/if}
		</AsyncState>
	{/if}
</section>

{#if confirm}
	<ConfirmDialog
		title="Delete permanently?"
		confirmLabel="Delete permanently"
		{busy}
		onconfirm={purge}
		oncancel={() => (confirm = null)}
	>
		{#snippet body()}
			{#if confirm?.kind === 'film'}
				<!-- Dialog C's copy (delete-film-handoff.md); no path, a film has no file. -->
				<p>
					<span class="font-semibold">{confirm.title}</span>, its cast, images and aliases will be
					<span class="font-semibold">permanently removed</span>. This cannot be undone.
				</p>
				<p class="text-xs text-muted">Its linked videos stay in your library. No media file is touched.</p>
			{:else if confirm?.missing}
				<!-- F95 P0-8: a missing video's purge never touches disk, so no path. -->
				<p>
					<span class="font-semibold">{confirm.title}</span> will be
					<span class="font-semibold">permanently removed</span> from your library. This cannot be undone.
				</p>
				<p class="text-xs text-muted">Only the library entry is removed. The file isn't touched.</p>
			{:else}
				<p>
					<span class="font-semibold">{confirm?.title}</span> and its file will be
					<span class="font-semibold">permanently removed</span> from disk. This cannot be undone.
				</p>
				<p class="truncate font-mono text-xs text-muted" title={confirm?.path}>{confirm?.path}</p>
			{/if}
		{/snippet}
	</ConfirmDialog>
{/if}

{#if sending}
	<ConfirmDialog
		title="Send to Trash?"
		confirmLabel="Send to Trash"
		{busy}
		onconfirm={sendToTrash}
		oncancel={() => (sending = null)}
	>
		{#snippet body()}
			{#if sending}
				<p>
					<span class="font-semibold">{sending.title}</span> has been {missingFor(sending.missing_since).replace(
						'missing',
						'missing for'
					)}.
					{carriesSentence(sending)}
				</p>
				<p class="text-xs text-muted">
					{#if (missing?.grace_days ?? 0) > 0}You can restore it from Trash for {missing?.grace_days}
						{missing?.grace_days === 1 ? 'day' : 'days'}.{:else}You can restore it from Trash until you delete it
						permanently.{/if} No file is touched.
				</p>
			{/if}
		{/snippet}
	</ConfirmDialog>
{/if}
