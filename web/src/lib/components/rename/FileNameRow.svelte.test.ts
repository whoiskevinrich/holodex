import { afterEach, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { RenameHistoryEntry, RenameMode, RenamePlanRow as Row, RenameStatus } from '#lib/rename.ts';

// W6 (testing-strategy §39.6): every name state in the handoff's video-page table with its card,
// each lock state beside it, hidden when the mode is Off, and no Rename or Undo in Plan mode.

class ApiError extends Error {
	constructor(
		readonly status: number,
		path: string,
		message?: string,
		readonly body?: Record<string, unknown>
	) {
		super(message ?? path);
	}
}

let mode: RenameMode = 'manual';
let row: Row;
let status: RenameStatus = { queued: false, failed: false };
let history: RenameHistoryEntry[] = [];
let planGate: Promise<void> | null = null;
const renameUndo = vi.fn(async () => ({ queued: 1 }));
const renameApply = vi.fn(async () => ({ batch_id: 'b', queued: 1, not_renamed: {} }));

vi.mock('#lib/api.ts', () => ({
	ApiError,
	api: {
		adminSettings: async () => ({ 'rename.mode': mode }),
		renamePlan: async () => {
			// Captured at call time, so a gated call answers with the row it was asked for.
			const r = row;
			const g = planGate;
			if (g) await g;
			return { mode, templates: ['[{studio}] {title}'], rows: [r] };
		},
		renameStatus: async () => status,
		renameHistory: async () => history,
		renameUndo: () => renameUndo(),
		renameApply: () => renameApply(),
		renameRetry: vi.fn(async () => ({ retried: 1 })),
		renameDismiss: vi.fn(async () => ({ dismissed: 1 })),
		setNameLock: async (_id: number, locked: boolean) => ({ locked })
	}
}));
const { default: FileNameRow } = await import('./FileNameRow.svelte');

const base = (over: Partial<Row>): Row => ({
	video_id: 3,
	title: 'Northern Lights',
	current: '[Acme] Nothern Lights (2019).mkv',
	name: '[Acme] Northern Lights (2019).mkv',
	template: 0,
	reason: 'already-named',
	...over
});

afterEach(() => {
	mode = 'manual';
	status = { queued: false, failed: false };
	history = [];
	planGate = null;
	renameUndo.mockReset().mockImplementation(async () => ({ queued: 1 }));
	renameApply.mockClear();
});

type Screen = Awaited<ReturnType<typeof render>>;
const buttons = (screen: Screen) => [...screen.container.querySelectorAll('button')].map((b) => b.textContent?.trim());
// Keyboard focus opens a card at once (no hover delay).
async function openCard(screen: Screen): Promise<string> {
	screen.container.querySelector<HTMLElement>('[data-card-trigger]')!.blur();
	screen.container.querySelector<HTMLElement>('[data-card-trigger]')!.focus();
	await expect.poll(() => screen.container.querySelector('dl')).not.toBeNull();
	return screen.container.querySelector('dl')!.textContent!.replace(/\s+/g, ' ').trim();
}

describe('FileNameRow', () => {
	it('is hidden when renaming is Off', async () => {
		mode = 'off';
		row = base({});
		const screen = await render(FileNameRow, { videoId: 3 });
		await new Promise((r) => setTimeout(r, 50));
		expect(screen.container.textContent?.trim()).toBe('');
	});

	it('reloads the plan when the page bumps refresh after an edit', async () => {
		row = base({ current: 'First.mkv' });
		const screen = await render(FileNameRow, { videoId: 3, refresh: 1 });
		await expect.element(screen.getByText('First.mkv')).toBeInTheDocument();
		row = base({ current: 'Second.mkv' });
		await screen.rerender({ videoId: 3, refresh: 2 });
		await expect.element(screen.getByText('Second.mkv')).toBeInTheDocument();
	});

	it('keeps the latest plan when an older load lands last', async () => {
		row = base({ current: 'First.mkv' });
		const screen = await render(FileNameRow, { videoId: 3, refresh: 1 });
		await expect.element(screen.getByText('First.mkv')).toBeInTheDocument();
		let release!: () => void;
		planGate = new Promise<void>((r) => (release = r));
		row = base({ current: 'Stale.mkv' });
		await screen.rerender({ videoId: 3, refresh: 2 });
		await new Promise((r) => setTimeout(r, 20)); // let the slow load reach its plan call
		planGate = null;
		row = base({ current: 'Latest.mkv' });
		await screen.rerender({ videoId: 3, refresh: 3 });
		await expect.element(screen.getByText('Latest.mkv')).toBeInTheDocument();
		release();
		await new Promise((r) => setTimeout(r, 50));
		expect(screen.container.textContent).toContain('Latest.mkv');
		expect(screen.container.textContent).not.toContain('Stale.mkv');
	});

	it('matches: no card and no action but Lock', async () => {
		row = base({ current: 'a.mkv', name: 'a.mkv' });
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText(/Matches template 1/)).toBeInTheDocument();
		await expect.element(screen.getByText('Unlocked')).toBeInTheDocument();
		expect(buttons(screen)).toEqual(['Lock']);
		expect(screen.container.querySelector('svg')).toBeNull(); // the padlock only ever means locked
	});

	it('matches after a rename: still says so, with Undo rename and the latest rename in its card', async () => {
		row = base({ current: 'B.mkv', name: 'B.mkv' });
		history = [
			{ old_name: 'arrived.mkv', new_name: 'A.mkv', trigger: 'job', created_at: '2026-10-02T10:00:00Z' },
			{ old_name: 'A.mkv', new_name: 'B.mkv', trigger: 'manual', created_at: '2026-10-30T10:00:00Z' }
		];
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText(/Matches template 1/)).toBeInTheDocument();
		expect(buttons(screen)).toEqual(['Undo rename', 'Lock']);
		const c = await openCard(screen);
		expect(c).toMatch(/Renamed from A\.mkv/);
		expect(c).not.toContain('arrived.mkv');
	});

	it("doesn't match: nothing but the line at rest; Rename's card has the new name, why and the last rename", async () => {
		row = base({ reason: 'out-of-date', changes: [{ token: 'title', recorded: ['a'], current: ['b'] }] });
		history = [{ old_name: 'A.mkv', new_name: row.current, trigger: 'manual', created_at: '2026-10-30T10:00:00Z' }];
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText(/Doesn't match template 1/)).toBeInTheDocument();
		expect(screen.container.textContent).not.toContain('[Acme] Northern Lights (2019).mkv');
		expect(buttons(screen)).toEqual(['Rename', 'Lock']);
		const c = await openCard(screen);
		expect(c).toContain('Would be [Acme] Northern Lights (2019).mkv');
		expect(c).toContain('Why Title changed since Holodex named it.');
		expect(c).toContain('Renamed from A.mkv Undo rename');
	});

	it('Rename runs at once, closes the card and shows the renaming pill', async () => {
		row = base({ reason: 'will-rename' });
		const screen = await render(FileNameRow, { videoId: 3 });
		await screen.getByRole('button', { name: 'Rename' }).click();
		expect(renameApply).toHaveBeenCalledOnce();
		await expect.element(screen.getByText(/You can leave this page\./)).toBeInTheDocument();
		expect(screen.container.querySelector('dl')).toBeNull();
	});

	it('Plan mode: no Rename or Undo rename; the state text opens the card', async () => {
		mode = 'plan';
		row = base({ reason: 'will-rename' });
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText(/Doesn't match template 1/)).toBeInTheDocument();
		expect(buttons(screen)).toEqual(['Lock']);
		expect(await openCard(screen)).toContain('Would be [Acme] Northern Lights (2019).mkv');
	});

	it("locked: still says it doesn't match; only Unlock, whose card has the name and the reason", async () => {
		row = base({ reason: 'locked', name_reason: 'will-rename', lock_source: 'auto', locked_at: '2026-10-12T10:00:00Z' });
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText(/Doesn't match template 1/)).toBeInTheDocument();
		await expect.element(screen.getByText('Locked', { exact: true })).toBeInTheDocument();
		expect(buttons(screen)).toEqual(['Unlock']);
		const c = await openCard(screen);
		expect(c).toContain('Would be [Acme] Northern Lights (2019).mkv');
		expect(c).toContain('Locked when you renamed it outside Holodex.');
	});

	it('locked and matching: says both, and the card gives only the reason', async () => {
		row = base({ reason: 'locked', name_reason: 'already-named', lock_source: 'owner', locked_at: '2026-10-12T10:00:00Z' });
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText(/Matches template 1/)).toBeInTheDocument();
		const c = await openCard(screen);
		expect(c).toContain('Locked by you.');
		expect(c).not.toContain('Would be');
	});

	it('held: the match, the date and the lock state, with no actions', async () => {
		row = base({ reason: 'held', name_reason: 'will-rename', lock_source: 'owner' });
		const screen = await render(FileNameRow, { videoId: 3, heldUntil: '2026-11-04T00:00:00Z' });
		await expect.element(screen.getByText(/Doesn't match template 1/)).toBeInTheDocument();
		await expect.element(screen.getByText(/^Can't rename until .+: original held$/)).toBeInTheDocument();
		await expect.element(screen.getByText('Locked', { exact: true })).toBeInTheDocument();
		expect(buttons(screen)).toEqual([]);
	});

	it('refused: the short reason shows; its card explains and says where to fix it', async () => {
		row = base({
			reason: 'wont-read-back',
			written: { studio: ['Acme [EU]'], title: ['T'] },
			parsed: { studio: ['Acme [EU'], title: ['T'] }
		});
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText("Can't rename: name won't read back")).toBeInTheDocument();
		const c = await openCard(screen);
		expect(c).toContain('studio Acme [EU]');
		expect(c).toContain('Edit the template or the studio name in File names.');
	});

	it('clash, behind a lock too: the reason shows beside Locked', async () => {
		row = base({ reason: 'locked', name_reason: 'clash', lock_source: 'owner' });
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText("Can't rename: name is taken")).toBeInTheDocument();
		expect(await openCard(screen)).toContain("is already in this folder and isn't in your library.");
	});

	it('no template fits', async () => {
		row = base({ reason: 'no-template', name: undefined, template: null });
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByText('No template fits')).toBeInTheDocument();
		expect(await openCard(screen)).toContain("Each one needs a value this video doesn't have.");
	});

	it('undo stays available when the name is refused or no template fits (P0-14)', async () => {
		history = [{ old_name: 'A.mkv', new_name: 'B.mkv', trigger: 'manual', created_at: '2026-10-30T10:00:00Z' }];
		for (const reason of ['clash', 'no-template'] as const) {
			row = base({ reason, current: 'B.mkv' });
			const screen = await render(FileNameRow, { videoId: 3 });
			await expect.element(screen.getByRole('button', { name: 'Undo rename' })).toBeInTheDocument();
			screen.unmount();
		}
	});

	it('touch: an out-of-date name keeps Undo rename on the line, where no card opens', async () => {
		const real = window.matchMedia.bind(window);
		vi.spyOn(window, 'matchMedia').mockImplementation((q) =>
			q === '(pointer: coarse)' ? ({ ...real(q), matches: true } as MediaQueryList) : real(q)
		);
		row = base({ reason: 'out-of-date', current: 'B.mkv' });
		history = [{ old_name: 'A.mkv', new_name: 'B.mkv', trigger: 'manual', created_at: '2026-10-30T10:00:00Z' }];
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByRole('button', { name: 'Rename', exact: true })).toBeInTheDocument();
		await expect.element(screen.getByRole('button', { name: 'Undo rename' })).toBeInTheDocument();
		vi.mocked(window.matchMedia).mockRestore();
	});

	it('keyboard focus follows Lock to Unlock', async () => {
		row = base({ current: 'a.mkv', name: 'a.mkv' });
		const screen = await render(FileNameRow, { videoId: 3 });
		await expect.element(screen.getByRole('button', { name: /^Lock name/ })).toBeInTheDocument();
		row = base({ current: 'a.mkv', name: 'a.mkv', reason: 'locked', name_reason: 'already-named', lock_source: 'owner' });
		await userEvent.tab();
		expect(document.activeElement?.textContent).toBe('Lock');
		await userEvent.keyboard('{Enter}');
		await expect.poll(() => document.activeElement?.textContent).toBe('Unlock');
	});

	it('undo refused: the card names the taken name; Dismiss brings the line back', async () => {
		row = base({ current: 'B.mkv', name: 'B.mkv' });
		history = [{ old_name: 'A.mkv', new_name: 'B.mkv', trigger: 'manual', created_at: '2026-10-30T10:00:00Z' }];
		renameUndo.mockRejectedValueOnce(new ApiError(409, '/undo', 'the previous name is taken', { reason: 'taken', name: 'A.mkv' }));
		const screen = await render(FileNameRow, { videoId: 3 });
		await screen.getByRole('button', { name: 'Undo rename' }).click();
		await expect.element(screen.getByText("Can't undo: old name is taken", { exact: true })).toBeInTheDocument();
		expect(await openCard(screen)).toContain('Taken A.mkv');
		// No stylesheet here, so the card is in the flow: close it before the click, or Dismiss moves.
		(document.activeElement as HTMLElement).blur();
		await expect.poll(() => screen.container.querySelector('dl')).toBeNull();
		await screen.getByRole('button', { name: 'Dismiss' }).click();
		await expect.element(screen.getByRole('button', { name: 'Undo rename' })).toBeInTheDocument();
	});

	it('announces a change to the line, but not the first load', async () => {
		row = base({ reason: 'will-rename' });
		const screen = await render(FileNameRow, { videoId: 3, refresh: 1 });
		await expect.element(screen.getByText(/Doesn't match template 1/)).toBeInTheDocument();
		const live = screen.container.querySelector('[aria-live]')!;
		expect(live.textContent).toBe('');
		row = base({ reason: 'locked', name_reason: 'will-rename', lock_source: 'owner' });
		await screen.rerender({ videoId: 3, refresh: 2 });
		await expect.poll(() => live.textContent).toBe("Doesn't match template 1, locked");
	});

	it('renaming: the accent pill; failed: Retry and Dismiss', async () => {
		row = base({});
		status = { queued: true, failed: false };
		const renaming = await render(FileNameRow, { videoId: 3 });
		await expect.element(renaming.getByText('renaming')).toBeInTheDocument();
		renaming.unmount();

		status = { queued: false, failed: true, error: "the folder wasn't reachable" };
		const failed = await render(FileNameRow, { videoId: 3 });
		await expect.element(failed.getByText("Rename failed: the folder wasn't reachable")).toBeInTheDocument();
		await expect.element(failed.getByRole('button', { name: 'Retry' })).toBeInTheDocument();
		await expect.element(failed.getByRole('button', { name: 'Dismiss' })).toBeInTheDocument();
	});
});
