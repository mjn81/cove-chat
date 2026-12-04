import { describe, expect, it } from 'vitest';

import { deliveryReasonKey, federationSendErrorKey, formatFederatedAddress, parseFederatedAddress } from './federation';

describe('parseFederatedAddress', () => {
	it('reads name and server', () => {
		expect(parseFederatedAddress('bob@chat.Example.org')).toEqual({ name: 'bob', domain: 'chat.example.org' });
		expect(parseFederatedAddress(' @Jane Doe@b.fed.test ')).toEqual({ name: 'Jane Doe', domain: 'b.fed.test' });
		expect(parseFederatedAddress('@bob@b.fed.test')).toEqual({ name: 'bob', domain: 'b.fed.test' });
		// ":" is an ordinary character in a name.
		expect(parseFederatedAddress('tr:old@b.fed.test')).toEqual({ name: 'tr:old', domain: 'b.fed.test' });
		expect(formatFederatedAddress('bob', 'chat.example.org')).toBe('bob@chat.example.org');
	});

	it.each([
		'bob',
		'bob@',
		'@example.org',
		'bob@localhost',
		'bob@10.0.0.1',
		'bob@example.org:443',
		'a@b@example.org',
		'note@ see you',
		'bob:example.org',
	])('treats %s as an ordinary search', (text) => {
		expect(parseFederatedAddress(text)).toBeNull();
	});
});

describe('delivery and send errors', () => {
	it('names known reasons and falls back for others', () => {
		expect(deliveryReasonKey('refused')).toBe('federation.delivery.reasons.refused');
		expect(deliveryReasonKey('something_new')).toBe('federation.delivery.reasons.other');
		expect(deliveryReasonKey(undefined)).toBe('federation.delivery.reasons.other');
	});

	it('only claims federation send errors', () => {
		expect(federationSendErrorKey('federation_peer_removed')).toBe('federation.errors.federation_peer_removed');
		expect(federationSendErrorKey('invite_invalid')).toBeNull();
		expect(federationSendErrorKey(undefined)).toBeNull();
	});
});
