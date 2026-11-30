import { describe, it, expect } from 'vitest';
import { api, ApiError } from './api';

function fakeFetch(status: number, body: unknown): typeof fetch {
	return (input) => {
		expect(input).toBe('/api/health');
		return Promise.resolve(new Response(JSON.stringify(body), { status }));
	};
}

describe('api', () => {
	it('returns the decoded body on success', async () => {
		const res = await api<{ status: string }>(
			'/health',
			undefined,
			fakeFetch(200, { status: 'ok' })
		);
		expect(res).toEqual({ status: 'ok' });
	});

	it('throws an ApiError with the server message on failure', async () => {
		const call = api('/health', undefined, fakeFetch(503, { error: 'unavailable' }));
		await expect(call).rejects.toEqual(new ApiError(503, 'unavailable'));
	});
});
