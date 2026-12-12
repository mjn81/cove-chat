export interface AuthUser {
	/** Server-level role; only present for the signed-in account itself. */
	server_role?: 'owner' | 'admin' | 'moderator';
	id: string;
	username: string;
	domain: string;
	status: string;
	status_preference: string;
	avatar_id?: string;
	avatar_ids?: string[];
	banner_color?: string;
	custom_msg?: string;
	allow_channel_adds?: 'everyone' | 'friends' | 'nobody';
	dm_permission?: 'everyone' | 'friends' | 'nobody';
	friend_request_permission?: 'everyone' | 'nobody';
	/** "Send typing indicators" privacy setting; absent or true means on. */
	send_typing_indicators?: boolean;
	/** "Send read receipts" privacy setting; absent or true means on. Off also hides others' "Seen" from you. */
	send_read_receipts?: boolean;
	token?: string;
}

/** What an invite link resolves to before joining (`GET /api/join/{link}`). */
export interface InvitePreview {
	id: string;
	name: string;
	description?: string;
	avatar_id?: string;
	is_private: boolean;
	member_count: number;
	already_member: boolean;
}

/** Message types a server may send; the client renders the ones in message-types.ts and shows a placeholder for others. */
export type MessageType = 'text' | 'file' | 'voice' | 'video' | 'invite' | 'sticker' | 'bot' | 'poll';

export interface Channel {
	id: string;
	name: string;
	/** `'saved'` for the user's private Saved Messages chat; empty or absent for ordinary channels and DMs. */
	kind?: 'saved' | '';
	description?: string;
	avatar_id?: string;
	is_private: boolean;
	invite_link?: string;
	creator_id: string;
	user_role: number; // 0=Member, 10=Admin, 20=Owner
	/** The channel's own message retention: 0 = inherit the server default, -1 = forever, or 30/90/180/365 days. */
	retention_days?: number;
	/** What actually applies once the server default is counted (0 = messages are kept forever). */
	effective_retention_days?: number;
	/** Channels only: plain members may pin and unpin messages (default: only admins and the owner). */
	members_can_pin?: boolean;
	/** Group channels: plain members can send one message per this many seconds (0 or absent = off). Owners and admins are exempt. */
	slow_mode_seconds?: number;
	/** How many milliseconds you still have to wait before you may send here (0 = now). Relative to when the channel was loaded. */
	slow_mode_retry_ms?: number;
	members: string[];
	member_names?: Record<string, string>;
	member_avatars?: Record<string, string>;
	member_domains?: Record<string, string>;
	member_statuses?: Record<string, string>;
	/** Flags built-in system accounts (this server's Cove account) among the members. */
	member_system?: Record<string, boolean>;
	/** Flags bot accounts among the members (they get a BOT badge). */
	member_bots?: Record<string, boolean>;
	/** Maps a sub-bot member's id to the username of the bot that created it ("via @parent"). */
	member_bot_parents?: Record<string, string>;
	/** Flags the verified (official) bots among the members: the verified badge goes before the BOT tag. */
	member_verified?: Record<string, boolean>;
	member_roles?: Record<string, number>;
	/** Set on a direct message with someone on another server: that server's domain. */
	federated_domain?: string;
	/** Set on a channel of this server that people of other servers are in: those servers' domains. */
	federated_domains?: string[];
	/** Flags members who are on another server. */
	member_remote?: Record<string, boolean>;
	created_at: string;
	unread_count?: number;
	/** Messages that mention you (by name, @everyone or @here) since you last read the chat; counted even when muted. */
	unread_mentions?: number;
	/** When you last read the chat (server value); places the "New messages" divider when the chat is opened. */
	last_read_at?: string;
	/** Your own organisation of this chat (synced across your devices). `muted_until` is null when not muted. */
	muted_until?: string | null;
	pinned?: boolean;
	/** Position among your pinned chats (1 = top); 0 when not pinned. */
	pin_order?: number;
	archived?: boolean;
	last_message_at?: string;
	// Still-encrypted preview of the channel's most recent message, from the
	// backend's ListChannels response — decrypted client-side into
	// last_message_preview (see channels.slice.ts) for the sidebar row.
	last_message_ciphertext?: string;
	last_message_nonce?: string;
	last_message_type?: MessageType;
	last_message_sender_id?: string;
	last_message_id?: string;
	// Client-only: decrypted, formatted preview text for the sidebar row
	// (e.g. "You: hey" or "[voice]"). Populated once on load from the
	// ciphertext fields above, and kept live via WS 'message' events.
	last_message_preview?: string;
}

