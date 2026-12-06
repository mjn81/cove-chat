package com.cove.chat.ui.components

/*
 * Mention notifications: the @everyone / @here picker rows, the muted-chat setting, the notification title and the
 * "next mention" button. English source text maps to the translation. {sender} and {chat} in the title are filled in
 * by the caller (CoveApp), so they must survive in every language.
 */

internal val MentionsFa: Map<String, String> = mapOf(
    "Notify everyone in this chat" to "اطلاع‌رسانی به همهٔ اعضای این گفتگو",
    "Notify members who are online" to "اطلاع‌رسانی به اعضای آنلاین",
    "Notify for @everyone in muted chats" to "اعلان @everyone در گفتگوهای بی‌صدا",
    "Let @everyone and @here mentions notify you even when a chat is muted. A direct @mention of you always notifies." to
        "اجازه دهید اشاره‌های @everyone و @here حتی وقتی گفتگو بی‌صدا است به شما اعلان بدهند. اشارهٔ مستقیم به شما همیشه اعلان می‌دهد.",
    "{sender} mentioned you in {chat}" to "{sender} در {chat} شما را نام برد",
    "Next mention" to "اشارهٔ بعدی"
)

internal val MentionsAr: Map<String, String> = mapOf(
    "Notify everyone in this chat" to "إشعار الجميع في هذه المحادثة",
    "Notify members who are online" to "إشعار الأعضاء المتصلين",
    "Notify for @everyone in muted chats" to "إشعارات @everyone في المحادثات المكتومة",
    "Let @everyone and @here mentions notify you even when a chat is muted. A direct @mention of you always notifies." to
        "اسمح لإشارات @everyone و@here بإشعارك حتى عند كتم المحادثة. الإشارة المباشرة إليك تُشعرك دائمًا.",
    "{sender} mentioned you in {chat}" to "{sender} أشار إليك في {chat}",
    "Next mention" to "الإشارة التالية"
)

internal val MentionsRu: Map<String, String> = mapOf(
    "Notify everyone in this chat" to "Уведомить всех в этом чате",
    "Notify members who are online" to "Уведомить участников, которые сейчас в сети",
    "Notify for @everyone in muted chats" to "Уведомления о @everyone в чатах без звука",
    "Let @everyone and @here mentions notify you even when a chat is muted. A direct @mention of you always notifies." to
        "Пусть упоминания @everyone и @here уведомляют вас, даже если чат отключён. Прямое упоминание вас уведомляет всегда.",
    "{sender} mentioned you in {chat}" to "{sender} упомянул(а) вас в {chat}",
    "Next mention" to "Следующее упоминание"
)

internal val MentionsTr: Map<String, String> = mapOf(
    "Notify everyone in this chat" to "Bu sohbetteki herkesi bilgilendir",
    "Notify members who are online" to "Çevrimiçi üyeleri bilgilendir",
    "Notify for @everyone in muted chats" to "Sessize alınmış sohbetlerde @everyone için bildir",
    "Let @everyone and @here mentions notify you even when a chat is muted. A direct @mention of you always notifies." to
        "Sohbet sessize alınmış olsa bile @everyone ve @here bahsetmeleri size bildirim göndersin. Doğrudan @bahsetme her zaman bildirir.",
    "{sender} mentioned you in {chat}" to "{sender} sizi {chat} sohbetinde andı",
    "Next mention" to "Sonraki bahsetme"
)
