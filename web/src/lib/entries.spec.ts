import { describe, it, expect } from 'vitest';
import { addToEntries, byStatus, listEntries, type EntrySummary } from './entries';

function capture(): { f: typeof fetch; calls: { url: string; init?: RequestInit }[] } {
	const calls: { url: string; init?: RequestInit }[] = [];
	const f: typeof fetch = (input, init) => {
		calls.push({ url: input as string, init });
		return Promise.resolve(new Response('[]', { status: 200 }));
	};
	return { f, calls };
}

describe('entries API', () => {
	it('adds to the personal Entries without a Group', async () => {
		const { f, calls } = capture();
		await addToEntries('46474', { allSeasons: true }, undefined, f);
		expect(calls[0].url).toBe('/api/entries');
		expect(JSON.parse(calls[0].init?.body as string)).toEqual({
			groupId: 0,
			titleId: '46474',
			allSeasons: true
		});
	});

	it("lists a Group's or the personal Entries", async () => {
		const { f, calls } = capture();
		await listEntries(7, f);
		await listEntries(undefined, f);
		expect(calls.map((c) => c.url)).toEqual(['/api/entries?group=7', '/api/entries']);
	});
});

describe('byStatus', () => {
	const entry = (id: number, status: EntrySummary['status']): EntrySummary => ({
		id,
		titleId: String(id),
		name: `T${id}`,
		movie: false,
		seasons: 1,
		titleSeasons: 1,
		status,
		private: false,
		hiddenScores: false
	});

	it('groups in the order Statuses are offered and leaves out empty ones', () => {
		const groups = byStatus([entry(1, 'dropped'), entry(2, 'watching'), entry(3, 'watching')]);
		expect(groups.map((g) => [g.status, g.entries.map((e) => e.id)])).toEqual([
			['watching', [2, 3]],
			['dropped', [1]]
		]);
	});
});
