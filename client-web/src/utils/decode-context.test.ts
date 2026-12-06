import { afterEach, describe, expect, it, vi } from 'vitest';

import { closeDecodeContext, createDecodeContext } from './audio';

afterEach(() => {
	vi.unstubAllGlobals();
});

describe('createDecodeContext', () => {
	it('uses an OfflineAudioContext so no output device is opened', () => {
		const realtime = vi.fn();
		const offline = vi.fn(function (this: object) {
			Object.assign(this, { state: 'suspended' });
		});
		vi.stubGlobal('AudioContext', realtime);
		vi.stubGlobal('OfflineAudioContext', offline);
		const ctx = createDecodeContext();
		expect(offline).toHaveBeenCalledOnce();
		expect(realtime).not.toHaveBeenCalled();
		// Offline contexts have no close(); releasing one must be a no-op.
		expect(() => closeDecodeContext(ctx)).not.toThrow();
	});

	it('closes a realtime fallback context', () => {
		const close = vi.fn(() => Promise.resolve());
		vi.stubGlobal('OfflineAudioContext', undefined);
		vi.stubGlobal(
			'AudioContext',
			vi.fn(function (this: object) {
				Object.assign(this, { state: 'running', close });
			}),
		);
		const ctx = createDecodeContext();
		closeDecodeContext(ctx);
		expect(close).toHaveBeenCalledOnce();
	});
});
