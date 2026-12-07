import { useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Loader2, Palette } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { StepUpDialog } from '@/domains/admin/components/step-up-dialog';
import { SettingsRow, SettingsSection } from '@/components/settings-group';
import { ImageEditor } from '@/components/ImageEditor';
import { ProfilePhotoViewerModal } from '@/components/ProfilePhotoViewerModal';
import { useAuthStore } from '@/store/store';
import { logger } from '@/utils/logger';
import { useAvatarGallery } from '../hooks/use-avatar-gallery';
import { usePasswordChange } from '../hooks/use-password-change';
import { useProfileForm } from '../hooks/use-profile-form';
import { BannerColorPicker } from './banner-color-picker';
import { ProfileAvatar, PhotoStrip } from './profile-photos';
import { StatusPicker } from './status-picker';

/** Largest profile photo accepted before cropping. */
const MAX_AVATAR_MB = 5;
const MAX_BIO_LENGTH = 190;
/** The bio box starts at three lines and grows with its text up to this height, then scrolls. */
const BIO_MAX_HEIGHT = 240;

/** Borderless input that sits inside a settings row: the row is the only box. */
const INLINE_INPUT =
	'min-w-0 flex-1 bg-transparent py-2 text-end text-sm text-foreground placeholder:text-muted-foreground focus-visible:outline-none';

/**
 * Settings "My account" page. One flat column (no card around the page): profile header (banner, avatar with the
 * name beside it, photos), grouped lists for the username, presence and bio, then password and account removal.
 */
