package com.cove.chat.ui.components

/**
 * [text] lower-cased for matching what a user typed. The Turkish dotted and dotless i (İ, I, ı, i) all become `i`, so
 * "istanbul" finds "İstanbul" and "ışık" finds "IŞIK" whatever the app language is.
 */
fun foldForSearch(text: String): String = text.replace('İ', 'i').replace('ı', 'i').lowercase()
