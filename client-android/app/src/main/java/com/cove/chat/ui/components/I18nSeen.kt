package com.cove.chat.ui.components

/*
 * Text of the "New messages" divider, the "Seen" receipts and the "Send read receipts" switch, in Persian, Arabic,
 * Russian and Turkish. Same shape as [TypingFa]: English source text maps to the translation. The sentences with
 * counts are [SeenPatterns] with proper plural forms (ru: one/few/many/other, ar: zero/one/two/few/many/other;
 * fa and tr have one/other, which read the same here). Names inside a sentence are wrapped in bidi isolates by the
 * caller, so a name in another script cannot reorder the text around it.
 */

internal val SeenFa: Map<String, String> = mapOf(
    "Sent" to "ارسال شد",
    "Seen" to "دیده شد",
    "Not seen yet" to "هنوز دیده نشده",
    "Seen by" to "دیده‌شده توسط",
    "Jump to first unread message" to "رفتن به اولین پیام خوانده‌نشده",
    "Send read receipts" to "ارسال تأیید خواندن",
    "Let people in direct messages and small groups see when you have read their messages. If you turn this off, you will not see when others have read yours either." to
        "به افراد در گفتگوهای خصوصی و گروه‌های کوچک اجازه دهید ببینند چه زمانی پیام‌هایشان را خوانده‌اید. اگر این گزینه را خاموش کنید، شما هم نمی‌بینید که دیگران چه زمانی پیام‌های شما را خوانده‌اند."
)

internal val SeenAr: Map<String, String> = mapOf(
    "Sent" to "تم الإرسال",
    "Seen" to "تمت المشاهدة",
    "Not seen yet" to "لم تتم مشاهدتها بعد",
    "Seen by" to "شاهدها",
    "Jump to first unread message" to "الانتقال إلى أول رسالة غير مقروءة",
    "Send read receipts" to "إرسال إشعارات القراءة",
    "Let people in direct messages and small groups see when you have read their messages. If you turn this off, you will not see when others have read yours either." to
        "دع أعضاء المحادثات الخاصة والمجموعات الصغيرة يرون متى قرأت رسائلهم. إذا أوقفت هذا الخيار فلن ترى أنت أيضًا متى قرأ الآخرون رسائلك."
)

internal val SeenRu: Map<String, String> = mapOf(
    "Sent" to "Отправлено",
    "Seen" to "Прочитано",
    "Not seen yet" to "Ещё не прочитано",
    "Seen by" to "Прочитали",
    "Jump to first unread message" to "К первому непрочитанному сообщению",
    "Send read receipts" to "Отправлять отчёты о прочтении",
    "Let people in direct messages and small groups see when you have read their messages. If you turn this off, you will not see when others have read yours either." to
        "Пусть участники личных чатов и небольших групп видят, когда вы прочитали их сообщения. Если отключить, вы тоже не будете видеть, когда другие прочитали ваши."
)

internal val SeenTr: Map<String, String> = mapOf(
    "Sent" to "Gönderildi",
    "Seen" to "Görüldü",
    "Not seen yet" to "Henüz görülmedi",
    "Seen by" to "Görenler",
    "Jump to first unread message" to "İlk okunmamış mesaja git",
    "Send read receipts" to "Okundu bilgisini gönder",
    "Let people in direct messages and small groups see when you have read their messages. If you turn this off, you will not see when others have read yours either." to
        "Birebir sohbetlerdeki ve küçük gruplardaki kişilerin mesajlarını ne zaman okuduğunuzu görmesine izin verin. Bunu kapatırsanız, başkalarının sizin mesajlarınızı ne zaman okuduğunu da görmezsiniz."
)

/** Arabic (CLDR `ar`) "N new messages": zero, one, two, few = 3-10, many = 11-99, other = 100+. */
internal fun arNewMessages(n: Int): String = when {
    n == 0 -> "لا رسائل جديدة"
    n == 1 -> "رسالة جديدة واحدة"
    n == 2 -> "رسالتان جديدتان"
    n % 100 in 3..10 -> "$n رسائل جديدة"
    else -> "$n رسالة جديدة"
}

