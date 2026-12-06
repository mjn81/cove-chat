package com.cove.chat.ui.components

/*
 * Strings of the retention setting, the channel Files tab, the call statistics overlay and the privacy notice.
 * One map per language, merged into [Translations]. Turkish uses the formal "siz" and sentence case.
 */

internal val Phase0Fa: Map<String, String> = mapOf(
    "Message retention" to "مدت نگهداری پیام‌ها", "Server default" to "پیش‌فرض سرور", "Keep forever" to "نگهداری برای همیشه",
    "30 days" to "۳۰ روز", "90 days" to "۹۰ روز", "180 days" to "۱۸۰ روز", "365 days" to "۳۶۵ روز",
    "Messages and their files are deleted after this time. If the server also sets a limit, the shorter of the two applies, so a channel can never keep messages longer than the server allows." to
        "پیام‌ها و فایل‌هایشان پس از این مدت حذف می‌شوند. اگر سرور هم محدودیتی تعیین کرده باشد، مدت کوتاه‌تر اعمال می‌شود؛ پس یک کانال هرگز نمی‌تواند پیام‌ها را بیشتر از حد مجاز سرور نگه دارد.",
    "Shared media and files" to "رسانه‌ها و فایل‌های مشترک", "Files" to "فایل‌ها", "Media" to "رسانه", "Documents" to "اسناد", "Search by name" to "جستجو بر اساس نام",
    "No files here yet." to "هنوز فایلی وجود ندارد.", "Couldn't load the files." to "بارگذاری فایل‌ها ممکن نشد.",
    "Unnamed file" to "فایل بدون نام", "Load more" to "بارگذاری بیشتر",
    "Call statistics" to "آمار تماس",
    "Encryption" to "رمزگذاری",
    "Key epoch" to "دوره کلید",
    "Key changes" to "تعداد تغییر کلید",
    "Packets sent" to "بسته‌های ارسالی",
    "Packets received" to "بسته‌های دریافتی",
    "Packets lost" to "بسته‌های ازدست‌رفته",
    "Resend requests" to "درخواست‌های ارسال مجدد",
    "Recovered by resend" to "بازیابی‌شده با ارسال مجدد",
    "Upload" to "ارسال",
    "Download" to "دریافت",
    "Round trip" to "زمان رفت‌وبرگشت",
    "Waiting for data…" to "در انتظار داده…",
    "I have read and accept the privacy notice" to "اطلاعیه حریم خصوصی را خوانده‌ام و می‌پذیرم",
    "Read the privacy notice" to "خواندن اطلاعیه حریم خصوصی",
    "Privacy notice" to "اطلاعیه حریم خصوصی",
    "Version" to "نسخه",
    "Please accept the privacy notice to create an account." to "برای ساخت حساب، لطفاً اطلاعیه حریم خصوصی را بپذیرید.",
)

internal val Phase0Ar: Map<String, String> = mapOf(
    "Message retention" to "مدة الاحتفاظ بالرسائل", "Server default" to "الإعداد الافتراضي للخادم", "Keep forever" to "الاحتفاظ إلى الأبد",
    "30 days" to "30 يوماً", "90 days" to "90 يوماً", "180 days" to "180 يوماً", "365 days" to "365 يوماً",
    "Messages and their files are deleted after this time. If the server also sets a limit, the shorter of the two applies, so a channel can never keep messages longer than the server allows." to
        "تُحذف الرسائل وملفاتها بعد هذه المدة. إذا حدّد الخادم حداً أيضاً فتُطبَّق المدة الأقصر من الاثنتين، ولذلك لا تستطيع القناة الاحتفاظ بالرسائل لمدة أطول مما يسمح به الخادم.",
    "Shared media and files" to "الوسائط والملفات المشتركة", "Files" to "الملفات", "Media" to "الوسائط", "Documents" to "المستندات", "Search by name" to "البحث بالاسم",
    "No files here yet." to "لا توجد ملفات بعد.", "Couldn't load the files." to "تعذّر تحميل الملفات.",
    "Unnamed file" to "ملف بلا اسم", "Load more" to "تحميل المزيد",
    "Call statistics" to "إحصاءات المكالمة",
    "Encryption" to "التشفير",
    "Key epoch" to "حقبة المفتاح",
    "Key changes" to "تغييرات المفتاح",
    "Packets sent" to "الحزم المرسلة",
    "Packets received" to "الحزم المستلمة",
    "Packets lost" to "الحزم المفقودة",
    "Resend requests" to "طلبات إعادة الإرسال",
    "Recovered by resend" to "المستردة بإعادة الإرسال",
    "Upload" to "الرفع",
    "Download" to "التنزيل",
    "Round trip" to "زمن الذهاب والإياب",
    "Waiting for data…" to "في انتظار البيانات…",
    "I have read and accept the privacy notice" to "قرأت إشعار الخصوصية وأوافق عليه",
    "Read the privacy notice" to "قراءة إشعار الخصوصية",
    "Privacy notice" to "إشعار الخصوصية",
    "Version" to "الإصدار",
    "Please accept the privacy notice to create an account." to "يرجى قبول إشعار الخصوصية لإنشاء حساب.",
)

