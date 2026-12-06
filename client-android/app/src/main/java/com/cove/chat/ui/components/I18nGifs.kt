package com.cove.chat.ui.components

/*
 * GIF search: the GIFs tab of the emoji panel and the GIF bubble, in Persian, Arabic, Russian and Turkish. Same shape
 * as [LinkPreviewFa]: English source text maps to the translation; "Send GIF: %s" embeds the GIF's title, so it is a
 * pattern at the bottom.
 */

internal val GifsFa: Map<String, String> = mapOf(
    "GIFs" to "گیف",
    "Search GIFs" to "جستجوی گیف",
    "Clear search" to "پاک کردن جستجو",
    "Trending" to "پرطرفدار",
    "No GIFs found. Try other words." to "گیفی پیدا نشد. کلمات دیگری را امتحان کنید.",
    "GIFs could not be loaded." to "بارگذاری گیف‌ها ممکن نشد.",
    "Try again" to "تلاش دوباره",
    "Send this GIF" to "ارسال این گیف",
    "Play GIF" to "پخش گیف",
    "Pause GIF" to "توقف گیف",
    "Couldn't send the GIF." to "ارسال گیف ممکن نشد.",
    "GIF" to "GIF"
)

internal val GifsAr: Map<String, String> = mapOf(
    "GIFs" to "صور GIF",
    "Search GIFs" to "ابحث عن صور GIF",
    "Clear search" to "مسح البحث",
    "Trending" to "الأكثر رواجًا",
    "No GIFs found. Try other words." to "لم يتم العثور على صور GIF. جرّب كلمات أخرى.",
    "GIFs could not be loaded." to "تعذّر تحميل صور GIF.",
    "Try again" to "حاول مرة أخرى",
    "Send this GIF" to "إرسال صورة GIF هذه",
    "Play GIF" to "تشغيل GIF",
    "Pause GIF" to "إيقاف GIF مؤقتًا",
    "Couldn't send the GIF." to "تعذّر إرسال صورة GIF.",
    "GIF" to "GIF"
)

internal val GifsRu: Map<String, String> = mapOf(
    "GIFs" to "GIF-анимации",
    "Search GIFs" to "Поиск GIF",
    "Clear search" to "Очистить поиск",
    "Trending" to "В тренде",
    "No GIFs found. Try other words." to "GIF не найдены. Попробуйте другие слова.",
    "GIFs could not be loaded." to "Не удалось загрузить GIF.",
    "Try again" to "Повторить",
    "Send this GIF" to "Отправить эту GIF",
    "Play GIF" to "Воспроизвести GIF",
    "Pause GIF" to "Приостановить GIF",
    "Couldn't send the GIF." to "Не удалось отправить GIF.",
    "GIF" to "GIF"
)

internal val GifsTr: Map<String, String> = mapOf(
    "GIFs" to "GIF",
    "Search GIFs" to "GIF ara",
    "Clear search" to "Aramayı temizle",
    "Trending" to "Trend olanlar",
    "No GIFs found. Try other words." to "GIF bulunamadı. Başka kelimeler deneyin.",
    "GIFs could not be loaded." to "GIF'ler yüklenemedi.",
    "Try again" to "Tekrar dene",
    "Send this GIF" to "Bu GIF'i gönder",
    "Play GIF" to "GIF'i oynat",
    "Pause GIF" to "GIF'i duraklat",
    "Couldn't send the GIF." to "GIF gönderilemedi.",
    "GIF" to "GIF"
)

/** "Send GIF: happy cat" (the tile's accessibility description). */
internal val GifsPatterns = listOf(
    localizedPattern(
        Regex("Send GIF: (.+)"),
        { "ارسال گیف: ${it.groupValues[1]}" },
        { "إرسال GIF: ${it.groupValues[1]}" },
        { "Отправить GIF: ${it.groupValues[1]}" },
        { "GIF gönder: ${it.groupValues[1]}" }
    )
)
