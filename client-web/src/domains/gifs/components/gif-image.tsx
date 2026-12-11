import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconPause, IconPlay } from '@cove-suite/icons';

import { useAnimatedEnabled } from '@/domains/emoji/hooks/use-emoji';
import { useStillFrame } from '../utils/gif-still';

interface GifImageProps {
	/** Object URL of the decrypted GIF. */
	src: string;
	alt: string;
}

/**
 * A GIF inside a message: it plays by itself, loops and has no sound. When the user prefers reduced motion (the OS
 * setting, or the app's Animated emoji switch turned off) it shows the first frame instead, with a play button;
 * tapping it plays this one GIF, and a pause button stops it again.
 */
export function GifImage({ src, alt }: GifImageProps) {
	const { t } = useTranslation();
	const allowed = useAnimatedEnabled();
	const [forced, setForced] = useState(false);
	const playing = allowed || forced;
	const still = useStillFrame(src, !playing);

	const toggle = (e: React.MouseEvent) => {
		e.stopPropagation();
		setForced(!forced);
	};

	return (
		<div className="group/gif relative">
			{playing ? (
				<img src={src} alt={alt} draggable={false} className="block h-auto max-h-[350px] w-full object-contain" />
			) : still ? (
				<img src={still} alt={alt} draggable={false} className="block h-auto max-h-[350px] w-full object-contain" />
			) : (
				<span aria-hidden="true" className="block h-40 w-full animate-pulse bg-muted" />
			)}
			<span
				aria-hidden="true"
				className="pointer-events-none absolute start-2 top-2 rounded bg-overlay/60 px-1.5 py-0.5 text-[10px] font-semibold leading-none text-overlay-foreground backdrop-blur-sm"
			>
				{t('gifs.badge')}
			</span>
			{!allowed && (
				<button
					type="button"
					onClick={toggle}
					aria-label={playing ? t('gifs.pause') : t('gifs.play')}
					aria-pressed={playing}
					className="absolute inset-0 z-20 flex items-center justify-center focus-visible:outline-none"
				>
					<span
						className={`flex h-12 w-12 items-center justify-center rounded-full border border-overlay-foreground/10 bg-background/90 text-foreground shadow-2xl backdrop-blur-md ${
							playing ? 'opacity-0 transition-opacity group-hover/gif:opacity-100 group-focus-within/gif:opacity-100' : ''
						}`}
					>
						{playing ? <IconPause size={22} fill="currentColor" /> : <IconPlay size={22} fill="currentColor" />}
					</span>
				</button>
			)}
		</div>
	);
}
