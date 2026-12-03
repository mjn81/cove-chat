package com.cove.chat.ui.components

import java.text.Normalizer

private val combiningMarks = Regex("\\p{M}+")

/**
 * [text] normalised for matching what a user typed. The Turkish dotted and dotless i (İ, I, ı, i) all become `i`, the
 * text is lower-cased, decomposed (NFD), stripped of combining marks and recomposed (NFC). So "cagri" finds "Çağrı",
 * "елка" finds "ёлка" and an Arabic word with harakat is found without them. Persian letters are left unchanged.
 */
fun foldForSearch(text: String): String {
    val lowered = text.replace('İ', 'i').replace('ı', 'i').lowercase()
    val decomposed = Normalizer.normalize(lowered, Normalizer.Form.NFD)
    return Normalizer.normalize(combiningMarks.replace(decomposed, ""), Normalizer.Form.NFC)
}
