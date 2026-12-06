package com.cove.chat.ui.components

/*
 * Chat export: the Export chat dialog and the labels printed inside the exported HTML, in Persian, Arabic, Russian and
 * Turkish. Same shape as [PinsFa]: English source text maps to the translation; the lines with numbers are patterns at the
 * bottom. The wording matches client-web (`export.*`). "Messages", "Pinned", "Poll" and "Reactions" already exist elsewhere.
 */

internal val ExportFa: Map<String, String> = mapOf(
    "Chat options" to "گزینه‌های گفتگو",
    "Export chat" to "برون‌بری گفتگو",
    "Save a copy of this chat as a file. Messages are decrypted on this device; nothing readable ever goes through the server." to
        "یک نسخه از این گفتگو را به‌صورت فایل ذخیره کنید. پیام‌ها روی همین دستگاه رمزگشایی می‌شوند و هیچ متن خوانایی از سرور عبور نمی‌کند.",
    "Format" to "قالب",
    "HTML (readable page)" to "HTML (صفحهٔ خوانا)",
    "JSON (for programs)" to "JSON (برای برنامه‌ها)",
    "Date range" to "بازهٔ زمانی",
    "Leave both empty to export the whole chat." to "برای برون‌بری کل گفتگو هر دو را خالی بگذارید.",
    "Include attachments" to "همراه با پیوست‌ها",
    "Adds photos, files, voice and video messages in a ZIP archive next to the chat." to "عکس‌ها، فایل‌ها، پیام‌های صوتی و تصویری را در یک آرشیو ZIP کنار گفتگو اضافه می‌کند.",
    "Attachments are limited to 500 MB per export. Larger totals are cut off: the remaining files are listed in the chat but not included." to
        "پیوست‌ها در هر برون‌بری تا ۵۰۰ مگابایت محدودند. مجموع بیشتر بریده می‌شود: فایل‌های باقی‌مانده در گفتگو فهرست می‌شوند اما همراه نخواهند بود.",
    "Cancel export" to "لغو برون‌بری",
    "Export" to "برون‌بری",
    "Export again" to "برون‌بری دوباره",
    "Writing the file..." to "در حال نوشتن فایل...",
    "Export finished" to "برون‌بری تمام شد",
    "Export cancelled. Nothing was saved." to "برون‌بری لغو شد. چیزی ذخیره نشد.",
    "The export failed. Check your connection and try again." to "برون‌بری ناموفق بود. اتصال خود را بررسی کنید و دوباره تلاش کنید.",
    "This device does not have the key for this chat yet, so it cannot be exported." to "کلید این گفتگو هنوز روی این دستگاه نیست، بنابراین برون‌بری ممکن نیست.",
    "Exported" to "زمان برون‌بری",
    "Range" to "بازه",
    "edited" to "ویرایش‌شده",
    "Reply to" to "پاسخ به",
    "closed" to "بسته",
    "Voters" to "رأی‌دهندگان",
    "system" to "سیستم",
    "Sticker" to "استیکر",
    "Channel invite" to "دعوت به کانال",
    "not included" to "همراه نشده",
    "This message could not be decrypted on this device." to "این پیام روی این دستگاه رمزگشایی نشد.",
    "No messages in this range." to "در این بازه پیامی نیست.",
    "beginning" to "ابتدا",
    "now" to "اکنون"
)

