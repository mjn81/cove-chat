import { useAppStore } from '@/store/store';
import i18n from '@/i18n';
import { buildDesktopNotification, type DesktopNotificationOptions } from '@/domains/desktop/utils/desktop-notification';
import { avatarThumbnail } from '@/lib/avatar-thumbnail';
import { SYSTEM_AVATAR_ID } from '@/domains/desktop/utils/sender-avatar';
import { ShowDesktopNotification } from '@/wailsjs/go/main/App';
import { activeAppearance } from '@/domains/themes/utils/popup-appearance';
import { isWails } from './wails';

/**
 * Notification Sound Utility
 */

export type SoundType = 'new-group' | 'message' | 'file-upload' | 'whisper';

/** Looping ringtone for incoming calls (see `lib/ringtone.ts`). */
export const CALL_RING_PATH = '/call-ring.wav';

const SOUND_PATHS: Record<SoundType, string> = {
  'new-group': '/new-group-notif.mp3',
  'message': '/message-notif.mp3',
  'file-upload': '/file-message-notif.mp3',
  whisper: '/whisper-request.wav',
};

const soundElements = new Map<SoundType, HTMLAudioElement>();

/** Plays a notification sound. Safely handles browser restrictions. */
export function playNotificationSound(type: SoundType) {
  const { enableNotificationSounds } = useAppStore.getState();
  if (!enableNotificationSounds) return;

  try {
    // One element per sound, reused. It is paused and rewound as soon as it ends, so no media element keeps the OS
    // audio session open between messages.
    let audio = soundElements.get(type);
    if (!audio) {
      audio = new Audio(SOUND_PATHS[type]);
      audio.volume = 0.3; // Subtle volume
      audio.preload = 'none';
      audio.addEventListener('ended', () => {
        audio!.pause();
        audio!.currentTime = 0;
      });
      soundElements.set(type, audio);
    } else {
      audio.currentTime = 0;
    }
    audio.play().catch(err => {
      // Browsers often block autoplay sounds until the user interacts with the page.
      // We log this as debug only to avoid cluttering the console.
      console.debug(`[notifications] Sound playback blocked for ${type}:`, err.message);
    });
  } catch (err) {
    console.warn(`[notifications] Error playing sound ${type}:`, err);
  }
}

/** Requests permission for browser desktop notifications. */
export async function requestNotificationPermission() {
  if (isWails()) return 'granted'; // Wails handles this natively
  if (!('Notification' in window)) return 'denied';
  if (Notification.permission === 'granted') return 'granted';
  return await Notification.requestPermission();
}

interface BrowserNotificationOptions extends DesktopNotificationOptions {
  icon?: string;
  /** Notifications with the same tag replace each other; messages, calls and whispers use different ones. */
  tag?: string;
  /** Keeps the notification on screen until the user acts (incoming calls). */
  requireInteraction?: boolean;
}

/** Shows a browser desktop notification (or the native one in the desktop app). */
export function showBrowserNotification(title: string, body: string, options: BrowserNotificationOptions = {}) {
  const { enableDesktopNotifications } = useAppStore.getState();
  if (!enableDesktopNotifications) return;

  if (isWails()) {
    // The desktop app shows its own popup (or the system notification, depending on the user's choice there).
    const { themeId, customTheme, mode } = useAppStore.getState();
    const look = activeAppearance(themeId, customTheme, mode);
    const appearance = { dark: look.dark, tokens: look.tokens, lang: i18n.language || 'en' };
    // With a known sender the popup is titled with their name; the original title becomes the secondary text.
    const popupTitle = options.sender ? options.sender.name : title;
    const opts = { ...options, subtitle: options.subtitle ?? (options.sender ? title : undefined), ttlMs: options.ttlMs ?? (options.requireInteraction ? 30_000 : 0) };
    // The popup runs in another process with no session, so the sender's photo travels as a small thumbnail. It
    // is fetched with a short cap so a slow download never delays the notification itself.
    const thumb =
      options.sender?.avatarId && options.sender.avatarId !== SYSTEM_AVATAR_ID
        ? Promise.race([avatarThumbnail(options.sender.avatarId), new Promise<null>((r) => setTimeout(() => r(null), 1500))])
        : Promise.resolve(null);
    void thumb
      .then((avatar) => ShowDesktopNotification(buildDesktopNotification(popupTitle, body, opts, appearance, avatar)))
      .catch(() => {});
    return;
  }

  if (!('Notification' in window) || Notification.permission !== 'granted') return;
  
  // Only show if the tab is not focused
  if (document.visibilityState === 'visible' && document.hasFocus()) return;

  const notif = new Notification(title, {
    body,
    icon: options.icon || '/logo192.png', // Fallback to app logo
    tag: options.tag ?? 'cove-msg', // Consolidate multiple notifications
    requireInteraction: options.requireInteraction,
    silent: true, // We play our own custom sounds
  });

  notif.onclick = () => {
    window.focus();
    notif.close();
  };
}
