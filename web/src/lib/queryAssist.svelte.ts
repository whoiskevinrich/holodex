// Nav search query mode (F87, query-language-handoff.md "States and interactions"): the
// debounced server parse that drives the error echo, the suggestions for the field under
// the caret, and the highlighted row. The nav box owns `queryAssist`; a page-owned field
// (sort/QueryField, the playlist editor) makes its own, so it never touches the nav box's.
import { api } from './api';
import { peopleCount, toMessage } from './format';
import { caretContext, coverageText, fieldsFor, insertAt, libraryFields, personFields, quoteValue, type QueryError, type QueryFieldInfo, type QueryParseResult } from './query';
import { matchedAlias } from './tagInput';

/** One suggestion row: `label` is shown, `insert` replaces [start, end). */
export interface QuerySuggestion {
	label: string;
	sub?: string;
	insert: string;
	start: number;
	end: number;
	/** A field name keeps the caret after its colon, no trailing space. */
	field?: boolean;
}

const PARSE_MS = 250;
const SUGGEST_MS = 150;
const CAP = 8;

const DURATION_HINTS = ['<2m', '>1h', '20m..1h'];
const DATE_HINTS = ['<30d', '<6mo', '>1y', '2026-01..2026-06'];
const RESOLUTIONS = ['SD', 'HD', 'FHD', '4K'];
const HEADINGS: Record<string, string> = {
	tag: 'Tags',
	person: 'People',
	studio: 'Studios',
	category: 'Categories',
	resolution: 'Resolution',
	duration: 'Duration',
	added: 'Added',
	updated: 'Updated',
	released: 'Released',
	playlist: 'Playlists',
	matched: 'Providers',
	watched: 'Watched',
	plays: 'Plays',
	played: 'Played',
	decisions: 'Decisions left'
};

/** GET /query/fields for this reader, loaded once per owner status and shared by every
 * search box: the help lists it, and suggestions read its mapped fields. */
class QueryFieldList {
	/** The list for `owner`, or null until it arrives. */
	list = $state<QueryFieldInfo[] | null>(null);
	failed = $state(false);
	private owner: boolean | null = null;
	private pending: Promise<QueryFieldInfo[]> | null = null;

	load(isOwner: boolean): Promise<QueryFieldInfo[]> {
		if (this.owner === isOwner && (this.pending || this.list)) return this.pending ?? Promise.resolve(this.list ?? []);
		this.owner = isOwner;
		this.list = null;
		this.failed = false;
		const p = api
			.queryFields()
			.then((r) => {
				if (this.pending === p) this.list = r.fields;
				return r.fields;
			})
			.catch(() => {
				if (this.pending === p) this.failed = true;
				return [] as QueryFieldInfo[];
			})
			.finally(() => {
				if (this.pending === p) this.pending = null;
			});
		this.pending = p;
		return p;
	}
}

export const queryFieldList = new QueryFieldList();

export class QueryAssist {
	parse = $state<QueryParseResult | null>(null);
	/** The text `parse` answered for: its offsets slice this text, not a newer one. */
	parsedText = $state('');
	suggestions = $state<QuerySuggestion[]>([]);
	highlight = $state(-1);
	/** The group header over the rows. */
	heading = $state('');
	/** Suggestions are "Did you mean" fixes for the parse error, not values. */
	fixing = $state(false);

	private parseTimer: ReturnType<typeof setTimeout> | undefined;
	private suggestTimer: ReturnType<typeof setTimeout> | undefined;
	private parseSeq = 0;
	private suggestSeq = 0;
	private providers: string[] | null = null;
	private playlists: string[] | null = null;

	/** The parse error for text, or null while text's own parse hasn't answered. */
	errorFor(text: string): QueryError | null {
		return this.parsedText === text && this.parse && !this.parse.ok ? this.parse.error : null;
	}

