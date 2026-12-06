import { describe, expect, it, vi, beforeEach } from 'vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';

vi.mock('@/store/auth.slice', () => ({
	useAuthStore: (sel: (s: unknown) => unknown) => sel({ user: { id: 'me', username: 'me' } }),
}));
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const exportChat = vi.fn();
vi.mock('../utils/export-chat', () => ({
	exportChat: (...args: unknown[]) => exportChat(...args),
	canExportChannel: () => true,
}));

import '@/i18n';
import { ExportChatDialog } from './export-chat-dialog';
import { ExportCancelledError } from '../utils/export-runner';
import type { Channel } from '@/types/api';

const channel = { id: 'c1', name: 'general', members: ['me', 'u2', 'u3'], created_at: '2026-01-02T00:00:00Z' } as unknown as Channel;

const progressOf = (over: object) => ({ phase: 'messages', fraction: 0.4, messages: 120, attachments: 0, attachmentBytes: 0, omittedAttachments: 0, ...over });

beforeEach(() => {
	exportChat.mockReset();
});

describe('ExportChatDialog', () => {
	it('offers format, date range and attachments, and warns about the size cap only when attachments are on', () => {
		render(<ExportChatDialog channel={channel} open onOpenChange={() => {}} />);
		expect(screen.getByRole('radio', { name: /HTML/ })).toHaveAttribute('aria-checked', 'true');
		expect(screen.getByRole('radio', { name: /JSON/ })).toBeInTheDocument();
		expect(screen.getByRole('button', { name: 'From' })).toBeInTheDocument();
		expect(screen.getByRole('button', { name: 'To' })).toBeInTheDocument();
		expect(screen.queryByTestId('export-size-warning')).toBeNull();
		fireEvent.click(screen.getByRole('switch', { name: 'Include attachments' }));
		expect(screen.getByTestId('export-size-warning')).toHaveTextContent('500');
	});

	it('passes the chosen options on, shows progress, and ends with the result', async () => {
		let resolve!: (v: unknown) => void;
		let onProgress!: (p: unknown) => void;
		exportChat.mockImplementation((...args: unknown[]) => {
			onProgress = args[5] as (p: unknown) => void;
			return new Promise((r) => (resolve = r));
		});
		render(<ExportChatDialog channel={channel} open onOpenChange={() => {}} />);
		fireEvent.click(screen.getByRole('radio', { name: /JSON/ }));
		fireEvent.click(screen.getByTestId('export-start'));
		expect(exportChat.mock.calls[0][3]).toEqual({ format: 'json', from: '', to: '', includeAttachments: false });

		act(() => onProgress(progressOf({})));
		expect(screen.getByTestId('export-progress')).toHaveTextContent('120');
		expect(screen.getByTestId('export-cancel')).toBeInTheDocument();
		expect(screen.queryByTestId('export-start')).toBeNull();

		await act(async () => resolve({ stats: { messages: 120, attachments: 0, attachmentBytes: 0, omittedAttachments: 0 }, savedTo: null, fileName: 'x.json' }));
		expect(screen.getByTestId('export-result')).toHaveTextContent('120');
		expect(screen.queryByTestId('export-progress')).toBeNull();
	});

	it('cancel aborts the running export and says nothing was saved', async () => {
		let signal!: AbortSignal;
		exportChat.mockImplementation((...args: unknown[]) => {
			signal = args[4] as AbortSignal;
			return new Promise((_, reject) => signal.addEventListener('abort', () => reject(new ExportCancelledError())));
		});
		render(<ExportChatDialog channel={channel} open onOpenChange={() => {}} />);
		fireEvent.click(screen.getByTestId('export-start'));
		expect(signal.aborted).toBe(false);
		await act(async () => fireEvent.click(screen.getByTestId('export-cancel')));
		expect(signal.aborted).toBe(true);
		expect(screen.getByText(/Nothing was saved/)).toBeInTheDocument();
		expect(screen.getByTestId('export-start')).toBeInTheDocument();
	});

	it('shows an error when the export fails', async () => {
		exportChat.mockRejectedValue(new Error('network'));
		render(<ExportChatDialog channel={channel} open onOpenChange={() => {}} />);
		await act(async () => fireEvent.click(screen.getByTestId('export-start')));
		expect(screen.getByRole('alert')).toHaveTextContent('The export failed');
	});
});
