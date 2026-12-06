package com.cove.chat.data.preview

import java.net.InetAddress
import java.net.UnknownHostException
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test

class IpGuardTest {
    private fun blocked(ip: String) = IpGuard.isBlocked(InetAddress.getByName(ip))

    @Test fun privateV4RangesAreBlocked() {
        for (ip in listOf("10.0.0.1", "10.255.255.255", "172.16.0.1", "172.31.255.255", "192.168.1.1", "192.168.0.254")) assertTrue(ip, blocked(ip))
    }

    @Test fun loopbackLinkLocalAndMetadataAreBlocked() {
        for (ip in listOf("127.0.0.1", "127.1.2.3", "169.254.0.1", "169.254.169.254")) assertTrue(ip, blocked(ip))
    }

    @Test fun cgnatUnspecifiedMulticastAndReservedAreBlocked() {
        for (ip in listOf("100.64.0.1", "100.127.255.255", "0.0.0.0", "0.1.2.3", "224.0.0.1", "239.255.255.255", "240.0.0.1", "255.255.255.255", "198.18.0.1", "192.0.0.8")) assertTrue(ip, blocked(ip))
    }

    @Test fun neighbouringPublicV4RangesAreAllowed() {
        for (ip in listOf("172.15.255.255", "172.32.0.1", "100.63.255.255", "100.128.0.1", "169.253.0.1", "8.8.8.8", "93.184.216.34", "1.1.1.1", "192.169.0.1", "223.255.255.255")) assertFalse(ip, blocked(ip))
    }

    @Test fun v6LoopbackUlaLinkLocalMulticastAreBlocked() {
        for (ip in listOf("::1", "::", "fc00::1", "fd12:3456:789a::1", "fe80::1", "febf::1", "ff02::1")) assertTrue(ip, blocked(ip))
    }

    @Test fun ipv4MappedV6IsJudgedByTheEmbeddedAddress() {
        assertTrue(blocked("::ffff:10.0.0.1"))
        assertTrue(blocked("::ffff:127.0.0.1"))
        assertTrue(blocked("::ffff:169.254.169.254"))
        assertFalse(blocked("::ffff:8.8.8.8"))
        // Even when the JVM keeps it as a 16-byte address.
        val mapped = ByteArray(16).also { it[10] = 0xFF.toByte(); it[11] = 0xFF.toByte(); it[12] = 10; it[15] = 1 }
        assertTrue(IpGuard.isBlockedBytes(mapped))
        mapped[12] = 8; mapped[13] = 8; mapped[14] = 8; mapped[15] = 8
        assertFalse(IpGuard.isBlockedBytes(mapped))
    }

    @Test fun nat64AndSixToFourEmbedV4() {
        assertTrue(blocked("64:ff9b::a00:1"))
        assertFalse(blocked("64:ff9b::808:808"))
        assertTrue(blocked("2002:a00:1::1"))
    }

    @Test fun publicV6IsAllowed() {
        for (ip in listOf("2606:4700:4700::1111", "2001:4860:4860::8888")) assertFalse(ip, blocked(ip))
    }

    @Test fun literalHostsAreRecognisedWithoutDns() {
        assertNotNull(IpGuard.literalOf("10.0.0.1"))
        assertNotNull(IpGuard.literalOf("[::1]"))
        assertNull(IpGuard.literalOf("example.com"))
        assertNull(IpGuard.literalOf("2130706433"))
        assertTrue(IpGuard.isBlockedLiteral("127.0.0.1"))
        assertTrue(IpGuard.isBlockedLiteral("[fe80::1]"))
        assertFalse(IpGuard.isBlockedLiteral("8.8.8.8"))
        assertFalse(IpGuard.isBlockedLiteral("example.com"))
    }

    @Test fun guardedResolveReturnsOnlyCheckedAddresses() {
        val pub = InetAddress.getByName("93.184.216.34")
        assertEquals(listOf(pub), IpGuard.resolveGuarded("example.com") { listOf(pub) })
    }

    @Test fun guardedResolveRefusesAnyBlockedAddress() {
        val pub = InetAddress.getByName("93.184.216.34")
        val priv = InetAddress.getByName("192.168.0.10")
        try {
            IpGuard.resolveGuarded("rebind.example") { listOf(pub, priv) }
            fail("a name that also points at a private address must be refused")
        } catch (_: UnknownHostException) {
        }
        try {
            IpGuard.resolveGuarded("empty.example") { emptyList() }
            fail("no addresses must fail")
        } catch (_: UnknownHostException) {
        }
    }
}
