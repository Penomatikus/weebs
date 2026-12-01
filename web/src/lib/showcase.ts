import { api } from '#lib/api.ts';

/**
 * The largest the start page's poster wall grows, in px. It fills windows up
 * to this size; in larger ones it stays this size, centred, and fades out at
 * its edges. 1920 × 1200 covers common desktop screens (Full HD, WUXGA).
 */
export const wallMax = { width: 1920, height: 1200 };

/** Windows narrower than this, in px, get smaller posters. */
const narrowWindow = 640;

/** How fast the columns slide, in px per second; columns differ slightly. */
const slideSpeeds = [12, 14, 16];

/** How the poster wall is laid out for a window size. */
export interface WallLayout {
	/** Width of a poster column, in px. */
	columnWidth: number;
	/** Space between columns and between posters, in px. */
	gap: number;
	/** Columns across the wall; the outer ones are partly cut off. */
	columns: number;
	/** Posters per column, so one pass of a column is taller than the wall. */
	perColumn: number;
}

/** Loads the cover art of the most popular anime, for the start page's background. */
export async function getShowcase(f: typeof fetch = fetch): Promise<string[]> {
	const { covers } = await api<{ covers: string[] }>('/showcase', undefined, f);
	return covers;
}

/** Lays the wall out for a window of the given size, in px, up to wallMax. */
export function wallLayout(windowWidth: number, windowHeight: number): WallLayout {
	const width = Math.min(windowWidth, wallMax.width);
	const height = Math.min(windowHeight, wallMax.height);
	const narrow = windowWidth < narrowWindow;
	const columnWidth = narrow ? 112 : 160;
	const gap = narrow ? 12 : 16;
	return {
		columnWidth,
		gap,
		columns: Math.ceil(width / (columnWidth + gap)) + 1,
		perColumn: Math.max(3, Math.ceil(height / posterStep(columnWidth, gap)) + 1)
	};
}

/**
 * How long column `i` takes to slide by one pass, in seconds, so the wall
 * moves equally calmly at every size.
 */
export function slideSeconds(layout: WallLayout, i: number): number {
	const pass = layout.perColumn * posterStep(layout.columnWidth, layout.gap);
	return Math.round(pass / slideSpeeds[i % slideSpeeds.length]);
}

/** The height of a 2:3 poster plus the gap below it. */
function posterStep(columnWidth: number, gap: number): number {
	return columnWidth * 1.5 + gap;
}

/**
 * Deals covers into `n` columns, round-robin, so neighbouring columns don't
 * start with the same anime. Each column repeats the covers until it has at
 * least `min`, so short lists still fill the wall.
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
