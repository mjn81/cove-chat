import i18n from 'i18next';
import { apiGetFile, apiListMessages, apiListPins } from '@/api/client';
import { MAX_PAGE_LIMIT, pageItems } from '@/lib/paging';
import { hasTextBody } from '@/domains/messages/utils/message-types';
import type { Channel } from '@/types/api';
import { decryptAndDecompressFile } from '@/utils/file';
import { getChannelDisplayName } from '@/utils/channel';
import { formatLocale } from '@/utils/locale';
import { isWails } from '@/utils/wails';
import { AbortExport, AppendExport, BeginExport, EndExport } from '@/wailsjs/go/main/App';
import { base64ToBytes, decryptMessage, getChannelKey } from '@/ws';
import type { ExportLabels, ExportOptions, ExportProgress, ExportStats } from '../types/export.types';
import { exportFileName, runChatExport, type ExportDeps } from './export-runner';
import { createBlobSink, createRemoteSink, type ExportSink } from './export-sink';
import { createWriter } from './export-writers';

/** Languages whose exported page reads right to left (Persian keeps an LTR app layout but its text is RTL). */
const RTL_EXPORT_LANGS = new Set(['ar', 'fa', 'he', 'ur']);

/** The translated labels the document writers need. */
export function exportLabels(t: (key: string) => string): ExportLabels {
	const k = (key: string) => t(`export.doc.${key}`);
	return {
		title: k('title'),
		exportedAt: k('exported_at'),
		range: k('range'),
		messages: k('messages'),
		edited: k('edited'),
		replyTo: k('reply_to'),
		pinned: k('pinned'),
		poll: k('poll'),
		pollClosed: k('poll_closed'),
		pollVotes: k('poll_votes'),
		system: k('system'),
		sticker: k('sticker'),
		invite: k('invite'),
		attachmentOmitted: k('attachment_omitted'),
		undecryptable: k('undecryptable'),
		reactions: k('reactions'),
		noMessages: k('no_messages'),
		fromStart: k('from_start'),
		untilNow: k('until_now'),
	};
}

/** Local date and time of an ISO timestamp in the app's locale. */
function formatLocal(iso: string): string {
	return new Date(iso).toLocaleString(formatLocale(), { dateStyle: 'medium', timeStyle: 'medium' });
}

/** Hands a finished file to the browser as a download. */
function downloadBlob(blob: Blob, fileName: string) {
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = fileName;
	document.body.appendChild(a);
	a.click();
	document.body.removeChild(a);
	setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

/** The output sink for this platform: the desktop shell writes into Downloads/Cove, a browser downloads. */
function createSink(fileName: string, mime: string): ExportSink {
	if (isWails()) {
		return createRemoteSink(fileName, {
			begin: BeginExport,
			append: AppendExport,
			end: EndExport,
			abort: AbortExport,
		});
	}
	return createBlobSink(mime, (blob) => downloadBlob(blob, fileName));
}

/** Whether this device holds the key that decrypts the chat (without it nothing can be exported). */
export function canExportChannel(channelId: string): boolean {
	return getChannelKey(channelId) !== undefined;
}

/**
 * Runs a chat export with the real history API, decryption and platform sink.
 *
 * @param channel - The chat to export.
 * @param currentUserId - The signed-in user.
 * @param currentUserName - Name of the signed-in user (goes into the header).
 * @param options - What the user chose.
 * @param signal - Cancels the export.
 * @param onProgress - Progress reports.
 * @returns Final numbers and the saved path (desktop) or `null` (download).
 */
export async function exportChat(
	channel: Channel,
	currentUserId: string,
	currentUserName: string,
	options: ExportOptions,
	signal: AbortSignal,
	onProgress: (p: ExportProgress) => void,
): Promise<{ stats: ExportStats; savedTo: string | null; fileName: string }> {
	const key = getChannelKey(channel.id);
	if (!key) throw new Error('no channel key');
	const lang = i18n.language?.split('-')[0] ?? 'en';
	const now = new Date();
	const fileName = exportFileName(getChannelDisplayName(channel, currentUserId), options, now);
	const writer = createWriter(options.format);
	const sink = createSink(fileName, options.includeAttachments ? 'application/zip' : writer.mime);

	const deps: ExportDeps = {
		channel,
		chatName: getChannelDisplayName(channel, currentUserId),
		exportedBy: currentUserName,
		labels: exportLabels((k) => i18n.t(k)),
		dir: RTL_EXPORT_LANGS.has(lang) ? 'rtl' : 'ltr',
		lang,
		now: () => now,
		formatLocal,
		async fetchPage(cursor) {
			const page = await apiListMessages(channel.id, MAX_PAGE_LIMIT, cursor);
			const items = await Promise.all(
				pageItems(page).map(async (m) => ({ ...m, text: hasTextBody(m.type) || m.type === 'file' || m.type === 'voice' || m.type === 'video' ? await decryptMessage(m) : undefined })),
			);
			return { items, next_cursor: page.next_cursor };
		},
		async fetchPins() {
			return (await apiListPins(channel.id)).map((p) => ({ messageId: p.message_id, pinnedBy: p.pinned_by, pinnedAt: p.pinned_at }));
		},
		async fetchAttachment(meta) {
			const encrypted = await apiGetFile(meta.fileId, undefined);
			return decryptAndDecompressFile(new Uint8Array(encrypted), base64ToBytes(meta.nonce), key, meta.asAudio);
		},
	};
	const { stats, savedTo } = await runChatExport(options, deps, sink, signal, onProgress);
	return { stats, savedTo, fileName };
}
