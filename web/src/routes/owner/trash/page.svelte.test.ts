import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import type { QueuePage, TrashEntry, TrashMissing } from '#lib/types.ts';
import Page from './+page.svelte';

// F95 Trash page (testing-strategy §48.7 W1–W3): the rule panel, the held-back list and the
// Missing rows (missing-videos-handoff.md).

const DAY = 24 * 60 * 60 * 1000;
const ago = (d: number) => new Date(Date.now() - d * DAY).toISOString();

const { api } = vi.hoisted(() => ({
	api: {
		trash: vi.fn<() => Promise<QueuePage<TrashEntry>>>(),
		trashMissing: vi.fn<() => Promise<TrashMissing>>(),
		putSetting: vi.fn(),
		deleteMedia: vi.fn(),
		restoreMedia: vi.fn()
	}
}));

vi.mock('#lib/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api.ts')>()),
	api
}));
vi.mock('#lib/activity.svelte.ts', () => ({ activity: { isOwner: true } }));

const page = <T,>(items: T[]): QueuePage<T> => ({ items, total: items.length, limit: 50, offset: 0 });

const missingRow: TrashEntry = {
	id: 1,
	kind: 'media',
	title: 'Night Market',
	deleted_at: ago(1),
	purge_at: new Date(Date.now() + 6 * DAY).toISOString(),
	missing: true,
	missing_since: ago(31)
};
const ownerRow: TrashEntry = {
	id: 2,
	kind: 'media',
	title: 'Rooftop Sessions',
	path: '/m/rooftop.mkv',
	deleted_at: ago(2),
	purge_at: new Date(Date.now() + 5 * DAY).toISOString()
};

function missingState(over: Partial<TrashMissing> = {}): TrashMissing {
	return {
		days: 30,
		grace_days: 7,
		outlook: { due: 0, counting: 3521, next: new Date(Date.now() + 30 * DAY).toISOString(), next_count: 3521 },
		held: page([
			{
				id: 9,
				title: 'Harbor Lights — Part 2',
				missing_since: ago(46),
				work: { playlists: 1, films: [], edits: 2, manual_tags: 0 }
			}
		]),
		...over
	};
}

beforeEach(() => {
	api.trash.mockReset().mockResolvedValue(page([missingRow, ownerRow]));
	api.trashMissing.mockReset().mockResolvedValue(missingState());
	api.putSetting.mockReset().mockResolvedValue({ key: 'missing_trash_after_days', value: '5' });
	api.deleteMedia.mockReset().mockResolvedValue(undefined);
});

describe('/owner/trash missing videos', () => {
	it('shows the rule, its outlook, and saves only a changed value (W1)', async () => {
		const screen = await render(Page);
		const input = screen.getByRole('textbox', { name: /Missing videos go to Trash after days/ });
		await expect.element(input).toHaveValue('30');
		await expect.element(screen.getByText(/^3521 missing videos go to Trash on /)).toBeInTheDocument();
		const save = screen.getByRole('button', { name: 'Save' });
		await expect.element(save).toBeDisabled();

		await input.fill('5');
		await save.click();
		expect(api.putSetting).toHaveBeenCalledWith('missing_trash_after_days', '5');

		await input.fill('-1');
		await screen.getByRole('button', { name: 'Save' }).click();
		await expect.element(screen.getByRole('alert')).toHaveTextContent('Enter 0 to 3650 days.');
	});

	it('reads off and hides Held back with the rule at 0 (W1, W2)', async () => {
		api.trashMissing.mockResolvedValue(missingState({ days: 0, outlook: undefined, held: page([]) }));
		const screen = await render(Page);
		await expect.element(screen.getByText('Missing videos stay until you remove them.')).toBeInTheDocument();
		await expect.element(screen.getByText(/^Held back/)).not.toBeInTheDocument();
	});

	it('lists a held-back video with what it carries, and confirms Send to Trash (W2)', async () => {
		const screen = await render(Page);
		await expect.element(screen.getByText('Held back · 1')).toBeInTheDocument();
		await expect.element(screen.getByText('missing 46 days · 1 playlist · 2 edits')).toBeInTheDocument();

		await screen.getByRole('button', { name: 'Send Harbor Lights — Part 2 to Trash' }).click();
		const dialog = screen.getByRole('dialog');
		await expect.element(dialog.getByText(/has been missing for 46 days/)).toBeInTheDocument();
		await expect.element(dialog.getByText(/1 playlist, 2 edits/)).toBeInTheDocument();
		await expect
			.element(dialog.getByText('You can restore it from Trash for 7 days. No file is touched.'))
			.toBeInTheDocument();
		await dialog.getByRole('button', { name: 'Send to Trash' }).click();
		expect(api.deleteMedia).toHaveBeenCalledWith(9);
	});

	it('marks a missing row and keeps disk words out of its delete (W3)', async () => {
		const screen = await render(Page);
		await expect.element(screen.getByText('Missing', { exact: true })).toBeInTheDocument();
		await expect
			.element(screen.getByText(/missing 31 days · purges in \d+d · the file isn't touched/))
			.toBeInTheDocument();

		await screen.getByRole('button', { name: 'Delete permanently' }).first().click();
		const dialog = screen.getByRole('dialog');
		await expect
			.element(dialog.getByText("Only the library entry is removed. The file isn't touched."))
			.toBeInTheDocument();
		expect(dialog.element().textContent).not.toContain('/m/');
	});

	it('leaves an owner-deleted row as before (W3)', async () => {
		const screen = await render(Page);
		await expect.element(screen.getByText(/^deleted 2d ago · purges/)).toBeInTheDocument();
		await screen.getByRole('button', { name: 'Delete permanently' }).nth(1).click();
		await expect.element(screen.getByRole('dialog').getByText('/m/rooftop.mkv')).toBeInTheDocument();
	});
});
