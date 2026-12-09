import { useTranslation } from 'react-i18next';
import { IconCalendarClock, IconFileText, IconImage, IconMusic, IconPlus, IconPoll } from '@cove/icons';

import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { cn } from '@/lib/utils';
import type { UploadMode } from '@/hooks/use-file-picker';



interface AttachMenuProps {
	compact: boolean;
	disabled?: boolean;
	onPick: (mode: UploadMode) => void;
	/** Opens the "Create poll" dialog; the entry is hidden when missing (a chat that cannot take polls). */
	onPoll?: () => void;
	/** Opens "Schedule message" for the typed text; the entry is hidden when missing (a chat that cannot schedule). */
	onSchedule?: () => void;
	/** Nothing typed yet (or attachments are waiting): the entry shows but cannot be picked. */
	scheduleDisabled?: boolean;
}

/** "+" button with the photo/video, audio and document choices. */
export const AttachMenu = ({ compact, disabled, onPick, onPoll, onSchedule, scheduleDisabled }: AttachMenuProps) => {
	const { t } = useTranslation();
	const itemClass = 'flex cursor-pointer items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium';

	return (
		<DropdownMenu>
			<DropdownMenuTrigger asChild>
				<button
					type="button"
					disabled={disabled}
					className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-full text-muted-foreground transition hover:bg-hover hover:text-foreground focus:outline-none disabled:cursor-not-allowed disabled:opacity-40"
					title={t('composer.add_attachment')}
					aria-label={t('composer.add_attachment')}
				>
					<IconPlus
						className={cn(
							'rounded-full bg-muted-foreground/10 p-1 hover:bg-muted-foreground/20',
							compact ? 'h-5 w-5' : 'h-6 w-6',
						)}
					/>
				</button>
			</DropdownMenuTrigger>
			<DropdownMenuContent
				align="start"
				side="top"
				sideOffset={8}
				className="w-44 rounded-xl border-border bg-popover p-1"
			>
				<DropdownMenuItem onClick={() => onPick('media')} className={itemClass}>
					<IconImage size={16} className="text-primary" />
					<span>{t('composer.photo_video')}</span>
				</DropdownMenuItem>
				<DropdownMenuItem onClick={() => onPick('audio')} className={itemClass}>
					<IconMusic size={16} className="text-primary" />
					<span>{t('composer.audio')}</span>
				</DropdownMenuItem>
				<DropdownMenuItem onClick={() => onPick('file')} className={itemClass}>
					<IconFileText size={16} className="text-primary" />
					<span>{t('composer.document')}</span>
				</DropdownMenuItem>
				{onPoll && (
					<DropdownMenuItem onClick={onPoll} className={itemClass}>
						<IconPoll size={16} className="text-primary" />
						<span>{t('poll.create')}</span>
					</DropdownMenuItem>
				)}
				{onSchedule && (
					<DropdownMenuItem onClick={onSchedule} disabled={scheduleDisabled} className={itemClass}>
						<IconCalendarClock size={16} className="text-primary" />
						<span>{t('scheduled.schedule')}</span>
					</DropdownMenuItem>
				)}
			</DropdownMenuContent>
		</DropdownMenu>
	);
};
