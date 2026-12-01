import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';
import { currentUser } from '#lib/session.ts';
import type { LayoutLoad } from './$types';

// weebs is a single-page app served by the Go binary: no server-side rendering.
export const ssr = false;

/** The sign-in page is the only one open to signed-out visitors. */
const signInPath = resolve('/signin');

/** Loads who is signed in, sending signed-out visitors to the sign-in page. */
export const load: LayoutLoad = async ({ url, fetch }) => {
	const user = await currentUser(fetch);
	const onSignIn = url.pathname === signInPath;
	if (user === null && !onSignIn) {
		redirect(307, signInPath);
	}
	if (user !== null && onSignIn) {
		redirect(307, resolve('/'));
	}
	return { user };
};
