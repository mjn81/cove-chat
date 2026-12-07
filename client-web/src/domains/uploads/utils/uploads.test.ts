import { describe, expect, it } from 'vitest';

import { blockSizeFor, colourAmount, developFrame, dotAlpha, dotRadius, revealFraction, type PixelBuffer } from './dither';
import { classifyDrop, classifyFiles, dragHasFiles } from './drop-routing';
import { badgeLabel, extFromMime, extensionOf, fileKind, isAudioFile } from './file-kind';
import { audioDisplayTitle, parseId3 } from './id3';
import {
	createSpeedTracker,
	etaSeconds,
	formatBytes,
	formatDuration,
	formatEta,
	formatLoadedOfTotal,
	formatSpeed,
	loadedBytes,
	middleEllipsis,
} from './upload-format';

describe('formatBytes and friends', () => {
	it('formats sizes with the right unit', () => {
		expect(formatBytes(0)).toBe('0 B');
		expect(formatBytes(512)).toBe('512 B');
		expect(formatBytes(820 * 1024)).toBe('820 KB');
		expect(formatBytes(8.4 * 1024 * 1024)).toBe('8.4 MB');
		expect(formatBytes(2 * 1024 ** 3)).toBe('2.0 GB');
		expect(formatBytes(Number.NaN)).toBe('0 B');
	});

	it('shows loaded and total in the unit of the total', () => {
		const mb = 1024 * 1024;
		expect(formatLoadedOfTotal(1.6 * mb, 8.4 * mb)).toEqual({ loaded: '1.6', total: '8.4', unit: 'MB' });
		expect(formatLoadedOfTotal(20 * mb, 8 * mb).loaded).toBe('8.0');
		expect(formatLoadedOfTotal(100 * 1024, 300 * 1024)).toEqual({ loaded: '100', total: '300', unit: 'KB' });
	});

	it('formats speed', () => {
		expect(formatSpeed(2.4 * 1024 * 1024)).toBe('2.4 MB/s');
	});

	it('rounds the time left up and picks a unit', () => {
		expect(formatEta(0.2)).toEqual({ unit: 's', value: 1 });
		expect(formatEta(2.1)).toEqual({ unit: 's', value: 3 });
		expect(formatEta(61)).toEqual({ unit: 'min', value: 2 });
		expect(formatEta(7300)).toEqual({ unit: 'h', value: 3 });
	});

	it('converts percent to bytes and clamps', () => {
		expect(loadedBytes(50, 1000)).toBe(500);
		expect(loadedBytes(150, 1000)).toBe(1000);
		expect(loadedBytes(-5, 1000)).toBe(0);
	});

	it('shortens long names in the middle and keeps the extension', () => {
		expect(middleEllipsis('short.pdf', 30)).toBe('short.pdf');
		const out = middleEllipsis('studio-shoot-04-final-retouched-v2.jpg', 24);
		expect([...out].length).toBeLessThanOrEqual(24);
		expect(out.endsWith('.jpg')).toBe(true);
		expect(out.startsWith('studio')).toBe(true);
		expect(out).toContain('…');
	});

	it('formats durations', () => {
		expect(formatDuration(5)).toBe('0:05');
		expect(formatDuration(125.9)).toBe('2:05');
		expect(formatDuration(3725)).toBe('1:02:05');
		expect(formatDuration(Number.NaN)).toBe('0:00');
	});
});

describe('speed tracker', () => {
	it('reports 0 until it has two samples, then the rate', () => {
		const t = createSpeedTracker();
		expect(t.push(0, 0)).toBe(0);
		expect(t.push(1000, 1000)).toBe(1000);
	});

	it('smooths changes and ignores a clock that does not advance', () => {
		const t = createSpeedTracker(0.5);
		t.push(0, 0);
		t.push(1000, 1000);
		expect(t.push(3000, 2000)).toBe(1500);
		expect(t.push(4000, 2000)).toBe(1500);
	});

	it('estimates time left', () => {
		expect(etaSeconds(1000, 400, 200)).toBe(3);
		expect(etaSeconds(1000, 400, 0)).toBeNull();
		expect(etaSeconds(1000, 1000, 200)).toBeNull();
	});
});

describe('drop routing', () => {
	const file = (type: string) => ({ kind: 'file', type });

	it('sends images and videos to the image card', () => {
		expect(classifyDrop([file('image/png')])).toBe('image');
		expect(classifyDrop([file('image/jpeg'), file('video/mp4')])).toBe('image');
	});

	it('sends other files and any mix to the file pill', () => {
		expect(classifyDrop([file('application/pdf')])).toBe('file');
		expect(classifyDrop([file('audio/mpeg')])).toBe('file');
		expect(classifyDrop([file('image/png'), file('application/pdf')])).toBe('file');
		expect(classifyDrop([file('')])).toBe('file');
		expect(classifyDrop([])).toBe('file');
		expect(classifyDrop([{ kind: 'string', type: 'text/plain' }])).toBe('file');
	});

	it('routes dropped files the same way', () => {
		expect(classifyFiles([{ type: 'image/webp' }])).toBe('image');
		expect(classifyFiles([{ type: 'application/zip' }])).toBe('file');
	});

	it('only reacts to drags that carry files', () => {
		expect(dragHasFiles(['Files'])).toBe(true);
		expect(dragHasFiles(['text/plain'])).toBe(false);
		expect(dragHasFiles(null)).toBe(false);
	});
});

