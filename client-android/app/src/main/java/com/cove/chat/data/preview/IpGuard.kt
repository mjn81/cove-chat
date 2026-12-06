package com.cove.chat.data.preview

import java.net.InetAddress
import java.net.UnknownHostException

/**
 * SSRF guard for link previews. The preview fetch runs on the user's own device, so the danger is a link that makes
 * the phone talk to something on its private network (router admin page, a service on the LAN, a cloud metadata
 * address). Every address a fetch may connect to goes through [isBlocked]; plain JVM code so it is unit-tested.
 */
object IpGuard {
    /** True when [addr] must never be fetched: private, loopback, link-local, multicast, CGNAT, ULA, reserved or unspecified. */
    fun isBlocked(addr: InetAddress): Boolean = isBlockedBytes(addr.address)

    fun isBlockedBytes(b: ByteArray): Boolean = when (b.size) {
        4 -> blockedV4(b[0].toInt() and 0xFF, b[1].toInt() and 0xFF, b[2].toInt() and 0xFF)
        16 -> blockedV6(b)
        else -> true
    }

    private fun blockedV4(a: Int, b: Int, c: Int): Boolean = when {
        a == 0 -> true                                  // 0.0.0.0/8 "this network", incl. unspecified
        a == 10 -> true                                 // 10.0.0.0/8
        a == 100 && b in 64..127 -> true                // 100.64.0.0/10 carrier-grade NAT
        a == 127 -> true                                // loopback
        a == 169 && b == 254 -> true                    // link-local, incl. 169.254.169.254 metadata
        a == 172 && b in 16..31 -> true                 // 172.16.0.0/12
        a == 192 && b == 0 && c == 0 -> true            // 192.0.0.0/24 IETF protocol assignments
        a == 192 && b == 168 -> true                    // 192.168.0.0/16
        a == 198 && (b == 18 || b == 19) -> true        // 198.18.0.0/15 benchmarking
        a >= 224 -> true                                // multicast 224/4 and reserved 240/4, broadcast
        else -> false
    }

    private fun blockedV6(b: ByteArray): Boolean {
        fun at(i: Int) = b[i].toInt() and 0xFF
        val first80Zero = (0..9).all { b[it].toInt() == 0 }
        // ::, ::1 and the deprecated IPv4-compatible ::a.b.c.d: refuse the whole ::/96 block.
        if (first80Zero && b[10].toInt() == 0 && b[11].toInt() == 0) return true
        // ::ffff:a.b.c.d IPv4-mapped: judge the embedded IPv4 address.
        if (first80Zero && at(10) == 0xFF && at(11) == 0xFF) return blockedV4(at(12), at(13), at(14))
        // 64:ff9b::/96 NAT64: judge the embedded IPv4 address.
        if (at(0) == 0x00 && at(1) == 0x64 && at(2) == 0xFF && at(3) == 0x9B && (4..11).all { b[it].toInt() == 0 }) {
            return blockedV4(at(12), at(13), at(14))
        }
        if ((at(0) and 0xFE) == 0xFC) return true                        // fc00::/7 unique local
        if (at(0) == 0xFE && (at(1) and 0xC0) == 0x80) return true       // fe80::/10 link-local
        if (at(0) == 0xFE && (at(1) and 0xC0) == 0xC0) return true       // fec0::/10 deprecated site-local
        if (at(0) == 0xFF) return true                                   // ff00::/8 multicast
        if (at(0) == 0x20 && at(1) == 0x02) return blockedV4(at(2), at(3), at(4)) // 6to4 embeds an IPv4
        return false
    }

    /**
     * Resolves [host] once and returns the addresses a connection may use. Throws [UnknownHostException] when the
     * host is unknown or ANY of its addresses is blocked (a name that also points inside the network is refused as a
     * whole, so it cannot be used for rebinding tricks). Used as the OkHttp `Dns`, so the checked addresses are exactly
     * the ones dialled.
     */
    fun resolveGuarded(host: String, lookup: (String) -> List<InetAddress> = { InetAddress.getAllByName(it).toList() }): List<InetAddress> {
        val all = lookup(host)
        if (all.isEmpty()) throw UnknownHostException(host)
        if (all.any { isBlocked(it) }) throw UnknownHostException("blocked address for $host")
        return all
    }

    private val IPV4_LITERAL = Regex("""^\d{1,3}(\.\d{1,3}){3}$""")

    /**
     * The address when [host] is a raw IP literal (dotted IPv4 or IPv6, brackets allowed), without any DNS lookup; null
     * for a name. Numeric shortcuts such as `2130706433` are not literals here: they go through [resolveGuarded].
     */
    fun literalOf(host: String): InetAddress? {
        val h = host.removePrefix("[").removeSuffix("]")
        if (!(IPV4_LITERAL.matches(h) || (h.contains(':') && h.all { it.isDigit() || it in 'a'..'f' || it in 'A'..'F' || it == ':' || it == '.' || it == '%' }))) return null
        return try {
            InetAddress.getByName(h.substringBefore('%'))
        } catch (_: Exception) {
            null
        }
    }

    /** True when [host] is a raw IP literal that is blocked. */
    fun isBlockedLiteral(host: String): Boolean = literalOf(host)?.let { isBlocked(it) } ?: false
}
