import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';

import en from '@/i18n/locales/en.json';
import ru from '@/i18n/locales/ru.json';
import tr from '@/i18n/locales/tr.json';
import ar from '@/i18n/locales/ar.json';
import fa from '@/i18n/locales/fa.json';
import { TileLabel } from './UserProfileModal';

type Profile = Record<string, string>;
const locales: Record<string, Profile> = {
	en: en.profile as Profile,
	ru: ru.profile as Profile,
	tr: tr.profile as Profile,
	ar: ar.profile as Profile,
	fa: fa.profile as Profile,
};

/** The five action tiles share one row, so each label has about 9 characters of room at 11px. */
const TILE_KEYS = ['message', 'call_short', 'mute_short', 'unmute_short', 'search_short', 'more'];
const MAX_CHARS = 11;

describe('profile action tile labels', () => {
	it.each(Object.entries(locales))('%s labels are short enough for one line', (_lang, profile) => {
		for (const key of TILE_KEYS) {
			expect(profile[key], key).toBeTruthy();
			expect([...profile[key]].length, `${key}: ${profile[key]}`).toBeLessThanOrEqual(MAX_CHARS);
		}
	});

	it('truncates instead of wrapping and keeps the full text as a tooltip', () => {
		render(<TileLabel>{'A very long translated label that cannot fit'}</TileLabel>);
		const label = screen.getByTestId('profile-tile-label');
		expect(label.className).toContain('truncate');
		expect(label.className).not.toContain('break-words');
		expect(label).toHaveAttribute('title', 'A very long translated label that cannot fit');
	});
});
