// guardrail-allow hexOrRgbLiteral: avatar/banner colours are user data stored as hex, not theme colours.
import { useMemo, memo } from 'react';
import { minidenticon } from 'minidenticons';
import { Bookmark, type LucideIcon, type LucideProps } from 'lucide-react';
import { Avatar as RadixAvatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { useCachedAvatar } from '@/lib/avatarCache';
import { getFileUrl } from '@/api/client';

import { SYSTEM_AVATAR_ID } from '@/domains/desktop/utils/sender-avatar';
import i18n from '@/i18n';
import { upperForUi } from '@/utils/locale';
import './avatar-glyph.css';

/** Sentinel avatar id the server gives its built-in Cove account; rendered from the bundled icon. */
export { SYSTEM_AVATAR_ID };

interface AvatarProps {
  userId: string;
  avatarId?: string;
  size?: number;
  className?: string;
}

export const Avatar = memo(({ userId, avatarId, size = 36, className }: AvatarProps) => {
  const isSystem = avatarId === SYSTEM_AVATAR_ID;
  // The system account's avatar is the bundled brand icon, not a stored file.
  const { url: displayUrl } = useCachedAvatar(isSystem ? undefined : avatarId);

  const dataUrl = useMemo(() => {
    const svgString = minidenticon(userId, 80, 50);
    return `data:image/svg+xml;utf8,${encodeURIComponent(svgString)}`;
  }, [userId]);

  return (
    <RadixAvatar 
      className={`rounded-full overflow-hidden ${className || ''}`} 
      style={{ width: size, height: size }}
    >
      {isSystem ? (
        <AvatarImage src="/cove-icon.svg" className="object-cover" draggable={false} />
      ) : (
        displayUrl && (
        <AvatarImage 
          src={displayUrl} 
          className="object-cover"
          draggable={false}
        />
        )
      )}
      <AvatarFallback className="bg-transparent border-none">
        <img
          src={dataUrl}
          alt={i18n.t('chat.avatar_of', { id: userId })}
          width={size}
          height={size}
          draggable={false}
          style={{
            width: '100%',
            height: '100%',
            display: 'block',
            userSelect: 'none',
          }}
        />
      </AvatarFallback>
    </RadixAvatar>
  );
});

Avatar.displayName = 'Avatar';

const PALETTE = [
	'#5865f2', // Blurple
	'#57f287', // Green
	'#fee75c', // Yellow
	'#eb459e', // Pink
	'#ed4245', // Red
	'#3ba55c', // Forest green
	'#faa61a', // Orange
	'#9b59b6', // Purple
	'#00b0f4', // Cyan
	'#e91e63', // Rose
];

function stringHash(str: string): number {
	let hash = 5381;
	for (let i = 0; i < str.length; i++) {
		hash = (hash * 33) ^ str.charCodeAt(i);
	}
	return Math.abs(hash);
}

/** Arabic, Persian, Urdu... letters (including presentation forms); they need their own optical shift. */
const ARABIC_SCRIPT = /[\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF\uFB50-\uFDFF\uFE70-\uFEFF]/;

export function ChannelInitialsAvatar({
	id,
	name,
	size,
	className,
}: {
	id?: string;
	name: string;
	size: number;
	className?: string;
}) {
	const key = id || name || '';
	const color = key ? PALETTE[stringHash(key) % PALETTE.length] : '#5865f2';
	const initials = (name || '')
		.trim()
		.split(/\s+/)
		.slice(0, 2)
		.map((w) => upperForUi(w[0] ?? ''))
		.join('');

	const text = initials || '#';
	const fontSize = Math.round(size * (text.length > 1 ? 0.38 : 0.44));

	return (
		<div
			className={`avatar-glyph rounded-full shrink-0 select-none overflow-hidden font-bold text-white ${className || ''}`}
			data-script={ARABIC_SCRIPT.test(text) ? 'arabic' : undefined}
			style={{
				width: size,
				height: size,
				backgroundColor: color,
				fontSize: `${fontSize}px`,
			}}
		>
			<span className="pointer-events-none select-none">{text}</span>
		</div>
	);
}

/**
 * Round avatar that holds a single icon (saved messages, federated address, hash...). The icon is half the circle and
 * always an even number of pixels, so its centre lands on a whole pixel in an even-sized circle instead of blurring
 * half a pixel off-centre.
 */
export function IconAvatar({
	icon: Icon,
	size,
	className,
	iconProps,
}: {
	icon: LucideIcon;
	size: number;
	className?: string;
	iconProps?: LucideProps;
}) {
	return (
		<div
			className={`flex shrink-0 select-none items-center justify-center overflow-hidden rounded-full ${className || 'bg-primary text-primary-foreground'}`}
			style={{ width: size, height: size }}
			aria-hidden="true"
		>
			<Icon size={Math.round(size / 4) * 2} {...iconProps} />
		</div>
	);
}

/** Round avatar of the Saved Messages chat: a bookmark on the accent colour (no left/right assumptions, so RTL-safe). */
export function SavedAvatar({ size, className }: { size: number; className?: string }) {
	return <IconAvatar icon={Bookmark} size={size} iconProps={{ fill: 'currentColor' }} className={`bg-primary text-primary-foreground ${className || ''}`} />;
}

/**
 * Round avatar for a channel: its uploaded picture when it has one, otherwise
 * coloured initials. Shared by the sidebar, search and pickers.
 *
 * @param avatarId - File id of the channel picture, if any.
 */
export function ChannelAvatar({
	id,
	name,
	avatarId,
	size,
}: {
	id?: string;
	name: string;
	avatarId?: string;
	size: number;
}) {
	if (!avatarId) return <ChannelInitialsAvatar id={id} name={name} size={size} />;
	return (
		<div
			className="shrink-0 overflow-hidden rounded-full border border-border/40 bg-secondary"
			style={{ width: size, height: size }}
		>
			<img src={getFileUrl(avatarId)} alt={name} className="h-full w-full object-cover" draggable={false} />
		</div>
	);
}
