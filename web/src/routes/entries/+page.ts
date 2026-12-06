import { listEntries } from '#lib/entries.ts';
import type { PageLoad } from './$types';

/** Loads the User's Personal Entries. */
export const load: PageLoad = async ({ fetch }) => ({
	entries: await listEntries(undefined, fetch)
});
