import { memo, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { useAuthStore } from '@/store/store';
import { useTypingStore } from '@/store/typingStore';
import { activeTypers, typingText } from '@/lib/typing';
import type { Channel } from '@/types/api';

/**
 * "Alice is typing", "Alice and Bob are typing" or "3 people are typing", with three pulsing dots. It floats over the
 * top edge of the composer (no layout shift) and is announced politely to screen readers. The dots use
 * `animate-pulse`, which index.css pauses while the app is hidden or unfocused.
 */
export const TypingIndicator = memo(({ channel }: { channel: Channel }) => {
	const { t } = useTranslation();
	const selfId = useAuthStore((s) => s.user?.id);
	const channelTyping = useTypingStore((s) => s.typing[channel.id]);
	const typers = useMemo(
		() => activeTypers(channelTyping ? { [channel.id]: channelTyping } : {}, channel.id, Date.now(), selfId),
		[channelTyping, channel.id, selfId],
	);
	if (typers.length === 0) return null;
	const names = typers.map((id) => channel.member_names?.[id] ?? '').filter(Boolean);
	const text = typingText(t, names, typers.length);

	return (
		<div
			role="status"
			aria-live="polite"
			className="pointer-events-none absolute bottom-full start-4 end-4 flex items-center gap-1.5 pb-0.5 text-xs text-muted-foreground"
		>
			<span className="flex shrink-0 items-center gap-0.5" aria-hidden="true">
				{[0, 150, 300].map((delay) => (
					<span
						key={delay}
						className="h-1 w-1 animate-pulse rounded-full bg-muted-foreground"
						style={{ animationDelay: `${delay}ms` }}
					/>
				))}
			</span>
			<span className="truncate" dir="auto">
				{text}
			</span>
		</div>
	);
});
TypingIndicator.displayName = 'TypingIndicator';
