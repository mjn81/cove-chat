package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** The `gifs` block of `/api/server-info`; present only while the admin has the GIF picker on. */
@Serializable
data class GifInfo(
    val provider: String = "",
    /** The credit line the provider's terms require, shown under the picker ("Powered by GIPHY"). */
    val attribution: String = "",
)

/** One GIF in a picker listing. Bytes come from `/api/gifs/{id}/media`; provider URLs never reach the app. */
@Serializable
data class GifResult(
    val id: String,
    val title: String? = null,
    val width: Int = 0,
    val height: Int = 0,
)

/** One page of trending or search results; [next] is the cursor for the following page, null/empty at the end. */
@Serializable
data class GifPage(
    val results: List<GifResult> = emptyList(),
    @SerialName("next") val next: String? = null,
)
