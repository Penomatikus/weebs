import { describe, it, expect } from 'vitest';
import { episodeLabel, getTitle, searchTitles, soundtrackLinks, year } from './titles';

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

describe('soundtrackLinks', () => {
	it('searches each music service for the soundtrack', () => {
		const links = soundtrackLinks('Frieren: Beyond Journey’s End Season 2');
		expect(links.map((l) => l.site)).toEqual(['Spotify', 'Apple Music', 'YouTube Music']);
		expect(links[0].url).toBe(
			'https://open.spotify.com/search/Frieren%3A%20Beyond%20Journey%E2%80%99s%20End%20Season%202%20Soundtrack'
		);
	});
});
