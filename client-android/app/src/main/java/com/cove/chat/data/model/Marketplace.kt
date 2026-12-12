package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

/*
 * DTOs of the Bot Marketplace admin API (`/api/admin/marketplace`, docs/marketplace.md). Mirrors client-web
 * `domains/admin/types/marketplace.types.ts`; every field has a default so a newer server still parses.
 */

@Serializable
data class MarketOption(val value: String, val label: String = "")

/** One setting of a marketplace bot. [type] is string, text, number, select, channel or bool. */
@Serializable
data class MarketField(
    val key: String,
    val type: String = "string",
    val label: String = "",
    val help: String = "",
    @SerialName("default") val defaultValue: JsonElement? = null,
    val required: Boolean = false,
    val options: List<MarketOption> = emptyList(),
    val min: Double? = null,
    val max: Double? = null,
    @SerialName("max_length") val maxLength: Int = 0
)

/** Name and descriptions in one language; [config] maps a field key (`key.help`, `key.option`) to its translated text. */
@Serializable
data class MarketTranslation(
    val name: String = "",
    val short: String = "",
    val long: String = "",
    val config: Map<String, String> = emptyMap()
)

@Serializable
data class MarketCommand(val name: String, val description: String = "")

@Serializable
data class MarketInstallRef(
    @SerialName("bot_id") val botId: String,
    val username: String = "",
    val version: String = "",
    @SerialName("update_available") val updateAvailable: Boolean = false
)

@Serializable
data class MarketItem(
    val id: String,
    val name: String = "",
    val username: String = "",
    val short: String = "",
    val long: String = "",
    val translations: Map<String, MarketTranslation> = emptyMap(),
    val author: String = "",
    val version: String = "",
    val category: String = "",
    @SerialName("avatar_url") val avatarUrl: String = "",
    @SerialName("min_server_version") val minServerVersion: String = "",
    val kind: String = "",
    /** False when this server is older than [minServerVersion]. */
    val compatible: Boolean = true,
    val config: List<MarketField> = emptyList(),
    val commands: List<MarketCommand> = emptyList(),
    val installs: List<MarketInstallRef> = emptyList()
)

/** The catalog and where it came from: `remote`, `stale` (last good copy) or `builtin` (shipped with the server). */
@Serializable
data class MarketList(
    val enabled: Boolean = true,
    val source: String = "remote",
    /** Why the site's catalog was not used (fetch_failed, bad_signature, no_public_key, invalid_catalog, unsigned). */
    val error: String = "",
    val signed: Boolean = false,
    @SerialName("server_version") val serverVersion: String = "",
    val categories: List<String> = emptyList(),
    val items: List<MarketItem> = emptyList()
)

@Serializable
data class MarketInstalled(
    @SerialName("bot_id") val botId: String,
    val username: String = "",
    @SerialName("marketplace_id") val marketplaceId: String = "",
    val name: String = "",
    val version: String = "",
    val kind: String = "",
    val config: Map<String, JsonElement> = emptyMap(),
    @SerialName("config_schema") val configSchema: List<MarketField> = emptyList(),
    val channels: List<String> = emptyList(),
    @SerialName("latest_version") val latestVersion: String = "",
    @SerialName("update_available") val updateAvailable: Boolean = false,
    /** True when every member of the server can find and message the bot. */
    val listed: Boolean = true
)

@Serializable
data class MarketInstalledList(val items: List<MarketInstalled> = emptyList())

@Serializable
data class MarketInstallRequest(val id: String, val config: Map<String, JsonElement> = emptyMap(), val listed: Boolean = true)

@Serializable
data class MarketConfigRequest(val config: Map<String, JsonElement> = emptyMap())
