package com.cove.chat.data.remote

import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull

/** `invite_refused`: a remote server refused the federated invitation of [address] to [channelId]. */
data class InviteRefused(val channelId: String, val address: String)

private const val ROLE_ADMIN = 10

/**
 * Reads an `invite_refused` frame. The fields normally sit in `payload`; a flat frame (fields next to `type`) is
 * accepted too. Returns null when the channel id is missing.
 */
fun parseInviteRefused(root: JsonObject): InviteRefused? {
    val body = (root["payload"] as? JsonObject)?.takeIf { it["channel_id"] != null } ?: root
    val channelId = (body["channel_id"] as? JsonPrimitive)?.contentOrNull?.takeIf { it.isNotBlank() } ?: return null
    val address = (body["address"] as? JsonPrimitive)?.contentOrNull.orEmpty()
    return InviteRefused(channelId, address)
}

/** Only channel admins and owners are told about a refused invitation (same rule as the web client). */
fun shouldNotifyInviteRefused(role: Int?): Boolean = role != null && role >= ROLE_ADMIN

/** English source text of the notice; translated through the app's string tables. */
fun inviteRefusedText(address: String): String = "$address could not be invited: their server did not accept it."
