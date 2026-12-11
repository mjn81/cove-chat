import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const { clear, toastSuccess, toastError, setLastMessagePreview, refreshChannels } = vi.hoisted(() => ({
	clear: vi.fn(),
	toastSuccess: vi.fn(),
	toastError: vi.fn(),
	setLastMessagePreview: vi.fn(),
	refreshChannels: vi.fn(),
}));
vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
vi.mock('sonner', () => ({ toast: { success: (m: string) => toastSuccess(m), error: (m: string) => toastError(m) } }));
vi.mock('@/api/client', () => ({ apiClearHistory: (id: string) => clear(id) }));
vi.mock('@cove-suite/ui', async (importOriginal) => ({
	...(await importOriginal<typeof import('@cove-suite/ui')>()),
	DropdownMenu: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
	DropdownMenuTrigger: ({ children }: { children: React.ReactNode }) => <>{children}</>,
	DropdownMenuContent: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
	DropdownMenuItem: ({ children, onSelect }: { children: React.ReactNode; onSelect?: () => void }) => <button onClick={onSelect}>{children}</button>,
}));
vi.mock('@/components/ConfirmModal', () => ({
	ConfirmModal: (p: { isOpen: boolean; onConfirm: () => void; title: string }) =>
		p.isOpen ? <button onClick={p.onConfirm}>confirm:{p.title}</button> : null,
}));
vi.mock('@/store/store', () => {
	const state = { setLastMessagePreview, refreshChannels };
	return { useChannelStore: (sel: (s: typeof state) => unknown) => sel(state) };
});

import { SavedChatMenu } from './SavedChatMenu';

const channel = { id: 's1', name: '', kind: 'saved', members: ['me'] } as never;
const key = ['messages', 's1'];

function setup() {
	const qc = new QueryClient();
	qc.setQueryData(key, { pages: [[{ id: 'm1' }]], pageParams: [undefined] });
	render(
		<QueryClientProvider client={qc}>
			<SavedChatMenu channel={channel} />
		</QueryClientProvider>,
	);
	return qc;
}

describe('SavedChatMenu', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		clear.mockResolvedValue({});
	});

	it('asks first, then calls the clear endpoint and empties the loaded messages', async () => {
		const qc = setup();
		fireEvent.click(screen.getByText('savedMessages.clearHistory'));
		expect(clear).not.toHaveBeenCalled();
		fireEvent.click(screen.getByText('confirm:savedMessages.clearTitle'));
		await waitFor(() => expect(toastSuccess).toHaveBeenCalledWith('savedMessages.cleared'));
		expect(clear).toHaveBeenCalledWith('s1');
		expect(qc.getQueryData(key)).toBeUndefined();
		expect(setLastMessagePreview).toHaveBeenCalledWith('s1', undefined);
		expect(refreshChannels).toHaveBeenCalled();
	});

	it('keeps the messages and shows an error toast when the request fails', async () => {
		clear.mockRejectedValue(new Error('boom'));
		const qc = setup();
		fireEvent.click(screen.getByText('savedMessages.clearHistory'));
		fireEvent.click(screen.getByText('confirm:savedMessages.clearTitle'));
		await waitFor(() => expect(toastError).toHaveBeenCalledWith('savedMessages.clearFailed'));
		expect(toastSuccess).not.toHaveBeenCalled();
		expect(qc.getQueryData(key)).toBeDefined();
	});
});
