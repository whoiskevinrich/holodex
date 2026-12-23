<script lang="ts">
	// The tags on one video or person (F97, docs/design/person-tags-handoff.md): the chips and,
	// for the owner, "+ Add tag" with its form, near-miss offer and error line. Moved out of the
	// media page so both pages share one form. The caller keeps the heading and the chip order,
	// and keys the component by entity, so moving to another person closes the form.
	import { tick } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { toMessage, usageCount } from '#lib/format.ts';
	import type { EntityRef, Tag } from '#lib/types.ts';
	import TagAddInput from './TagAddInput.svelte';
	import TagLinkChip from './TagLinkChip.svelte';

	let {
		entityId,
		tags,
		isOwner,
		attach,
		detach,
		onchanged,
		limit
	}: {
		// The video or person the tags are on; handed back to attach and detach.
		entityId: number;
		tags: Tag[];
		isOwner: boolean;
		attach: (entityId: number, name: string) => Promise<{ tag: Tag }>;
		detach: (entityId: number, tagId: number) => Promise<unknown>;
		// Re-reads `tags` after a change.
		onchanged: () => Promise<void>;
		// Chips shown at rest before "+N more" (D2). Absent: all of them.
		limit?: number;
	} = $props();

	// addOpen reveals the add-tag input (a UI-only toggle, not a mutation).
	// justAdded remembers the tag the last successful add resolved to, so "Use
	// existing" (below) knows which link to drop when swapping onto the near-miss.
	let addOpen = $state(false);
	let addValue = $state('');
	let input = $state<TagAddInput | null>(null);
	let addButton = $state<HTMLButtonElement | null>(null);
	let row = $state<HTMLDivElement | null>(null);
	let busy = $state(false);
	let error = $state('');
	let nearMiss = $state<EntityRef | null>(null);
	let justAdded = $state<EntityRef | null>(null);
	let expanded = $state(false);

	const tagIds = $derived(new Set(tags.map((t) => t.id)));
	// Every chip shows while adding, so a tag just added is never behind "+N more".
	const hidden = $derived(limit === undefined || expanded || addOpen ? 0 : Math.max(0, tags.length - limit));
	const shown = $derived(hidden ? tags.slice(0, limit) : tags);

	function resetForm() {
		addValue = '';
		error = '';
		nearMiss = null;
		justAdded = null;
	}

	async function openAdd() {
		resetForm();
		addOpen = true;
		await tick();
		input?.focus();
	}

	// Done or Esc: the form closes and focus goes back to "+ Add tag".
	async function closeAdd() {
		// Esc reaches here too, so honour Done's disabled-while-busy: an add in flight
		// would otherwise land its near-miss nudge on a closed form.
		if (busy) return;
		resetForm();
		addOpen = false;
		await tick();
		addButton?.focus();
	}

	function dismissNearMiss() {
		nearMiss = null;
		justAdded = null;
	}

	// Shared busy/error/finally scaffolding for the three tag mutations below.
	// formatError lets a caller (addTag) turn a specific status into its own
	// copy; everything else falls back to the usual toMessage(err).
	async function runAction(fn: () => Promise<void>, formatError?: (err: unknown) => string) {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await fn();
		} catch (err) {
			error = formatError ? formatError(err) : toMessage(err);
		} finally {
			busy = false;
		}
	}

	// The form stays open for the next tag (HOLODEX-519 D1): a successful add clears the
	// input and a failed one keeps the text to correct. Resolves to the attached tag.
	async function addTag(raw: string): Promise<Tag | undefined> {
		const name = raw.trim();
		if (!name || busy) return;
		// Text typed while the add is in flight is the next tag, not this one — keep it.
		const typed = addValue;
		let added: Tag | undefined;
		dismissNearMiss();
		await runAction(
			async () => {
				const { tag } = await attach(entityId, name);
				added = tag;
				justAdded = { id: tag.id, name: tag.name };
				if (addValue === typed) addValue = '';
				// Fire-and-forget: the detail refetch and the near-miss check are
				// independent, so don't serialize them (mirrors /tags' reload()-then-
				// nearMiss() concurrency).
				void onchanged();
				// Non-blocking near-miss (mirrors /tags' actionNearMiss, F43 P1-5): advisory,
				// shown after the attach already succeeded.
				const nm = await api.nearMiss('tag', tag.id, name).then((r) => r.near_miss);
				if (nm) nearMiss = nm;
			},
			(err) =>
				err instanceof ApiError && err.status === 422
					? `'${name}' is on the deny-list.`
					: toMessage(err)
		);
		return added;
	}

	function submitAdd(e: SubmitEvent) {
		e.preventDefault();
		// Through the input, so the Add button refreshes suggestions and announces like Enter.
		input?.addTyped();
	}

	// "Use existing": swap the just-added tag for the near-miss it looks like —
	// attach-by-name resolves the near-miss's exact name to its existing id (no new
	// row), then detach the tag the add just created/resolved. Sequenced, not
	// concurrent: if the add fails, the just-added tag is left alone (no data loss);
	// only once the add has actually succeeded does the swap remove it, so a failure
	// here leaves both tags attached instead of neither.
	async function useNearMiss() {
		if (!nearMiss || !justAdded) return;
		const target = entityId;
		const nearMissName = nearMiss.name;
		const justAddedId = justAdded.id;
		await runAction(async () => {
			await attach(target, nearMissName);
			await detach(target, justAddedId);
			await onchanged();
			// The swap only settles the nudge; anything typed since is the next tag.
			dismissNearMiss();
		});
	}

	// Focus goes to the chip that takes the removed one's place, else to "+ Add tag" (or the
	// open form's input), unless the owner has moved it elsewhere in the meantime.
	async function removeTag(tagId: number) {
		const at = shown.findIndex((t) => t.id === tagId);
		await runAction(async () => {
			await detach(entityId, tagId);
			await onchanged();
		});
		await tick();
		const now = document.activeElement;
		if (now && now !== document.body && !now.closest('[data-tag-chip]')) return;
		const next = row?.querySelectorAll<HTMLButtonElement>('[data-tag-chip] button')[at];
		if (next) next.focus();
		else if (addOpen) input?.focus();
		else addButton?.focus();
	}
