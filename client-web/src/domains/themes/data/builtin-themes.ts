/**
 * The built-in themes, defined as data in the same tokens `index.css` uses. Palettes are re-expressed from
 * permissively licensed colour schemes (MIT or similar); none carries a logo or a brand name.
 *
 * Authoring uses hex literals for readability; they are converted to the canonical `H S% L%` form here, once, at
 * module load. Foreground colours that sit on a coloured surface are chosen automatically for contrast, and a unit
 * test checks the contrast of every pair for every theme.
 */
import type { ChatBackgroundConfig, ChatPatternId, PartialTokenSet, ThemeDefinition, TokenSet } from '../types/themes.types';
import { hexToHslTriplet, mixHex, pickForeground, shiftLightness, tripletToHsl, visibleBorder } from '../utils/color';
import { BUBBLE_BORDER_CONTRAST, FIELD_BORDER_CONTRAST } from '../utils/tokens';
import { suggestForeground } from '../utils/contrast-fix';

/** The few colours a variant needs; everything else is derived. */
interface Palette {
	background: string;
	card: string;
	popover: string;
	foreground: string;
	mutedForeground: string;
	primary: string;
	accent: string;
	border: string;
	destructive: string;
	success: string;
	warning: string;
	/** Optional overrides. */
	secondary?: string;
	muted?: string;
	primaryForeground?: string;
	/** Link / icon colour when the primary is too light or too dark to read as text; defaults to the primary. */
	link?: string;
	/** Own and incoming message colours (and their text); default to a primary tint and the bar colour. */
	messageOwn?: string;
	messageOwnForeground?: string;
	messageIncoming?: string;
	/** Bubble outlines as `H S% L%` triplets; default to a visible shade derived from the border / own colour. */
	messageIncomingBorder?: string;
	messageOwnBorder?: string;
	/** Field / search / switch boundary as a triplet; defaults to the border colour walked to 3:1 on the surfaces it touches. */
	input?: string;
	/** Read ticks; defaults to the link colour. */
	tick?: string;
}

const h = hexToHslTriplet;

/** Expands a palette into the full token set. */
function tokensFrom(p: Palette): TokenSet {
	const fg = h(p.foreground);
	const warn = h(p.warning);
	// Link text: the brand colour nudged, only if needed, to 4.5:1 on both the bars and the chat area.
	const linkColor = suggestForeground(suggestForeground(h(p.link ?? p.primary), h(p.card)), h(p.background));
	const own = h(p.messageOwn ?? mixHex(p.background, p.primary, 0.2));
	const incoming = h(p.messageIncoming ?? p.card);
	const area = h(p.background);
	return {
		background: h(p.background),
		foreground: fg,
		card: h(p.card),
		'card-foreground': fg,
		popover: h(p.popover),
		'popover-foreground': fg,
		primary: h(p.primary),
		'primary-foreground': p.primaryForeground ? h(p.primaryForeground) : pickForeground(h(p.primary)),
		secondary: h(p.secondary ?? p.card),
		'secondary-foreground': fg,
		muted: h(p.muted ?? p.card),
		'muted-foreground': h(p.mutedForeground),
		accent: h(p.accent),
		'accent-foreground': fg,
		destructive: h(p.destructive),
		'destructive-foreground': pickForeground(h(p.destructive)),
		border: h(p.border),
		input: p.input ?? visibleBorder(h(p.border), [h(p.card), h(p.popover), h(p.secondary ?? p.card), h(p.muted ?? p.card), area], FIELD_BORDER_CONTRAST),
		ring: h(p.primary),
		'mention-background': hexToHslTriplet(mixHex(p.background, p.warning, 0.22)),
		'mention-foreground': warn,
		'mention-border': warn,
		success: h(p.success),
		'success-foreground': pickForeground(h(p.success)),
		warning: warn,
		'warning-foreground': pickForeground(warn),
		overlay: '0 0% 0%',
		'overlay-foreground': '0 0% 100%',
		link: linkColor,
		'message-own': own,
		'message-own-foreground': p.messageOwnForeground ? h(p.messageOwnForeground) : fg,
		'message-incoming': incoming,
		'message-incoming-foreground': fg,
		'message-incoming-border': p.messageIncomingBorder ?? visibleBorder(h(p.border), [incoming, area], BUBBLE_BORDER_CONTRAST),
		'message-own-border':
			p.messageOwnBorder ?? visibleBorder(shiftLightness(own, tripletToHsl(area)[2] >= 50 ? -14 : -16), [own, area], BUBBLE_BORDER_CONTRAST),
		tick: p.tick ? h(p.tick) : linkColor,
	};
}

