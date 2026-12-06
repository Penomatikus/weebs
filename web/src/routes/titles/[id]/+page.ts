import { error } from '@sveltejs/kit';
import { ApiError } from '#lib/api.ts';
import { errorMessage } from '#lib/de.ts';
import { titleEntries } from '#lib/entries.ts';
import { listGroups } from '#lib/groups.ts';
import { getTitle } from '#lib/titles.ts';
import type { PageLoad } from './$types';

/**
 * Loads the Title (weebs' copy once it is in an Entry, else live from the
 * Catalogue), the User's Groups to add it to, and where it already is. The
 * last two are extras the page does without.
 */
export const load: PageLoad = async ({ params, fetch }) => {
	try {
		const title = await getTitle(params.id, fetch);
		const [groups, entries] = await Promise.all([
			listGroups(fetch).catch(() => []),
			titleEntries(
				title.id,
				title.related.map((r) => r.id),
				fetch
			).catch(() => [])
		]);
		return { title, groups, entries };
	} catch (err) {
		if (err instanceof ApiError) {
			error(err.status, errorMessage(err));
		}
		throw err;
	}
};
