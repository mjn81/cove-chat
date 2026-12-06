package com.cove.chat.ui.components

/*
 * Push notifications: Settings > Notifications > Background connection (UnifiedPush or a persistent connection), in
 * Persian, Arabic, Russian and Turkish. Same shape as [PinsFa]: English source text maps to the translation.
 */

internal val PushFa: Map<String, String> = mapOf(
    "Notify me when Cove is closed" to "وقتی Cove بسته است به من اعلان بده",
    "Lets messages reach you even when Cove is closed. How is chosen below." to "باعث می‌شود پیام‌ها حتی وقتی Cove بسته است به شما برسند. شیوه‌اش را در پایین انتخاب کنید.",
    "Wake-ups never contain message text, names or chat titles; your phone fetches and decrypts the message itself." to "پیام‌های بیدارباش هرگز متن پیام، نام‌ها یا عنوان گفتگوها را ندارند؛ خود گوشی شما پیام را دریافت و رمزگشایی می‌کند.",
    "Background connection" to "اتصال پس‌زمینه",
    "Automatic" to "خودکار",
    "Persistent connection" to "اتصال دائمی",
    "This server has push notifications turned off, so Cove keeps its own connection open." to "اعلان‌های فوری روی این سرور خاموش است، پس Cove اتصال خودش را باز نگه می‌دارد.",
    "Install a UnifiedPush distributor app (such as ntfy) to use push; until then Cove keeps its own connection open." to "برای استفاده از اعلان فوری یک برنامهٔ توزیع‌کنندهٔ UnifiedPush (مثل ntfy) نصب کنید؛ تا آن زمان Cove اتصال خودش را باز نگه می‌دارد.",
    "The server cannot reach your push service (its address is not allowed), so Cove keeps its own connection open." to "سرور نمی‌تواند به سرویس اعلان فوری شما برسد (نشانی آن مجاز نیست)، پس Cove اتصال خودش را باز نگه می‌دارد.",
    "Using UnifiedPush: no background connection is kept open." to "استفاده از UnifiedPush: هیچ اتصال پس‌زمینه‌ای باز نگه داشته نمی‌شود.",
    "Push distributor" to "توزیع‌کنندهٔ اعلان فوری",
    "Uses more battery, and a quiet notification stays visible." to "باتری بیشتری مصرف می‌کند و یک اعلان بی‌صدا همیشه نمایان می‌ماند.",
    "Incoming calls only ring while the persistent connection is on." to "تماس‌های ورودی فقط وقتی اتصال دائمی روشن است زنگ می‌خورند."
)

internal val PushAr: Map<String, String> = mapOf(
    "Notify me when Cove is closed" to "أشعرني عندما يكون Cove مغلقًا",
    "Lets messages reach you even when Cove is closed. How is chosen below." to "تصلك الرسائل حتى عندما يكون Cove مغلقًا. اختر الطريقة أدناه.",
    "Wake-ups never contain message text, names or chat titles; your phone fetches and decrypts the message itself." to "إشعارات التنبيه لا تحتوي أبدًا على نص الرسالة أو الأسماء أو عناوين المحادثات؛ هاتفك هو من يجلب الرسالة ويفك تشفيرها.",
    "Background connection" to "الاتصال في الخلفية",
    "Automatic" to "تلقائي",
    "Persistent connection" to "اتصال دائم",
    "This server has push notifications turned off, so Cove keeps its own connection open." to "الإشعارات الفورية متوقفة على هذا الخادم، لذا يُبقي Cove اتصاله الخاص مفتوحًا.",
    "Install a UnifiedPush distributor app (such as ntfy) to use push; until then Cove keeps its own connection open." to "ثبّت تطبيق موزّع UnifiedPush (مثل ntfy) لاستخدام الإشعارات الفورية؛ وحتى ذلك الحين يُبقي Cove اتصاله الخاص مفتوحًا.",
    "The server cannot reach your push service (its address is not allowed), so Cove keeps its own connection open." to "لا يستطيع الخادم الوصول إلى خدمة الإشعارات الفورية لديك (عنوانها غير مسموح به)، لذا يُبقي Cove اتصاله الخاص مفتوحًا.",
    "Using UnifiedPush: no background connection is kept open." to "استخدام UnifiedPush: لا يبقى أي اتصال مفتوح في الخلفية.",
    "Push distributor" to "موزّع الإشعارات الفورية",
    "Uses more battery, and a quiet notification stays visible." to "يستهلك بطارية أكثر، ويبقى إشعار صامت ظاهرًا.",
    "Incoming calls only ring while the persistent connection is on." to "لا ترنّ المكالمات الواردة إلا أثناء تشغيل الاتصال الدائم."
)

