import { useTranslation } from 'react-i18next';
import { IconBell, IconBot, IconHardDrive, IconLogout, IconMic, IconPalette, IconServerCog, IconShield, IconSmile, IconUser, IconUsers } from '@cove-suite/icons';
import { useAuthStore } from '@/store/store';
import { isStaff } from '@/domains/admin/lib/roles';
import { TabButton } from './TabButton';
import type { SettingsTab } from './types';

interface SidebarProps {
	activeTab: SettingsTab;
	setActiveTab: (tab: SettingsTab) => void;
	isMobile?: boolean;
}

import { useState } from 'react';
import { ConfirmModal } from '../ConfirmModal';
import { useBotsSupported } from '@/domains/bots/hooks/use-bots';

export const Sidebar = ({ activeTab, setActiveTab, isMobile }: SidebarProps) => {
	const { t } = useTranslation();
	const logout = useAuthStore((state) => state.logout);
	const incomingRequests = useAuthStore((state) => state.incomingRequests);
	const serverRole = useAuthStore((state) => state.user?.server_role);
	const botsSupported = useBotsSupported();
	const [showLogoutConfirm, setShowLogoutConfirm] = useState(false);

	return (
		<div className={`${isMobile ? 'w-full px-6' : 'w-[260px] border-e border-border/50 px-4'} bg-secondary flex flex-col pt-8 h-full ${isMobile ? 'pt-safe' : ''}`}>
			<div className="space-y-6">
				<div>
					<div className="text-[11px] font-bold text-muted-foreground uppercase px-3 mb-1.5 tracking-wider">
						{t('settings.title')}
					</div>
					<div className="space-y-0.5">
						<TabButton
							id="account"
							label={t('settings.my_account')}
							icon={IconUser}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
						/>
						<TabButton
							id="friends"
							label={t('settings_nav.friends')}
							icon={IconUsers}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
							badge={incomingRequests.length > 0 ? incomingRequests.length : undefined}
						/>
						<TabButton
							id="privacy"
							label={t('settings.privacy')}
							icon={IconShield}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
						/>
					</div>
				</div>

				<div>
					<div className="text-[11px] font-bold text-muted-foreground uppercase px-3 mb-1.5 tracking-wider">
						{t('sidebar.groups')}
					</div>
					<div className="space-y-0.5">
						<TabButton
							id="appearance"
							label={t('settings.appearance')}
							icon={IconPalette}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
						/>
						<TabButton
							id="emoji"
							label={t('emoji.settings.tab')}
							icon={IconSmile}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
						/>
						{botsSupported && (
							<TabButton
								id="bots"
								label={t('settings.bots')}
								icon={IconBot}
								activeTab={activeTab}
								setActiveTab={setActiveTab}
							/>
						)}
						<TabButton
							id="notifications"
							label={t('settings.notifications')}
							icon={IconBell}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
						/>
						<TabButton
							id="voice"
							label={t('settings.voice_video')}
							icon={IconMic}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
						/>
						<TabButton
							id="storage"
							label={t('settings.storage')}
							icon={IconHardDrive}
							activeTab={activeTab}
							setActiveTab={setActiveTab}
						/>
					</div>
				</div>

				{/* Hidden for everyone without a staff role; the API enforces it independently. */}
				{isStaff(serverRole) && (
					<div>
						<div className="text-[11px] font-bold text-muted-foreground uppercase px-3 mb-1.5 tracking-wider">
							{t('admin.section')}
						</div>
						<div className="space-y-0.5">
							<TabButton
								id="admin"
								label={t('admin.title')}
								icon={IconServerCog}
								activeTab={activeTab}
								setActiveTab={setActiveTab}
							/>
						</div>
					</div>
				)}

				<div className="pt-4 mt-auto">
					<div className="h-[1px] bg-border mb-4 mx-2" />
					<button
						onClick={() => setShowLogoutConfirm(true)}
						className="w-full flex items-center gap-2.5 px-3 py-1.5 rounded-md text-destructive hover:bg-destructive/10 transition-all text-sm font-medium cursor-pointer select-none"
					>
						<IconLogout size={18} className="pointer-events-none shrink-0" />
						<span className="pointer-events-none">{t('settings.logout')}</span>
					</button>

					<ConfirmModal
						isOpen={showLogoutConfirm}
						onClose={() => setShowLogoutConfirm(false)}
						onConfirm={logout}
						title={t('settings_nav.logout_title')}
						message={t('settings_nav.logout_message')}
						confirmText={t('settings_nav.logout_title')}
						variant="danger"
					/>
				</div>
			</div>
		</div>
	);
};
