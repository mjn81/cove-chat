package com.cove.chat.ui.screens

import android.graphics.BitmapFactory
import android.graphics.ImageDecoder
import android.graphics.drawable.AnimatedImageDrawable
import android.graphics.drawable.Drawable
import android.os.Build
import android.provider.Settings
import android.util.LruCache
import android.widget.ImageView
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.lazy.grid.rememberLazyGridState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.PlayArrow
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import com.cove.chat.ui.components.BubbleTimeOverlay
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import com.cove.chat.CoveApp
import com.cove.chat.data.model.FileMeta
import com.cove.chat.data.model.GifInfo
import com.cove.chat.data.model.GifResult
import com.cove.chat.emoji.GifLogic
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.nio.ByteBuffer

/**
 * Whether the server has the GIF picker on, asked once per few minutes. Null means off (or unreachable): the panel then
 * has no GIFs tab at all.
 */
object GifFeature {
    private const val TTL_MS = 5 * 60 * 1000L
    @Volatile private var info: GifInfo? = null
    @Volatile private var checkedAt = 0L

    suspend fun info(): GifInfo? {
        if (checkedAt != 0L && System.currentTimeMillis() - checkedAt < TTL_MS) return info
        CoveApp.instance.apiClient.getServerInfo().onSuccess { info = it.gifs; checkedAt = System.currentTimeMillis() }
        return info
    }
}

/** Picker previews stay in memory only (never on disk): what someone browsed should not outlive the app. */
private val previewCache = object : LruCache<String, ByteArray>(10 * 1024 * 1024) {
    override fun sizeOf(key: String, value: ByteArray) = value.size
}

/** Decrypted GIFs of messages in view, so scrolling back does not download and decrypt again. */
private val gifMessageCache = object : LruCache<String, ByteArray>(16 * 1024 * 1024) {
    override fun sizeOf(key: String, value: ByteArray) = value.size
}

/** Clears the in-memory GIF caches (Settings > Data & Storage). */
/** Hands already decrypted bytes of an animated image to [GifBubble], which reads them from its cache. */
internal fun putGifBytes(fileId: String, bytes: ByteArray) { gifMessageCache.put(fileId, bytes) }

fun clearGifCaches() { previewCache.evictAll(); gifMessageCache.evictAll() }

@Composable
private fun rememberAnimationsAllowed(): Boolean {
    val ctx = LocalContext.current
    return remember { GifLogic.animationsAllowed(Settings.Global.getFloat(ctx.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f)) }
}

/** Width over height of a GIF from its header, 4:3 when it cannot be read. */
internal fun gifAspect(bytes: ByteArray): Float {
    val o = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    BitmapFactory.decodeByteArray(bytes, 0, bytes.size, o)
    return if (o.outWidth > 0 && o.outHeight > 0) o.outWidth.toFloat() / o.outHeight else 4f / 3f
}

/**
 * A GIF drawn from its bytes: looping and silent while [playing], else its first frame. From API 28 the platform's
 * `AnimatedImageDrawable` animates it; older devices only ever show the first frame.
 */
@Composable
internal fun GifView(bytes: ByteArray, playing: Boolean, description: String?, modifier: Modifier, crop: Boolean = false) {
    val still by produceState<androidx.compose.ui.graphics.ImageBitmap?>(null, bytes) {
        value = withContext(Dispatchers.Default) { runCatching { BitmapFactory.decodeByteArray(bytes, 0, bytes.size)?.asImageBitmap() }.getOrNull() }
    }
    val animated by produceState<Drawable?>(null, bytes, playing) {
        value = if (playing && Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) withContext(Dispatchers.Default) {
            runCatching { ImageDecoder.decodeDrawable(ImageDecoder.createSource(ByteBuffer.wrap(bytes))) }.getOrNull()
        } else null
    }
    val d = animated
    if (playing && d != null) {
        DisposableEffect(d) { onDispose { (d as? AnimatedImageDrawable)?.stop() } }
        AndroidView(
            factory = { ctx ->
                ImageView(ctx).apply {
                    scaleType = if (crop) ImageView.ScaleType.CENTER_CROP else ImageView.ScaleType.FIT_CENTER
                    contentDescription = description
                }
            },
            update = { v ->
                v.setImageDrawable(d)
                (d as? AnimatedImageDrawable)?.let { it.repeatCount = AnimatedImageDrawable.REPEAT_INFINITE; it.start() }
            },
            modifier = modifier,
        )
    } else still?.let { Image(it, description, modifier, contentScale = if (crop) ContentScale.Crop else ContentScale.Fit) }
}

