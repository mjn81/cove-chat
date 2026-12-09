import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { IconChevronDown, IconChevronUp, IconClose, IconLoader } from '@cove/icons';

import { SearchField } from '@/components/ui/search-field';
import { cn } from '@/lib/utils';
import type { SearchFilters } from '@/lib/history-filter';
import type { Channel } from '@/types/api';
import { ChatSearchFilters } from './ChatSearchFilters';

interface Props {
	channel: Channel;
	filters: SearchFilters;
	onFiltersChange: (next: SearchFilters) => void;
	/** Number of matches, and the 0-based one the user is on. */
	total: number;
	position: number;
	/** Whether anything is typed or picked (before that there is no count to show). */
	active: boolean;
	scanning: boolean;
	/** Moves to the next older (1) or newer (-1) match and scrolls the chat to it. */
	onStep: (direction: 1 | -1) => void;
	onClose: () => void;
	/** Changes to focus and select the field again (Ctrl/Cmd+F while it is already open). */
	focusTick?: number;
	className?: string;
}

const ICON_BUTTON =
	'flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/60 disabled:pointer-events-none disabled:opacity-40';

/**
 * The in-chat search as it sits in the chat header: one slim field, a "3 of 12" counter with up and down arrows, the
 * filter popover and a close button. Enter / Shift+Enter and the arrow keys step through the matches, Escape closes.
 * Up goes to the next older match, like Telegram.
 */
export function ChatSearchBar({ channel, filters, onFiltersChange, total, position, active, scanning, onStep, onClose, focusTick = 0, className }: Props) {
	const { t } = useTranslation();
	const input = useRef<HTMLInputElement>(null);

	// Opening search by any route focuses the field. A second try shortly after covers a focus that something else
	// (the button that was clicked, the composer) takes back while the header re-lays out.
	useEffect(() => {
		const focus = () => {
			const el = input.current;
			if (el && document.activeElement !== el) {
				el.focus();
				el.select();
			}
		};
		focus();
		const retry = window.setTimeout(focus, 80);
		return () => window.clearTimeout(retry);
	}, [focusTick]);

	// Escape closes the search from anywhere in the chat, except while a popover or dialog is open (it takes the key)
	// or while typing in another field such as the composer (where Escape means cancelling a reply or edit).
	useEffect(() => {
		const onEscape = (e: KeyboardEvent) => {
			if (e.key !== 'Escape' || e.defaultPrevented || e.target === input.current) return;
			const t = e.target as HTMLElement | null;
			if (t && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName))) return;
			if (document.querySelector('[role="dialog"],[role="listbox"],[data-radix-popper-content-wrapper]')) return;
			onClose();
		};
		window.addEventListener('keydown', onEscape);
		return () => window.removeEventListener('keydown', onEscape);
	}, [onClose]);

	const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
		if (e.nativeEvent.isComposing) return;
		if (e.key === 'Escape') {
			e.preventDefault();
			onClose();
		} else if (e.key === 'Enter') {
			e.preventDefault();
			onStep(e.shiftKey ? -1 : 1);
		} else if (e.key === 'ArrowUp' || e.key === 'ArrowDown') {
			e.preventDefault();
			onStep(e.key === 'ArrowUp' ? 1 : -1);
		}
	};

	const counter = !active ? null : scanning && total === 0 ? (
		<IconLoader className="h-3.5 w-3.5 animate-spin" aria-label={t('chat_search.scanning')} />
	) : total === 0 ? (
		t('chat_search.none')
	) : (
		<bdi>{t('chat_search.position', { current: position + 1, total })}</bdi>
	);

	return (
		<div className={cn('flex w-full min-w-0 items-center gap-0.5', className)} role="search" data-testid="chat-search-bar">
			<SearchField
				ref={input}
				autoFocus
				value={filters.query}
				onValueChange={(query) => onFiltersChange({ ...filters, query })}
				onKeyDown={onKeyDown}
				placeholder={t('topbar.search_placeholder')}
				aria-label={t('topbar.search')}
				clearLabel={t('common.clear')}
				className="min-w-0 flex-1"
			/>
			<span
				className="min-w-9 shrink-0 whitespace-nowrap px-1.5 text-center text-xs tabular-nums text-muted-foreground"
				aria-live="polite"
				data-testid="chat-search-counter"
			>
				{counter}
			</span>
			<button type="button" className={ICON_BUTTON} onClick={() => onStep(1)} disabled={total === 0} aria-label={t('chat_search.previous')} title={t('chat_search.previous')}>
				<IconChevronUp className="h-5 w-5" aria-hidden />
			</button>
			<button type="button" className={ICON_BUTTON} onClick={() => onStep(-1)} disabled={total === 0} aria-label={t('chat_search.next')} title={t('chat_search.next')}>
				<IconChevronDown className="h-5 w-5" aria-hidden />
			</button>
			<ChatSearchFilters channel={channel} filters={filters} onFiltersChange={onFiltersChange} />
			<button type="button" className={ICON_BUTTON} onClick={onClose} aria-label={t('common.close')} title={t('common.close')}>
				<IconClose className="h-5 w-5" aria-hidden />
			</button>
		</div>
	);
}
