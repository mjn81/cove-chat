import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const api = vi.hoisted(() => ({
	apiPutDraft: vi.fn(),
	apiDeleteDraft: vi.fn(),
	apiListDrafts: vi.fn(),
}));
vi.mock('@/api/client', () => api);
vi.mock('@/ws', () => ({
	getChannelKey: () => new Uint8Array(32),
	bytesToBase64: (b: Uint8Array) => btoa(String.fromCharCode(...b)),
	encryptBody: async (_c: string, text: string) => ({ ciphertext: new TextEncoder().encode(text), nonce: new Uint8Array(12) }),
	decryptText: async (_c: string, ct: string) => atob(ct),
}));

import { useComposerDrafts } from '@/domains/messages/store/composer-drafts.store';
import { DRAFT_SYNC_DELAY_MS } from './utils/drafts';
import { applyRemoteDelete, applyRemotePut, blurDraft, draftSent, handleDraftUpdate, loadDrafts, mountComposer, resetDrafts, touchDraft } from './draft-sync';

const item = (channel: string, text: string, at: number) => ({
	channel_id: channel,
	ciphertext: btoa(text),
	nonce: btoa('123456789012'),
	updated_at: new Date(at).toISOString(),
});
const text = (channel: string) => useComposerDrafts.getState().drafts[channel]?.text;

/** Types in the composer the way the component does: store first, then the sync. */
function type(channel: string, value: string) {
	useComposerDrafts.getState().setText(channel, value);
	touchDraft(channel);
}

function focusComposer() {
	const el = document.createElement('div');
	el.setAttribute('data-chat-input', '');
	el.tabIndex = 0;
	document.body.appendChild(el);
	el.focus();
	return el;
}

