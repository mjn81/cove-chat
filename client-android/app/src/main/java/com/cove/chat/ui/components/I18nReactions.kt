package com.cove.chat.ui.components

/*
 * Emoji reactions: the React sheet, the who-reacted list and the refusal messages. Same shape as the other tables:
 * English source text maps to the translation; "and 3 more" is the pattern at the bottom.
 */

internal val ReactionsFa: Map<String, String> = mapOf(
    "React" to "واکنش",
    "Reactions" to "واکنش‌ها",
    "More emoji" to "ایموجی‌های بیشتر",
    "Select" to "انتخاب",
    "This message already has the most different reactions." to "این پیام به حداکثر تعداد واکنش‌های متفاوت رسیده است.",
    "You can add up to 3 different reactions to a message." to "می‌توانید حداکثر ۳ واکنش متفاوت به یک پیام بدهید.",
    "Couldn't add that reaction." to "افزودن واکنش ممکن نشد."
)

internal val ReactionsAr: Map<String, String> = mapOf(
    "React" to "تفاعل",
    "Reactions" to "التفاعلات",
    "More emoji" to "المزيد من الرموز التعبيرية",
    "Select" to "تحديد",
    "This message already has the most different reactions." to "بلغت هذه الرسالة الحد الأقصى من التفاعلات المختلفة.",
    "You can add up to 3 different reactions to a message." to "يمكنك إضافة 3 تفاعلات مختلفة كحد أقصى على الرسالة.",
    "Couldn't add that reaction." to "تعذّرت إضافة التفاعل."
)

internal val ReactionsRu: Map<String, String> = mapOf(
    "React" to "Реакция",
    "Reactions" to "Реакции",
    "More emoji" to "Больше эмодзи",
    "Select" to "Выбрать",
    "This message already has the most different reactions." to "У этого сообщения уже максимум разных реакций.",
    "You can add up to 3 different reactions to a message." to "К сообщению можно добавить не больше 3 разных реакций.",
    "Couldn't add that reaction." to "Не удалось добавить реакцию."
)

internal val ReactionsTr: Map<String, String> = mapOf(
    "React" to "Tepki ver",
    "Reactions" to "Tepkiler",
    "More emoji" to "Daha fazla emoji",
    "Select" to "Seç",
    "This message already has the most different reactions." to "Bu mesaj izin verilen en fazla farklı tepkiye ulaştı.",
    "You can add up to 3 different reactions to a message." to "Bir mesaja en fazla 3 farklı tepki verebilirsiniz.",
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
