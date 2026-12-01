import { errorMessage } from '#lib/de.ts';
import { searchTitles, type SearchResult } from '#lib/titles.ts';
import type { PageLoad } from './$types';

/** Searches for the query in ?q=, so results survive reloads and back. */
export const load: PageLoad = async ({ url, fetch }) => {
	const query = url.searchParams.get('q')?.trim() ?? '';
	let results: SearchResult[] = [];
	let error = '';
	if (query !== '') {
		try {
			results = await searchTitles(query, fetch);
		} catch (err) {
			error = errorMessage(err);
		}
	}
	return { query, results, error };
};
