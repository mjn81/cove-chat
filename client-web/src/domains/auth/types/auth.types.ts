/** Public sign-up policy and instance flags from `GET /api/server-info` (mirrors the backend `ServerInfoResponse`). */
export interface PublicServerInfo {
	registration_mode: 'open' | 'invite_only' | 'closed';
	needs_owner: boolean;
	/** True on a public demo instance: data resets and nothing private should be entered. */
	demo?: boolean;
	/** True when sign-up needs a solved proof-of-work challenge (an admin enabled it); false for the first account. */
	captcha_required?: boolean;
	/** Present when the server asks people to accept a privacy notice at sign-up. `text` is Markdown. */
	privacy_notice?: { version: string; text: string };
	/** True when the admin enabled `POST /api/link-preview` (the server then sees previewed URLs). Absent/false by default. */
	link_preview?: boolean;
	/** Present when the admin enabled the GIF picker (`[gifs]` in config); the composer shows the GIF tab only then. */
	gifs?: { provider: string; attribution: string };
	/** Present when the admin enabled push notifications: the VAPID public key browsers subscribe with. */
	push?: { vapid_public_key: string; unified_push: boolean };
	/** Largest upload the server accepts, in MiB; the drop zones show it. */
	max_file_size_mb?: number;
	/** Largest video message in MiB (`server.max_video_size_mb`); absent on older servers, which allow 50. */
	max_video_size_mb?: number;
	/** Longest video message in seconds (`server.max_video_duration_sec`); absent on older servers, which allow 60. */
	max_video_duration_sec?: number;
}
