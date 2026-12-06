/** Number of equal columns for a given grid width in px. */
export function gifColumns(width: number): number {
	return width >= 460 ? 4 : width >= 300 ? 3 : 2;
}
