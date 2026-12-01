import { describe, it, expect } from 'vitest';
import { createInvite, inviteUrl } from './groups';

describe('groups API', () => {
	it('creates a sign-up link without a Group', async () => {
		let body: unknown;
		const f: typeof fetch = (_input, init) => {
			body = JSON.parse(init?.body as string);
			return Promise.resolve(new Response('{}', { status: 201 }));
		};
		await createInvite(undefined, f);
		expect(body).toEqual({ groupId: 0 });
	});

	it('builds the address of the invite page', () => {
		expect(inviteUrl('a/b', 'https://weebs.example')).toBe('https://weebs.example/invite/a%2Fb');
	});
});
