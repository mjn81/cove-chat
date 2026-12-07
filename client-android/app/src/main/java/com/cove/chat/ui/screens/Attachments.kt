package com.cove.chat.ui.screens

import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveType
import androidx.compose.material3.MaterialTheme
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.I18nToast
import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.net.Uri
import android.os.Build
import android.provider.OpenableColumns
import android.util.Base64
import android.util.LruCache
import android.widget.Toast
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.InsertDriveFile
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import com.cove.chat.ui.components.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.blur
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.foundation.layout.aspectRatio
import com.cove.chat.ui.components.BubbleTimeOverlay
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import androidx.core.content.FileProvider
import com.github.luben.zstd.Zstd
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.model.FileMeta
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import java.io.ByteArrayOutputStream
import java.io.File

private const val MAX_ATTACHMENT_BYTES = 25 * 1024 * 1024
private val metaJson = Json { ignoreUnknownKeys = true; explicitNulls = false }

/** Decoded-image cache keyed by file id so scrolling doesn't re-download and re-decrypt. */
internal val imageCache = object : LruCache<String, Bitmap>(24 * 1024 * 1024) {
    override fun sizeOf(key: String, value: Bitmap) = value.byteCount
}

private fun displayName(context: Context, uri: Uri): String =
    context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use {
        if (it.moveToFirst()) it.getString(0) else null
    } ?: "file"

/** Downscales (max 1920px) and re-encodes as WebP like the web client's `compressImageFile`; keeps the original if not smaller. */
private fun compressImage(bytes: ByteArray): ByteArray? {
    val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    BitmapFactory.decodeByteArray(bytes, 0, bytes.size, bounds)
    if (bounds.outWidth <= 0) return null
    var sample = 1
    while (maxOf(bounds.outWidth, bounds.outHeight) / sample > 3840) sample *= 2
    val bmp = BitmapFactory.decodeByteArray(bytes, 0, bytes.size, BitmapFactory.Options().apply { inSampleSize = sample }) ?: return null
    val scale = minOf(1f, 1920f / maxOf(bmp.width, bmp.height))
    val scaled = if (scale < 1f) Bitmap.createScaledBitmap(bmp, (bmp.width * scale).toInt(), (bmp.height * scale).toInt(), true) else bmp
    val out = ByteArrayOutputStream()
    val format = if (Build.VERSION.SDK_INT >= 30) Bitmap.CompressFormat.WEBP_LOSSY else @Suppress("DEPRECATION") Bitmap.CompressFormat.WEBP
    scaled.compress(format, 82, out)
    return out.toByteArray().takeIf { it.size < bytes.size }
}

/** <=48px WebP preview of an image (the web client shows it blurred until the full file loads). */
fun thumbnailWebp(imageBytes: ByteArray): ByteArray? {
    val bmp = BitmapFactory.decodeByteArray(imageBytes, 0, imageBytes.size) ?: return null
    return thumbnailWebp(bmp)
}

fun thumbnailWebp(bmp: Bitmap): ByteArray {
    val scale = 48f / maxOf(bmp.width, bmp.height)
    val w = maxOf(1, (bmp.width * scale).toInt()); val h = maxOf(1, (bmp.height * scale).toInt())
    val out = ByteArrayOutputStream()
    val format = if (Build.VERSION.SDK_INT >= 30) Bitmap.CompressFormat.WEBP_LOSSY else @Suppress("DEPRECATION") Bitmap.CompressFormat.WEBP
    Bitmap.createScaledBitmap(bmp, w, h, true).compress(format, 50, out)
    return out.toByteArray()
}

/** Decrypts the encrypted preview attached to a media message, or null when absent/undecryptable. */
fun decryptPreview(channelId: String, meta: FileMeta): ByteArray? {
    val c = meta.thumbCiphertext ?: return null
    val n = meta.thumbNonce ?: return null
    return runCatching { CryptoManager.decryptBytes(channelId, Base64.decode(c, Base64.NO_WRAP), Base64.decode(n, Base64.NO_WRAP)) }.getOrNull()
}

/**
 * Compress (zstd) -> encrypt (AES-256-GCM with the channel key) -> upload -> send a `file` message
 * whose body is the JSON metadata. Mirrors `ChatInputArea` + `encryptAndCompressFile` in client-web.
 * [asPhoto] re-encodes images to WebP; otherwise bytes are sent untouched.
 */
