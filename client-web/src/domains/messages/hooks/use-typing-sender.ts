import { useEffect, useState } from 'react';
import { wsSendTyping, wsSendTypingStop } from '@/ws';
import { createTypingThrottle, isTypingDraft, type TypingThrottle } from '@/lib/typing';
import { isPageHidden, subscribePageVisibility } from '@/lib/page-activity';

/**
 * Announces typing while the composer text changes: `typing` at most every 3 s, `typing_stop` once the box is
 * cleared (also by sending), the chat is left, the app is hidden, or the setting is turned off. Nothing is sent while
 * the app is hidden or when `enabled` is false.
 */
export function useTypingSender(channelId: string, text: string, enabled: boolean) {
	const [throttle] = useState<TypingThrottle>(() => createTypingThrottle());

	useEffect(() => {
		const th = throttle;
		if (!enabled || !isTypingDraft(text)) {
			if (th.stop(channelId)) wsSendTypingStop(channelId);
			return;
		}
		if (isPageHidden()) return;
		if (th.shouldSend(channelId)) wsSendTyping(channelId);
	}, [throttle, channelId, text, enabled]);

	// Leaving the chat, or hiding the app, ends the announcement.
	useEffect(() => {
		const th = throttle;
		const stop = () => {
			if (th.stop(channelId)) wsSendTypingStop(channelId);
		};
		const unsub = subscribePageVisibility((visible) => {
			if (!visible) stop();
		});
		return () => {
			unsub();
			stop();
		};
	}, [throttle, channelId]);
}
