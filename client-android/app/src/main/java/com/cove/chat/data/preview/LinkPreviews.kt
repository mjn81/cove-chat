package com.cove.chat.data.preview

import android.util.Base64
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import java.util.concurrent.ConcurrentHashMap

/** A page fetched for the composer: its metadata and, when it had one that fit, the scaled thumbnail ready to upload. */
class ReadyPreview(val page: FetchedPage, val image: PreviewImageEncoder.Encoded?)

/**
 * Sender side of link previews: fetches (cached per URL for the session), then turns the result into the encrypted
 * `preview` value of a message. Receivers never come here; they only decrypt and draw ([LinkPreviewPayload.decode]).
 */
object LinkPreviews {
    private val fetcher by lazy { LinkPreviewFetcher() }
    // ConcurrentHashMap refuses null values, so a failed fetch is cached as an empty list.
    private val cache = ConcurrentHashMap<String, List<ReadyPreview>>()

    /** Fetch result for [url] (a miss is remembered too, so retyping does not hit the site again); null when no card can be built. */
    suspend fun load(url: String): ReadyPreview? {
        cache[url]?.let { return it.firstOrNull() }
        val page = fetcher.fetch(url)
        val ready = page?.let { p ->
            val image = p.meta.imageUrl?.let { fetcher.fetchImage(it) }?.let { PreviewImageEncoder.encode(it.bytes) }
            ReadyPreview(p, image)
        }
        cache[url] = listOfNotNull(ready)
        return ready
    }

    fun cached(url: String): Boolean = cache.containsKey(url)

    /**
     * The `preview` field for a message whose first link is [typedUrl]: the card data is encrypted with the channel
     * key, its thumbnail is encrypted and uploaded like any file. [typedUrl] is the card's url (so it matches the
     * message's first link on every client, even when the page redirected or names another canonical address).
     * Null without a channel key. A failed thumbnail upload only drops the thumbnail.
     */
    suspend fun buildPayload(channelId: String, typedUrl: String, ready: ReadyPreview): String? {
        val key = CryptoManager.getChannelKey(channelId) ?: return null
        val meta = ready.page.meta
        val img = ready.image?.let { uploadImage(channelId, it) }
        return LinkPreviewPayload.encode(key, LinkPreview(typedUrl, meta.siteName, meta.title, meta.description, img))
    }

    private suspend fun uploadImage(channelId: String, img: PreviewImageEncoder.Encoded): PreviewImage? {
        val (cipher, nonce) = CryptoManager.encryptBytes(channelId, img.jpeg) ?: return null
        val uploaded = CoveApp.instance.apiClient.uploadFile(cipher, "image/jpeg", channelId).getOrNull() ?: return null
        return PreviewImage(uploaded.id, Base64.encodeToString(nonce, Base64.NO_WRAP), "image/jpeg", img.w, img.h)
    }

    /** Receiver side: the card of [preview] (a message's `preview` field) if it decrypts and still matches the text. */
    fun cardFor(channelId: String, text: String, preview: String?): LinkPreview? {
        if (preview.isNullOrEmpty()) return null
        val key = CryptoManager.getChannelKey(channelId) ?: return null
        val card = LinkPreviewPayload.decode(key, preview) ?: return null
        return card.takeIf { LinkPreviewPayload.matchesFirstLink(text, it.url) }
    }
}
