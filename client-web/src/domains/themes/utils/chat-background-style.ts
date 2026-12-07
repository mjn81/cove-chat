import type { CSSProperties } from 'react';
import { themeBackground } from '../data/builtin-themes';
import type { ChatBackgroundConfig, ThemeDefinition } from '../types/themes.types';
import type { ChatBackgroundChoice } from './chat-backgrounds';
import { isChatPatternId } from './chat-backgrounds';

/**
 * The background to draw for the user's choice: a pattern, or the one the active theme carries.
 *
 * @param choice The `chatBackground` setting.
 * @param theme The active theme.
 */
export function resolveChatBackground(choice: ChatBackgroundChoice, theme: ThemeDefinition): ChatBackgroundConfig {
	if (choice === 'theme') return themeBackground(theme);
	if (isChatPatternId(choice)) return { type: 'pattern', pattern: choice };
	return { type: 'none' };
}

/** Inputs the style builder cannot know by itself. */
export interface BackgroundStyleInput {
	/** Opacity of a pattern's tint (how loud the doodles are). */
	strength: number;
	/** URL of the pattern SVG, once resolved. */
	patternUrl?: string;
	/** `blob:` URL of the theme image, once read from storage. */
	imageUrl?: string | null;
}

/** Pattern tile size in px; matches the original Telegram-style density. */
const PATTERN_SIZE = '360px 740px';

/**
 * Turns a background config into inline style for the layer behind the messages.
 *
 * Only validated values are interpolated (canonical triplets, clamped numbers), and an image must be a `blob:` URL
 * created from the theme's own stored bytes: a theme can never make the app fetch anything from the network.
 *
 * @returns The style, or `null` when there is nothing to draw (yet).
 */
export function chatBackgroundStyle(config: ChatBackgroundConfig, input: BackgroundStyleInput): CSSProperties | null {
	switch (config.type) {
		case 'none':
			return null;
		case 'pattern': {
			if (!input.patternUrl) return null;
			const url = `url(${input.patternUrl})`;
			return {
				maskImage: url,
				WebkitMaskImage: url,
				maskSize: PATTERN_SIZE,
				WebkitMaskSize: PATTERN_SIZE,
				maskRepeat: 'repeat',
				WebkitMaskRepeat: 'repeat',
				// The theme's pattern fill (a gradient for Cove and Telegram), else a tint of the foreground token, which melts into the background in every theme.
				background: `var(--chat-pattern-fill, hsl(var(--foreground) / ${input.strength}))`,
				opacity: 'var(--chat-pattern-opacity, 1)',
			};
		}
		case 'color':
			return { backgroundColor: `hsl(${config.color})` };
		case 'gradient':
			return {
				backgroundImage: `linear-gradient(${config.angle}deg, ${[config.from, ...(config.mid ?? []), config.to].map((c) => `hsl(${c})`).join(', ')})`,
			};
		case 'image': {
			if (!input.imageUrl || !/^blob:[A-Za-z0-9:/._-]+$/.test(input.imageUrl)) return null;
			return {
				backgroundImage: `url("${input.imageUrl}")`,
				backgroundSize: config.fit === 'tile' ? 'auto' : config.fit,
				backgroundRepeat: config.fit === 'tile' ? 'repeat' : 'no-repeat',
				backgroundPosition: config.position ? `${config.position.x}% ${config.position.y}%` : 'center',
				opacity: config.opacity,
				// Blur and dimming are baked into the picture once (render-backdrop.ts): no live `filter` on this layer.
			};
		}
	}
}
