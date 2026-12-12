// WebSocket client with auto-reconnect and channel key management

import type { Message, MessageType, PollSettings } from '@/types/api';
import type { MentionMeta } from '@/domains/messages/utils/mention-meta';
import { isWails } from '@/utils/wails';
import { logger } from '@/utils/logger';
import { getDesktopToken } from './lib/desktop-session';
import { createSocketManager } from '@/ws/socketManager';
import { createSharedWorker, takeEarlyConnection } from '@/ws/early';

import { BASE_URL } from '@/api/client';

const getWsUrl = () => {
	// Derive WS URL from the current API BASE_URL
	// e.g. http://127.0.0.1:4000 -> ws://127.0.0.1:4000
	//      https://chat.example.com -> wss://chat.example.com
	const url = new URL(BASE_URL);
	const protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
	return `${protocol}//${url.host}`;
};

// ── Binary Helpers ───────────────────────────────────────────────────────
export function base64ToBytes(base64: string): Uint8Array {
	const binString = atob(base64);
	return Uint8Array.from(binString, (m) => m.codePointAt(0)!);
}

export function bytesToBase64(bytes: Uint8Array): string {
	// Correct way to handle potential stack issues with larger arrays
	const binString = Array.from(bytes, (byte) =>
		String.fromCodePoint(byte),
	).join('');
	return btoa(binString);
}

import { useCryptoStore } from '@/store/crypto.slice';
import { getChannelCryptoKey } from '@/lib/channel-crypto';

// ── Channel Key Registry ────────────────────────────────────────────────
// Keys are received from the server over WSS on connect and kept in memory.
// They are NEVER persisted to disk / localStorage.

export function getChannelKey(channelId: string): Uint8Array | undefined {
	return useCryptoStore.getState().channelKeys.get(channelId);
}

// ── Event Listeners ─────────────────────────────────────────────────────
export type WSEventType =
	| 'message'
	| 'message_update'
	| 'message_delete'
	| 'message_delivery'
	| 'message_error'
	| 'reaction_update'
	| 'reaction_error'
	| 'poll_update'
	| 'poll_me'
	| 'poll_error'
	| 'pins_update'
	| 'scheduled_update'
	| 'report_update'
	| 'draft_update'
	| 'presence'
	| 'typing'
	| 'typing_stop'
	| 'read_update'
	| 'channel_key'
	| 'channel_update'
	| 'keyboard_update'
	| 'bot_verified'
	| 'bot_listed'
	| 'server_role_changed'
	| 'channel_delete'
	| 'channel_prefs'
	| 'voice_update'
	| 'relationship_update'
	| 'video_ready'
	| 'whisper_init'
	| 'whisper_accept'
	| 'whisper_reject'
	| 'whisper_msg'
	| 'whisper_close'
	| 'whisper_error'
	| 'hello'
	| 'call_joined'
	| 'call_publish_answer'
	| 'call_subscribe_offer'
	| 'call_ice_candidate'
	| 'call_participant_joined'
	| 'call_participant_left'
	| 'call_track_state'
	| 'call_error'
	| 'call_ended'
	| 'open'
	| 'close';

export interface ICEServerInfo {
	urls: string[];
	username?: string;
	credential?: string;
}

export interface ParticipantInfo {
	user_id: string;
	username: string;
	track_states: Record<string, boolean>;
	/** Source id on forwarded UDP media; only present in raw_udp mode. */
	media_id?: number;
}

/** The "media" object of call_join in raw_udp mode (docs/udp-media.md section 2). */
export interface CallMediaJoinRequest {
	client_pub: string;
	client_nonce: string;
}

/** The "media" object of call_joined in raw_udp mode. */
export interface CallMediaJoinResponse {
	session_id: string;
	server_pub: string;
	server_nonce: string;
	media_id: number;
	max_packet: number;
	epoch: number;
}

export interface CallJoinedPayload {
	channel_id: string;
	self_id: string;
	ice_servers: ICEServerInfo[];
	participants: ParticipantInfo[];
	media?: CallMediaJoinResponse;
}

export interface CallSDPPayload {
	channel_id: string;
	sdp: RTCSessionDescriptionInit;
}

export interface CallICECandidatePayload {
	channel_id: string;
	target: 'publish' | 'subscribe';
	candidate: RTCIceCandidateInit;
}

