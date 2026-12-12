import { parseFederatedAddress } from '@/domains/federation/utils/federation';

/** A typed `@name`, `@name@server` or `@name~server`, split into what to look up. */
export type MentionTarget = { kind: 'local'; name: string } | { kind: 'remote'; name: string; domain: string };

/**
 * Reads a mention (with or without the leading `@`). `everyone` and `here` are group mentions, never accounts: null.
 * `name~server` is the way an account of this server is shown next to its domain; it is a name on another server
 * only when the domain is not this one.
 */
export function parseMention(value: string, ownDomain?: string): MentionTarget | null {
	const text = value.trim().replace(/^@/, '');
	if (!text) return null;
	const lower = text.toLowerCase();
	if (lower === 'everyone' || lower === 'here') return null;
	const tilde = /^([^~@\s]+)~([^~@\s]+)$/.exec(text);
	if (tilde) {
		const domain = tilde[2].toLowerCase();
		return !ownDomain || domain !== ownDomain.toLowerCase() ? { kind: 'remote', name: tilde[1], domain } : { kind: 'local', name: tilde[1] };
	}
	const remote = parseFederatedAddress(text);
	if (remote) return { kind: 'remote', ...remote };
	return { kind: 'local', name: text };
}
