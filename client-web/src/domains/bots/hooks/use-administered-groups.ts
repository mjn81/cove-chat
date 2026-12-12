import { useChannelStore } from '@/store/store';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import { isAdmin } from '@/utils/role';
import type { Channel } from '@/types/api';

/** The group chats the signed-in user administers: the only places they may add a bot to. */
export function useAdministeredGroups(): Channel[] {
	const channels = useChannelStore((s) => s.channels);
	return channels.filter((c) => !isDirectMessage(c) && !isSavedChannel(c) && isAdmin(c.user_role));
}
