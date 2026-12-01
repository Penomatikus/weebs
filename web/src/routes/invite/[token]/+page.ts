import { getInvite, type InviteDetails } from '#lib/groups.ts';
import type { PageLoad } from './$types';

/** Loads what the Invite Link offers; invite is null when it is invalid. */
export const load: PageLoad = async ({ params, fetch }) => {
	const invite: InviteDetails | null = await getInvite(params.token, fetch).catch(() => null);
	return { token: params.token, invite };
};
