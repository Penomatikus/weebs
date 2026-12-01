import { describe, it, expect } from 'vitest';
import { ApiError } from './api';
import { afterSignIn, currentUser, signIn } from './session';

function respond(status: number, body: unknown): typeof fetch {
	return () => Promise.resolve(new Response(JSON.stringify(body), { status }));
}

describe('currentUser', () => {
	it('returns the signed-in User', async () => {
		expect(await currentUser(respond(200, { username: 'admin' }))).toEqual({ username: 'admin' });
	});

	it('returns null when signed out', async () => {
		expect(await currentUser(respond(401, { error: 'not signed in' }))).toBeNull();
	});

	it('throws other errors', async () => {
		await expect(currentUser(respond(500, { error: 'internal error' }))).rejects.toEqual(
			new ApiError(500, 'internal error')
		);
	});
});

describe('signIn', () => {
	it('posts the login and password as JSON', async () => {
		const f: typeof fetch = (input, init) => {
			expect(input).toBe('/api/session');
			expect(init?.method).toBe('POST');
			expect(JSON.parse(init?.body as string)).toEqual({ login: 'admin', password: 'password' });
			return Promise.resolve(new Response(JSON.stringify({ username: 'admin' }), { status: 200 }));
		};
		expect(await signIn('admin', 'password', f)).toEqual({ username: 'admin' });
	});
});

describe('afterSignIn', () => {
	it('goes back to a page inside weebs', () => {
		expect(afterSignIn('/groups/3?x=1')).toBe('/groups/3?x=1');
	});

	it('never leaves weebs', () => {
		for (const next of [null, '', 'https://evil.example', '//evil.example', '/\\evil.example']) {
			expect(afterSignIn(next)).toBe('/');
		}
	});
});
