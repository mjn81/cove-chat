import { Zip, ZipDeflate, ZipPassThrough } from 'fflate';
import type { Channel } from '@/types/api';
import type {
	AttachmentMeta,
	ExportAttachment,
	ExportDocumentContext,
	ExportLabels,
	ExportMessage,
	ExportOptions,
	ExportPinInfo,
	ExportProgress,
	ExportSourcePage,
	ExportStats,
} from '../types/export.types';
import { attachmentOf, dayBoundary, isFileType, parseAttachmentMeta, previewOf, safeFileName, toExportMessage } from './export-model';
import type { ExportSink } from './export-sink';
import { createWriter } from './export-writers';

/** Total decrypted attachment bytes one export may hold; further files are listed but left out. */
export const MAX_ATTACHMENT_BYTES = 500 * 1024 * 1024;

/** Thrown when the user cancels. */
export class ExportCancelledError extends Error {
	constructor() {
		super('export cancelled');
		this.name = 'ExportCancelledError';
	}
}

/** The outside world of an export, injectable so the runner is testable without network or crypto. */
export interface ExportDeps {
	channel: Channel;
	/** What the chat is called for the user (the other person's name in a direct message). */
	chatName: string;
	/** Name of the person exporting. */
	exportedBy: string;
	labels: ExportLabels;
	dir: 'ltr' | 'rtl';
	lang: string;
	/** One page of history, newest first, with bodies already decrypted. `undefined` cursor = the first page. */
	fetchPage(cursor?: string): Promise<ExportSourcePage>;
	fetchPins(): Promise<ExportPinInfo[]>;
	/** Downloads and decrypts one attachment. */
	fetchAttachment(meta: AttachmentMeta): Promise<Uint8Array>;
	formatLocal(iso: string): string;
	now?: () => Date;
	/** Gives the browser a turn; defaults to a macrotask. */
	yieldToMain?: () => Promise<void>;
	/** Waits before a retry; defaults to a timer. */
	sleep?: (ms: number) => Promise<void>;
	/** Cap on attachment bytes; defaults to {@link MAX_ATTACHMENT_BYTES}. */
	maxAttachmentBytes?: number;
}

const defaultYield = () => new Promise<void>((resolve) => setTimeout(resolve, 0));
const defaultSleep = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));
const MAX_RETRIES = 6;

/** Whether an error is a rate-limit (HTTP 429) answer. */
function isRateLimited(err: unknown): boolean {
	return typeof err === 'object' && err !== null && (err as { status?: number }).status === 429;
}

/** The file name of the finished export, e.g. `Team chat 2026-12-06.zip`. */
export function exportFileName(chatName: string, options: ExportOptions, now: Date): string {
	const day = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
	const ext = options.includeAttachments ? 'zip' : createWriter(options.format).extension;
	return `${safeFileName(chatName)} ${day}.${ext}`;
}

/**
 * Exports a chat: pages through the history (newest first), keeps the messages in the date range, decrypts the
 * attachments one at a time into a ZIP stream when asked, and finally writes the document oldest first.
 *
 * Memory holds the message text of the range, never the attachments: each file goes to the sink as soon as it is
 * decrypted. The work yields to the UI between messages and files, and `signal` cancels it at the next step.
 *
 * @param options - What the user picked.
 * @param deps - Network, crypto and environment.
 * @param sink - Receives the output bytes.
 * @param signal - Aborts the export (rejects with {@link ExportCancelledError}).
 * @param onProgress - Called after every page, file and write step.
 * @returns Final numbers, and where the sink put the file.
 */
