// Where the API lives. Kept apart from api/client.ts (axios and the whole API surface) so the early socket start
// (ws/early.ts) can learn the server address without loading any of that.

export const getBaseUrl = () => {
	const envUrl = import.meta.env.VITE_API_URL;

	// If an environment URL is provided and it's not localhost, use it
	if (envUrl && !envUrl.includes('localhost')) {
		return envUrl.replace(/\/$/, '');
	}

	// In production builds, we don't want to fallback to localhost:4000
	// unless specifically requested via environment variables.
	if (import.meta.env.PROD) {
		return envUrl ? envUrl.replace(/\/$/, '') : '';
	}

	if (typeof window !== 'undefined') {
		const host = window.location.hostname;
		if (host === '[::1]' || host === '127.0.0.1' || host === 'localhost') {
			let port = '4000';
			if (envUrl) {
				try {
					port = new URL(envUrl).port || '4000';
				} catch {
					// fallback to 4000
				}
			}
			// Match the page's own hostname. The session cookie is
			// SameSite=Lax, and browsers treat 'localhost' and '127.0.0.1'
			// as different sites for that purpose — pointing API calls at a
			// different loopback alias than the page itself is served from
			// makes every post-login request look cross-site, so the cookie
			// gets silently withheld and the user is bounced back to login.
			const apiHost = host === '[::1]' ? '127.0.0.1' : host;
			return `http://${apiHost}:${port}`;
		}
	}
	return (envUrl ?? 'http://127.0.0.1:4000').replace(/\/$/, '');
};

/** The WebSocket address for a server base URL: http -> ws, https -> wss, plus the /ws path. */
export function wsUrlFor(baseUrl: string): string {
	// An empty base (production build served by the server itself) means the page's own origin.
	const url = new URL(baseUrl || window.location.origin, window.location.href);
	const protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
	return `${protocol}//${url.host}/ws`;
}
