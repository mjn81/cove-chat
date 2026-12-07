import { describe, expect, it } from 'vitest';

import { isVideoUrl, previewImageLayout } from './link-preview-layout';

describe('link preview layout', () => {
	it('wide pictures span the card, others become thumbnails', () => {
		expect(previewImageLayout(320, 168)).toBe('large');
		expect(previewImageLayout(320, 320)).toBe('thumb');
		expect(previewImageLayout(160, 320)).toBe('thumb');
		expect(previewImageLayout(120, 60)).toBe('thumb');
		expect(previewImageLayout(0, 0)).toBe('thumb');
	});

	it('recognises video sites', () => {
		expect(isVideoUrl('https://www.youtube.com/watch?v=x')).toBe(true);
		expect(isVideoUrl('https://youtu.be/x')).toBe(true);
		expect(isVideoUrl('https://m.youtube.com/watch?v=x')).toBe(true);
		expect(isVideoUrl('https://vimeo.com/1')).toBe(true);
		expect(isVideoUrl('https://notyoutube.com/x')).toBe(false);
		expect(isVideoUrl('not a url')).toBe(false);
	});
});
