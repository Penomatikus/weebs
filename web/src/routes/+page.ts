import { errorMessage } from '#lib/de.ts';
import { getRecentTitles, searchTitles, type RecentTitle, type SearchResult } from '#lib/titles.ts';
import type { PageLoad } from './$types';

/** Searches for the query in ?q=, so results survive reloads and back. */
export const load: PageLoad = async ({ url, fetch }) => {
	const query = url.searchParams.get('q')?.trim() ?? '';
	let results: SearchResult[] = [];
	let suggestions: string[] = [];
	let recent: RecentTitle[] = [];
	let error = '';
	if (query === '') {
		// The start page shows them; without them it still works.
		recent = await getRecentTitles(fetch).catch(() => []);
	} else {
		try {
			({ results, suggestions } = await searchTitles(query, fetch));
		} catch (err) {
			error = errorMessage(err);
		}
	}
	return { query, results, suggestions, recent, error };
};
