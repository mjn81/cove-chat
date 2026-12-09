package com.cove.chat.ui.components

/*
 * Slow mode: the channel setting, the composer hint and the refusal toast, in Persian, Arabic, Russian and Turkish. Same
 * shape as [PinsFa]: English source text maps to the translation; the hint and the refusal toast carry a number and a
 * unit, so they are patterns at the bottom.
 */

internal val SlowModeFa: Map<String, String> = mapOf(
    "Slow mode" to "حالت آهسته",
    "Off" to "خاموش",
    "10 seconds" to "۱۰ ثانیه",
    "30 seconds" to "۳۰ ثانیه",
    "1 minute" to "۱ دقیقه",
    "5 minutes" to "۵ دقیقه",
    "15 minutes" to "۱۵ دقیقه",
    "1 hour" to "۱ ساعت",
    "Members can send one message per interval. Owners and admins are not limited." to "اعضا در هر بازه فقط می‌توانند یک پیام بفرستند. مالک و مدیران محدود نمی‌شوند."
)

internal val SlowModeAr: Map<String, String> = mapOf(
    "Slow mode" to "الوضع البطيء",
    "Off" to "إيقاف",
    "10 seconds" to "١٠ ثوانٍ",
    "30 seconds" to "٣٠ ثانية",
    "1 minute" to "دقيقة واحدة",
    "5 minutes" to "٥ دقائق",
    "15 minutes" to "١٥ دقيقة",
    "1 hour" to "ساعة واحدة",
    "Members can send one message per interval. Owners and admins are not limited." to "يمكن للأعضاء إرسال رسالة واحدة في كل فترة. المالك والمشرفون غير مقيّدين."
)

internal val SlowModeRu: Map<String, String> = mapOf(
    "Slow mode" to "Медленный режим",
    "Off" to "Выкл.",
    "10 seconds" to "10 секунд",
    "30 seconds" to "30 секунд",
    "1 minute" to "1 минута",
    "5 minutes" to "5 минут",
    "15 minutes" to "15 минут",
    "1 hour" to "1 час",
    "Members can send one message per interval. Owners and admins are not limited." to "Участники могут отправлять одно сообщение за интервал. Владельца и администраторов это не ограничивает."
)

internal val SlowModeTr: Map<String, String> = mapOf(
    "Slow mode" to "Yavaş mod",
    "Off" to "Kapalı",
    "10 seconds" to "10 saniye",
    "30 seconds" to "30 saniye",
    "1 minute" to "1 dakika",
    "5 minutes" to "5 dakika",
    "15 minutes" to "15 dakika",
    "1 hour" to "1 saat",
    "Members can send one message per interval. Owners and admins are not limited." to "Üyeler her aralıkta yalnızca bir mesaj gönderebilir. Sahip ve yöneticiler sınırlanmaz."
)

/** "30 seconds" in Arabic with the right number form (1, 2, 3-10, 11+). */
private fun arUnit(n: Int, unit: String): String {
    val (one, two, few, many) = when (unit) {
        "second" -> listOf("ثانية واحدة", "ثانيتان", "ثوانٍ", "ثانية")
        "minute" -> listOf("دقيقة واحدة", "دقيقتان", "دقائق", "دقيقة")
        else -> listOf("ساعة واحدة", "ساعتان", "ساعات", "ساعة")
    }
    return when {
        n == 1 -> one
        n == 2 -> two
        n in 3..10 -> "$n $few"
        else -> "$n $many"
    }
}

/** [n] and a unit ("second", "minute" or "hour") spelled out in one language. */
private fun slowUnit(lang: String, n: String, unit: String): String {
    val i = n.toIntOrNull() ?: 0
    return when (lang) {
        "fa" -> "$n " + when (unit) { "second" -> "ثانیه"; "minute" -> "دقیقه"; else -> "ساعت" }
        "ar" -> arUnit(i, unit)
        "ru" -> "$n " + when (unit) {
            "second" -> ruPlural(n, "секунда", "секунды", "секунд")
            "minute" -> ruPlural(n, "минута", "минуты", "минут")
            else -> ruPlural(n, "час", "часа", "часов")
        }
        else -> "$n " + when (unit) { "second" -> "saniye"; "minute" -> "dakika"; else -> "saat" }
    }
}

private fun unitOf(token: String): String = when (token.first()) { 's' -> "second"; 'm' -> "minute"; else -> "hour" }

/** The composer hint ("Slow mode: 30s") and the refusal toast ("Slow mode is on: wait 30 seconds before sending again"). */
internal val SlowModePatterns = listOf(
    // What owners and admins see instead of the countdown (web `slowMode.hint_exempt`).
    localizedPattern(
        Regex("Slow mode: (\\d+)([smh]) · you are exempt as an admin"),
        { "حالت آهسته: ${slowUnit("fa", it.groupValues[1], unitOf(it.groupValues[2]))} · به‌عنوان مدیر از آن معاف هستید" },
        { "الوضع البطيء: ${slowUnit("ar", it.groupValues[1], unitOf(it.groupValues[2]))} · أنت معفى منه بصفتك مشرفًا" },
        { "Медленный режим: ${slowUnit("ru", it.groupValues[1], unitOf(it.groupValues[2]))} · вы освобождены от него как администратор" },
        { "Yavaş mod: ${slowUnit("tr", it.groupValues[1], unitOf(it.groupValues[2]))} · yönetici olduğunuz için muafsınız" }
    ),
    localizedPattern(
        Regex("Slow mode: (\\d+)([smh])"),
        { "حالت آهسته: ${slowUnit("fa", it.groupValues[1], unitOf(it.groupValues[2]))}" },
        { "الوضع البطيء: ${slowUnit("ar", it.groupValues[1], unitOf(it.groupValues[2]))}" },
        { "Медленный режим: ${slowUnit("ru", it.groupValues[1], unitOf(it.groupValues[2]))}" },
        { "Yavaş mod: ${slowUnit("tr", it.groupValues[1], unitOf(it.groupValues[2]))}" }
    ),
    localizedPattern(
        Regex("Slow mode is on: wait (\\d+) (second|minute|hour)s? before sending again"),
        { "حالت آهسته روشن است: پیش از ارسال دوباره ${slowUnit("fa", it.groupValues[1], it.groupValues[2])} صبر کنید" },
        { "الوضع البطيء مفعّل: انتظر ${slowUnit("ar", it.groupValues[1], it.groupValues[2])} قبل الإرسال مرة أخرى" },
        { "Включён медленный режим: подождите ${slowUnit("ru", it.groupValues[1], it.groupValues[2])} перед следующей отправкой" },
        { "Yavaş mod açık: tekrar göndermeden önce ${slowUnit("tr", it.groupValues[1], it.groupValues[2])} bekleyin" }
    )
)
