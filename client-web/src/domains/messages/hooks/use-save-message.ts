import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { useAuthStore, useChannelStore } from '@/store/store';
import type { Channel } from '@/types/api';
import { logger } from '@/utils/logger';
import { canSaveMessage, saveMessageToSaved } from '../utils/save-message';
import type { CopyableMessage } from '../utils/forward-copy';

/**
 * The "Save" action of a message: copies it into Saved Messages (created on first use) with an attribution
 * header and reports the result with a toast.
 *
 * @param source - The chat the message is in.
 * @returns `canSave(message)` for hiding the action, and `save(message)`.
 */
export function useSaveMessage(source: Channel) {
	const { t } = useTranslation();
	const userId = useAuthStore((s) => s.user?.id ?? '');

	const canSave = useCallback((message: CopyableMessage) => canSaveMessage(message, source), [source]);

	const save = useCallback(
		async (message: CopyableMessage) => {
			try {
				const saved = await useChannelStore.getState().ensureSavedChannel();
				await saveMessageToSaved({ message, source, saved, currentUserId: userId, label: t('savedMessages.savedFrom') });
				toast.success(t('savedMessages.saved'));
			} catch (err) {
				logger.error('Saving message failed', { error: String(err) });
				toast.error(t('savedMessages.failed'));
			}
		},
		[source, userId, t],
	);

	return { canSave, save };
}
