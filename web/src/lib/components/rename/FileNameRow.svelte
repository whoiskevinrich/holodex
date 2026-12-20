<script lang="ts">
	// The video page's File name row in Maintenance (handoff "Video page File name row"): the
	// current name, then one status line that always says whether the name matches a template and
	// whether it is locked (HOLODEX-677). The new name, the reason and the latest rename show in a
	// hover card on the action, or on the state's own text when it has none. Hidden while renaming
	// is Off. The rename and undo don't confirm: one file, undone here.
	import { onDestroy, tick, untrack, type Snippet } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { toMessage } from '#lib/format.ts';
	import { clockTime, shortDate } from '#lib/maintenance.ts';
	import {
		atLeastManual,
		changedSince,
		lockLine,
		parseMode,
		readBack,
		staleFailure,
		tokenLabel,
		badNameLine,
		cantRename,
		renames,
		type RenameHistoryEntry,
		type RenameMode,
		type RenamePlanRow,
		type RenameStatus
	} from '#lib/rename.ts';
	import EntityHoverChip from '#lib/components/entity/EntityHoverChip.svelte';
	import { cannotHover, hoverCard } from '#lib/components/entity/hoverCard.svelte.ts';
	import NameLockButton from './NameLockButton.svelte';
	import Padlock from './Padlock.svelte';

	// refresh: any value the page changes when the video's metadata changes (a decision, a curated
	// value, a studio or person edit). Each change reloads the plan, so "Would be" follows the edit.
	let { videoId, heldUntil, refresh }: { videoId: number; heldUntil?: string; refresh?: unknown } = $props();

	const POLL_MS = 1500;

	let mode = $state<RenameMode>('off');
	let row = $state<RenamePlanRow | null>(null);
	let templates = $state<string[]>([]);
	let status = $state<RenameStatus>({ queued: false, failed: false });
	let history = $state<RenameHistoryEntry[]>([]);
	let startedAt = $state('');
	let undoTaken = $state('');
	let message = $state('');
	let busy = $state(false);
	let lockEl = $state<HTMLDivElement>();
	let timer: ReturnType<typeof setTimeout> | undefined;
	let destroyed = false;
	// Only the latest load applies: back-to-back edits start overlapping loads, and an older
	// plan landing last would show a stale name.
	let loadSeq = 0;

	async function load() {
		const seq = ++loadSeq;
		try {
			// The plan resolves the whole library, so Off (the default) skips it.
			const m = parseMode((await api.adminSettings())['rename.mode']);
			if (seq !== loadSeq) return;
			mode = m;
			if (mode === 'off') return;
			const [plan, st, hist] = await Promise.all([
				api.renamePlan({ videoId, reason: 'all', limit: 1 }),
				api.renameStatus(videoId),
				api.renameHistory(videoId)
			]);
			if (seq !== loadSeq) return;
			mode = plan.mode;
			templates = plan.templates;
			row = plan.rows[0] ?? null;
			status = st;
			history = hist;
			if (st.queued) poll();
			else startedAt = '';
		} catch (e) {
			if (seq === loadSeq) message = toMessage(e);
		}
	}

	function poll() {
		clearTimeout(timer);
		if (destroyed) return;
		timer = setTimeout(async () => {
			try {
				const st = await api.renameStatus(videoId);
				if (st.queued) poll();
				else await load();
			} catch {
				poll();
			}
		}, POLL_MS);
	}

	$effect(() => {
		void refresh;
		untrack(() => void load());
	});
	onDestroy(() => {
		destroyed = true;
		clearTimeout(timer);
	});

	async function run(fn: () => Promise<unknown>) {
		if (busy) return;
		busy = true;
		message = '';
		hoverCard.openToken = null;
		// A load already in flight fetched its status before this action: drop it, or it would
		// put the row back to how it was before the click.
		loadSeq++;
		try {
			await fn();
		} catch (e) {
			message = toMessage(e);
		} finally {
			busy = false;
		}
	}

	// Lock and Unlock are two buttons in two places on the line: a keyboard user's focus follows
	// from the one that went to the one that came.
	async function relock() {
		const keyboard = !!lockEl?.querySelector('button:focus-visible');
		await load();
		await tick();
		if (keyboard) lockEl?.querySelector('button')?.focus();
	}

	const rename = () =>
		run(async () => {
			const res = await api.renameApply([videoId]);
			if (res.queued === 0) {
				await load();
				return;
			}
			startedAt = new Date().toISOString();
			status = { queued: true, failed: false };
			poll();
		});

	const undo = () =>
		run(async () => {
			try {
				await api.renameUndo(videoId);
			} catch (e) {
				if (e instanceof ApiError && e.status === 409 && e.body?.reason === 'taken') {
					undoTaken = String(e.body.name ?? '');
					return;
				}
				throw e;
			}
			startedAt = new Date().toISOString();
			status = { queued: true, failed: false };
			poll();
		});

	const retry = () =>
		run(async () => {
			if (staleFailure(status.error)) {
				await api.renameDismiss(videoId);
				await load();
				return;
			}
			await api.renameRetry(videoId);
			startedAt = new Date().toISOString();
			status = { queued: true, failed: false };
			poll();
		});

	const dismiss = () =>
		run(async () => {
			await api.renameDismiss(videoId);
			status = { queued: false, failed: false };
		});

	const title = $derived(row?.title || row?.current || '');
	const locked = $derived(row?.reason === 'locked' || !!row?.lock_source);
	const held = $derived(row?.reason === 'held');
	// What the name is like behind a lock or a held original, which never hide it.
	const nameState = $derived(row?.name_reason ?? row?.reason ?? 'no-template');
	const refusal = $derived(cantRename(nameState, row?.bad_name));
	const differs = $derived(renames(nameState));
	const canAct = $derived(!locked && !held && atLeastManual(mode));
	// The latest rename, while the file still has the name it gave (an undo's own record locks
	// instead, so it shows the lock line rather than another undo).
	const lastRename = $derived.by(() => {
		const last = history.at(-1);
		return last && row && last.new_name === row.current && last.trigger !== 'undo' ? last : null;
	});
	const rb = $derived(nameState === 'wont-read-back' && row ? readBack(row, templates) : null);
	const editField = $derived(rb ? (rb.token === 'studio' ? 'studio name' : tokenLabel(rb.token)) : 'metadata');

	const stateText = $derived.by(() => {
		const n = (row?.template ?? 0) + 1;
		if (status.failed) return staleFailure(status.error) ? 'The name changed since you looked' : `Rename failed: ${status.error ?? 'unknown error'}`;
		if (undoTaken) return "Can't undo: old name is taken";
		if (refusal) return `Can't rename: ${refusal}`;
		if (nameState === 'no-template') return 'No template fits';
		return differs ? `Doesn't match template ${n}` : `Matches template ${n}`;
	});
	const warn = $derived(status.failed || !!undoTaken || !!refusal);

	// Spoken when the line changes after the first load, never on arrival: the line itself is
	// already there to read.
	const spoken = $derived(row && !status.queued ? `${stateText}, ${locked ? 'locked' : 'unlocked'}` : '');
	let lastSpoken = '';
	let announcement = $state('');
	$effect(() => {
		if (!spoken || spoken === lastSpoken) return;
		if (lastSpoken) announcement = spoken;
		lastSpoken = spoken;
	});

	const LINK = 'py-1 text-xs underline underline-offset-2';
	const QUIET = `${LINK} text-muted hover:text-ink`;
	// The cards hold what the row already loaded, so there is nothing to fetch.
	// On touch no card opens, so the undo that sits in Rename's card goes on the line.
	const noHover = cannotHover();
	const ready = () => ({ promise: Promise.resolve(null), release() {} });
