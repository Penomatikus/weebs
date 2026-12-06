import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';
import { afterSignIn, currentUser } from '#lib/session.ts';
import type { LayoutLoad } from './$types';

// weebs is a single-page app served by the Go binary: no server-side rendering.
export const ssr = false;

const signInPath = resolve('/signin');

/** Pages open to signed-out visitors: signing in, and Invite Links, which offer sign-up. */
function isPublic(pathname: string): boolean {
	return pathname === signInPath || pathname.startsWith(`${resolve('/')}invite/`);
}

/**
 * Loads who is signed in, sending signed-out visitors to the sign-in page,
 * which brings them back afterwards.
 */
export const load: LayoutLoad = async ({ url, fetch }) => {
	const user = await currentUser(fetch);
	if (user === null && !isPublic(url.pathname)) {
		redirect(307, `${signInPath}?next=${encodeURIComponent(url.pathname + url.search)}`);
	}
	if (user !== null && url.pathname === signInPath) {
		redirect(307, afterSignIn(url.searchParams.get('next')));
	}
	return { user };
};