export interface CallTrackStatePayload {
	channel_id: string;
	user_id?: string;
	kind: 'audio' | 'video' | 'screen';
	enabled: boolean;
}

export interface CallParticipantEventPayload {
	channel_id: string;
	user: ParticipantInfo;
}

export interface CallErrorPayload {
	channel_id?: string;
	error: string;
	/** call_ended only: why the server closed the session (kicked, removed, timeout). */
	reason?: string;
}

export type WSListener = (payload: unknown) => void;

const listeners = new Map<WSEventType, Set<WSListener>>();

export function onWS(event: WSEventType, fn: WSListener): () => void {
	if (!listeners.has(event)) listeners.set(event, new Set());
	listeners.get(event)!.add(fn);
	return () => listeners.get(event)?.delete(fn);
}

function emit(event: WSEventType, payload: unknown) {
	listeners.get(event)?.forEach((fn) => fn(payload));
}

// ── WebSocket Connection Manager ────────────────────────────────────────
// Singleton state to manage either a SharedWorker or a direct connection
let worker: {
	port: {
		postMessage: (msg: any) => void;
		onmessage?: (e: any) => void;
		start: () => void;
	};
	/** SharedWorker only: detaches this tab's port for good. */
	release?: () => void;
} | null = null;

let pageListenersRegistered = false;

// The SharedWorker outlives the page, so the page says when it stops listening. Registered once and aimed at the
// current connection, because signing out and in again replaces the port.
function registerPageListeners() {
	if (pageListenersRegistered || typeof window === 'undefined') return;
	pageListenersRegistered = true;

	window.addEventListener('pagehide', () => {
		if (worker?.release) sendToWorker('LEAVE', null);
	});
	// A page restored from the back/forward cache keeps its port but already left: CONNECT makes it join again.
	window.addEventListener('pageshow', (event) => {
		if (event.persisted && worker?.release) sendToWorker('CONNECT', getFullWsUrl());
	});
}

// Prefix for the WebSocket subprotocol used to carry the session token
// during the handshake (desktop/Wails client only — see getFullWsUrl).
// Must match the backend's wsAuthSubprotocolPrefix in internal/auth/auth.go.
const WS_TOKEN_SUBPROTOCOL_PREFIX = 'cove-token.';

/** Sets the page up to talk to a SharedWorker: events in, commands out, and the fallback if its script never loads. */
function attachSharedWorker(sw: SharedWorker, held: unknown[], token?: string) {
	sw.port.onmessage = (event: MessageEvent) => {
		handleWorkerMessage(event.data);
	};
	sw.port.start();

	worker = {
		port: {
			postMessage: (msg) => sw.port.postMessage(msg),
			start: () => sw.port.start(),
		},
		release: () => {
			sw.port.postMessage({ cmd: 'LEAVE', payload: null });
			sw.port.close();
		},
	};
	console.info('[ws] using SharedWorker');

	// A worker script that cannot be fetched or started fails asynchronously, after the
	// constructor returned, so the try/catch never sees it. Without this the socket never
	// opens: no channel keys arrive and every message stays "[encrypted]".
	const fallBack = () => {
		if (worker?.release == null) return;
		console.warn('[ws] SharedWorker script failed to load, falling back to direct connection');
		sw.port.close();
		worker = null;
		setupDirectConnection();
		const { url, protocols } = getFullWsUrl(token);
		sendToWorker('CONNECT', { url, protocols });
	};
	sw.onerror = fallBack;

	// Without LEAVE the worker (which outlives any single tab) keeps a
	// permanent reference to every tab ever opened, and keeps trying to
	// message the dead ones.
	registerPageListeners();

	// What arrived while the connection was started early (ws/early.ts), in the order it came.
	for (const data of held) handleWorkerMessage(data);
}

export function wsConnect(token?: string): void {
	if (!worker) {
		// SharedWorker is great for multiple tabs, but Wails/Safari often don't support it
		// or it's overkill for a single-window desktop app.
		if (typeof SharedWorker !== 'undefined' && !isWails()) {
			try {
				// The socket may already be opening: ws/early.ts started it before the app loaded.
				const early = takeEarlyConnection();
				if (early?.failed) {
					early.sw.port.close();
					throw new Error('early SharedWorker failed to load');
				}
				attachSharedWorker(early?.sw ?? createSharedWorker(), early?.held ?? [], token);
			} catch (err) {
				console.warn(
					'[ws] SharedWorker failed, falling back to direct connection',
					err,
				);
				setupDirectConnection();
			}
		} else {
			setupDirectConnection();
		}
	}

	// Trigger initial connection or update existing one with new token
	const { url, protocols } = getFullWsUrl(token);
	sendToWorker('CONNECT', { url, protocols });
}

