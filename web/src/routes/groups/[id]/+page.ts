import { error } from '@sveltejs/kit';
import { ApiError } from '#lib/api.ts';
import { errorMessage } from '#lib/de.ts';
import { listEntries } from '#lib/entries.ts';
import { getGroup } from '#lib/groups.ts';
import type { PageLoad } from './$types';

/** Loads the Group with its Members and Entries. */
export const load: PageLoad = async ({ params, fetch }) => {
	const id = Number(params.id);
	try {
		const [group, entries] = await Promise.all([getGroup(id, fetch), listEntries(id, fetch)]);
		return { group, entries };
	} catch (err) {
		if (err instanceof ApiError) {
			error(err.status, errorMessage(err));
		}
		throw err;
	}
};
