<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '#lib/api.ts';
	import { activity } from '#lib/activity.svelte.ts';
	import { toMessage, videoCount, peopleCount, usageCount, tagCount, aliasHint } from '#lib/format.ts';
	import { findTagByName, cycleMessage } from '#lib/tagHierarchy.ts';
	import { syncScopeText, syncTotal } from '#lib/tagSource.ts';
	import type { EntityRef, Person, PersonAlias, Tag, Video } from '#lib/types.ts';
	import AsyncState from '#lib/components/shared/AsyncState.svelte';
	import Switch from '#lib/components/shared/Switch.svelte';
	import EntityVideos from '#lib/components/entity/EntityVideos.svelte';
	import EntityImageSlot from '#lib/components/entity/EntityImageSlot.svelte';
	import PeopleGrid from '#lib/components/entity/PeopleGrid.svelte';
	import FilmsRow from '#lib/components/entity/FilmsRow.svelte';
	import { filmsRow } from '#lib/filmsRow.svelte.ts';
	import { ServerSearch } from '#lib/serverSearch.svelte.ts';
	import CategoryPicker from '#lib/components/entity/CategoryPicker.svelte';
	import ConfirmDialog from '#lib/components/shared/ConfirmDialog.svelte';
	import WritebackBatchDialog from '#lib/components/writeback/WritebackBatchDialog.svelte';
	import NameEditControl from '#lib/components/entity/NameEditControl.svelte';
	import MergeOfferCard from '#lib/components/entity/MergeOfferCard.svelte';
	import AliasPanel from '#lib/components/person/AliasPanel.svelte';
	import TagHiddenReason from '#lib/components/entity/TagHiddenReason.svelte';
	import TagDeleteDialog from '#lib/components/entity/TagDeleteDialog.svelte';

	let tag = $state<Tag | null>(null);
	// Everyone with this tag or one under it, as the videos below are counted (F97).
	let people = $state<Person[]>([]);
	// Read from the tag payload and bound into AliasPanel (F43 RD7, HOLODEX-507), which
	// owns add/remove/merge-in; a rename turns the old name into one, so reloadTag resets it.
	let aliases = $state<PersonAlias[]>([]);
	// The grid's unfiltered count, bound up from EntityVideos (HOLODEX-501).
	let videoTotal = $state<number | null>(null);
	// Bumped by reloadTag so a mutation that changes the set (a merge-in, a child tag
	// attached) re-reads the grid.
	let gridRefresh = $state(0);
	let loading = $state(true);
	let error = $state('');

	const id = $derived(Number(page.params.id));
	const isOwner = $derived(activity.effectiveOwner); // owner AND Owner view on (F29)

	let toggleBusy = $state(false);
	let toggleError = $state('');
	let syncOpen = $state(false);
	const syncCounts = $derived(tag?.writeback_counts ?? { tagged: 0, from_actors: 0, leaving: 0 });
	let deleteOpen = $state(false); // TagDeleteDialog (HOLODEX-657)

	$effect(() => {
		const current = id;
		loading = true;
		error = '';
		api
			.getTag(current)
			.then((res) => {
				tag = res.tag;
				people = res.people ?? [];
				aliases = res.tag.aliases ?? [];
			})
			.catch((e) => (error = toMessage(e)))
			.finally(() => (loading = false));
	});

	// Films row (F56, design handoff §5) — see filmsRow.svelte.ts.
	const filmsState = filmsRow(() => id, 'tagId');

	// refreshGrid is false for a change that can't touch the video set (the poster image).
	async function reloadTag(refreshGrid = true) {
		if (!tag) return;
		try {
			const res = await api.getTag(tag.id);
			tag = res.tag;
			people = res.people ?? [];
			aliases = res.tag.aliases ?? [];
			if (refreshGrid) gridRefresh++;
		} catch {
			// Non-fatal — the mutation already succeeded; a full reload reconciles.
		}
	}

	// Rename (HOLODEX-269, docked-pencil NameEditControl beside the hero name). A 409
	// shows the merge offer inline; these two only cover the inline verdict's own
	// busy/error (NameEditControl owns the rest of the rename flow itself).
	let renameMergeBusy = $state(false);
	let renameMergeError = $state('');
	// Non-blocking near-miss advisory (F43 P1-5, mirrors AliasPanel's flagNearMiss) — a
	// fuzzy look-alike surfaced after a successful rename, distinct from the exact-name
	// `conflict` above.
	let nearMiss = $state<EntityRef | null>(null);
	let nearMissBusy = $state(false);
	let nearMissError = $state('');

	async function commitTagRename(value: string): Promise<{ ok: true } | { conflict: EntityRef }> {
		const res = await api.renameEntity('tag', id, value);
		if (res.conflict) return { conflict: res.conflict };
		await reloadTag();
		// Advisory-only fuzzy look-alike check, same as AliasPanel's post-add flagNearMiss and
		// the tag list page's manage-mode rename — must never block the rename that already
		// succeeded.
		try {
			nearMiss = (await api.nearMiss('tag', id, value)).near_miss;
		} catch {
			nearMiss = null;
		}
		return { ok: true };
	}

	async function mergeRenameConflict(mergeConflict: EntityRef, resolve: () => void) {
		renameMergeBusy = true;
		renameMergeError = '';
		try {
			await api.mergeEntities('tag', id, mergeConflict.id);
			resolve();
			await reloadTag();
		} catch (e) {
			renameMergeError = toMessage(e);
		} finally {
			renameMergeBusy = false;
		}
	}

	async function mergeNearMiss() {
		if (!nearMiss) return;
		nearMissBusy = true;
		nearMissError = '';
		try {
			await api.mergeEntities('tag', id, nearMiss.id);
			nearMiss = null;
			await reloadTag();
		} catch (e) {
			nearMissError = toMessage(e);
		} finally {
			nearMissBusy = false;
		}
	}

	async function keepNearMissSeparate() {
		if (!nearMiss) return;
		nearMissBusy = true;
		nearMissError = '';
		try {
			await api.dismissDuplicate('tag', id, nearMiss.id);
			nearMiss = null;
		} catch (e) {
			nearMissError = toMessage(e);
		} finally {
			nearMissBusy = false;
		}
	}

	// Posts immediately, no confirm step (HOLODEX-239, ADR-077 D1) — changing a
	// switch alone never enqueues a write, so it's the lowest-stakes control on the
	// card. tag is reassigned from the PATCH response so the switch and the
	// sync text change without a refetch.
	async function setWriteback(which: 'enabled' | 'from_people', on: boolean) {
		if (!tag || toggleBusy) return;
		toggleBusy = true;
		toggleError = '';
		try {
			tag = (await api.setTagWriteback(tag.id, { [which]: on })).tag;
		} catch (e) {
			toggleError = toMessage(e);
		} finally {
			toggleBusy = false;
		}
	}

	// ── Parent (F50 S8, ADR-075 D1, HOLODEX-259) ─────────────────────────────────────
	// Existing-tags-only, no create-on-typo, same discipline as the /tags list's
	// Manage-mode parent control; the matching logic is shared via #lib/tagHierarchy.
	// The datalist is fed by GET /search's tag group as the owner types (HOLODEX-586),
	// never a whole-table read.
	const parentSearch = new ServerSearch<Tag>(async (q) => (await api.search(q)).tags ?? []);
	let parentOpen = $state(false);
	let parentValue = $state('');
	let parentBusy = $state(false);
	let parentError = $state('');
	let parentInput = $state<HTMLInputElement | null>(null);

	async function openParentAdd() {
		parentValue = '';
		parentError = '';
		parentOpen = true;
		await Promise.resolve();
		parentInput?.focus();
	}

	function closeParentAdd() {
		parentOpen = false;
		parentError = '';
		parentSearch.set('');
	}

	// × on the chip clears immediately, no confirm — the lowest-stakes control on
	// this card (same precedent as the writeback toggle above).
	async function applyParent(parentId: number | null) {
		if (!tag || parentBusy) return;
		parentBusy = true;
		parentError = '';
		try {
			const res = await api.setTagParent(tag.id, parentId);
			if (res.cycle) {
				parentError = cycleMessage(tag.name);
				return;
			}
			await reloadTag();
			closeParentAdd();
		} catch (e) {
			parentError = toMessage(e);
		} finally {
			parentBusy = false;
		}
	}

	// Resolves the typed name with its own search rather than the datalist's rows, which
	// may answer an older query; the search ranks an exact name first.
	async function submitParentAdd(e: SubmitEvent) {
		e.preventDefault();
		if (!tag) return;
		const name = parentValue.trim();
		if (!name || parentBusy) return;
		let match: Tag | undefined;
		try {
			match = findTagByName((await api.search(name)).tags ?? [], name, tag.id);
		} catch (err) {
			parentError = toMessage(err);
			return;
		}
		if (!match) {
			parentError = `No tag named "${name}".`;
			return;
		}
		applyParent(match.id);
	}

	// ── Children (F50 S8, ADR-075 D1, HOLODEX-259) ───────────────────────────────────
	// "+ Add child" resolves-or-creates by name, same idiom as categories/[id]'s
	// "+ Add tag". A brand-new tag or a childless root attaches immediately (low blast
	// radius); a candidate that already has its own parent or children interrupts with
	// a confirm first, since attaching it here would relocate an established branch —
	// see docs/design/tag-detail-hierarchy-reparent-confirm-handoff.md.
	let childOpen = $state(false);
	let childValue = $state('');
	let childBusy = $state(false);
	let childError = $state('');
	let childInput = $state<HTMLInputElement | null>(null);
	let childRemoveBusy = $state<number | null>(null);

	let confirmCandidate = $state<Tag | null>(null);
	let confirmBusy = $state(false);
	let confirmError = $state('');

	async function openChildAdd() {
		childValue = '';
		childError = '';
		childOpen = true;
		await Promise.resolve();
		childInput?.focus();
	}

	function closeChildAdd() {
		childOpen = false;
		childValue = '';
		childError = '';
	}

	function childCycleMessage(childName: string, parentName: string): string {
		return `Can't move "${childName}" here — ${parentName} is already under it.`;
	}

	// Returns true on a cycle (caller surfaces the error in whichever surface was
	// showing — the add-child form or the confirm dialog); reloads the current tag's
	// Children on success.
	async function attachChild(childId: number): Promise<boolean> {
		if (!tag) return false;
		const res = await api.setTagParent(childId, tag.id);
		if (res.cycle) return true;
		await reloadTag();
		return false;
	}

	async function submitChild(e: SubmitEvent) {
		e.preventDefault();
		if (!tag) return;
		const name = childValue.trim();
		if (!name || childBusy) return;
		childBusy = true;
		childError = '';
		try {
			const { tag: resolved } = await api.resolveOrCreateTag(name);
			const candidate = (await api.getTag(resolved.id)).tag;
			const hasSubtree = (candidate.ancestors?.length ?? 0) > 0 || (candidate.children?.length ?? 0) > 0;
			if (!hasSubtree) {
				if (await attachChild(candidate.id)) {
					childError = childCycleMessage(candidate.name, tag.name);
					return;
				}
				closeChildAdd();
			} else {
				// Focus the input before opening the dialog so ConfirmDialog captures it
				// as the trigger and returns focus here on cancel/close, not the "Add"
				// button (per the handoff's §3/§5 focus-restoration requirement).
				childInput?.focus();
				confirmCandidate = candidate;
			}
		} catch (err) {
			childError = toMessage(err);
		} finally {
			childBusy = false;
		}
	}

	async function confirmMove() {
		if (!confirmCandidate || !tag) return;
		confirmBusy = true;
		confirmError = '';
		try {
			if (await attachChild(confirmCandidate.id)) {
				confirmError = childCycleMessage(confirmCandidate.name, tag.name);
				return;
			}
			confirmCandidate = null;
			closeChildAdd();
		} catch (err) {
			confirmError = toMessage(err);
		} finally {
			confirmBusy = false;
		}
	}

	function cancelMove() {
		confirmCandidate = null;
		confirmError = '';
	}

	async function removeChild(childId: number) {
		if (!tag || childRemoveBusy) return;
		childRemoveBusy = childId;
		childError = '';
		try {
			await api.setTagParent(childId, null);
			await reloadTag();
		} catch (e) {
			childError = toMessage(e);
		} finally {
			childRemoveBusy = null;
		}
	}

	// ── Categories (HOLODEX-240, ADR-078, HOLODEX-259) ───────────────────────────────
	// Exact port of categories/[id]'s member-tag idiom, direction-inverted: this tag
	// owns many categories rather than a category owning many tags.
	// The picker searches the server itself (HOLODEX-586); no category list is loaded here.
	let catPickerOpen = $state(false);
	let catRemoveBusy = $state<number | null>(null);
	let catError = $state('');

	function openCatPicker() {
		catError = '';
		catPickerOpen = true;
	}

	async function removeCategory(categoryId: number) {
		if (!tag || catRemoveBusy) return;
		catRemoveBusy = categoryId;
		catError = '';
		try {
			await api.unassignCategoryTags(categoryId, [tag.id]);
			await reloadTag();
		} catch (e) {
			catError = toMessage(e);
		} finally {
			catRemoveBusy = null;
		}
	}
