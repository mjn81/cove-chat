import { useEffect, useMemo } from 'react';

import { blurDraft, draftSent, flushAllDrafts, flushDraft, mountComposer, setDraftReply, touchDraft } from '../draft-sync';

/**
 * Connects one chat's composer to draft syncing. Returns `typed` (call it after every edit the user makes: it starts
 * the quiet period before the draft is sent), `sent` (call it once a message was sent from the text and the box
 * emptied: the server removes the draft with the message) and `flush` (send a pending change now, e.g. the box was
 * emptied without sending, as when a message is scheduled). The pending draft is sent at once when the composer loses focus, the chat changes,
 * or the page is hidden.
 */
export function useDraftSync(channelId: string, replyToId: string | undefined) {
	useEffect(() => mountComposer(channelId), [channelId]);

	useEffect(() => {
		setDraftReply(channelId, replyToId);
	}, [channelId, replyToId]);

	useEffect(() => {
		const onFocusOut = (e: FocusEvent) => {
			if (e.target instanceof Element && e.target.closest('[data-chat-input]')) void blurDraft(channelId);
		};
		const onHidden = () => {
			if (document.visibilityState === 'hidden') void flushAllDrafts();
		};
		const onPageHide = () => void flushAllDrafts();
		document.addEventListener('focusout', onFocusOut);
		document.addEventListener('visibilitychange', onHidden);
		window.addEventListener('pagehide', onPageHide);
		return () => {
			document.removeEventListener('focusout', onFocusOut);
			document.removeEventListener('visibilitychange', onHidden);
			window.removeEventListener('pagehide', onPageHide);
		};
	}, [channelId]);

	return useMemo(
		() => ({
			typed: () => touchDraft(channelId),
			sent: () => void draftSent(channelId),
			flush: () => void flushDraft(channelId),
		}),
		[channelId],
	);
}
