<script lang="ts">
	// Maps a value on a person's page to a tag (F100, docs/design/provider-value-tags-handoff.md, "The
	// editor"): what matches, the tag, how many people that tags, and whether to tag them now. On a
	// match that is already mapped it changes or deletes that mapping. Same shell as
	// ClaimFieldEditor. The owner's Tag mappings list mounts it with one value and one option, so
	// the match is fixed there.
	import { onDestroy, onMount, tick, untrack } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { peopleCount, toMessage, usageCount } from '#lib/format.ts';
	import { deletedLine, matchText, savedLine, type TagMappingResult } from '#lib/tagMapping.ts';
	import type { TagMappingCounts, TagMappingLosses, TagMappingValue } from '#lib/types.ts';
	import TagAddInput from '../entity/TagAddInput.svelte';

	let {
		fieldKey,
		label,
		values,
		deleting = false,
		busy = $bindable(false),
		ondone,
		onclose
	}: {
		fieldKey: string;
		label: string;
		// Never empty.
		values: TagMappingValue[];
		// Open on the delete question.
		deleting?: boolean;
		busy?: boolean;
		// A write landed. The caller re-reads its data and closes the editor.
		ondone: (r: TagMappingResult) => Promise<void> | void;
		onclose: () => void;
	} = $props();

	const uid = $props.id();
	type Option = TagMappingValue['options'][number];
	const optionKey = (o: Option) => `${o.match_kind}:${o.value}`;

	let pickedValue = $state(untrack(() => (values.find((v) => !v.in_force) ?? values[0]).value));
	let pickedOption = $state('');
	const value = $derived(values.find((v) => v.value === pickedValue) ?? values[0]);
	// The mapping in force is picked at first, or else the whole value.
	const option = $derived(
		value.options.find((o) => optionKey(o) === pickedOption) ??
			value.options.find((o) => o.mapping && o.mapping.id === value.in_force) ??
			value.options[0]
	);
	const mapping = $derived(option.mapping);

	let tagName = $state<string | null>(untrack(() => mapping?.tag.name ?? null));
	// The owner's own pick, kept for the other matches that aren't mapped yet.
	let ownPick: string | null = null;
	let text = $state('');
	let tagError = $state('');
	let choice = $state<'now' | 'refresh'>('now');

	let counts = $state<TagMappingCounts | null>(null);
	let counting = $state(false);
	let countError = $state('');
	let countSeq = 0; // the latest count asked for, before a save or a delete
	let addAnyway = $state(''); // the new name whose look-alike the owner turned down
	const lookAlike = $derived(counts && addAnyway !== tagName ? counts.near_miss : null);
	const unchanged = $derived(!!mapping && tagName?.toLowerCase() === mapping.tag.name.toLowerCase());

	let asking = $state(untrack(() => deleting));
	let losses = $state<TagMappingLosses | null>(null);
	let writeError = $state('');

	let root = $state<HTMLElement | null>(null);
	let input = $state<TagAddInput | null>(null);
	let live = true;

	onMount(() => {
		if (asking) void ask();
		else focusOn('select', 'input[type="radio"]:checked', 'input, button');
	});
	onDestroy(() => {
		live = false;
		busy = false;
	});

	function focusOn(...selectors: string[]) {
		for (const s of selectors) {
			const el = root?.querySelector<HTMLElement>(s);
			if (el) return el.focus();
		}
	}
	const focusLost = () => !document.activeElement || document.activeElement === document.body;

	// Another match: its own tag, or else what the owner picked. Not only on a click, because a
	// re-read of the person can change the match too.
	const matchKey = $derived(optionKey(option));
	let shownMatch = untrack(() => matchKey);
	$effect(() => {
		const moved = matchKey !== shownMatch;
		shownMatch = matchKey;
		untrack(() => {
			tagName = mapping?.tag.name ?? ownPick;
			writeError = '';
			// The delete question was about the other match.
			if (asking && moved) void keepIt();
			else if (!asking) void count();
		});
	});

	const match = () => ({ field_key: fieldKey, match_kind: option.match_kind, value: option.value });

	async function count() {
		const seq = ++countSeq;
		counts = null;
		countError = '';
		counting = !!tagName && !unchanged;
		if (!tagName || !counting) return;
		const name = tagName;
		try {
			const res = await api.previewTagMapping({ ...match(), tag_name: name });
			if (seq === countSeq) counts = res;
		} catch (e) {
			// An answer for an earlier match or tag says nothing about this one.
			if (seq !== countSeq) return;
			if (e instanceof ApiError && [400, 409, 422].includes(e.status)) await refuse(name, e);
			else countError = toMessage(e);
		} finally {
			if (seq === countSeq) counting = false;
		}
	}

	const refusal = (name: string, e: unknown) =>
		e instanceof ApiError && e.status === 422 ? `“${name}” is on the deny-list.` : toMessage(e);

	// The name goes back into the input, to be corrected.
	async function refuse(name: string, e: ApiError) {
		tagName = ownPick = null;
		text = name;
		tagError = refusal(name, e);
		await tick();
		input?.closeList();
		if (focusLost()) input?.focus();
	}

	async function pick(name: string) {
		tagName = ownPick = name;
		text = '';
		tagError = writeError = '';
		void count();
		await tick();
		focusOn('[data-unpick]');
	}

	async function unpick() {
		tagName = ownPick = null;
		void count();
		await tick();
		input?.focus();
	}

	async function keepNew() {
		addAnyway = tagName ?? '';
		await tick();
		focusOn('[data-unpick]');
	}

	// Runs a write and hands the result on. A failure keeps everything the owner picked.
	async function write(run: () => Promise<TagMappingResult>, describe: (e: unknown) => string, button: string) {
		if (busy) return;
		const done = ondone; // read now: it belongs to what is on screen when the write starts
		busy = true;
		writeError = '';
		try {
			const result = await run();
			await done(result);
			if (live) busy = false;
		} catch (e) {
			if (!live) return;
			writeError = describe(e);
			busy = false;
			await tick();
			if (focusLost()) focusOn(button);
		}
	}

	function save() {
		if (busy) return;
		if (!tagName) {
			tagError = 'Pick a tag first.';
			input?.closeList();
			input?.focus();
			return;
		}
		if (unchanged) return onclose();
		if (!counts) return;
		const name = tagName;
		const existing = counts.to_tag ? choice : 'now';
		void write(
			async () => {
				const res = await api.saveTagMapping({ ...match(), tag_name: name, existing });
				return { line: savedLine(res.mapping.tag.name, existing, res.tagged_now), mapping: res.mapping };
			},
			(e) => refusal(name, e),
			'[data-save]'
		);
	}

	async function ask() {
		asking = true;
		losses = null;
		writeError = '';
		void countLosses();
		await tick();
		focusOn('[data-keep]');
	}

	async function countLosses() {
		if (!mapping) return;
		const seq = ++countSeq;
		countError = '';
		try {
			const res = await api.previewTagMappingDelete(mapping.id);
			if (seq === countSeq) losses = res;
		} catch (e) {
			if (seq === countSeq) countError = toMessage(e);
		}
	}

	async function keepIt() {
		asking = false;
		writeError = '';
		void count();
		await tick();
		focusOn('[data-ask]');
	}

	function remove() {
		if (!mapping || !losses) return;
		const { id, tag } = mapping;
		void write(
			async () => {
				const { lost } = await api.deleteTagMapping(id);
				return { line: deletedLine(tag.name, lost), mapping: null };
			},
			toMessage,
			'[data-delete]'
		);
	}

	function onkeydown(e: KeyboardEvent) {
		// The tag input answers Escape itself: its list first, then onclose.
		if (e.key !== 'Escape' || e.defaultPrevented || busy) return;
		e.preventDefault();
		onclose();
	}

	const has = (n: number) => (n === 1 ? 'has' : 'have');
	const quietClass = 'btn-quiet text-xs';
	const deleteClass = 'text-xs text-warn hover:underline';
