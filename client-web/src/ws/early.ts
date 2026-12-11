// Starts the realtime connection before the app has finished loading.
//
// The page used to open the socket only after React had mounted and the auth store had run (about a second of work
// on a cold start, mostly waiting): load script, load language, mount, fetch the SharedWorker script (another round
// trip), then connect (TCP, TLS and the upgrade, three more). The socket does not need any of that for a browser
// that already has a session: the session cookie travels with the handshake and the server decides. So when this
// device remembers a signed-in user, the worker is created and told to connect as soon as this script runs, in
// parallel with everything else. What it sends meanwhile is held here and handed over, in order, when
// ws.ts takes the connection over (wsConnect, called by the auth store); a session that turns out to be expired
// ends up as the same 401 and the same sign-out as before.
//
// Only used by browsers with SharedWorker. The desktop app (token handed over after startup) and browsers without
// SharedWorker keep the direct connection path in ws.ts.

import { getBaseUrl, wsUrlFor } from '@/api/base-url';
import { isWails } from '@/utils/wails';

/** The one place the SharedWorker is created (the early start and ws.ts's own start share it). */
export function createSharedWorker(): SharedWorker {
	return new SharedWorker(new URL('./shared.worker.ts', import.meta.url), {
		type: 'module',
		name: 'cove-ws',
	});
}

export interface EarlyConnection {
	sw: SharedWorker;
	/** Events that arrived before ws.ts took over, oldest first. */
	held: unknown[];
	/** The worker script could not be loaded. */
	failed: boolean;
}

let early: EarlyConnection | null = null;

/** Whether this browser remembers a signed-in user (the auth store's persisted state; the token is never in it). */
function hasSavedUser(): boolean {
	try {
		const raw = localStorage.getItem('auth');
		return !!raw && !!JSON.parse(raw)?.state?.user;
	} catch {
		return false;
	}
}

export function startEarlyConnect(): void {
	if (early || typeof window === 'undefined' || typeof SharedWorker === 'undefined') return;
	if (isWails() || !hasSavedUser()) return;
	try {
		const sw = createSharedWorker();
		const conn: EarlyConnection = { sw, held: [], failed: false };
		sw.port.onmessage = (event: MessageEvent) => {
			conn.held.push(event.data);
		};
		sw.onerror = () => {
			conn.failed = true;
		};
		sw.port.start();
		sw.port.postMessage({ cmd: 'CONNECT', payload: { url: wsUrlFor(getBaseUrl()) } });
		early = conn;
	} catch {
		// ws.ts starts the connection itself, as it always did.
	}
}

/** Hands the early connection (if any) to ws.ts, which becomes responsible for it. */
export function takeEarlyConnection(): EarlyConnection | null {
	const taken = early;
	early = null;
	return taken;
}
