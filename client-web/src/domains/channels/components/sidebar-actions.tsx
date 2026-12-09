import { useTranslation } from 'react-i18next';
import { IconLink, IconPlus, IconSearch } from '@cove/icons';

import { IconButton } from '@/components/icon-button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { searchFieldClass } from '@/components/ui/search-field';
import { cn } from '@/lib/utils';
import { isMac } from '@/utils/wails';

interface SidebarActionsProps {
	isCollapsed: boolean;
	onOpenSearch: () => void;
	onNewConversation: () => void;
	onJoinWithLink: () => void;
}

/** Search launcher (Ctrl/Cmd+K) and "new conversation" button under the sidebar header. */
export const SidebarActions = ({
	isCollapsed,
	onOpenSearch,
	onNewConversation,
	onJoinWithLink,
}: SidebarActionsProps) => {
	const { t } = useTranslation();
	/** The "+" button: a menu with a new conversation and joining by invite link. */
	const plusMenu = (iconClass: string) => (
		<DropdownMenu>
			<DropdownMenuTrigger asChild>
				<IconButton label={t('sidebar.new_conversation')}>
					<IconPlus className={iconClass} />
				</IconButton>
			</DropdownMenuTrigger>
			<DropdownMenuContent align="end">
				<DropdownMenuItem onSelect={onNewConversation}>
					<IconPlus className="me-2 h-4 w-4" />
					{t('sidebar.new_conversation')}
				</DropdownMenuItem>
				<DropdownMenuItem onSelect={onJoinWithLink}>
					<IconLink className="me-2 h-4 w-4" />
					{t('sidebar.join_with_link')}
				</DropdownMenuItem>
			</DropdownMenuContent>
		</DropdownMenu>
	);
	const shortcut = isMac() ? '⌘K' : 'Ctrl+K';

	if (isCollapsed) {
		return (
			<div className="flex w-full shrink-0 flex-col items-center gap-1.5 border-b border-border/40 px-2 py-2.5">
				<TooltipProvider delayDuration={0}>
					<Tooltip>
						<TooltipTrigger asChild>
							<IconButton label={t('sidebar.search_tooltip', { shortcut })} onClick={onOpenSearch}>
								<IconSearch className="h-4 w-4" />
							</IconButton>
						</TooltipTrigger>
						<TooltipContent side="right" className="font-bold">
							{t('sidebar.search_tooltip', { shortcut })}
						</TooltipContent>
					</Tooltip>
					{plusMenu('h-4 w-4')}
				</TooltipProvider>
			</div>
		);
	}

	return (
		<div className="flex w-full min-w-0 shrink-0 items-center gap-1.5 px-2.5 pb-2 pt-2.5">
			<button
				type="button"
				onClick={onOpenSearch}
				className={cn(searchFieldClass, 'group flex-1 cursor-pointer select-none overflow-hidden text-muted-foreground hover:bg-accent hover:text-foreground')}
				title={t('sidebar.search_title', { shortcut })}
			>
				<IconSearch className="h-4 w-4 shrink-0 text-muted-foreground transition-colors group-hover:text-foreground" />
				<span className="min-w-0 flex-1 truncate text-start text-sm">{t('sidebar.search_short')}</span>
				<kbd
					dir="ltr"
					className="pointer-events-none hidden h-5 shrink-0 select-none items-center gap-0.5 rounded border border-border/60 bg-muted px-1.5 font-mono text-[10px] font-medium text-muted-foreground lg:inline-flex"
				>
					<span className="text-xs leading-none">{isMac() ? '⌘' : 'Ctrl'}</span>
					<span className="leading-none">K</span>
				</kbd>
			</button>
			{plusMenu('h-4 w-4 shrink-0')}
		</div>
	);
};
