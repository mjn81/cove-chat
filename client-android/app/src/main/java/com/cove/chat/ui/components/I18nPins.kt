package com.cove.chat.ui.components

/*
 * Pinned messages: the Pin / Unpin action, the pinned bar and its list, the "X pinned a message" line and the
 * channel setting, in Persian, Arabic, Russian and Turkish. Same shape as [ReactionsFa]: English source text maps to
 * the translation; the counter and the event line are patterns at the bottom. The wording matches client-web.
 */

internal val PinsFa: Map<String, String> = mapOf(
    "All pinned messages" to "همهٔ پیام‌های سنجاق‌شده",
    "Go to pinned message" to "رفتن به پیام سنجاق‌شده",
    "No pinned messages" to "پیام سنجاق‌شده‌ای وجود ندارد",
    "Members can pin messages" to "اعضا می‌توانند پیام سنجاق کنند",
    "Let every member pin and unpin messages. Admins can always pin." to "به همهٔ اعضا اجازه دهید پیام‌ها را سنجاق کنند یا سنجاقشان را بردارند. مدیران همیشه می‌توانند سنجاق کنند."
)

internal val PinsAr: Map<String, String> = mapOf(
    "All pinned messages" to "كل الرسائل المثبّتة",
    "Go to pinned message" to "الانتقال إلى الرسالة المثبّتة",
    "No pinned messages" to "لا توجد رسائل مثبّتة",
    "Members can pin messages" to "يمكن للأعضاء تثبيت الرسائل",
    "Let every member pin and unpin messages. Admins can always pin." to "اسمح لكل الأعضاء بتثبيت الرسائل وإلغاء تثبيتها. يمكن للمشرفين التثبيت دائماً."
)

internal val PinsRu: Map<String, String> = mapOf(
    "All pinned messages" to "Все закреплённые сообщения",
    "Go to pinned message" to "Перейти к закреплённому сообщению",
    "No pinned messages" to "Нет закреплённых сообщений",
    "Members can pin messages" to "Участники могут закреплять сообщения",
    "Let every member pin and unpin messages. Admins can always pin." to "Разрешить всем участникам закреплять и откреплять сообщения. Администраторы могут закреплять всегда."
)

internal val PinsTr: Map<String, String> = mapOf(
    "All pinned messages" to "Tüm sabitlenmiş mesajlar",
    "Go to pinned message" to "Sabitlenmiş mesaja git",
    "No pinned messages" to "Sabitlenmiş mesaj yok",
    "Members can pin messages" to "Üyeler mesaj sabitleyebilir",
    "Let every member pin and unpin messages. Admins can always pin." to "Tüm üyelerin mesaj sabitlemesine ve kaldırmasına izin verin. Yöneticiler her zaman sabitleyebilir."
)

/** "Pinned 2/5" (the bar's counter) and "Alice pinned a message" (the line in the chat). */
internal val PinsPatterns = listOf(
    localizedPattern(
        Regex("Pinned (\\d+)/(\\d+)"),
        { "سنجاق‌شده ${it.groupValues[1]}/${it.groupValues[2]}" },
        { "مثبّتة ${it.groupValues[1]}/${it.groupValues[2]}" },
        { "Закреплено ${it.groupValues[1]}/${it.groupValues[2]}" },
        { "Sabitlenen ${it.groupValues[1]}/${it.groupValues[2]}" }
    ),
    localizedPattern(
        Regex("(.+) pinned a message"),
        { "${it.groupValues[1]} یک پیام را سنجاق کرد" },
        { "ثبّت ${it.groupValues[1]} رسالة" },
        { "${it.groupValues[1]} закрепил(а) сообщение" },
        { "${it.groupValues[1]} bir mesajı sabitledi" }
    )
)
