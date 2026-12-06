import { useEffect, useState } from 'react';

import type { Channel } from '@/types/api';
import { useSlowModeStore } from '../store/slow-mode.store';
import { deadlineAfterLoad, secondsLeft, slowModeApplies, slowModeOn } from '../utils/slow-mode';

export interface SlowModeState {
	/** Slow mode is on in the chat. */
	on: boolean;
	/** It holds this user back (a plain member). */
	applies: boolean;
	interval: number;
	/** Seconds until they may send again; 0 when they can. */
	remaining: number;
	waiting: boolean;
}

/** The slow mode state of a chat for the composer: the hint, and a countdown that ticks while the user must wait. */
export function useSlowMode(channel: Channel): SlowModeState {
	const deadline = useSlowModeStore((s) => s.deadlines[channel.id]);
	const [now, setNow] = useState(() => performance.now());
	const applies = slowModeApplies(channel);

	// A (re)loaded channel brings how long the server still makes this member wait.
	const retryMs = channel.slow_mode_retry_ms;
	useEffect(() => {
		if (!applies || !retryMs) return;
		const current = useSlowModeStore.getState().deadlines[channel.id];
		const next = deadlineAfterLoad(current, performance.now(), retryMs);
		if (next !== undefined && next !== current) useSlowModeStore.getState().set(channel.id, next);
	}, [applies, retryMs, channel.id]);

	const remainingNow = applies ? secondsLeft(deadline, now) : 0;
	useEffect(() => {
		if (!applies || !deadline || deadline <= performance.now()) return;
		const tick = () => {
			const t = performance.now();
			setNow(t);
			if (t >= deadline) clearInterval(timer);
		};
		const timer = setInterval(tick, 250);
		const first = setTimeout(tick, 0);
		return () => {
			clearInterval(timer);
			clearTimeout(first);
		};
	}, [applies, deadline]);

	return {
		on: slowModeOn(channel),
		applies,
		interval: channel.slow_mode_seconds ?? 0,
		remaining: remainingNow,
		waiting: remainingNow > 0,
	};
}
