import { apiClient, request } from '@/api/client';
import type { User } from '@/types/api';

/** Query keys of the username lookup; the name is lower-cased because usernames are case-insensitive. */
export const lookupKeys = {
	username: (name: string) => ['users', 'lookup', name.toLowerCase()] as const,
};

/**
 * Finds an account on this server by its exact username (`@` optional). Rejects with a 404 `APIError` for a name that
 * does not exist and for accounts the caller may not see (blocked, deleted, unlisted bots): all look the same.
 */
export const apiLookupUser = (username: string) =>
	request<User>(apiClient.get('/api/users/lookup', { params: { username } }));
