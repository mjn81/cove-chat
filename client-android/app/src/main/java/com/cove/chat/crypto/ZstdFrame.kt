package com.cove.chat.crypto

/**
 * File metadata carries no compression flag and the message-level `compression` label is unreliable, so the
 * decrypted body itself says whether it is zstd: a frame starts with the magic 0xFD2FB528 (little endian).
 * Bodies without it were uploaded raw by a bot, the API or another client and are the file as-is.
 */
object ZstdFrame {
    fun isFrame(b: ByteArray): Boolean =
        b.size >= 4 && b[0] == 0x28.toByte() && b[1] == 0xB5.toByte() && b[2] == 0x2F.toByte() && b[3] == 0xFD.toByte()

    /** Returns [plain] untouched when it is not a zstd frame, otherwise the result of [inflate]. */
    inline fun inflateIfCompressed(plain: ByteArray, inflate: (ByteArray) -> ByteArray): ByteArray =
        if (isFrame(plain)) inflate(plain) else plain
}
