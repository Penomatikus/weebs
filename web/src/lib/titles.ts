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
	/** How many Seasons the Title has; 0 for a Movie. */
	seasons: number;
}

/** Where a Season or Movie can be watched. */
export interface StreamingLink {
	site: string;
	url: string;
}

/** One instalment of a Season. */
export interface Episode {
	number: number;
	title?: string;
	airDate?: string;
}

/** One run of a Title's Episodes. */
export interface Season {
	id: string;
	name: string;
	startDate?: string;
	coverUrl?: string;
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
	/** Where a Movie can be watched; empty for other Titles. */
	streaming: StreamingLink[];
	seasons: Season[];
	related: RelatedTitle[];
}

/** Searches the Catalogue for Titles, best match first. */
export function searchTitles(query: string, f: typeof fetch = fetch): Promise<SearchResult[]> {
	return api<SearchResult[]>(`/titles?q=${encodeURIComponent(query)}`, undefined, f);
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

/** Loads the cover art of the most popular anime, for the start page's background. */
export async function getShowcase(f: typeof fetch = fetch): Promise<string[]> {
	const { covers } = await api<{ covers: string[] }>('/showcase', undefined, f);
	return covers;
}

/**
 * Deals covers into `n` columns, round-robin, so neighbouring columns don't
 * start with the same anime. Each column repeats the covers until it has at
 * least `min`, so short lists still fill the screen.
 */
export function showcaseColumns(covers: string[], n: number, min: number): string[][] {
	if (covers.length === 0) {
		return [];
	}
	const columns: string[][] = Array.from({ length: n }, () => []);
	for (let i = 0; columns.some((c) => c.length < min); i++) {
		columns[i % n].push(covers[i % covers.length]);
	}
	return columns;
}