/**
 * The user came back (tab shown, window focused, network back, page restored from the cache): get live now. A
 * missing socket reconnects immediately instead of waiting out its backoff, and one that looks open is tested and
 * replaced if it no longer answers. Does nothing before the first connect and after sign-out.
 */
export function wsWake(): void {
	sendToWorker('WAKE', null);
}

function getFullWsUrl(explicitToken?: string): { url: string; protocols?: string[] } {
	const url = `${getWsUrl()}/ws`;

	// Web client: the session travels via the httpOnly cookie automatically
	// included in the WS handshake — no token needed at all.
	if (!isWails()) {
		return { url };
	}

	// Desktop (Wails) client: its webview doesn't reliably persist httpOnly
	// cookies, so it authenticates via a WebSocket subprotocol instead of a
	// URL query parameter — a token in the URL would leak into server
	// access logs, any intermediate proxy logs, and browser history.
	const token = explicitToken || getDesktopToken() || '';

	if (!token) return { url };

	// '=' padding isn't a legal character in an HTTP token / WS subprotocol
	// value, so it's stripped here and restored server-side.
	const protocols = [`${WS_TOKEN_SUBPROTOCOL_PREFIX}${token.replace(/=+$/, '')}`];
	console.info('[ws] connecting to:', url, 'with token subprotocol');
	return { url, protocols };
}

function setupDirectConnection() {
	console.info('[ws] using direct connection');

	const socketManager = createSocketManager({
		onOpen: () => {
			console.info('[ws-direct] connected');
			handleWorkerMessage({ type: 'WS_OPEN' });
		},
		onMessage: (raw) => {
			try {
				const msg = JSON.parse(raw);
				handleWorkerMessage({ type: 'WS_MESSAGE', payload: msg });
			} catch (e) {
				console.warn('[ws-direct] unparseable message', e);
			}
		},
		onClose: (code) => {
			handleWorkerMessage({ type: 'WS_CLOSE', code });
			if (code === 1000 || code === 1001) {
				console.info('[ws-direct] closed normally');
			} else {
				console.warn(`[ws-direct] closed (${code}), reconnecting...`);
			}
		},
		onError: (err) => {
			// Previously missing entirely on this path (used by the desktop app
			// and any browser without SharedWorker support) — connection errors
			// (TLS/DNS/refused) were silently absorbed into the eventual
			// onclose with no distinct diagnostic signal.
			console.error('[ws-direct] websocket error', err);
		},
	});

	worker = {
		port: {
			postMessage: (msg: any) => {
				const { cmd, payload } = msg;
				if (cmd === 'CONNECT') socketManager.connect(payload?.url ?? getFullWsUrl().url, payload?.protocols);
				else if (cmd === 'DISCONNECT') socketManager.disconnect();
				else if (cmd === 'WAKE') socketManager.wake();
				else if (cmd === 'SEND') socketManager.send(payload);
			},
			start: () => {},
		},
	};
}

function handleWorkerMessage(data: any) {
	const { type, payload, code } = data;
	if (type === 'WS_OPEN') {
		emit('open', null);
	} else if (type === 'WS_CLOSE') {
		// 1008 = the server ended this session (terminated from another device, password change, reset).
		if (code === 1008 && typeof window !== 'undefined') window.dispatchEvent(new Event('auth:unauthorized'));
		emit('close', code);
	} else if (type === 'WS_MESSAGE') {
		handleInbound(payload as { type: string; payload: unknown });
	}
}

function sendToWorker(cmd: string, payload: any) {
	worker?.port.postMessage({ cmd, payload });
}

export function wsDisconnect(): void {
	sendToWorker('DISCONNECT', null);
	// The next sign-in opens a new port: an old one left registered would deliver every event a second time.
	worker?.release?.();
	worker = null;
	useCryptoStore.getState().clearKeys();
}