</script>

{#snippet card(key: string, trigger: Snippet, rows: Snippet)}
	<EntityHoverChip key={`name-${key}:${videoId}`} load={ready} trigger="[data-card-trigger]">
		{@render trigger()}
		{#snippet card(_, cardId)}
			<dl
				id={cardId}
				class="grid w-max max-w-[min(32rem,calc(100vw-2rem))] grid-cols-[4rem_minmax(0,1fr)] gap-x-2 gap-y-1 rounded-theme border border-rule bg-surface px-3 py-2 text-xs text-muted"
			>
				{@render rows()}
			</dl>
		{/snippet}
	</EntityHoverChip>
{/snippet}

{#snippet stateLabel()}
	{#if !warn && nameState === 'already-named'}<span aria-hidden="true" class="mr-1">✓</span>{:else if !warn && differs}<span aria-hidden="true" class="mr-1">≠</span>{/if}{stateText}
{/snippet}

<!-- A state with no action opens its card from its own text, so the text takes focus. -->
{#snippet stateTrigger()}
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<span tabindex="0" data-card-trigger class={warn ? 'text-warn' : 'text-ink'}>{@render stateLabel()}</span>
{/snippet}

{#snippet wouldBe()}
	<dt>Would be</dt>
	<dd class="font-mono text-ink wrap-anywhere">{row?.name}</dd>
{/snippet}

{#snippet differsRows()}
	{@render wouldBe()}
	{#if nameState === 'out-of-date'}
		<dt>Why</dt>
		<dd>{changedSince(row?.changes)}</dd>
	{/if}
	{#if lastRename && canAct}
		<dt>{shortDate(lastRename.created_at)}</dt>
		<dd>
			Renamed from <span class="font-mono text-ink wrap-anywhere">{lastRename.old_name}</span>
			<button type="button" class={QUIET} aria-busy={busy} onclick={undo}>Undo rename</button>
		</dd>
	{/if}
{/snippet}

{#snippet renameTrigger()}
	<button type="button" class="{LINK} text-accent" data-card-trigger aria-busy={busy} onclick={rename}>Rename</button>
{/snippet}

{#snippet undoTrigger()}
	<button type="button" class={QUIET} data-card-trigger aria-busy={busy} onclick={undo}>Undo rename</button>
{/snippet}

{#snippet undoRows()}
	{#if lastRename}
		<dt>{shortDate(lastRename.created_at)}</dt>
		<dd>Renamed from <span class="font-mono text-ink wrap-anywhere">{lastRename.old_name}</span></dd>
	{/if}
{/snippet}

{#snippet undoLink()}
	{#if lastRename && canAct}{@render card('undo', undoTrigger, undoRows)}{/if}
{/snippet}

{#snippet takenRows()}
	<dt>Taken</dt>
	<dd class="font-mono text-ink wrap-anywhere">{undoTaken}</dd>
{/snippet}

{#snippet refusalRows()}
	<dt>Why</dt>
	<dd>
		{#if nameState === 'clash'}
			<span class="font-mono text-ink wrap-anywhere">{row?.name}</span> is already in this folder and isn't in your library.
		{:else if nameState === 'bad-name' && row}
			{badNameLine(row)}
		{:else if rb}
			<span class="inline-block first-letter:uppercase">{tokenLabel(rb.token)}</span> <span class="font-mono text-ink wrap-anywhere">{rb.value}</span>
			{#if rb.breaker}contains <span class="font-mono text-ink">{rb.breaker}</span>, which ends {`{${rb.token}}`} in template
				{rb.template}.{:else}would read back as <span class="font-mono text-ink wrap-anywhere">{rb.readsAs || '(nothing)'}</span>.{/if}
		{:else}
			The name wouldn't read back to the same values.
		{/if}
	</dd>
	{#if nameState !== 'clash'}
		<dt>Fix</dt>
		<dd>Edit the template or the {editField} in File names.</dd>
	{/if}
{/snippet}

{#snippet noTemplateRows()}
	<dt>Why</dt>
	<dd>Each one needs a value this video doesn't have.</dd>
{/snippet}

{#snippet lockLink()}
	<NameLockButton {videoId} {title} {locked} link onchange={relock} />
{/snippet}

{#snippet lockRows()}
	{#if differs}{@render wouldBe()}{/if}
	<dt>{row?.locked_at ? shortDate(row.locked_at) : 'Why'}</dt>
	<dd>{lockLine(row?.lock_source, undefined)}</dd>
{/snippet}

{#if row && mode !== 'off'}
	<div class="flex flex-wrap items-start gap-x-3">
		<span class="w-28 shrink-0 pt-1.5 text-sm text-muted">File name</span>
		<div class="min-w-0 flex-1 pt-1.5 max-sm:basis-full">
			<p class="font-mono text-sm text-ink wrap-anywhere">{row.current}</p>

			{#if status.queued}
				<p class="flex items-center gap-2 py-1 text-xs text-muted">
					<span class="inline-flex items-center gap-1 rounded-full bg-accent px-2 py-0.5 text-[0.65rem] text-accent-ink">
						<svg class="h-3 w-3 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
							<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
							<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v4a4 4 0 00-4 4H4z" />
						</svg>
						renaming
					</span>
					{startedAt ? `Started ${clockTime(startedAt)}. ` : ''}You can leave this page.
				</p>
			{:else}
				<!-- Each group wraps whole, so a state and its action stay together; its dot trails it. -->
				<div class="flex flex-wrap items-center gap-x-1 text-xs text-muted">
					<div class="flex flex-wrap items-center gap-x-1">
						{#if status.failed}
							<span class="text-warn wrap-anywhere">{stateText}</span>
							{#if !locked}
								<button type="button" class="{LINK} text-accent" onclick={retry}>{staleFailure(status.error) ? 'Refresh' : 'Retry'}</button>
							{/if}
							<button type="button" class={QUIET} onclick={dismiss}>Dismiss</button>
						{:else if undoTaken}
							{@render card('taken', stateTrigger, takenRows)}
							<button type="button" class={QUIET} onclick={() => (undoTaken = '')}>Dismiss</button>
						{:else if refusal}
							{@render card('refusal', stateTrigger, refusalRows)}
							{@render undoLink()}
						{:else if nameState === 'no-template'}
							{@render card('none', stateTrigger, noTemplateRows)}
							{@render undoLink()}
						{:else if differs && !canAct && !locked && !held}
							{@render card('plan', stateTrigger, differsRows)}
						{:else}
							<span class="text-ink">{@render stateLabel()}</span>
							{#if differs && canAct}
								{@render card('rename', renameTrigger, differsRows)}
								{#if noHover}{@render undoLink()}{/if}
							{:else}
								{@render undoLink()}
							{/if}
						{/if}
						<span aria-hidden="true">·</span>
					</div>
					{#if held && !refusal}
						<div class="flex items-center gap-x-1">
							<span>{heldUntil ? `Can't rename until ${shortDate(heldUntil)}: original held` : "Can't rename while the original is held"}</span>
							<span aria-hidden="true">·</span>
						</div>
					{/if}
					<div bind:this={lockEl} class="flex items-center gap-x-1 py-1">
						{#if locked}
							<span class="inline-flex items-center gap-1 text-ink"><Padlock /> Locked</span>
							{#if !held}{@render card('lock', lockLink, lockRows)}{/if}
						{:else}
							<span>Unlocked</span>
							{#if !held}{@render lockLink()}{/if}
						{/if}
					</div>
				</div>
			{/if}
			<span class="sr-only" aria-live="polite">{announcement}</span>
			{#if message}
				<p class="text-xs text-warn" role="alert">{message}</p>
			{/if}
		</div>
	</div>
{/if}
