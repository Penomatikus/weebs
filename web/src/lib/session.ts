import { resolve } from '$app/paths';
import { api, ApiError } from '#lib/api.ts';

/** A User as the API shows them. */
export interface User {
	username: string;
}

/**
 * Returns the signed-in User, or null when nobody is signed in on this device.
 * Other API errors are thrown.
 */
export async function currentUser(f: typeof fetch = fetch): Promise<User | null> {
	try {
		return await api<User>('/me', undefined, f);
	} catch (err) {
		if (err instanceof ApiError && err.status === 401) {
			return null;
		}
		throw err;
	}
}

/**
 * Signs this device in with a Username or email address and password. Wrong
 * credentials throw an ApiError with status 401.
 */
export function signIn(login: string, password: string, f: typeof fetch = fetch): Promise<User> {
	return api<User>('/session', { method: 'POST', body: JSON.stringify({ login, password }) }, f);
}

/** Signs this device out. */
export async function signOut(f: typeof fetch = fetch): Promise<void> {
	await api<null>('/session', { method: 'DELETE' }, f);
}

/**
 * Where to go after signing in: `next` when it is a path inside weebs (never
 * another site), else the start page.
 */
export function afterSignIn(next: string | null): string {
	return next && next.startsWith('/') && !next.startsWith('//') && !next.startsWith('/\\')
		? next
		: resolve('/');
}
