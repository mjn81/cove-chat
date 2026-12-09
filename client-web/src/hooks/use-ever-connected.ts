import { useState } from 'react';
import { useAppStore } from '@/store/store';

/**
 * True once the socket has been connected at least once, so a state that only makes sense after a drop (the
 * connection banner, the lighthouse panel) never flashes on the very first handshake (wsState starts as 'disconnected').
 */
export function useEverConnected(): boolean {
	const wsState = useAppStore((state) => state.wsState);
	const [everConnected, setEverConnected] = useState(false);
	// Latch during render (allowed for a component's own state) instead of syncing through an effect.
	if (wsState === 'connected' && !everConnected) setEverConnected(true);
	return everConnected;
}