</script>

{#snippet entityChip(href: string, name: string, onRemove: () => void, busy: boolean, ariaLabel: string)}
	<!-- The curation-chip idiom (categories/[id], media/[id]'s Tags section). -->
	<span
		class="curation-chip group relative inline-flex items-center gap-1 rounded-full border border-rule bg-surface-2 px-2.5 py-1 text-sm text-ink"
	>
		<a href={href} class="hover:text-accent focus-visible:text-accent">{name}</a>
		<span class="curation-actions ml-0.5 inline-flex items-center">
			<button
				type="button"
				onclick={onRemove}
				disabled={busy}
				aria-label={ariaLabel}
				class="rounded p-0.5 -m-0.5 text-muted hover:text-accent focus-visible:text-accent"
			>
				×
			</button>
		</span>
	</span>
{/snippet}

{#snippet writebackSwitch(which: 'enabled' | 'from_people', when: (name: string) => string, on: boolean)}
	<div class="flex items-center justify-between gap-3 pl-3 text-sm text-ink">
		<span class="min-w-0 wrap-anywhere">{when(`“${tag?.name}”`)}</span>
		<span class="shrink-0">
			<Switch
				checked={on}
				label={on ? 'On' : 'Off'}
				ariaLabel={`Save ${tag?.name} to a video's file ${when(tag?.name ?? '')}`}
				disabled={toggleBusy}
				onclick={() => setWriteback(which, !on)}
			/>
		</span>
	</div>
{/snippet}

{#snippet plainLink(href: string, name: string)}
	<a href={href} class="rounded-theme bg-surface-2 px-2.5 py-1 text-sm text-ink hover:text-accent">{name}</a>
{/snippet}

<AsyncState {loading} error={error || (!tag ? 'Not found.' : '')}>
	<EntityVideos
		backHref="/tags"
		backLabel="All tags"
		name={tag?.name ?? ''}
		facet={{ tag: [id] }}
		bind:total={videoTotal}
		refreshKey={gridRefresh}
		empty="No videos for this tag."
		scrollKey={`tag:${id}`}
	>
		{#snippet hero()}
			<!-- Ancestor breadcrumb (F50 S8, ADR-075 D1 P1-3) — scoped to this page only
			     (skipped on media-page chips and /tags pills, per the design handoff). -->
			{#if tag?.ancestors?.length}
				<p class="text-sm text-muted">{tag.ancestors.join(' › ')} ›</p>
			{/if}
			<NameEditControl
				name={tag?.name ?? ''}
				{isOwner}
				onCommit={commitTagRename}
				label="tag"
				headingClass="skin-title text-2xl font-semibold text-ink"
				hint={tag ? aliasHint(tag.name) : undefined}
			>
				{#snippet verdict(c, resolve)}
					<MergeOfferCard
						noun="tag"
						entityName={tag?.name ?? ''}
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
			{#if nearMiss}
				<!-- Non-blocking near-miss (P1-5): the rename already saved; this is an advisory
				     nudge, distinct from the blocking exact-name conflict above (mirrors AliasPanel). -->
				<div class="space-y-2 rounded-theme border border-rule bg-surface-2 p-3" aria-live="polite">
					<p class="text-sm text-ink">
						Saved. Looks a lot like <span class="font-semibold">{nearMiss.name}</span>
						({usageCount(nearMiss)}) — merge them?
					</p>
					<div class="flex flex-wrap items-center gap-2">
						<button onclick={mergeNearMiss} disabled={nearMissBusy} class="btn-accent px-3 py-1.5 text-sm">
							Yes, merge them in
						</button>
						<button
							onclick={keepNearMissSeparate}
							disabled={nearMissBusy}
							class="btn-ghost px-3 py-1.5 text-sm"
						>
							No, keep separate
						</button>
					</div>
					{#if nearMissError}
						<p class="text-sm text-warn">{nearMissError}</p>
					{/if}
				</div>
			{/if}
			{#if videoTotal != null}<p class="text-sm text-muted">{videoCount(videoTotal)}{#if isOwner && tag}<TagHiddenReason {tag} />{/if}{#if people.length}{' · '}{peopleCount(people.length)}{/if}</p>{/if}
		{/snippet}

		{#snippet detail()}
			<!-- Hierarchy & categories (F50/HOLODEX-240, HOLODEX-259): parent, direct
			     children, and category memberships. Read states are visible to every
			     visitor (matching the ancestor breadcrumb above); only the add/×
			     affordances are owner-gated. -->
			{#if tag}
				{@const t = tag}
				<!-- The tag's poster (F82, list-views handoff "Tag page"): the image the Tags page's
				     Posters view shows. Owners always see the slot; a visitor sees it only when there
				     is an image. 16:9 like the Posters card, contained (never cropped), no halo. -->
				{#if isOwner || t.image_url}
					<section class="space-y-2">
						<h2 class="text-xs uppercase tracking-wide text-muted">Image</h2>
						<EntityImageSlot
							entityId={t.id}
							entityName={t.name}
							role="poster"
							label="Poster"
							url={t.image_url}
							{isOwner}
							halo={[]}
							uploadButton
							frameClass="h-[90px] w-40"
							upload={api.uploadTagImage}
							remove={api.deleteTagImage}
							onchanged={() => reloadTag(false)}
						/>
					</section>
				{/if}
				<!-- Aliases (F43 RD7, HOLODEX-507): identity reads above taxonomy, as on the
				     film and studio pages. Rename stays on the hero's NameEditControl. -->
				<AliasPanel
					entityType="tag"
					entityId={t.id}
					entityName={t.name}
					bind:aliases
					{isOwner}
					onmerged={() => reloadTag()}
				/>
				<section class="space-y-3 rounded-theme border border-rule bg-surface p-4">
					<h2 class="text-xs uppercase tracking-wide text-muted">Hierarchy &amp; categories</h2>

					<div class="space-y-1.5">
						<h3 class="text-xs uppercase tracking-wide text-muted">Parent</h3>
						<div class="flex flex-wrap items-center gap-2">
							{#if t.parent_tag_id}
								{@const parentName = t.ancestors?.[t.ancestors.length - 1] ?? '—'}
								{#if isOwner}
									{@render entityChip(
										`/tags/${t.parent_tag_id}`,
										parentName,
										() => applyParent(null),
										parentBusy,
										`Clear parent ${parentName}`
									)}
								{:else}
									{@render plainLink(`/tags/${t.parent_tag_id}`, parentName)}
								{/if}
							{:else if !isOwner}
								<p class="text-sm text-muted">No parent — this is a root tag.</p>
							{/if}

							{#if isOwner}
								{#if parentOpen}
									<form onsubmit={submitParentAdd} class="inline-flex flex-wrap items-center gap-2">
										<input
											bind:this={parentInput}
											bind:value={parentValue}
											oninput={() => parentSearch.set(parentValue)}
											type="text"
											list="parent-options"
											placeholder="Parent tag"
											aria-label="Set parent"
											class="rounded-theme border border-rule bg-surface px-3 py-1.5 text-sm text-ink focus:border-accent focus:outline-none"
										/>
										<datalist id="parent-options">
											{#each parentSearch.items.filter((x) => x.id !== t.id) as opt (opt.id)}
												<option value={opt.name}></option>
											{/each}
										</datalist>
										<button type="submit" disabled={parentBusy} class="btn-accent px-3 py-1.5 text-sm">
											Set parent
										</button>
										<button
											type="button"
											onclick={closeParentAdd}
											disabled={parentBusy}
											class="btn-quiet px-3 py-1.5 text-sm"
										>
											Cancel
										</button>
									</form>
								{:else}
									<button type="button" onclick={openParentAdd} class="btn-quiet px-3 py-1.5 text-sm">
										+ Set parent
									</button>
								{/if}
							{/if}
						</div>
						{#if parentError}<p class="text-sm text-warn">{parentError}</p>{/if}
					</div>

					<div class="space-y-1.5 border-t border-rule pt-3">
						<h3 class="text-xs uppercase tracking-wide text-muted">
							Children{t.children?.length ? ` · ${t.children.length}` : ''}
						</h3>
						<div class="flex flex-wrap items-center gap-2">
							{#each t.children ?? [] as c (c.id)}
								{#if isOwner}
									{@render entityChip(
										`/tags/${c.id}`,
										c.name,
										() => removeChild(c.id),
										childRemoveBusy === c.id,
										`Remove child ${c.name}`
									)}
								{:else}
									{@render plainLink(`/tags/${c.id}`, c.name)}
								{/if}
							{/each}
							{#if !t.children?.length && !isOwner}
								<p class="text-sm text-muted">No children.</p>
							{/if}

							{#if isOwner}
								{#if childOpen}
									<form onsubmit={submitChild} class="inline-flex flex-wrap items-center gap-2">
										<input
											bind:this={childInput}
											bind:value={childValue}
											type="text"
											placeholder="Add a child"
											aria-label="Add a child"
											class="rounded-theme border border-rule bg-surface px-3 py-1.5 text-sm text-ink focus:border-accent focus:outline-none"
										/>
										<button type="submit" disabled={childBusy} class="btn-accent px-3 py-1.5 text-sm">
											Add
										</button>
										<button
											type="button"
											onclick={closeChildAdd}
											disabled={childBusy}
											class="btn-quiet px-3 py-1.5 text-sm"
										>
											Cancel
										</button>
									</form>
								{:else}
									<button type="button" onclick={openChildAdd} class="btn-quiet px-3 py-1.5 text-sm">
										+ Add child
									</button>
								{/if}
							{/if}
						</div>
						{#if childError}<p class="text-sm text-warn">{childError}</p>{/if}
					</div>

					<div class="space-y-1.5 border-t border-rule pt-3">
						<h3 class="text-xs uppercase tracking-wide text-muted">
							Categories{t.categories?.length ? ` · ${t.categories.length}` : ''}
						</h3>
						<div class="flex flex-wrap items-center gap-2">
							{#each t.categories ?? [] as c (c.id)}
								{#if isOwner}
									{@render entityChip(
										`/categories/${c.id}`,
										c.name,
										() => removeCategory(c.id),
										catRemoveBusy === c.id,
										`Remove category ${c.name}`
									)}
								{:else}
									{@render plainLink(`/categories/${c.id}`, c.name)}
								{/if}
							{/each}
							{#if !t.categories?.length && !isOwner}
								<p class="text-sm text-muted">No categories.</p>
							{/if}

							{#if isOwner}
								<button type="button" onclick={openCatPicker} class="btn-quiet px-3 py-1.5 text-sm">
									+ Add category
								</button>
							{/if}
						</div>
						{#if catError}<p class="text-sm text-warn">{catError}</p>{/if}
					</div>
				</section>
			{/if}

			<!-- Details (HOLODEX-239, ADR-077): writeback inclusion toggle + manual sync
			     trigger, the tag-scoped analog of CurationChip's "don't write" glyph. Two
			     dt/dd rows in one card, not a single hard-coded control.
			     Non-owners see nothing (mirrors people/[id]'s activity.effectiveOwner gating). -->
			{#if isOwner && tag}
				<section class="space-y-3 rounded-theme border border-rule bg-surface p-4">
					<h2 class="text-xs uppercase tracking-wide text-muted">Details</h2>
					<dl class="space-y-3 text-sm">
						<!-- Two independent switches (F98, person-tag-writeback-handoff.md D1): the tag is
						     saved to a file when either applies. -->
						<div>
							<dt class="text-ink">File writeback</dt>
							<dd class="space-y-1.5 text-xs text-muted">
								<p class="wrap-anywhere">Save “{tag.name}” to a video's file:</p>
								{@render writebackSwitch('enabled', (n) => `when the video is tagged ${n}`, tag.writeback_enabled ?? true)}
								{@render writebackSwitch(
									'from_people',
									(n) => `when ${n} comes from one of its actors`,
									tag.writeback_from_people ?? false
								)}
								{#if toggleError}
									<p role="alert" class="text-warn">{toggleError}</p>
								{/if}
							</dd>
						</div>

						<div class="flex items-center justify-between gap-3 border-t border-rule pt-3">
							<div>
								<dt class="text-ink">Sync to files</dt>
								<dd class="text-xs text-muted">
									{syncScopeText(syncCounts, tag.writeback_from_people ?? false)}
								</dd>
							</div>
							<button
								type="button"
								onclick={() => (syncOpen = true)}
								disabled={!syncTotal(syncCounts)}
								class="btn-accent shrink-0 px-3 py-1.5 text-sm"
							>
								Sync writeback now
							</button>
						</div>
					</dl>
				</section>
				<!-- Manage (HOLODEX-657): the film page's Manage block, one outlined danger button;
				     no split, because tags have no Trash. -->
				<section class="space-y-2 border-t border-rule pt-4">
					<h2 class="text-xs uppercase tracking-wide text-muted">Manage</h2>
					<button
						type="button"
						onclick={() => (deleteOpen = true)}
						class="rounded-theme border border-warn px-3 py-1.5 text-sm text-warn hover:bg-warn/10"
					>
						Delete tag
					</button>
				</section>
			{/if}

			{#key id}
				<PeopleGrid title="People" {people} limit={24} />
			{/key}
		{/snippet}
		{#snippet footer()}
			<FilmsRow films={filmsState.films} />
		{/snippet}
	</EntityVideos>
</AsyncState>

{#if syncOpen && tag}
	{@const t = tag}
	<WritebackBatchDialog
		scopeLabel={t.name}
		videoCountHint={syncTotal(syncCounts)}
		trigger={() => api.syncTagWriteback(t.id)}
		batchStatus={api.writebackBatchStatus}
		onclose={() => (syncOpen = false)}
		onapplied={() => void reloadTag()}
	/>
{/if}

{#if deleteOpen && tag}
	<TagDeleteDialog
		id={tag.id}
		name={tag.name}
		oncancel={() => (deleteOpen = false)}
		ondeleted={() => goto('/tags')}
	/>
{/if}

{#if catPickerOpen && tag}
	{@const t = tag}
	<CategoryPicker
		tagIds={[t.id]}
		mode="add"
		onclose={() => (catPickerOpen = false)}
		onapplied={reloadTag}
	/>
{/if}

{#if confirmCandidate && tag}
	{@const candidate = confirmCandidate}
	{@const parentName = candidate.ancestors?.[candidate.ancestors.length - 1]}
	<ConfirmDialog
		title={`Move "${candidate.name}" here?`}
		confirmLabel="Move it here"
		variant="destructive"
		busy={confirmBusy}
		error={confirmError}
		onconfirm={confirmMove}
		oncancel={cancelMove}
	>
		{#snippet body()}
			{#if parentName}
				<p>
					“{candidate.name}” is currently under “{parentName}”. Moving it here removes it from that
					parent — {parentName}'s other children are unaffected.
				</p>
			{/if}
			{#if candidate.children?.length}
				<p>
					“{candidate.name}” has {tagCount(candidate.children.length)} of its own. They'll move here
					along with it — nothing is deleted, but its whole branch relocates.
				</p>
			{/if}
		{/snippet}
	</ConfirmDialog>
{/if}
