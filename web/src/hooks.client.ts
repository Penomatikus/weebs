import type { HandleClientError } from '@sveltejs/kit/hooks';

/**
 * Words the errors weebs didn't raise itself in German for the error page:
 * SvelteKit's own (such as an unknown page) and unexpected ones (such as an
 * unreachable server). Errors raised with error(), whose messages are already
 * German, are left as they are.
 */
export const handleError: HandleClientError = (caught) => {
	switch (caught.kind) {
		case 'framework':
			return {
				message:
					caught.error.status === 404
						? 'Diese Seite gibt es nicht.'
						: 'Etwas ist schiefgelaufen. Versuch es noch einmal.'
			};
		case 'unknown':
			return { message: 'Etwas ist schiefgelaufen. Versuch es noch einmal.' };
		default:
			return;
	}
};