export const AccountTab = () => {
	const { t } = useTranslation();
	const user = useAuthStore((s) => s.user);
	const deleteAccount = useAuthStore((s) => s.deleteAccount);

	const profile = useProfileForm();
	const photos = useAvatarGallery();
	const password = usePasswordChange();

	const [showColorPicker, setShowColorPicker] = useState(false);
	const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
	const [cropFile, setCropFile] = useState<File | null>(null);
	const [showCrop, setShowCrop] = useState(false);
	const [viewerIndex, setViewerIndex] = useState<number | null>(null);
	const fileInputRef = useRef<HTMLInputElement>(null);
	const bioRef = useRef<HTMLTextAreaElement>(null);

	// Auto-grow: measure the content, then size the box (three lines minimum via `rows`).
	useLayoutEffect(() => {
		const el = bioRef.current;
		if (!el) return;
		el.style.height = 'auto';
		el.style.height = `${Math.min(el.scrollHeight, BIO_MAX_HEIGHT)}px`;
	}, [profile.customMsg, user]);

	if (!user) return null;

	const handleFileChosen = (e: React.ChangeEvent<HTMLInputElement>) => {
		const file = e.target.files?.[0];
		e.target.value = '';
		if (!file) return;
		if (file.size > MAX_AVATAR_MB * 1024 * 1024) {
			toast.error(t('errors.image_too_large', { size: MAX_AVATAR_MB }));
			return;
		}
		setCropFile(file);
		setShowCrop(true);
	};

	const handleSave = async () => {
		if (await profile.save()) setShowColorPicker(false);
	};

	const handleReset = () => {
		profile.reset();
		setShowColorPicker(false);
	};

	// StepUpDialog keeps itself open and shows the server's message when the password is wrong.
	const handleDeleteAccount = async ({ password: currentPassword }: { password: string }) => {
		try {
			await deleteAccount(currentPassword);
		} catch (error) {
			logger.error('Failed to delete account', { error: String(error) });
			throw error;
		}
	};

	const openViewer = (index: number) => setViewerIndex(Math.max(0, index));
	const pickAvatar = () => fileInputRef.current?.click();

	return (
		<div className="mx-auto w-full max-w-[580px] space-y-6 pb-8 animate-in fade-in slide-in-from-right-4 rtl:slide-in-from-left-4 duration-300">
			<h2 className="text-2xl font-semibold tracking-tight text-foreground">{t('settings.my_account')}</h2>

			{/* Profile header: banner, avatar with the name beside it, extra photos. No card. */}
			<header className="space-y-3">
				<div>
					<button
						type="button"
						onClick={() => setShowColorPicker((v) => !v)}
						style={{ backgroundColor: profile.bannerColor || 'hsl(var(--primary))' }}
						className="relative flex h-20 w-full cursor-pointer select-none items-start justify-end rounded-xl p-2 transition-colors"
						title={t('settings.change_banner_color')}
						aria-label={t('settings.change_banner_color')}
					>
						<span className="flex items-center gap-1 rounded-md bg-overlay/40 px-2 py-0.5 text-[11px] font-semibold text-overlay-foreground transition hover:bg-overlay/60">
							<Palette size={12} />
							<span>{t('settings.banner_color')}</span>
						</span>
					</button>

					<div className="-mt-9 flex items-end gap-3 px-3">
						<ProfileAvatar
							userId={user.id}
							primaryId={user.avatar_id}
							isUploading={photos.isUploading}
							onPickFile={pickAvatar}
							onView={() => openViewer(photos.gallery.indexOf(user.avatar_id ?? ''))}
							onRemovePrimary={() => user.avatar_id && photos.remove(user.avatar_id)}
						/>
						<input
							type="file"
							ref={fileInputRef}
							className="hidden"
							accept="image/*,.svg"
							onChange={handleFileChosen}
						/>
						<div className="min-w-0 flex-1">
							<div dir="auto" className="truncate text-base font-bold leading-tight text-foreground">
								{user.username}
							</div>
							<bdi dir="ltr" className="block truncate text-xs text-muted-foreground">
								~{user.domain}
							</bdi>
						</div>
					</div>
				</div>

				{showColorPicker && (
					<BannerColorPicker
						value={profile.bannerColor}
						onChange={profile.setBannerColor}
						onClose={() => setShowColorPicker(false)}
					/>
				)}

				{photos.gallery.length >= 2 && (
					<PhotoStrip
						photos={photos.gallery}
						primaryId={user.avatar_id}
						onMakePrimary={photos.makePrimary}
						onView={openViewer}
						onDelete={photos.remove}
						onAdd={pickAvatar}
					/>
				)}
			</header>

			<SettingsSection>
				<SettingsRow>
					<label htmlFor="account-username" className="shrink-0 text-sm font-medium text-foreground">
						{t('settings.username')}
					</label>
					<input
						id="account-username"
						dir="auto"
						value={profile.username}
						onChange={(e) => profile.setUsername(e.target.value)}
						onKeyDown={(e) => e.key === 'Enter' && handleSave()}
						placeholder={t('account.username_placeholder')}
						className={INLINE_INPUT}
						aria-invalid={Boolean(profile.error)}
						aria-describedby={profile.error ? 'account-username-error' : undefined}
						autoComplete="username"
						autoCapitalize="off"
						autoCorrect="off"
						spellCheck={false}
					/>
				</SettingsRow>
				{profile.error && (
					<p id="account-username-error" role="alert" className="px-4 py-2 text-xs text-destructive">
						{profile.error}
					</p>
				)}
			</SettingsSection>

			<StatusPicker />

			<section className="space-y-2">
				<label htmlFor="account-bio" className="block px-1 text-[11px] font-bold uppercase tracking-wider text-muted-foreground">
					{t('settings.about_me')}
				</label>
				<div className="relative overflow-hidden rounded-xl bg-card focus-within:ring-1 focus-within:ring-ring">
					<textarea
						ref={bioRef}
						id="account-bio"
						dir="auto"
						rows={3}
						value={profile.customMsg}
						maxLength={MAX_BIO_LENGTH}
						onChange={(e) => profile.setCustomMsg(e.target.value)}
						onKeyDown={(e) => {
							if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') handleSave();
						}}
						placeholder={t('account.bio_placeholder')}
						className="block w-full resize-none bg-transparent px-4 pb-7 pt-3 text-sm leading-relaxed text-foreground placeholder:text-muted-foreground focus-visible:outline-none"
					/>
					<span
						dir="ltr"
						className="pointer-events-none absolute bottom-2 end-3 font-mono text-[10px] text-muted-foreground/70"
					>
						{profile.customMsg.length} / {MAX_BIO_LENGTH}
					</span>
				</div>
			</section>

			{profile.isDirty && (
				<div className="flex items-center justify-between gap-3 rounded-xl bg-accent/40 px-4 py-2.5 animate-in fade-in slide-in-from-top-1 duration-150">
					<span className="text-xs font-semibold text-foreground">{t('settings.unsaved_changes')}</span>
					<div className="flex items-center gap-2">
						<Button variant="ghost" size="sm" onClick={handleReset} disabled={profile.isSaving} className="h-8 px-3 text-xs font-semibold">
							{t('settings.reset')}
						</Button>
						<Button size="sm" onClick={handleSave} disabled={profile.isSaving} className="h-8 gap-1.5 px-4 text-xs font-bold">
							{profile.isSaving ? (
								<>
									<Loader2 size={13} className="animate-spin" />
									<span>{t('account.saving')}</span>
								</>
							) : (
								<span>{t('settings.save_changes')}</span>
							)}
						</Button>
					</div>
				</div>
			)}

			{/* Password */}
			<SettingsSection label={t('settings.password_change')}>
				<SettingsRow>
					<label htmlFor="account-old-password" className="shrink-0 text-sm font-medium text-foreground">
						{t('account.current_password')}
					</label>
					<input
						id="account-old-password"
						type="password"
						value={password.oldPassword}
						onChange={(e) => password.setOldPassword(e.target.value)}
						placeholder={t('account.enter_current_password')}
						className={INLINE_INPUT}
						autoComplete="current-password"
					/>
				</SettingsRow>
				<SettingsRow>
					<label htmlFor="account-new-password" className="shrink-0 text-sm font-medium text-foreground">
						{t('settings.new_password')}
					</label>
					<input
						id="account-new-password"
						type="password"
						value={password.newPassword}
						onChange={(e) => password.setNewPassword(e.target.value)}
						placeholder={t('account.enter_new_password')}
						className={INLINE_INPUT}
						aria-invalid={Boolean(password.error)}
						aria-describedby={password.error ? 'account-password-error' : undefined}
						autoComplete="new-password"
					/>
				</SettingsRow>
				{password.error && (
					<p id="account-password-error" role="alert" className="px-4 py-2 text-xs text-destructive">
						{password.error}
					</p>
				)}
				<SettingsRow className="justify-end">
					<Button
						onClick={password.submit}
						disabled={password.isUpdating || !password.newPassword || !password.oldPassword}
						className="h-9 px-4 text-xs font-bold"
					>
						{password.isUpdating ? <Loader2 size={16} className="animate-spin" /> : t('settings.update_password')}
					</Button>
				</SettingsRow>
			</SettingsSection>

			{/* Account removal */}
			<SettingsSection label={t('settings.account_removal')} destructive>
				<div className="flex flex-col items-start gap-3 px-4 py-3">
					<p className="text-xs leading-relaxed text-muted-foreground">{t('settings.delete_description')}</p>
					<Button variant="destructive" className="h-9 px-6 font-semibold" onClick={() => setShowDeleteConfirm(true)}>
						{t('settings.delete_account')}
					</Button>
				</div>
			</SettingsSection>
			<StepUpDialog
				open={showDeleteConfirm}
				onOpenChange={setShowDeleteConfirm}
				title={t('account.delete_title')}
				description={t('account.delete_message')}
				confirmLabel={t('account.delete_title')}
				destructive
				onSubmit={handleDeleteAccount}
			/>

			<ImageEditor
				open={showCrop}
				onOpenChange={setShowCrop}
				file={cropFile}
				onSave={photos.upload}
				aspectRatio={1}
				circularCrop={true}
				maxSizeMB={MAX_AVATAR_MB}
			/>

			<ProfilePhotoViewerModal
				open={viewerIndex !== null}
				onOpenChange={(open) => !open && setViewerIndex(null)}
				photos={photos.gallery}
				initialIndex={viewerIndex ?? 0}
				username={user.username}
			/>
		</div>
	);
};

export default AccountTab;
