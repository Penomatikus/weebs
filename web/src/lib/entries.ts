import { api } from '#lib/api.ts';
import type { Title } from '#lib/titles.ts';

/** Where an Entry stands. */
export type Status = 'planning' | 'watching' | 'completed' | 'paused' | 'dropped';

/** The Statuses in the order they are offered. */
export const statuses: Status[] = ['planning', 'watching', 'completed', 'paused', 'dropped'];

/** An Entry as lists show it. */
export interface EntrySummary {
	id: number;
	/** The Group of a Group Entry; absent for a Personal Entry. */
	groupId?: number;
	groupName?: string;
	/** The Username of a Personal Entry's User; absent for a Group Entry. */
	owner?: string;
	titleId: string;
	name: string;
	coverUrl?: string;
	movie: boolean;
	/** How many Seasons the Entry covers, of the Title's titleSeasons. */
	seasons: number;
	titleSeasons: number;
	status: Status;
	private: boolean;
	hiddenScores: boolean;
}

/** An Entry as a Title's page shows it: where the Title already is. */
export interface TitleEntry extends EntrySummary {
	/** The Seasons the Entry covers, in the Title's order; none for a Movie. */
	seasonIds: string[];
}

/** An Entry with weebs' copy of its Title. */
export interface Entry extends EntrySummary {
	title: Title;
	/** The Seasons the Entry covers, in the Title's order. */
	seasonIds: string[];
}

/** What to add from a Title's page. */
export interface Selection {
	/** Every Season, or the Title itself when it is a Movie. */
	allSeasons?: boolean;
	seasons?: string[];
	/** Every Related Title, each into an Entry of its own. */
	allRelated?: boolean;
	related?: string[];
}

/** Changes to an Entry; absent fields stay as they are. */
export interface EntryChange {
	status?: Status;
	private?: boolean;
	hiddenScores?: boolean;
}

/** Adds `sel` of Title `titleId` to a Group's Entries, or the User's own without `groupId`. */
export function addToEntries(
	titleId: string,
	sel: Selection,
	groupId?: number,
	f: typeof fetch = fetch
): Promise<EntrySummary[]> {
	return api<EntrySummary[]>(
		'/entries',
		{ method: 'POST', body: JSON.stringify({ groupId: groupId ?? 0, titleId, ...sel }) },
		f
	);
}

/** Loads a Group's Entries, or the User's Personal Entries without `groupId`. */
export function listEntries(groupId?: number, f: typeof fetch = fetch): Promise<EntrySummary[]> {
	return api<EntrySummary[]>(groupId ? `/entries?group=${groupId}` : '/entries', undefined, f);
}

/**
 * Loads the Entries the User's Groups and the User have for Title `titleId`
 * and its Related Titles `related`, with the Seasons each covers.
 */
export function titleEntries(
	titleId: string,
	related: string[] = [],
	f: typeof fetch = fetch
): Promise<TitleEntry[]> {
	const query = related.length > 0 ? `?related=${encodeURIComponent(related.join(','))}` : '';
	return api<TitleEntry[]>(`/titles/${encodeURIComponent(titleId)}/entries${query}`, undefined, f);
}

/**
 * Names the lists, "Meine Liste" or a Group's name, that have Title
 * `titleId`: whose Entry for it covers Season `seasonId`, or without
 * `seasonId`, that have an Entry for it at all.
 */
export function listsWith(entries: TitleEntry[], titleId: string, seasonId?: string): string[] {
	return entries
		.filter((e) => e.titleId === titleId && (!seasonId || e.seasonIds.includes(seasonId)))
		.map((e) => e.groupName ?? 'Meine Liste');
}

/** Loads Entry `id` with its Title. */
export function getEntry(id: number, f: typeof fetch = fetch): Promise<Entry> {
	return api<Entry>(`/entries/${id}`, undefined, f);
}

/** Changes Entry `id`. */
export function changeEntry(
	id: number,
	change: EntryChange,
	f: typeof fetch = fetch
): Promise<EntrySummary> {
	return api<EntrySummary>(`/entries/${id}`, { method: 'PATCH', body: JSON.stringify(change) }, f);
}

/** Takes Season `seasonId` out of Entry `id`. */
export async function removeSeason(
	id: number,
	seasonId: string,
	f: typeof fetch = fetch
): Promise<void> {
	await api<null>(
		`/entries/${id}/seasons/${encodeURIComponent(seasonId)}`,
		{ method: 'DELETE' },
		f
	);
}

/** Deletes Entry `id`. */
export async function deleteEntry(id: number, f: typeof fetch = fetch): Promise<void> {
	await api<null>(`/entries/${id}`, { method: 'DELETE' }, f);
}

/** Groups entries by Status, in the order Statuses are offered, leaving out empty ones. */
export function byStatus(entries: EntrySummary[]): { status: Status; entries: EntrySummary[] }[] {
	return statuses
		.map((status) => ({ status, entries: entries.filter((e) => e.status === status) }))
		.filter((g) => g.entries.length > 0);
}
