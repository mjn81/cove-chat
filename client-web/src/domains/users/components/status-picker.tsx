import { useState, type ComponentType } from 'react';
import { useTranslation } from 'react-i18next';
import { IconCircle, IconEyeOff, IconMinusCircle, IconMoon, IconSparkles } from '@cove-suite/icons';

import { useAuthStore } from '@/store/store';
import { cn } from '@/lib/utils';

interface StatusOption {
	id: 'auto' | 'online' | 'away' | 'dnd' | 'offline';
	icon: ComponentType<{ size?: number; className?: string }>;
	/** Icon colour token. */
	tone: string;
	labelKey: string;
}

const OPTIONS: StatusOption[] = [
	{ id: 'auto', icon: IconSparkles, tone: 'text-link', labelKey: 'account.status_auto' },
	{ id: 'online', icon: IconCircle, tone: 'fill-success text-success', labelKey: 'status.online' },
	{ id: 'away', icon: IconMoon, tone: 'fill-warning text-warning', labelKey: 'account.status_idle' },
	{ id: 'dnd', icon: IconMinusCircle, tone: 'text-destructive', labelKey: 'status.dnd' },
	{ id: 'offline', icon: IconEyeOff, tone: 'text-muted-foreground', labelKey: 'account.status_invisible' },
];

/**
 * Presence as a labelled segmented control (auto, online, idle, do-not-disturb, invisible) saved to the account
 * immediately. Every option shows its icon and its name, so it reads without hovering.
 */
export const StatusPicker = () => {
	const { t } = useTranslation();
	const preference = useAuthStore((s) => s.user?.status_preference) || 'auto';
	const updateUser = useAuthStore((s) => s.updateUser);
	const [isUpdating, setIsUpdating] = useState(false);

	const choose = async (id: StatusOption['id']) => {
		setIsUpdating(true);
		try {
			await updateUser({ status_preference: id });
		} finally {
			setIsUpdating(false);
		}
	};

	return (
		<section className="space-y-2">
			<h3 className="px-1 text-[11px] font-bold uppercase tracking-wider text-muted-foreground">
				{t('account.online_status')}
			</h3>
			<div
				className="grid grid-cols-5 gap-1 rounded-xl bg-secondary/50 p-1"
				role="radiogroup"
				aria-label={t('account.online_status')}
			>
				{OPTIONS.map((s) => {
					const selected = preference === s.id;
					const Icon = s.icon;
					return (
						<button
							key={s.id}
							type="button"
							role="radio"
							aria-checked={selected}
							disabled={isUpdating}
							onClick={() => choose(s.id)}
							className={cn(
								'flex min-w-0 cursor-pointer flex-col items-center justify-center gap-1 rounded-lg px-1 py-2 text-[11px] leading-tight transition-colors disabled:cursor-not-allowed disabled:opacity-50 sm:text-xs',
								selected
									? 'bg-primary/20 font-semibold text-foreground ring-1 ring-primary'
									: 'font-medium text-muted-foreground hover:bg-card/60 hover:text-foreground',
							)}
						>
							<Icon size={14} className={cn('shrink-0', s.tone)} />
							<span className="min-w-0 max-w-full text-center [overflow-wrap:anywhere]">{t(s.labelKey)}</span>
						</button>
					);
				})}
			</div>
		</section>
	);
};