/** Cove dark ("Tidewater", Harbour Blue): deep navy surfaces with a calm ocean-blue accent, copied verbatim from `index.css` (a test keeps them in sync). */
const COVE_DARK: TokenSet = {
	background: '214 35% 8%',
	foreground: '210 22% 93%',
	card: '215 34% 13%',
	'card-foreground': '210 22% 93%',
	popover: '215 34% 13%',
	'popover-foreground': '210 22% 93%',
	primary: '211 48% 44%',
	'primary-foreground': '210 20% 96%',
	secondary: '214 31% 16%',
	'secondary-foreground': '210 22% 93%',
	muted: '214 31% 16%',
	'muted-foreground': '214 16% 66%',
	accent: '214 29% 20%',
	'accent-foreground': '210 22% 93%',
	destructive: '2 72% 66%',
	'destructive-foreground': '214 35% 8%',
	border: '214 28% 21%',
	input: '212 17% 49%',
	ring: '211 48% 70%',
	'mention-background': '300 5% 15%',
	'mention-foreground': '12 76% 80%',
	'mention-border': '12 76% 80%',
	success: '150 38% 58%',
	'success-foreground': '214 35% 8%',
	warning: '41 86% 70%',
	'warning-foreground': '214 35% 8%',
	overlay: '0 0% 0%',
	'overlay-foreground': '0 0% 100%',
	link: '211 48% 70%',
	'message-own': '211 43% 28%',
	'message-own-foreground': '210 20% 96%',
	'message-incoming': '215 34% 13%',
	'message-incoming-foreground': '210 22% 93%',
	'message-incoming-border': '214 30% 27%',
	'message-own-border': '212 36% 23%',
	tick: '211 48% 70%',
};

/** Cove light ("Tidewater", Harbour Blue): warm sand paper with ocean blue, copied verbatim from `index.css`. */
const COVE_LIGHT: TokenSet = {
	background: '39 39% 93%',
	foreground: '214 46% 16%',
	card: '38 44% 96%',
	'card-foreground': '214 46% 16%',
	popover: '38 44% 96%',
	'popover-foreground': '214 46% 16%',
	primary: '209 51% 36%',
	'primary-foreground': '34 47% 97%',
	secondary: '38 32% 88%',
	'secondary-foreground': '214 46% 16%',
	muted: '38 32% 88%',
	'muted-foreground': '215 14% 36%',
	accent: '39 29% 85%',
	'accent-foreground': '214 46% 16%',
	destructive: '2 58% 38%',
	'destructive-foreground': '34 47% 97%',
	border: '38 23% 79%',
	input: '37 11% 45%',
	ring: '209 51% 36%',
	'mention-background': '25 51% 89%',
	'mention-foreground': '12 67% 24%',
	'mention-border': '12 67% 24%',
	success: '151 32% 30%',
	'success-foreground': '34 47% 97%',
	warning: '36 100% 27%',
	'warning-foreground': '34 47% 97%',
	overlay: '0 0% 0%',
	'overlay-foreground': '0 0% 100%',
	link: '209 51% 36%',
	'message-own': '211 37% 78%',
	'message-own-foreground': '214 46% 16%',
	'message-incoming': '38 44% 96%',
	'message-incoming-foreground': '214 46% 16%',
	'message-incoming-border': '37 24% 75%',
	'message-own-border': '211 28% 62%',
	tick: '209 51% 36%',
};

/** Id of the default theme. */
export const DEFAULT_THEME_ID = 'cove';

