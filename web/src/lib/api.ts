/** An error response from the weebs JSON API. */
export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
		this.name = 'ApiError';
	}
}

/**
 * Calls the weebs JSON API at `path` (relative to /api) and returns the decoded body.
 * Non-2xx responses throw an ApiError carrying the server's `error` message.
 */
export async function api<T>(
	path: string,
	init?: RequestInit,
	f: typeof fetch = fetch
): Promise<T> {
	const res = await f(`/api${path}`, {
		...init,
		headers: { 'Content-Type': 'application/json', ...init?.headers }
	});
	const body: unknown = await res.json().catch(() => null);
	if (!res.ok) {
		throw new ApiError(res.status, errorMessage(body) ?? res.statusText);
	}
	return body as T;
}

function errorMessage(body: unknown): string | undefined {
	if (
		typeof body === 'object' &&
		body !== null &&
		'error' in body &&
		typeof body.error === 'string'
	) {
		return body.error;
	}
	return undefined;
}
