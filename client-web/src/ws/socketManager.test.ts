import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createSocketManager } from './socketManager';

// A minimal fake WebSocket the test fully controls — no real network I/O.
class FakeWebSocket {
	static OPEN = 1;
	static CONNECTING = 0;
	static CLOSED = 3;

	static instances: FakeWebSocket[] = [];

	url: string;
	readyState = FakeWebSocket.CONNECTING;
	onopen: (() => void) | null = null;
	onmessage: ((event: { data: string }) => void) | null = null;
	onclose: ((event: { code: number }) => void) | null = null;
	onerror: ((event: unknown) => void) | null = null;
	sent: string[] = [];

	constructor(url: string) {
		this.url = url;
		FakeWebSocket.instances.push(this);
	}

	open() {
		this.readyState = FakeWebSocket.OPEN;
		this.onopen?.();
	}

	message(data: string) {
		this.onmessage?.({ data });
	}

	close(code = 1000) {
		this.readyState = FakeWebSocket.CLOSED;
		this.onclose?.({ code });
	}

	error(err: unknown) {
		this.onerror?.(err);
	}

	send(data: string) {
		this.sent.push(data);
	}
}

beforeEach(() => {
	vi.useFakeTimers();
	// Backoff jitter is random; pin it so the timing the tests rely on is the same every run.
	vi.spyOn(Math, 'random').mockReturnValue(0.5);
	FakeWebSocket.instances = [];
	// @ts-expect-error test double
	globalThis.WebSocket = FakeWebSocket;
});

afterEach(() => {
	vi.restoreAllMocks();
	vi.useRealTimers();
});

