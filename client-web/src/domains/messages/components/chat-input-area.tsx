import React, { useCallback, useEffect, useRef, useState } from 'react';
import { CountBadge } from '@/components/ui/count-badge';
import { useTranslation } from 'react-i18next';
import { IconCalendarClock, IconKeyboard, IconSmile } from '@cove/icons';

import VoiceRecorder from '@/domains/recording/components/voice-recorder';
import { otherServers } from '@/domains/federation/utils/federation';
import { CreatePollDialog } from '@/domains/polls/components/create-poll-dialog';
import { useAppStore } from '@/store/store';
import type { PollSettings } from '@/types/api';
import { wsSendMessage } from '@/ws';
import { ComposerActionButton } from '@/domains/recording/components/composer-action-button';
import { VideoMessageRecorderModal } from '@/domains/recording/components/video-message-recorder-modal';
import { useAuthStore, getChannelDisplayName } from '@/store/store';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import { logger } from '@/utils/logger';
import { cn } from '@/lib/utils';
import type { Channel, Message } from '@/types/api';
import { useAttachments } from '../hooks/use-attachments';
import { useComposerDrafts } from '../store/composer-drafts.store';
import { useDraftSync } from '@/domains/drafts/hooks/use-draft-sync';
import { useFileDrop } from '../hooks/use-file-drop';
import { useMentions } from '../hooks/use-mentions';
import { canMentionAll } from '../utils/mention-meta';
import { useSendMedia } from '../hooks/use-send-media';
import { useSendText } from '../hooks/use-send-text';
import { findLastEditableMessage } from '../utils/last-own-message';
import { useLinkPreview } from '../hooks/use-link-preview';
import { useLinkPreviewSettings } from '../store/link-preview-settings.store';
import { LinkPreviewChip } from './link-preview-chip';
import { SlowModeHint } from '@/domains/slow-mode/components/slow-mode-hint';
import { useSlowMode } from '@/domains/slow-mode/hooks/use-slow-mode';
import { formatCountdown } from '@/domains/slow-mode/utils/slow-mode';
import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { isWails } from '@/utils/wails';
import { useTypingSender } from '../hooks/use-typing-sender';
import { TypingIndicator } from './typing-indicator';
import { AttachMenu } from '@/components/attach-menu';
import { useFilePicker } from '@/hooks/use-file-picker';
import { AttachmentPreviews } from './attachment-previews';
import { ReplyPreview, SendErrorBanner } from './composer-banners';
import { UploadDropOverlay } from '@/domains/uploads/components/upload-drop-overlay';
import { MentionPopup } from './mention-popup';
import { ComposerEmojiPanel } from './composer-emoji-panel';
import { preloadComposerEmojiPanel, preloadComposerEmojiPanelWhenIdle } from '../utils/emoji-panel-loader';
import { insertAtSelection } from '@/domains/emoji/utils/insert-text';
import { RichInput, type ComposerInputHandle } from '@/domains/emoji/components/rich-input';
import { registerComposer } from '@/domains/emoji/utils/composer-bridge';
import { useEmojiSettings } from '@/domains/emoji/store/emoji.store';
import { DOCK_MIN_WIDTH_QUERY, emojiButtonTarget } from '../utils/emoji-dock';
import type { EmojiPickInfo } from '@/domains/emoji/components/emoji-picker-body';
import { useSendSticker } from '../hooks/use-send-sticker';
import { useSendGif } from '@/domains/gifs/hooks/use-send-gif';
import type { GifResult } from '@/domains/gifs/api/gifs.api';
import { useServerCapabilities } from '@/domains/system/api/use-server-capabilities';
import { useShortcodeAutocomplete } from '@/domains/emoji/hooks/use-shortcode-autocomplete';
import { ShortcodePopup } from '@/domains/emoji/components/shortcode-popup';
import type { PackItem } from '@/domains/stickers/types/stickers.types';
import { ActionMenu } from '@/domains/bots/components/action-menu';
import { SlashPopup } from '@/domains/bots/components/slash-popup';
import { useChannelKeyboard } from '@/domains/bots/hooks/use-channel-keyboard';
import { useSlashCommands } from '@/domains/bots/hooks/use-slash-commands';
import { ScheduleDialog } from '@/domains/scheduled/components/schedule-dialog';
import { ScheduledList } from '@/domains/scheduled/components/scheduled-list';
import { useChannelScheduled, useScheduledActions } from '@/domains/scheduled/hooks/use-scheduled';
import { scheduleAvailable } from '@/domains/scheduled/utils/scheduled';

