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

/** German names of the Statuses. */
const statusLabels: Record<string, string> = {
	planning: 'Geplant',
	watching: 'Am Schauen',
	completed: 'Abgeschlossen',
	paused: 'Pausiert',
	dropped: 'Abgebrochen'
};

/** "Geplant", "Am Schauen", … for a Status. */
export function statusLabel(status: string): string {
	return statusLabels[status] ?? status;
}

/** German texts for the errors the API answers in English. */
const apiMessages: Record<string, string> = {
	'no such group': 'Diese Gruppe gibt es nicht, oder du bist kein Mitglied.',
	'no such entry': 'Diesen Eintrag gibt es nicht, oder du darfst ihn nicht sehen.',
	'nothing selected': 'Wähle aus, was hinzugefügt werden soll.',
	'entry is not in planning': 'Das geht nur, solange der Eintrag geplant ist.',
	"entry's last season":
		'Die letzte Staffel kann nicht entfernt werden. Lösche stattdessen den Eintrag.',
	'a group name has 1 to 40 characters': 'Ein Gruppenname hat 1 bis 40 Zeichen.',
	'invalid invite link': 'Dieser Einladungslink ist ungültig, schon benutzt oder abgelaufen.',
	'already a member': 'Du bist schon Mitglied dieser Gruppe.',
	'invite link is not for a group':
		'Dieser Link ist nur zum Registrieren, und du hast schon ein Konto.',
	'invalid username': 'Ein Benutzername hat 3 bis 20 Zeichen: Buchstaben, Ziffern, _ und -.',
	'invalid email address': 'Das sieht nicht nach einer E-Mail-Adresse aus.',
	'password too short': 'Ein Passwort hat mindestens 10 Zeichen.',
	'username is taken': 'Diesen Benutzernamen gibt es schon.',
	'email address already has an account': 'Für diese E-Mail-Adresse gibt es schon ein Konto.'
};

/** A message for the User about a failed API call. */
export function errorMessage(err: unknown): string {
	if (err instanceof ApiError) {
		if (err.message in apiMessages) {
			return apiMessages[err.message];
		}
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

/** A runtime in minutes as "24min", "1h 25min" or "2h"; '' when unknown. */
export function durationLabel(minutes?: number): string {
	if (!minutes || minutes <= 0) {
		return '';
	}
	const hours = Math.floor(minutes / 60);
	const rest = minutes % 60;
	if (hours === 0) {
		return `${rest}min`;
	}
	return rest === 0 ? `${hours}h` : `${hours}h ${rest}min`;
}
