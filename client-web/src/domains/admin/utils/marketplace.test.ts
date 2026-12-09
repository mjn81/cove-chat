import { describe, expect, it } from 'vitest';

import type { MarketplaceField, MarketplaceItem } from '../types/marketplace.types';
import {
	buildConfig,
	catalogLang,
	configErrorDetails,
	fieldLabel,
	filterItems,
	initialDraft,
	localizedText,
	missingRequired,
	optionLabel,
} from './marketplace';

const item = (over: Partial<MarketplaceItem>): MarketplaceItem => ({
	id: 'dev.covechat.dice',
	name: 'Dice',
	username: 'dice',
	short: 'Roll dice',
	long: 'Long',
	author: 'Cove',
	version: '1.0.0',
	category: 'fun',
	avatar_url: '',
	kind: 'commands',
	compatible: true,
	config: [],
	commands: [],
	installs: [],
	...over,
});

const fields: MarketplaceField[] = [
	{ key: 'message', type: 'text', label: 'Message', default: 'Hi' },
	{ key: 'time', type: 'string', label: 'Time', default: '09:30', required: true },
	{ key: 'max', type: 'number', label: 'Max', default: 3 },
	{ key: 'on', type: 'bool', label: 'On', default: true },
	{ key: 'days', type: 'select', label: 'Days', options: [{ value: 'mon', label: 'Monday' }] },
];

describe('marketplace utils', () => {
	it('maps a UI language to the catalog language', () => {
		expect(catalogLang('fa-IR')).toBe('fa');
		expect(catalogLang('EN')).toBe('en');
		expect(catalogLang(undefined)).toBe('en');
	});

	it('uses a translation per part and falls back to English', () => {
		const it1 = item({ translations: { fa: { name: 'تاس', short: 'تاس بریز' } } });
		expect(localizedText(it1, 'fa')).toEqual({ name: 'تاس', short: 'تاس بریز', long: 'Long' });
		expect(localizedText(it1, 'ru').name).toBe('Dice');
	});

	it('translates labels and option labels', () => {
		const tr = { config: { time: 'Zeit', 'days.mon': 'Montag' } };
		expect(fieldLabel(fields[1], tr)).toBe('Zeit');
		expect(fieldLabel(fields[0], tr)).toBe('Message');
		expect(optionLabel(fields[4], 'mon', tr)).toBe('Montag');
		expect(optionLabel(fields[4], 'mon')).toBe('Monday');
	});

	it('filters by search text and category', () => {
		const list = [item({}), item({ id: 'b', name: 'News', username: 'news', short: 'Headlines', category: 'news' })];
		expect(filterItems(list, '', 'all', 'en')).toHaveLength(2);
		expect(filterItems(list, 'head', 'all', 'en').map((i) => i.id)).toEqual(['b']);
		expect(filterItems(list, '', 'fun', 'en').map((i) => i.id)).toEqual(['dev.covechat.dice']);
		expect(filterItems(list, 'zzz', 'all', 'en')).toHaveLength(0);
	});

	it('starts the form from defaults or the saved config', () => {
		expect(initialDraft(fields)).toEqual({ message: 'Hi', time: '09:30', max: '3', on: true, days: '' });
		expect(initialDraft(fields, { time: '10:00', on: false })).toMatchObject({ time: '10:00', on: false, message: 'Hi' });
	});

	it('builds the request config', () => {
		const draft = { message: '', time: '10:15', max: '', on: false, days: 'mon' };
		expect(buildConfig(fields, draft, 'install')).toEqual({ time: '10:15', on: false, days: 'mon' });
		expect(buildConfig(fields, { ...draft, max: '5' }, 'configure')).toEqual({ message: '', time: '10:15', max: 5, on: false, days: 'mon' });
	});

	it('finds a missing required field', () => {
		expect(missingRequired(fields, { time: ' ' })?.key).toBe('time');
		expect(missingRequired(fields, { time: '09:00' })).toBeUndefined();
	});

	it('reads the details of a refused config', () => {
		expect(configErrorDetails({ data: { details: { key: 'time', reason: 'pattern' } } })).toEqual({ key: 'time', reason: 'pattern' });
		expect(configErrorDetails(new Error('x'))).toBeUndefined();
	});
});
