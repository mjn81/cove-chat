package com.cove.chat.ui.components

/*
 * Counted nouns ("1 member", "5 members") in the languages that inflect them. English source text is already singular at
 * the call site ([countOf]); these patterns give Arabic (CLDR `ar`: zero, one, two, few = 3-10, many = 11-99, other = 100+)
 * and Russian (one / few / many via [ruPlural]) their own forms. Persian and Turkish keep the noun singular after a number.
 * The member forms are the web's `members_count_*` keys.
 */

/** English "1 member" / "5 members". */
fun countOf(n: Int, singular: String, plural: String = singular + "s"): String = "$n ${if (n == 1) singular else plural}"

/** Arabic count phrase for one noun: [two] is the dual, [few] the 3-10 plural, [many] the 11-99 accusative singular, [one] and the rest [other]. */
internal fun arCount(n: Int, zero: String, one: String, two: String, few: String, many: String, other: String): String = when {
    n == 0 -> zero
    n == 1 -> one
    n == 2 -> two
    n % 100 in 3..10 -> "$n $few"
    n % 100 in 11..99 -> "$n $many"
    else -> "$n $other"
}

/** Arabic "N members". [accusative] is the form after a verb ("Add 2 members"): the dual ends in ين instead of ان. */
internal fun arMembers(n: Int, accusative: Boolean = false): String =
    arCount(n, "لا أعضاء", "$n عضو", if (accusative) "عضوين" else "عضوان", "أعضاء", "عضوًا", "أعضاء")

internal fun arStickers(n: Int): String = arCount(n, "لا ملصقات", "ملصق واحد", "ملصقان", "ملصقات", "ملصقًا", "ملصق")

private fun num(m: MatchResult, i: Int = 1) = m.groupValues[i].toIntOrNull() ?: 100

private fun ruMembers(m: MatchResult, i: Int = 1, accusative: Boolean = false): String {
    val n = m.groupValues[i]
    return "$n " + if (accusative) ruPlural(n, "участника", "участников", "участников") else ruPlural(n, "участник", "участника", "участников")
}

internal val CountPatterns: List<Pattern> = listOf(
    localizedPattern(
        Regex("(\\d+) members?"),
        { m -> "${m.groupValues[1]} عضو" }, { m -> arMembers(num(m)) }, { m -> ruMembers(m) }, { m -> "${m.groupValues[1]} üye" }
    ),
    localizedPattern(
        Regex("(Private|Public) · (\\d+) members?"),
        { m -> "${if (m.groupValues[1] == "Private") "خصوصی" else "عمومی"} · ${m.groupValues[2]} عضو" },
        { m -> "${if (m.groupValues[1] == "Private") "خاصة" else "عامة"} · ${arMembers(num(m, 2))}" },
        { m -> "${if (m.groupValues[1] == "Private") "Приватный" else "Публичный"} · ${ruMembers(m, 2)}" },
        { m -> "${if (m.groupValues[1] == "Private") "Özel" else "Herkese açık"} · ${m.groupValues[2]} üye" }
    ),
    localizedPattern(
        Regex("(\\d+) members? · (Private|Public)"),
        { m -> "${m.groupValues[1]} عضو · ${if (m.groupValues[2] == "Private") "خصوصی" else "عمومی"}" },
        { m -> "${arMembers(num(m))} · ${if (m.groupValues[2] == "Private") "خاصة" else "عامة"}" },
        { m -> "${ruMembers(m)} · ${if (m.groupValues[2] == "Private") "приватный" else "публичный"}" },
        { m -> "${m.groupValues[1]} üye · ${if (m.groupValues[2] == "Private") "Özel" else "Herkese açık"}" }
    ),
    localizedPattern(
        Regex("Add (\\d+) members?"),
        { m -> "افزودن ${m.groupValues[1]} عضو" }, { m -> "إضافة ${arMembers(num(m), accusative = true)}" },
        { m -> "Добавить ${ruMembers(m, accusative = true)}" }, { m -> "${m.groupValues[1]} üye ekle" }
    ),
    localizedPattern(
        Regex("(\\d+) stickers?"),
        { m -> "${m.groupValues[1]} استیکر" }, { m -> arStickers(num(m)) },
        { m -> "${m.groupValues[1]} " + ruPlural(m.groupValues[1], "стикер", "стикера", "стикеров") }, { m -> "${m.groupValues[1]} çıkartma" }
    ),
)
