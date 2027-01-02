<script generics="TConflict = EntityRef" lang="ts">
	// Docked-pencil rename control (HOLODEX-269) — replaces Person's SourceSelect/onadopt
	// intercept, Studio's AliasPanel-embedded rename form, and Tag's list-page-only rename with
	// one shared mechanism, and adds a rename affordance to Video Title where none existed. At
	// rest, a non-owner and an owner-not-hovering see the same heading text; the pencil is present
	// in the DOM for an owner (keyboard-reachable) but invisible until hover/focus
	// (.name-edit-row/.name-edit-pencil in app.css, mirroring .curation-actions). On a name
	// collision, onCommit resolves {conflict} and the caller-supplied `verdict` snippet (typically
	// MergeOfferCard) renders inline in place of the edit form — no modal, no navigation.
	//
	// Generic over the conflict payload (HOLODEX-270): Person/Studio/Tag all resolve
	// {conflict: EntityRef} and get TConflict=EntityRef for free via the default type
	// parameter — no call-site changes. Video Title's onCommit resolves
	// {conflict: VideoCollisionRef} instead, which Svelte infers from that prop alone. Film's
	// name adds a second shape, FilmYearCollision, for a film in Trash.
	import type { Snippet } from 'svelte';
	import type { EntityRef } from '#lib/types.ts';
	import { toMessage } from '#lib/format.ts';
	import { toTitleCase } from '#lib/titleCase.ts';

	let {
		name,
		isOwner,
		onCommit,
		label,
		headingClass,
		hint,
		trailing,
		verdict,
		id,
		pencilAlwaysVisible = false,
		as = 'h1',
		editLabel,
		placeholder,
		editValue,
		multiline = false,
		titleCase = false,
		editing = $bindable(false)
	}: {
		name: string;
		isOwner: boolean;
		onCommit: (value: string) => Promise<{ ok: true } | { conflict: TConflict }>;
		label: string;
		headingClass: string;
		// The element the resting value renders as. Defaults to `h1` — every original caller
		// (Person/Studio/Tag name, Video Title) IS the page heading. Film's year (F59/HOLODEX-317)
		// is the first caller that is not: it sits beside a title that already owns the page's
		// single h1, and "1999" is a field value, not a heading. Passing 'p'/'span' keeps the
		// control's behaviour while dropping the false heading semantics.
		as?: 'h1' | 'h2' | 'p' | 'span';
		// Full override for the pencil's accessible name. Defaults to `Rename this {label}`,
		// which is right for a name and wrong for anything else — "Rename this year" describes
		// no action a user would recognise.
		editLabel?: string;
		// Resting text when `name` is empty, e.g. "No year set". The edit input still opens
		// empty (it starts from `name`, not this), so the placeholder never becomes a value the owner
		// has to delete before typing. Callers whose value cannot be empty omit it and are
		// unaffected.
		placeholder?: string;
		// The value the edit form opens with, when it is not the resting text. Person/
		// Studio/Film headings render the *resolved* name — a display decision may pick a
		// provider or custom spelling (F60 RD9) — while the pencil renames the canonical
		// record, so the input must prefill canonical and "unchanged" is judged against it
		// (RD10: the pencil is "Rename in files", never "edit the display"). Defaults to
		// `name`; callers whose heading is the canonical value omit it.
		editValue?: string;
		// Optional anchor id for deep links (e.g. the completeness queue's #field-title) —
		// applied to the root wrapper since the rendered element differs by editing state.
		id?: string;
		// Optional note shown under the open edit form (e.g. "kept as an alias") — entities on
		// the identity spine (person/studio/film/tag) pass one; Video Title and the playlist name
		// (no alias mechanism) omit it.
		hint?: string;
		// Optional content rendered beside the heading, inside the same hover-reveal row (e.g.
		// Person's nationality flags) — kept out of the edit form, which takes over the row.
		trailing?: Snippet;
		verdict?: Snippet<[TConflict, () => void]>;
		// Skip the default hover/focus-reveal and keep the pencil fully opaque at rest (Video
		// Title, HOLODEX request: the title's edit affordance should never be hidden; the
		// playlist name does the same). Person/Studio/Film/Tag headers omit this and keep the
		// docked hover reveal.
		pencilAlwaysVisible?: boolean;
		// Edit in place (HOLODEX-512, docs/design/title-edit-in-place-handoff.md): a wrapping
		// textarea that grows with its text and wears `headingClass`, with Save/Cancel beneath.
		// A long Video Title no longer scrolls inside a ~20ch single-line input. The value is
		// still one line: Enter submits, and newlines (typed or pasted) are saved as spaces. The
		// field fills the form, so the caller must give the control a full-width slot while
		// editing (the media page's wrapper takes `has-[form]:basis-full`).
		multiline?: boolean;
		// A Title Case button in the edit form (F92, docs/design/video-title-case-handoff.md,
		// Video Title only). It converts the field's text; pressed again before any edit, it
		// reads "Undo Title Case" and puts the earlier text back. Nothing saves until Save.
		titleCase?: boolean;
		// Whether the edit form is open — bindable so the media page can hide its Title Case
		// suggestion while the form is up (F92). Callers that don't care omit it.
		editing?: boolean;
	} = $props();
	// A fresh mount is never mid-edit. Without this, a caller whose bound `editing` was still
	// true when an earlier instance was destroyed (the media page's `{#key id}` while the
	// form is open) would open this one with an empty field.
	editing = false;

	let busy = $state(false);
	let error = $state('');
	let value = $state('');
	let conflict = $state<TConflict | null>(null);
	let input = $state<HTMLInputElement | HTMLTextAreaElement | null>(null);
	let pencil = $state<HTMLButtonElement | null>(null);
	let verdictRoot = $state<HTMLDivElement | null>(null);
	// The text before the last Title Case conversion and the text it produced. Any edit to the
	// field drops it (the field's `input` handler), so the label reads "Undo" only until then.
	let undo = $state<{ before: string; after: string } | null>(null);
	const canUndo = $derived(undo !== null);

	function toggleTitleCase() {
		if (undo) {
			value = undo.before;
			undo = null;
			return;
		}
		const next = toTitleCase(value);
		if (next === value) return;
		undo = { before: value, after: next };
		value = next;
	}

	function focusPencil() {
		Promise.resolve().then(() => pencil?.focus());
	}

	// Opens the rename form from outside the control (bind:this + open()), for two callers.
	// DisplayNameLine's `onRename` (HOLODEX-378): when a display decision stands, the record
	// spelling on its "In files as" line is the visible trigger for a rename — the docked
	// pencil is hover-revealed and, next to a heading that is no longer the record spelling,
	// was not found (QA 4.3 follow-up). Same form, same prefill (`editValue`), same commit path.
	// The media page's Title Case suggestion (F92) passes `start`, which opens the form holding
	// that text instead; the prefill becomes the undo, so "Undo Title Case" puts it back.
	export function open(start?: string) {
		if (!isOwner || editing || busy) return;
		startEdit(start);
	}

	function startEdit(start?: string) {
		const initial = editValue ?? name;
		value = start ?? initial;
		undo = start !== undefined && start !== initial ? { before: initial, after: start } : null;
		error = '';
		// A prior rename's collision offer (if any) is no longer relevant to this fresh
		// edit — leaving it set would let a stale MergeOfferCard be actioned against the
		// wrong entity once this edit commits.
		conflict = null;
		editing = true;
		Promise.resolve().then(() => input?.select());
	}

	function closeEdit() {
		editing = false;
		value = '';
		error = '';
	}

	function cancelEdit() {
		closeEdit();
		focusPencil();
	}

	async function commit(e: SubmitEvent) {
		e.preventDefault();
		const next = (multiline ? value.replace(/\s*[\r\n]+\s*/g, ' ') : value).trim();
		if (!next || busy) return;
		if (next === (editValue ?? name)) {
			closeEdit();
			return;
		}
		busy = true;
		error = '';
		try {
			const res = await onCommit(next);
			if ('conflict' in res) {
				conflict = res.conflict;
				if (import.meta.env.DEV && !verdict) {
					console.warn(
						`NameEditControl: onCommit resolved a conflict but no \`verdict\` snippet was supplied for this ${label} — the conflict will be silently dropped.`
					);
				}
				closeEdit();
				// Move focus into the verdict card (mirrors the old rename flow's focus-trapped
				// ConfirmDialog) instead of letting it fall to <body>.
				Promise.resolve().then(() => verdictRoot?.querySelector<HTMLElement>('button')?.focus());
				return;
			}
			conflict = null;
			closeEdit();
			focusPencil();
		} catch (err) {
			error = toMessage(err);
		} finally {
			busy = false;
		}
	}

	function resolveConflict() {
		conflict = null;
		focusPencil();
	}

	// Grow the multiline field to its content so the whole value shows, with no inner scroll.
	// Re-run on every edit and on window resize (rotation rewraps the text).
	function grow() {
		if (!multiline || !input) return;
		input.style.height = 'auto';
		// scrollHeight excludes the border, and the box is border-box.
		input.style.height = `${input.scrollHeight + input.offsetHeight - input.clientHeight}px`;
	}

	$effect(() => {
		void value;
		grow();
	});

	function onFieldKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') cancelEdit();
		// A title is one line: Enter submits rather than inserting a newline. Not while an IME
		// is composing, where Enter confirms a candidate — Safari reports that keydown with
		// isComposing false, so keyCode 229 is checked too.
		else if (multiline && e.key === 'Enter' && !e.isComposing && e.keyCode !== 229) {
			e.preventDefault();
			(e.currentTarget as HTMLTextAreaElement).form?.requestSubmit();
		}
	}

	// `Rename this {label}` stays the default so no existing caller changes.
	const pencilLabel = $derived(editLabel ?? `Rename this ${label}`);
