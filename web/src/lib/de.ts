import { ApiError } from '#lib/api.ts';

/** German wording and formats used across the app. */

const dateFormat = new Intl.DateTimeFormat('de-DE', {
	day: '2-digit',
	month: '2-digit',
	year: 'numeric'
});

/** Formats a YYYY-MM-DD date as e.g. 29.09.2023; '' when unknown. */
export function formatDate(date?: string): string {
	if (!date) {
		return '';
	}
	const d = new Date(`${date}T00:00:00Z`);
	return Number.isNaN(d.getTime()) ? date : dateFormat.format(d);
}

/** "1 Staffel", "3 Staffeln". */
export function seasonsLabel(n: number): string {
	return n === 1 ? '1 Staffel' : `${n} Staffeln`;
}

/** What a search result is: "Film", "3 Staffeln", or "Serie" when the count is unknown (0). */
export function kindLabel(movie: boolean, seasons: number): string {
	if (movie) {
		return 'Film';
	}
	return seasons > 0 ? seasonsLabel(seasons) : 'Serie';
}

/** "1 Folge", "12 Folgen". */
export function episodesLabel(n: number): string {
	return n === 1 ? '1 Folge' : `${n} Folgen`;
}

/** A message for the User about a failed API call. */
export function errorMessage(err: unknown): string {
	if (err instanceof ApiError) {
		switch (err.status) {
			case 401:
				return 'Bitte melde dich an.';
			case 404:
				return 'Diesen Titel gibt es nicht.';
			case 503:
				return 'Der Katalog ist gerade nicht erreichbar. Versuch es später noch einmal.';
		}
	}
	return 'Etwas ist schiefgelaufen. Versuch es noch einmal.';
}

/**
 * When a Movie comes out: "Erschienen am 16.10.2020", "Erscheint am …" for a
 * date after `today`, or "Erscheinungsdatum unbekannt". Dates are YYYY-MM-DD.
 */
export function releaseLabel(date: string | undefined, today: string): string {
	if (!date) {
		return 'Erscheinungsdatum unbekannt';
	}
	return `${date > today ? 'Erscheint' : 'Erschienen'} am ${formatDate(date)}`;
}

/** A runtime in minutes as "24 Min.", "1 Std. 57 Min." or "2 Std."; '' when unknown. */
export function durationLabel(minutes?: number): string {
	if (!minutes || minutes <= 0) {
		return '';
	}
	const hours = Math.floor(minutes / 60);
	const rest = minutes % 60;
	if (hours === 0) {
		return `${rest} Min.`;
	}
	return rest === 0 ? `${hours} Std.` : `${hours} Std. ${rest} Min.`;
}