interface ChatInputAreaProps {
	channel: Channel;
	channelKey: Uint8Array;
	replyTo?: (Message & { text?: string }) | null;
	onCancelReply?: () => void;
	messages: (Message & { text?: string })[];
}

/**
 * The message composer: auto-growing textarea, @mentions, emoji picker,
 * attachments (drag & drop, picker), voice and video messages, replies and
 * send-failure feedback.
 */
export const ChatInputArea: React.FC<ChatInputAreaProps> = ({
	channel,
	channelKey,
	replyTo,
	onCancelReply,
	messages,
}) => {
	const { t } = useTranslation();
	const user = useAuthStore((state) => state.user);
	const { supports } = useServerCapabilities();
	const isSmall = useMediaQuery('(max-width: 400px)');
	const isTiny = useMediaQuery('(max-width: 340px)');

	// Unsent text lives in a per-chat store so it survives the layout switching between phone and desktop widths,
	// which remounts this component.
	const inputText = useComposerDrafts((s) => s.drafts[channel.id]?.text ?? '');
	const setDraftText = useComposerDrafts((s) => s.setText);
	// The draft also follows the user to their other devices: sent to the server a moment after typing stops.
	const draftSync = useDraftSync(channel.id, replyTo?.id);
	const draftTyped = draftSync.typed;
	const setInputText = useCallback(
		(next: string | ((prev: string) => string)) => {
			const current = useComposerDrafts.getState().drafts[channel.id]?.text ?? '';
			setDraftText(channel.id, typeof next === 'function' ? next(current) : next);
			draftTyped();
		},
		[channel.id, setDraftText, draftTyped],
	);
	const [sending, setSending] = useState(false);
	const [showEmoji, setShowEmoji] = useState(false);
	// The panel is built on first open and then kept (hidden) so reopening is instant and keeps its scroll position.
	const [emojiMounted, setEmojiMounted] = useState(false);
	const openEmoji = (open: boolean) => {
		if (open) setEmojiMounted(true);
		setShowEmoji(open);
	};
	useEffect(() => preloadComposerEmojiPanelWhenIdle(), []);
	const emojiButtonRef = useRef<HTMLButtonElement>(null);
	const panelMode = useEmojiSettings((s) => s.panelMode);
	const dockOpen = useEmojiSettings((s) => s.dockOpen);
	const setPanelMode = useEmojiSettings((s) => s.setPanelMode);
	const setDockOpen = useEmojiSettings((s) => s.setDockOpen);
	const wide = useMediaQuery(DOCK_MIN_WIDTH_QUERY);
	const useDock = emojiButtonTarget(panelMode, wide) === 'dock';
	const [showVideoRecorder, setShowVideoRecorder] = useState(false);
	const [sendError, setSendError] = useState<string | null>(null);

	const inputRef = useRef<ComposerInputHandle>(null);

	const attachments = useAttachments(channel.id);
	const filePicker = useFilePicker(attachments.add);
	const mentions = useMentions(channel.id, inputRef, canMentionAll(channel.user_role, channel.members?.length ?? 0));
	const sendText = useSendText(channel.id);
	// Link preview: built on this device (desktop) or through the server when the admin enabled that. Never in
	// Whisper rooms (they have their own composer) and never when the user switched previews off.
	const previewSetting = useLinkPreviewSettings((s) => s.enabled);
	const { data: serverInfo } = useGetServerInfo();
	const serverFetch = serverInfo?.link_preview === true;
	const preview = useLinkPreview(channel.id, inputText, previewSetting && (isWails() || serverFetch), serverFetch);
	const buildPreview = preview.buildForSend;
	const resetPreview = preview.reset;
	useTypingSender(channel.id, inputText, user?.send_typing_indicators !== false);
	const sendSticker = useSendSticker(channel.id);
	const sendGif = useSendGif(channel.id, channelKey);
	const shortcodes = useShortcodeAutocomplete();
	const slash = useSlashCommands(channel, inputText);
	const botKeyboard = useChannelKeyboard(channel.id);
	const { isDragging, kind: dropKind, mime: dropMime } = useFileDrop(attachments.add);
	const { sendVoice, sendVideo } = useSendMedia({
		channel,
		channelKey,
		replyTo,
		onCancelReply,
		onError: setSendError,
		onQueueFile: (file) => attachments.add([file]),
		setSending,
	});

	const isDirect = isDirectMessage(channel);
	const displayName = getChannelDisplayName(channel, user?.id || '');
	const target = isSavedChannel(channel) ? displayName : `${isDirect ? '@' : '#'}${displayName}`;
	const iconSize = isTiny ? 17 : isSmall ? 18 : 22;

	const slow = useSlowMode(channel);
	const handleSend = useCallback(async () => {
		const text = inputText.trim();
		if ((!text && attachments.files.length === 0) || sending || slow.waiting) return;
		setSending(true);
		setSendError(null);
		setShowEmoji(false);

		try {
			// A known /command goes to its bot as an interaction instead of being posted as a message.
			const asCommand = attachments.files.length === 0 && text.startsWith('/') ? await slash.run(text) : 'none';
			if (asCommand === 'handled') {
				setInputText('');
				return;
			}
			await attachments.sendAll(channel.id, channelKey);
			if (text) sendText(text, replyTo?.id, await buildPreview(text, channelKey));

			resetPreview();
			// The message removes the draft on the server by itself; only a save still on its way needs a deletion.
			setDraftText(channel.id, '');
			draftSync.sent();
			if (replyTo) onCancelReply?.();
		} catch (err) {
			logger.error('Failed to send messages', { error: String(err) });
			setSendError(t('composer.errors.send_failed'));
		} finally {
			setSending(false);
			inputRef.current?.focus();
		}
	}, [inputText, attachments, sending, channel.id, channelKey, replyTo, onCancelReply, sendText, setInputText, setDraftText, draftSync, t, slash, buildPreview, resetPreview, slow.waiting]);

	const retryFile = useCallback(
		(id: string) => {
			attachments.reset(id);
			// Re-run the send on the next tick so it sees the reset status.
			setTimeout(() => handleSend(), 0);
		},
		[attachments, handleSend],
	);

	const insertMention = (username: string) => {
		const cursor = inputRef.current?.selectionStart || 0;
		const next = mentions.pick(inputText, cursor, username);
		setInputText(next.text);
		setTimeout(() => {
			inputRef.current?.focus();
			inputRef.current?.setSelectionRange(next.cursor, next.cursor);
		}, 0);
	};

	const insertShortcode = (name: string) => {
		const cursor = inputRef.current?.selectionStart ?? inputText.length;
		const next = shortcodes.pick(inputText, cursor, name);
		setInputText(next.text);
		setTimeout(() => {
			inputRef.current?.focus();
			inputRef.current?.setSelectionRange(next.cursor, next.cursor);
		}, 0);
	};

	const insertCommand = (c: Parameters<typeof slash.pick>[0]) => {
		const text = slash.pick(c);
		setInputText(text);
		setTimeout(() => {
			inputRef.current?.focus();
			inputRef.current?.setSelectionRange(text.length, text.length);
		}, 0);
	};

	const handleKeyDown = (e: React.KeyboardEvent<HTMLElement>) => {
		const command = slash.handleKey(e);
		if (command === 'handled') return;
		if (command) {
			insertCommand(command.pick);
			return;
		}
		const shortcode = shortcodes.handleKey(e);
		if (shortcode === 'handled') return;
		if (shortcode) {
			insertShortcode(shortcode.pick.name);
			return;
		}
		const result = mentions.handleKey(e);
		if (result === 'handled') return;
		if (result) {
			insertMention(result.pick.username);
			return;
		}

		if (e.key === 'Escape' && replyTo) {
			e.preventDefault();
			onCancelReply?.();
			return;
		}

		// ArrowUp in an empty box edits the last own text message.
		if (e.key === 'ArrowUp' && inputText === '' && !mentions.isOpen) {
			e.preventDefault();
			const lastOwn = findLastEditableMessage(messages, user?.id);
			if (lastOwn) {
				window.dispatchEvent(new CustomEvent('edit-message', { detail: { messageId: lastOwn.id } }));
			}
			return;
		}

		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			handleSend();
		}
	};

	const handleValueChange = (value: string, caret: number) => {
		setInputText(value);
		mentions.track(value, caret);
		shortcodes.track(value, caret);
	};

	/** Inserts at the caret (replacing a selection) and keeps the panel open for the next emoji. */
	const handleEmojiSelect = (text: string, info: EmojiPickInfo) => {
		const ta = inputRef.current;
		const current = useComposerDrafts.getState().drafts[channel.id]?.text ?? '';
		const next = insertAtSelection(current, ta?.selectionStart, ta?.selectionEnd, text);
		setInputText(next.text);
		if (!ta) return;
		// The composer keeps focus on mouse picks (the panel does not take it); keyboard picks leave focus in the panel.
		requestAnimationFrame(() => {
			if (!info.keyboard) ta.focus();
			ta.setSelectionRange(next.caret, next.caret);
		});
	};

	// Scheduled messages: the text is frozen when the dialog opens, so typing on does not change what gets scheduled.
	const scheduled = useChannelScheduled(channel.id);
	const scheduledActions = useScheduledActions();
	const [scheduleText, setScheduleText] = useState<string | null>(null);
	const [scheduledListOpen, setScheduledListOpen] = useState(false);
	const canSchedule = scheduleAvailable(channel) && inputText.trim() !== '' && attachments.files.length === 0 && !sending;
	const confirmSchedule = async (at: Date, text: string): Promise<boolean> => {
		const ok = await scheduledActions.schedule(channel.id, text, at, {
			replyToId: replyTo?.id,
			preview: await buildPreview(text, channelKey),
		});
		if (ok) {
			resetPreview();
			// A scheduled message leaves the box without sending, so the server's draft is deleted explicitly.
			setInputText('');
			draftSync.flush();
			if (replyTo) onCancelReply?.();
			inputRef.current?.focus();
		}
		return ok;
	};

	const [pollOpen, setPollOpen] = useState(false);
	const createPoll = async (body: string, settings: PollSettings): Promise<boolean> => {
		if (useAppStore.getState().wsState !== 'connected') return false;
		const ok = await wsSendMessage(channel.id, body, 'poll', 'none', replyTo?.id, undefined, undefined, settings);
		if (ok && replyTo) onCancelReply?.();
		return ok;
	};

	const handleStickerSelect = async (packId: string, item: PackItem) => {
		openEmoji(false);
		const ok = await sendSticker(packId, item, replyTo?.id);
		if (!ok) {
			setSendError(t('composer.errors.send_failed'));
			return;
		}
		if (replyTo) onCancelReply?.();
		inputRef.current?.focus();
	};

	const handleGifSelect = async (gif: GifResult) => {
		openEmoji(false);
		const ok = await sendGif(gif, replyTo?.id);
		if (!ok) {
			setSendError(t('gifs.send_failed'));
			return;
		}
		if (replyTo) onCancelReply?.();
		inputRef.current?.focus();
	};

	// The docked panel (outside this component) inserts and sends through the bridge; the latest handlers are kept in a ref.
	const panelHandlers = useRef({ insert: handleEmojiSelect, sticker: handleStickerSelect, gif: handleGifSelect });
	useEffect(() => {
		panelHandlers.current = { insert: handleEmojiSelect, sticker: handleStickerSelect, gif: handleGifSelect };
	});
	useEffect(
		() => registerComposer({ insert: (t, i) => panelHandlers.current.insert(t, i), sticker: (p, item) => panelHandlers.current.sticker(p, item), gif: (g) => panelHandlers.current.gif(g) }),
		[],
	);

	useEffect(() => {
		inputRef.current?.focus();
	}, [replyTo, channel.id]);

	const hasContent = inputText.trim() !== '' || attachments.files.length > 0;
	const iconButtonClass =
		'group flex h-9 w-9 cursor-pointer items-center justify-center rounded-full text-muted-foreground transition hover:bg-hover hover:text-foreground';

	return (
		// The composer is a bar that runs flush to the bottom of the chat column (Telegram style): same fill, hairline and
		// 52px resting height as the footer rows of both sidebars, so the three bottom bands read as one line. Extra
		// rows (reply, attachments, errors) and multi-line text grow the bar upwards from that resting height.
		<div
			data-testid="composer-bar"
			className={cn(
				'relative flex min-h-[52px] shrink-0 flex-col justify-center border-t border-border/50 bg-secondary pb-[max(7px,env(safe-area-inset-bottom))] pt-[6px]',
				'px-4',
			)}
		>
			<TypingIndicator channel={channel} />
			{isDragging && <UploadDropOverlay kind={dropKind} mime={dropMime} target={target} maxMB={serverInfo?.max_file_size_mb ?? 100} />}

			<SlowModeHint state={slow} />
			{sendError && <SendErrorBanner message={sendError} onDismiss={() => setSendError(null)} />}

			{replyTo && (
				<ReplyPreview
					message={replyTo}
					senderName={channel.member_names?.[replyTo.sender_id] || replyTo.sender_id}
					onCancel={onCancelReply}
				/>
			)}

			{botKeyboard.keyboard && botKeyboard.view.showMenu ? (
				// The bot's action menu REPLACES the input area until the user switches back to typing.
				<ActionMenu
					keyboard={botKeyboard.keyboard}
					channelId={channel.id}
					onSwitchToTyping={botKeyboard.switchToTyping}
					onPressed={botKeyboard.onPressed}
				/>
			) : (
			<div
				className={cn(
					'relative flex min-h-[38px] flex-col justify-center overflow-hidden rounded-[19px] border border-field hover:border-input bg-background text-flat transition-all',
				)}
			>
			{slash.hint && (
				<div className="border-b border-border/60 px-4 py-1 text-xs text-muted-foreground" dir="auto">
					{t('bots.composer.usage', { usage: slash.hint })}
				</div>
			)}
				{(
					<AttachmentPreviews
						items={attachments.files}
						onRemove={attachments.remove}
						onRetry={retryFile}
					/>
				)}

				{preview.url && preview.status !== 'idle' && (
					<LinkPreviewChip url={preview.url} status={preview.status} page={preview.page} onRemove={preview.dismiss} />
				)}

				<div className={cn('flex items-end', isTiny ? 'gap-0 px-0.5' : 'gap-0.5 px-1')}>
					<AttachMenu
							compact={isSmall}
							onPick={filePicker.open}
							onPoll={otherServers(channel).length === 0 ? () => setPollOpen(true) : undefined}
							onSchedule={scheduleAvailable(channel) ? () => setScheduleText(inputText.trim()) : undefined}
							scheduleDisabled={!canSchedule}
						/>
					<input {...filePicker.inputProps} />

					<RichInput
						ref={inputRef}
						data-chat-input
						className="max-h-[140px] min-h-[36px] min-w-0 flex-1 bg-transparent px-1.5 py-[6px] text-[15px] leading-6 text-foreground"
						placeholder={isSmall ? t('composer.message_short') : t('composer.message_to', { target })}
						aria-label={t('composer.message_to', { target })}
						value={inputText}
						onValueChange={handleValueChange}
						onKeyDown={handleKeyDown}
					/>

					<div className={cn('flex shrink-0 items-center gap-0')}>
						{botKeyboard.view.showToggle && (
							<button
								type="button"
								onMouseDown={(e) => e.preventDefault()}
								onClick={botKeyboard.showMenu}
								className={iconButtonClass}
								title={t('bots.keyboard.show')}
								aria-label={t('bots.keyboard.show')}
							>
								<IconKeyboard size={iconSize} />
							</button>
						)}
						{scheduled.length > 0 && (
							<button
								type="button"
								onMouseDown={(e) => e.preventDefault()}
								onClick={() => setScheduledListOpen(true)}
								className={cn(iconButtonClass, 'relative')}
								title={t('scheduled.title')}
								aria-label={`${t('scheduled.title')} (${scheduled.length})`}
							>
								<IconCalendarClock size={iconSize} className="transition-transform group-hover:scale-110" />
<CountBadge count={scheduled.length} className="pointer-events-none absolute -end-0.5 top-0 h-4 min-w-4 text-[10px]" />
							</button>
						)}
						<button
								type="button"
								data-emoji-toggle
								ref={emojiButtonRef}
								aria-pressed={useDock ? dockOpen : showEmoji}
								onMouseEnter={() => void preloadComposerEmojiPanel()}
								onFocus={() => void preloadComposerEmojiPanel()}
								// Keep the caret in the composer when the button is pressed.
								onMouseDown={(e) => e.preventDefault()}
								onClick={(e) => {
									e.stopPropagation();
									if (useDock) setDockOpen(!dockOpen);
									else openEmoji(!showEmoji);
								}}
								className={iconButtonClass}
								title={t('composer.add_emoji')}
								aria-label={t('composer.add_emoji')}
							>
								<IconSmile size={iconSize} className="transition-transform group-hover:scale-110" />
							</button>
							<VoiceRecorder
								channelId={channel.id}
								onFile={(file) => attachments.add([file])}
								onSendVoice={sendVoice}
								size={iconSize}
								renderIdle={(start) => (
									<ComposerActionButton
										hasContent={hasContent}
										sending={sending}
										size={iconSize}
										onSend={handleSend}
										onRecordVoice={start}
										onRecordVideo={() => setShowVideoRecorder(true)}
										sendLabel={t('composer.send')}
										waitLabel={slow.waiting ? formatCountdown(slow.remaining) : undefined}
										onSchedule={canSchedule ? () => setScheduleText(inputText.trim()) : undefined}
										scheduleLabel={t('scheduled.schedule')}
									/>
								)}
							/>
						</div>
				</div>
			</div>
			)}

			{slash.isOpen && (
				<SlashPopup items={slash.matches} selectedIndex={slash.selectedIndex} onHover={slash.setSelectedIndex} onPick={insertCommand} />
			)}

			{mentions.isOpen && (
				<MentionPopup
					query={mentions.query}
					members={mentions.filtered}
					selectedIndex={mentions.selectedIndex}
					onHover={mentions.setSelectedIndex}
					onPick={insertMention}
				/>
			)}

			{shortcodes.isOpen && (
				<ShortcodePopup
					query={shortcodes.query}
					items={shortcodes.matches}
					selectedIndex={shortcodes.selectedIndex}
					onHover={shortcodes.setSelectedIndex}
					onPick={insertShortcode}
				/>
			)}

			{emojiMounted && !useDock && (
				<ComposerEmojiPanel
					open={showEmoji}
					anchor={emojiButtonRef}
					stickersEnabled={supports('stickers') && otherServers(channel).length === 0}
					onEmoji={handleEmojiSelect}
					onSticker={handleStickerSelect}
					gifsEnabled={Boolean(serverInfo?.gifs)}
					onGif={handleGifSelect}
					onClose={() => openEmoji(false)}
					dock={
						wide
							? {
									docked: false,
									onToggle: () => {
										// Move the panel to the docked side column.
										openEmoji(false);
										setPanelMode('dock');
										setDockOpen(true);
									},
								}
							: undefined
					}
				/>
			)}

			<CreatePollDialog open={pollOpen} onOpenChange={setPollOpen} onCreate={createPoll} />

			<ScheduleDialog
				open={scheduleText !== null}
				onOpenChange={(o) => !o && setScheduleText(null)}
				text={scheduleText ?? ''}
				onConfirm={confirmSchedule}
			/>
			<ScheduledList channelId={channel.id} open={scheduledListOpen} onOpenChange={setScheduledListOpen} />

			<VideoMessageRecorderModal
				open={showVideoRecorder}
				onClose={() => setShowVideoRecorder(false)}
				onSend={sendVideo}
			/>
		</div>
	);
};