export interface ExploreChannel {
	id: string;
	name: string;
	description?: string;
	avatar_id?: string;
	/** Servers since the explore-leak fix omit it: a public channel is joined by `id`. Older ones still send it. */
	invite_link?: string;
	member_count: number;
	created_at: string;
}

export interface Message {
	id: string;
	channel_id: string;
	sender_id: string;
	type: MessageType;
	ciphertext: string;
	nonce: string;
	compression: string;
	sent_at: string;
	edited_at?: string;
	reply_to_id?: string;
	/** Who the message mentions: plaintext metadata next to the ciphertext (the server sees it, not the text). */
	mentions?: string[];
	mention_everyone?: boolean;
	mention_here?: boolean;
	/** Encrypted link preview (base64 nonce || ciphertext); decode with `decodePreview` in lib/link-preview.ts. */
	preview?: string;
	/** Only on messages sent to another server: how far they got. */
	delivery?: 'pending' | 'delivered' | 'failed';
	/** Why delivery failed (a short code). */
	delivery_error?: string;
	// Client-only: never sent by the server. Set on a locally-inserted
	// optimistic message while it's in flight or once it's known to have
	// failed to send (e.g. WS disconnected, or no server echo within the
	// delivery timeout).
	pending?: 'sending' | 'failed';
	/** Client-only: a message the server refused for slow mode can be retried once `performance.now()` reaches this. */
	retry_not_before?: number;
	/** Only when listed by the server, and only if the message has reactions; kept up to date by reaction_update. */
	reactions?: ReactionSummary[];
	/** `poll` messages: the plaintext settings the server validates votes against (the question and options are in the encrypted body). */
	poll?: PollSettings;
	/** `poll` messages as listed by the server; kept up to date by poll_update / poll_me. Missing means no votes. */
	poll_state?: PollState;
}

export interface PollSettings {
	/** How many options the encrypted body lists (2 to 10). */
	options: number;
	multiple: boolean;
	anonymous: boolean;
	/** RFC 3339; the poll takes no votes from this moment. */
	closes_at?: string;
}

export interface PollState {
	counts: number[];
	total_voters: number;
	closed: boolean;
	/** The signed-in user's own option indexes. */
	my_votes: number[];
	/** Per option, the first 100 voter ids. Only for a non-anonymous poll: an anonymous poll never lists voters. */
	voters?: string[][];
}

/** One emoji's reactions on a message: a unicode emoji or a custom emoji written :name:. */
export interface ReactionSummary {
	emoji: string;
	count: number;
	/** Whether the signed-in user reacted with it. */
	me: boolean;
	/** The first ten reactors; count is complete. */
	user_ids: string[];
}

export interface Presence {
	last_seen: string;
	current_status: 'online' | 'away' | 'offline';
}

export interface UploadedFile {
	id: string;
	owner_id: string;
	channel_id?: string;
	size: number;
	mime: string;
	thumb_ciphertext?: string;
	thumb_nonce?: string;
	processing_status?: 'ready' | 'processing' | 'failed';
	duration_sec?: number;
	uploaded_at: string;
}

export interface User {
  id: string;
  username: string;
  domain: string;
  status: string;
  avatar_id?: string;
  avatar_ids?: string[];
  banner_color?: string;
  custom_msg?: string;
  allow_channel_adds?: 'everyone' | 'friends' | 'nobody';
  dm_permission?: 'everyone' | 'friends' | 'nobody';
  friend_request_permission?: 'everyone' | 'nobody';
  /** "Send typing indicators" privacy setting; absent or true means on. */
  send_typing_indicators?: boolean;
  /** "Send read receipts" (only for your own account); absent or true means on. */
  send_read_receipts?: boolean;
  /** On a direct message or small group's member list: when this member last read the chat (only if shared with you). */
  last_read_at?: string;
  /** True for bot accounts. */
  is_bot?: boolean;
  /** True for an official bot the server vouches for (the verified badge). Only the server sets it. */
  verified?: boolean;
  /** Set on a sub-bot (a bot created by another bot): the parent bot's id and username. */
  parent_bot_id?: string;
  parent_username?: string;
  /** True for people on another server; `domain` names it. */
  is_remote?: boolean;
}

export type RelationshipType = 'none' | 'requested' | 'friend' | 'blocked';
export type RelationshipAction = 'request' | 'accept' | 'decline' | 'cancel' | 'remove' | 'block' | 'unblock';

export interface RelationshipResponse {
  from_user_id: string;
  to_user_id: string;
  type: RelationshipType;
  user?: User;
  created_at?: string;
  updated_at?: string;
}

export interface SkippedMember {
  user_id: string;
  reason: string;
}

export interface AddMembersResponse {
  added: string[];
  skipped: SkippedMember[];
}

