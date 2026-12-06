package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive

/**
 * The caller's own per-chat prefs: answer of `PATCH /api/channels/{id}/me`, items of `PUT /api/channels/pins/order`
 * and payload of the `channel_prefs` WebSocket event.
 */
@Serializable
data class ChannelPrefs(
    @SerialName("channel_id") val channelId: String,
    @SerialName("muted_until") val mutedUntil: String? = null,
    val pinned: Boolean = false,
    @SerialName("pin_order") val pinOrder: Int = 0,
    val archived: Boolean = false
)

@Serializable
data class PinOrderRequest(@SerialName("channel_ids") val channelIds: List<String>)

@Serializable
data class PinOrderResponse(val items: List<ChannelPrefs> = emptyList())

/** Same chat with [p] applied (the prefs of one chat from the server or a `channel_prefs` event). */
fun Channel.withPrefs(p: ChannelPrefs): Channel =
    copy(mutedUntil = p.mutedUntil, pinned = p.pinned, pinOrder = p.pinOrder, archived = p.archived)

/**
 * Body of `PATCH /api/channels/{id}/me`. Only the given parts are sent; [clearMute] sends `"muted_until": null`
 * (a plain nullable field would be left out of the JSON, so the body is built by hand).
 */
fun prefsPatchBody(
    mutedUntil: String? = null,
    clearMute: Boolean = false,
    pinned: Boolean? = null,
    pinOrder: Int? = null,
    archived: Boolean? = null
): JsonObject {
    val m = linkedMapOf<String, kotlinx.serialization.json.JsonElement>()
    if (clearMute) m["muted_until"] = JsonNull else if (mutedUntil != null) m["muted_until"] = JsonPrimitive(mutedUntil)
    if (pinned != null) m["pinned"] = JsonPrimitive(pinned)
    if (pinOrder != null) m["pin_order"] = JsonPrimitive(pinOrder)
    if (archived != null) m["archived"] = JsonPrimitive(archived)
    return JsonObject(m)
}
