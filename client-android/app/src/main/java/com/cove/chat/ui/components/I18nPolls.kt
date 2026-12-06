package com.cove.chat.ui.components

/*
 * Polls: the Poll attachment, the Create poll form, the poll message (vote counts, labels, menu), the close prompt and
 * the refusal messages, in Persian, Arabic, Russian and Turkish. Same shape as [PinsFa]: English source text maps to the
 * translation; the sentences with numbers are patterns at the bottom with proper plural forms (ru: one/few/many,
 * ar: zero/one/two/few/many/other, fa and tr have one/other, which read the same here).
 */

private const val POLL_EMOJI = "📊"

internal val PollsFa: Map<String, String> = mapOf(
    "Poll" to "نظرسنجی",
    "This poll can't be shown." to "این نظرسنجی قابل نمایش نیست.",
    "Create poll" to "ایجاد نظرسنجی",
    "Question" to "پرسش",
    "Ask a question" to "یک پرسش بپرسید",
    "Options" to "گزینه‌ها",
    "Add option" to "افزودن گزینه",
    "Remove option" to "حذف گزینه",
    "Allow multiple answers" to "اجازهٔ چند پاسخ",
    "Anonymous voting" to "رأی‌گیری ناشناس",
    "Nobody can see who voted for what." to "هیچ‌کس نمی‌بیند چه کسی به چه گزینه‌ای رأی داده است.",
    "Close at" to "زمان بسته شدن",
    "Not set" to "تنظیم نشده",
    "Pick a date" to "یک تاریخ انتخاب کنید",
    "Pick a time" to "یک ساعت انتخاب کنید",
    "Add a question." to "یک پرسش بنویسید.",
    "Add at least 2 different options." to "حداقل ۲ گزینهٔ متفاوت اضافه کنید.",
    "Pick a closing time in the future." to "زمان بسته شدن باید در آینده باشد.",
    "Pick a closing time within the next year." to "زمان بسته شدن باید ظرف یک سال آینده باشد.",
    "Anonymous poll" to "نظرسنجی ناشناس",
    "Poll closed" to "نظرسنجی بسته شد",
    "Closes" to "پایان",
    "View votes" to "مشاهدهٔ رأی‌ها",
    "Retract vote" to "پس گرفتن رأی",
    "Close poll" to "بستن نظرسنجی",
    "Close poll?" to "نظرسنجی بسته شود؟",
    "Nobody will be able to vote after this. This can't be undone." to "پس از این هیچ‌کس نمی‌تواند رأی بدهد. این کار قابل بازگشت نیست.",
    "Poll options" to "گزینه‌های نظرسنجی",
    "Poll votes" to "رأی‌های نظرسنجی",
    "No votes yet" to "هنوز رأیی ثبت نشده",
    "This poll is closed." to "این نظرسنجی بسته شده است.",
    "That poll isn't valid." to "این نظرسنجی معتبر نیست.",
    "That poll no longer exists." to "این نظرسنجی دیگر وجود ندارد.",
    "You can't do that on this poll." to "نمی‌توانید این کار را روی این نظرسنجی انجام دهید.",
    "Polls aren't available in shared chats." to "نظرسنجی در گفتگوهای مشترک با سرور دیگر در دسترس نیست.",
    "$POLL_EMOJI Poll" to "$POLL_EMOJI نظرسنجی"
)

