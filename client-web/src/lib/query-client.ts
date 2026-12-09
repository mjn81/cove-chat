import { QueryClient } from '@tanstack/react-query';

/**
 * The app's one query cache. It lives in its own module so sign-out can empty it: without that, the next person to sign
 * in on this device (or the same person on another server) would briefly see what the previous session had loaded.
 */
export const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			refetchOnWindowFocus: false,
			retry: 1,
			staleTime: 5000,
		},
	},
});
