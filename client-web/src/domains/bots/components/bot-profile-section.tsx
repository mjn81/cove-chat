import { IconPlus } from '@cove-suite/icons';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { GroupedSection } from '@cove-suite/ui';
import { ActionLine, InfoLine } from '@/components/profile-lines';
import { useBotProfile } from '../hooks/use-bots';
import type { BotCard } from '../types/bots.types';
import { useAdministeredGroups } from '../hooks/use-administered-groups';
import { AddBotToChatDialog } from './add-bot-to-chat-dialog';

interface Props {
	/** The bot's account id. */
	botId: string;
	/** Reports the loaded card (or null when the bot has none for this caller), so the profile can use `can_message`. */
	onCard?: (card: BotCard | null) => void;
}

/**
 * What a bot's profile adds to the account profile: description, author, who added it, version and its commands, plus
 * "Add to a chat" for admins of group chats. The card comes from the bot profile endpoint; when that answers 404 (an
 * unlisted bot that is in one of your chats) nothing is added and the plain account profile stays.
 */
export function BotProfileSection({ botId, onCard }: Props) {
	const { t } = useTranslation();
	const { data: card } = useBotProfile(botId);
	const groups = useAdministeredGroups();
	const [adding, setAdding] = useState(false);

	useEffect(() => {
		onCard?.(card ?? null);
	}, [card, onCard]);

	if (!card) return null;
	const canAdd = card.can_add_to_chat && groups.length > 0;
	const hasInfo = card.description || card.author || card.added_by || card.version || card.commands.length > 0;

	return (
		<>
			{hasInfo && (
				<GroupedSection title={t('bots.profile.about')} tone="background">
					<div data-testid="bot-profile-info">
						{card.description && <InfoLine label={t('bots.profile.description')}>{card.description}</InfoLine>}
						{card.author && <InfoLine label={t('bots.profile.author')}>{card.author}</InfoLine>}
						{card.added_by && (
							<InfoLine label={t('bots.profile.added_by')}>
								<span dir="ltr">@{card.added_by}</span>
							</InfoLine>
						)}
						{card.version && <InfoLine label={t('bots.profile.version')}>{card.version}</InfoLine>}
						{card.commands.length > 0 && (
							<InfoLine label={t('bots.profile.commands')}>
								<ul className="space-y-1" data-testid="bot-profile-commands">
									{card.commands.map((c) => (
										<li key={c.name}>
											<span dir="ltr" className="font-mono">
												/{c.name}
											</span>
											{c.description && <span className="text-muted-foreground"> - {c.description}</span>}
										</li>
									))}
								</ul>
							</InfoLine>
						)}
					</div>
				</GroupedSection>
			)}
			{canAdd && (
				<GroupedSection title={t('bots.profile.use')} tone="background">
					<ActionLine icon={<IconPlus size={18} />} onClick={() => setAdding(true)} testId="bot-add-to-chat">
						{t('bots.profile.add_to_chat')}
					</ActionLine>
				</GroupedSection>
			)}
			{adding && <AddBotToChatDialog bot={{ id: card.id, username: card.username }} onClose={() => setAdding(false)} />}
		</>
	);
}
