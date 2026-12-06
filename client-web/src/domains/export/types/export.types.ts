import type { Message } from '@/types/api';

/** Output formats of a chat export. */
export type ExportFormat = 'html' | 'json' | 'markdown';

/** What the user picked in the export dialog. */
export interface ExportOptions {
	format: ExportFormat;
	/** First day to include, `YYYY-MM-DD` in local time; empty or absent = from the start. */
	from?: string;
	/** Last day to include (the whole day), `YYYY-MM-DD` in local time; empty or absent = until now. */
	to?: string;
	/** Add decrypted attachments: the result is a ZIP with a `files/` folder. */
	includeAttachments: boolean;
}

/** Who wrote a message, as the chat itself shows them. */
export interface ExportSender {
	id: string;
	/** The name the chat shows for this person. */
	name: string;
	/** `name@domain` for people of another server, otherwise the plain username. */
	username: string;
	system?: boolean;
	bot?: boolean;
}

/** Why an attachment's bytes are not in the export. */
export type OmittedReason = 'not_requested' | 'size_cap' | 'failed';

export interface ExportAttachment {
	kind: 'file' | 'voice' | 'video';
	name: string;
	mime: string;
	/** Original size in bytes (from the message), 0 when unknown. */
	size: number;
	durationSec?: number;
	/** Path inside the ZIP relative to the document, e.g. `files/12_photo.jpg`; absent when omitted. */
	path?: string;
	omitted?: OmittedReason;
}

export interface ExportPoll {
	question: string;
	options: { text: string; votes: number }[];
	totalVoters: number;
	closed: boolean;
	multiple: boolean;
	anonymous: boolean;
	closesAt?: string;
}

export interface ExportReaction {
	emoji: string;
	count: number;
	/** Names of the first reactors, as many as the server lists. */
	by: string[];
}

export interface ExportReplyRef {
	id: string;
	/** Filled in when the replied-to message is part of the export. */
	sender?: string;
	preview?: string;
}

/** One message of the export, decrypted and ready to be written in any format. */
export interface ExportMessage {
	id: string;
	/** ISO 8601 (UTC). */
	sentAt: string;
	/** The same moment in the exporting user's local time zone. */
	sentAtLocal: string;
	/** Local calendar day, `YYYY-MM-DD`; used for the day headings. */
	day: string;
	sender: ExportSender;
	type: string;
	text?: string;
	editedAt?: string;
	replyTo?: ExportReplyRef;
	attachment?: ExportAttachment;
	poll?: ExportPoll;
	sticker?: { pack: string; id: string };
	invite?: { name?: string };
	reactions?: ExportReaction[];
	pinned?: { by?: string; at: string };
	/** Sent by a system account (the server's own Cove account). */
	system?: boolean;
	/** The message body could not be decrypted with the key this device has. */
	undecryptable?: boolean;
}

/** What the document header says about the chat. */
export interface ExportChatInfo {
	id: string;
	name: string;
	type: 'channel' | 'direct' | 'saved';
	description?: string;
	createdAt?: string;
}

/** A message as the history API hands it over, with its body decrypted. */
export type ExportSourceMessage = Message & { text?: string };

/** One page of history, newest first. */
export interface ExportSourcePage {
	items: ExportSourceMessage[];
	next_cursor?: string;
}

export interface ExportPinInfo {
	messageId: string;
	pinnedBy?: string;
	pinnedAt: string;
}

/** Facts about the file attachment a message carries (the JSON inside the encrypted body). */
export interface AttachmentMeta {
	fileId: string;
	name: string;
	mime: string;
	size: number;
	nonce: string;
	durationSec?: number;
	asAudio: boolean;
}

/** Progress report; `fraction` is an estimate in 0..1. */
export interface ExportProgress {
	phase: 'messages' | 'attachments' | 'writing' | 'done';
	fraction: number;
	messages: number;
	attachments: number;
	attachmentBytes: number;
	omittedAttachments: number;
}

/** Final numbers of a finished export. */
export interface ExportStats {
	messages: number;
	attachments: number;
	attachmentBytes: number;
	omittedAttachments: number;
}

/** Everything a document writer needs besides the messages. */
export interface ExportDocumentContext {
	chat: ExportChatInfo;
	options: ExportOptions;
	exportedAt: string;
	exportedBy: string;
	/** `rtl` when the app language is read right to left. */
	dir: 'ltr' | 'rtl';
	/** App language code for the HTML `lang` attribute. */
	lang: string;
	/** Already-translated labels for the HTML and Markdown writers. */
	labels: ExportLabels;
}

export interface ExportLabels {
	title: string;
	exportedAt: string;
	range: string;
	messages: string;
	edited: string;
	replyTo: string;
	pinned: string;
	poll: string;
	pollClosed: string;
	pollVotes: string;
	system: string;
	sticker: string;
	invite: string;
	attachmentOmitted: string;
	undecryptable: string;
	reactions: string;
	noMessages: string;
	fromStart: string;
	untilNow: string;
}