@Composable
private fun GifTile(gif: GifResult, animate: Boolean, onPick: (GifResult) -> Unit) {
    val c = CoveTheme.extendedColors
    val bytes by produceState<ByteArray?>(previewCache.get(gif.id), gif.id) {
        if (value == null) value = withContext(Dispatchers.IO) {
            CoveApp.instance.apiClient.getGifBytes(gif.id, full = false).getOrNull()?.also { previewCache.put(gif.id, it) }
        }
    }
    val label = gif.title?.takeIf { it.isNotBlank() }?.let { t("Send GIF: $it") } ?: t("Send this GIF")
    Box(
        Modifier.fillMaxWidth().aspectRatio(4f / 3f).clip(RoundedCornerShape(8.dp)).background(c.card)
            .semantics { contentDescription = label; role = Role.Button }
            .clickable { onPick(gif) },
        contentAlignment = Alignment.Center,
    ) {
        bytes?.let { GifView(it, animate, null, Modifier.fillMaxSize(), crop = true) }
    }
}

/**
 * The GIFs tab of the emoji panel: a search box (debounced), trending when it is empty, endless scrolling, loading,
 * empty and error states and the provider's credit line. Tapping a GIF calls [onGif].
 */
@Composable
fun GifTab(info: GifInfo?, onGif: (GifResult) -> Unit) {
    val c = CoveTheme.extendedColors
    val scope = rememberCoroutineScope()
    val animate = rememberAnimationsAllowed()
    var query by remember { mutableStateOf("") }
    var items by remember { mutableStateOf<List<GifResult>>(emptyList()) }
    var next by remember { mutableStateOf<String?>(null) }
    var loading by remember { mutableStateOf(true) }
    var loadingMore by remember { mutableStateOf(false) }
    var failed by remember { mutableStateOf(false) }
    var attempt by remember { mutableIntStateOf(0) }
    val q = GifLogic.normalizeQuery(query)
    val currentQ by rememberUpdatedState(q)

    // A blank box loads trending at once; typed words wait for a pause.
    LaunchedEffect(q, attempt) {
        if (q.isNotEmpty()) delay(GifLogic.DEBOUNCE_MS)
        loading = true; failed = false; loadingMore = false
        CoveApp.instance.apiClient.getGifs(q, null)
            .onSuccess { items = it.results; next = it.next?.ifEmpty { null } }
            .onFailure { items = emptyList(); next = null; failed = true }
        loading = false
    }

    fun loadMore() {
        val cursor = next ?: return
        if (loadingMore || loading) return
        val asked = q
        loadingMore = true
        scope.launch {
            CoveApp.instance.apiClient.getGifs(asked, cursor).onSuccess {
                if (asked == currentQ) { items = GifLogic.merge(items, it.results); next = it.next?.ifEmpty { null } }
            }
            loadingMore = false
        }
    }

    Column(Modifier.fillMaxSize()) {
        Row(
            Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 6.dp).height(40.dp).clip(CircleShape).background(c.card).border(1.dp, com.cove.chat.ui.components.FieldStyle.rest(c), CircleShape).padding(horizontal = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(Icons.Outlined.Search, null, tint = c.textMuted, modifier = Modifier.size(18.dp))
            Box(Modifier.weight(1f).padding(horizontal = 8.dp), contentAlignment = Alignment.CenterStart) {
                if (query.isEmpty()) Text("Search GIFs", color = c.textMuted, fontSize = 14.sp)
                BasicTextField(
                    query, { query = it.take(GifLogic.MAX_QUERY) }, singleLine = true, textStyle = TextStyle(color = c.textPrimary, fontSize = 15.sp),
                    cursorBrush = SolidColor(MaterialTheme.colorScheme.primary), modifier = Modifier.fillMaxWidth().semantics { contentDescription = t("Search GIFs") },
                )
            }
            if (query.isNotEmpty()) Box(Modifier.size(32.dp).clickable { query = "" }.semantics { contentDescription = t("Clear search"); role = Role.Button }, contentAlignment = Alignment.Center) {
                Icon(Icons.Outlined.Close, null, tint = c.textMuted, modifier = Modifier.size(16.dp))
            }
        }
        BoxWithConstraints(Modifier.weight(1f).fillMaxWidth()) {
            val cols = GifLogic.columns(maxWidth.value)
            val grid = rememberLazyGridState()
            LaunchedEffect(grid) {
                snapshotFlow { grid.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0 }.distinctUntilChanged().collect { last ->
                    if (GifLogic.shouldLoadMore(last, items.size, next != null, loadingMore || loading)) loadMore()
                }
            }
            when {
                loading && items.isEmpty() -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(22.dp), color = c.textMuted)
                }
                failed -> Column(Modifier.fillMaxSize().padding(24.dp), verticalArrangement = Arrangement.Center, horizontalAlignment = Alignment.CenterHorizontally) {
                    Text("GIFs could not be loaded.", color = c.textMuted, fontSize = 13.sp, textAlign = TextAlign.Center)
                    Text("Try again", color = MaterialTheme.colorScheme.primary, fontSize = 13.sp, fontWeight = FontWeight.Medium,
                        modifier = Modifier.padding(top = 8.dp).clickable { attempt++ }.padding(8.dp))
                }
                items.isEmpty() -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                    Text("No GIFs found. Try other words.", color = c.textMuted, fontSize = 13.sp, textAlign = TextAlign.Center, modifier = Modifier.padding(24.dp))
                }
                else -> LazyVerticalGrid(
                    GridCells.Fixed(cols), Modifier.fillMaxSize().padding(horizontal = 8.dp), state = grid,
                    horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    if (q.isEmpty()) item(span = { GridItemSpan(maxLineSpan) }) {
                        Text("Trending", color = c.textMuted, fontSize = 13.sp, fontWeight = FontWeight.Medium)
                    }
                    items(items, key = { it.id }) { g -> GifTile(g, animate, onGif) }
                    if (loadingMore) item(span = { GridItemSpan(maxLineSpan) }) {
                        Box(Modifier.fillMaxWidth().padding(8.dp), contentAlignment = Alignment.Center) {
                            CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(18.dp), color = c.textMuted)
                        }
                    }
                }
            }
        }
        // The provider's terms ask for this credit wherever its content is shown.
        info?.attribution?.takeIf { it.isNotBlank() }?.let {
            Text(it, color = c.textMuted, fontSize = 11.sp, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp))
        }
    }
}

