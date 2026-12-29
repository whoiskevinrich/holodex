<script lang="ts">
	// Tier-2 per-field source-of-truth control, modal variant (HOLODEX-303). SourceBadge's
	// inline click-to-expand chip row (F56) doesn't work for paragraph-length values —
	// expanding a multi-line source comparison inline either truncates the very thing being
	// compared, or blows out the surrounding layout. This gives each candidate its own
	// full-width row instead, inside a modal. Adopted as the standard pattern for `long_text`
	// tier-2 fields going forward (Person bio; Video overview since HOLODEX-365). Same
	// staged-then-Confirm contract as SourceBadge: nothing calls
	// `decide` until Save. Entity-generic like SourceBadge (`baselineKey`: 'file' for videos,
	// 'record' for persons/studios). Modal chrome delegates to ConfirmDialog (focus trap, Esc,
	// backdrop, focus-return), mirroring MergeCanonicalDialog's own radio-body usage of it.
	// Each source value is clamped to four lines (SourceValueClamp, HOLODEX-417) so the
	// candidates — and the Save/Cancel footer — stay on screen together at paragraph length.
	// The rows themselves live in SourceRadioList (HOLODEX-400) so the writeback dialog can
	// embed the same chooser; this modal only supplies the chrome and the Save commit.
	import type { DecisionSource, PromotionEntityType, ResolvedField } from '#lib/types.ts';
	import { onMount, tick } from 'svelte';
	import { api } from '#lib/api.ts';
	import { resolveSelection, sourceChips, startsOnCustom, type AttachedSource } from '#lib/f36.ts';
	import { toMessage } from '#lib/format.ts';
	import ConfirmDialog from '../shared/ConfirmDialog.svelte';
	import SourceRadioList from './SourceRadioList.svelte';

	let {
		field,
		decide,
		baselineKey = 'file',
		attachable,
		onclose
	}: {
		field: ResolvedField;
		decide: (source: DecisionSource, manualValue?: string) => Promise<void>;
		baselineKey?: string;
		// Offers Restore row on attributes the owner added as sources (HOLODEX-706). Absent on a
		// film, whose fields take none.
		attachable?: { entityType: PromotionEntityType; noun: string; onchanged: () => Promise<void> | void };
		onclose: () => void;
	} = $props();

	const chips = $derived(sourceChips(field, baselineKey));

	// Seeded once from the field's current decision — reactive re-seeding would clobber an
	// in-progress edit (same reasoning as SourceBadge's own staged state). This does NOT
	// guarantee `stagedKey` always matches a live entry in `chips`: the caller gates mount
	// with `{#if bioEditOpen && field}`, which does not remount on a `field` reference change
	// alone, so an unrelated reloadDetail() elsewhere on the page (e.g. another field's own
	// decide, or a promotion edit) can recompute `chips` while this modal stays open. `save()`
	// below treats a stagedKey that's fallen out of `chips` as an error, not a silent no-op.
	// With nothing to choose between (HOLODEX-471: an empty overview no source supplies), the
	// dialog opens on Custom with its textarea focused — the only thing the owner can do here.
	const openOnCustom = startsOnCustom(field, chips);
	let stagedKey = $state<string | null>(
		openOnCustom ? 'custom' : resolveSelection(field, chips, baselineKey).key
	);
	let customEl = $state<HTMLTextAreaElement | null>(null);
	// Runs after ConfirmDialog's own initial focus (a child's onMount runs first), so this wins.
	onMount(() => {
		if (openOnCustom) customEl?.focus();
	});
	let stagedCustomValue = $state(
		field.decision?.source === 'manual' ? (field.decision.manual_value ?? '') : ''
	);
	let busy = $state(false);
	let error = $state('');

	// Restore row / Undo apply at once, for every entity of the type: they change which sources the
	// field has, not which one is picked, so they don't wait for Save.
	// `was` and `now` are the staged pick before and after, so Undo can bring it back.
	let restored = $state<Array<AttachedSource & { at: number; was: string | null; now: string | null }>>([]);
	let moving = $state(false);
	let bodyEl = $state<HTMLElement | null>(null);

	async function move(change: () => Promise<unknown>, focus: string, after?: () => void) {
		if (moving || busy) return;
		moving = true;
		error = '';
		try {
			await change();
			await attachable?.onchanged();
			after?.();
			// The pick may have been the source that just left: show what the field uses now.
			if (!chips.some((c) => c.key === stagedKey)) stagedKey = resolveSelection(field, chips, baselineKey).key;
		} catch (e) {
			error = toMessage(e);
		} finally {
			moving = false;
		}
		// The pressed button is gone, so put focus on what replaced it.
		await tick();
		bodyEl?.querySelector<HTMLElement>(focus)?.focus();
	}

	function restore(source: AttachedSource, at: number) {
		const { provider, key } = source;
		const line = { provider, key, at, was: stagedKey, now: stagedKey };
		return move(
			async () => {
				await api.unclaimField(attachable!.entityType, provider, key);
				restored = [...restored, line];
			},
			`[data-undo="${CSS.escape(`${provider}#${key}`)}"]`
		).then(() => {
			restored = restored.map((r) => (r.provider === provider && r.key === key ? { ...r, now: stagedKey } : r));
		});
	}

	function undoRestore(source: AttachedSource) {
		const { provider, key } = source;
		const line = restored.find((r) => r.provider === provider && r.key === key);
		return move(
			async () => {
				await api.claimField(attachable!.entityType, provider, key, field.canonical);
				restored = restored.filter((r) => r.provider !== provider || r.key !== key);
			},
			'input:checked',
			() => {
				// Unless the owner picked another source since.
				if (line && stagedKey === line.now && chips.some((c) => c.key === line.was)) stagedKey = line.was;
			}
		);
	}

	async function save() {
		if (busy || moving) return;
		const chip = chips.find((c) => c.key === stagedKey);
		if (!chip) {
			error = 'This field changed while the dialog was open — close it and try again.';
			return;
		}
		if (chip.key === 'custom' && !stagedCustomValue.trim()) {
			error = 'Enter a custom value, or choose another source.';
			return;
		}
		busy = true;
		error = '';
		try {
			await decide(chip.decisionSource, chip.key === 'custom' ? stagedCustomValue.trim() : undefined);
			onclose();
		} catch (e) {
			error = toMessage(e);
		} finally {
			busy = false;
		}
	}
</script>

<ConfirmDialog
	title={`Edit ${field.label}`}
	confirmLabel="Save"
	variant="accent"
	{busy}
	{error}
	onconfirm={save}
	oncancel={onclose}
>
	{#snippet body()}
		<!-- The candidate rows live in SourceRadioList (HOLODEX-400) so the writeback dialog can
		     embed the same chooser; this modal only supplies the chrome and the Save commit. -->
		<div bind:this={bodyEl}>
			<SourceRadioList
				{field}
				{chips}
				bind:stagedKey
				bind:stagedCustomValue
				bind:customEl
				disabled={busy || moving}
				onrestore={attachable ? restore : undefined}
				{restored}
				restoredNoun={attachable?.noun}
				onundo={undoRestore}
			/>
		</div>
	{/snippet}
</ConfirmDialog>
