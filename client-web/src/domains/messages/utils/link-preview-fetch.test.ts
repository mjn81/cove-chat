import { beforeEach, describe, expect, it, vi } from 'vitest';

const apiLinkPreview = vi.fn();
vi.mock('@/api/client', () => ({ apiLinkPreview: (...a: unknown[]) => apiLinkPreview(...a), apiUploadFile: vi.fn() }));
vi.mock('@/utils/wails', () => ({ isWails: () => false }));

import { fetchPage, TransientPreviewError } from './link-preview-fetch';

const failWith = (status?: number) =>
	apiLinkPreview.mockImplementation(() => Promise.reject(Object.assign(new Error('x'), status === undefined ? {} : { status })));

beforeEach(() => {
	apiLinkPreview.mockReset();
});

describe('fetchPage', () => {
	it('returns the page on success', async () => {
		apiLinkPreview.mockResolvedValue({ title: 'T', site_name: 'S' });
		expect(await fetchPage('https://a.com', true)).toMatchObject({ title: 'T', site: 'S' });
	});

	it('returns null without asking the server when server fetch is off', async () => {
		expect(await fetchPage('https://a.com', false)).toBeNull();
		expect(apiLinkPreview).not.toHaveBeenCalled();
	});

	it.each([400, 404, 422])('treats %i as a definitive "no preview"', async (status) => {
		failWith(status);
		expect(await fetchPage('https://a.com', true)).toBeNull();
	});

	it.each([429, 500, 502, 503, undefined])('treats %s as transient', async (status) => {
		failWith(status);
		await expect(fetchPage('https://a.com', true)).rejects.toBeInstanceOf(TransientPreviewError);
	});
});
