import { error } from '@sveltejs/kit';
import { ApiError } from '#lib/api.ts';
import { errorMessage } from '#lib/de.ts';
import { getTitle } from '#lib/titles.ts';
import type { PageLoad } from './$types';

/** Loads the Title live from the Catalogue. */
export const load: PageLoad = async ({ params, fetch }) => {
	try {
		return { title: await getTitle(params.id, fetch) };
	} catch (err) {
		if (err instanceof ApiError) {
			error(err.status, errorMessage(err));
		}
		throw err;
	}
};