suspend fun sendAttachment(context: Context, uri: Uri, channelId: String, asPhoto: Boolean, replyToId: String? = null, onProgress: ((Long, Long) -> Unit)? = null): Result<Unit> = withContext(Dispatchers.IO) {
    runCatching {
        val app = CoveApp.instance
        val resolver = context.contentResolver
        var bytes = resolver.openInputStream(uri)?.use { it.readBytes() } ?: error("Couldn't read the selected file.")
        if (bytes.size > MAX_ATTACHMENT_BYTES) error("File is too large for mobile (max 25 MB).")
        var name = displayName(context, uri)
        var mime = resolveMime(resolver.getType(uri), name)
        // GIF, animated WebP and APNG keep their frames: no re-encoding, and the message is flagged so it plays inline.
        val animated = asPhoto && mime.startsWith("image/") &&
            com.cove.chat.emoji.GifLogic.isAnimatedImage(mime, bytes.copyOf(minOf(bytes.size, com.cove.chat.emoji.GifLogic.SNIFF_BYTES)))
        if (asPhoto && mime.startsWith("image/") && !animated && mime != "image/gif") {
            compressImage(bytes)?.let {
                bytes = it
                mime = "image/webp"
                name = name.substringBeforeLast('.') + ".webp"
            }
        }
        val preview = if (mime.startsWith("image/") && (animated || mime != "image/gif")) thumbnailWebp(bytes) else null
        sendPrepared(channelId, bytes, mime, name, "file", asDocument = !asPhoto && !isInlineAudio(mime), preview = preview, replyToId = replyToId, gif = animated, onProgress = onProgress)
    }
}

/**
 * Shared tail of every outgoing media message: zstd-compress (except audio, like the web client),
 * AES-GCM encrypt with the channel key, upload, then send the encrypted JSON metadata as a message of [type].
 */
suspend fun sendPrepared(
    channelId: String,
    bytes: ByteArray,
    mime: String,
    name: String,
    type: String,
    asDocument: Boolean = false,
    durationSec: Int? = null,
    preview: ByteArray? = null,
    replyToId: String? = null,
    gif: Boolean = false,
    onProgress: ((Long, Long) -> Unit)? = null
) {
    val app = CoveApp.instance
    val originalSize = bytes.size.toLong()
    val compressed = if (mime.startsWith("audio/")) bytes else Zstd.compress(bytes, 10)
    val (cipher, nonce) = CryptoManager.encryptBytes(channelId, compressed) ?: error("Channel key not available yet. Try again in a moment.")
    // Preview (<=48px WebP or waveform peaks) is encrypted with the channel key too, never sent in clear.
    val thumb = preview?.let { CryptoManager.encryptBytes(channelId, it) }
    val thumbCipher = thumb?.let { Base64.encodeToString(it.first, Base64.NO_WRAP) }
    val thumbNonce = thumb?.let { Base64.encodeToString(it.second, Base64.NO_WRAP) }
    val uploaded = app.apiClient.uploadFile(cipher, mime, channelId, isVideo = type == "video", thumbCipher = thumbCipher, thumbNonce = thumbNonce, onProgress = onProgress).getOrThrow()
    val meta = FileMeta(
        fileId = uploaded.id, name = name, mime = mime, size = originalSize,
        nonce = Base64.encodeToString(nonce, Base64.NO_WRAP),
        asDocument = if (asDocument) true else null,
        duration = durationSec,
        thumbCiphertext = thumbCipher,
        thumbNonce = thumbNonce,
        processingStatus = if (type == "video") "processing" else null,
        gif = if (gif) true else null
    )
    val ok = app.webSocketManager.sendChatMessage(channelId, metaJson.encodeToString(meta), type = type, compression = "zstd", replyToId = replyToId)
    if (!ok) error("Not connected. Try again.")
}

/** Downloads and decrypts (then inflates) an attachment; null on any failure (wrong key, missing file...). */
suspend fun loadAttachment(channelId: String, meta: FileMeta): ByteArray? = withContext(Dispatchers.IO) {
    val dl = CoveApp.instance.apiClient.downloadFile(meta.fileId)
    val blob = dl.getOrNull() ?: run { android.util.Log.e("Attach", "download failed", dl.exceptionOrNull()); return@withContext null }
    val nonce = runCatching { Base64.decode(meta.nonce, Base64.NO_WRAP) }.getOrNull() ?: run { android.util.Log.e("Attach", "bad nonce"); return@withContext null }
    val plain = CryptoManager.decryptBytes(channelId, blob, nonce) ?: run { android.util.Log.e("Attach", "decrypt failed blob=${blob.size} key=${CryptoManager.getChannelKey(channelId) != null}"); return@withContext null }
    if (meta.mime.startsWith("audio/")) return@withContext plain
    runCatching {
        com.cove.chat.crypto.ZstdFrame.inflateIfCompressed(plain) { framed ->
            val size = Zstd.decompressedSize(framed).takeIf { it > 0 } ?: meta.size
            Zstd.decompress(framed, size.toInt())
        }
    }.onFailure { android.util.Log.e("Attach", "zstd failed", it) }.getOrNull()
}

