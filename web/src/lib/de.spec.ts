import { describe, it, expect } from 'vitest';
import { ApiError } from './api';
import { episodesLabel, errorMessage, formatDate, seasonsLabel } from './de';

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
