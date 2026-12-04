package com.cove.chat.ui.components

/*
 * Federation UI text (English source text maps to the translation), mirroring the web client's `federation.*`
 * keys in client-web/src/i18n/locales. One map per language, merged into [Translations]; the delivery-reason
 * sentences and the parameterized delivery/search lines come from there unchanged.
 * TurkishTranslationsTest / RussianTranslationsTest fail when a key or a pattern sample is missing.
 */

/** Turkish counterpart of [FedFa] / [FedAr] / [FedRu]. */
internal val FedTr: Map<String, String> = mapOf(
    "This channel is shared with other servers. Bots cannot be added to it." to "Bu kanal başka sunucularla paylaşılıyor. Kanala bot eklenemez.",
    "On another server" to "Başka bir sunucuda",
    "The other server could not be reached." to "Diğer sunucuya ulaşılamadı.",
    "Too many messages are waiting for that server." to "O sunucu için çok fazla mesaj bekliyor.",
    "The server could not be reached for a week." to "Sunucuya bir hafta boyunca ulaşılamadı.",
    "The recipient does not accept it." to "Alıcı bunu kabul etmiyor.",
    "That server was removed." to "O sunucu kaldırıldı.",
    "That server is no longer allowed." to "O sunucuya artık izin verilmiyor.",
    "The file is too large for that server." to "Dosya o sunucu için çok büyük.",
    "The file could not be copied." to "Dosya kopyalanamadı.",
    "The recipient no longer exists." to "Alıcı artık yok.",
    "Your username cannot be used with other servers." to "Kullanıcı adınız diğer sunucularla kullanılamıyor.",
    "The other server did not accept it." to "Diğer sunucu bunu kabul etmedi."
)

internal val FedRu: Map<String, String> = mapOf(
    "This channel is shared with other servers. Bots cannot be added to it." to "Этот канал общий с другими серверами. Добавить в него ботов нельзя.",
    "On another server" to "На другом сервере",
    "The other server could not be reached." to "Не удалось связаться с тем сервером.",
    "Too many messages are waiting for that server." to "Для того сервера накопилось слишком много сообщений.",
    "The server could not be reached for a week." to "Сервер был недоступен неделю.",
    "The recipient does not accept it." to "Получатель не принимает это.",
    "That server was removed." to "Тот сервер удалён.",
    "That server is no longer allowed." to "Тот сервер больше не разрешён.",
    "The file is too large for that server." to "Файл слишком велик для того сервера.",
    "The file could not be copied." to "Не удалось скопировать файл.",
    "The recipient no longer exists." to "Получателя больше нет.",
    "Your username cannot be used with other servers." to "Ваше имя пользователя нельзя использовать с другими серверами.",
    "The other server did not accept it." to "Другой сервер это не принял."
)

internal val FedFa: Map<String, String> = mapOf(
    "This channel is shared with other servers. Bots cannot be added to it." to "این کانال با سرورهای دیگر مشترک است. نمی‌توان ربات به آن افزود.",
    "On another server" to "روی سرور دیگر",
    "The other server could not be reached." to "سرور دیگر در دسترس نبود.",
    "Too many messages are waiting for that server." to "پیام‌های زیادی در صف آن سرور است.",
    "The server could not be reached for a week." to "یک هفته دسترسی به سرور ممکن نبود.",
    "The recipient does not accept it." to "گیرنده آن را نمی‌پذیرد.",
    "That server was removed." to "آن سرور حذف شده است.",
    "That server is no longer allowed." to "آن سرور دیگر مجاز نیست.",
    "The file is too large for that server." to "فایل برای آن سرور بیش از حد بزرگ است.",
    "The file could not be copied." to "فایل کپی نشد.",
    "The recipient no longer exists." to "گیرنده دیگر وجود ندارد.",
    "Your username cannot be used with other servers." to "نام کاربری شما در ارتباط با سرورهای دیگر قابل استفاده نیست.",
    "The other server did not accept it." to "سرور دیگر آن را نپذیرفت."
)