private fun formatSize(bytes: Long): String = when {
    bytes >= 1 shl 20 -> "%.1f MB".format(bytes / 1048576.0)
    bytes >= 1 shl 10 -> "%.0f KB".format(bytes / 1024.0)
    else -> "$bytes B"
}

/** Inline image or file card for a decrypted `file` message. */
@Composable
fun FileBubble(channelId: String, meta: FileMeta, keyVersion: Int, date: String = "") {
    val c = CoveTheme.extendedColors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val isImage = meta.mime.startsWith("image/") && !meta.mime.contains("svg")
    var bitmap by remember(meta.fileId) { mutableStateOf(imageCache.get(meta.fileId)) }
    var failed by remember(meta.fileId) { mutableStateOf(false) }
    var viewer by remember { mutableStateOf(false) }
    var busy by remember { mutableStateOf(false) }

    // A generically typed image (WebP, PNG) whose bytes turn out to be animated is shown as a GIF.
    var sniffedGif by remember(meta.fileId) { mutableStateOf(false) }
    if (isImage && sniffedGif) {
        GifBubble(channelId, meta, keyVersion)
    } else if (isImage) {
        LaunchedEffect(meta.fileId, keyVersion) {
            if (bitmap == null) {
                val data = loadAttachment(channelId, meta)
                if (data != null && meta.asDocument != true && data.size <= com.cove.chat.emoji.GifLogic.MAX_AUTO_OPEN_BYTES &&
                    com.cove.chat.emoji.GifLogic.isAnimatedImage(meta.mime, data.copyOf(minOf(data.size, com.cove.chat.emoji.GifLogic.SNIFF_BYTES)))) {
                    putGifBytes(meta.fileId, data)
                    sniffedGif = true
                    return@LaunchedEffect
                }
                val bmp = data?.let { BitmapFactory.decodeByteArray(it, 0, it.size) }
                if (bmp != null) { imageCache.put(meta.fileId, bmp); bitmap = bmp } else failed = true
            }
        }
        val bleed = com.cove.chat.ui.components.inBubble()
        Box(
            // Inside a bubble the picture fills it edge to edge (the bubble clips the corners and carries no tail).
            (if (bleed) Modifier.fillMaxWidth() else Modifier.padding(top = 4.dp).heightIn(max = 260.dp).clip(CoveShapes.md))
                .background(c.card)
                .clickable(enabled = bitmap != null) { viewer = true },
            contentAlignment = Alignment.Center
        ) {
            val b = bitmap
            when {
                b != null && bleed -> Image(b.asImageBitmap(), meta.name, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxWidth().aspectRatio((b.width.toFloat() / b.height).coerceIn(0.75f, 1.8f)))
                b != null -> Image(b.asImageBitmap(), meta.name, contentScale = ContentScale.Fit, modifier = Modifier.heightIn(max = 260.dp))
                failed -> Text("Couldn't load image", color = c.textMuted, fontSize = CoveType.label.fontSize, modifier = Modifier.padding(16.dp))
                else -> Box((if (bleed) Modifier.fillMaxWidth().aspectRatio(1.4f) else Modifier.size(width = 200.dp, height = 120.dp)), contentAlignment = Alignment.Center) {
                    // The small encrypted preview (when the message has one) stands in, blurred, until the full image is in.
                    val thumb = remember(meta.fileId, keyVersion) { decryptPreview(channelId, meta)?.let { BitmapFactory.decodeByteArray(it, 0, it.size) } }
                    if (thumb != null) Image(thumb.asImageBitmap(), null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize().blur(14.dp))
                    CircularProgressIndicator(color = MaterialTheme.colorScheme.primary, strokeWidth = 2.dp, modifier = Modifier.size(24.dp))
                }
            }
            BubbleTimeOverlay()
        }
        if (viewer && bitmap != null) {
            CoveDialog(onDismiss = { viewer = false }, size = DialogSize.Media) {
                Box(Modifier.fillMaxSize().clickable { viewer = false }, contentAlignment = Alignment.Center) {
                    Image(bitmap!!.asImageBitmap(), meta.name, contentScale = ContentScale.Fit, modifier = Modifier.fillMaxWidth())
                }
            }
        }
    } else {
        val pal = com.cove.chat.ui.components.bubblePalette()
        Row(
            // Inside a bubble the file is the bubble's content: no card, border or fill of its own.
            (if (pal.inBubble) Modifier.width(240.dp) else Modifier
                .padding(top = 4.dp)
                .fillMaxWidth(0.9f)
                .clip(CoveShapes.md)
                .border(1.dp, c.border, CoveShapes.md)
                .background(c.card))
                .clickable(enabled = !busy) {
                    busy = true
                    scope.launch {
                        val data = loadAttachment(channelId, meta)
                        busy = false
                        if (data == null) {
                            I18nToast.make(context, "Couldn't download or decrypt the file.", Toast.LENGTH_SHORT).show()
                            return@launch
                        }
                        // Written to the app cache only on demand, then handed to a viewer via FileProvider.
                        val dir = File(context.cacheDir, "attachments").apply { mkdirs() }
                        val file = File(dir, meta.name.replace(Regex("[^A-Za-z0-9._-]"), "_"))
                        withContext(Dispatchers.IO) { file.writeBytes(data) }
                        val uri = FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", file)
                        val view = Intent(Intent.ACTION_VIEW).setDataAndType(uri, meta.mime).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                        runCatching { context.startActivity(Intent.createChooser(view, meta.name)) }
                            .onFailure { I18nToast.make(context, "No app can open this file.", Toast.LENGTH_SHORT).show() }
                    }
                }
                .padding(if (pal.inBubble) 0.dp else 12.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            if (busy) CircularProgressIndicator(color = MaterialTheme.colorScheme.primary, strokeWidth = 2.dp, modifier = Modifier.size(24.dp))
            else DocumentIcon(meta.name, Modifier.size(width = 36.dp, height = 46.dp))
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(meta.name, color = pal.text, fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis, style = contentDirectionStyle())
                Text(
                    com.cove.chat.ui.components.ltr(listOf(UploadLogic.badge(meta.name), formatSize(meta.size), if (pal.inBubble) "" else date).filter { it.isNotBlank() }.joinToString(" · ")),
                    color = pal.muted, fontSize = CoveType.caption.fontSize, maxLines = 1
                )
            }
        }
    }
}