describe('file kinds', () => {
	it('detects audio by type or extension', () => {
		expect(isAudioFile({ name: 'a.mp3', type: 'audio/mpeg' })).toBe(true);
		expect(isAudioFile({ name: 'Song.FLAC', type: '' })).toBe(true);
		expect(isAudioFile({ name: 'a.m4a', type: 'application/octet-stream' })).toBe(true);
		expect(isAudioFile({ name: 'a.wav', type: 'audio/x-wav' })).toBe(true);
		expect(isAudioFile({ name: 'a.pdf', type: 'application/pdf' })).toBe(false);
		expect(isAudioFile({ name: 'a.mp4', type: 'video/mp4' })).toBe(false);
	});

	it('classifies the rest', () => {
		expect(fileKind('x.png', 'image/png')).toBe('image');
		expect(fileKind('x.mov', 'video/quicktime')).toBe('video');
		expect(fileKind('Q3-report.pdf', 'application/pdf')).toBe('pdf');
		expect(fileKind('a.docx', '')).toBe('doc');
		expect(fileKind('a.xlsx', '')).toBe('sheet');
		expect(fileKind('a.zip', 'application/zip')).toBe('archive');
		expect(fileKind('noext', '')).toBe('other');
	});

	it('guesses an extension from a MIME type for the drag preview', () => {
		expect(extFromMime('application/pdf')).toBe('pdf');
		expect(extFromMime('audio/mpeg')).toBe('mp3');
		expect(extFromMime('image/png')).toBe('png');
		expect(extFromMime('application/octet-stream')).toBe('');
		expect(extFromMime('')).toBe('');
	});

	it('builds badge labels', () => {
		expect(extensionOf('a.tar.gz')).toBe('gz');
		expect(extensionOf('.hidden')).toBe('');
		expect(badgeLabel('Q3-report.pdf', 'pdf')).toBe('PDF');
		expect(badgeLabel('x.markdown', 'text')).toBe('MARK');
		expect(badgeLabel('noext', 'other')).toBe('FILE');
	});
});

describe('id3 tags', () => {
	const frame = (id: string, text: string) => {
		const body = [3, ...new TextEncoder().encode(text)];
		const size = body.length;
		return [...new TextEncoder().encode(id), 0, 0, 0, size, 0, 0, ...body];
	};

	it('reads title and artist from an ID3v2.3 tag', () => {
		const frames = [...frame('TIT2', 'Blue Hour'), ...frame('TPE1', 'Ana')];
		const size = frames.length;
		const bytes = new Uint8Array([0x49, 0x44, 0x33, 3, 0, 0, 0, 0, size >> 7, size & 0x7f, ...frames]);
		expect(parseId3(bytes)).toEqual({ title: 'Blue Hour', artist: 'Ana' });
	});

	it('returns nothing for other data and falls back to the file name', () => {
		expect(parseId3(new Uint8Array([1, 2, 3]))).toEqual({});
		expect(parseId3(new Uint8Array(20))).toEqual({});
		expect(audioDisplayTitle({}, 'My song.mp3')).toBe('My song');
		expect(audioDisplayTitle({ title: 'T' }, 'x.mp3')).toBe('T');
		expect(audioDisplayTitle({ title: 'T', artist: 'A' }, 'x.mp3')).toBe('A - T');
	});
});

describe('develop effect', () => {
	const make = (w: number, h: number, fill: (i: number) => [number, number, number]): PixelBuffer => {
		const data = new Uint8ClampedArray(w * h * 4);
		for (let i = 0; i < w * h; i++) {
			const [r, g, b] = fill(i);
			data.set([r, g, b, 255], i * 4);
		}
		return { width: w, height: h, data };
	};
	const src = make(40, 30, (i) => [(i * 7) % 256, (i * 13) % 256, (i * 29) % 256]);
	const paper = [240, 238, 232] as const;
	const frame = (p: number) => {
		const out = make(40, 30, () => [0, 0, 0]);
		developFrame(src, out, p, paper);
		return out;
	};

	it('block size shrinks and colour grows with progress', () => {
		expect(blockSizeFor(0)).toBeGreaterThan(blockSizeFor(0.5));
		expect(blockSizeFor(0.5)).toBeGreaterThan(blockSizeFor(0.9));
		expect(blockSizeFor(1)).toBe(1);
		expect(colourAmount(0)).toBe(0);
		expect(colourAmount(1)).toBe(1);
		expect(revealFraction(0)).toBe(0);
		expect(revealFraction(0.7)).toBe(1);
	});

	it('shows only paper at 0 and the exact image at 1', () => {
		const start = frame(0).data;
		for (let i = 0; i < start.length; i += 4) expect([start[i], start[i + 1], start[i + 2]]).toEqual([...paper]);
		expect(Array.from(frame(1).data)).toEqual(Array.from(src.data));
	});

	it('reveals more of the picture as progress rises', () => {
		const shown = (p: number) => {
			const d = frame(p).data;
			let n = 0;
			for (let i = 0; i < d.length; i += 4) if (d[i] !== paper[0] || d[i + 1] !== paper[1]) n++;
			return n;
		};
		expect(shown(0.1)).toBeLessThan(shown(0.3));
		expect(shown(0.3)).toBeLessThan(shown(0.6));
	});

	it('grid dots swell and darken near the pointer', () => {
		expect(dotRadius(0, 100, 1, 2)).toBe(3);
		expect(dotRadius(200, 100, 1, 2)).toBe(1);
		expect(dotAlpha(0, 100, 0.3)).toBe(1);
		expect(dotAlpha(150, 100, 0.3)).toBe(0.3);
	});
});