internal val PollsAr: Map<String, String> = mapOf(
    "Poll" to "استطلاع",
    "This poll can't be shown." to "لا يمكن عرض هذا الاستطلاع.",
    "Create poll" to "إنشاء استطلاع",
    "Question" to "السؤال",
    "Ask a question" to "اطرح سؤالًا",
    "Options" to "الخيارات",
    "Add option" to "إضافة خيار",
    "Remove option" to "إزالة الخيار",
    "Allow multiple answers" to "السماح بإجابات متعددة",
    "Anonymous voting" to "تصويت مجهول",
    "Nobody can see who voted for what." to "لا يمكن لأحد معرفة من صوّت لأي خيار.",
    "Close at" to "وقت الإغلاق",
    "Not set" to "غير محدد",
    "Pick a date" to "اختر تاريخًا",
    "Pick a time" to "اختر وقتًا",
    "Add a question." to "أضف سؤالًا.",
    "Add at least 2 different options." to "أضف خيارين مختلفين على الأقل.",
    "Pick a closing time in the future." to "اختر وقت إغلاق في المستقبل.",
    "Pick a closing time within the next year." to "اختر وقت إغلاق خلال السنة القادمة.",
    "Anonymous poll" to "استطلاع مجهول",
    "Poll closed" to "أُغلق الاستطلاع",
    "Closes" to "ينتهي",
    "View votes" to "عرض الأصوات",
    "Retract vote" to "سحب الصوت",
    "Close poll" to "إغلاق الاستطلاع",
    "Close poll?" to "إغلاق الاستطلاع؟",
    "Nobody will be able to vote after this. This can't be undone." to "لن يتمكن أحد من التصويت بعد ذلك. لا يمكن التراجع عن هذا.",
    "Poll options" to "خيارات الاستطلاع",
    "Poll votes" to "أصوات الاستطلاع",
    "No votes yet" to "لا أصوات بعد",
    "This poll is closed." to "هذا الاستطلاع مغلق.",
    "That poll isn't valid." to "هذا الاستطلاع غير صالح.",
    "That poll no longer exists." to "هذا الاستطلاع لم يعد موجودًا.",
    "You can't do that on this poll." to "لا يمكنك فعل ذلك في هذا الاستطلاع.",
    "Polls aren't available in shared chats." to "الاستطلاعات غير متاحة في المحادثات المشتركة.",
    "$POLL_EMOJI Poll" to "$POLL_EMOJI استطلاع"
)

internal val PollsRu: Map<String, String> = mapOf(
    "Poll" to "Опрос",
    "This poll can't be shown." to "Не удалось показать этот опрос.",
    "Create poll" to "Создать опрос",
    "Question" to "Вопрос",
    "Ask a question" to "Задайте вопрос",
    "Options" to "Варианты",
    "Add option" to "Добавить вариант",
    "Remove option" to "Удалить вариант",
    "Allow multiple answers" to "Разрешить несколько ответов",
    "Anonymous voting" to "Анонимное голосование",
    "Nobody can see who voted for what." to "Никто не увидит, кто за что голосовал.",
    "Close at" to "Закрыть в",
    "Not set" to "Не задано",
    "Pick a date" to "Выберите дату",
    "Pick a time" to "Выберите время",
    "Add a question." to "Введите вопрос.",
    "Add at least 2 different options." to "Добавьте не менее 2 разных вариантов.",
    "Pick a closing time in the future." to "Выберите время закрытия в будущем.",
    "Pick a closing time within the next year." to "Выберите время закрытия в течение ближайшего года.",
    "Anonymous poll" to "Анонимный опрос",
    "Poll closed" to "Опрос закрыт",
    "Closes" to "Закрывается",
    "View votes" to "Посмотреть голоса",
    "Retract vote" to "Отозвать голос",
    "Close poll" to "Закрыть опрос",
    "Close poll?" to "Закрыть опрос?",
    "Nobody will be able to vote after this. This can't be undone." to "После этого никто не сможет голосовать. Это нельзя отменить.",
    "Poll options" to "Параметры опроса",
    "Poll votes" to "Голоса в опросе",
    "No votes yet" to "Голосов пока нет",
    "This poll is closed." to "Этот опрос закрыт.",
    "That poll isn't valid." to "Этот опрос недействителен.",
    "That poll no longer exists." to "Этого опроса больше нет.",
    "You can't do that on this poll." to "Вы не можете сделать это в этом опросе.",
    "Polls aren't available in shared chats." to "Опросы недоступны в общих чатах.",
    "$POLL_EMOJI Poll" to "$POLL_EMOJI Опрос"
)

