<script lang="ts">
	// Tag mappings (F100, docs/design/provider-value-tags-handoff.md, "Owner area: Tag mappings"): every
	// value that gives a tag, by attribute, each changed or deleted in the person page's own
	// editor. A deleted row leaves a line in its place until the owner leaves the page.
	import { tick } from 'svelte';
	import { api } from '#lib/api.ts';
	import { peopleCount, toMessage } from '#lib/format.ts';
	import { matchText, type TagMappingResult } from '#lib/tagMapping.ts';
	import type { Tag, TagMapping } from '#lib/types.ts';
	import TagMappingEditor from '#lib/components/curation/TagMappingEditor.svelte';
	import TagLinkChip from '#lib/components/entity/TagLinkChip.svelte';

	// `line`: what the last write did. With `gone`, it is all that is left of the row.
	type Row = { mapping: TagMapping; line?: string; gone?: boolean };

	let rows = $state.raw<Row[]>([]);
	let loading = $state(true);
	let error = $state('');
	let open = $state<{ id: number; deleting: boolean } | null>(null);
	let busy = $state(false);
	let latest = $state(''); // the last write's line, announced
	let list = $state<HTMLElement | null>(null);

	const count = $derived(rows.filter((r) => !r.gone).length);
	const groups = $derived.by(() => {
		const byField = new Map<string, Row[]>();
		for (const r of rows) {
			const key = r.mapping.field_key;
			byField.set(key, [...(byField.get(key) ?? []), r]);
		}
		return [...byField.values()];
	});

	$effect(() => {
		api
			.listTagMappings()
			.then((found) => (rows = found.map((mapping) => ({ mapping }))))
			.catch((e) => (error = toMessage(e)))
			.finally(() => (loading = false));
	});

	// One change can move people between other mappings, so every count is read again.
	async function reread() {
		try {
			const found = await api.listTagMappings();
			const next: Row[] = found.map((mapping) => ({
				mapping,
				line: rows.find((r) => r.mapping.id === mapping.id)?.line
			}));
			rows.forEach((r, i) => {
				if (r.gone) next.splice(Math.min(i, next.length), 0, r);
			});
			rows = next;
		} catch {
			// The write landed and its own row shows it; the other counts wait for a reload.
		}
	}

	async function done(id: number, { line, mapping }: TagMappingResult) {
		rows = rows.map((r) =>
			r.mapping.id === id ? { mapping: mapping ?? r.mapping, line, gone: !mapping } : r
		);
		latest = line;
		await reread();
		busy = false;
		await close();
	}

	async function toggle(id: number, deleting: boolean) {
		if (busy) return;
		if (open?.id === id && open.deleting === deleting) await close();
		else open = { id, deleting };
	}

	// The focus goes back to the button that opened the editor, or to the line of a deleted row.
	async function close() {
		if (!open) return;
		const { id, deleting } = open;
		open = null;
		await tick();
		const row = list?.querySelector(`[data-row="${id}"]`);
		row?.querySelector<HTMLElement>(`[data-line], ${deleting ? '[data-remove]' : '[data-change]'}`)?.focus();
	}
</script>

<div class="space-y-5">
	<p class="text-sm text-muted">
		Values that add a tag by themselves. Make one from an attribute on any person's page.
	</p>

	{#if loading}
		<p class="py-16 text-center text-sm text-muted">Loading…</p>
	{:else if error}
		<p class="py-16 text-center text-sm text-warn" role="alert">{error}</p>
	{:else if rows.length === 0}
		<p class="py-16 text-center text-sm text-muted">
			No tag mappings yet. Make one with “Map to tag” beside an attribute on any person's page.
		</p>
	{:else}
		<section bind:this={list} class="rounded-theme border border-rule bg-surface">
			<h2 class="px-3 pb-2 pt-3 text-xs uppercase tracking-wide text-muted">People · {count}</h2>
			{#each groups as group (group[0].mapping.field_key)}
				<h3 class="border-t border-rule px-3 py-2 text-sm text-ink">{group[0].mapping.label}</h3>
				{#each group as r (r.mapping.id)}
					{@const m = r.mapping}
					{@const what = `${m.label} ${matchText(m)}`}
					<div data-row={m.id} class="border-t border-rule px-3 py-2.5 text-sm">
						{#if r.gone}
							<p data-line tabindex="-1" class="text-xs text-muted focus:outline-none">{r.line}</p>
						{:else}
							<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
								<span class="min-w-0 basis-full text-ink wrap-anywhere sm:basis-72">{matchText(m)}</span>
								<span class="flex min-w-0 items-center gap-3 sm:w-40">
									<span class="text-muted" aria-hidden="true">→</span>
									<TagLinkChip tag={m.tag as Tag} />
								</span>
								<span class="text-xs tabular-nums text-muted">{peopleCount(m.tagged)}</span>
								{#if m.blocked}
									<span class="text-xs text-warn">Blocked: this name is on the deny-list</span>
								{/if}
								<span class="flex basis-full gap-2 sm:ml-auto sm:basis-auto">
									<button
										type="button"
										data-change
										onclick={() => toggle(m.id, false)}
										aria-expanded={open?.id === m.id && !open.deleting}
										aria-label={`Change mapping: ${what}`}
										class="btn-ghost px-2 py-1 text-xs">Change</button
									>
									<button
										type="button"
										data-remove
										onclick={() => toggle(m.id, true)}
										aria-expanded={open?.id === m.id && open.deleting}
										aria-label={`Delete mapping: ${what}`}
										class="btn-ghost px-2 py-1 text-xs">Delete</button
									>
								</span>
							</div>
							{#if r.line}
								<p class="mt-1 text-xs text-muted">{r.line}</p>
							{/if}
							{#if open?.id === m.id}
								{#key open.deleting}
									<TagMappingEditor
										fieldKey={m.field_key}
										label={m.label}
										values={[
											{
												value: m.value,
												in_force: m.id,
												options: [{ match_kind: m.match_kind, value: m.value, mapping: m }]
											}
										]}
										deleting={open.deleting}
										bind:busy
										ondone={(r) => done(m.id, r)}
										onclose={close}
									/>
								{/key}
							{/if}
						{/if}
					</div>
				{/each}
			{/each}
		</section>
		<p class="sr-only" aria-live="polite">{latest}</p>
	{/if}
</div>