// ── Inbound Handler ──────────────────────────────────────────────────────
function handleInbound(msg: { type: string; payload: unknown }) {
	switch (msg.type) {
		case 'channel_key': {
			const { channel_id, aes_key } = msg.payload as {
				channel_id: string;
				aes_key: string;
			};
			// Backend (Go) sends bytes as base64 strings
			useCryptoStore
				.getState()
				.setChannelKey(channel_id, base64ToBytes(aes_key));
			emit('channel_key', { channel_id });
			break;
		}
		case 'message':
			emit('message', msg.payload as Message);
			break;
		case 'message_update':
			emit('message_update', msg.payload as Message);
			break;
		case 'message_delete':
			emit(
				'message_delete',
				msg.payload as { channel_id: string; message_id: string },
			);
			break;
		case 'message_delivery':
		case 'message_error':
		case 'reaction_update':
		case 'reaction_error':
		case 'poll_update':
		case 'poll_me':
		case 'poll_error':
		case 'pins_update':
		case 'scheduled_update':
		case 'report_update':
		case 'draft_update':
			emit(msg.type as WSEventType, msg.payload);
			break;
		case 'presence':
			emit('presence', msg.payload);
			break;
		case 'typing':
		case 'typing_stop':
		case 'read_update':
			emit(msg.type as WSEventType, msg.payload);
			break;
		case 'channel_update':
			emit('channel_update', msg.payload);
			break;
		case 'keyboard_update':
			emit('keyboard_update', msg.payload);
			break;
		case 'bot_verified':
			emit('bot_verified', msg.payload);
			break;
		case 'bot_listed':
			emit('bot_listed', msg.payload);
			break;
		case 'server_role_changed':
			emit('server_role_changed', msg.payload);
			break;
		case 'channel_delete':
			emit('channel_delete', msg.payload);
			break;
		case 'channel_prefs':
			emit('channel_prefs', msg.payload);
			break;
		case 'voice_update':
			emit('voice_update', msg.payload);
			break;
		case 'relationship_update':
			emit('relationship_update', msg.payload);
			break;
		case 'video_ready':
			emit('video_ready', msg.payload);
			break;
		case 'whisper_init':
			emit('whisper_init', msg.payload);
			break;
		case 'whisper_accept':
			emit('whisper_accept', msg.payload);
			break;
		case 'whisper_reject':
			emit('whisper_reject', msg.payload);
			break;
		case 'whisper_msg':
			emit('whisper_msg', msg.payload);
			break;
		case 'whisper_close':
			emit('whisper_close', msg.payload);
			break;
		case 'whisper_error':
			emit('whisper_error', msg.payload);
			break;
		case 'call_joined':
		case 'call_publish_answer':
		case 'call_subscribe_offer':
		case 'call_ice_candidate':
		case 'call_participant_joined':
		case 'call_participant_left':
		case 'call_track_state':
		case 'call_error':
		case 'call_ended':
			emit(msg.type as WSEventType, msg.payload);
			break;
		case 'hello':
			// Version/capability handshake, sent on connect and again when an admin switches a feature (Whisper) on
			// or off. The listener in ws.manager refreshes the capability cache that GET /api/version fills.
			emit('hello', msg.payload);
			break;
		default:
			// Forward compatibility (docs/api-standard.md section 5): events from a newer server are ignored.
			logger.debug('[ws-worker] ignoring unknown event type', { type: msg.type });
	}
}

// ── Outbound Helpers ─────────────────────────────────────────────────────
function wsSend(msg: { type: string; payload: unknown }): boolean {
	if (!worker) return false;
	worker.port.postMessage({
		cmd: 'SEND',
		payload: msg,
	});
	return true;
}

export function wsSendWhisperInit(
	sessionId: string,
	targetUserId: string,
	pubKeyBase64: string,
	expiryMode: string,
): boolean {
	return wsSend({
		type: 'whisper_init',
		payload: {
			session_id: sessionId,
			target_user_id: targetUserId,
			pub_key: pubKeyBase64,
			expiry_mode: expiryMode,
		},
	});
}

export function wsSendWhisperAccept(
	sessionId: string,
	pubKeyBase64: string,
): boolean {
	return wsSend({
		type: 'whisper_accept',
		payload: {
			session_id: sessionId,
			pub_key: pubKeyBase64,
		},
	});
}

