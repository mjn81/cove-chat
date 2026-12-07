import { createContext, useContext, useLayoutEffect, type ReactNode } from 'react';

/**
 * How a media component takes over its message bubble:
 * - `bleed`: the picture or video fills the bubble edge to edge (the bubble drops its padding and takes a fixed
 *   width) and the component overlays the time on it;
 * - `bare`: the component is its own shape (a round video message): the bubble draws nothing around it;
 * - `inline`: the component is the bubble's content (a voice note, a file) and places the time itself, so the bubble
 *   does not add its own time row.
 */
export type BubbleClaim = 'bleed' | 'inline' | 'bare';

/**
 * What a message bubble offers to the components drawn inside it. Absent in the flat Rows layout, where those
 * components keep their own framed look.
 *
 * Rule: inside a bubble a component must not draw its own border, card background or shadow; the bubble already is
 * the card. Components read this context to switch to their flat form (see bubble-chrome.test.tsx).
 */
export interface BubbleContextValue {
	/** The time (and ticks) of the message, for media to show inside themselves. */
	time: ReactNode;
	/** Media call this to take over the bubble; pass null to give it back. */
	claim: (claim: BubbleClaim | null) => void;
	/** Whether something sits above the media inside the bubble (a name or a reply quote). */
	hasHeader: boolean;
	/** True when the message is the user's own (own bubbles use the own-message colours). */
	own: boolean;
}

export const BubbleContext = createContext<BubbleContextValue | null>(null);

/** The surrounding bubble, or null in the Rows layout. */
export function useBubble(): BubbleContextValue | null {
	return useContext(BubbleContext);
}

/** Claims the bubble while mounted. */
export function useClaimBubble(bubble: BubbleContextValue | null, kind: BubbleClaim): void {
	const claim = bubble?.claim;
	useLayoutEffect(() => {
		if (!claim) return;
		claim(kind);
		return () => claim(null);
	}, [claim, kind]);
}

/** Class names that make a component draw nothing of its own inside a bubble. Used by the chrome test. */
export const BUBBLE_FORBIDDEN_CHROME = /(^|\s)(border|border-border[^\s]*|border-input|border-field|border-primary[^\s]*|shadow[^\s]*|ring|ring-[^\s]+|bg-secondary[^\s]*|bg-card[^\s]*|bg-popover[^\s]*|bg-muted[^\s]*|bg-background[^\s]*)(?=\s|$)/;
