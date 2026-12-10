import { useMemo } from 'react';

import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { resolveVideoLimits, type VideoLimits } from '../utils/video-recording';

/**
 * The video length and size limits of the server the user is signed in to (set by the admin, see
 * `server.max_video_duration_sec`). Until the server answers, and for servers that do not report them, the
 * built-in defaults (60 s, 50 MB) apply.
 */
export function useVideoLimits(): VideoLimits {
	const { data } = useGetServerInfo();
	const seconds = data?.max_video_duration_sec;
	const mb = data?.max_video_size_mb;
	return useMemo(() => resolveVideoLimits({ max_video_duration_sec: seconds, max_video_size_mb: mb }), [seconds, mb]);
}