/** Cove's complete palettes by mode: the fallback for any token a theme omits. */
export const COVE_TOKENS: Record<'dark' | 'light', TokenSet> = { dark: COVE_DARK, light: COVE_LIGHT };

const MIT = 'MIT';

function theme(
	id: string,
	name: ThemeDefinition['name'],
	base: 'dark' | 'light',
	tokens: PartialTokenSet,
	light?: PartialTokenSet,
	license: string = MIT,
): ThemeDefinition {
	return { id, name, author: 'Cove', license, base, tokens, ...(light ? { light } : {}) };
}

/** All built-in themes, default first. */
const RAW_THEMES: readonly ThemeDefinition[] = [
	theme('cove', { en: 'Cove', fa: 'کاو', ar: 'كوف', ru: 'Cove', tr: 'Cove' }, 'dark', COVE_DARK, COVE_LIGHT),

	// A blue, Telegram-like palette; the dark variant is the purple "Night" look. Accents are darkened only where
	// white text sits on them (4.5:1), and the link colour carries the original hue.
	theme(
		'telegram',
		{ en: 'Telegram', fa: 'تلگرام', ar: 'تيليجرام', ru: 'Telegram', tr: 'Telegram' },
		'dark',
		tokensFrom({
			background: '#0F0F0F', card: '#212121', popover: '#212121', foreground: '#FFFFFF', mutedForeground: '#AAAAAA',
			primary: '#7765C8', primaryForeground: '#FFFFFF', link: '#8774E1', accent: '#303030', border: '#303030',
			secondary: '#2B2B2B', muted: '#2B2B2B', messageOwn: '#7569C6', messageOwnForeground: '#FFFFFF',
			messageIncoming: '#212121', tick: '#FFFFFF', messageIncomingBorder: '0 0% 27.8%', messageOwnBorder: '247.7 44.9% 43.4%', input: '0 0% 45.8%',
			destructive: '#EC3942', success: '#4FAE4E', warning: '#F5C265',
		}),
		tokensFrom({
			background: '#F4F4F5', card: '#FFFFFF', popover: '#FFFFFF', foreground: '#000000', mutedForeground: '#696E72',
			primary: '#2975C2', primaryForeground: '#FFFFFF', link: '#256EB6', accent: '#E4E6E8', border: '#DADCE0',
			secondary: '#F0F1F2', muted: '#F0F1F2', messageOwn: '#CFEDB1', messageOwnForeground: '#000000',
			messageIncoming: '#FFFFFF', tick: '#3D9A3E', messageIncomingBorder: '220 8.8% 62.7%', messageOwnBorder: '90 62.5% 42.2%', input: '220 8.8% 51.7%',
			destructive: '#C62828', success: '#1F7A3F', warning: '#8A5A00',
		}),
	),

	theme(
		'violet-night',
		{ en: 'Violet Night', fa: 'شب بنفش', ar: 'ليل بنفسجي', ru: 'Фиолетовая ночь', tr: 'Menekşe Gece' },
		'dark',
		tokensFrom({
			background: '#313338', card: '#2b2d31', popover: '#1e1f22', foreground: '#dbdee1', mutedForeground: '#9da1a8',
			primary: '#5865f2', accent: '#3f4147', border: '#3f4147', destructive: '#f23f43', success: '#3ba55d', warning: '#f0b232',
		}),
		tokensFrom({
			background: '#ffffff', card: '#f2f3f5', popover: '#ffffff', foreground: '#313338', mutedForeground: '#5c5f66',
			primary: '#4752c4', accent: '#e3e5e8', border: '#d7d9dc', destructive: '#c9302c', success: '#1f7a3f', warning: '#8a5a00',
		}),
	),

	theme(
		'skyline',
		{ en: 'Skyline', fa: 'افق آبی', ar: 'أفق أزرق', ru: 'Горизонт', tr: 'Ufuk Çizgisi' },
		'dark',
		tokensFrom({
			background: '#17212b', card: '#1e2c3a', popover: '#0e1621', foreground: '#f5f5f5', mutedForeground: '#8a9aa8',
			primary: '#5eb5f7', accent: '#2b3f52', border: '#2b3a49', destructive: '#ec7676', success: '#6cc07a', warning: '#f0b25c',
		}),
		tokensFrom({
			background: '#ffffff', card: '#f1f3f4', popover: '#ffffff', foreground: '#1b1f23', mutedForeground: '#5a6670',
			primary: '#1d72b8', accent: '#e4e8ec', border: '#d8dde2', destructive: '#c0392b', success: '#1e7a3c', warning: '#8a5a00',
		}),
	),

	theme(
		'crimson',
		{ en: 'Crimson', fa: 'ارغوانی سرخ', ar: 'قرمزي', ru: 'Багрянец', tr: 'Kızıl' },
		'dark',
		tokensFrom({
			background: '#0f0f0f', card: '#181818', popover: '#212121', foreground: '#f1f1f1', mutedForeground: '#aaaaaa',
			primary: '#ff4e45', accent: '#272727', border: '#303030', destructive: '#ff6b6b', success: '#4cc38a', warning: '#f5c04a',
		}),
		tokensFrom({
			background: '#ffffff', card: '#f2f2f2', popover: '#ffffff', foreground: '#0f0f0f', mutedForeground: '#5f5f5f',
			primary: '#cc0000', accent: '#e8e8e8', border: '#dcdcdc', destructive: '#a61b1b', success: '#1e7a3c', warning: '#8a5a00',
		}),
	),

	theme(
		'nord',
		{ en: 'Nord', fa: 'نُرد', ar: 'نورد', ru: 'Nord', tr: 'Nord' },
		'dark',
		tokensFrom({
			background: '#2e3440', card: '#3b4252', popover: '#272c36', foreground: '#eceff4', mutedForeground: '#a9b3c4',
			primary: '#88c0d0', accent: '#434c5e', border: '#4c566a', destructive: '#e07b85', success: '#a3be8c', warning: '#ebcb8b',
		}),
		tokensFrom({
			background: '#eceff4', card: '#e5e9f0', popover: '#ffffff', foreground: '#2e3440', mutedForeground: '#4c566a',
			primary: '#3f6a93', accent: '#d8dee9', border: '#cdd4e0', destructive: '#b0303d', success: '#4f7a3a', warning: '#8a5f00',
		}),
	),

	theme(
		'catppuccin',
		{ en: 'Catppuccin', fa: 'کاپوچینو', ar: 'كابتشينو', ru: 'Catppuccin', tr: 'Catppuccin' },
		'dark',
		tokensFrom({
			background: '#1e1e2e', card: '#313244', popover: '#181825', foreground: '#cdd6f4', mutedForeground: '#a6adc8',
			primary: '#cba6f7', accent: '#45475a', border: '#45475a', destructive: '#f38ba8', success: '#a6e3a1', warning: '#f9e2af',
		}),
		tokensFrom({
			background: '#eff1f5', card: '#e6e9ef', popover: '#ffffff', foreground: '#4c4f69', mutedForeground: '#5c5f77',
			primary: '#8839ef', accent: '#ccd0da', border: '#bcc0cc', destructive: '#d20f39', success: '#2f7d1f', warning: '#8a5a00',
		}),
		'MIT',
	),

	theme(
		'dracula',
		{ en: 'Dracula', fa: 'دراکولا', ar: 'دراكولا', ru: 'Dracula', tr: 'Dracula' },
		'dark',
		tokensFrom({
			background: '#282a36', card: '#21222c', popover: '#191a21', foreground: '#f8f8f2', mutedForeground: '#9aa5ce',
			primary: '#bd93f9', accent: '#44475a', border: '#44475a', destructive: '#ff6e6e', success: '#50fa7b', warning: '#f1fa8c',
		}),
	),

	theme(
		'solarized',
		{ en: 'Solarized', fa: 'سولاریزد', ar: 'سولارايزد', ru: 'Solarized', tr: 'Solarized' },
		'dark',
		tokensFrom({
			background: '#002b36', card: '#073642', popover: '#00212b', foreground: '#a3b0b0', mutedForeground: '#93a1a1',
			primary: '#2aa5f0', accent: '#0d4351', border: '#134a58', destructive: '#e8605d', success: '#85b900', warning: '#d9a521',
		}),
		tokensFrom({
			background: '#fdf6e3', card: '#eee8d5', popover: '#fffbee', foreground: '#3f565e', mutedForeground: '#4d646b',
			primary: '#1b6aa5', accent: '#e4ddc6', border: '#d9d2bb', destructive: '#b52a27', success: '#5f7a00', warning: '#8a5f00',
		}),
	),

	theme(
		'gruvbox',
		{ en: 'Gruvbox', fa: 'گراوباکس', ar: 'غروفبوكس', ru: 'Gruvbox', tr: 'Gruvbox' },
		'dark',
		tokensFrom({
			background: '#282828', card: '#3c3836', popover: '#1d2021', foreground: '#ebdbb2', mutedForeground: '#b5a58e',
			primary: '#fabd2f', accent: '#504945', border: '#504945', destructive: '#fb6a55', success: '#b8bb26', warning: '#fe8019',
		}),
		tokensFrom({
			background: '#fbf1c7', card: '#ebdbb2', popover: '#f9f5d7', foreground: '#3c3836', mutedForeground: '#665c54',
			primary: '#af3a03', accent: '#d5c4a1', border: '#d5c4a1', destructive: '#9d0006', success: '#5f6800', warning: '#8a4a00',
		}),
	),

	theme(
		'amoled-black',
		{ en: 'AMOLED Black', fa: 'مشکی آمولد', ar: 'أسود أمولد', ru: 'Черный AMOLED', tr: 'AMOLED Siyah' },
		'dark',
		tokensFrom({
			background: '#000000', card: '#0b0b0b', popover: '#000000', foreground: '#f2f2f2', mutedForeground: '#9a9a9a',
			primary: '#d9826a', accent: '#1a1a1a', border: '#262626', destructive: '#f0616d', success: '#58c48a', warning: '#f5c265',
		}),
	),

	theme(
		'paper',
		{ en: 'Paper', fa: 'کاغذ', ar: 'ورق', ru: 'Бумага', tr: 'Kağıt' },
		'light',
		tokensFrom({
			background: '#faf6ee', card: '#f1ebdd', popover: '#fffdf8', foreground: '#2b2620', mutedForeground: '#665d51',
			primary: '#8a5a2b', accent: '#e8dfcb', border: '#ddd2bb', destructive: '#b3261e', success: '#2f7d4a', warning: '#8a5a00',
		}),
	),
];

