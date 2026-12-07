import { describe, expect, it } from 'vitest';
import { TOKEN_GROUPS } from './token-groups';
import { THEME_TOKEN_NAMES } from './tokens';

/** Still accepted in old .covetheme files, but bubbles have no outline any more, so the editor does not offer them. */
const RETIRED_FROM_EDITOR = ['message-incoming-border', 'message-own-border'];

describe('TOKEN_GROUPS', () => {
	it('lists every allow-listed token exactly once, except the retired bubble outlines', () => {
		const all = TOKEN_GROUPS.flatMap((g) => g.tokens);
		const expected = THEME_TOKEN_NAMES.filter((n) => !RETIRED_FROM_EDITOR.includes(n));
		expect([...all].sort()).toEqual([...expected].sort());
	});

	it('keeps the retired tokens in the schema', () => {
		for (const name of RETIRED_FROM_EDITOR) expect(THEME_TOKEN_NAMES).toContain(name);
	});
});
