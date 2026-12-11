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
vi.mock('@/components/Avatar', () => ({ Avatar: () => null }));

import { BotPackagesPanel } from './bot-packages-panel';

const policy = { enabled: true, code_enabled: true, can_install_code: true, max_package_mb: 8, max_installed: 20, installed: 1, require_signature: false };

const item = (over: Partial<BotPackageItem> = {}): BotPackageItem => ({
	bot_id: 'b1',
	username: 'echo_bot',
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

	it('reviews the permissions of an uploaded package and blocks code for an admin', async () => {
		useAuthStore.setState({ user: { id: 'u2', username: 'admin', server_role: 'admin' } as AuthUser });
		inspect.mockResolvedValue(inspected({ blocked: 'owner_required' }));
		render(<BotPackagesPanel />);
		fireEvent.click(screen.getByText('admin.bot_packages.upload'));
		fireEvent.change(screen.getByTestId('bot-package-input'), { target: { files: [new File(['x'], 'echo.covebot')] } });
		expect(await screen.findByText('admin.bot_packages.perm.event.commands')).toBeInTheDocument();
		expect(screen.getByText('admin.bot_packages.blocked.owner_required')).toBeInTheDocument();
		await waitFor(() => expect(screen.getByRole('button', { name: 'admin.bot_packages.install' })).toBeDisabled());
	});
});
