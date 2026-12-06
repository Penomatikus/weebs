import { error } from '@sveltejs/kit';
import { ApiError } from '#lib/api.ts';
import { errorMessage } from '#lib/de.ts';
import { getEntry } from '#lib/entries.ts';
import type { PageLoad } from './$types';

/** Loads the Entry with weebs' copy of its Title. */
export const load: PageLoad = async ({ params, fetch }) => {
	try {
		return { entry: await getEntry(Number(params.id), fetch) };
	} catch (err) {
		if (err instanceof ApiError) {
			error(err.status, errorMessage(err));
		}
		throw err;
	}
};