export function wsSendWhisperReject(
	sessionId: string,
	reason?: string,
): boolean {
	return wsSend({
		type: 'whisper_reject',
		payload: {
			session_id: sessionId,
			reason,
		},
	});
}

export function wsSendWhisperMsg(
	sessionId: string,
	ciphertextBase64: string,
	nonceBase64: string,
	expiresAt?: number | null,
): boolean {
	return wsSend({
		type: 'whisper_msg',
		payload: {
			session_id: sessionId,
			ciphertext: ciphertextBase64,
			nonce: nonceBase64,
			expires_at: expiresAt,
		},
	});
}

export function wsSendWhisperClose(
	sessionId: string,
	reason?: string,
): boolean {
	return wsSend({
		type: 'whisper_close',
		payload: {
			session_id: sessionId,
			reason: reason || 'closed',
		},
	});
}

/** Tells the other members this user is typing in the channel. Ephemeral: the server stores nothing. */
export function wsSendTyping(channelId: string): boolean {
	return wsSend({ type: 'typing', payload: { channel_id: channelId } });
}

/** Tells the other members this user stopped typing (cleared, sent or left the composer). */
export function wsSendTypingStop(channelId: string): boolean {
	return wsSend({ type: 'typing_stop', payload: { channel_id: channelId } });
}

export function wsSendReadReceipt(channelId: string) {
	wsSend({
		type: 'read_receipt',
		payload: { channel_id: channelId },
	});
}

/**
 * Encrypts a text body with the chat's AES-256-GCM key (a fresh 12-byte nonce each time). Used for messages sent at
 * once and for scheduled ones, so both are built the same way. Without a key (development fallback) the bytes are
 * the plain text.
 */
export async function encryptBody(channelId: string, text: string): Promise<{ ciphertext: Uint8Array; nonce: Uint8Array }> {
	const key = useCryptoStore.getState().channelKeys.get(channelId);
	if (key) {
		const iv = crypto.getRandomValues(new Uint8Array(12));
		const cryptoKey = await getChannelCryptoKey(key);
		const encrypted = await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, cryptoKey, new TextEncoder().encode(text));
		return { ciphertext: new Uint8Array(encrypted), nonce: iv };
	}
	// No key yet: encode as plaintext bytes (development fallback)
	console.warn('[ws] no channel key for', channelId, '- sending unencrypted');
	return { ciphertext: new TextEncoder().encode(text), nonce: new Uint8Array(12) };
}

/** The plaintext mention metadata of a message (sent next to the ciphertext); nothing when it mentions nobody. */
export function mentionFields(m?: MentionMeta) {
	if (!m || (m.mentions.length === 0 && !m.mention_everyone && !m.mention_here)) return {};
	return { mentions: m.mentions, mention_everyone: m.mention_everyone, mention_here: m.mention_here };
}

/**
 * Sends an encrypted message payload. The client-side encryption is done here.
 * Currently ships the plaintext as a stub — full AES-256-GCM integration
 * to be wired in Phase 4 with the Web Crypto API.
 */
export async function wsSendMessage(
	channelId: string,
	text: string,
	type: MessageType = 'text',
	compression: string = 'none',
	replyToId?: string,
	mentions?: MentionMeta,
	/** Encrypted link preview (lib/link-preview.ts `encodePreview`); text messages only. */
	preview?: string,
	/** Settings of a `poll` message (plaintext; the question and options are in the encrypted body). */
	poll?: PollSettings,
): Promise<boolean> {
	const { ciphertext, nonce } = await encryptBody(channelId, text);

	return wsSend({
		type: 'message',
		payload: {
			channel_id: channelId,
			type,
			ciphertext: bytesToBase64(ciphertext),
			nonce: bytesToBase64(nonce),
			compression,
			reply_to_id: replyToId,
			...mentionFields(mentions),
			...(preview && type === 'text' ? { preview } : {}),
			...(poll && type === 'poll' ? { poll } : {}),
		},
	});
}