describe('draft sync', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		resetDrafts();
		api.apiPutDraft.mockReset().mockImplementation(async (_c, body) => ({ applied: true, item: { ...body, channel_id: _c } }));
		api.apiDeleteDraft.mockReset().mockResolvedValue(undefined);
		api.apiListDrafts.mockReset().mockResolvedValue([]);
	});
	afterEach(() => {
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	it('keeps the local draft at once and saves it once, encrypted, after typing pauses', async () => {
		type('a', 'h');
		type('a', 'he');
		type('a', 'hey');
		expect(text('a')).toBe('hey'); // no lag: local first
		expect(api.apiPutDraft).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS);
		expect(api.apiPutDraft).toHaveBeenCalledTimes(1);
		const [channel, body] = api.apiPutDraft.mock.calls[0];
		expect(channel).toBe('a');
		expect(atob(body.ciphertext)).toBe('hey');
		expect(body.nonce).toBeTruthy();
	});

	it('deletes the server draft when the box is emptied', async () => {
		type('a', 'x');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS);
		type('a', '');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS);
		expect(api.apiDeleteDraft).toHaveBeenCalledWith('a');
	});

	it('saves on blur / chat switch without waiting', async () => {
		const unmount = mountComposer('a');
		type('a', 'half typed');
		unmount(); // the chat changed
		await vi.advanceTimersByTimeAsync(0);
		expect(api.apiPutDraft).toHaveBeenCalledTimes(1);
	});

	it('takes a newer draft from another device when the composer is not focused', async () => {
		mountComposer('a');
		await applyRemotePut(item('a', 'from the phone', Date.now() + 1000));
		expect(text('a')).toBe('from the phone');
	});

	it('does not send a draft it just took back to the server', async () => {
		await applyRemotePut(item('a', 'from the phone', Date.now() + 1000));
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS * 2);
		expect(api.apiPutDraft).not.toHaveBeenCalled();
	});

	it('never overwrites text the user is typing: focused composer', async () => {
		mountComposer('a');
		focusComposer();
		useComposerDrafts.getState().setText('a', 'typing now');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS * 2); // synced: only focus protects it
		await applyRemotePut(item('a', 'from the phone', Date.now() + 60_000));
		expect(text('a')).toBe('typing now');
		applyRemoteDelete('a');
		expect(text('a')).toBe('typing now');
	});

	it('holds back a draft that arrived while typing and takes it once the composer loses focus', async () => {
		mountComposer('a');
		const el = focusComposer();
		useComposerDrafts.getState().setText('a', 'typing now');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS * 2); // saved
		await applyRemotePut(item('a', 'from the phone', Date.now() + 60_000));
		expect(text('a')).toBe('typing now');
		el.blur();
		await blurDraft('a');
		await vi.advanceTimersByTimeAsync(0);
		expect(text('a')).toBe('from the phone');
	});

	it('does not take a held-back draft when the user typed more meanwhile', async () => {
		mountComposer('a');
		const el = focusComposer();
		useComposerDrafts.getState().setText('a', 'one');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS * 2);
		await applyRemotePut(item('a', 'from the phone', Date.now() + 500));
		await vi.advanceTimersByTimeAsync(1000);
		type('a', 'one two'); // typed after the remote draft was written
		el.blur();
		await blurDraft('a');
		await vi.advanceTimersByTimeAsync(10);
		expect(text('a')).toBe('one two');
	});

	it('applies a deletion that arrived while typing once focus is gone, unless something was typed since', async () => {
		mountComposer('a');
		const el = focusComposer();
		useComposerDrafts.getState().setText('a', 'stale');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS * 2);
		vi.setSystemTime(Date.now() + 1000);
		applyRemoteDelete('a');
		expect(text('a')).toBe('stale');
		el.blur();
		await blurDraft('a');
		await vi.advanceTimersByTimeAsync(10);
		expect(text('a')).toBeUndefined();
	});

	it('never overwrites text with a change still waiting to be sent', async () => {
		type('a', 'typed a moment ago'); // composer not focused (another tab), but unsynced
		await applyRemotePut(item('a', 'from the phone', Date.now() + 60_000));
		expect(text('a')).toBe('typed a moment ago');
		handleDraftUpdate({ action: 'delete', channel_id: 'a' });
		expect(text('a')).toBe('typed a moment ago');
	});

	it('ignores an older remote draft', async () => {
		useComposerDrafts.getState().applyRemote('a', 'newer here', Date.now());
		await applyRemotePut(item('a', 'old', Date.now() - 60_000));
		expect(text('a')).toBe('newer here');
	});

	it('follows another device’s deletion (it sent the message)', async () => {
		await applyRemotePut(item('a', 'draft', Date.now() + 1000));
		expect(text('a')).toBe('draft');
		handleDraftUpdate({ action: 'delete', channel_id: 'a' });
		expect(text('a')).toBeUndefined();
	});

	it('loads the drafts when the socket connects, and drops one that was deleted elsewhere meanwhile', async () => {
		api.apiListDrafts.mockResolvedValue([item('a', 'one', Date.now() + 1000), item('b', 'two', Date.now() + 1000)]);
		await loadDrafts();
		expect(text('a')).toBe('one');
		expect(text('b')).toBe('two');
		api.apiListDrafts.mockResolvedValue([item('a', 'one', Date.now() + 1000)]);
		await loadDrafts();
		expect(text('b')).toBeUndefined();
		expect(text('a')).toBe('one');
	});

	it('a failed load keeps what is there', async () => {
		useComposerDrafts.getState().applyRemote('a', 'kept', Date.now());
		api.apiListDrafts.mockRejectedValue(new Error('offline'));
		await loadDrafts();
		expect(text('a')).toBe('kept');
	});

	it('sending needs no request when nothing is waiting: the server removes the draft with the message', async () => {
		type('a', 'hello');
		await vi.advanceTimersByTimeAsync(DRAFT_SYNC_DELAY_MS); // saved
		api.apiDeleteDraft.mockClear();
		useComposerDrafts.getState().setText('a', '');
		await draftSent('a');
		expect(api.apiDeleteDraft).not.toHaveBeenCalled();
	});

	it('sending right after typing cancels the save and deletes behind any request on its way', async () => {
		type('a', 'hello');
		useComposerDrafts.getState().setText('a', ''); // the box emptied by the send
		await draftSent('a');
		expect(api.apiPutDraft).not.toHaveBeenCalled();
		expect(api.apiDeleteDraft).toHaveBeenCalledWith('a');
	});

	it('logout forgets every draft', () => {
		type('a', 'secret');
		resetDrafts();
		expect(text('a')).toBeUndefined();
	});
});
