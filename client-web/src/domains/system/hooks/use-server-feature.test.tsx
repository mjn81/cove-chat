import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const { getVersion } = vi.hoisted(() => ({ getVersion: vi.fn() }));
vi.mock('@/api/client', () => ({ apiGetVersion: () => getVersion() }));

import { SERVER_VERSION_KEY } from '@/domains/system/api/use-server-capabilities';
import { applyHelloCapabilities } from '@/domains/system/utils/server-features';
import { useServerFeature } from './use-server-feature';

function wrapperFor(qc: QueryClient) {
	return ({ children }: { children: ReactNode }) => <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
}

describe('useServerFeature', () => {
	beforeEach(() => getVersion.mockReset());

	it('is true when the server lists the capability', async () => {
		getVersion.mockResolvedValue({ version: '1', capabilities: ['whisper', 'bots'] });
		const { result } = renderHook(() => useServerFeature('whisper'), { wrapper: wrapperFor(new QueryClient()) });
		await waitFor(() => expect(result.current).toBe(true));
	});

	it('is false while unknown and when the server leaves the capability out', async () => {
		getVersion.mockResolvedValue({ version: '1', capabilities: ['bots'] });
		const { result } = renderHook(() => useServerFeature('whisper'), { wrapper: wrapperFor(new QueryClient()) });
		expect(result.current).toBe(false);
		await waitFor(() => expect(getVersion).toHaveBeenCalled());
		expect(result.current).toBe(false);
	});

	it('follows a live hello event from the server', async () => {
		getVersion.mockResolvedValue({ version: '1', capabilities: ['whisper'] });
		const qc = new QueryClient();
		const { result } = renderHook(() => useServerFeature('whisper'), { wrapper: wrapperFor(qc) });
		await waitFor(() => expect(result.current).toBe(true));

		applyHelloCapabilities(qc, { capabilities: ['bots'] });
		await waitFor(() => expect(result.current).toBe(false));
		expect(qc.getQueryData<{ version: string }>(SERVER_VERSION_KEY)?.version).toBe('1');

		applyHelloCapabilities(qc, { capabilities: ['bots', 'whisper'] });
		await waitFor(() => expect(result.current).toBe(true));
	});

	it('ignores a hello without a capability list', async () => {
		getVersion.mockResolvedValue({ version: '1', capabilities: ['whisper'] });
		const qc = new QueryClient();
		const { result } = renderHook(() => useServerFeature('whisper'), { wrapper: wrapperFor(qc) });
		await waitFor(() => expect(result.current).toBe(true));
		applyHelloCapabilities(qc, { version: '2' });
		applyHelloCapabilities(qc, null);
		expect(result.current).toBe(true);
	});
});
