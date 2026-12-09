/**
 * Finds the web links in a message. Runs on the client over decrypted text only: the server never sees message
 * content, so it cannot do this. The Android client has the same rules (`LinkExtract.kt`) and the same test cases.
 *
 * Rules: only `http(s)://` and `www.` links count (other schemes such as `javascript:`, `mailto:` and `ftp:` are
 * ignored); `[text](url)` markdown links yield the url, not the text; trailing sentence punctuation and an
 * unbalanced closing parenthesis are not part of a link; duplicates collapse, keeping first-seen order.
 */

export interface ExtractedLink {
	/** Absolute URL; `www.` links get `https://` in front. */
	url: string;
	/** Host in lower case without a leading `www.`. */
	domain: string;
}

// `[text](url)`: the url may contain one level of balanced parentheses (Wikipedia style).
const MARKDOWN_LINK = /\[[^\]]*\]\(\s*((?:https?:\/\/|www\.)[^\s()]*(?:\([^\s()]*\)[^\s()]*)*)\s*\)/gi;
const BARE_LINK = /(?:https?:\/\/|www\.)[^\s<>"'`]+/gi;
const TRAILING_PUNCTUATION = /[.,!?;:'"\]}*_~\\]$/;
const HOST = /^https?:\/\/(?:[^/?#@]*@)?([^/?#:]+)/i;

/** Trims sentence punctuation and an unbalanced `)` off the end of a matched link. */
function trimLink(raw: string): string {
	let url = raw;
	for (;;) {
		if (TRAILING_PUNCTUATION.test(url)) {
			url = url.slice(0, -1);
		} else if (url.endsWith(')') && count(url, ')') > count(url, '(')) {
			url = url.slice(0, -1);
		} else {
			return url;
		}
	}
}

function count(s: string, ch: string): number {
	let n = 0;
	for (const c of s) if (c === ch) n++;
	return n;
}

function toLink(raw: string): ExtractedLink | null {
	const url = trimLink(raw);
	const absolute = /^www\./i.test(url) ? `https://${url}` : url;
	const host = HOST.exec(absolute)?.[1];
	if (!host || !/[\p{L}\p{N}]/u.test(host)) return null;
	return { url: absolute, domain: host.toLowerCase().replace(/^www\./, '') };
}

/** The host of an absolute http(s) url as {@link ExtractedLink.domain} defines it; the url itself when it has none. */
export function domainOf(url: string): string {
	const host = HOST.exec(url)?.[1];
	return host ? host.toLowerCase().replace(/^www\./, '') : url;
}

/**
 * @param text - Decrypted message text (or a file caption).
 * @returns The distinct links (markdown links first, then bare ones, each in text order); empty when there are none.
 */
export function extractLinks(text: string): ExtractedLink[] {
	if (!text) return [];
	const found: ExtractedLink[] = [];
	const seen = new Set<string>();
	const add = (raw: string) => {
		const link = toLink(raw);
		if (link && !seen.has(link.url)) {
			seen.add(link.url);
			found.push(link);
		}
	};
	// Markdown links first, then blank them out so their url is not found a second time as a bare link.
	const rest = text.replace(MARKDOWN_LINK, (_m, url: string) => {
		add(url);
		return ' ';
	});
	for (const m of rest.matchAll(BARE_LINK)) add(m[0]);
	return found;
}
