import { describe, it, expect } from 'vitest';
import { getShowcase, showcaseColumns, slideSeconds, wallLayout, wallMax } from './showcase';

describe('getShowcase', () => {
	it('returns the covers', async () => {
		const f: typeof fetch = () =>
			Promise.resolve(new Response('{"covers":["a.jpg","b.jpg"]}', { status: 200 }));
		expect(await getShowcase(f)).toEqual(['a.jpg', 'b.jpg']);
	});
});

describe('wallLayout', () => {
	it('fills a desktop window', () => {
		const l = wallLayout(1440, 900);
		// 10 columns of 160 + 16 px = 1760 px cover 1440 px; 5 posters of 256 px cover 900 px.
		expect(l).toEqual({ columnWidth: 160, gap: 16, columns: 10, perColumn: 5 });
		expect(l.columns * (l.columnWidth + l.gap)).toBeGreaterThanOrEqual(1440 + l.columnWidth);
	});

	it('uses smaller posters on phones', () => {
		expect(wallLayout(390, 844)).toEqual({ columnWidth: 112, gap: 12, columns: 5, perColumn: 6 });
	});

	it('stops growing at the maximum', () => {
		expect(wallLayout(3840, 2160)).toEqual(wallLayout(wallMax.width, wallMax.height));
	});

	it('keeps a few posters per column in very low windows', () => {
		expect(wallLayout(1280, 100).perColumn).toBe(3);
	});
});

describe('slideSeconds', () => {
	it('slides at the same speed however long the column is', () => {
		const short = wallLayout(1440, 600);
		const tall = wallLayout(1440, 1200);
		const speed = (l: typeof short) =>
			(l.perColumn * (l.columnWidth * 1.5 + l.gap)) / slideSeconds(l, 0);
		expect(speed(short)).toBeCloseTo(speed(tall), 0);
	});

	it('varies between neighbouring columns', () => {
		const l = wallLayout(1440, 900);
		expect(slideSeconds(l, 0)).not.toBe(slideSeconds(l, 1));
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
