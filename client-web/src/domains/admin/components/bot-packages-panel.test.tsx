import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';
import type { BotPackageInspect, BotPackageItem, BotPackageList } from '../types/bot-packages.types';

const state: { list: BotPackageList | undefined } = { list: undefined };
const inspect = vi.fn();
const install = vi.fn();
const patch = vi.fn();

vi.mock('react-i18next', async (importOriginal) => ({
	...(await importOriginal<typeof import('react-i18next')>()),
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o?.version ? `${k}:${o.version}` : k),
		i18n: { language: 'en' },
	}),
}));
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('../api/use-bot-packages', () => ({
	useBotPackages: () => ({ isLoading: false, data: state.list }),
	useBotPackageLogs: () => ({ data: { items: [{ at: '2026-12-11T10:00:00Z', level: 'info', message: 'hello from the bot' }] } }),
	useBotPackageInspect: () => ({ isPending: false, mutateAsync: inspect, reset: vi.fn() }),
	useBotPackageInstall: () => ({ isPending: false, mutateAsync: install }),
	useBotPackageUpdate: () => ({ isPending: false, mutateAsync: vi.fn() }),
	useBotPackagePatch: () => ({ isPending: false, mutateAsync: patch }),
	useBotPackageUninstall: () => ({ isPending: false, mutateAsync: vi.fn() }),
}));
vi.mock('@/domains/bots/hooks/use-bots', () => ({ useSetBotListed: () => ({ isPending: false, mutateAsync: vi.fn() }) }));
vi.mock('@/components/Avatar', () => ({ Avatar: () => null }));

import { BotPackagesPanel } from './bot-packages-panel';

const policy = { enabled: true, code_enabled: true, can_install: true, can_install_code: true, max_package_mb: 8, max_installed: 20, installed: 1, require_signature: false };

const item = (over: Partial<BotPackageItem> = {}): BotPackageItem => ({
	bot_id: 'b1',
	username: 'echo_bot',
	listed: true,
	package_id: 'dev.covechat.examples.echo',
	name: 'Echo',
	description: 'Repeats what you type',
	author: 'Cove',
	version: '1.0.0',
	kind: 'wasm',
	has_code: true,
	signed: false,
	enabled: true,
	permissions: { events: ['commands'], actions: ['send_message'], network_allow: [], storage_kb: 16 },
	limits: { call_ms: 1000, memory_mb: 32, calls_per_minute: 120, cpu_sec_per_minute: 10, storage_kb: 16, http_per_minute: 60 },
	settings: [],
	commands: [{ name: 'echo', description: 'Repeat' }],
	channels: [],
	usage: { calls: 3, errors: 0, timeouts: 0, dropped: 0, cpu_ms: 12, http_calls: 0, memory_pages: 16, storage_bytes: 0 },
	storage_limit_bytes: 16384,
	installed_at: '2026-12-11T10:00:00Z',
	updated_at: '2026-12-11T10:00:00Z',
	...over,
});

const inspected = (over: Partial<BotPackageInspect> = {}): BotPackageInspect => ({
	package_sha256: 'abc',
	id: 'dev.covechat.examples.echo',
	name: 'Echo',
	version: '1.0.0',
	description: 'Repeats what you type',
	author: 'Cove',
	kind: 'wasm',
	has_code: true,
	username: 'echo_bot',
	permissions: { events: ['commands'], actions: ['send_message'], network_allow: [], storage_kb: 16 },
	limits: { call_ms: 1000, memory_mb: 32, calls_per_minute: 120, cpu_sec_per_minute: 10, storage_kb: 16, http_per_minute: 60 },
	settings: [],
	commands: [],
	signed: false,
	signature_present: false,
	checksummed: true,
	...over,
});