</script>

{#snippet countFailed(retry: () => void)}
	<p class="flex flex-wrap items-center gap-2 text-warn">
		{countError}
		<button type="button" onclick={retry} class="btn-ghost px-2 py-0.5">Try again</button>
	</p>
{/snippet}

{#snippet radio(o: 'now' | 'refresh', words: string)}
	<label class="flex items-start gap-2 text-ink">
		<input type="radio" name="{uid}-existing" value={o} bind:group={choice} class="mt-0.5 accent-accent" />
		{words}
	</label>
{/snippet}

<!-- min-w-0: a grid item and a fieldset both refuse to shrink below their longest word without it. -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	bind:this={root}
	role="form"
	aria-label={`Map ${label} to a tag`}
	aria-busy={busy}
	class="mt-2 min-w-0 rounded-theme border border-accent bg-surface-2 p-3 text-xs sm:col-span-2"
	class:opacity-60={busy}
	{onkeydown}
>
	<fieldset disabled={busy} class="min-w-0 space-y-2">
		{#if asking && mapping}
			<p class="text-sm text-ink">Delete this mapping?</p>
			<div aria-live="polite" class="space-y-1">
				{#if losses}
					<p class="text-ink wrap-anywhere">
						{losses.lose ? peopleCount(losses.lose) : 'Nobody'}
						{losses.lose > 1 ? 'lose' : 'loses'} “{mapping.tag.name}”.
					</p>
					{#if losses.keep}
						<p class="text-muted">
							{losses.keep}
							{losses.keep === 1 ? 'keeps' : 'keep'} it, {losses.keep_reason === 'manual'
								? 'because you added it yourself'
								: 'for another reason'}.
						</p>
					{/if}
				{:else if countError}
					{@render countFailed(countLosses)}
				{:else}
					<p class="text-muted">Counting…</p>
				{/if}
			</div>
			<div class="flex flex-wrap items-center justify-end gap-3">
				<span aria-live="polite" class="text-warn">{writeError}</span>
				<button type="button" data-keep onclick={keepIt} class={quietClass}>Keep it</button>
				<button
					type="button"
					data-delete
					onclick={remove}
					disabled={!losses}
					class="rounded-theme border border-warn px-3 py-1 text-warn hover:bg-surface"
				>
					Delete mapping
				</button>
			</div>
		{:else}
			{#if values.length > 1}
				<label class="flex flex-col gap-0.5 text-muted">
					Value
					<select
						value={value.value}
						onchange={(e) => {
							pickedValue = e.currentTarget.value;
							pickedOption = '';
						}}
						class="rounded-theme border border-rule bg-bg px-2 py-0.5 text-ink focus:outline-none focus:ring-1 focus:ring-accent"
					>
						{#each values as v (v.value)}
							<option value={v.value}>{v.value}</option>
						{/each}
					</select>
				</label>
			{/if}

			{#if value.options.length === 1}
				<p class="text-muted wrap-anywhere">Tag every person whose {label} {matchText(option)}</p>
			{:else}
				<fieldset aria-label="What matches" class="min-w-0 space-y-1">
					<p class="text-muted">Tag every person whose {label}</p>
					{#each value.options as o (optionKey(o))}
						<label class="flex items-start gap-2 text-ink">
							<input
								type="radio"
								name="{uid}-match"
								checked={o === option}
								onchange={() => (pickedOption = optionKey(o))}
								class="mt-0.5 accent-accent"
							/>
							<span class="min-w-0 wrap-anywhere"
								>{matchText(o)}{#if o.mapping}{' '}<span class="ml-3 text-muted">→ {o.mapping.tag.name}</span>{/if}</span
							>
						</label>
					{/each}
				</fieldset>
			{/if}

			<div class="space-y-1">
				<p class="text-muted">Tag</p>
				{#if tagName}
					<span
						class="inline-flex items-center gap-1 rounded-full border border-rule bg-surface-2 px-2.5 py-1 text-sm text-ink"
					>
						<span class="wrap-anywhere">{tagName}</span>
						<button
							type="button"
							data-unpick
							onclick={unpick}
							aria-label={`Pick another tag instead of ${tagName}`}
							class="ml-0.5 -m-0.5 rounded p-0.5 text-muted hover:text-accent focus-visible:text-accent">×</button
						>
					</span>
				{:else}
					<div>
						<TagAddInput bind:this={input} bind:value={text} exclude={new Set()} onpick={pick} {onclose} />
					</div>
				{/if}
				<p aria-live="polite" class="text-warn wrap-anywhere">{tagName ? '' : tagError}</p>
			</div>

			<div aria-live="polite" class="space-y-1">
				{#if counting}
					<p class="text-muted">Counting…</p>
				{:else if countError}
					{@render countFailed(count)}
				{:else if mapping && unchanged}
					<p class="text-ink">
						{peopleCount(mapping.tagged)}
						{has(mapping.tagged)} this tag because of this mapping.
					</p>
				{:else if counts}
					<p class="text-ink">
						{#if counts.to_tag}
							{peopleCount(counts.matches)}
							{counts.matches === 1 ? 'matches' : 'match'}.
							{#if counts.already}{counts.already} already {has(counts.already)} this tag.{/if}
						{:else if counts.already && !counts.removed}
							Everyone who matches already has this tag.
						{:else}
							Nobody else to tag.
						{/if}
					</p>
					{#if counts.removed}
						<p class="text-muted">
							You removed this tag from {counts.removed} of them, so it stays off there.
						</p>
					{/if}
					{#if counts.more_specific}
						<p class="text-muted">
							{counts.more_specific}
							{counts.more_specific === 1
								? 'other matches a more specific mapping and keeps'
								: 'others match a more specific mapping and keep'} that tag.
						</p>
					{/if}
				{/if}
			</div>

			{#if lookAlike}
				<div class="flex flex-wrap items-center gap-2 rounded-theme border border-rule px-3 py-2">
					<p class="text-sm text-ink">
						Looks a lot like <span class="font-semibold">{lookAlike.name}</span
						>{#if lookAlike.video_count !== undefined || lookAlike.people_count !== undefined}&nbsp;({usageCount(
								lookAlike
							)}){/if} — use that instead?
					</p>
					<button type="button" onclick={() => pick(lookAlike.name)} class="btn-accent px-3 py-1.5 text-sm">
						Use existing
					</button>
					<button type="button" onclick={keepNew} class="btn-ghost px-3 py-1.5 text-sm">Add as new anyway</button>
				</div>
			{/if}

			{#if counts?.to_tag}
				<fieldset aria-label="People who already match" class="min-w-0 space-y-1">
					{#if mapping}
						{@render radio('now', `Move the ${peopleCount(counts.to_tag)} now`)}
						{@render radio('refresh', 'Move each one when it is next refreshed')}
					{:else}
						{@render radio(
							'now',
							counts.already || counts.removed
								? `Tag the other ${counts.to_tag} now`
								: `Tag the ${peopleCount(counts.to_tag)} now`
						)}
						{@render radio('refresh', 'Tag each one when it is next refreshed')}
					{/if}
				</fieldset>
			{/if}

			{#if counts?.saved_to_files}
				<p class="text-muted">
					This tag is saved to files. The next writeback adds it to the videos these people act in.
				</p>
			{/if}

			<div class="flex flex-wrap items-center justify-end gap-3">
				{#if mapping}
					<button type="button" data-ask onclick={ask} class="mr-auto {deleteClass}">Delete mapping</button>
				{/if}
				<span aria-live="polite" class="text-warn wrap-anywhere">{writeError}</span>
				<button type="button" onclick={onclose} class={quietClass}>Cancel</button>
				<button
					type="button"
					data-save
					onclick={save}
					disabled={!!tagName && !unchanged && !counts}
					class="rounded-theme bg-accent px-3 py-1 text-accent-ink"
				>
					Save mapping
				</button>
			</div>
		{/if}
	</fieldset>
</div>