describe('createSocketManager', () => {
	it('opens a socket to the given URL and reports open/message/close to callbacks', () => {
		const onOpen = vi.fn();
		const onMessage = vi.fn();
		const onClose = vi.fn();
		const onError = vi.fn();
		const mgr = createSocketManager({ onOpen, onMessage, onClose, onError });

		mgr.connect('ws://test/ws');
		const sock = FakeWebSocket.instances[0];
		expect(sock.url).toBe('ws://test/ws');

		sock.open();
		expect(onOpen).toHaveBeenCalledTimes(1);

		sock.message('{"type":"ping"}');
		expect(onMessage).toHaveBeenCalledWith('{"type":"ping"}');

		sock.close(1000);
		expect(onClose).toHaveBeenCalledWith(1000);
	});

	it('reports transport errors via onError — this is the fix: the direct-connection path used to have no onerror handler at all', () => {
		const onError = vi.fn();
		const mgr = createSocketManager({
			onOpen: vi.fn(),
			onMessage: vi.fn(),
			onClose: vi.fn(),
			onError,
		});

		mgr.connect('ws://test/ws');
		const sock = FakeWebSocket.instances[0];
		const fakeErrorEvent = { message: 'boom' };
		sock.error(fakeErrorEvent);

		expect(onError).toHaveBeenCalledWith(fakeErrorEvent);
	});

	it('reconnects with backoff after an abnormal close', () => {
		const onOpen = vi.fn();
		const mgr = createSocketManager({
			onOpen,
			onMessage: vi.fn(),
			onClose: vi.fn(),
			onError: vi.fn(),
		});

		mgr.connect('ws://test/ws');
		FakeWebSocket.instances[0].open();
		FakeWebSocket.instances[0].close(1006); // abnormal closure

		expect(FakeWebSocket.instances).toHaveLength(1);
		vi.advanceTimersByTime(250); // the first retry is (almost) immediate
		expect(FakeWebSocket.instances).toHaveLength(2);
	});

	it('backs off when the server keeps failing and starts over after an open', () => {
		const mgr = createSocketManager({ onOpen: vi.fn(), onMessage: vi.fn(), onClose: vi.fn(), onError: vi.fn() });
		mgr.connect('ws://test/ws');
		FakeWebSocket.instances[0].close(1006);
		vi.advanceTimersByTime(250);
		expect(FakeWebSocket.instances).toHaveLength(2);
		FakeWebSocket.instances[1].close(1006); // second failure: at least 0.4 s
		vi.advanceTimersByTime(399);
		expect(FakeWebSocket.instances).toHaveLength(2);
		vi.advanceTimersByTime(200);
		expect(FakeWebSocket.instances).toHaveLength(3);
		FakeWebSocket.instances[2].open(); // healed: the next drop is quick again
		FakeWebSocket.instances[2].close(1006);
		vi.advanceTimersByTime(250);
		expect(FakeWebSocket.instances).toHaveLength(4);
	});

	it('does NOT reconnect after a normal closure (1000) or going-away (1001)', () => {
		const mgr = createSocketManager({
			onOpen: vi.fn(),
			onMessage: vi.fn(),
			onClose: vi.fn(),
			onError: vi.fn(),
		});

		mgr.connect('ws://test/ws');
		FakeWebSocket.instances[0].open();
		FakeWebSocket.instances[0].close(1000);

		vi.advanceTimersByTime(60_000);
		expect(FakeWebSocket.instances).toHaveLength(1);
	});

	it('sends a heartbeat ping on an interval while open', () => {
		const mgr = createSocketManager({
			onOpen: vi.fn(),
			onMessage: vi.fn(),
			onClose: vi.fn(),
			onError: vi.fn(),
		});

		mgr.connect('ws://test/ws');
		const sock = FakeWebSocket.instances[0];
		sock.open();

		vi.advanceTimersByTime(15_000);
		expect(sock.sent).toEqual([JSON.stringify({ type: 'ping', payload: null })]);
	});

	it('disconnect() stops the heartbeat and does not schedule a reconnect', () => {
		const onClose = vi.fn();
		const mgr = createSocketManager({
			onOpen: vi.fn(),
			onMessage: vi.fn(),
			onClose,
			onError: vi.fn(),
		});

		mgr.connect('ws://test/ws');
		const sock = FakeWebSocket.instances[0];
		sock.open();

		mgr.disconnect();
		expect(sock.readyState).toBe(FakeWebSocket.CLOSED);

		vi.advanceTimersByTime(60_000);
		expect(FakeWebSocket.instances).toHaveLength(1); // no reconnect attempt
	});

	it('isOpen() reflects the live socket state', () => {
		const mgr = createSocketManager({
			onOpen: vi.fn(),
			onMessage: vi.fn(),
			onClose: vi.fn(),
			onError: vi.fn(),
		});

		expect(mgr.isOpen()).toBe(false);

		mgr.connect('ws://test/ws');
		expect(mgr.isOpen()).toBe(false); // still connecting

		FakeWebSocket.instances[0].open();
		expect(mgr.isOpen()).toBe(true);

		FakeWebSocket.instances[0].close(1000);
		expect(mgr.isOpen()).toBe(false);
	});

	it('send() delivers through the live socket only while OPEN', () => {
		const mgr = createSocketManager({
			onOpen: vi.fn(),
			onMessage: vi.fn(),
			onClose: vi.fn(),
			onError: vi.fn(),
		});

		mgr.connect('ws://test/ws');
		const sock = FakeWebSocket.instances[0];

		mgr.send({ type: 'ping', payload: null }); // not open yet — dropped
		expect(sock.sent).toHaveLength(0);

		sock.open();
		mgr.send({ type: 'ping', payload: null });
		expect(sock.sent).toEqual([JSON.stringify({ type: 'ping', payload: null })]);
	});

	const make = () => {
		const onClose = vi.fn();
		const mgr = createSocketManager({ onOpen: vi.fn(), onMessage: vi.fn(), onClose, onError: vi.fn() });
		return { mgr, onClose };
	};

	describe('wake()', () => {
		it('reconnects at once when the socket is gone, skipping the backoff wait', () => {
			const { mgr } = make();
			mgr.connect('ws://test/ws');
			FakeWebSocket.instances[0].open();
			// Several failures in a row: the next retry would be seconds away. Each wait is below the 8 s connect
			// timeout, so a socket made by a retry is closed by the test before the manager gives up on it itself
			// (advancing 30 s per round let that timeout fire and open extra, randomly timed sockets).
			for (let i = 1; i <= 4; i++) {
				FakeWebSocket.instances[i - 1].close(1006);
				vi.advanceTimersByTime(5_000);
				expect(FakeWebSocket.instances).toHaveLength(i + 1);
			}
			FakeWebSocket.instances[4].close(1006);
			const before = FakeWebSocket.instances.length;
			vi.advanceTimersByTime(1500); // past the one-second throttle; the pending retry (3.2 s or more) has not fired
			mgr.wake();
			expect(FakeWebSocket.instances).toHaveLength(before + 1);
		});

		it('replaces an open socket that does not answer a ping', () => {
			const { mgr, onClose } = make();
			mgr.connect('ws://test/ws');
			const dead = FakeWebSocket.instances[0];
			dead.open();
			vi.advanceTimersByTime(10_000); // laptop was asleep; the server said nothing since
			mgr.wake();
			expect(dead.sent).toEqual([JSON.stringify({ type: 'ping', payload: null })]);
			vi.advanceTimersByTime(2_500);
			expect(onClose).toHaveBeenCalledWith(4000);
			vi.advanceTimersByTime(250);
			expect(FakeWebSocket.instances).toHaveLength(2);
		});

		it('keeps an open socket that answers the ping', () => {
			const { mgr, onClose } = make();
			mgr.connect('ws://test/ws');
			const live = FakeWebSocket.instances[0];
			live.open();
			vi.advanceTimersByTime(10_000);
			mgr.wake();
			live.message('{"type":"pong"}');
			vi.advanceTimersByTime(10_000);
			expect(onClose).not.toHaveBeenCalled();
			expect(FakeWebSocket.instances).toHaveLength(1);
		});

		it('does not ping a socket the server just spoke on', () => {
			const { mgr } = make();
			mgr.connect('ws://test/ws');
			const live = FakeWebSocket.instances[0];
			live.open();
			live.message('{"type":"presence"}');
			mgr.wake();
			expect(live.sent).toHaveLength(0);
		});

		it('does nothing after disconnect()', () => {
			const { mgr } = make();
			mgr.connect('ws://test/ws');
			mgr.disconnect();
			mgr.wake();
			vi.advanceTimersByTime(60_000);
			expect(FakeWebSocket.instances).toHaveLength(1);
		});
	});

	it('abandons a heartbeat ping nobody answers and reconnects', () => {
		const { mgr, onClose } = make();
		mgr.connect('ws://test/ws');
		FakeWebSocket.instances[0].open();
		vi.advanceTimersByTime(15_000); // ping goes out
		vi.advanceTimersByTime(6_000); // no pong
		expect(onClose).toHaveBeenCalledWith(4000);
		vi.advanceTimersByTime(250);
		expect(FakeWebSocket.instances).toHaveLength(2);
	});

	it('gives up on a connection attempt that never opens and tries again', () => {
		const { mgr } = make();
		mgr.connect('ws://test/ws'); // the handshake hangs
		vi.advanceTimersByTime(8_000);
		vi.advanceTimersByTime(250);
		expect(FakeWebSocket.instances).toHaveLength(2);
	});
});