internal val ExportAr: Map<String, String> = mapOf(
    "Chat options" to "خيارات المحادثة",
    "Export chat" to "تصدير المحادثة",
    "Save a copy of this chat as a file. Messages are decrypted on this device; nothing readable ever goes through the server." to
        "احفظ نسخة من هذه المحادثة كملف. تُفك الرسائل على هذا الجهاز، ولا يمر أي نص مقروء عبر الخادم.",
    "Format" to "الصيغة",
    "HTML (readable page)" to "HTML (صفحة مقروءة)",
    "JSON (for programs)" to "JSON (للبرامج)",
    "Date range" to "النطاق الزمني",
    "Leave both empty to export the whole chat." to "اترك الحقلين فارغين لتصدير المحادثة كاملة.",
    "Include attachments" to "تضمين المرفقات",
    "Adds photos, files, voice and video messages in a ZIP archive next to the chat." to "يضيف الصور والملفات والرسائل الصوتية ورسائل الفيديو في أرشيف ZIP بجانب المحادثة.",
    "Attachments are limited to 500 MB per export. Larger totals are cut off: the remaining files are listed in the chat but not included." to
        "المرفقات محدودة بـ 500 ميغابايت لكل عملية تصدير. يُقطع ما يتجاوز ذلك: تظهر الملفات المتبقية في المحادثة لكنها لا تُضمَّن.",
    "Cancel export" to "إلغاء التصدير",
    "Export" to "تصدير",
    "Export again" to "تصدير مرة أخرى",
    "Writing the file..." to "جارٍ كتابة الملف...",
    "Export finished" to "اكتمل التصدير",
    "Export cancelled. Nothing was saved." to "أُلغي التصدير. لم يُحفظ شيء.",
    "The export failed. Check your connection and try again." to "فشل التصدير. تحقق من اتصالك وحاول مرة أخرى.",
    "This device does not have the key for this chat yet, so it cannot be exported." to "لا يملك هذا الجهاز مفتاح هذه المحادثة بعد، لذلك لا يمكن تصديرها.",
    "Exported" to "وقت التصدير",
    "Range" to "النطاق",
    "edited" to "معدّلة",
    "Reply to" to "رد على",
    "closed" to "مغلق",
    "Voters" to "المصوّتون",
    "system" to "النظام",
    "Sticker" to "ملصق",
    "Channel invite" to "دعوة إلى قناة",
    "not included" to "غير مضمّن",
    "This message could not be decrypted on this device." to "تعذر فك تشفير هذه الرسالة على هذا الجهاز.",
    "No messages in this range." to "لا توجد رسائل في هذا النطاق.",
    "beginning" to "البداية",
    "now" to "الآن"
)

internal val ExportRu: Map<String, String> = mapOf(
    "Chat options" to "Параметры чата",
    "Export chat" to "Экспорт чата",
    "Save a copy of this chat as a file. Messages are decrypted on this device; nothing readable ever goes through the server." to
        "Сохраните копию этого чата в виде файла. Сообщения расшифровываются на этом устройстве, читаемый текст не проходит через сервер.",
    "Format" to "Формат",
    "HTML (readable page)" to "HTML (читаемая страница)",
    "JSON (for programs)" to "JSON (для программ)",
    "Date range" to "Период",
    "Leave both empty to export the whole chat." to "Оставьте оба поля пустыми, чтобы выгрузить весь чат.",
    "Include attachments" to "Включить вложения",
    "Adds photos, files, voice and video messages in a ZIP archive next to the chat." to "Добавляет фото, файлы, голосовые и видеосообщения в ZIP-архив рядом с чатом.",
    "Attachments are limited to 500 MB per export. Larger totals are cut off: the remaining files are listed in the chat but not included." to
        "Вложения ограничены 500 МБ на один экспорт. Всё, что больше, не включается: остальные файлы перечислены в чате, но в архив не попадут.",
    "Cancel export" to "Отменить экспорт",
    "Export" to "Экспортировать",
    "Export again" to "Экспортировать ещё раз",
    "Writing the file..." to "Запись файла...",
    "Export finished" to "Экспорт завершён",
    "Export cancelled. Nothing was saved." to "Экспорт отменён. Ничего не сохранено.",
    "The export failed. Check your connection and try again." to "Не удалось выполнить экспорт. Проверьте соединение и повторите попытку.",
    "This device does not have the key for this chat yet, so it cannot be exported." to "На этом устройстве ещё нет ключа этого чата, поэтому экспорт невозможен.",
    "Exported" to "Экспортировано",
    "Range" to "Период",
    "edited" to "изменено",
    "Reply to" to "Ответ на",
    "closed" to "закрыт",
    "Voters" to "Проголосовало",
    "system" to "системное",
    "Sticker" to "Стикер",
    "Channel invite" to "Приглашение в канал",
    "not included" to "не включено",
    "This message could not be decrypted on this device." to "Это сообщение не удалось расшифровать на этом устройстве.",
    "No messages in this range." to "В этом периоде нет сообщений.",
    "beginning" to "с начала",
    "now" to "по сейчас"
)

