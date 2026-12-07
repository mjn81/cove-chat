import React, { useEffect } from 'react';
import { useAppStore } from '@/store/app.slice';
import { useThemeAssetUrl } from '@/domains/themes/hooks/use-theme-asset-url';
import { CHAT_PATTERN_URLS } from '@/domains/themes/utils/chat-pattern-assets';
import { chatBackgroundStyle, resolveChatBackground } from '@/domains/themes/utils/chat-background-style';
import { backgroundAfterThemeChange, definitionFor } from '@/domains/themes/utils/theme-settings';
import { usePreviewBackground } from '@/domains/themes/utils/preview-background';
import { DEFAULT_CHAT_PATTERN } from '@/domains/themes/data/builtin-themes';

/**
 * How strongly a pattern shows. Behind messages it stays a whisper so text and cards read cleanly; on the empty
 * page (no chat open) there is nothing to read over it, so it can be much clearer.
 */
const STRENGTH = { chat: 0.035, plain: 0.09 } as const;

interface ChatBackgroundPatternProps {
	/** `chat` behind a conversation (default), `plain` on the empty page. */
	variant?: keyof typeof STRENGTH;
}

/**
 * Draws the chat background chosen in Settings: one of the doodle patterns, or whatever the active theme carries
 * (colour, gradient, or an image stored with the theme).
 */
export const ChatBackgroundPattern: React.FC<ChatBackgroundPatternProps> = ({ variant = 'chat' }) => {
	const storedChoice = useAppStore((s) => s.chatBackground);
	const storedThemeId = useAppStore((s) => s.themeId);
	const storedTheme = useAppStore((s) => s.customTheme);
	// While a theme is previewed app-wide the background follows it, exactly as applying it would, and goes back after.
	const preview = usePreviewBackground();
	const themeId = preview ? preview.theme.id : storedThemeId;
	const customTheme = preview ? preview.theme : storedTheme;
	const choice = preview ? backgroundAfterThemeChange(storedChoice, preview.theme) : storedChoice;

	const config = resolveChatBackground(choice, definitionFor(themeId, customTheme));
	const isImage = config.type === 'image';
	// Blur and dimming are baked into the picture once, so the layer behind the feed is a plain image.
	const imageUrl = useThemeAssetUrl(
		themeId,
		config.type === 'image' ? config.asset : null,
		config.type === 'image' ? { blur: config.blur, dim: config.dim ?? 0 } : undefined,
		config.type === 'image' && preview ? (preview.assets[config.asset] ?? null) : null,
	);

	// Date and system pills get a nearly solid backdrop over a photograph, where the usual 70% would let it show through.
	useEffect(() => {
		if (!isImage || variant !== 'chat') return;
		const root = document.documentElement;
		root.style.setProperty('--chat-pill-alpha', '0.92');
			root.dataset.chatPhoto = '';
		return () => {
			root.style.removeProperty('--chat-pill-alpha');
				delete root.dataset.chatPhoto;
		};
	}, [isImage, variant]);

	const style = chatBackgroundStyle(config, {
		strength: STRENGTH[variant],
		patternUrl: config.type === 'pattern' ? CHAT_PATTERN_URLS[config.pattern] : undefined,
		imageUrl,
	});
	// The doodles can stay on top of a picture when the theme asks for it.
	const overlay =
		config.type === 'image' && config.pattern
			? chatBackgroundStyle(
					{ type: 'pattern', pattern: DEFAULT_CHAT_PATTERN },
					{ strength: STRENGTH[variant], patternUrl: CHAT_PATTERN_URLS[DEFAULT_CHAT_PATTERN] },
				)
			: null;
	return (
		<>
			{/*
			  The chat background hook: `--chat-background` (a colour, gradient or image value, set by the theme in
			  index.css or inline on <html>). One fixed layer behind the feed: it sits outside the scrolling element,
			  so scrolling never repaints it, and it is its own compositor layer.
			*/}
			<div
				aria-hidden
				data-chat-backdrop
				className="absolute inset-0 pointer-events-none z-0 overflow-hidden"
				style={{ background: 'var(--chat-background, hsl(var(--background)))', contain: 'strict', transform: 'translateZ(0)' }}
			/>
			{style && (
				<div
					className="absolute top-0 start-0 pointer-events-none z-0 overflow-hidden"
					style={{
						width: '100vw',
						height: '100vh',
						transform: 'translateZ(0)',
						willChange: 'transform',
						contain: 'strict',
						...style,
					}}
				/>
			)}
			{overlay && (
				<div
					className="absolute top-0 start-0 pointer-events-none z-0 overflow-hidden"
					style={{ width: '100vw', height: '100vh', transform: 'translateZ(0)', contain: 'strict', ...overlay }}
				/>
			)}
		</>
	);
};

export default ChatBackgroundPattern;