</script>

<div bind:this={row} class="flex flex-wrap items-center gap-2">
	{#each shown as t (t.id)}
		<span data-tag-chip class="contents">
			<TagLinkChip tag={t} {busy} onremove={isOwner ? removeTag : undefined} />
		</span>
	{/each}

	<!-- One button for both states, so a keyboard press keeps its focus. -->
	{#if limit !== undefined && !addOpen && tags.length > limit}
		<button
			type="button"
			onclick={() => (expanded = !expanded)}
			aria-expanded={expanded}
			aria-label={hidden ? `Show ${hidden} more tags` : undefined}
			class="btn-quiet px-3 py-1.5 text-sm">{hidden ? `+${hidden} more` : 'Show less'}</button
		>
	{/if}

	{#if isOwner}
		{#if addOpen}
			<form onsubmit={submitAdd} class="inline-flex items-center gap-2">
				<TagAddInput bind:this={input} bind:value={addValue} exclude={tagIds} onadd={addTag} onclose={closeAdd} />
				<button type="submit" disabled={busy} class="btn-accent px-3 py-1.5 text-sm">Add</button>
				<button type="button" onclick={closeAdd} disabled={busy} class="btn-quiet px-3 py-1.5 text-sm">
					Done
				</button>
			</form>
		{:else}
			<button type="button" bind:this={addButton} onclick={openAdd} class="btn-quiet px-3 py-1.5 text-sm"
				>+ Add tag</button
			>
		{/if}
	{/if}
</div>

{#if nearMiss}
	<!-- Non-blocking near-miss nudge (F43 P1-5, verbatim copy from /tags'
	     actionNearMiss card) — the attach already succeeded; this only offers
	     to consolidate onto the look-alike instead. -->
	<div class="flex flex-wrap items-center gap-2 rounded-theme border border-rule bg-surface-2 px-3 py-2">
		<p class="text-sm text-ink">
			Looks a lot like <span class="font-semibold">{nearMiss.name}</span>
			({usageCount(nearMiss)}) — use that instead?
		</p>
		<button type="button" onclick={useNearMiss} disabled={busy} class="btn-accent px-3 py-1.5 text-sm">
			Use existing
		</button>
		<button type="button" onclick={dismissNearMiss} disabled={busy} class="btn-ghost px-3 py-1.5 text-sm">
			Add as new anyway
		</button>
	</div>
{/if}
{#if error}
	<p class="text-sm text-warn">{error}</p>
{/if}
