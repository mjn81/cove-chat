package com.cove.chat.ui.components

/*
 * Reporting: the Report entry of the message menu, Report user on a profile, the report dialog and its toasts, in
 * Persian, Arabic, Russian and Turkish. Same shape as [ScheduledFa]: English source text maps to the translation.
 */

internal val ReportsFa: Map<String, String> = mapOf(
    "Report" to "گزارش",
    "Report user" to "گزارش کاربر",
    "Report message" to "گزارش پیام",
    "Why are you reporting this?" to "چرا این را گزارش می‌کنید؟",
    "Spam" to "هرزنامه",
    "Harassment" to "آزار و اذیت",
    "Illegal content" to "محتوای غیرقانونی",
    "Other" to "سایر",
    "Add a note (optional)" to "یادداشت اضافه کنید (اختیاری)",
    "Include the message text and the messages around it" to "متن پیام و پیام‌های اطراف آن را هم بفرست",
    "The server cannot read end-to-end encrypted messages. If checked, the decrypted text of this message and up to 3 messages before and after it is sent to this server's moderators. It is stored only with the report and deleted when the report is closed." to "سرور نمی‌تواند پیام‌های رمزگذاری‌شدهٔ سرتاسری را بخواند. اگر این گزینه فعال باشد، متن رمزگشایی‌شدهٔ این پیام و حداکثر ۳ پیام قبل و بعد از آن برای مدیران این سرور فرستاده می‌شود. این متن فقط همراه گزارش ذخیره می‌شود و با بسته‌شدن گزارش حذف می‌شود.",
    "Reports stay on this server; the other server will not see them." to "گزارش‌ها در همین سرور می‌مانند؛ سرور دیگر آن‌ها را نمی‌بیند.",
    "Send report" to "ارسال گزارش",
    "Report sent" to "گزارش ارسال شد",
    "You already reported this." to "شما قبلاً این را گزارش کرده‌اید.",
    "You are sending too many reports. Try again later." to "گزارش‌های زیادی می‌فرستید. بعداً دوباره تلاش کنید.",
    "Couldn't send the report." to "ارسال گزارش انجام نشد."
)

internal val ReportsAr: Map<String, String> = mapOf(
    "Report" to "إبلاغ",
    "Report user" to "الإبلاغ عن المستخدم",
    "Report message" to "الإبلاغ عن الرسالة",
    "Why are you reporting this?" to "لماذا تبلّغ عن هذا؟",
    "Spam" to "رسائل مزعجة",
    "Harassment" to "تحرّش",
    "Illegal content" to "محتوى غير قانوني",
    "Other" to "أخرى",
    "Add a note (optional)" to "أضف ملاحظة (اختياري)",
    "Include the message text and the messages around it" to "تضمين نص الرسالة والرسائل المحيطة بها",
    "The server cannot read end-to-end encrypted messages. If checked, the decrypted text of this message and up to 3 messages before and after it is sent to this server's moderators. It is stored only with the report and deleted when the report is closed." to "لا يستطيع الخادم قراءة الرسائل المشفّرة من طرف إلى طرف. عند التفعيل، يُرسَل النص المفكوك لهذه الرسالة وحتى 3 رسائل قبلها وبعدها إلى مشرفي هذا الخادم. يُحفظ مع البلاغ فقط ويُحذف عند إغلاقه.",
    "Reports stay on this server; the other server will not see them." to "تبقى البلاغات على هذا الخادم؛ ولن يراها الخادم الآخر.",
    "Send report" to "إرسال البلاغ",
    "Report sent" to "تم إرسال البلاغ",
    "You already reported this." to "لقد أبلغت عن هذا من قبل.",
    "You are sending too many reports. Try again later." to "أنت ترسل بلاغات كثيرة. حاول مرة أخرى لاحقاً.",
    "Couldn't send the report." to "تعذّر إرسال البلاغ."
)

internal val ReportsRu: Map<String, String> = mapOf(
    "Report" to "Пожаловаться",
    "Report user" to "Пожаловаться на пользователя",
    "Report message" to "Пожаловаться на сообщение",
    "Why are you reporting this?" to "Почему вы жалуетесь?",
    "Spam" to "Спам",
    "Harassment" to "Травля и оскорбления",
    "Illegal content" to "Незаконный контент",
    "Other" to "Другое",
    "Add a note (optional)" to "Добавьте комментарий (необязательно)",
    "Include the message text and the messages around it" to "Приложить текст сообщения и сообщений рядом с ним",
    "The server cannot read end-to-end encrypted messages. If checked, the decrypted text of this message and up to 3 messages before and after it is sent to this server's moderators. It is stored only with the report and deleted when the report is closed." to "Сервер не может прочитать сообщения со сквозным шифрованием. Если отметить, расшифрованный текст этого сообщения и до 3 сообщений до и после него будут отправлены модераторам этого сервера. Он хранится только вместе с жалобой и удаляется при её закрытии.",
    "Reports stay on this server; the other server will not see them." to "Жалобы остаются на этом сервере; другой сервер их не увидит.",
    "Send report" to "Отправить жалобу",
    "Report sent" to "Жалоба отправлена",
    "You already reported this." to "Вы уже пожаловались на это.",
    "You are sending too many reports. Try again later." to "Вы отправляете слишком много жалоб. Попробуйте позже.",
    "Couldn't send the report." to "Не удалось отправить жалобу."
)

internal val ReportsTr: Map<String, String> = mapOf(
    "Report" to "Bildir",
    "Report user" to "Kullanıcıyı bildir",
    "Report message" to "Mesajı bildir",
    "Why are you reporting this?" to "Bunu neden bildiriyorsunuz?",
    "Spam" to "İstenmeyen mesaj",
    "Harassment" to "Taciz",
    "Illegal content" to "Yasa dışı içerik",
    "Other" to "Diğer",
    "Add a note (optional)" to "Not ekleyin (isteğe bağlı)",
    "Include the message text and the messages around it" to "Mesajın metnini ve çevresindeki mesajları ekle",
    "The server cannot read end-to-end encrypted messages. If checked, the decrypted text of this message and up to 3 messages before and after it is sent to this server's moderators. It is stored only with the report and deleted when the report is closed." to "Sunucu uçtan uca şifreli mesajları okuyamaz. İşaretlenirse, bu mesajın çözülmüş metni ile öncesindeki ve sonrasındaki en fazla 3 mesaj bu sunucunun moderatörlerine gönderilir. Yalnızca bildirimle birlikte saklanır ve bildirim kapatıldığında silinir.",
    "Reports stay on this server; the other server will not see them." to "Bildirimler bu sunucuda kalır; diğer sunucu bunları görmez.",
    "Send report" to "Bildirimi gönder",
    "Report sent" to "Bildirim gönderildi",
    "You already reported this." to "Bunu zaten bildirdiniz.",
    "You are sending too many reports. Try again later." to "Çok fazla bildirim gönderiyorsunuz. Daha sonra tekrar deneyin.",
    "Couldn't send the report." to "Bildirim gönderilemedi."
)
