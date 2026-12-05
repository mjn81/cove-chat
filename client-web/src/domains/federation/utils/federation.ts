/** Federation: people and direct messages on other Cove servers, addressed as `name@server`. */

/** A parsed `name@server` address. */
export interface FederatedAddress {
	name: string;
	domain: string;
}

// The server decides what is valid; this only tells an address apart from an ordinary search. The last "@" separates,
// and a leading one (as in "@name@server") is tolerated.
const ADDRESS = /^@?([^@\s][^@]{0,63})@((?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9])$/i;

/**
 * Reads a search query as an address of someone on another server.
 *
 * @returns the name and the lower-cased domain, or null when the text is not an address.
 */
export function parseFederatedAddress(text: string): FederatedAddress | null {
	const match = ADDRESS.exec(text.trim());
	if (!match) return null;
	const name = match[1].trim();
	return name ? { name, domain: match[2].toLowerCase() } : null;
}

/** `name@server`, the way a person on another server is written. */
export function formatFederatedAddress(name: string, domain: string): string {
	return `${name}@${domain}`;
}

/**
 * The other servers a conversation crosses to: the peers of a channel kept here, or the server that keeps a direct
 * message's other side or a mirrored channel. Empty for a conversation that stays on this server.
 */
export function otherServers(channel: { federated_domain?: string; federated_domains?: string[] }): string[] {
	if (channel.federated_domains?.length) return channel.federated_domains;
	return channel.federated_domain ? [channel.federated_domain] : [];
}

const DELIVERY_REASONS = [
	'queue_full',
	'expired',
	'refused',
	'peer_removed',
	'not_allowed',
	'file_too_large',
	'file_invalid',
	'unknown_recipient',
	'unsupported_username',
] as const;

/** The translation key explaining why a message could not be delivered to the other server. */
export function deliveryReasonKey(reason: string | undefined): string {
	const known = (DELIVERY_REASONS as readonly string[]).includes(reason ?? '');
	return `federation.delivery.reasons.${known ? reason : 'other'}`;
}

const SEND_ERRORS = ['federation_disabled', 'federation_not_allowed', 'federation_peer_removed', 'federation_unsupported_type'];

/**
 * The translation key for a `message_error` code about another server, or null when the code is about something else.
 */
export function federationSendErrorKey(code: string | undefined): string | null {
	return code && SEND_ERRORS.includes(code) ? `federation.errors.${code}` : null;
}