internal val PollsTr: Map<String, String> = mapOf(
    "Poll" to "Anket",
    "This poll can't be shown." to "Bu anket gösterilemiyor.",
    "Create poll" to "Anket oluştur",
    "Question" to "Soru",
    "Ask a question" to "Bir soru sorun",
    "Options" to "Seçenekler",
    "Add option" to "Seçenek ekle",
    "Remove option" to "Seçeneği kaldır",
    "Allow multiple answers" to "Birden fazla yanıta izin ver",
    "Anonymous voting" to "Anonim oylama",
    "Nobody can see who voted for what." to "Kimin neye oy verdiğini kimse göremez.",
    "Close at" to "Kapanış zamanı",
    "Not set" to "Ayarlanmadı",
    "Pick a date" to "Bir tarih seçin",
    "Pick a time" to "Bir saat seçin",
    "Add a question." to "Bir soru ekleyin.",
    "Add at least 2 different options." to "En az 2 farklı seçenek ekleyin.",
    "Pick a closing time in the future." to "Gelecekte bir kapanış zamanı seçin.",
    "Pick a closing time within the next year." to "Önümüzdeki bir yıl içinde bir kapanış zamanı seçin.",
    "Anonymous poll" to "Anonim anket",
    "Poll closed" to "Anket kapandı",
    "Closes" to "Kapanış",
    "View votes" to "Oyları görüntüle",
    "Retract vote" to "Oyu geri çek",
    "Close poll" to "Anketi kapat",
    "Close poll?" to "Anket kapatılsın mı?",
    "Nobody will be able to vote after this. This can't be undone." to "Bundan sonra kimse oy veremez. Bu geri alınamaz.",
    "Poll options" to "Anket seçenekleri",
    "Poll votes" to "Anket oyları",
    "No votes yet" to "Henüz oy yok",
    "This poll is closed." to "Bu anket kapalı.",
    "That poll isn't valid." to "Bu anket geçerli değil.",
    "That poll no longer exists." to "Bu anket artık yok.",
    "You can't do that on this poll." to "Bu ankette bunu yapamazsınız.",
    "Polls aren't available in shared chats." to "Anketler paylaşılan sohbetlerde kullanılamaz.",
    "$POLL_EMOJI Poll" to "$POLL_EMOJI Anket"
)

/** Arabic (CLDR `ar`) "N votes": zero, one, two, few = 3-10, many = 11-99, other = 100+. */
internal fun arVotes(n: Int): String = when {
    n == 0 -> "لا أصوات"
    n == 1 -> "صوت واحد"
    n == 2 -> "صوتان"
    n % 100 in 3..10 -> "$n أصوات"
    n % 100 in 11..99 -> "$n صوتًا"
    else -> "$n صوت"
}

/** Arabic (CLDR `ar`) "N voters". */
internal fun arVoters(n: Int): String = when {
    n == 0 -> "لا مصوّتين"
    n == 1 -> "مصوّت واحد"
    n == 2 -> "مصوّتان"
    n % 100 in 3..10 -> "$n مصوّتين"
    n % 100 in 11..99 -> "$n مصوّتًا"
    else -> "$n مصوّت"
}

/** "3 votes", "1 voter", "Option 2", "📊 Poll: question". */
internal val PollsPatterns: List<Pattern> = listOf(
    localizedPattern(
        Regex("(\\d+) votes?"),
        { m -> "${m.groupValues[1]} رأی" },
        { m -> arVotes(m.groupValues[1].toIntOrNull() ?: 100) },
        { m -> ruPlural(m.groupValues[1], "${m.groupValues[1]} голос", "${m.groupValues[1]} голоса", "${m.groupValues[1]} голосов") },
        { m -> "${m.groupValues[1]} oy" }
    ),
    localizedPattern(
        Regex("(\\d+) voters?"),
        { m -> "${m.groupValues[1]} نفر رأی دادند" },
        { m -> arVoters(m.groupValues[1].toIntOrNull() ?: 100) },
        { m -> ruPlural(m.groupValues[1], "Проголосовал ${m.groupValues[1]} человек", "Проголосовали ${m.groupValues[1]} человека", "Проголосовали ${m.groupValues[1]} человек") },
        { m -> "${m.groupValues[1]} kişi oy verdi" }
    ),
    localizedPattern(
        Regex("Option (\\d+)"),
        { m -> "گزینه ${m.groupValues[1]}" },
        { m -> "الخيار ${m.groupValues[1]}" },
        { m -> "Вариант ${m.groupValues[1]}" },
        { m -> "Seçenek ${m.groupValues[1]}" }
    ),
    localizedPattern(
        Regex("$POLL_EMOJI Poll: (.+)", RegexOption.DOT_MATCHES_ALL),
        { m -> "$POLL_EMOJI نظرسنجی: ${m.groupValues[1]}" },
        { m -> "$POLL_EMOJI استطلاع: ${m.groupValues[1]}" },
        { m -> "$POLL_EMOJI Опрос: ${m.groupValues[1]}" },
        { m -> "$POLL_EMOJI Anket: ${m.groupValues[1]}" }
    )
)
