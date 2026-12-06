package com.cove.chat.ui.components

/*
 * Text of the typing indicator ("Alice is typing", "Alice and Bob are typing", "3 people are typing", the chat-list
 * "typing…" preview) and the privacy switch, in Persian, Arabic, Russian and Turkish. Same shape as [SearchFa]: English
 * source text maps to the translation. The sentences with names and counts are [TypingPatterns] with proper plural
 * forms (ru: one/few/many, ar: zero/one/two/few/many/other; fa and tr have one/other, which read the same here).
 * The animated dots stand in for the ellipsis, so these sentences have none.
 */

internal val TypingFa: Map<String, String> = mapOf(
    "Someone is typing" to "کسی در حال نوشتن است",
    "typing…" to "در حال نوشتن…",
    "Send typing indicators" to "ارسال نشانگر نوشتن",
    "Let others in your chats see when you are typing." to "اجازه دهید دیگران در گفتگوهایتان ببینند که شما در حال نوشتن هستید."
)

internal val TypingAr: Map<String, String> = mapOf(
    "Someone is typing" to "شخص ما يكتب",
    "typing…" to "يكتب…",
    "Send typing indicators" to "إرسال مؤشر الكتابة",
    "Let others in your chats see when you are typing." to "اسمح للآخرين في محادثاتك برؤية أنك تكتب."
)

internal val TypingRu: Map<String, String> = mapOf(
    "Someone is typing" to "Кто-то печатает",
    "typing…" to "печатает…",
    "Send typing indicators" to "Показывать, что я печатаю",
    "Let others in your chats see when you are typing." to "Пусть другие участники ваших чатов видят, когда вы печатаете."
)

internal val TypingTr: Map<String, String> = mapOf(
    "Someone is typing" to "Biri yazıyor",
    "typing…" to "yazıyor…",
    "Send typing indicators" to "Yazma göstergesini gönder",
    "Let others in your chats see when you are typing." to "Sohbetlerinizdeki diğer kişiler yazdığınızı görebilsin."
)

/** Arabic (CLDR `ar`) wording of "N people are typing"; few = 3-10, many = 11-99, other = 100+. */
internal fun arPeopleTyping(n: Int): String = when {
    n == 0 -> "لا أحد يكتب"
    n == 1 -> "شخص واحد يكتب"
    n == 2 -> "شخصان يكتبان"
    n % 100 in 3..10 -> "$n أشخاص يكتبون"
    n % 100 in 11..99 -> "$n شخصًا يكتبون"
    else -> "$n شخص يكتبون"
}

internal val TypingPatterns: List<Pattern> = listOf(
    localizedPattern(
        Regex("(.+) is typing"),
        { m -> "${m.groupValues[1]} در حال نوشتن است" }, { m -> "${m.groupValues[1]} يكتب" },
        { m -> "${m.groupValues[1]} печатает" }, { m -> "${m.groupValues[1]} yazıyor" }
    ),
    localizedPattern(
        Regex("(.+) and (.+) are typing"),
        { m -> "${m.groupValues[1]} و ${m.groupValues[2]} در حال نوشتن هستند" },
        { m -> "${m.groupValues[1]} و${m.groupValues[2]} يكتبان" },
        { m -> "${m.groupValues[1]} и ${m.groupValues[2]} печатают" },
        { m -> "${m.groupValues[1]} ve ${m.groupValues[2]} yazıyor" }
    ),
    localizedPattern(
        Regex("(\\d+) people are typing"),
        { m -> "${m.groupValues[1]} نفر در حال نوشتن هستند" },
        { m -> arPeopleTyping(m.groupValues[1].toIntOrNull() ?: 100) },
        { m -> ruPlural(m.groupValues[1], "Печатает ${m.groupValues[1]} человек", "Печатают ${m.groupValues[1]} человека", "Печатают ${m.groupValues[1]} человек") },
        { m -> "${m.groupValues[1]} kişi yazıyor" }
    )
)
