import { describe, it, expect } from 'vitest';
import { ApiError } from './api';
import {
	durationLabel,
	episodesLabel,
	errorMessage,
	formatDate,
	kindLabel,
	releaseLabel,
	statusLabel,
	seasonsLabel
} from './de';

describe('formatDate', () => {
	it('formats dates the German way', () => {
		expect(formatDate('2023-09-29')).toBe('29.09.2023');
	});

	it('is empty when the date is unknown', () => {
		expect(formatDate(undefined)).toBe('');
	});
});

describe('labels', () => {
	it('counts Seasons', () => {
		expect(seasonsLabel(1)).toBe('1 Staffel');
		expect(seasonsLabel(3)).toBe('3 Staffeln');
	});

	it('counts Episodes', () => {
		expect(episodesLabel(1)).toBe('1 Folge');
		expect(episodesLabel(28)).toBe('28 Folgen');
	});
});

describe('errorMessage', () => {
	it('explains an unavailable Catalogue', () => {
		expect(errorMessage(new ApiError(503, 'the Catalogue is unavailable'))).toBe(
			'Der Katalog ist gerade nicht erreichbar. Versuch es später noch einmal.'
		);
	});

	it('falls back to a general message', () => {
		expect(errorMessage(new Error('boom'))).toBe(
			'Etwas ist schiefgelaufen. Versuch es noch einmal.'
		);
	});
});

describe('releaseLabel', () => {
	it('says when a Movie came out', () => {
		expect(releaseLabel('2020-10-16', '2026-12-01')).toBe('Erschienen am 16.10.2020');
	});

	it('says when an upcoming Movie comes out', () => {
		expect(releaseLabel('2027-03-05', '2026-12-01')).toBe('Erscheint am 05.03.2027');
	});

	it('counts today as out', () => {
		expect(releaseLabel('2026-12-01', '2026-12-01')).toBe('Erschienen am 01.12.2026');
	});

	it('admits an unknown date', () => {
		expect(releaseLabel(undefined, '2026-12-01')).toBe('Erscheinungsdatum unbekannt');
	});
});

describe('durationLabel', () => {
	it('shows runtimes under an hour in minutes', () => {
		expect(durationLabel(24)).toBe('24min');
		expect(durationLabel(59)).toBe('59min');
	});

	it('shows longer runtimes in hours and minutes', () => {
		expect(durationLabel(60)).toBe('1h');
		expect(durationLabel(85)).toBe('1h 25min');
		expect(durationLabel(117)).toBe('1h 57min');
	});

	it('is empty when unknown', () => {
		expect(durationLabel(undefined)).toBe('');
		expect(durationLabel(0)).toBe('');
	});
});

describe('kindLabel', () => {
	it('names Movies and counts Seasons', () => {
		expect(kindLabel(true, 0)).toBe('Film');
		expect(kindLabel(false, 3)).toBe('3 Staffeln');
	});

	it('says Serie when the Season count is unknown', () => {
		expect(kindLabel(false, 0)).toBe('Serie');
	});
});

describe('statusLabel', () => {
	it('names the Statuses in German', () => {
		expect(statusLabel('planning')).toBe('Geplant');
		expect(statusLabel('dropped')).toBe('Abgebrochen');
	});
});

describe('errorMessage for the API', () => {
	it('translates known API errors', () => {
		expect(errorMessage(new ApiError(409, 'entry is not in planning'))).toBe(
			'Das geht nur, solange der Eintrag geplant ist.'
		);
	});
});
