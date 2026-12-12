import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';
import type { MarketplaceInstalled, MarketplaceItem, MarketplaceList } from '../types/marketplace.types';

const state: { list: MarketplaceList | undefined; installed: MarketplaceInstalled[] } = { list: undefined, installed: [] };
const install = vi.fn();
const uninstall = vi.fn();
const configure = vi.fn();
const refresh = vi.fn();

vi.mock('react-i18next', async (importOriginal) => ({
	...(await importOriginal<typeof import('react-i18next')>()),
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o?.version ? `${k}:${o.version}` : k),
		i18n: { language: 'en' },
	}),
}));
vi.mock('@/domains/bots/hooks/use-bots', () => ({ useSetBotListed: () => ({ isPending: false, mutateAsync: vi.fn() }) }));
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('../api/use-marketplace', () => ({
	useMarketplaceList: () => ({ isLoading: false, data: state.list }),
	useMarketplaceInstalled: () => ({ data: { items: state.installed } }),
	useRefreshMarketplace: () => ({ isPending: false, mutateAsync: refresh }),
	useMarketplaceInstall: () => ({ isPending: false, mutateAsync: install }),
	useMarketplaceConfigure: () => ({ isPending: false, mutateAsync: configure }),
	useMarketplaceUpdate: () => ({ isPending: false, mutateAsync: vi.fn() }),
	useMarketplaceUninstall: () => ({ isPending: false, mutateAsync: uninstall }),
}));

import { MarketplacePanel } from './marketplace-panel';

const entry = (over: Partial<MarketplaceItem>): MarketplaceItem => ({
	id: 'dev.covechat.dice',
	name: 'Dice',
	username: 'dice',
	short: 'Roll dice and flip coins',
	long: 'Long text about dice',
	author: 'Cove',
	version: '1.0.0',
	category: 'fun',
	avatar_url: '',
	kind: 'commands',
	compatible: true,
	config: [{ key: 'message', type: 'text', label: 'Message', default: 'Hello' }],
	commands: [{ name: 'roll', description: 'Roll a die' }],
	installs: [],
	...over,
});

const list = (over: Partial<MarketplaceList> = {}): MarketplaceList => ({
	enabled: true,
	source: 'remote',
	signed: false,
	server_version: '0.12.0',
	categories: ['fun', 'news'],
	items: [entry({}), entry({ id: 'dev.covechat.news', name: 'News', username: 'news', short: 'Headlines', category: 'news', config: [] })],
	...over,
});

