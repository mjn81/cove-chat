import { apiClient, request } from '@/api/client';
import type { User } from '@/types/api';

/**
 * Looks up someone on another server by `name@server`. This server asks theirs, if its federation policy allows it.
 * Errors carry an already translated message.
 */
export const apiFederationLookup = (address: string) =>
	request<User>(apiClient.get('/api/federation/lookup', { params: { address } }));
