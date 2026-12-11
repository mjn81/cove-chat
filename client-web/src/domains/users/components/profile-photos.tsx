import { useTranslation } from 'react-i18next';
import { IconCamera, IconLoader, IconMaximize2, IconPlus, IconTrash } from '@cove-suite/icons';

import { Avatar } from '@/components/Avatar';
import { getFileUrl } from '@/api/client';
import { cn } from '@/lib/utils';
import { MAX_AVATARS } from '../utils/avatar-gallery';

interface ProfileAvatarProps {
	userId: string;
	primaryId?: string;
	isUploading: boolean;
	onPickFile: () => void;
	onView: () => void;
	onRemovePrimary: () => void;
}

/** Large profile avatar with change / view-fullscreen / remove buttons. */
export const ProfileAvatar = ({
	userId,
	primaryId,
	isUploading,
	onPickFile,
	onView,
	onRemovePrimary,
}: ProfileAvatarProps) => {
	const { t } = useTranslation();

	return (
		<div className="group relative">
			{/* The avatar itself is the "change photo" target; nothing is drawn over the picture. */}
			<button
				type="button"
				onClick={onPickFile}
				className="relative flex h-20 w-20 cursor-pointer items-center justify-center overflow-hidden rounded-full border-[3px] border-card bg-background outline-none focus-visible:ring-2 focus-visible:ring-ring"
				title={t('account.change_avatar')}
				aria-label={t('account.change_avatar')}
			>
				<Avatar userId={userId} avatarId={primaryId} size={74} />
				{isUploading && (
					<span className="absolute inset-0 z-10 flex items-center justify-center rounded-full bg-overlay/60">
						<IconLoader size={24} className="animate-spin text-overlay-foreground" />
					</span>
				)}
			</button>
			{/* Small round camera badge at the bottom-end corner, with the same cut-out ring. */}
			<span
				aria-hidden="true"
				className="pointer-events-none absolute -bottom-0.5 -end-0.5 z-20 flex h-7 w-7 items-center justify-center rounded-full border-[3px] border-card bg-secondary text-foreground"
			>
				<IconCamera size={13} />
			</span>
			{primaryId && (
				<>
					<button
						type="button"
						onClick={onView}
						className="absolute -end-1 -top-1 z-30 cursor-pointer rounded-full border-2 border-card bg-overlay/70 p-1 text-overlay-foreground hover:bg-overlay/90 opacity-0 transition focus-visible:opacity-100 group-focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100"
						title={t('account.view_fullscreen')}
						aria-label={t('account.view_fullscreen')}
					>
						<IconMaximize2 size={10} />
					</button>
					<button
						type="button"
						onClick={onRemovePrimary}
						className="absolute -start-1 -top-1 z-30 cursor-pointer rounded-full border-2 border-card bg-destructive p-1 text-destructive-foreground hover:bg-destructive/90 opacity-0 transition focus-visible:opacity-100 group-focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100"
						title={t('account.remove_photo')}
						aria-label={t('account.remove_photo')}
					>
						<IconTrash size={10} />
					</button>
				</>
			)}
		</div>
	);
};

interface PhotoStripProps {
	photos: string[];
	primaryId?: string;
	onMakePrimary: (id: string) => void;
	onView: (index: number) => void;
	onDelete: (id: string) => void;
	onAdd: () => void;
}

/**
 * Compact row of the account's photos (small thumbnails, no frame of its own): tap one to make it primary, hover
 * for view/delete. The "+" tile follows only while there is room, and the helper only shows when there is more
 * than one photo to choose from. The page renders this only when the avatar is not the only photo.
 */
export const PhotoStrip = ({ photos, primaryId, onMakePrimary, onView, onDelete, onAdd }: PhotoStripProps) => {
	const { t } = useTranslation();

	return (
		<div className="flex flex-col gap-1.5">
			<div className="flex flex-wrap items-center gap-2" role="group" aria-label={t('account.photos_count', { count: photos.length, max: MAX_AVATARS })}>
				{photos.map((id, idx) => {
					const isPrimary = id === primaryId;
					return (
						<div
							key={id || idx}
							onClick={() => onMakePrimary(id)}
							className={cn(
								'group/photo relative h-10 w-10 cursor-pointer overflow-hidden rounded-full border-2 transition-all',
								isPrimary
									? 'border-primary'
									: 'border-border/60 opacity-75 hover:border-border hover:opacity-100',
							)}
							title={isPrimary ? t('account.current_primary') : t('account.set_primary')}
						>
							<img src={getFileUrl(id)} alt={t('account.avatar_alt')} className="h-full w-full object-cover" />
							<button
								type="button"
								onClick={(e) => {
									e.stopPropagation();
									onView(idx);
								}}
								className="absolute start-0 top-0 z-10 cursor-pointer rounded-full bg-overlay/70 p-0.5 text-overlay-foreground opacity-0 transition hover:bg-overlay/90 group-hover/photo:opacity-100 focus-visible:opacity-100"
								title={t('account.view_fullscreen')}
								aria-label={t('account.view_fullscreen')}
							>
								<IconMaximize2 size={9} />
							</button>
							<button
								type="button"
								onClick={(e) => {
									e.stopPropagation();
									onDelete(id);
								}}
								className="absolute end-0 top-0 z-10 cursor-pointer rounded-full bg-overlay/70 p-0.5 text-overlay-foreground opacity-0 transition hover:bg-destructive group-hover/photo:opacity-100 focus-visible:opacity-100"
								title={t('account.delete_photo')}
								aria-label={t('account.delete_photo')}
							>
								<IconTrash size={9} />
							</button>
						</div>
					);
				})}

				{photos.length < MAX_AVATARS && (
					<button
						type="button"
						onClick={onAdd}
						className="flex h-10 w-10 cursor-pointer items-center justify-center rounded-full border-2 border-dashed border-border/80 text-muted-foreground transition hover:border-primary hover:text-link"
						title={t('account.add_photo', { max: MAX_AVATARS })}
						aria-label={t('account.add_photo', { max: MAX_AVATARS })}
					>
						<IconPlus size={16} />
					</button>
				)}
			</div>
			{photos.length >= 2 && <span className="text-[11px] text-muted-foreground">{t('account.click_primary')}</span>}
		</div>
	);
};
