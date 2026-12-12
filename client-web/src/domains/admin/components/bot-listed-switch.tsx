import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { SwitchRow } from '@/components/setting-row';
import { errorText } from '@/domains/bots/hooks/use-bot-interaction';
import { useSetBotListed } from '@/domains/bots/hooks/use-bots';

interface RowProps {
	checked: boolean;
	onCheckedChange: (listed: boolean) => void;
	/** Moderators only view the setting. */
	disabled?: boolean;
}

/**
 * "Anyone on this server can find and message this bot": the listing switch. When it is off a short hint says what
 * members then cannot do. Controlled, so the install dialogs can keep it in their draft.
 */
export function BotListedRow({ checked, onCheckedChange, disabled }: RowProps) {
	const { t } = useTranslation();
	return (
		<div data-testid="bot-listed-switch">
			<SwitchRow
				title={t('admin.bot_listing.switch')}
				description={checked ? t('admin.bot_listing.on_hint') : t('admin.bot_listing.off_hint')}
				checked={checked}
				onCheckedChange={onCheckedChange}
				disabled={disabled}
			/>
		</div>
	);
}

interface ToggleProps {
	botId: string;
	listed: boolean;
	/** The caller is a server admin or the owner; moderators only view the switch. */
	canChange: boolean;
}

/** The listing switch of an installed bot: flips it on the server at once and says so, or shows why it failed. */
export function BotListedToggle({ botId, listed, canChange }: ToggleProps) {
	const { t } = useTranslation();
	const set = useSetBotListed();
	const change = async (next: boolean) => {
		try {
			await set.mutateAsync({ id: botId, listed: next });
			toast.success(t(next ? 'admin.bot_listing.listed_toast' : 'admin.bot_listing.unlisted_toast'));
		} catch (err) {
			toast.error(errorText(err, t('admin.bot_listing.failed')));
		}
	};
	return <BotListedRow checked={listed} onCheckedChange={(v) => void change(v)} disabled={!canChange || set.isPending} />;
}
