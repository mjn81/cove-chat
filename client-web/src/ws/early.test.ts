import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// A stand-in SharedWorker that records what the page tells it.
class FakeSharedWorker {
	static instances: FakeSharedWorker[] = [];
	port = {
		posted: [] as unknown[],
		onmessage: null as ((e: MessageEvent) => void) | null,
		start: vi.fn(),
		postMessage(msg: unknown) {
			this.posted.push(msg);
		},
	};
	onerror: (() => void) | null = null;
	constructor() {
		FakeSharedWorker.instances.push(this);
	}
}

async function load() {
	vi.resetModules();
	return import('./early');
}

beforeEach(() => {
	FakeSharedWorker.instances = [];
	vi.stubGlobal('SharedWorker', FakeSharedWorker);
	localStorage.clear();
});

afterEach(() => {
	vi.unstubAllGlobals();
});

describe('startEarlyConnect', () => {
	it('connects at once when this device remembers a signed-in user', async () => {
		localStorage.setItem('auth', JSON.stringify({ state: { user: { id: 'u1' } }, version: 0 }));
		const { startEarlyConnect, takeEarlyConnection } = await load();

		startEarlyConnect();

		expect(FakeSharedWorker.instances).toHaveLength(1);
		const posted = FakeSharedWorker.instances[0].port.posted as { cmd: string; payload: { url: string } }[];
		expect(posted).toHaveLength(1);
		expect(posted[0].cmd).toBe('CONNECT');
		expect(posted[0].payload.url).toMatch(/^wss?:\/\/.+\/ws$/);
		expect(takeEarlyConnection()).not.toBeNull();
		expect(takeEarlyConnection()).toBeNull(); // handed over once
	});

	it('does nothing for a signed-out visitor', async () => {
		const { startEarlyConnect, takeEarlyConnection } = await load();
		startEarlyConnect();
		expect(FakeSharedWorker.instances).toHaveLength(0);
		expect(takeEarlyConnection()).toBeNull();
	});

	it('does nothing when the stored state is unreadable', async () => {
		localStorage.setItem('auth', '{not json');
		const { startEarlyConnect } = await load();
		startEarlyConnect();
		expect(FakeSharedWorker.instances).toHaveLength(0);
	});

	it('holds what the worker sends until the app takes over, in order', async () => {
		localStorage.setItem('auth', JSON.stringify({ state: { user: { id: 'u1' } }, version: 0 }));
		const { startEarlyConnect, takeEarlyConnection } = await load();
		startEarlyConnect();
		const sw = FakeSharedWorker.instances[0];

		sw.port.onmessage?.({ data: { type: 'WS_OPEN' } } as MessageEvent);
		sw.port.onmessage?.({ data: { type: 'WS_MESSAGE', payload: { type: 'hello' } } } as MessageEvent);

		expect(takeEarlyConnection()?.held).toEqual([
			{ type: 'WS_OPEN' },
			{ type: 'WS_MESSAGE', payload: { type: 'hello' } },
		]);
	});

	it('remembers that the worker script failed to load', async () => {
		localStorage.setItem('auth', JSON.stringify({ state: { user: { id: 'u1' } }, version: 0 }));
		const { startEarlyConnect, takeEarlyConnection } = await load();
		startEarlyConnect();
		FakeSharedWorker.instances[0].onerror?.();
		expect(takeEarlyConnection()?.failed).toBe(true);
	});
});