export async function wsEditMessage(
	channelId: string,
	messageId: string,
	text: string,
	mentions?: MentionMeta,
): Promise<boolean> {
	const key = useCryptoStore.getState().channelKeys.get(channelId);
	if (!key) return false;

	const iv = crypto.getRandomValues(new Uint8Array(12));
	const cryptoKey = await getChannelCryptoKey(key);
	const encoded = new TextEncoder().encode(text);
	const encrypted = await crypto.subtle.encrypt(
		{ name: 'AES-GCM', iv },
		cryptoKey,
		encoded,
	);

	return wsSend({
		type: 'message_edit',
		payload: {
			channel_id: channelId,
			message_id: messageId,
			ciphertext: bytesToBase64(new Uint8Array(encrypted)),
			nonce: bytesToBase64(iv),
			...mentionFields(mentions),
		},
	});
}

export function wsDeleteMessage(channelId: string, messageId: string): boolean {
	return wsSend({
		type: 'message_delete',
		payload: {
			channel_id: channelId,
			message_id: messageId,
		},
	});
}

/** Adds (or, with add false, removes) the user's reaction to a message. The chip changes when the server's reaction_update arrives. */
export function wsSetReaction(channelId: string, messageId: string, emoji: string, add: boolean): boolean {
	return wsSend({
		type: add ? 'reaction_add' : 'reaction_remove',
		payload: { channel_id: channelId, message_id: messageId, emoji },
	});
}

/** Sets my whole selection on a poll (option indexes; empty retracts). The server answers with poll_me and poll_update. */
export function wsPollVote(channelId: string, messageId: string, optionIndexes: number[]): boolean {
	return wsSend({
		type: 'poll_vote',
		payload: { channel_id: channelId, message_id: messageId, option_indexes: optionIndexes },
	});
}

/** Closes a poll early (its creator or a channel admin). */
export function wsPollClose(channelId: string, messageId: string): boolean {
	return wsSend({ type: 'poll_close', payload: { channel_id: channelId, message_id: messageId } });
}

// ── WebRTC Calling Outbound Helpers ─────────────────────────────────────
export function wsSendCallJoin(channelId: string, media?: CallMediaJoinRequest): boolean {
	return wsSend({
		type: 'call_join',
		payload: media ? { channel_id: channelId, media } : { channel_id: channelId },
	});
}

export function wsSendCallLeave(channelId: string): boolean {
	return wsSend({
		type: 'call_leave',
		payload: { channel_id: channelId },
	});
}

export function wsSendCallPublishOffer(channelId: string, sdp: RTCSessionDescriptionInit): boolean {
	return wsSend({
		type: 'call_publish_offer',
		payload: { channel_id: channelId, sdp },
	});
}

export function wsSendCallSubscribeAnswer(channelId: string, sdp: RTCSessionDescriptionInit): boolean {
	return wsSend({
		type: 'call_subscribe_answer',
		payload: { channel_id: channelId, sdp },
	});
}

export function wsSendCallICECandidate(
	channelId: string,
	target: 'publish' | 'subscribe',
	candidate: RTCIceCandidateInit,
): boolean {
	return wsSend({
		type: 'call_ice_candidate',
		payload: { channel_id: channelId, target, candidate },
	});
}

export function wsSendCallTrackState(
	channelId: string,
	kind: 'audio' | 'video' | 'screen',
	enabled: boolean,
	trackId?: string,
	streamId?: string,
): boolean {
	return wsSend({
		type: 'call_track_state',
		payload: { channel_id: channelId, kind, enabled, track_id: trackId, stream_id: streamId },
	});
}

export function wsSendCallRequestKeyframe(
	channelId: string,
	userId?: string,
): boolean {
	return wsSend({
		type: 'call_request_keyframe',
		payload: { channel_id: channelId, user_id: userId },
	});
}

// ── Decryption Helper ────────────────────────────────────────────────────
export async function decryptText(
	channelId: string,
	ciphertext: string,
	nonce: string,
): Promise<string> {
	const key = useCryptoStore.getState().channelKeys.get(channelId);
	if (!key) return '[encrypted]';

	try {
		const cryptoKey = await getChannelCryptoKey(key);
		const iv = base64ToBytes(nonce);
		const ct = base64ToBytes(ciphertext);
		const decrypted = await crypto.subtle.decrypt(
			{ name: 'AES-GCM', iv: iv as any },
			cryptoKey,
			ct as any,
		);
		return new TextDecoder().decode(decrypted);
	} catch {
		return '[decryption failed]';
	}
}

export async function decryptMessage(msg: Message): Promise<string> {
	return decryptText(msg.channel_id, msg.ciphertext, msg.nonce);
}
