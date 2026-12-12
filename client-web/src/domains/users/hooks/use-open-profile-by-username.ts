import { useCallback, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';

import { apiFederationLookup } from '@/domains/federation/api/federation.api';
import { formatFederatedAddress } from '@/domains/federation/utils/federation';
import { apiLookupUser, lookupKeys } from '../api/lookup.api';
import { parseMention } from '../utils/mention-address';

/** What the profile modal should show: an account by id, or the "not found" state. */
export interface ProfileTarget {
	userId: string | null;
	notFound: boolean;
}

const STALE_MS = 60_000;

/**
 * Opens a profile from a typed username, for every place a name is shown (mentions, names, bot tags). Pass the
 * result to `UserProfileModal` (`userId`, `notFound`, `close`).
 *
 * `open(name, knownId)` uses `knownId` when the caller already has the account (a chat member); otherwise it looks the
 * name up on the server (cached for a minute) or, for `name@server` and `name~server`, on the other server.
 * `@everyone` and `@here` never look anything up. A name nobody can see opens the "not found" state.
 */
export function useOpenProfileByUsername(ownDomain?: string) {
	const qc = useQueryClient();
	const [target, setTarget] = useState<ProfileTarget | null>(null);

	const openId = useCallback((userId: string) => setTarget({ userId, notFound: false }), []);
	const close = useCallback(() => setTarget(null), []);

	const open = useCallback(
		async (mention: string, knownId?: string | null) => {
			if (knownId) {
				openId(knownId);
				return;
			}
			const parsed = parseMention(mention, ownDomain);
			if (!parsed) return;
			try {
				const user =
					parsed.kind === 'local'
						? await qc.fetchQuery({ queryKey: lookupKeys.username(parsed.name), queryFn: () => apiLookupUser(parsed.name), staleTime: STALE_MS })
						: await qc.fetchQuery({
								queryKey: lookupKeys.username(`${parsed.name}@${parsed.domain}`),
								queryFn: () => apiFederationLookup(formatFederatedAddress(parsed.name, parsed.domain)),
								staleTime: STALE_MS,
							});
				openId(user.id);
			} catch {
				// Unknown, blocked, deleted and unlisted all answer alike; a server that cannot be reached reads the same.
				setTarget({ userId: null, notFound: true });
			}
		},
		[qc, ownDomain, openId],
	);

	return { target, open, openId, close };
}
