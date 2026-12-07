import { useEffect, useState } from 'react';

import { createSpeedTracker, etaSeconds, loadedBytes } from '../utils/upload-format';

/** What the upload card shows under the picture. */
export interface UploadStats {
	loaded: number;
	/** Bytes per second, 0 until it can be measured. */
	speed: number;
	/** Seconds left, or null until the speed is known. */
	eta: number | null;
}

/**
 * Turns the upload's progress percentage into bytes sent, speed and time left. Each new percentage is one sample.
 *
 * @param progress - 0 to 100.
 * @param total - File size in bytes.
 * @param active - False while not uploading; the tracker restarts for the next upload.
 */
export function useUploadStats(progress: number, total: number, active: boolean): UploadStats {
	const [tracker] = useState(createSpeedTracker);
	const [speed, setSpeed] = useState(0);
	const loaded = loadedBytes(progress, total);

	useEffect(() => {
		if (!active) {
			tracker.reset();
			// eslint-disable-next-line react-hooks/set-state-in-effect -- a new sample is an external measurement
			setSpeed(0);
			return;
		}
		setSpeed(tracker.push(loadedBytes(progress, total), performance.now()));
	}, [tracker, active, progress, total]);

	return { loaded, speed: active ? speed : 0, eta: active ? etaSeconds(total, loaded, speed) : null };
}