	/** Every keystroke or caret move in query mode. `people`: the text filters the People list
	 * (P0-16), so it is read, and its Tags suggested, as inside person:( … ). */
	update(text: string, caret: number, isOwner: boolean, people = false) {
		clearTimeout(this.parseTimer);
		this.parseTimer = setTimeout(() => void this.runParse(text, caret, isOwner, people), PARSE_MS);
		clearTimeout(this.suggestTimer);
		this.suggestTimer = setTimeout(() => void this.suggest(text, caret, isOwner, people), SUGGEST_MS);
	}

	/** Parses now (Enter): the parse the caller acts on, never a stale one. */
	async parseNow(text: string, people = false): Promise<QueryParseResult> {
		clearTimeout(this.parseTimer);
		const seq = ++this.parseSeq;
		let r: QueryParseResult;
		try {
			r = await api.parseQuery(text, false, people);
		} catch (e) {
			r = { ok: false, error: { code: 'error', message: toMessage(e), start: 0, end: 0 } };
		}
		if (seq === this.parseSeq) {
			this.parse = r;
			this.parsedText = text;
		}
		return r;
	}

	private async runParse(text: string, caret: number, isOwner: boolean, people: boolean) {
		await this.parseNow(text, people);
		const err = this.errorFor(text);
		// An unknown or ambiguous name offers its fixes in place of value suggestions.
		if (err && (err.suggestions?.length || err.candidates?.length)) {
			this.suggestSeq++;
			this.fixing = true;
			this.highlight = -1;
			this.heading = err.candidates?.length ? 'Which one' : 'Did you mean';
			this.suggestions = err.candidates?.length
				? err.candidates.map((c) => ({ label: c.name, sub: `id ${c.id}`, insert: String(c.id), start: err.start, end: err.end }))
				: (err.suggestions ?? []).map((s) => ({ label: s, insert: quoteValue(s), start: err.start, end: err.end }));
		} else if (this.fixing) {
			this.fixing = false;
			void this.suggest(text, caret, isOwner, people);
		}
	}

