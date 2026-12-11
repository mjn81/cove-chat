// Shared WebSocket lifecycle logic: connect, heartbeat, and backoff
// reconnect. Used by both the SharedWorker (src/ws/shared.worker.ts, for
// browsers that support it) and the direct-connection fallback (src/ws.ts,
// used by the Wails desktop app and browsers without SharedWorker support).
//
// These two paths used to duplicate this logic independently and had drifted
// out of sync — the direct-connection path was missing an `onerror` handler
// entirely, so on the desktop app (which always uses it) a TLS/DNS/refused
// connection produced no diagnostic signal beyond a generic close code.
// Fixing it in one place keeps both paths behaviorally identical.

export interface SocketManagerCallbacks {
	onOpen: () => void;
	onMessage: (raw: string) => void;
	onClose: (code: number) => void;
	onError: (err: unknown) => void;
}

export interface SocketManager {
	connect: (url?: string, protocols?: string[]) => void;
	disconnect: () => void;
	send: (payload: unknown) => void;
	isOpen: () => boolean;
	/**
	 * The user came back (tab visible, window focused, network online, page restored): get live right now.
	 * Reconnects at once when there is no socket (skipping any backoff wait) and, when the socket claims to be open,
	 * checks that it still is, replacing it if it is dead. No-op after disconnect().
	 */
	wake: () => void;
}

// The first retry after a drop is (almost) immediate; only a server that keeps failing is given longer and longer.
// A little jitter on every wait keeps a restarted server from receiving every client in the same millisecond.
const FIRST_RECONNECT_MAX_JITTER_MS = 250;
const RECONNECT_BASE_MS = 500;
const MAX_RECONNECT_DELAY_MS = 30_000;
const HEARTBEAT_INTERVAL_MS = 15_000;
// Every ping must be answered (the server replies pong) within this time, else the socket is dead. Some
// proxies/NATs drop a connection without ever sending a close frame, leaving it in a zombie `OPEN` state that
// silently swallows sends forever.
const PONG_TIMEOUT_MS = 6_000;
// After coming back (wake) a socket that does not answer a ping within this time is replaced.
const WAKE_PROBE_TIMEOUT_MS = 2_500;
// A connection attempt that has not opened by now is abandoned and retried (browsers wait far longer on a black hole).
const CONNECT_TIMEOUT_MS = 8_000;
// Close code reported when this side gave up on a socket that stopped answering.
export const CLOSE_STALE = 4000;

