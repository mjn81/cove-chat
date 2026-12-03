import { describe, expect, it, vi } from 'vitest';

const setTrayLabels = vi.fn(() => Promise.resolve());
vi.mock('@/wailsjs/go/main/App', () => ({ SetTrayLabels: (...args: unknown[]) => setTrayLabels(...(args as [])) }));

import i18n from '@/i18n';
import { sendTrayLabels } from './tray-labels';

describe('sendTrayLabels', () => {
	it('sends the tray texts in the app language', async () => {
		await i18n.changeLanguage('tr');
		sendTrayLabels(i18n);
		expect(setTrayLabels).toHaveBeenLastCalledWith("Cove'u aç", 'Sistem tepsisinde çalışmaya devam et', 'Bilgisayarla birlikte başlat', "Cove'dan çık");
		await i18n.changeLanguage('en');
		sendTrayLabels(i18n);
		expect(setTrayLabels).toHaveBeenLastCalledWith('Open Cove', 'Keep running in the tray', 'Start with your computer', 'Quit Cove');
	});
});