internal val Phase0Ru: Map<String, String> = mapOf(
    "Message retention" to "Срок хранения сообщений", "Server default" to "По умолчанию сервера", "Keep forever" to "Хранить бессрочно",
    "30 days" to "30 дн.", "90 days" to "90 дн.", "180 days" to "180 дн.", "365 days" to "365 дн.",
    "Messages and their files are deleted after this time. If the server also sets a limit, the shorter of the two applies, so a channel can never keep messages longer than the server allows." to
        "Сообщения и их файлы удаляются по истечении этого срока. Если срок задан и на сервере, действует меньший из двух, поэтому канал не может хранить сообщения дольше, чем разрешает сервер.",
    "Shared media and files" to "Общие медиа и файлы", "Files" to "Файлы", "Media" to "Медиа", "Documents" to "Документы", "Search by name" to "Поиск по названию",
    "No files here yet." to "Файлов пока нет.", "Couldn't load the files." to "Не удалось загрузить файлы.",
    "Unnamed file" to "Файл без названия", "Load more" to "Показать ещё",
    "Call statistics" to "Статистика звонка",
    "Encryption" to "Шифрование",
    "Key epoch" to "Эпоха ключа",
    "Key changes" to "Смен ключа",
    "Packets sent" to "Отправлено пакетов",
    "Packets received" to "Получено пакетов",
    "Packets lost" to "Потеряно пакетов",
    "Resend requests" to "Запросов повтора",
    "Recovered by resend" to "Восстановлено повтором",
    "Upload" to "Исходящий",
    "Download" to "Входящий",
    "Round trip" to "Задержка туда-обратно",
    "Waiting for data…" to "Ожидание данных…",
    "I have read and accept the privacy notice" to "Я прочитал(а) уведомление о конфиденциальности и принимаю его",
    "Read the privacy notice" to "Прочитать уведомление о конфиденциальности",
    "Privacy notice" to "Уведомление о конфиденциальности",
    "Version" to "Версия",
    "Please accept the privacy notice to create an account." to "Чтобы создать учётную запись, примите уведомление о конфиденциальности.",
)

internal val Phase0Tr: Map<String, String> = mapOf(
    "Message retention" to "İleti saklama süresi", "Server default" to "Sunucu varsayılanı", "Keep forever" to "Süresiz sakla",
    "30 days" to "30 gün", "90 days" to "90 gün", "180 days" to "180 gün", "365 days" to "365 gün",
    "Messages and their files are deleted after this time. If the server also sets a limit, the shorter of the two applies, so a channel can never keep messages longer than the server allows." to
        "İletiler ve dosyaları bu süre sonunda silinir. Sunucu da bir sınır belirlediyse ikisinden kısa olanı geçerli olur; yani bir kanal iletileri sunucunun izin verdiğinden uzun süre saklayamaz.",
    "Shared media and files" to "Paylaşılan medya ve dosyalar", "Files" to "Dosyalar", "Media" to "Medya", "Documents" to "Belgeler", "Search by name" to "Ada göre ara",
    "No files here yet." to "Henüz dosya yok.", "Couldn't load the files." to "Dosyalar yüklenemedi.",
    "Unnamed file" to "Adsız dosya", "Load more" to "Daha fazla yükle",
    "Call statistics" to "Çağrı istatistikleri",
    "Encryption" to "Şifreleme",
    "Key epoch" to "Anahtar dönemi",
    "Key changes" to "Anahtar değişimi",
    "Packets sent" to "Gönderilen paket",
    "Packets received" to "Alınan paket",
    "Packets lost" to "Kayıp paket",
    "Resend requests" to "Yeniden gönderim isteği",
    "Recovered by resend" to "Yeniden gönderimle kurtarılan",
    "Upload" to "Yükleme",
    "Download" to "İndirme",
    "Round trip" to "Gidiş-dönüş süresi",
    "Waiting for data…" to "Veri bekleniyor…",
    "I have read and accept the privacy notice" to "Gizlilik bildirimini okudum ve kabul ediyorum",
    "Read the privacy notice" to "Gizlilik bildirimini okuyun",
    "Privacy notice" to "Gizlilik bildirimi",
    "Version" to "Sürüm",
    "Please accept the privacy notice to create an account." to "Hesap oluşturmak için lütfen gizlilik bildirimini kabul edin.",
)

/** Strings that carry a number. */
internal val Phase0Patterns: List<Pattern> = listOf(
    localizedPattern(
        Regex("Messages are deleted after (\\d+) days"),
        { m -> "پیام‌ها پس از ${m.groupValues[1]} روز حذف می‌شوند" },
        { m -> "تُحذف الرسائل بعد ${m.groupValues[1]} يوماً" },
        { m -> "Сообщения удаляются через ${m.groupValues[1]} дн." },
        { m -> "İletiler ${m.groupValues[1]} gün sonra silinir" },
    ),
    localizedPattern(
        Regex("(\\d+\\.\\d) KB/s"),
        { m -> "${m.groupValues[1]} کیلوبایت بر ثانیه" },
        { m -> "${m.groupValues[1]} ك.ب/ث" },
        { m -> "${m.groupValues[1]} КБ/с" },
        { m -> "${m.groupValues[1]} KB/sn" },
    ),
    localizedPattern(
        Regex("(\\d+) ms"),
        { m -> "${m.groupValues[1]} میلی‌ثانیه" },
        { m -> "${m.groupValues[1]} م.ث" },
        { m -> "${m.groupValues[1]} мс" },
        { m -> "${m.groupValues[1]} milisaniye" },
    ),
)