describe('BotPackagesPanel', () => {
	beforeEach(() => {
		state.list = { policy, items: [item()] };
		inspect.mockReset();
		install.mockReset().mockResolvedValue({});
		patch.mockReset().mockResolvedValue({});
		useAuthStore.setState({ user: { id: 'u1', username: 'owner', server_role: 'owner' } as AuthUser });
	});

	it('lists the uploaded bots', () => {
		render(<BotPackagesPanel />);
		expect(screen.getByText('Echo')).toBeInTheDocument();
		expect(screen.getByText('admin.bot_packages.kind.wasm')).toBeInTheDocument();
		expect(screen.getByText('admin.bot_packages.status_on_short')).toBeInTheDocument();
	});

	it('says so when uploads are off and offers no upload button', () => {
		state.list = { policy: { ...policy, enabled: false }, items: [] };
		render(<BotPackagesPanel />);
		expect(screen.getByText('admin.bot_packages.disabled_title')).toBeInTheDocument();
		expect(screen.queryByText('admin.bot_packages.upload')).not.toBeInTheDocument();
	});

	it('shows what a bot that the server switched off kept doing', () => {
		state.list = { policy, items: [item({ enabled: false, disabled_reason: 'crashes' })] };
		render(<BotPackagesPanel />);
		expect(screen.getByText('admin.bot_packages.status_row_crashes')).toBeInTheDocument();
	});

	it('opens the detail with permissions, usage and the log', () => {
		render(<BotPackagesPanel />);
		fireEvent.click(screen.getByText('Echo'));
		expect(screen.getByText('admin.bot_packages.perm.action.send_message')).toBeInTheDocument();
		expect(screen.getByText('admin.bot_packages.usage')).toBeInTheDocument();
		expect(screen.getByText(/hello from the bot/)).toBeInTheDocument();
	});

	it('refuses a file that is not a .covebot without asking the server', async () => {
		render(<BotPackagesPanel />);
		fireEvent.click(screen.getByText('admin.bot_packages.upload'));
		const input = screen.getByTestId('bot-package-input');
		fireEvent.change(input, { target: { files: [new File(['x'], 'bot.zip')] } });
		expect(await screen.findByText('admin.bot_packages.not_a_package')).toBeInTheDocument();
		expect(inspect).not.toHaveBeenCalled();
	});

	it('reviews the permissions of an uploaded package and blocks it when the server says an admin is required (also the old owner_required)', async () => {
		useAuthStore.setState({ user: { id: 'u2', username: 'admin', server_role: 'admin' } as AuthUser });
		inspect.mockResolvedValue(inspected({ blocked: 'owner_required' }));
		render(<BotPackagesPanel />);
		fireEvent.click(screen.getByText('admin.bot_packages.upload'));
		fireEvent.change(screen.getByTestId('bot-package-input'), { target: { files: [new File(['x'], 'echo.covebot')] } });
		expect(await screen.findByText('admin.bot_packages.perm.event.commands')).toBeInTheDocument();
		expect(screen.getAllByText('admin.bot_packages.blocked.admin_required').length).toBeGreaterThan(0);
		await waitFor(() => expect(screen.getByRole('button', { name: 'admin.bot_packages.install' })).toBeDisabled());
	});

	const secretField = {
		key: 'gemini_key',
		type: 'string' as const,
		label: 'Gemini key',
		required: true,
		secret: true,
		has_value: false,
	};
	const existing = (over: Record<string, unknown> = {}) => ({
		bot_id: 'b1',
		username: 'echo_bot',
		version: '1.0.0',
		is_update: false,
		same_version: true,
		kind_changed: false,
		new_settings: [],
		permission_diff: { events: [], actions: [], network_allow: [], storage_kb: 0 },
		...over,
	});
	const openReview = async (info: BotPackageInspect) => {
		inspect.mockResolvedValue(info);
		render(<BotPackagesPanel />);
		fireEvent.click(screen.getByText('admin.bot_packages.upload'));
		fireEvent.change(screen.getByTestId('bot-package-input'), { target: { files: [new File(['x'], 'echo.covebot')] } });
		await screen.findByText('admin.bot_packages.permissions');
	};
	const installButton = () => screen.getByRole('button', { name: 'admin.bot_packages.install' });

	it('says why next to the Install button when the account may not install bots, and shows no settings form', async () => {
		useAuthStore.setState({ user: { id: 'u2', username: 'admin', server_role: 'admin' } as AuthUser });
		await openReview(inspected({ blocked: 'admin_required', settings: [secretField], commands: [{ name: 'ask', description: 'Ask' }] }));
		expect(screen.getByTestId('bot-install-reason')).toHaveTextContent('admin.bot_packages.blocked.admin_required');
		expect(screen.getAllByText('admin.bot_packages.blocked.admin_required')).toHaveLength(2); // the notice at the top and the footer
		expect(installButton()).toBeDisabled();
		expect(installButton()).toHaveAccessibleDescription('admin.bot_packages.blocked.admin_required');
		// The review stays visible, the editable parts do not.
		expect(screen.getByText('admin.bot_packages.perm.event.commands')).toBeInTheDocument();
		expect(screen.getByText('/ask')).toBeInTheDocument();
		expect(screen.queryByText('Gemini key')).not.toBeInTheDocument();
		expect(screen.queryByText('admin.marketplace.settings')).not.toBeInTheDocument();
		expect(screen.queryByText('admin.bot_packages.username')).not.toBeInTheDocument();
	});

	it('says the version is already installed next to a disabled button, with no settings form', async () => {
		await openReview(inspected({ settings: [secretField], existing: existing() }));
		expect(screen.getByTestId('bot-install-reason')).toHaveTextContent('admin.bot_packages.same_version:1.0.0');
		expect(screen.getByRole('button', { name: 'admin.bot_packages.already_installed' })).toBeDisabled();
		expect(screen.queryByRole('button', { name: /admin.bot_packages.update_to/ })).not.toBeInTheDocument();
		expect(screen.queryByText('Gemini key')).not.toBeInTheDocument();
	});

	it('says the server is full when the limit is reached, with no settings form', async () => {
		await openReview(inspected({ blocked: 'limit_reached', settings: [secretField] }));
		expect(screen.getByTestId('bot-install-reason')).toHaveTextContent('admin.bot_packages.blocked.limit_reached');
		expect(installButton()).toBeDisabled();
		expect(screen.queryByText('Gemini key')).not.toBeInTheDocument();
	});

	it('shows the form and an enabled button when nothing blocks the install, and focuses the empty required field on click', async () => {
		await openReview(inspected({ settings: [secretField] }));
		expect(screen.queryByTestId('bot-install-reason')).not.toBeInTheDocument();
		expect(installButton()).toBeEnabled();
		fireEvent.click(installButton());
		expect(await screen.findByText('admin.marketplace.reasons.required')).toBeInTheDocument();
		await waitFor(() => expect(screen.getByLabelText(/Gemini key/)).toHaveFocus());
		expect(install).not.toHaveBeenCalled();
	});

	describe('by role', () => {
		const as = (server_role?: string) => useAuthStore.setState({ user: { id: 'u9', username: 'x', server_role } as AuthUser });
		const openEcho = () => {
			render(<BotPackagesPanel />);
			fireEvent.click(screen.getByText('Echo'));
		};

		for (const role of ['owner', 'admin']) {
			it(`gives the ${role} every action`, () => {
				as(role);
				openEcho();
				expect(screen.getByText('admin.bot_packages.upload')).toBeInTheDocument();
				expect(screen.getByRole('button', { name: 'admin.bot_packages.remove' })).toBeEnabled();
				expect(screen.getByRole('button', { name: 'admin.bot_packages.update' })).toBeEnabled();
				expect(screen.getByRole('button', { name: 'admin.bot_packages.switch_off' })).toBeEnabled();
			});
		}

		it('lets an admin switch code on and off with their password', async () => {
			as('admin');
			state.list = { policy, items: [item({ enabled: false })] };
			openEcho();
			fireEvent.click(screen.getByRole('button', { name: 'admin.bot_packages.switch_on' }));
			expect(await screen.findByText('admin.bot_packages.confirm_code_title')).toBeInTheDocument();
		});

		it('shows a moderator the list and details read-only, with no upload', () => {
			as('moderator');
			state.list = { policy: { ...policy, can_install: false, can_install_code: false }, items: [item()] };
			openEcho();
			expect(screen.queryByText('admin.bot_packages.upload')).not.toBeInTheDocument();
			expect(screen.queryByRole('button', { name: 'admin.bot_packages.remove' })).not.toBeInTheDocument();
			expect(screen.queryByRole('button', { name: 'admin.bot_packages.update' })).not.toBeInTheDocument();
			expect(screen.getByText('admin.bot_packages.blocked.admin_required')).toBeInTheDocument();
			expect(screen.getByText('admin.bot_packages.perm.action.send_message')).toBeInTheDocument();
		});

		it('lets a moderator switch a running bot off, without a password', async () => {
			as('moderator');
			openEcho();
			fireEvent.click(screen.getByRole('button', { name: 'admin.bot_packages.switch_off' }));
			await waitFor(() => expect(patch).toHaveBeenCalledWith({ botId: 'b1', enabled: false, settings: undefined, password: undefined }));
		});

		it('gives a moderator no switch-on for a bot that is off', () => {
			as('moderator');
			state.list = { policy, items: [item({ enabled: false })] };
			openEcho();
			expect(screen.queryByRole('button', { name: 'admin.bot_packages.switch_on' })).not.toBeInTheDocument();
		});
	});
});
