package com.cove.chat.ui.components

import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDirection

/** A message reads in the direction of its own first strong character, whatever the UI direction is. */
internal val MessageTextDirection = TextDirection.Content

/** Start resolves per paragraph against that direction: Latin starts left and Arabic starts right in an LTR and an RTL UI. */
internal val MessageTextAlign = TextAlign.Start

/** True when the first strong character of [text] is right-to-left (Arabic, Persian, Hebrew); neutrals are skipped. */
internal fun firstStrongIsRtl(text: String): Boolean {
    for (ch in text) {
        when (Character.getDirectionality(ch)) {
            Character.DIRECTIONALITY_RIGHT_TO_LEFT, Character.DIRECTIONALITY_RIGHT_TO_LEFT_ARABIC -> return true
            Character.DIRECTIONALITY_LEFT_TO_RIGHT -> return false
            else -> {}
        }
    }
    return false
}