/** The doodle pattern Cove and Telegram show by default, with their gradient running through it (see `chat-gradients.ts`). */
export const DEFAULT_CHAT_PATTERN: ChatPatternId = 'nature';

/** All built-in themes, default first. Every one carries the default doodle pattern as its chat background. */
export const BUILTIN_THEMES: readonly ThemeDefinition[] = RAW_THEMES.map((t) => ({ ...t, chat: t.chat ?? { background: { type: 'pattern', pattern: DEFAULT_CHAT_PATTERN } } }));

/**
 * The chat background a theme brings: its own, or the default doodle pattern (whose gradient is derived from the theme's
 * palette, see `deriveWallpaper`). Custom themes made in the editor carry none until they set one.
 */
export function themeBackground(theme: ThemeDefinition): ChatBackgroundConfig {
	return theme.chat?.background ?? { type: 'pattern', pattern: DEFAULT_CHAT_PATTERN };
}

const BY_ID = new Map(BUILTIN_THEMES.map((t) => [t.id, t]));

/** Looks up a built-in theme by id. */
export function getBuiltinTheme(id: string): ThemeDefinition | undefined {
	return BY_ID.get(id);
}

/** True for ids that belong to a built-in theme; installed themes may not reuse them. */
export function isBuiltinThemeId(id: string): boolean {
	return BY_ID.has(id);
}
