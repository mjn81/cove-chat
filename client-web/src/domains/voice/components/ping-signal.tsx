import * as React from 'react';
import { IconSignal, IconSignalHigh, IconSignalLow, IconSignalMedium } from '@cove-suite/icons';

import { cn } from '@/lib/utils';
import { pingLevel } from '../utils/ping';

export interface PingSignalProps {
	/** Round-trip time in ms, or `null` while measuring. */
	ping: number | null;
	size?: number;
	className?: string;
}

/** Signal-strength icon coloured by connection quality (pulses while measuring). */
export const PingSignal: React.FC<PingSignalProps> = ({ ping, size = 15, className }) => {
	const base = cn('shrink-0', className);
	switch (pingLevel(ping)) {
		case 'measuring':
			return <IconSignal size={size} className={cn('animate-pulse text-success', base)} />;
		case 'good':
			return <IconSignalHigh size={size} className={cn('text-success', base)} />;
		case 'average':
			return <IconSignalMedium size={size} className={cn('text-warning', base)} />;
		default:
			return <IconSignalLow size={size} className={cn('text-destructive', base)} />;
	}
};
