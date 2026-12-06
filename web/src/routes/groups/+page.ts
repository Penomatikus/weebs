import { listGroups } from '#lib/groups.ts';
import type { PageLoad } from './$types';

/** Loads the User's Groups. */
export const load: PageLoad = async ({ fetch }) => ({ groups: await listGroups(fetch) });
