/**
 * A stable hue (0 to 359) for a sender, so the same person keeps the same name colour in every chat. The name
 * colour itself is built from this hue at fixed saturation and lightness (dark enough on light bubbles, light
 * enough on dark ones), so any hue reaches contrast.
 *
 * @param id The sender's user id.
 */
export function senderHue(id: string): number {
	let h = 0;
	for (let i = 0; i < id.length; i++) h = (h * 31 + id.charCodeAt(i)) >>> 0;
	return h % 360;
}