internal val FedAr: Map<String, String> = mapOf(
    "This channel is shared with other servers. Bots cannot be added to it." to "هذه القناة مشتركة مع خوادم أخرى. لا يمكن إضافة بوتات إليها.",
    "On another server" to "على خادم آخر",
    "The other server could not be reached." to "تعذر الوصول إلى الخادم الآخر.",
    "Too many messages are waiting for that server." to "هناك رسائل كثيرة في انتظار ذلك الخادم.",
    "The server could not be reached for a week." to "تعذر الوصول إلى الخادم لمدة أسبوع.",
    "The recipient does not accept it." to "المستلم لا يقبلها.",
    "That server was removed." to "تمت إزالة ذلك الخادم.",
    "That server is no longer allowed." to "لم يعد ذلك الخادم مسموحًا به.",
    "The file is too large for that server." to "الملف أكبر مما يقبله ذلك الخادم.",
    "The file could not be copied." to "تعذر نسخ الملف.",
    "The recipient no longer exists." to "لم يعد المستلم موجودًا.",
    "Your username cannot be used with other servers." to "لا يمكن استخدام اسم المستخدم الخاص بك مع خوادم أخرى.",
    "The other server did not accept it." to "لم يقبلها الخادم الآخر."
)

/** Lines that name the other server; the domain is captured from the English source text. */
internal val FederationPatterns: List<Pattern> = listOf(
    // The badge of a channel shared with other servers, and its spoken title.
    localizedPattern(
        Regex("Shared with (\\d+) servers?"),
        { m -> "مشترک با ${m.groupValues[1]} سرور" }, { m -> "الخوادم المشاركة: ${m.groupValues[1]}" },
        { m -> "Общих серверов: ${m.groupValues[1]}" }, { m -> "${m.groupValues[1]} sunucuyla paylaşılıyor" }
    ),
    localizedPattern(
        Regex("Shared with other servers: (.+)"),
        { m -> "مشترک با سرورهای دیگر: ${m.groupValues[1]}" }, { m -> "مشتركة مع خوادم أخرى: ${m.groupValues[1]}" },
        { m -> "Общий с другими серверами: ${m.groupValues[1]}" }, { m -> "Diğer sunucularla paylaşılıyor: ${m.groupValues[1]}" }
    ),
    // The `@domain` chip next to a remote person's name.
    localizedPattern(
        Regex("On another server: (.+)"),
        { m -> "روی سرور دیگر: ${m.groupValues[1]}" }, { m -> "على خادم آخر: ${m.groupValues[1]}" },
        { m -> "На другом сервере: ${m.groupValues[1]}" }, { m -> "Başka bir sunucuda: ${m.groupValues[1]}" }
    ),
    // Subtitle of the `name@server` row in the search dialog.
    localizedPattern(
        Regex("Look this person up on (.+)"),
        { m -> "جست‌وجوی این کاربر روی ${m.groupValues[1]}" }, { m -> "ابحث عن هذا الشخص على ${m.groupValues[1]}" },
        { m -> "Найти этого пользователя на ${m.groupValues[1]}" }, { m -> "Bu kişiyi ${m.groupValues[1]} üzerinde ara" }
    ),
    localizedPattern(
        Regex("Delivered to (.+)"),
        { m -> "به ${m.groupValues[1]} تحویل شد" }, { m -> "تم التسليم إلى ${m.groupValues[1]}" },
        { m -> "Доставлено на ${m.groupValues[1]}" }, { m -> "${m.groupValues[1]} sunucusuna iletildi" }
    ),
    localizedPattern(
        Regex("Waiting to be delivered to (.+)"),
        { m -> "در انتظار تحویل به ${m.groupValues[1]}" }, { m -> "في انتظار التسليم إلى ${m.groupValues[1]}" },
        { m -> "Ожидает доставки на ${m.groupValues[1]}" }, { m -> "${m.groupValues[1]} sunucusuna iletilmeyi bekliyor" }
    ),
    localizedPattern(
        Regex("Not delivered to (.+)\\."),
        { m -> "به ${m.groupValues[1]} تحویل نشد." }, { m -> "لم يتم التسليم إلى ${m.groupValues[1]}." },
        { m -> "Не доставлено на ${m.groupValues[1]}." }, { m -> "${m.groupValues[1]} sunucusuna iletilemedi." }
    )
)
