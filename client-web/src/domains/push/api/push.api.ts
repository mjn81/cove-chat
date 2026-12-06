import { apiClient, request } from '@/api/client';

/** Body of `POST /api/push/subscriptions` for a browser (`PushSubscription.toJSON()` plus the provider). */
export interface PushSubscribePayload {
	provider: 'webpush';
	endpoint: string;
	keys: { p256dh: string; auth: string };
	/** Mirrors the "notify for @everyone in muted chats" switch of this device. */
	notify_all_in_muted: boolean;
}

export interface PushSubscriptionStatus {
	subscribed: boolean;
	provider?: string;
	notify_all_in_muted?: boolean;
}

/** Registers (or replaces) the push subscription of this session. */
export function apiPushSubscribe(body: PushSubscribePayload) {
	return request<PushSubscriptionStatus>(apiClient.post('/api/push/subscriptions', body));
}

/** Removes the push subscription of this session. */
export function apiPushUnsubscribe() {
	return request<{ status: string }>(apiClient.delete('/api/push/subscriptions'));
}

/** Whether this session has a push subscription on the server. */
export function apiPushStatus() {
	return request<PushSubscriptionStatus>(apiClient.get('/api/push/subscriptions'));
}
