/** Zero-pads a number to two digits. */
const pad2 = (n: number) => String(n).padStart(2, '0');

/** `YYYY-MM-DD` of a timestamp in the user's local time. */
export function formatLocalDate(sentAt: string | number | Date): string {
	const d = new Date(sentAt);
	return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

/**
 * The attribution line put above a message saved to Saved Messages:
 * `↪ <label> <sourceLabel> · YYYY-MM-DD`. The Android client builds the identical string.
 *
 * @param sourceLabel - `#channelname` for a named channel, the other person's username for a DM.
 * @param sentAt - When the ORIGINAL message was sent (shown as a local date).
 * @param label - The localized "Saved from".
 */
export function buildSavedAttribution({
	sourceLabel,
	sentAt,
	label,
}: {
	sourceLabel: string;
	sentAt: string | number | Date;
	label: string;
}): string {
	return `↪ ${label} ${sourceLabel} · ${formatLocalDate(sentAt)}`;
}
