package com.cove.chat.ui.components

/*
 * Chat list prefs (mute, pin, archive): menu entries, marks and messages. Same shape as the other tables: English source
 * text maps to the translation; the strings with a number are the pattern at the bottom.
 */

internal val ChatPrefsFa: Map<String, String> = mapOf(
    "Mute for 1 hour" to "بی‌صدا کردن برای ۱ ساعت",
    "Mute for 8 hours" to "بی‌صدا کردن برای ۸ ساعت",
    "Mute for 1 day" to "بی‌صدا کردن برای ۱ روز",
    "Mute always" to "بی‌صدا کردن برای همیشه",
    "Unmute" to "باصدا کردن",
    "Pin" to "سنجاق کردن",
    "Unpin" to "برداشتن سنجاق",
    "Pinned" to "سنجاق‌شده",
    "Move up" to "انتقال به بالا",
    "Move down" to "انتقال به پایین",
    "Archive" to "بایگانی",
    "Unarchive" to "خارج کردن از بایگانی",
    "Archived" to "بایگانی‌شده",
    "No archived chats" to "گفتگوی بایگانی‌شده‌ای وجود ندارد",
    "You can pin up to 10 chats" to "حداکثر ۱۰ گفتگو را می‌توانید سنجاق کنید"
)

internal val ChatPrefsAr: Map<String, String> = mapOf(
    "Mute for 1 hour" to "كتم لمدة ساعة",
    "Mute for 8 hours" to "كتم لمدة 8 ساعات",
    "Mute for 1 day" to "كتم لمدة يوم",
    "Mute always" to "كتم دائمًا",
    "Unmute" to "إلغاء الكتم",
    "Pin" to "تثبيت",
    "Unpin" to "إلغاء التثبيت",
    "Pinned" to "مثبّتة",
    "Move up" to "نقل للأعلى",
    "Move down" to "نقل للأسفل",
    "Archive" to "أرشفة",
    "Unarchive" to "إلغاء الأرشفة",
    "Archived" to "المؤرشفة",
    "No archived chats" to "لا توجد محادثات مؤرشفة",
    "You can pin up to 10 chats" to "يمكنك تثبيت 10 محادثات كحد أقصى"
)

internal val ChatPrefsRu: Map<String, String> = mapOf(
    "Mute for 1 hour" to "Отключить звук на 1 час",
    "Mute for 8 hours" to "Отключить звук на 8 часов",
    "Mute for 1 day" to "Отключить звук на 1 день",
    "Mute always" to "Отключить звук навсегда",
    "Unmute" to "Включить звук",
    "Pin" to "Закрепить",
    "Unpin" to "Открепить",
    "Pinned" to "Закреплён",
    "Move up" to "Переместить выше",
    "Move down" to "Переместить ниже",
    "Archive" to "В архив",
    "Unarchive" to "Из архива",
    "Archived" to "Архив",
    "No archived chats" to "Нет архивных чатов",
    "You can pin up to 10 chats" to "Можно закрепить не более 10 чатов"
)

internal val ChatPrefsTr: Map<String, String> = mapOf(
    "Mute for 1 hour" to "1 saat sessize al",
    "Mute for 8 hours" to "8 saat sessize al",
    "Mute for 1 day" to "1 gün sessize al",
    "Mute always" to "Her zaman sessize al",
    "Unmute" to "Sesi aç",
    "Pin" to "Sabitle",
    "Unpin" to "Sabitlemeyi kaldır",
    "Pinned" to "Sabitlendi",
    "Move up" to "Yukarı taşı",
    "Move down" to "Aşağı taşı",
    "Archive" to "Arşivle",
    "Unarchive" to "Arşivden çıkar",
    "Archived" to "Arşivlenenler",
    "No archived chats" to "Arşivlenmiş sohbet yok",
    "You can pin up to 10 chats" to "En fazla 10 sohbet sabitleyebilirsiniz"
)

/** "Archived (3)": the row at the top of the chat list. */
internal val ChatPrefsPatterns = listOf(
    localizedPattern(
        Regex("Archived \\((\\d+)\\)"),
        { "بایگانی‌شده (${it.groupValues[1]})" },
        { "المؤرشفة (${it.groupValues[1]})" },
        { "Архив (${it.groupValues[1]})" },
        { "Arşivlenenler (${it.groupValues[1]})" }
    )
)
