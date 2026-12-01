import { describe, it, expect } from 'vitest';
import { episodeLabel, getShowcase, getTitle, searchTitles, showcaseColumns, year } from './titles';

function expectUrl(want: string): typeof fetch {
	return (input) => {
		expect(input).toBe(want);
		return Promise.resolve(new Response('[]', { status: 200 }));
	};
}

describe('titles API', () => {
	it('encodes the search query', async () => {
		await searchTitles(
			'attack on titan & co',
			expectUrl('/api/titles?q=attack%20on%20titan%20%26%20co')
		);
	});

	it('encodes the Title id', async () => {
		await getTitle('a/b', expectUrl('/api/titles/a%2Fb'));
	});
});

describe('episodeLabel', () => {
	it('uses the title when there is one', () => {
		expect(episodeLabel({ number: 1, title: 'The Journey’s End' })).toBe('The Journey’s End');
	});

	it('falls back to the number', () => {
		expect(episodeLabel({ number: 12 })).toBe('Folge 12');
	});
});

describe('year', () => {
	it('takes the year of a date', () => {
		expect(year('2023-09-29')).toBe('2023');
	});

	it('is empty when the date is unknown', () => {
		expect(year(undefined)).toBe('');
	});
});

describe('getShowcase', () => {
	it('returns the covers', async () => {
		const f: typeof fetch = () =>
			Promise.resolve(new Response('{"covers":["a.jpg","b.jpg"]}', { status: 200 }));
		expect(await getShowcase(f)).toEqual(['a.jpg', 'b.jpg']);
	});
});

describe('showcaseColumns', () => {
	it('deals covers round-robin', () => {
		expect(showcaseColumns(['a', 'b', 'c', 'd'], 2, 2)).toEqual([
			['a', 'c'],
			['b', 'd']
		]);
	});

	it('repeats covers until every column is long enough', () => {
		expect(showcaseColumns(['a', 'b'], 2, 3)).toEqual([
			['a', 'a', 'a'],
			['b', 'b', 'b']
		]);
	});

	it('has no columns without covers', () => {
		expect(showcaseColumns([], 3, 5)).toEqual([]);
	});
});