export function createSocketManager(callbacks: SocketManagerCallbacks): SocketManager {
	let socket: WebSocket | null = null;
	let heartbeatTimer: ReturnType<typeof setInterval> | null = null;
	let watchdogTimer: ReturnType<typeof setTimeout> | null = null;
	let connectTimer: ReturnType<typeof setTimeout> | null = null;
	let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
	let attempt = 0; // failed attempts since the last open
	let lastUrl = '';
	let lastProtocols: string[] | undefined;
	let disconnected = false;
	let lastInboundAt = 0;
	let probing = false;
	let connectStartedAt = 0;

	function stopHeartbeat() {
		if (heartbeatTimer) clearInterval(heartbeatTimer);
		heartbeatTimer = null;
		if (watchdogTimer) clearTimeout(watchdogTimer);
		watchdogTimer = null;
		probing = false;
	}

	function reconnectDelay(): number {
		if (attempt === 0) return Math.random() * FIRST_RECONNECT_MAX_JITTER_MS;
		const base = Math.min(RECONNECT_BASE_MS * 2 ** (attempt - 1), MAX_RECONNECT_DELAY_MS);
		return base * (0.8 + Math.random() * 0.4);
	}

	function scheduleReconnect() {
		if (reconnectTimer) clearTimeout(reconnectTimer);
		const delay = reconnectDelay();
		attempt++;
		reconnectTimer = setTimeout(() => {
			reconnectTimer = null;
			connect(lastUrl, lastProtocols);
		}, delay);
	}

	/** Detaches a socket we no longer trust and closes it without waiting for a handshake that may never finish. */
	function abandon(dead: WebSocket) {
		dead.onopen = null;
		dead.onmessage = null;
		dead.onclose = null;
		dead.onerror = null;
		try {
			dead.close();
		} catch {
			/* already closed */
		}
		if (socket === dead) socket = null;
	}

	/** The socket stopped answering: report it closed and start over at once. */
	function declareDead(dead: WebSocket) {
		if (socket !== dead) return;
		abandon(dead);
		stopHeartbeat();
		clearConnectTimer();
		callbacks.onClose(CLOSE_STALE);
		if (!disconnected) scheduleReconnect();
	}

	/** Sends a ping and gives the socket `timeoutMs` to answer with anything at all. */
	function probe(timeoutMs: number) {
		const s = socket;
		if (!s || s.readyState !== WebSocket.OPEN || probing) return;
		probing = true;
		const sentAt = Date.now();
		s.send(JSON.stringify({ type: 'ping', payload: null }));
		if (watchdogTimer) clearTimeout(watchdogTimer);
		watchdogTimer = setTimeout(() => {
			watchdogTimer = null;
			probing = false;
			if (lastInboundAt < sentAt) declareDead(s);
		}, timeoutMs);
	}

	function startHeartbeat() {
		stopHeartbeat();
		lastInboundAt = Date.now();
		heartbeatTimer = setInterval(() => probe(PONG_TIMEOUT_MS), HEARTBEAT_INTERVAL_MS);
	}

	function clearConnectTimer() {
		if (connectTimer) clearTimeout(connectTimer);
		connectTimer = null;
	}

	function connect(url?: string, protocols?: string[]) {
		disconnected = false;

		if (socket) {
			if (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING) {
				if (!url || url === lastUrl) return;
				// URL changed (e.g. new token) — close the old one and start fresh.
				abandon(socket);
				stopHeartbeat();
			}
		}
		if (reconnectTimer) {
			clearTimeout(reconnectTimer);
			reconnectTimer = null;
		}

		lastUrl = url || lastUrl;
		lastProtocols = protocols ?? lastProtocols;
		const s = lastProtocols?.length ? new WebSocket(lastUrl, lastProtocols) : new WebSocket(lastUrl);
		socket = s;
		connectStartedAt = Date.now();

		clearConnectTimer();
		connectTimer = setTimeout(() => {
			connectTimer = null;
			if (socket === s && s.readyState === WebSocket.CONNECTING) declareDead(s);
		}, CONNECT_TIMEOUT_MS);

		s.onopen = () => {
			clearConnectTimer();
			attempt = 0;
			callbacks.onOpen();
			startHeartbeat();
		};

		s.onmessage = (event) => {
			lastInboundAt = Date.now();
			callbacks.onMessage(event.data);
		};

		s.onclose = (ev) => {
			clearConnectTimer();
			stopHeartbeat();
			if (socket === s) socket = null;
			callbacks.onClose(ev.code);

			if (disconnected || ev.code === 1000 || ev.code === 1001) {
				return;
			}
			scheduleReconnect();
		};

		s.onerror = (err) => {
			callbacks.onError(err);
		};
	}

	function wake() {
		if (disconnected || !lastUrl) return;
		const s = socket;
		if (!s || s.readyState === WebSocket.CLOSED || s.readyState === WebSocket.CLOSING) {
			// Nothing to wait for: skip the backoff and connect now. (Not more than once a second: focus and
			// visibility events can arrive in bursts while the server is down.)
			if (Date.now() - connectStartedAt < 1000) return;
			attempt = 0;
			if (s) abandon(s);
			connect(lastUrl, lastProtocols);
			return;
		}
		if (s.readyState === WebSocket.CONNECTING) {
			// A handshake that has been pending for a while (through a sleep, say) is not coming: restart it. A fresh
			// one is left alone. (Wall-clock time, because timers do not advance while the machine sleeps.)
			if (Date.now() - connectStartedAt > WAKE_PROBE_TIMEOUT_MS) {
				attempt = 0;
				abandon(s);
				stopHeartbeat();
				connect(lastUrl, lastProtocols);
			}
			return;
		}
		// Heard from the server a moment ago: it is alive, no need to ask.
		if (Date.now() - lastInboundAt < 1000) return;
		probe(WAKE_PROBE_TIMEOUT_MS);
	}

	function disconnect() {
		disconnected = true;
		if (reconnectTimer) clearTimeout(reconnectTimer);
		reconnectTimer = null;
		clearConnectTimer();
		stopHeartbeat();
		attempt = 0;
		socket?.close(1000, 'User logout');
		socket = null;
	}

	function send(payload: unknown) {
		if (socket?.readyState === WebSocket.OPEN) {
			socket.send(JSON.stringify(payload));
		}
	}

	function isOpen(): boolean {
		return socket?.readyState === WebSocket.OPEN;
	}

	return { connect, disconnect, send, isOpen, wake };
}
