import { siApplemusic, siSpotify, siYoutubemusic } from 'simple-icons';
import { api } from '#lib/api.ts';

/** One Title found by search. */
export interface SearchResult {
	/** The Title's id, for its page at /titles/{id}. */
	id: string;
	/** In German where TMDB has a German name. */
	name: string;
	/** The name in Kitsu, usually romaji. */
	originalName: string;
	coverUrl?: string;
	/** When its first Season started, or the Movie was released (YYYY-MM-DD). */
	startDate?: string;
	movie: boolean;
	/** How many Seasons the Title has; 0 for a Movie, and for a show only TMDB lists. */
	seasons: number;
}

/** Where a Season or Movie can be watched. */
export interface StreamingLink {
	site: string;
	url: string;
	/** The service's logo, where TMDB has one. */
	logoUrl?: string;
}

/** One instalment of a Season. */
export interface Episode {
	number: number;
	title?: string;
	airDate?: string;
	/** How long it runs, in minutes. */
	runtime?: number;
	/** Which part of a split Season it belongs to, from 1. */
	part?: number;
}

/** One run of a Title's Episodes. */
export interface Season {
	id: string;
	name: string;
	startDate?: string;
	coverUrl?: string;
	/** German plot summary, where TMDB has one for this Season. */
	summary?: string;
	/** How long an Episode usually runs, in minutes. */
	episodeRuntime?: number;
	/** How many parts a split Season has (Kitsu lists them separately); absent when it isn't split. */
	parts?: number;
	episodes: Episode[];
	streaming: StreamingLink[];
}

/** A Movie, special or OVA listed under a Title; a Title in its own right. */
export interface RelatedTitle {
	id: string;
	name: string;
	startDate?: string;
	coverUrl?: string;
	movie: boolean;
}

/** A whole anime: Seasons with Episodes, or a Movie. */
export interface Title {
	id: string;
	/** In German where TMDB has a German name. */
	name: string;
	/** The name in Kitsu, usually romaji. */
	originalName: string;
	/** When the first Season started, or the Movie was released (YYYY-MM-DD). */
	startDate?: string;
	coverUrl?: string;
	movie: boolean;
	/** A Movie's German plot summary, where TMDB has one. */
	summary?: string;
	/** How long a Movie runs, in minutes. */
	runtime?: number;
	/** Where a Movie can be watched; empty for other Titles. */
	streaming: StreamingLink[];
	/** The streaming services come from JustWatch, which must be credited. */
	streamingByJustWatch?: boolean;
	seasons: Season[];
	related: RelatedTitle[];
}

/** A Title the User opened recently, for the start page. */
export interface RecentTitle {
	id: string;
	name: string;
	coverUrl?: string;
	movie: boolean;
	/** How many Seasons the Title has; 0 for a Movie. */
	seasons: number;
}

/** Loads the Titles the User opened most recently, newest first, at most five. */
export function getRecentTitles(f: typeof fetch = fetch): Promise<RecentTitle[]> {
	return api<RecentTitle[]>('/recent', undefined, f);
}

/**
 * Tells weebs the User opened Title `t`, for their recently opened Titles.
 * Call it when the page shows the Title, not when it is only preloaded.
 */
export async function rememberTitle(t: Title, f: typeof fetch = fetch): Promise<void> {
	const recent: RecentTitle = {
		id: t.id,
		name: t.name,
		coverUrl: t.coverUrl,
		movie: t.movie,
		seasons: t.seasons.length
	};
	await api<null>('/recent', { method: 'POST', body: JSON.stringify(recent) }, f);
}

/** What a search found. */
export interface SearchResults {
	/** The Titles found, best match first. */
	results: SearchResult[];
	/** When nothing was found: names the query may have meant, to search for instead. */
	suggestions: string[];
}

/** Searches the Catalogue for Titles, best match first. */
export function searchTitles(query: string, f: typeof fetch = fetch): Promise<SearchResults> {
	return api<SearchResults>(`/titles?q=${encodeURIComponent(query)}`, undefined, f);
}

/** Loads the Title that Catalogue entry `id` belongs to. */
export function getTitle(id: string, f: typeof fetch = fetch): Promise<Title> {
	return api<Title>(`/titles/${encodeURIComponent(id)}`, undefined, f);
}

/** How an Episode is shown: its title, or "Folge 12" when it has none. */
export function episodeLabel(e: Episode): string {
	return e.title ?? `Folge ${e.number}`;
}

/** The year of a YYYY-MM-DD date, or '' when unknown. */
export function year(date?: string): string {
	return date?.slice(0, 4) ?? '';
}

/** A music service's search for a soundtrack. */
export interface SoundtrackLink {
	site: string;
	url: string;
	/** The service's brand icon: an SVG path in a 24×24 box, and its colour. */
	icon: { path: string; hex: string };
}

/**
 * Searches for the soundtrack of the Season or Movie called `name` on music
 * services. weebs has no soundtrack data, so these open each service's
 * search rather than the album itself.
 */
export function soundtrackLinks(name: string): SoundtrackLink[] {
	const q = encodeURIComponent(`${name} Soundtrack`);
	return [
		{ site: 'Spotify', url: `https://open.spotify.com/search/${q}`, icon: siSpotify },
		{ site: 'Apple Music', url: `https://music.apple.com/de/search?term=${q}`, icon: siApplemusic },
		{
			site: 'YouTube Music',
			url: `https://music.youtube.com/search?q=${q}`,
			icon: siYoutubemusic
		}
	];
}
