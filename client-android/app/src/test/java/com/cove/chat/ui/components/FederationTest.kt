package com.cove.chat.ui.components

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** The same cases the web client tests in client-web/src/domains/federation/utils/federation.test.ts. */
class FederationTest {
    @Test
    fun readsNameAndServer() {
        assertEquals(FederatedAddress("bob", "chat.example.org"), parseFederatedAddress("bob@chat.Example.org"))
        assertEquals(FederatedAddress("Jane Doe", "b.fed.test"), parseFederatedAddress(" @Jane Doe@b.fed.test "))
        assertEquals(FederatedAddress("bob", "b.fed.test"), parseFederatedAddress("@bob@b.fed.test"))
        // ":" is an ordinary character in a name.
        assertEquals(FederatedAddress("tr:old", "b.fed.test"), parseFederatedAddress("tr:old@b.fed.test"))
        assertEquals("bob@chat.example.org", formatFederatedAddress("bob", "chat.example.org"))
    }

    @Test
    fun treatsOrdinarySearchesAsPlain() {
        for (text in listOf(
            "bob", "bob@", "@example.org", "bob@localhost", "bob@10.0.0.1",
            "bob@example.org:443", "a@b@example.org", "note@ see you", "bob:example.org", "", "   "
        )) {
            assertNull("expected plain search: '$text'", parseFederatedAddress(text))
        }
    }

    @Test
    fun namesKnownDeliveryReasonsAndFallsBackForOthers() {
        assertEquals("The recipient does not accept it.", deliveryReasonText("refused"))
        assertEquals("Too many messages are waiting for that server.", deliveryReasonText("queue_full"))
        assertEquals("The other server did not accept it.", deliveryReasonText("something_new"))
        assertEquals("The other server did not accept it.", deliveryReasonText(null))
    }
}