</script>

<svelte:window onresize={grow} />

{#if editing}
	<form {id} onsubmit={commit} class="flex flex-wrap items-center gap-2">
		{#if multiline}
			<textarea
				bind:this={input}
				bind:value
				rows="1"
				aria-label={pencilLabel}
				aria-describedby={error ? 'name-edit-error' : undefined}
				onkeydown={onFieldKeydown}
				oninput={() => (undo = null)}
				class="min-w-0 basis-full resize-none overflow-hidden rounded-theme border border-rule bg-surface px-3 py-1.5 focus:border-accent focus:outline-none {headingClass}"
			></textarea>
		{:else}
			<input
				bind:this={input}
				bind:value
				type="text"
				aria-label={pencilLabel}
				aria-describedby={error ? 'name-edit-error' : undefined}
				onkeydown={onFieldKeydown}
				oninput={() => (undo = null)}
				class="min-w-0 flex-1 rounded-theme border border-rule bg-surface px-3 py-1.5 text-lg text-ink focus:border-accent focus:outline-none"
			/>
		{/if}
		<button type="submit" disabled={busy} class="btn-accent px-3 py-1.5 text-sm">
			{busy ? 'Saving…' : 'Save'}
		</button>
		<button type="button" onclick={cancelEdit} disabled={busy} class="btn-ghost px-3 py-1.5 text-sm">
			Cancel
		</button>
		{#if titleCase}
			<button
				type="button"
				onclick={toggleTitleCase}
				disabled={busy}
				aria-live="polite"
				class="btn-quiet px-3 py-1.5 text-sm"
			>
				{canUndo ? 'Undo Title Case' : 'Title Case'}
			</button>
		{/if}
		{#if hint}
			<p class="w-full text-xs text-muted">{hint}</p>
		{/if}
		{#if error}
			<p id="name-edit-error" class="w-full text-sm text-warn">{error}</p>
		{/if}
	</form>
{:else}
	<div {id} class="name-edit-row flex items-center gap-2">
		<!-- `min-w-0 break-words` is the row's own overflow guard (HOLODEX-356), not a caller
		     concern: the heading is a flex item, so its automatic minimum size is the widest
		     unbreakable word in the name — a 60-character token then widens the row, the page,
		     and every page's horizontal scrollbar with it. `min-w-0` lets the item shrink and
		     `break-words` breaks the token instead of painting past the edge. Both are inert
		     against an ordinary name, and inert again when a caller passes `truncate` (person),
		     whose `white-space: nowrap` takes `overflow-wrap` out of play. -->
		<svelte:element this={as} class="min-w-0 break-words {headingClass}">{name || placeholder || ''}</svelte:element>
		{#if trailing}{@render trailing()}{/if}
		{#if isOwner}
			<button
				bind:this={pencil}
				type="button"
				aria-label={pencilLabel}
				onclick={() => startEdit()}
				class="name-edit-pencil {pencilAlwaysVisible
					? 'name-edit-pencil--visible'
					: ''} rounded-theme border border-rule p-1.5 text-muted hover:border-accent hover:text-ink"
			>
				<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="M16.862 4.487l1.687-1.688a1.875 1.875 0 112.652 2.652L10.582 16.07a4.5 4.5 0 01-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 011.13-1.897l8.932-8.931z"
					/>
				</svg>
			</button>
		{/if}
	</div>
{/if}

{#if conflict && verdict}
	<div bind:this={verdictRoot}>
		{@render verdict(conflict, resolveConflict)}
	</div>
{/if}
