import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Shield, Users, MessageSquare, UserPlus, Check, Loader2, ChevronDown } from 'lucide-react';
import { useAuthStore } from '@/store/store';
import { isWails } from '@/utils/wails';
import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { useLinkPreviewSettings } from '@/domains/messages/store/link-preview-settings.store';
import { SwitchRow } from '@/components/setting-row';
import { DevicesSection } from '@/domains/users/components/devices-section';
import { PasscodeSection } from '@/domains/security/components/passcode-section';
import {
	DropdownMenu,
	DropdownMenuTrigger,
	DropdownMenuContent,
	DropdownMenuRadioGroup,
	DropdownMenuRadioItem,
} from '@/components/ui/dropdown-menu';

export const PrivacyTab = () => {
	const { t } = useTranslation();
	const user = useAuthStore((state) => state.user);
	const updateUser = useAuthStore((state) => state.updateUser);
	const { data: serverInfo } = useGetServerInfo();
	const serverFetch = serverInfo?.link_preview === true;
	const linkPreviews = useLinkPreviewSettings((s) => s.enabled);
	const setLinkPreviews = useLinkPreviewSettings((s) => s.setEnabled);

	const [allowChannelAdds, setAllowChannelAdds] = useState<'everyone' | 'friends' | 'nobody'>(
		user?.allow_channel_adds || 'everyone',
	);
	const [dmPermission, setDmPermission] = useState<'everyone' | 'friends' | 'nobody'>(
		user?.dm_permission || 'everyone',
	);
	const [friendRequestPermission, setFriendRequestPermission] = useState<'everyone' | 'nobody'>(
		user?.friend_request_permission || 'everyone',
	);

	const [isSaving, setIsSaving] = useState(false);
	const [savedRecently, setSavedRecently] = useState(false);

	const handleSave = async (updates: {
		allow_channel_adds?: 'everyone' | 'friends' | 'nobody';
		dm_permission?: 'everyone' | 'friends' | 'nobody';
		friend_request_permission?: 'everyone' | 'nobody';
		send_typing_indicators?: boolean;
		send_read_receipts?: boolean;
	}) => {
		setIsSaving(true);
		try {
			await updateUser(updates);
			setSavedRecently(true);
			setTimeout(() => setSavedRecently(false), 2000);
		} catch (err) {
			console.error('Failed to update privacy settings', err);
		} finally {
			setIsSaving(false);
		}
	};

	const channelAddLabels: Record<'everyone' | 'friends' | 'nobody', string> = {
		everyone: t('privacy.add_everyone'),
		friends: t('privacy.add_friends'),
		nobody: t('privacy.add_nobody'),
	};

	const dmPermissionLabels: Record<'everyone' | 'friends' | 'nobody', string> = {
		everyone: t('privacy.dm_everyone'),
		friends: t('privacy.dm_friends'),
		nobody: t('privacy.dm_nobody'),
	};

	const friendRequestLabels: Record<'everyone' | 'nobody', string> = {
		everyone: t('privacy.friend_everyone'),
		nobody: t('privacy.friend_nobody'),
	};

	return (
		<div className="w-full max-w-[560px] mx-auto animate-in fade-in slide-in-from-right-4 duration-300 pb-8">
			<div className="flex items-center justify-between mb-6">
				<div className="flex items-center gap-2.5">
					<div className="w-9 h-9 rounded-xl bg-primary/10 border border-primary/20 flex items-center justify-center text-primary">
						<Shield size={20} />
					</div>
					<div>
						<h2 className="text-xl font-bold text-foreground">
							{t('settings.privacy')}
						</h2>
						<p className="text-xs text-muted-foreground">
							{t('privacy.subtitle')}
						</p>
					</div>
				</div>

				{savedRecently && (
					<div className="flex items-center gap-1.5 text-success bg-success/10 border border-success/30 px-3 py-1 rounded-full text-xs font-medium animate-in fade-in zoom-in-95">
						<Check size={14} />
						<span>{t('privacy.saved')}</span>
					</div>
				)}
				{isSaving && (
					<div className="flex items-center gap-1.5 text-muted-foreground text-xs font-medium">
						<Loader2 size={14} className="animate-spin text-primary" />
						<span>{t('privacy.saving')}</span>
					</div>
				)}
			</div>

			<div className="flex flex-col gap-6">
				{/* 1. Channel Add Permissions */}
				<div className="bg-card/60 border border-border/70 rounded-2xl p-5 shadow-sm hover:border-border transition flex flex-col gap-3">
					<div className="flex items-start gap-3">
						<div className="w-8 h-8 rounded-lg bg-primary/10 text-primary flex items-center justify-center shrink-0 mt-0.5">
							<Users size={18} />
						</div>
						<div className="flex-1">
							<span className="text-sm font-bold text-foreground block">
								{t('privacy.who_add')}
							</span>
							<p className="text-xs text-muted-foreground mt-0.5 leading-relaxed">
								{t('privacy.add_hint')}
							</p>
						</div>
					</div>

					<div className="mt-1">
						<DropdownMenu>
							<DropdownMenuTrigger asChild>
								<button
									type="button"
									className="w-full bg-secondary/80 border border-border/80 hover:border-primary/60 text-foreground text-sm rounded-xl px-3.5 py-2.5 outline-none transition cursor-pointer font-medium flex items-center justify-between"
								>
									<span className="truncate">{channelAddLabels[allowChannelAdds]}</span>
									<ChevronDown size={16} className="text-muted-foreground ms-2 shrink-0" />
								</button>
							</DropdownMenuTrigger>
							<DropdownMenuContent className="w-[--radix-dropdown-menu-trigger-width] bg-popover border-border text-foreground p-1 rounded-xl shadow-xl z-50">
								<DropdownMenuRadioGroup
									value={allowChannelAdds}
									onValueChange={(val) => {
										const typed = val as 'everyone' | 'friends' | 'nobody';
										setAllowChannelAdds(typed);
										handleSave({ allow_channel_adds: typed });
									}}
								>
									<DropdownMenuRadioItem value="everyone" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.add_everyone')}
									</DropdownMenuRadioItem>
									<DropdownMenuRadioItem value="friends" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.add_friends')}
									</DropdownMenuRadioItem>
									<DropdownMenuRadioItem value="nobody" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.add_nobody')}
									</DropdownMenuRadioItem>
								</DropdownMenuRadioGroup>
							</DropdownMenuContent>
						</DropdownMenu>
					</div>
				</div>

				{/* 2. Direct Message Permissions */}
				<div className="bg-card/60 border border-border/70 rounded-2xl p-5 shadow-sm hover:border-border transition flex flex-col gap-3">
					<div className="flex items-start gap-3">
						<div className="w-8 h-8 rounded-lg bg-success/10 text-success flex items-center justify-center shrink-0 mt-0.5">
							<MessageSquare size={18} />
						</div>
						<div className="flex-1">
							<span className="text-sm font-bold text-foreground block">
								{t('privacy.who_dm')}
							</span>
							<p className="text-xs text-muted-foreground mt-0.5 leading-relaxed">
								{t('privacy.dm_hint')}
							</p>
						</div>
					</div>

					<div className="mt-1">
						<DropdownMenu>
							<DropdownMenuTrigger asChild>
								<button
									type="button"
									className="w-full bg-secondary/80 border border-border/80 hover:border-primary/60 text-foreground text-sm rounded-xl px-3.5 py-2.5 outline-none transition cursor-pointer font-medium flex items-center justify-between"
								>
									<span className="truncate">{dmPermissionLabels[dmPermission]}</span>
									<ChevronDown size={16} className="text-muted-foreground ms-2 shrink-0" />
								</button>
							</DropdownMenuTrigger>
							<DropdownMenuContent className="w-[--radix-dropdown-menu-trigger-width] bg-popover border-border text-foreground p-1 rounded-xl shadow-xl z-50">
								<DropdownMenuRadioGroup
									value={dmPermission}
									onValueChange={(val) => {
										const typed = val as 'everyone' | 'friends' | 'nobody';
										setDmPermission(typed);
										handleSave({ dm_permission: typed });
									}}
								>
									<DropdownMenuRadioItem value="everyone" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.dm_everyone')}
									</DropdownMenuRadioItem>
									<DropdownMenuRadioItem value="friends" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.dm_friends')}
									</DropdownMenuRadioItem>
									<DropdownMenuRadioItem value="nobody" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.dm_nobody')}
									</DropdownMenuRadioItem>
								</DropdownMenuRadioGroup>
							</DropdownMenuContent>
						</DropdownMenu>
					</div>
				</div>

				{/* 3. Friend Request Permissions */}
				<div className="bg-card/60 border border-border/70 rounded-2xl p-5 shadow-sm hover:border-border transition flex flex-col gap-3">
					<div className="flex items-start gap-3">
						<div className="w-8 h-8 rounded-lg bg-primary/10 text-primary flex items-center justify-center shrink-0 mt-0.5">
							<UserPlus size={18} />
						</div>
						<div className="flex-1">
							<span className="text-sm font-bold text-foreground block">
								{t('privacy.who_friend')}
							</span>
							<p className="text-xs text-muted-foreground mt-0.5 leading-relaxed">
								{t('privacy.friend_hint')}
							</p>
						</div>
					</div>

					<div className="mt-1">
						<DropdownMenu>
							<DropdownMenuTrigger asChild>
								<button
									type="button"
									className="w-full bg-secondary/80 border border-border/80 hover:border-primary/60 text-foreground text-sm rounded-xl px-3.5 py-2.5 outline-none transition cursor-pointer font-medium flex items-center justify-between"
								>
									<span className="truncate">{friendRequestLabels[friendRequestPermission]}</span>
									<ChevronDown size={16} className="text-muted-foreground ms-2 shrink-0" />
								</button>
							</DropdownMenuTrigger>
							<DropdownMenuContent className="w-[--radix-dropdown-menu-trigger-width] bg-popover border-border text-foreground p-1 rounded-xl shadow-xl z-50">
								<DropdownMenuRadioGroup
									value={friendRequestPermission}
									onValueChange={(val) => {
										const typed = val as 'everyone' | 'nobody';
										setFriendRequestPermission(typed);
										handleSave({ friend_request_permission: typed });
									}}
								>
									<DropdownMenuRadioItem value="everyone" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.friend_everyone')}
									</DropdownMenuRadioItem>
									<DropdownMenuRadioItem value="nobody" className="rounded-lg py-2 cursor-pointer text-sm">
										{t('privacy.friend_nobody')}
									</DropdownMenuRadioItem>
								</DropdownMenuRadioGroup>
							</DropdownMenuContent>
						</DropdownMenu>
					</div>
				</div>

				<div className="bg-card/60 border border-border/70 rounded-2xl px-5 py-2 shadow-sm hover:border-border transition">
					<SwitchRow
						title={t('privacy.typing_title')}
						description={t('privacy.typing_hint')}
						checked={user?.send_typing_indicators !== false}
						onCheckedChange={(on) => handleSave({ send_typing_indicators: on })}
					/>
				</div>

				{(isWails() || serverFetch) && (
					<div className="bg-card/60 border border-border/70 rounded-2xl px-5 py-2 shadow-sm hover:border-border transition">
						<SwitchRow
							title={t('linkPreview.setting_title')}
							// In a browser the page is fetched by the server, which therefore sees the link.
							description={t(isWails() ? 'linkPreview.setting_hint' : 'linkPreview.setting_hint_server')}
							checked={linkPreviews}
							onCheckedChange={setLinkPreviews}
						/>
					</div>
				)}

				<div className="bg-card/60 border border-border/70 rounded-2xl px-5 py-2 shadow-sm hover:border-border transition">
					<SwitchRow
						title={t('privacy.read_receipts_title')}
						description={t('privacy.read_receipts_hint')}
						checked={user?.send_read_receipts !== false}
						onCheckedChange={(on) => handleSave({ send_read_receipts: on })}
					/>
				</div>

				<PasscodeSection />

				<DevicesSection />
			</div>
		</div>
	);
};

export default PrivacyTab;
