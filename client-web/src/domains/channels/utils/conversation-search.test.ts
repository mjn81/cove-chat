import { describe, expect, it } from 'vitest';

import type { Channel, ExploreChannel, User } from '@/types/api';
import { buildSearchItems, type SearchItem } from './conversation-search';

const ch = (over: Partial<Channel>): Channel =>
	({ id: 'x', name: 'x', members: ['a', 'b', 'c'], ...over }) as Channel;
const ex = (id: string, name: string): ExploreChannel =>
	({ id, name, invite_link: id, member_count: 1, created_at: '' }) as ExploreChannel;

const dm = ch({ id: 'dm', name: '', members: ['me', 'sara'] });
const design = ch({ id: 'g1', name: 'design', description: 'UI and branding' });
const random = ch({ id: 'g2', name: 'random' });
const names: Record<string, string> = { dm: 'Sara', g1: 'design', g2: 'random' };
const displayName = (c: Channel) => names[c.id];
const channels = [dm, design, random];
const explore = [ex('g1', 'design'), ex('p1', 'public-news')];

const user = (id: string, username: string): User => ({ id, username }) as User;
const people = [user('sara', 'sara'), user('omar', 'omar'), user('me', 'me')];

const run = (filter: Parameters<typeof buildSearchItems>[0]['filter'], query = '', users: User[] = []) =>
	buildSearchItems({ channels, exploreChannels: explore, users, currentUserId: 'me', filter, query, displayName });

const idOf = (i: SearchItem) => (i.type === 'user' ? i.user.id : i.type === 'address' ? i.address.domain : i.channel.id);

describe('buildSearchItems', () => {
	it('lists DMs first, then channels, with no public results until the user types', () => {
		const { items } = run('all');
		expect(items.map((i) => `${i.type}:${idOf(i)}`)).toEqual(['channel:dm', 'channel:g1', 'channel:g2']);
	});

	it('offers people who have no DM yet, after the DMs, once a query is typed', () => {
		const { items, people: found } = run('all', 'a', people);
		expect(found.map((u) => u.id)).toEqual(['omar']);
		// "Sara" (a DM) first, then the new person, then the joined channels.
		expect(items.map((i) => `${i.type}:${idOf(i)}`).slice(0, 3)).toEqual(['channel:dm', 'user:omar', 'channel:g1']);
	});

	it('never lists people someone already has a DM with, or yourself', () => {
		// The server already filtered by the query, so only the DM peer ("sara") and self are dropped here.
		expect(run('all', 's', people).people.map((u) => u.id)).toEqual(['omar']);
	});

	it('shows people on the DMs tab but not on channels or explore', () => {
		expect(run('dms', 'o', people).people.map((u) => u.id)).toEqual(['omar']);
		expect(run('channels', 'o', people).people).toEqual([]);
		expect(run('explore', 'o', people).people).toEqual([]);
	});

	it('shows no people before anything is typed', () => {
		expect(run('all', '', people).people).toEqual([]);
	});

	it('adds public channels (minus joined ones) once a query is typed', () => {
		const { items, publicChannels } = run('all', 'p');
		expect(publicChannels.map((c) => c.id)).toEqual(['p1']);
		expect(items.at(-1)).toMatchObject({ type: 'explore' });
	});

	it('matches the display name or the description, case-insensitively', () => {
		expect(run('all', 'SARA').dms.map((c) => c.id)).toEqual(['dm']);
		expect(run('all', 'branding').groupChannels.map((c) => c.id)).toEqual(['g1']);
	});

	it('respects the tab filters', () => {
		expect(run('dms').items.map(idOf)).toEqual(['dm']);
		expect(run('channels').items.map(idOf)).toEqual(['g1', 'g2']);
		expect(run('dms').publicChannels).toEqual([]);
	});

	it('shows only public channels on the explore tab', () => {
		const { items } = run('explore');
		expect(items.every((i) => i.type === 'explore')).toBe(true);
		expect(items.map(idOf)).toEqual(['p1']);
	});

	it('leaves the bots tab to its own list (no selectable rows)', () => {
		expect(run('bots').items).toEqual([]);
	});
});

describe('buildSearchItems with federation', () => {
	const args = {
		channels: [],
		exploreChannels: [],
		users: [],
		currentUserId: 'me',
		filter: 'all' as const,
		query: 'bob@chat.example.org',
		displayName: () => '',
	};

	it('offers an address on another server only when the server federates', () => {
		expect(buildSearchItems(args).items).toEqual([]);
		const found = buildSearchItems({ ...args, federation: true });
		expect(found.address).toEqual({ name: 'bob', domain: 'chat.example.org' });
		expect(found.items).toEqual([{ type: 'address', address: found.address }]);
		expect(buildSearchItems({ ...args, federation: true, filter: 'channels' }).items).toEqual([]);
	});
});
