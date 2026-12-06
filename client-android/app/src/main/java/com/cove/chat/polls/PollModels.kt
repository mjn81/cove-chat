package com.cove.chat.polls

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** The plaintext, server-validated part of a poll (`poll` next to a message's ciphertext); [options] is the option count. */
@Serializable
data class PollSettings(
    val options: Int = 0,
    val multiple: Boolean = false,
    val anonymous: Boolean = false,
    /** RFC3339 UTC end time; null for a poll that stays open until someone closes it. */
    @SerialName("closes_at") val closesAt: String? = null
)

/**
 * The vote tally of a poll as the history lists it for me. A poll message without it has no votes. [voters] (per option,
 * capped at [PollLogic.MAX_VOTERS_SHOWN]) exists only for a non-anonymous poll.
 */
@Serializable
data class PollState(
    val counts: List<Int> = emptyList(),
    @SerialName("total_voters") val totalVoters: Int = 0,
    val closed: Boolean = false,
    @SerialName("my_votes") val myVotes: List<Int> = emptyList(),
    val voters: List<List<String>>? = null
)

/** Payload of the `poll_update` event: the tally for everyone; a non-anonymous poll adds who voted and their new selection. */
@Serializable
data class PollUpdate(
    @SerialName("channel_id") val channelId: String = "",
    @SerialName("message_id") val messageId: String = "",
    val counts: List<Int> = emptyList(),
    @SerialName("total_voters") val totalVoters: Int = 0,
    val closed: Boolean = false,
    @SerialName("voter_id") val voterId: String? = null,
    @SerialName("voter_options") val voterOptions: List<Int>? = null
)

/** Payload of `poll_me`: my own selection, sent to my connections only. */
@Serializable
data class PollMe(
    @SerialName("channel_id") val channelId: String = "",
    @SerialName("message_id") val messageId: String = "",
    @SerialName("my_votes") val myVotes: List<Int> = emptyList()
)

/** Payload of `poll_error`: code is poll_invalid, not_found, forbidden, poll_closed or poll_unsupported. */
@Serializable
data class PollError(
    @SerialName("channel_id") val channelId: String = "",
    @SerialName("message_id") val messageId: String = "",
    val code: String = ""
)

/** Payload of the `message_error` event (the server refused a message I sent, e.g. a poll in a shared chat). */
@Serializable
data class MessageError(
    @SerialName("channel_id") val channelId: String = "",
    val code: String = "",
    val error: String = "",
    /** With `slow_mode`: how long the sender still has to wait, in milliseconds. */
    @SerialName("retry_after_ms") val retryAfterMs: Long = 0
)

/** Payload of the `poll_vote` request: my WHOLE new selection (empty = retract). */
@Serializable
data class OutboundPollVote(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String,
    @SerialName("option_indexes") val optionIndexes: List<Int>
)

/** Payload of the `poll_close` request. */
@Serializable
data class OutboundPollClose(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String
)
