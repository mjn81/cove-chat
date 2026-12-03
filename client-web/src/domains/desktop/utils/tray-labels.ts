import type { i18n as I18n } from 'i18next';
import { SetTrayLabels } from '@/wailsjs/go/main/App';
import { isWails } from '@/utils/wails';

/** Sends the desktop tray menu its texts in the current language. */
export function sendTrayLabels(i18n: I18n): void {
	const t = i18n.getFixedT(i18n.language);
	void SetTrayLabels(t('desktopSettings.trayOpen'), t('desktopSettings.closeToTray'), t('desktopSettings.autostart'), t('desktopSettings.trayQuit')).catch(
		() => {},
	);
}

/** Keeps the desktop tray menu in the app language: now and after every language change. Does nothing in a browser. */
export function syncTrayLabels(i18n: I18n): void {
	if (!isWails()) return;
	sendTrayLabels(i18n);
	i18n.on('languageChanged', () => sendTrayLabels(i18n));
}