export async function runChatExport(
	options: ExportOptions,
	deps: ExportDeps,
	sink: ExportSink,
	signal: AbortSignal,
	onProgress: (p: ExportProgress) => void = () => {},
): Promise<{ stats: ExportStats; savedTo: string | null }> {
	const now = (deps.now ?? (() => new Date()))();
	const yieldToMain = deps.yieldToMain ?? defaultYield;
	const sleep = deps.sleep ?? defaultSleep;
	const cap = deps.maxAttachmentBytes ?? MAX_ATTACHMENT_BYTES;
	const check = () => {
		if (signal.aborted) throw new ExportCancelledError();
	};

	const from = dayBoundary(options.from, false);
	const to = dayBoundary(options.to, true);
	const createdAt = deps.channel.created_at ? new Date(deps.channel.created_at) : null;

	const stats: ExportStats = { messages: 0, attachments: 0, attachmentBytes: 0, omittedAttachments: 0 };
	let phase: ExportProgress['phase'] = 'messages';
	let fraction = 0;
	const report = () => onProgress({ phase, fraction, ...stats });

	// Errors surface through the callback; the first one is kept and rethrown from the loops.
	let zipError: Error | null = null;
	const zip = options.includeAttachments
		? new Zip((err, chunk) => {
				if (err) zipError ??= err;
				else sink.write(chunk);
			})
		: null;

	/** Pages are fetched with a bounded retry on 429, waiting longer each time. */
	const fetchPage = async (cursor?: string): Promise<ExportSourcePage> => {
		for (let attempt = 0; ; attempt++) {
			check();
			try {
				return await deps.fetchPage(cursor);
			} catch (err) {
				if (!isRateLimited(err) || attempt >= MAX_RETRIES) throw err;
				await sleep(Math.min(1000 * 2 ** attempt, 15000));
			}
		}
	};

	try {
		let pins = new Map<string, ExportPinInfo>();
		try {
			pins = new Map((await deps.fetchPins()).map((p) => [p.messageId, p]));
		} catch {
			// Pins are decoration: an export without them is still a good export.
		}

		const collected: ExportMessage[] = [];
		const seen = new Set<string>();
		let fileSeq = 0;
		const usedPaths = new Set<string>();
		const hi = (to ?? now).getTime();

		/** Decrypts one attachment into the ZIP, or says why not. */
		const addAttachment = async (src: ExportMessage, type: 'file' | 'voice' | 'video', text: string | undefined, sentAt: Date) => {
			const meta = parseAttachmentMeta(type, text);
			if (!meta) {
				src.undecryptable = true;
				return;
			}
			let result: ExportAttachment;
			if (!zip) {
				result = attachmentOf(type, meta, { omitted: 'not_requested' });
			} else if (stats.attachmentBytes + meta.size > cap) {
				result = attachmentOf(type, meta, { omitted: 'size_cap' });
				stats.omittedAttachments++;
			} else {
				phase = 'attachments';
				report();
				try {
					const bytes = await deps.fetchAttachment(meta);
					check();
					let path = `files/${String(++fileSeq).padStart(5, '0')}_${safeFileName(meta.name)}`;
					while (usedPaths.has(path)) path = `files/${String(++fileSeq).padStart(5, '0')}_${safeFileName(meta.name)}`;
					usedPaths.add(path);
					// Images, audio, video and most documents are compressed already: store them as they are.
					const entry = new ZipPassThrough(path);
					entry.mtime = sentAt;
					zip.add(entry);
					entry.push(bytes as Uint8Array<ArrayBuffer>, true);
					stats.attachments++;
					stats.attachmentBytes += bytes.byteLength;
					result = attachmentOf(type, meta, { path, size: meta.size || bytes.byteLength });
				} catch (err) {
					if (err instanceof ExportCancelledError || signal.aborted) throw new ExportCancelledError();
					result = attachmentOf(type, meta, { omitted: 'failed' });
					stats.omittedAttachments++;
				}
				phase = 'messages';
			}
			src.attachment = result;
		};

		let cursor: string | undefined;
		let reachedStart = false;
		for (;;) {
			const page = await fetchPage(cursor);
			for (const msg of page.items) {
				check();
				if (seen.has(msg.id)) continue;
				const sent = new Date(msg.sent_at);
				if (to && sent > to) continue;
				if (from && sent < from) {
					// Newest first: everything after this is older still.
					reachedStart = true;
					break;
				}
				seen.add(msg.id);
				const em = toExportMessage(msg, deps.channel, pins, deps.formatLocal);
				if (isFileType(msg.type) && !em.undecryptable) await addAttachment(em, msg.type, msg.text, sent);
				collected.push(em);
				stats.messages++;
				if (zipError) throw zipError;
			}
			const oldest = page.items.length ? new Date(page.items[page.items.length - 1].sent_at).getTime() : hi;
			const lo = (from ?? createdAt)?.getTime();
			fraction = lo !== undefined && hi > lo ? Math.min(0.9, Math.max(0, ((hi - oldest) / (hi - lo)) * 0.9)) : 0;
			cursor = page.next_cursor || undefined;
			report();
			await sink.drain();
			await yieldToMain();
			if (reachedStart || !cursor) break;
		}
		fraction = 0.9;
		phase = 'writing';
		report();

		// Oldest first, with the reply references filled in from what was exported.
		collected.reverse();
		const byId = new Map(collected.map((m) => [m.id, m]));
		for (const m of collected) {
			if (!m.replyTo) continue;
			const target = byId.get(m.replyTo.id);
			if (target) {
				m.replyTo.sender = target.sender.name;
				m.replyTo.preview = previewOf(target);
			}
		}

		const ctx: ExportDocumentContext = {
			chat: {
				id: deps.channel.id,
				name: deps.chatName,
				type: deps.channel.kind === 'saved' ? 'saved' : deps.channel.members.length === 2 && !deps.channel.name?.trim() ? 'direct' : 'channel',
				description: deps.channel.description || undefined,
				createdAt: deps.channel.created_at,
			},
			options,
			exportedAt: now.toISOString(),
			exportedBy: deps.exportedBy,
			dir: deps.dir,
			lang: deps.lang,
			labels: deps.labels,
		};
		const writer = createWriter(options.format);
		const encoder = new TextEncoder();

		let docEntry: ZipDeflate | null = null;
		if (zip) {
			docEntry = new ZipDeflate(`chat.${writer.extension}`, { level: 6 });
			docEntry.mtime = now;
			zip.add(docEntry);
		}
		/** Text goes to the zip entry (not final) or straight to the sink. */
		const emit = (text: string) => {
			if (!text) return;
			const bytes = encoder.encode(text);
			if (docEntry) docEntry.push(bytes, false);
			else sink.write(bytes);
		};

		emit(writer.begin(ctx));
		let written = 0;
		for (const m of collected) {
			emit(writer.message(m, ctx));
			written++;
			if (written % 200 === 0) {
				check();
				fraction = 0.9 + 0.1 * (written / collected.length);
				report();
				await sink.drain();
				await yieldToMain();
				if (zipError) throw zipError;
			}
		}
		emit(writer.end(stats, ctx));
		check();
		if (docEntry) docEntry.push(new Uint8Array(0), true);
		zip?.end();
		if (zipError) throw zipError;

		const savedTo = await sink.close();
		phase = 'done';
		fraction = 1;
		report();
		return { stats, savedTo };
	} catch (err) {
		zip?.terminate();
		await sink.abort();
		throw err;
	}
}
