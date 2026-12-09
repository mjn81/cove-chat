import { Fragment, useRef, type KeyboardEvent, type MouseEvent as ReactMouseEvent, type ReactElement, type ReactNode } from 'react';
import { IconPlus } from '@cove/icons';
import { useTranslation } from 'react-i18next';

import {
	ContextMenu,
	ContextMenuContent,
	ContextMenuItem,
	ContextMenuSeparator,
	ContextMenuTrigger,
} from '@/components/ui/context-menu';
import { Emoji } from '@/domains/emoji/components/emoji';
import { cn } from '@/lib/utils';
import { QUICK_REACTIONS } from '@/domains/reactions/utils/reactions';

/** One row of the message menu. */
export interface MessageMenuAction {
	id: string;
	label: string;
	icon: ReactNode;
	onSelect: () => void;
	/** Destructive actions (delete, report) are drawn in the destructive colour. */
	tone?: 'danger';
}

/** The quick-reaction strip at the top of the menu. */
export interface MessageMenuReact {
	/** The emoji I already reacted with, drawn selected. */
	current?: string;
	onPick: (emoji: string) => void;
	/** Opens the full emoji picker at the point where the menu was opened. */
	onMore: (point: { x: number; y: number }) => void;
}

interface MessageContextMenuProps {
	/** The message row. It must be a single DOM element that forwards props (a div). */
	children: ReactElement;
	actions: MessageMenuAction[];
	react?: MessageMenuReact;
	/** Called when the menu is about to open, with the right-clicked or long-pressed target (to find a link in it). */
	onOpen?: (target: EventTarget | null) => void;
	disabled?: boolean;
}

/** Moves focus between the buttons of the quick strip with the left and right arrows (mirrored in RTL). */
function stripArrows(e: KeyboardEvent<HTMLElement>) {
	if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
	const items = Array.from(e.currentTarget.querySelectorAll<HTMLElement>('[role="menuitem"]'));
	const at = items.indexOf(document.activeElement as HTMLElement);
	if (at < 0) return;
	const rtl = document.documentElement.dir === 'rtl';
	const step = (e.key === 'ArrowRight') !== rtl ? 1 : -1;
	e.preventDefault();
	e.stopPropagation();
	items[(at + step + items.length) % items.length].focus();
}

/**
 * Keeps the menu inside the viewport. Radix places a context menu beside the pointer and can only flip, not slide, on
 * that axis, so on a phone a 240px card at the middle of the screen would hang off one edge. The slide is applied with
 * the individual `translate` property on the card itself, which does not clash with the positioner's `transform`.
 */
function keepInView(card: HTMLElement | null) {
	if (!card) return;
	card.style.translate = '0 0';
	const r = card.getBoundingClientRect();
	const margin = 8;
	const vw = document.documentElement.clientWidth;
	let dx = 0;
	if (r.left < margin) dx = margin - r.left;
	else if (r.right > vw - margin) dx = vw - margin - r.right;
	card.style.translate = dx ? `${dx}px 0` : '0 0';
}

const ITEM = 'cursor-pointer gap-3 rounded-md px-3 py-2 text-[14px]';

/**
 * Telegram-style message menu: right-click, long-press, the Menu key or Shift+F10 opens a card with a strip of quick
 * reactions on top and every action of the message below it. Radix supplies the menu semantics (role="menu", arrow
 * keys, Home/End, typeahead, Esc, focus return); touch long-press is Radix's too and cancels when the finger moves, so
 * it never competes with the swipe gestures.
 */
export function MessageContextMenu({ children, actions, react, onOpen, disabled }: MessageContextMenuProps) {
	const { t } = useTranslation();
	const point = useRef({ x: 0, y: 0 });
	const card = useRef<HTMLDivElement>(null);
	const dir = document.documentElement.dir === 'rtl' ? 'rtl' : 'ltr';

	return (
		<ContextMenu
			dir={dir}
			onOpenChange={(open) => {
				// Once the positioner has placed the card (after layout), slide it into view if it overhangs.
				if (open) requestAnimationFrame(() => requestAnimationFrame(() => keepInView(card.current)));
			}}
		>
			<ContextMenuTrigger
				asChild
				disabled={disabled}
				onContextMenuCapture={(e: ReactMouseEvent) => {
					point.current = { x: e.clientX, y: e.clientY };
					onOpen?.(e.target);
				}}
			>
				{children}
			</ContextMenuTrigger>
			<ContextMenuContent
				ref={card}
				aria-label={t('chat.menu.label')}
				collisionPadding={8}
				data-testid="message-menu"
				className="w-60 rounded-2xl border-border/60 bg-popover/95 p-1.5 shadow-xl backdrop-blur-md"
				// Keep focus handling inside the menu: the row that opened it gets focus back on close (Radix).
				onClick={(e) => e.stopPropagation()}
			>
				{react && (
					<>
						<div
							role="group"
							aria-label={t('chat.menu.quick_reactions')}
							className="flex items-center justify-between px-0.5 pb-1"
							onKeyDown={stripArrows}
						>
							{QUICK_REACTIONS.map((emoji) => {
								const mine = react.current === emoji;
								return (
									<ContextMenuItem
										key={emoji}
										aria-label={t('chat.menu.react_with', { emoji })}
										aria-current={mine ? 'true' : undefined}
										data-mine={mine ? 'true' : undefined}
										onSelect={() => react.onPick(emoji)}
										className={cn(
											'h-9 w-9 justify-center rounded-full p-0 transition-transform hover:scale-110 focus:scale-110',
											mine && 'bg-primary/20 ring-1 ring-primary/40',
										)}
									>
										<Emoji char={emoji} size={24} />
									</ContextMenuItem>
								);
							})}
							<ContextMenuItem
								aria-label={t('chat.reactions.more')}
								title={t('chat.reactions.more')}
								onSelect={() => react.onMore(point.current)}
								className="h-9 w-9 justify-center rounded-full p-0 text-muted-foreground"
							>
								<IconPlus size={18} aria-hidden />
							</ContextMenuItem>
						</div>
						<ContextMenuSeparator className="mx-1" />
					</>
				)}
				{actions.map((a, i) => (
					<Fragment key={a.id}>
						{a.tone === 'danger' && actions[i - 1]?.tone !== 'danger' && i > 0 && <ContextMenuSeparator className="mx-1" />}
						<ContextMenuItem
							onSelect={a.onSelect}
							data-testid={`menu-${a.id}`}
							className={cn(ITEM, a.tone === 'danger' && 'text-destructive focus:bg-destructive/10 focus:text-destructive')}
						>
							<span className="flex h-4 w-4 shrink-0 items-center justify-center" aria-hidden>
								{a.icon}
							</span>
							<span className="truncate">{a.label}</span>
						</ContextMenuItem>
					</Fragment>
				))}
			</ContextMenuContent>
		</ContextMenu>
	);
}
