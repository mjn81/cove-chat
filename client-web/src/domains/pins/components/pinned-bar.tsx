import { memo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconListOrdered, IconPinOff } from '@cove/icons';

import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/empty-state';
import { EmptyPinsDoodle } from '@/components/doodles';
import { ModalShell } from '@/components/modal-shell';
import { EmojiText } from '@/domains/emoji/components/emoji';
import { formatClockTime } from '@/utils/datetime';
import type { Channel } from '@/types/api';
import { usePinActions, usePins } from '../hooks/use-pins';
import { clampPinIndex, nextPinIndex, pinPosition, pinSnippet, type DecryptedPin } from '../utils/pins';

/** What a pinned message reads as in the bar and the list: its text, or the name of its kind. */
function usePinLabel() {
	const { t } = useTranslation();
	return (pin: DecryptedPin) =>
		pinSnippet(pin.message) ?? t(`chat.pins.kind.${pin.message.type}`, { defaultValue: t('chat.pins.kind.other') });
}

interface PinnedBarProps {
	channel: Channel;
	/** Scrolls the chat to the message (the same jump search results use). */
	onJump: (messageId: string) => void;
}

/**
 * The bar at the top of a chat that has pinned messages: the current pin's snippet and a "Pinned 2/5" counter.
 * Tapping jumps to that message and moves the bar on to the next older pin (wrapping after the oldest); the list
 * button opens every pin with an unpin action for people who may pin.
 */
export const PinnedBar = memo(function PinnedBar({ channel, onJump }: PinnedBarProps) {
	const { t } = useTranslation();
	const { data: pins = [] } = usePins(channel);
	const [index, setIndex] = useState(0);
	const [listOpen, setListOpen] = useState(false);
	const label = usePinLabel();


	if (pins.length === 0) return null;
	const current = clampPinIndex(index, pins.length);
	const shown = pins[current];
	const pos = pinPosition(current, pins.length);

	return (
		<>
			<div className="relative z-10 flex h-[52px] shrink-0 items-center gap-1 border-b border-border/50 bg-background/95 pe-3">
				<button
					type="button"
					onClick={() => {
						onJump(shown.message_id);
						setIndex(nextPinIndex(current, pins.length));
					}}
					aria-label={t('chat.pins.jump')}
					className="flex h-full min-w-0 flex-1 items-center gap-2 ps-3 text-start transition-colors hover:bg-hover"
				>
					<span className="h-8 w-0.5 shrink-0 rounded-full bg-primary" aria-hidden />
					<span className="min-w-0 flex-1">
						<span className="block text-xs font-medium text-link">
							{t('chat.pins.counter', { current: pos.current, total: pos.total })}
						</span>
						<span dir="auto" className="align-ui-start block truncate text-sm text-foreground">
							<EmojiText text={label(shown)} />
						</span>
					</span>
				</button>
				<Button
					type="button"
					variant="ghost"
					size="icon"
					onClick={() => setListOpen(true)}
					aria-label={t('chat.pins.all')}
					title={t('chat.pins.all')}
				>
					<IconListOrdered size={18} />
				</Button>
			</div>
			<PinnedList
				channel={channel}
				pins={pins}
				open={listOpen}
				onOpenChange={setListOpen}
				onJump={(id) => {
					setListOpen(false);
					onJump(id);
				}}
			/>
		</>
	);
});

interface PinnedListProps {
	channel: Channel;
	pins: DecryptedPin[];
	open: boolean;
	onOpenChange: (open: boolean) => void;
	onJump: (messageId: string) => void;
}

/** "All pinned messages": each pin with who pinned it, tap to jump, and unpin for people who may. */
export function PinnedList({ channel, pins, open, onOpenChange, onJump }: PinnedListProps) {
	const { t } = useTranslation();
	const { allowed, setPin } = usePinActions(channel);
	const label = usePinLabel();
	return (
		<ModalShell open={open} onOpenChange={onOpenChange} title={t('chat.pins.all')} size="md">
			{pins.length === 0 ? (
				<EmptyState illustration={EmptyPinsDoodle} surface="card" title={t('chat.pins.empty')} description={t('chat.pins.empty_hint')} />
			) : (
				<ul className="divide-y divide-border/50">
					{pins.map((p) => (
						<li key={p.message_id} className="flex items-center gap-2 px-4 py-2.5">
							<button
								type="button"
								onClick={() => onJump(p.message_id)}
								className="min-w-0 flex-1 rounded-md text-start transition-colors hover:bg-hover-popover"
							>
								<span dir="auto" className="align-ui-start block truncate text-sm text-foreground">
									<EmojiText text={label(p)} />
								</span>
								<span className="block truncate text-xs text-muted-foreground">
									{channel.member_names?.[p.message.sender_id] ?? t('chat.unknown_user')}
									{' · '}
									<bdi dir="ltr">{formatClockTime(p.message.sent_at)}</bdi>
								</span>
							</button>
							{allowed && (
								<Button
									type="button"
									variant="ghost"
									size="icon"
									onClick={() => void setPin(p.message_id, false)}
									aria-label={t('chat.pins.unpin')}
									title={t('chat.pins.unpin')}
								>
									<IconPinOff size={16} />
								</Button>
							)}
						</li>
					))}
				</ul>
			)}
		</ModalShell>
	);
}