/**
 * A GIF sent from the picker, inline in the chat: it loads without a tap, loops and has no sound. Under the system's
 * reduce-motion setting it shows the first frame behind a play button; a tap plays or pauses this one GIF.
 */
@Composable
fun GifBubble(channelId: String, meta: FileMeta, keyVersion: Int) {
    val c = CoveTheme.extendedColors
    val allowed = rememberAnimationsAllowed()
    var bytes by remember(meta.fileId) { mutableStateOf(gifMessageCache.get(meta.fileId)) }
    var failed by remember(meta.fileId) { mutableStateOf(false) }
    var forced by remember(meta.fileId) { mutableStateOf(false) }
    val playing = allowed || forced
    LaunchedEffect(meta.fileId, keyVersion) {
        if (bytes == null) {
            val data = loadAttachment(channelId, meta)
            if (data != null) { gifMessageCache.put(meta.fileId, data); bytes = data } else failed = true
        }
    }
    val b = bytes
    when {
        b != null -> {
            val ratio = remember(b) { gifAspect(b) }
            val width = minOf(240f, 300f * ratio).dp
            val bleed = com.cove.chat.ui.components.inBubble()
            Box((if (bleed) Modifier.fillMaxWidth() else Modifier.padding(top = 4.dp).width(width).clip(CoveShapes.md)).aspectRatio(ratio).background(c.card)) {
                GifView(b, playing, meta.name, Modifier.fillMaxSize())
                BubbleTimeOverlay()
                Text("GIF", color = androidx.compose.ui.graphics.Color.White, fontSize = 10.sp, fontWeight = FontWeight.Bold,
                    modifier = Modifier.align(Alignment.TopStart).padding(6.dp).clip(RoundedCornerShape(4.dp))
                        .background(androidx.compose.ui.graphics.Color.Black.copy(alpha = 0.55f)).padding(horizontal = 5.dp, vertical = 2.dp))
                if (!allowed) Box(
                    Modifier.fillMaxSize().semantics { contentDescription = if (playing) t("Pause GIF") else t("Play GIF"); role = Role.Button }.clickable { forced = !forced },
                    contentAlignment = Alignment.Center,
                ) {
                    if (!playing) Box(Modifier.size(48.dp).clip(CircleShape).background(androidx.compose.ui.graphics.Color.Black.copy(alpha = 0.55f)), contentAlignment = Alignment.Center) {
                        Icon(Icons.Outlined.PlayArrow, null, tint = androidx.compose.ui.graphics.Color.White, modifier = Modifier.size(28.dp))
                    }
                }
            }
        }
        failed -> Text("Couldn't load image", color = c.textMuted, fontSize = CoveType.label.fontSize, modifier = Modifier.padding(top = 4.dp))
        else -> Box(Modifier.padding(top = 4.dp).size(width = 200.dp, height = 120.dp).clip(CoveShapes.md).background(c.card), contentAlignment = Alignment.Center) {
            CircularProgressIndicator(color = MaterialTheme.colorScheme.primary, strokeWidth = 2.dp, modifier = Modifier.size(24.dp))
        }
    }
}

/** Downloads the GIF through the server's proxy, encrypts it with the channel key and sends it as a flagged `file` message. */
suspend fun sendGif(channelId: String, gif: GifResult, replyToId: String? = null): Result<Unit> = withContext(Dispatchers.IO) {
    runCatching {
        val bytes = CoveApp.instance.apiClient.getGifBytes(gif.id, full = true).getOrThrow()
        sendPrepared(channelId, bytes, "image/gif", GifLogic.fileName(gif), "file", preview = thumbnailWebp(bytes), replyToId = replyToId, gif = true)
    }
}
