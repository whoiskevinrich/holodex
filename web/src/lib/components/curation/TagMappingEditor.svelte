<script lang="ts">
	// Maps a value on a person's page to tags (F100, docs/design/provider-value-tags-handoff.md, "The
	// editor"): what matches, its tags, who gains or loses each one, and whether to change them now.
	// On a match that is already mapped it changes or deletes that mapping. Same shell as
	// ClaimFieldEditor. The owner's Tag mappings list mounts it with one value and one option, so
	// the match is fixed there.
	import { onDestroy, onMount, tick, untrack } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { peopleCount, toMessage, usageCount } from '#lib/format.ts';
	import { deletedLine, matchText, quotedList, savedLine, type TagMappingResult } from '#lib/tagMapping.ts';
	import type { EntityRef, Tag, TagGain, TagLoss, TagMappingCounts, TagMappingLosses, TagMappingValue } from '#lib/types.ts';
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

	// What a save sends: the tags picked here, and the ids of the mapping's own that are taken off.
	// A picked tag's id is null until something says that the name is an existing tag's.
	type Pick = { id: number | null; name: string };
	let picks = $state.raw<Pick[]>([]);
	let off = $state.raw<number[]>([]);
	const saved = $derived(mapping?.tags ?? []);
	// After a save the page re-reads the mapping before this closes, so a pick can be saved already.
	const chips = $derived<Pick[]>([
		...saved.filter((t) => !off.includes(t.id)),
		...picks.filter((p) => !saved.some((t) => t.name === p.name))
	]);
	const chipIds = $derived(new Set(chips.flatMap((c) => c.id ?? [])));
	const changed = $derived(picks.length > 0 || off.length > 0);
	// The picks, kept for the other matches that aren't mapped yet.
	let ownPicks: Pick[] = [];
	let text = $state('');
	// The line under the input. With a `text`, it shows for as long as the input holds that.
	let tagError = $state<{ text?: string; line: string } | null>(null);
	const tagLine = $derived(tagError && (tagError.text ?? text) === text ? tagError.line : '');
	let announcement = $state('');
	let choice = $state<'now' | 'refresh'>('now');

	let counts = $state.raw<TagMappingCounts | null>(null);
	let counting = $state(false);
	let countError = $state('');
	let countSeq = 0; // the latest count asked for, before a save or a delete
	let addAnyway = $state.raw<string[]>([]); // the new names whose look-alikes the owner turned down
	const lookAlike = $derived(counts?.add.find((a) => a.near_miss && !addAnyway.includes(a.name)));
	// One tag added and nothing else reads as a sentence. Any other change has a line per tag.
	const onlyAdded = $derived(counts?.add.length === 1 && !counts.remove.length ? counts.add[0] : undefined);
	const toFiles = $derived(counts?.add.filter((a) => a.saved_to_files).map((a) => a.name) ?? []);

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

	// Another match: its own tags, or else what the owner picked. Not only on a click, because a
	// re-read of the person can change the match too.
	const matchKey = $derived(optionKey(option));
	let shownMatch = untrack(() => matchKey);
	$effect(() => {
		const moved = matchKey !== shownMatch;
		shownMatch = matchKey;
		untrack(() => {
			off = [];
			picks = mapping ? [] : ownPicks;
			writeError = '';
			// The delete question was about the other match.
			if (asking && moved) void keepIt();
			else if (!asking) void count();
		});
	});

	const change = () => ({
		field_key: fieldKey,
		match_kind: option.match_kind,
		value: option.value,
		add: picks.map((p) => p.name),
		remove: off
	});

	async function count() {
		const seq = ++countSeq;
		counts = null;
		countError = '';
		// A mapping left with no tag can't be saved, so there is nothing to count.
		counting = changed && chips.length > 0;
		if (!counting) return;
		try {
			const res = await api.previewTagMapping(change());
			if (seq !== countSeq) return;
			if (sameTags(res.add)) counts = res;
			else return void count();
		} catch (e) {
			// An answer for an earlier match or tag says nothing about this one.
			if (seq !== countSeq) return;
			const refused = refusedName(e);
			if (refused !== undefined && picks.some((p) => p.name === refused)) return void refuse(refused, e);
			countError = toMessage(e);
		}
		counting = false;
	}

	// Takes the tags that the names lead to. False when one is a tag that is already here, or was
	// taken off: the change is then another one, to be counted again.
	function sameTags(add: TagGain[]): boolean {
		const next: Pick[] = [];
		let same = true;
		for (const { id, name } of add) {
			const own = saved.some((t) => t.id === id);
			if (own) off = off.filter((o) => o !== id);
			if (own || next.some((p) => (id === null ? p.name === name : p.id === id))) same = false;
			else next.push({ id, name });
		}
		setPicks(next);
		return same;
	}

	function setPicks(next: Pick[]) {
		const gone = picks.filter((p) => !next.some((n) => n.name === p.name));
		ownPicks = [...ownPicks.filter((p) => ![...gone, ...next].some((x) => x.name === p.name)), ...next];
		picks = next;
	}

	const refusedName = (e: unknown) =>
		e instanceof ApiError && typeof e.body?.tag_name === 'string' ? e.body.tag_name : undefined;
	const refusal = (name: string, e: unknown) =>
		e instanceof ApiError && e.status === 422 ? `“${name}” is on the deny-list.` : toMessage(e);

	// The name goes back into the input, to be corrected, unless the owner is already typing the
	// next one there. The other tags stay.
	async function refuse(name: string, e: unknown) {
		setPicks(picks.filter((p) => p.name !== name));
		const line = refusal(name, e);
		if (text.trim()) {
			tagError = { line: line.startsWith('“') ? line : `“${name}”: ${line}` };
		} else {
			text = name;
			tagError = { text, line };
		}
		announcement = '';
		void count();
		await tick();
		input?.closeList();
		if (focusLost()) input?.focus();
	}

	// The input keeps the focus, for the next tag.
	function pick(name: string, tag?: Pick | Tag | EntityRef) {
		text = '';
		tagError = null;
		writeError = '';
		const id = tag?.id ?? null;
		const same = (t: Pick) => (id !== null && t.id === id) || t.name.toLowerCase() === name.toLowerCase();
		if (chips.some(same)) return;
		const own = saved.find(same);
		if (own) off = off.filter((o) => o !== own.id);
		else setPicks([...picks, { id, name }]);
		announcement = `Added ${name}`;
		void count();
	}

	async function takeOff(chip: Pick) {
		const at = chips.indexOf(chip);
		if (picks.includes(chip)) setPicks(picks.filter((p) => p !== chip));
		else if (chip.id !== null) off = [...off, chip.id];
		announcement = '';
		tagError = null;
		writeError = '';
		void count();
		await tick();
		const next = root?.querySelectorAll<HTMLElement>('[data-take-off]')[at];
		if (next) next.focus();
		else input?.focus();
	}

	// Swaps a new name for the tag it looks like, in the same place.
	async function useExisting({ name, near_miss: near }: TagGain) {
		if (!near) return;
		const own = saved.find((t) => t.id === near.id);
		if (own) off = off.filter((o) => o !== own.id);
		const drop = own || picks.some((p) => p.id === near.id);
		setPicks(picks.flatMap((p) => (p.name !== name ? p : drop ? [] : { id: near.id, name: near.name })));
		void count();
		await tick();
		input?.focus();
	}

	async function keepNew(name: string) {
		addAnyway = [...addAnyway, name];
		await tick();
		if (focusLost()) input?.focus();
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

	function askInput(line: string) {
		tagError = { text, line };
		input?.closeList();
		input?.focus();
	}

	function save() {
		if (busy) return;
		if (text.trim()) return askInput(`Press Enter to add “${text.trim()}”, or clear it.`);
		if (!chips.length) {
			return askInput(
				mapping ? 'A mapping needs at least one tag. To stop tagging, delete the mapping.' : 'Pick a tag first.'
			);
		}
		if (!changed) return onclose();
		if (!counts) return;
		const req = { ...change(), existing: counts.people ? choice : ('now' as const) };
		const only = counts.outranked.length ? undefined : onlyAdded?.name;
		void write(
			async () => {
				const res = await api.saveTagMapping(req);
				const line = savedLine({
					existing: req.existing,
					changed: res.changed,
					onlyAdded: only,
					tookOff: req.remove.length > 0
				});
				return { line, mapping: res.mapping };
			},
			(e) => {
				const refused = refusedName(e);
				return refused === undefined ? toMessage(e) : refusal(refused, e);
			},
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
		const { id } = mapping;
		const names = losses.tags.map((t) => t.name);
		void write(
			async () => {
				const { lost } = await api.deleteTagMapping(id);
				return { line: deletedLine(names, lost), mapping: null };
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
	const loses = (n: number) => (n === 1 ? 'loses' : 'lose');
	const keeps = (l: TagLoss) =>
		l.keep
			? ` ${l.keep} ${l.keep === 1 ? 'keeps' : 'keep'} it, ${l.keep_reason === 'manual' ? 'because you added it yourself' : 'for another reason'}.`
			: '';
	function gainLine(a: TagGain): string {
		const gain = a.gain ? `${a.gain} ${a.gain === 1 ? 'gains' : 'gain'} it` : 'nobody gains it';
		const already = a.already ? `, ${a.already} already ${has(a.already)} it` : '';
		const removed = a.removed ? ` You removed it from ${a.removed}, so it stays off there.` : '';
		return `“${a.name}”: ${gain}${already}.${removed}`;
	}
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
					{#each losses.tags as l (l.id)}
						{@const who = l.lose ? peopleCount(l.lose) : 'nobody'}
						<p class="text-ink wrap-anywhere">
							{#if losses.tags.length === 1}
								{l.lose ? who : 'Nobody'} {l.lose > 1 ? 'lose' : 'loses'} “{l.name}”.{keeps(l)}
							{:else}
								“{l.name}”: {who} {l.lose > 1 ? 'lose' : 'loses'} it.{keeps(l)}
							{/if}
						</p>
					{/each}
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
								>{matchText(o)}{#if o.mapping}{' '}<span class="ml-3 text-muted">→ {o.mapping.tags.map((t) => t.name).join(', ')}</span>{/if}</span
							>
						</label>
					{/each}
				</fieldset>
			{/if}

			<div class="space-y-1">
				<p class="text-muted">Tags</p>
				<div class="flex flex-wrap items-center gap-2">
					{#each chips as c (c.name)}
						<span
							class="inline-flex min-w-0 items-center gap-1 rounded-full border border-rule bg-surface-2 px-2.5 py-1 text-sm text-ink"
						>
							<span class="min-w-0 wrap-anywhere">{c.name}</span>
							<button
								type="button"
								data-take-off
								onclick={() => takeOff(c)}
								aria-label={`Take off ${c.name}`}
								class="ml-0.5 -m-0.5 rounded p-0.5 text-muted hover:text-accent focus-visible:text-accent">×</button
							>
						</span>
					{/each}
					<TagAddInput bind:this={input} bind:value={text} exclude={chipIds} onpick={pick} {onclose} />
				</div>
				<p aria-live="polite" class="text-warn wrap-anywhere">{tagLine}</p>
				<p aria-live="polite" class="sr-only">{announcement}</p>
			</div>

			<div aria-live="polite" class="space-y-1 wrap-anywhere">
				{#if counting}
					<p class="text-muted">Counting…</p>
				{:else if countError}
					{@render countFailed(count)}
				{:else if mapping && !changed}
					{#if saved.length === 1}
						<p class="text-ink">
							{peopleCount(saved[0].tagged)}
							{has(saved[0].tagged)} this tag because of this mapping.
						</p>
					{:else}
						{#each saved as t (t.id)}
							<p class="text-ink">
								“{t.name}”: {peopleCount(t.tagged)}
								{has(t.tagged)} it because of this mapping.
							</p>
						{/each}
					{/if}
				{:else if counts}
					{#if onlyAdded && !counts.people}
						<p class="text-ink">
							{onlyAdded.already && !onlyAdded.removed
								? `Everyone who matches already has “${onlyAdded.name}”.`
								: 'Nobody else to tag.'}
						</p>
					{:else}
						<p class="text-ink">
							{counts.matches ? peopleCount(counts.matches) : 'Nobody'}
							{counts.matches > 1 ? 'match' : 'matches'}.
							{#if onlyAdded?.already}{onlyAdded.already} already {has(onlyAdded.already)} this tag.{/if}
						</p>
					{/if}
					{#if onlyAdded}
						{#if onlyAdded.removed}
							<p class="text-muted">
								You removed this tag from {onlyAdded.removed} of them, so it stays off there.
							</p>
						{/if}
					{:else}
						{#each counts.add as a (a.name)}
							<p class="text-ink">{gainLine(a)}</p>
						{/each}
						{#each counts.remove as l (l.id)}
							<p class="text-ink">“{l.name}”: {l.lose || 'nobody'} {l.lose ? loses(l.lose) : 'loses'} it.{keeps(l)}</p>
						{/each}
					{/if}
					{#each counts.outranked as l (l.id)}
						<p class="text-ink">
							“{l.name}”: {l.lose}
							{loses(l.lose)} it, because a less specific mapping gave it.
						</p>
					{/each}
					{#if counts.more_specific}
						<p class="text-muted">
							{counts.more_specific}
							{counts.more_specific === 1
								? 'other matches a more specific mapping and keeps'
								: 'others match a more specific mapping and keep'} its tags.
						</p>
					{/if}
				{/if}
			</div>

			{#if lookAlike?.near_miss}
				{@const a = lookAlike}
				{@const near = lookAlike.near_miss}
				<div class="flex flex-wrap items-center gap-2 rounded-theme border border-rule px-3 py-2">
					<p class="text-sm text-ink wrap-anywhere">
						{#if counts && counts.add.length > 1}“{a.name}” looks{:else}Looks{/if} a lot like <span
							class="font-semibold">{near.name}</span
						>{#if near.video_count !== undefined || near.people_count !== undefined}&nbsp;({usageCount(near)}){/if} — use
						that instead?
					</p>
					<button type="button" onclick={() => useExisting(a)} class="btn-accent px-3 py-1.5 text-sm">
						Use existing
					</button>
					<button type="button" onclick={() => keepNew(a.name)} class="btn-ghost px-3 py-1.5 text-sm"
						>Add as new anyway</button
					>
				</div>
			{/if}

			{#if counts?.people}
				<fieldset aria-label="People who already match" class="min-w-0 space-y-1">
					{#if counts.remove.length || (onlyAdded && !onlyAdded.gain)}
						{@render radio('now', 'Change them now')}
						{@render radio('refresh', 'Change each one when it is next refreshed')}
					{:else}
						{@render radio(
							'now',
							!onlyAdded
								? 'Tag them now'
								: onlyAdded.already || onlyAdded.removed
									? `Tag the other ${onlyAdded.gain} now`
									: `Tag the ${peopleCount(onlyAdded.gain)} now`
						)}
						{@render radio('refresh', 'Tag each one when it is next refreshed')}
					{/if}
				</fieldset>
			{/if}

			{#if toFiles.length}
				<p class="text-muted wrap-anywhere">
					{quotedList(toFiles)}
					{toFiles.length === 1 ? 'is' : 'are'} saved to files. The next writeback adds {toFiles.length === 1
						? 'it'
						: 'them'} to the videos these people act in.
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
					disabled={changed && chips.length > 0 && !counts}
					class="rounded-theme bg-accent px-3 py-1 text-accent-ink"
				>
					Save mapping
				</button>
			</div>
		{/if}
	</fieldset>
</div>
