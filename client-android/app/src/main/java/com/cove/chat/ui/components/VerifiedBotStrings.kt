package com.cove.chat.ui.components

/*
 * Verified-bot strings (the badge's accessible label and the profile line), from client-web/src/i18n/locales
 * {en,fa,ar,ru,tr}.json (bots.verified, bots.verified_title, bots.verified_line). Keyed by the English source text,
 * like the other per-feature string files.
 */

internal val VerifiedFa: Map<String, String> = mapOf(
    "Verified" to "تأییدشده",
    "Official bot, verified by this server" to "ربات رسمی، تأییدشده توسط این سرور",
)

internal val VerifiedAr: Map<String, String> = mapOf(
    "Verified" to "موثّق",
    "Official bot, verified by this server" to "بوت رسمي، موثّق من هذا الخادم",
)

internal val VerifiedRu: Map<String, String> = mapOf(
    "Verified" to "Подтверждён",
    "Official bot, verified by this server" to "Официальный бот, подтверждён этим сервером",
)

internal val VerifiedTr: Map<String, String> = mapOf(
    "Verified" to "Doğrulanmış",
    "Official bot, verified by this server" to "Resmî bot, bu sunucu tarafından doğrulandı",
)
