// People and Studios' owner filters (F90 handoff): the panel's state over the list's URL
// query, its chips and the API params. A visitor gets none of it: no chips, no count, and
// nothing sent (the server 401s these params for anyone but the owner). Call during init.
import {
	entityConds,
	entityFiltersToParams,
	entityFilterCount,
	fieldChipLabel,
	loadFilterFields,
	withEntityConds,
	type EntityFilterQuery,
	type FieldCond,
	type FilterField,
	type FilterList,
	type LinkState
} from './fieldConditions';
import type { SearchText } from './listState';

/** The list's query as far as the panel sees it: its own filters, beside the search text. */
type ListQuery = EntityFilterQuery & SearchText;

export interface EntityFilterChip {
	id: string;
	label: string;
	negated: boolean;
	remove: () => void;
}

export class EntityFilters {
	#fields = $state<FilterField[]>([]);

	constructor(
		readonly list: FilterList,
		private get: () => ListQuery,
		private set: (q: ListQuery) => void,
		private owner: () => boolean
	) {
		$effect(() => {
			if (this.owner()) void loadFilterFields(list).then((f) => (this.#fields = f));
		});
	}

	/** The filters the page acts on: empty for a visitor, whatever the URL says. */
	get query(): EntityFilterQuery {
		if (!this.owner()) return {};
		const { link, has, missing } = this.get();
		return { ...(link ? { link } : {}), ...(has ? { has } : {}), ...(missing ? { missing } : {}) };
	}
	/** The URL holds the owner's filters and the reader isn't the owner. People refuses the whole
	 * list then (SEC-20): shown without them it would pass for the filtered one. */
	get withheld(): boolean {
		return !this.owner() && entityFilterCount(this.get()) > 0;
	}
	/** `query` as a string, equal while the filters are: what a list restarts on. */
	readonly key = $derived.by(() => entityFiltersToParams(this.query).toString());
	get link(): LinkState {
		return this.query.link ?? 'any';
	}
	get conds(): FieldCond[] {
		return entityConds(this.query);
	}
	get count(): number {
		return entityFilterCount(this.query);
	}

	setLink = (v: LinkState) => {
		const { link: _l, ...rest } = this.get();
		this.set(v === 'any' ? rest : { ...rest, link: v });
	};
	setConds = (c: readonly FieldCond[]) => this.set(withEntityConds(this.get(), c));
	/** Drops everything but the search text, which the nav box's own × clears. */
	clear = () => {
		const { q } = this.get();
		this.set(q ? { q } : {});
	};

	/** The chips row: Linked / Not linked, then each field as "Label: has|missing". */
	get chips(): EntityFilterChip[] {
		const q = this.query;
		const out: EntityFilterChip[] = [];
		if (q.link) {
			out.push({ id: 'link', label: q.link === 'linked' ? 'Linked' : 'Not linked', negated: q.link === 'unlinked', remove: () => this.setLink('any') });
		}
		for (const c of this.conds) {
			const label = this.#fields.find((f) => f.key === c.key)?.label ?? c.key;
			out.push({
				id: `${c.has ? 'has' : 'missing'}:${c.key}`,
				label: fieldChipLabel(label, c.has),
				negated: !c.has,
				remove: () => this.setConds(this.conds.filter((x) => x.key !== c.key))
			});
		}
		return out;
	}
}