internal val PushRu: Map<String, String> = mapOf(
    "Notify me when Cove is closed" to "Уведомлять, когда Cove закрыт",
    "Lets messages reach you even when Cove is closed. How is chosen below." to "Сообщения доходят до вас, даже когда Cove закрыт. Способ выбирается ниже.",
    "Wake-ups never contain message text, names or chat titles; your phone fetches and decrypts the message itself." to "Сигналы пробуждения никогда не содержат текст сообщений, имена или названия чатов; телефон сам загружает и расшифровывает сообщение.",
    "Background connection" to "Фоновое соединение",
    "Automatic" to "Автоматически",
    "Persistent connection" to "Постоянное соединение",
    "This server has push notifications turned off, so Cove keeps its own connection open." to "На этом сервере push-уведомления отключены, поэтому Cove держит собственное соединение открытым.",
    "Install a UnifiedPush distributor app (such as ntfy) to use push; until then Cove keeps its own connection open." to "Установите приложение-дистрибьютор UnifiedPush (например, ntfy), чтобы использовать push; до тех пор Cove держит собственное соединение открытым.",
    "The server cannot reach your push service (its address is not allowed), so Cove keeps its own connection open." to "Сервер не может связаться с вашим push-сервисом (его адрес не разрешён), поэтому Cove держит собственное соединение открытым.",
    "Using UnifiedPush: no background connection is kept open." to "Используется UnifiedPush: фоновое соединение не держится открытым.",
    "Push distributor" to "Push-дистрибьютор",
    "Uses more battery, and a quiet notification stays visible." to "Расходует больше заряда, а беззвучное уведомление остаётся на экране.",
    "Incoming calls only ring while the persistent connection is on." to "Входящие звонки звонят только при включённом постоянном соединении."
)

internal val PushTr: Map<String, String> = mapOf(
    "Notify me when Cove is closed" to "Cove kapalıyken bana bildir",
    "Lets messages reach you even when Cove is closed. How is chosen below." to "Cove kapalıyken bile mesajların size ulaşmasını sağlar. Yöntemi aşağıdan seçin.",
    "Wake-ups never contain message text, names or chat titles; your phone fetches and decrypts the message itself." to "Uyandırma bildirimleri hiçbir zaman mesaj metni, isim veya sohbet başlığı içermez; mesajı telefonunuz kendisi alır ve çözer.",
    "Background connection" to "Arka plan bağlantısı",
    "Automatic" to "Otomatik",
    "Persistent connection" to "Kalıcı bağlantı",
    "This server has push notifications turned off, so Cove keeps its own connection open." to "Bu sunucuda anlık bildirimler kapalı, bu yüzden Cove kendi bağlantısını açık tutar.",
    "Install a UnifiedPush distributor app (such as ntfy) to use push; until then Cove keeps its own connection open." to "Anlık bildirim kullanmak için bir UnifiedPush dağıtıcı uygulaması (ör. ntfy) kurun; o zamana kadar Cove kendi bağlantısını açık tutar.",
    "The server cannot reach your push service (its address is not allowed), so Cove keeps its own connection open." to "Sunucu anlık bildirim servisinize ulaşamıyor (adresine izin verilmiyor), bu yüzden Cove kendi bağlantısını açık tutar.",
    "Using UnifiedPush: no background connection is kept open." to "UnifiedPush kullanılıyor: arka planda açık bağlantı tutulmaz.",
    "Push distributor" to "Anlık bildirim dağıtıcısı",
    "Uses more battery, and a quiet notification stays visible." to "Daha fazla pil harcar ve sessiz bir bildirim görünür kalır.",
    "Incoming calls only ring while the persistent connection is on." to "Gelen aramalar yalnızca kalıcı bağlantı açıkken çalar."
)
