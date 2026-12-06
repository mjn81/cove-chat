package com.cove.chat.ui.components

/*
 * Emoji reactions: the message action sheet, the who-reacted list and the refusal messages. Same shape as the other tables:
 * English source text maps to the translation; "and 3 more" is the pattern at the bottom.
 */

internal val ReactionsFa: Map<String, String> = mapOf(
    "React" to "واکنش",
    "Reactions" to "واکنش‌ها",
    "More emoji" to "ایموجی‌های بیشتر",
    "Select" to "انتخاب",
    "Message actions" to "اقدامات پیام",
    "Quick reactions" to "واکنش‌های سریع",
    "This message already has the most different reactions." to "این پیام به حداکثر تعداد واکنش‌های متفاوت رسیده است.",
    "Couldn't add that reaction." to "افزودن واکنش ممکن نشد."
)

internal val ReactionsAr: Map<String, String> = mapOf(
    "React" to "تفاعل",
    "Reactions" to "التفاعلات",
    "More emoji" to "المزيد من الرموز التعبيرية",
    "Select" to "تحديد",
    "Message actions" to "إجراءات الرسالة",
    "Quick reactions" to "تفاعلات سريعة",
    "This message already has the most different reactions." to "بلغت هذه الرسالة الحد الأقصى من التفاعلات المختلفة.",
    "Couldn't add that reaction." to "تعذّرت إضافة التفاعل."
)

internal val ReactionsRu: Map<String, String> = mapOf(
    "React" to "Реакция",
    "Reactions" to "Реакции",
    "More emoji" to "Больше эмодзи",
    "Select" to "Выбрать",
    "Message actions" to "Действия с сообщением",
    "Quick reactions" to "Быстрые реакции",
    "This message already has the most different reactions." to "У этого сообщения уже максимум разных реакций.",
    "Couldn't add that reaction." to "Не удалось добавить реакцию."
)

internal val ReactionsTr: Map<String, String> = mapOf(
    "React" to "Tepki ver",
    "Reactions" to "Tepkiler",
    "More emoji" to "Daha fazla emoji",
    "Select" to "Seç",
    "Message actions" to "Mesaj eylemleri",
    "Quick reactions" to "Hızlı tepkiler",
    "This message already has the most different reactions." to "Bu mesaj izin verilen en fazla farklı tepkiye ulaştı.",
    "Couldn't add that reaction." to "Tepki eklenemedi."
)

/** "and 3 more": the end of the who-reacted list. */
internal val ReactionsPatterns = listOf(
    localizedPattern(
        Regex("and (\\d+) more"),
        { "و ${it.groupValues[1]} نفر دیگر" },
        { "و ${it.groupValues[1]} آخرين" },
        { "и ещё ${it.groupValues[1]}" },
        { "ve ${it.groupValues[1]} kişi daha" }
    )
)
