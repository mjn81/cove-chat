package com.cove.chat.data

import com.cove.chat.data.model.DraftItem
import com.cove.chat.data.model.DraftLogic
import com.cove.chat.data.model.PutDraftRequest
import com.cove.chat.data.model.PutDraftResult
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

class DraftSyncTest {
    private class FakeScheduler : DraftScheduler {
        val waiting = LinkedHashMap<String, () -> Unit>()
        var lastDelay = -1L
        override fun schedule(key: String, delayMs: Long, action: () -> Unit) { lastDelay = delayMs; waiting[key] = action }
        override fun cancel(key: String): Boolean = waiting.remove(key) != null
        override fun cancelAll() = waiting.clear()
        fun fire(key: String) { waiting.remove(key)?.invoke() }
    }

    private class FakeTransport : DraftTransport {
        val puts = mutableListOf<Pair<String, PutDraftRequest>>()
        val deletes = mutableListOf<String>()
        var stored: List<DraftItem> = emptyList()
        var gate: CompletableDeferred<Unit>? = null
        var applied = true
        override suspend fun put(channelId: String, req: PutDraftRequest): PutDraftResult {
            gate?.await()
            puts += channelId to req
            return PutDraftResult(applied, DraftItem(channelId, req.ciphertext, req.nonce, req.replyToId, req.updatedAt))
        }
        override suspend fun delete(channelId: String): Boolean { deletes += channelId; return true }
        override suspend fun list(): List<DraftItem> = stored
    }

    /** "Encryption" that is visibly not plaintext, and a chat without a key. */
    private class FakeCrypto : DraftCrypto {
        val noKey = mutableSetOf<String>()
        override fun encrypt(channelId: String, text: String) = if (channelId in noKey) null else "enc:$text" to "nonce"
        override fun decrypt(channelId: String, base64Ciphertext: String, base64Nonce: String) =
            if (channelId in noKey) null else base64Ciphertext.removePrefix("enc:")
    }

    private var now = 1_000_000L
    private lateinit var sched: FakeScheduler
    private lateinit var transport: FakeTransport
    private lateinit var crypto: FakeCrypto
    private lateinit var sync: DraftSync

    @Before fun setUp() {
        sched = FakeScheduler(); transport = FakeTransport(); crypto = FakeCrypto()
        sync = DraftSync(transport, crypto, sched, CoroutineScope(Dispatchers.Unconfined)) { now }
    }

    private fun remote(channel: String, text: String, at: Long) =
        DraftItem(channel, "enc:$text", "nonce", null, DraftLogic.toRfc3339(at))

    @Test fun `typing is kept at once and saved once after the pause, encrypted`() {
        sync.typed("a", "h"); sync.typed("a", "he"); sync.typed("a", "hey")
        assertEquals("hey", sync.text("a"))
        assertTrue(transport.puts.isEmpty())
        assertEquals(DraftLogic.SYNC_DELAY_MS, sched.lastDelay)
        sched.fire("a")
        assertEquals(1, transport.puts.size)
        assertEquals("enc:hey", transport.puts[0].second.ciphertext)
        assertFalse(sync.isDirty("a"))
    }

    @Test fun `focus loss and chat switch send the waiting change at once`() {
        sync.typed("a", "half typed")
        sync.flush("a")
        assertEquals(1, transport.puts.size)
        assertTrue(sched.waiting.isEmpty())
        sync.flush("a") // nothing waiting any more
        assertEquals(1, transport.puts.size)
    }

    @Test fun `emptying the box deletes the server draft`() {
        sync.typed("a", "x"); sched.fire("a")
        sync.typed("a", ""); sched.fire("a")
        assertEquals(listOf("a"), transport.deletes)
        assertNull(sync.drafts.value["a"])
    }

    @Test fun `a chat without its key is never sent unencrypted`() {
        crypto.noKey += "a"
        sync.typed("a", "secret"); sched.fire("a")
        assertTrue(transport.puts.isEmpty())
    }

    @Test fun `a newer draft from another device is taken when the composer is not busy`() {
        sync.applyPut(remote("a", "from the web", now + 1000))
        assertEquals("from the web", sync.text("a"))
        // and it is not sent back
        assertTrue(sched.waiting.isEmpty())
        assertTrue(transport.puts.isEmpty())
    }

    @Test fun `a busy composer is never overwritten`() {
        sync.typed("a", "typing now"); sched.fire("a")
        sync.setBusy("a", true) // focused or editing
        sync.applyPut(remote("a", "from the web", now + 60_000))
        assertEquals("typing now", sync.text("a"))
        sync.applyDelete("a")
        assertEquals("typing now", sync.text("a"))
    }

