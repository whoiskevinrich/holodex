// The person page's tag mapping state (F100), shared by its own rows and AutoFieldRows so that one
// editor is open at a time across both. The page calls reset() when it moves to another person:
// a write still in flight then reports to nobody.
import type { TagMappingField } from '#lib/types.ts';
import type { TagMappingResult } from '#lib/tagMapping.ts';
import { expandedField } from '#lib/expandedField.svelte.ts';

export class TagMappingRows {
	fields = $state.raw<TagMappingField[]>([]);
	openKey = $state<string | null>(null);
	// A write is running in the open editor, which stays open until it lands.
	busy = $state(false);
	// What the last write to a row did, by field key.
	lines = $state<Record<string, string>>({});

	#reload: () => Promise<void>;
	#person = 0;

	constructor(reload: () => Promise<void>) {
		this.#reload = reload;
	}

	field(key: string): TagMappingField | undefined {
		return this.fields.find((f) => f.field_key === key);
	}

	toggle(key: string) {
		if (this.busy) return;
		if (this.openKey === key) {
			this.openKey = null;
			return;
		}
		expandedField.close();
		this.openKey = key;
	}

	close() {
		if (!this.busy) this.openKey = null;
	}

	reset() {
		this.#person++;
		this.fields = [];
		this.openKey = null;
		this.busy = false;
		this.lines = {};
	}

	// The open editor's ondone, bound to the person on screen when it is read.
	done(key: string): (r: TagMappingResult) => Promise<void> {
		const person = this.#person;
		return async ({ line }) => {
			if (person !== this.#person) return;
			await this.#reload();
			if (person !== this.#person) return;
			this.lines[key] = line;
			this.busy = false;
			if (this.openKey === key) this.openKey = null;
		};
	}
}
