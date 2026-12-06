import { useState } from 'react';

/**
 * Whether the chat list shows the "Archived" view. The user opens it on request; it closes by itself when the last
 * archived chat leaves it (unarchived, or brought back by a new message). The request is forgotten at that point:
 * otherwise archiving another chat later, here or on another device, would throw the user into a view they had
 * already left.
 */
export function useArchivedView(archivedCount: number) {
	const [requested, setRequested] = useState(false);
	// Adjusted while rendering (React's way to derive state from a changing input) so no frame shows a stale request.
	if (archivedCount === 0 && requested) setRequested(false);
	return { showArchived: requested && archivedCount > 0, setShowArchived: setRequested };
}
