import { api } from '#lib/api.ts';
import type { User } from '#lib/session.ts';

/** A Group the User belongs to. */
export interface Group {
	id: number;
	name: string;
	/** How many Users belong to it. */
	members: number;
}

/** A Member of a Group. */
export interface Member {
	username: string;
	joinedAt: string;
}

/** A Group with its Members. */
export interface GroupDetails extends Group {
	memberList: Member[];
}

/** A newly created Invite Link; its token can't be shown again later. */
export interface Invite {
	token: string;
	/** The Group it joins; absent for a sign-up link. */
	groupId?: number;
	expiresAt: string;
}

/** What an Invite Link offers, readable without signing in. */
export interface InviteDetails {
	invitedBy: string;
	/** The Group it joins; absent for a sign-up link. */
	groupId?: number;
	groupName?: string;
	expiresAt: string;
}

const json = (method: string, body: unknown): RequestInit => ({
	method,
	body: JSON.stringify(body)
});

/** Loads the Groups the User belongs to, by name. */
export function listGroups(f: typeof fetch = fetch): Promise<Group[]> {
	return api<Group[]>('/groups', undefined, f);
}

/** Creates a Group with the User as its only Member. */
export function createGroup(name: string, f: typeof fetch = fetch): Promise<Group> {
	return api<Group>('/groups', json('POST', { name }), f);
}

/** Loads Group `id` with its Members. */
export function getGroup(id: number, f: typeof fetch = fetch): Promise<GroupDetails> {
	return api<GroupDetails>(`/groups/${id}`, undefined, f);
}

/** Renames Group `id`. */
export function renameGroup(id: number, name: string, f: typeof fetch = fetch): Promise<Group> {
	return api<Group>(`/groups/${id}`, json('PATCH', { name }), f);
}

/** Leaves Group `id`; the last Member leaving deletes it. */
export async function leaveGroup(id: number, f: typeof fetch = fetch): Promise<void> {
	await api<null>(`/groups/${id}/leave`, { method: 'POST' }, f);
}

/** Creates an Invite Link to Group `groupId`, or a sign-up link without one. */
export function createInvite(groupId?: number, f: typeof fetch = fetch): Promise<Invite> {
	return api<Invite>('/invites', json('POST', { groupId: groupId ?? 0 }), f);
}

/** The address of the page that uses the Invite Link with `token`. */
export function inviteUrl(token: string, origin: string): string {
	return `${origin}/invite/${encodeURIComponent(token)}`;
}

/** Loads what the Invite Link with `token` offers. */
export function getInvite(token: string, f: typeof fetch = fetch): Promise<InviteDetails> {
	return api<InviteDetails>(`/invites/${encodeURIComponent(token)}`, undefined, f);
}

/** Joins the Group of the Invite Link with `token` and returns its id. */
export async function acceptInvite(token: string, f: typeof fetch = fetch): Promise<number> {
	const { groupId } = await api<{ groupId: number }>(
		`/invites/${encodeURIComponent(token)}/accept`,
		{ method: 'POST' },
		f
	);
	return groupId;
}

/** Signs up through the Invite Link with `token` and signs in on this device. */
export function signUp(
	token: string,
	username: string,
	email: string,
	password: string,
	f: typeof fetch = fetch
): Promise<User> {
	return api<User>(
		`/invites/${encodeURIComponent(token)}/signup`,
		json('POST', { username, email, password }),
		f
	);
}
