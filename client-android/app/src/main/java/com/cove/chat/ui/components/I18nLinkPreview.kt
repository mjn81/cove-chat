package com.cove.chat.ui.components

/*
 * Link previews: the "Generate link previews" setting, the composer chip and the card's description, in Persian,
 * Arabic, Russian and Turkish. Same shape as [PinsFa]: English source text maps to the translation; "Link preview: %s"
 * embeds the title, so it is a pattern at the bottom.
 */

internal val LinkPreviewFa: Map<String, String> = mapOf(
    "Generate link previews" to "ساخت پیش‌نمایش پیوند",
    "Fetches the first link's title and image on this device and sends it encrypted with your message. Cove's server never sees the link." to "عنوان و تصویر اولین پیوند را روی همین دستگاه دریافت می‌کند و به‌صورت رمزگذاری‌شده همراه پیامتان می‌فرستد. سرور Cove هرگز پیوند را نمی‌بیند.",
    "Remove link preview" to "حذف پیش‌نمایش پیوند",
    "Loading preview…" to "در حال بارگذاری پیش‌نمایش…",
    "Link preview" to "پیش‌نمایش پیوند",
    "Shared files and links" to "پرونده‌ها و پیوندهای مشترک"
)

internal val LinkPreviewAr: Map<String, String> = mapOf(
    "Generate link previews" to "إنشاء معاينات الروابط",
    "Fetches the first link's title and image on this device and sends it encrypted with your message. Cove's server never sees the link." to "يجلب عنوان أول رابط وصورته على هذا الجهاز ويرسله مشفّراً مع رسالتك. لا يرى خادم Cove الرابط أبداً.",
    "Remove link preview" to "إزالة معاينة الرابط",
    "Loading preview…" to "جارٍ تحميل المعاينة…",
    "Link preview" to "معاينة الرابط",
    "Shared files and links" to "الملفات والروابط المشتركة"
)

internal val LinkPreviewRu: Map<String, String> = mapOf(
    "Generate link previews" to "Создавать превью ссылок",
    "Fetches the first link's title and image on this device and sends it encrypted with your message. Cove's server never sees the link." to "Заголовок и изображение первой ссылки загружаются на этом устройстве и отправляются в зашифрованном виде вместе с сообщением. Сервер Cove никогда не видит ссылку.",
    "Remove link preview" to "Убрать превью ссылки",
    "Loading preview…" to "Загрузка превью…",
    "Link preview" to "Превью ссылки",
    "Shared files and links" to "Общие файлы и ссылки"
)

internal val LinkPreviewTr: Map<String, String> = mapOf(
    "Generate link previews" to "Bağlantı önizlemeleri oluştur",
    "Fetches the first link's title and image on this device and sends it encrypted with your message. Cove's server never sees the link." to "İlk bağlantının başlığını ve görselini bu cihazda alır ve mesajınızla birlikte şifrelenmiş olarak gönderir. Cove sunucusu bağlantıyı asla görmez.",
    "Remove link preview" to "Bağlantı önizlemesini kaldır",
    "Loading preview…" to "Önizleme yükleniyor…",
    "Link preview" to "Bağlantı önizlemesi",
    "Shared files and links" to "Paylaşılan dosyalar ve bağlantılar"
)

/** "Link preview: Example title" (the card's accessibility description). */
internal val LinkPreviewPatterns = listOf(
    localizedPattern(
        Regex("Link preview: (.+)"),
        { "پیش‌نمایش پیوند: ${it.groupValues[1]}" },
        { "معاينة الرابط: ${it.groupValues[1]}" },
        { "Превью ссылки: ${it.groupValues[1]}" },
        { "Bağlantı önizlemesi: ${it.groupValues[1]}" }
    )
)