internal val ExportTr: Map<String, String> = mapOf(
    "Chat options" to "Sohbet seçenekleri",
    "Export chat" to "Sohbeti dışa aktar",
    "Save a copy of this chat as a file. Messages are decrypted on this device; nothing readable ever goes through the server." to
        "Bu sohbetin bir kopyasını dosya olarak kaydedin. İletiler bu cihazda çözülür; okunabilir hiçbir şey sunucudan geçmez.",
    "Format" to "Biçim",
    "HTML (readable page)" to "HTML (okunabilir sayfa)",
    "JSON (for programs)" to "JSON (programlar için)",
    "Date range" to "Tarih aralığı",
    "Leave both empty to export the whole chat." to "Tüm sohbeti dışa aktarmak için ikisini de boş bırakın.",
    "Include attachments" to "Ekleri dahil et",
    "Adds photos, files, voice and video messages in a ZIP archive next to the chat." to "Fotoğrafları, dosyaları, sesli ve görüntülü iletileri sohbetin yanında bir ZIP arşivine ekler.",
    "Attachments are limited to 500 MB per export. Larger totals are cut off: the remaining files are listed in the chat but not included." to
        "Ekler dışa aktarma başına 500 MB ile sınırlıdır. Fazlası kesilir: kalan dosyalar sohbette listelenir ama dahil edilmez.",
    "Cancel export" to "Dışa aktarmayı iptal et",
    "Export" to "Dışa aktar",
    "Export again" to "Yeniden dışa aktar",
    "Writing the file..." to "Dosya yazılıyor...",
    "Export finished" to "Dışa aktarma tamamlandı",
    "Export cancelled. Nothing was saved." to "Dışa aktarma iptal edildi. Hiçbir şey kaydedilmedi.",
    "The export failed. Check your connection and try again." to "Dışa aktarma başarısız oldu. Bağlantınızı kontrol edip tekrar deneyin.",
    "This device does not have the key for this chat yet, so it cannot be exported." to "Bu cihazda bu sohbetin anahtarı henüz yok, bu yüzden dışa aktarılamaz.",
    "Exported" to "Dışa aktarıldı",
    "Range" to "Aralık",
    "edited" to "düzenlendi",
    "Reply to" to "Yanıt",
    "closed" to "kapalı",
    "Voters" to "Oy verenler",
    "system" to "sistem",
    "Sticker" to "Çıkartma",
    "Channel invite" to "Kanal daveti",
    "not included" to "dahil edilmedi",
    "This message could not be decrypted on this device." to "Bu ileti bu cihazda çözülemedi.",
    "No messages in this range." to "Bu aralıkta ileti yok.",
    "beginning" to "başlangıç",
    "now" to "şimdi"
)

/** The progress and result lines with numbers in them. */
internal val ExportPatterns = listOf(
    localizedPattern(
        Regex("Reading messages: (\\d+)"),
        { "خواندن پیام‌ها: ${it.groupValues[1]}" },
        { "قراءة الرسائل: ${it.groupValues[1]}" },
        { "Чтение сообщений: ${it.groupValues[1]}" },
        { "İletiler okunuyor: ${it.groupValues[1]}" }
    ),
    localizedPattern(
        Regex("Saving attachments: (\\d+) \\((.+)\\)"),
        { "ذخیرهٔ پیوست‌ها: ${it.groupValues[1]} (${it.groupValues[2]})" },
        { "حفظ المرفقات: ${it.groupValues[1]} (${it.groupValues[2]})" },
        { "Сохранение вложений: ${it.groupValues[1]} (${it.groupValues[2]})" },
        { "Ekler kaydediliyor: ${it.groupValues[1]} (${it.groupValues[2]})" }
    ),
    localizedPattern(
        Regex("Messages: (\\d+), attachments: (\\d+)"),
        { "پیام‌ها: ${it.groupValues[1]}، پیوست‌ها: ${it.groupValues[2]}" },
        { "الرسائل: ${it.groupValues[1]}، المرفقات: ${it.groupValues[2]}" },
        { "Сообщений: ${it.groupValues[1]}, вложений: ${it.groupValues[2]}" },
        { "İletiler: ${it.groupValues[1]}, ekler: ${it.groupValues[2]}" }
    ),
    localizedPattern(
        Regex("Attachments left out \\(size limit or failed download\\): (\\d+)"),
        { "پیوست‌های کنار گذاشته‌شده (محدودیت حجم یا دانلود ناموفق): ${it.groupValues[1]}" },
        { "مرفقات مستبعدة (حد الحجم أو فشل التنزيل): ${it.groupValues[1]}" },
        { "Пропущено вложений (лимит размера или сбой загрузки): ${it.groupValues[1]}" },
        { "Dışarıda bırakılan ekler (boyut sınırı veya indirme hatası): ${it.groupValues[1]}" }
    )
)