describe('MarketplacePanel', () => {
	beforeEach(() => {
		state.list = list();
		state.installed = [];
		useAuthStore.setState({ user: { id: 'u1', username: 'owner', server_role: 'owner' } as AuthUser });
		install.mockReset().mockResolvedValue({});
		uninstall.mockReset().mockResolvedValue({});
		configure.mockReset().mockResolvedValue({});
		refresh.mockReset().mockResolvedValue({});
	});

	it('shows the catalog as cards with name, category and version', () => {
		render(<MarketplacePanel />);
		expect(screen.getByText('Dice')).toBeTruthy();
		expect(screen.getByText('Headlines')).toBeTruthy();
		expect(screen.getAllByText(/admin.marketplace.version:1.0.0/).length).toBeGreaterThan(0);
		expect(screen.queryByRole('status')).toBeNull();
	});

	it('filters by search text and category and says when nothing matches', () => {
		render(<MarketplacePanel />);
		fireEvent.change(screen.getByLabelText('admin.marketplace.search'), { target: { value: 'head' } });
		expect(screen.queryByText('Dice')).toBeNull();
		expect(screen.getByText('News')).toBeTruthy();
		fireEvent.change(screen.getByLabelText('admin.marketplace.search'), { target: { value: 'zzz' } });
		expect(screen.getByText('admin.marketplace.no_match_title')).toBeTruthy();
		fireEvent.change(screen.getByLabelText('admin.marketplace.search'), { target: { value: '' } });
		fireEvent.change(screen.getByLabelText('admin.marketplace.category'), { target: { value: 'fun' } });
		expect(screen.queryByText('News')).toBeNull();
	});

	it('marks installed bots and bots with an update', () => {
		state.list = list({ items: [entry({ installs: [{ bot_id: 'b1', username: 'dice', version: '0.9.0', update_available: true }] })] });
		render(<MarketplacePanel />);
		expect(screen.getByText('admin.marketplace.installed')).toBeTruthy();
		expect(screen.getByText('admin.marketplace.update_available')).toBeTruthy();
	});

	it('shows the offline notice when the built-in list is used, with the reason', () => {
		state.list = list({ source: 'builtin', error: 'fetch_failed' });
		render(<MarketplacePanel />);
		const note = screen.getByRole('status');
		expect(within(note).getByText('admin.marketplace.showing_builtin')).toBeTruthy();
		expect(within(note).getByText('admin.marketplace.problems.fetch_failed')).toBeTruthy();
		expect(screen.getByText('Dice')).toBeTruthy();
	});

	it('says the last good list is shown when it is a saved copy', () => {
		state.list = list({ source: 'stale', error: 'fetch_failed' });
		render(<MarketplacePanel />);
		expect(screen.getByText('admin.marketplace.showing_saved')).toBeTruthy();
	});

	it('shows the turned-off state instead of the list', () => {
		state.list = list({ enabled: false, items: [] });
		render(<MarketplacePanel />);
		expect(screen.getByText('admin.marketplace.disabled_title')).toBeTruthy();
		expect(screen.queryByLabelText('admin.marketplace.search')).toBeNull();
	});

	it('shows an empty catalog', () => {
		state.list = list({ items: [] });
		render(<MarketplacePanel />);
		expect(screen.getByText('admin.marketplace.empty_title')).toBeTruthy();
	});

	it('installs with the form values', async () => {
		render(<MarketplacePanel />);
		fireEvent.click(screen.getByRole('button', { name: /Dice/ }));
		expect(screen.getByText('Long text about dice')).toBeTruthy();
		expect(screen.getByText('/roll')).toBeTruthy();
		fireEvent.change(screen.getByLabelText('Message'), { target: { value: 'Hi there' } });
		fireEvent.click(screen.getByRole('button', { name: 'admin.marketplace.install' }));
		await waitFor(() => expect(install).toHaveBeenCalledWith({ id: 'dev.covechat.dice', config: { message: 'Hi there' }, listed: true }));
	});

	it('blocks the install while the server is too old', () => {
		state.list = list({ items: [entry({ compatible: false, min_server_version: '9.0.0' })] });
		render(<MarketplacePanel />);
		fireEvent.click(screen.getByRole('button', { name: /Dice/ }));
		expect(screen.getByRole('alert').textContent).toContain('admin.marketplace.needs_newer_server');
		expect((screen.getByRole('button', { name: 'admin.marketplace.install' }) as HTMLButtonElement).disabled).toBe(true);
	});

	it('configures and removes an installed bot, asking before removing', async () => {
		const ref = { bot_id: 'b1', username: 'dice', version: '1.0.0', update_available: false };
		state.list = list({ items: [entry({ installs: [ref] })] });
		state.installed = [
			{
				bot_id: 'b1',
				username: 'dice',
				listed: true,
				marketplace_id: 'dev.covechat.dice',
				name: 'Dice',
				version: '1.0.0',
				kind: 'commands',
				config: { message: 'Saved' },
				config_schema: [{ key: 'message', type: 'text', label: 'Message' }],
				channels: [],
				update_available: false,
				installed_at: '',
			},
		];
		render(<MarketplacePanel />);
		fireEvent.click(screen.getByRole('button', { name: /Dice/ }));
		expect((screen.getByLabelText('Message') as HTMLTextAreaElement).value).toBe('Saved');
		fireEvent.change(screen.getByLabelText('Message'), { target: { value: 'Changed' } });
		fireEvent.click(screen.getByRole('button', { name: 'admin.marketplace.save' }));
		await waitFor(() => expect(configure).toHaveBeenCalledWith({ botId: 'b1', config: { message: 'Changed' } }));

		// Removing asks first and does nothing until confirmed.
		fireEvent.click(screen.getByRole('button', { name: 'admin.marketplace.remove' }));
		expect(uninstall).not.toHaveBeenCalled();
		const confirm = screen.getAllByRole('button', { name: 'admin.marketplace.remove' }).at(-1)!;
		fireEvent.click(confirm);
		await waitFor(() => expect(uninstall).toHaveBeenCalledWith('b1'));
	});

	describe('by role', () => {
		const as = (server_role: string) => useAuthStore.setState({ user: { id: 'u9', username: 'x', server_role } as AuthUser });
		const installedDice = (): MarketplaceInstalled[] => [
			{
				bot_id: 'b1',
				username: 'dice',
				listed: true,
				marketplace_id: 'dev.covechat.dice',
				name: 'Dice',
				version: '1.0.0',
				kind: 'commands',
				config: { message: 'Saved' },
				config_schema: [{ key: 'message', type: 'text', label: 'Message' }],
				channels: [],
				update_available: false,
				installed_at: '',
			},
		];

		it('lets an admin install', () => {
			as('admin');
			render(<MarketplacePanel />);
			fireEvent.click(screen.getByRole('button', { name: /Dice/ }));
			expect(screen.getByRole('button', { name: 'admin.marketplace.install' })).toBeEnabled();
			expect(screen.getByLabelText('admin.marketplace.refresh')).toBeInTheDocument();
		});

		it('shows a moderator the catalog but no install, refresh or editable settings', () => {
			as('moderator');
			render(<MarketplacePanel />);
			expect(screen.getByText('Dice')).toBeInTheDocument();
			expect(screen.queryByLabelText('admin.marketplace.refresh')).not.toBeInTheDocument();
			fireEvent.click(screen.getByRole('button', { name: /Dice/ }));
			expect(screen.queryByRole('button', { name: 'admin.marketplace.install' })).not.toBeInTheDocument();
			expect(screen.getByText('admin.bot_packages.blocked.admin_required')).toBeInTheDocument();
			expect(screen.getByLabelText('Message')).toBeDisabled();
		});

		it('shows a moderator an installed bot without save or remove', () => {
			as('moderator');
			state.installed = installedDice();
			state.list = list({ items: [entry({ installs: [{ bot_id: 'b1', username: 'dice', version: '1.0.0', update_available: true }] as MarketplaceItem['installs'] })] });
			render(<MarketplacePanel />);
			fireEvent.click(screen.getByRole('button', { name: /Dice/ }));
			for (const name of ['admin.marketplace.save', 'admin.marketplace.remove']) {
				expect(screen.queryByRole('button', { name })).not.toBeInTheDocument();
			}
			expect(screen.queryByRole('button', { name: /admin.marketplace.update_to/ })).not.toBeInTheDocument();
		});
	});
});