    @Test fun `a draft held back while typing is taken once the composer is idle`() {
        sync.typed("a", "typing now"); sched.fire("a")
        sync.setBusy("a", true)
        sync.applyPut(remote("a", "from the web", now + 60_000))
        assertEquals("typing now", sync.text("a"))
        sync.setBusy("a", false) // focus left
        assertEquals("from the web", sync.text("a"))
    }

    @Test fun `a held back draft is dropped when the user typed more meanwhile`() {
        sync.typed("a", "one"); sched.fire("a")
        sync.setBusy("a", true)
        sync.applyPut(remote("a", "from the web", now + 500))
        now += 1000
        sync.typed("a", "one two") // typed after the remote draft was written
        sync.setBusy("a", false)
        sched.fire("a")
        assertEquals("one two", sync.text("a"))
    }

    @Test fun `a deletion held back while typing is applied once idle, unless something was typed since`() {
        sync.typed("a", "stale"); sched.fire("a")
        sync.setBusy("a", true)
        now += 1000
        sync.applyDelete("a")
        assertEquals("stale", sync.text("a"))
        sync.setBusy("a", false)
        assertEquals("", sync.text("a"))
    }

    @Test fun `text with an unsent change is never overwritten`() {
        sync.typed("a", "typed a moment ago") // timer pending, not busy
        sync.applyPut(remote("a", "from the web", now + 60_000))
        assertEquals("typed a moment ago", sync.text("a"))
        sync.onUpdate(com.cove.chat.data.model.DraftUpdate("delete", "a"))
        assertEquals("typed a moment ago", sync.text("a"))
    }

    @Test fun `an older remote draft is ignored`() {
        sync.applyPut(remote("a", "newer", now))
        sync.applyPut(remote("a", "older", now - 5000))
        assertEquals("newer", sync.text("a"))
    }

    @Test fun `another device's deletion empties an idle draft`() {
        sync.applyPut(remote("a", "draft", now + 1))
        sync.onUpdate(com.cove.chat.data.model.DraftUpdate("delete", "a"))
        assertEquals("", sync.text("a"))
    }

    @Test fun `a draft that arrived before its chat key is taken once the key is there`() {
        crypto.noKey += "a"
        sync.applyPut(remote("a", "early", now + 1))
        assertEquals("", sync.text("a"))
        crypto.noKey.clear()
        sync.retryWaiting()
        assertEquals("early", sync.text("a"))
    }

    @Test fun `load takes the server drafts and drops one deleted elsewhere meanwhile`() = runBlocking {
        transport.stored = listOf(remote("a", "one", now + 1), remote("b", "two", now + 1))
        sync.load()
        assertEquals("one", sync.text("a"))
        assertEquals("two", sync.text("b"))
        transport.stored = listOf(remote("a", "one", now + 1))
        sync.load()
        assertEquals("", sync.text("b"))
        assertEquals("one", sync.text("a"))
    }

    @Test fun `sending needs no request when nothing is waiting`() {
        sync.typed("a", "hello"); sched.fire("a")
        sync.sent("a")
        assertEquals("", sync.text("a"))
        assertTrue(transport.deletes.isEmpty())
    }

    @Test fun `sending right after typing cancels the save and deletes it`() {
        sync.typed("a", "hello")
        sync.sent("a")
        assertTrue(sched.waiting.isEmpty())
        assertTrue(transport.puts.isEmpty())
        assertEquals(listOf("a"), transport.deletes)
    }

    @Test fun `a save still on its way is followed by the deletion, never overtaken`() {
        val gate = CompletableDeferred<Unit>().also { transport.gate = it }
        sync.typed("a", "hello"); sched.fire("a") // the request is now in flight, held at the gate
        assertTrue(sync.isDirty("a"))
        sync.sent("a")
        assertTrue(transport.deletes.isEmpty()) // queued behind the save
        gate.complete(Unit)
        assertEquals(1, transport.puts.size)
        assertEquals(listOf("a"), transport.deletes)
    }

    @Test fun `scheduling a message clears the server draft explicitly`() {
        sync.typed("a", "later"); sched.fire("a")
        sync.cleared("a")
        assertEquals("", sync.text("a"))
        assertEquals(listOf("a"), transport.deletes)
    }

    @Test fun `sign out forgets every draft`() {
        sync.typed("a", "secret")
        sync.reset()
        assertEquals("", sync.text("a"))
        assertTrue(sched.waiting.isEmpty())
    }
}
