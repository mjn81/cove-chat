import type { ChatBackgroundConfig } from '../types/themes.types';

type GradientBackground = Extract<ChatBackgroundConfig, { type: 'gradient' }>;

/** A gradient has at most this many stops: a start, an end and up to two between. */
export const MAX_GRADIENT_STOPS = 4;

/** All stops of a gradient in order: the start colour, any middle ones, the end colour. */
export const stopsOf = (g: GradientBackground): string[] => [g.from, ...(g.mid ?? []), g.to];

/** Rebuilds a gradient from a list of 2 to 4 stops. */
export function withStops(g: GradientBackground, stops: string[]): GradientBackground {
	const list = stops.slice(0, MAX_GRADIENT_STOPS);
	const mid = list.slice(1, -1);
	return { type: 'gradient', angle: g.angle, from: list[0], to: list[list.length - 1], ...(mid.length ? { mid } : {}) };
}
