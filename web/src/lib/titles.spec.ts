import { describe, it, expect } from 'vitest';
import {
	episodeLabel,
	getRecentTitles,
	getTitle,
	rememberTitle,
	searchTitles,
	soundtrackLinks,
	year
} from './titles';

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

	it('loads the recently opened Titles', async () => {
		await getRecentTitles(expectUrl('/api/recent'));
	});

	it('remembers an opened Title by what the start page shows of it', async () => {
		let sent: unknown;
		const f: typeof fetch = (input, init) => {
			expect(input).toBe('/api/recent');
			expect(init?.method).toBe('POST');
			sent = JSON.parse(init?.body as string);
			return Promise.resolve(new Response(null, { status: 204 }));
		};
		await rememberTitle(
			{
				id: '46474',
				name: 'Frieren',
				originalName: 'Sousou no Frieren',
				coverUrl: 'https://x/y.jpg',
				movie: false,
				streaming: [],
				seasons: [
					{ id: '46474', name: 'S1', episodes: [], streaming: [] },
					{ id: '49240', name: 'S2', episodes: [], streaming: [] }
				],
				related: []
			},
			f
		);
		expect(sent).toEqual({
			id: '46474',
			name: 'Frieren',
			coverUrl: 'https://x/y.jpg',
			movie: false,
			seasons: 2
		});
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

describe('soundtrackLinks', () => {
	it('searches each music service for the soundtrack', () => {
		const links = soundtrackLinks('Frieren: Beyond Journey’s End Season 2');
		expect(links.map((l) => l.site)).toEqual(['Spotify', 'Apple Music', 'YouTube Music']);
		expect(links[0].url).toBe(
			'https://open.spotify.com/search/Frieren%3A%20Beyond%20Journey%E2%80%99s%20End%20Season%202%20Soundtrack'
		);
	});
});