/** Name, size and (for an image) a small working copy and its dimensions, read from a picked [uri] for the upload card. */
fun describePick(context: Context, uri: Uri): UploadUi {
    val resolver = context.contentResolver
    val name = displayName(context, uri)
    val size = resolver.query(uri, arrayOf(OpenableColumns.SIZE), null, null, null)?.use { if (it.moveToFirst() && !it.isNull(0)) it.getLong(0) else 0L } ?: 0L
    val mime0 = resolveMime(resolver.getType(uri), name)
    val mime = if (!mime0.startsWith("image/") && UploadLogic.extension(name) in setOf("png", "jpg", "jpeg", "webp", "heic", "bmp")) "image/" + UploadLogic.extension(name) else mime0
    if (!mime.startsWith("image/") || mime.contains("svg")) return UploadUi(name, size, isImage = false, preview = null)
    return runCatching {
        val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        resolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it, null, bounds) }
        var sample = 1
        while (maxOf(bounds.outWidth, bounds.outHeight) / sample > 512) sample *= 2
        val bmp = resolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it, null, BitmapFactory.Options().apply { inSampleSize = sample }) }
        UploadUi(name, size, isImage = true, preview = bmp, width = bounds.outWidth, height = bounds.outHeight)
    }.getOrElse { UploadUi(name, size, isImage = true, preview = null) }
}

/** Drops decoded attachment images held in memory (used by Settings > Data & Storage). */
fun clearImageCache() = imageCache.evictAll()

/** Decrypts an attachment into the private cache and hands it to an installed viewer (the "download" action). */
suspend fun openAttachment(context: Context, channelId: String, meta: FileMeta) {
    val data = loadAttachment(channelId, meta)
    if (data == null) {
        I18nToast.make(context, "Couldn't download or decrypt the file.", Toast.LENGTH_SHORT).show()
        return
    }
    val dir = File(context.cacheDir, "attachments").apply { mkdirs() }
    val file = File(dir, meta.name.replace(Regex("[^A-Za-z0-9._-]"), "_"))
    withContext(Dispatchers.IO) { file.writeBytes(data) }
    val uri = FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", file)
    val view = Intent(Intent.ACTION_VIEW).setDataAndType(uri, meta.mime).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
    runCatching { context.startActivity(Intent.createChooser(view, meta.name)) }
        .onFailure { I18nToast.make(context, "No app can open this file.", Toast.LENGTH_SHORT).show() }
}
