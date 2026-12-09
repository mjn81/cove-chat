import { describe, expect, it } from 'vitest';
import { postAuthTarget } from './post-auth-target';

describe('postAuthTarget', () => {
	it('returns to an invite link opened while signed out', () => {
		expect(postAuthTarget({ from: { pathname: '/join/abc123' } })).toBe('/join/abc123');
	});
	it('goes to the app root for anything else', () => {
		expect(postAuthTarget(null)).toBe('/');
		expect(postAuthTarget(undefined)).toBe('/');
		expect(postAuthTarget({ from: { pathname: '/' } })).toBe('/');
		expect(postAuthTarget({ from: { pathname: '/join/' } })).toBe('/');
		expect(postAuthTarget({ from: { pathname: '/join/a/b' } })).toBe('/');
		expect(postAuthTarget({ from: { pathname: '//evil.example/join/x' } })).toBe('/');
	});
});