/** Arabic (CLDR `ar`) "Seen by N people". */
internal fun arSeenByCount(n: Int): String = when {
    n == 0 -> "شاهدها 0 أشخاص"
    n == 1 -> "شاهدها شخص واحد"
    n == 2 -> "شاهدها شخصان"
    n % 100 in 3..10 -> "شاهدها $n أشخاص"
    n % 100 in 11..99 -> "شاهدها $n شخصًا"
    else -> "شاهدها $n شخص"
}

internal val SeenPatterns: List<Pattern> = listOf(
    localizedPattern(
        Regex("(\\d+) new messages?"),
        { m -> "${m.groupValues[1]} پیام جدید" },
        { m -> arNewMessages(m.groupValues[1].toIntOrNull() ?: 100) },
        { m -> ruPlural(m.groupValues[1], "${m.groupValues[1]} новое сообщение", "${m.groupValues[1]} новых сообщения", "${m.groupValues[1]} новых сообщений") },
        { m -> "${m.groupValues[1]} yeni mesaj" }
    ),
    localizedPattern(
        Regex("(\\d+\\+?) new"),
        { m -> "${m.groupValues[1]} جدید" },
        { m -> "${m.groupValues[1]} جديدة" },
        { m -> "${m.groupValues[1]} новых" },
        { m -> "${m.groupValues[1]} yeni" }
    ),
    localizedPattern(
        Regex("Seen by (\\d+) (?:person|people)"),
        { m -> "دیده‌شده توسط ${m.groupValues[1]} نفر" },
        { m -> arSeenByCount(m.groupValues[1].toIntOrNull() ?: 100) },
        { m -> ruPlural(m.groupValues[1], "Прочитал ${m.groupValues[1]} человек", "Прочитали ${m.groupValues[1]} человека", "Прочитали ${m.groupValues[1]} человек") },
        { m -> "${m.groupValues[1]} kişi gördü" }
    ),
    localizedPattern(
        Regex("Seen by (.+)"),
        { m -> "دیده‌شده توسط ${m.groupValues[1].replace(", ", "، ")}" },
        { m -> "شاهدها ${m.groupValues[1].replace(", ", "، ")}" },
        { m -> "Прочитали: ${m.groupValues[1]}" },
        { m -> "${m.groupValues[1]} gördü" }
    ),
    // Direct messages: "Seen today at 02:32 PM", "Seen yesterday at ...", "Seen Mon, Jan 12 at ..." (the time is already formatted).
    localizedPattern(
        Regex("Seen today at (.+)"),
        { m -> "امروز ساعت ${m.groupValues[1]} دیده شد" },
        { m -> "شوهدت اليوم الساعة ${m.groupValues[1]}" },
        { m -> "Прочитано сегодня в ${m.groupValues[1]}" },
        { m -> "Bugün ${m.groupValues[1]}'de görüldü" }
    ),
    localizedPattern(
        Regex("Seen yesterday at (.+)"),
        { m -> "دیروز ساعت ${m.groupValues[1]} دیده شد" },
        { m -> "شوهدت أمس الساعة ${m.groupValues[1]}" },
        { m -> "Прочитано вчера в ${m.groupValues[1]}" },
        { m -> "Dün ${m.groupValues[1]}'de görüldü" }
    ),
    localizedPattern(
        Regex("Seen (?!by )(.+) at (.+)"),
        { m -> "${m.groupValues[1]} ساعت ${m.groupValues[2]} دیده شد" },
        { m -> "شوهدت ${m.groupValues[1]} الساعة ${m.groupValues[2]}" },
        { m -> "Прочитано ${m.groupValues[1]} в ${m.groupValues[2]}" },
        { m -> "${m.groupValues[1]} ${m.groupValues[2]}'de görüldü" }
    )
)
