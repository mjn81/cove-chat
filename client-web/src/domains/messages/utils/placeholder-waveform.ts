/** Bars for a voice note that carries no waveform: a stable shape per file, so it does not change between renders. */
export function placeholderWaveform(seed: string, bars = 36): number[] {
	let h = 2166136261;
	for (let i = 0; i < seed.length; i++) h = Math.imul(h ^ seed.charCodeAt(i), 16777619);
	return Array.from({ length: bars }, () => {
		h = Math.imul(h ^ (h >>> 15), 2246822507) >>> 0;
		return 25 + (h % 70);
	});
}
