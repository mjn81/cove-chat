package com.cove.chat.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.DoneAll
import androidx.compose.material.icons.outlined.ErrorOutline
import androidx.compose.material.icons.outlined.Public
import androidx.compose.material.icons.outlined.Schedule
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme

/*
 * Federation: people and direct messages on other Cove servers, addressed as `name@server`. Mirrors
 * client-web/src/domains/federation (utils/federation.ts and components/remote-badge.tsx, delivery-status.tsx).
 */

/** A parsed `name@server` address. */
data class FederatedAddress(val name: String, val domain: String)

// The server decides what is valid; this only tells an address apart from an ordinary search. The last "@"
// separates, and a leading one (as in "@name@server") is tolerated. Same expression as the web client.
private val ADDRESS = Regex(
    "^@?([^@\\s][^@]{0,63})@((?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\\.)+[a-z][a-z0-9-]{0,61}[a-z0-9])$",
    RegexOption.IGNORE_CASE
)

/** Reads a search query as an address of someone on another server, or null when the text is not an address. */
fun parseFederatedAddress(text: String): FederatedAddress? {
    val match = ADDRESS.matchEntire(text.trim()) ?: return null
    val name = match.groupValues[1].trim()
    if (name.isEmpty()) return null
    return FederatedAddress(name, match.groupValues[2].lowercase())
}

/** `name@server`, the way a person on another server is written. */
fun formatFederatedAddress(name: String, domain: String): String = "$name@$domain"

// Why a message could not be delivered to the other server (the backend's machine reasons). The English
// sentence is the source string; `t` looks up the translation.
private val deliveryReasons = mapOf(
    "queue_full" to "Too many messages are waiting for that server.",
    "expired" to "The server could not be reached for a week.",
    "refused" to "The recipient does not accept it.",
    "peer_removed" to "That server was removed.",
    "not_allowed" to "That server is no longer allowed.",
    "file_too_large" to "The file is too large for that server.",
    "file_invalid" to "The file could not be copied.",
    "unknown_recipient" to "The recipient no longer exists.",
    "unsupported_username" to "Your username cannot be used with other servers."
)

/** The translated explanation of why a message did not reach the other server. */
fun deliveryReasonText(reason: String?): String =
    t(deliveryReasons[reason] ?: "The other server did not accept it.")

/** Marks a person or a conversation as being on another server, naming it (web `RemoteBadge`). */
@Composable
fun RemoteBadge(domain: String, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val label = t("On another server: $domain")
    Row(
        modifier
            .semantics { contentDescription = label }
            .clip(CoveShapes.sm)
            .border(1.dp, c.border, CoveShapes.sm)
            .background(c.card)
            .padding(horizontal = 5.dp, vertical = 1.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(Icons.Outlined.Public, null, tint = c.textMuted, modifier = Modifier.size(10.dp))
        Spacer(Modifier.width(2.dp))
        Text(
            domain, color = c.textMuted, fontSize = 10.sp, fontWeight = FontWeight.Medium,
            maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.widthIn(max = 120.dp)
        )
    }
}

/** Marks a channel of this server that people of other servers are in (web `SharedBadge`). */
@Composable
fun SharedBadge(domains: List<String>, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val title = t("Shared with other servers: ${domains.joinToString(", ")}")
    Row(
        modifier
            .semantics { contentDescription = title }
            .clip(CoveShapes.sm)
            .border(1.dp, c.border, CoveShapes.sm)
            .background(c.card)
            .padding(horizontal = 5.dp, vertical = 1.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(Icons.Outlined.Public, null, tint = c.textMuted, modifier = Modifier.size(10.dp))
        Spacer(Modifier.width(2.dp))
        Text(
            if (domains.size == 1) "Shared with 1 server" else "Shared with ${domains.size} servers",
            color = c.textMuted, fontSize = 10.sp, fontWeight = FontWeight.Medium, maxLines = 1
        )
    }
}

/**
 * How far one of your own messages got towards the other server, in a federated DM. The delivered state is the
 * small double-check tick that sits at the end of the message's last text line (WhatsApp style, like the web);
 * pending and failed render as their own little line under the message via [DeliveryStatusLine].
 */
@Composable
fun DeliveryTick(domain: String, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    Icon(
        Icons.Outlined.DoneAll,
        contentDescription = t("Delivered to $domain"),
        tint = LocalBubbleMeta.current ?: c.textMuted.copy(alpha = 0.7f),
        modifier = modifier.size(12.dp)
    )
}

/** The "waiting" and "failed" delivery states, as a small line under the message bubble (web's block form). */
@Composable
fun DeliveryStatusLine(domain: String, state: String, error: String?, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    when (state) {
        "pending" -> Row(modifier, verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            Icon(Icons.Outlined.Schedule, null, tint = c.textMuted, modifier = Modifier.size(10.dp))
            Text(
                "Waiting to be delivered to $domain", color = c.textMuted, fontSize = 10.sp,
                maxLines = 1, overflow = TextOverflow.Ellipsis
            )
        }
        "failed" -> Row(modifier, verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            Icon(Icons.Outlined.ErrorOutline, null, tint = MaterialTheme.colorScheme.error, modifier = Modifier.size(10.dp))
            // Built as one already-translated string (the reason must not feed the failed-prefix pattern again).
            Text(
                AnnotatedString(t("Not delivered to $domain.") + " " + deliveryReasonText(error)),
                color = MaterialTheme.colorScheme.error, fontSize = 10.sp, maxLines = 2,
                overflow = TextOverflow.Ellipsis
            )
        }
    }
}