	private async suggest(text: string, caret: number, isOwner: boolean, people: boolean) {
		const seq = ++this.suggestSeq;
		const ctx = caretContext(text, caret);
		let rows: QuerySuggestion[] = [];
		let heading = ctx.kind === 'field' ? 'Fields' : ctx.kind === 'value' ? (HEADINGS[ctx.field] ?? '') : '';
		const at = (label: string, insert = quoteValue(label), sub?: string): QuerySuggestion =>
			ctx.kind === 'none' ? { label, insert, start: 0, end: 0 } : { label, sub, insert, start: ctx.start, end: ctx.end };
		// The Tags people have (P0-15), each with how many. An alias shows only when it is what
		// matched: every Tag of two words has a dashed one.
		const personTagRows = async (p: string) =>
			(await api.queryPersonTags(p)).tags.map((t) => {
				const alias = t.name.toLowerCase().includes(p.toLowerCase()) ? undefined : matchedAlias(t, p);
				return at(t.name, undefined, [alias ? `alias: ${alias}` : '', peopleCount(t.people_count ?? 0)].filter(Boolean).join(' · '));
			});
		try {
			if (ctx.kind !== 'none' && ctx.inPerson) {
				// Inside person:( … ) the fields are a person's, each with how often it is known
				// (§42 W2). A video field typed here gets the parse's own "isn't a person field".
				// The owner previewing the visitor view holds the owner's list: drop owner-only ones, as the help does.
				const fields = personFields(await queryFieldList.load(isOwner)).filter((f) => isOwner || !f.owner_only);
				if (ctx.kind === 'field') {
					heading = 'Person fields';
					rows = fields
						.filter((f) => f.field.startsWith(ctx.prefix))
						.map((f) => ({ ...at(`${f.field}:`, `${f.field}:`, coverageText(f) || undefined), field: true }));
				} else if (ctx.field === 'tag') {
					rows = await personTagRows(ctx.prefix.trim());
				} else {
					heading = fields.find((f) => f.field === ctx.field)?.label ?? '';
				}
			} else if (ctx.kind === 'field') {
				const mapped = libraryFields(await queryFieldList.load(isOwner));
				rows = fieldsFor(isOwner, mapped.map((f) => f.field))
					.filter((f) => f.startsWith(ctx.prefix))
					.map((f) => ({ ...at(`${f}:`, `${f}:`), field: true }));
			} else if (ctx.kind === 'value') {
				const p = ctx.prefix.trim();
				switch (ctx.field) {
					case 'tag':
						if (people) rows = await personTagRows(p);
						else if (p) {
							const tags = (await api.search(p)).tags ?? [];
							rows = tags.map((t) => {
								const alias = matchedAlias(t, p);
								const count = t.video_count != null ? String(t.video_count) : '';
								return at(t.name, undefined, [alias ? `alias: ${alias}` : '', count].filter(Boolean).join(' · '));
							});
						}
						break;
					case 'person':
						if (p) rows = ((await api.search(p)).people ?? []).map((x) => at(x.name));
						break;
					case 'studio':
						if (p) rows = ((await api.search(p)).studios ?? []).map((x) => at(x.name));
						break;
					case 'category':
						rows = (await api.listCategories({ q: p || undefined })).items.map((c) => at(c.name));
						break;
					case 'resolution':
						rows = RESOLUTIONS.filter((r) => r.toLowerCase().startsWith(p.toLowerCase())).map((r) => at(r));
						break;
					case 'duration':
						rows = DURATION_HINTS.filter((d) => d.startsWith(p)).map((d) => at(d));
						break;
					case 'added':
					case 'updated':
					case 'released':
					case 'played':
						rows = DATE_HINTS.filter((d) => d.startsWith(p)).map((d) => at(d));
						break;
					case 'watched':
						rows = ['yes', 'no'].filter((x) => x.startsWith(p.toLowerCase())).map((x) => at(x));
						break;
					case 'plays':
					case 'decisions':
						break; // a number: nothing to list
					case 'playlist':
						// The server lists what this reader may name: a visitor, public ones only.
						// Read once per query session: the list re-counts every smart playlist.
						this.playlists ??= (await api.listPlaylists()).items.map((x) => x.name);
						rows = this.playlists.filter((x) => x.toLowerCase().includes(p.toLowerCase())).map((x) => at(x));
						break;
					case 'matched':
						if (isOwner) {
							this.providers ??= (await api.providers()).providers.map((x) => x.name);
							rows = ['any', ...this.providers].filter((x) => x.startsWith(p.toLowerCase())).map((x) => at(x));
						}
						break;
					default: {
						const info = libraryFields(await queryFieldList.load(isOwner)).find((f) => f.field === ctx.field);
						heading = info?.label ?? '';
						if (info?.kind === 'date') rows = DATE_HINTS.filter((d) => d.startsWith(p)).map((d) => at(d));
						else if (info && info.kind !== 'number') rows = (await api.queryValues(info.field, p)).values.map((x) => at(x));
					}
				}
			}
		} catch {
			rows = []; // a failed lookup offers nothing; the parse still reports any error
		}
		if (seq !== this.suggestSeq) return;
		this.fixing = false;
		this.heading = heading;
		this.suggestions = rows.slice(0, CAP);
		this.highlight = -1;
	}

	move(delta: number) {
		const n = this.suggestions.length;
		if (!n) return;
		this.highlight = this.highlight < 0 ? (delta > 0 ? 0 : n - 1) : (this.highlight + delta + n) % n;
	}

	/** Applies the highlighted (or first) suggestion to text; null when there is none. */
	accept(text: string, index = this.highlight): { text: string; caret: number } | null {
		const s = this.suggestions[index < 0 ? 0 : index];
		if (!s) return null;
		if (s.field) {
			return { text: text.slice(0, s.start) + s.insert + text.slice(s.end), caret: s.start + s.insert.length };
		}
		return insertAt(text, s.start, s.end, s.insert);
	}

	reset() {
		clearTimeout(this.parseTimer);
		clearTimeout(this.suggestTimer);
		this.parseSeq++;
		this.suggestSeq++;
		this.playlists = null;
		this.parse = null;
		this.parsedText = '';
		this.suggestions = [];
		this.highlight = -1;
		this.fixing = false;
	}
}

export const queryAssist = new QueryAssist();
