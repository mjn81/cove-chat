package com.cove.chat.ui.components

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test

class CountsTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    private fun tr(lang: String, text: String): String {
        AppLanguage.code = lang
        return AppLanguage.translate(text)
    }

    @Test fun englishSingularAndPlural() {
        assertEquals("1 member", countOf(1, "member"))
        assertEquals("0 members", countOf(0, "member"))
        assertEquals("2 members", countOf(2, "member"))
    }

    @Test fun arabicMemberForms() {
        assertEquals("لا أعضاء", tr("ar", "0 members"))
        assertEquals("1 عضو", tr("ar", "1 member"))
        assertEquals("عضوان", tr("ar", "2 members"))
        assertEquals("3 أعضاء", tr("ar", "3 members"))
        assertEquals("10 أعضاء", tr("ar", "10 members"))
        assertEquals("11 عضوًا", tr("ar", "11 members"))
        assertEquals("99 عضوًا", tr("ar", "99 members"))
        assertEquals("100 أعضاء", tr("ar", "100 members"))
        assertEquals("إضافة عضوين", tr("ar", "Add 2 members"))
        assertEquals("عامة · 12 عضوًا", tr("ar", "Public · 12 members"))
    }

    @Test fun russianMemberForms() {
        assertEquals("1 участник", tr("ru", "1 member"))
        assertEquals("2 участника", tr("ru", "2 members"))
        assertEquals("5 участников", tr("ru", "5 members"))
        assertEquals("21 участник", tr("ru", "21 members"))
        assertEquals("12 участников", tr("ru", "12 members"))
        assertEquals("4 участника · приватный", tr("ru", "4 members · Private"))
    }

    @Test fun persianAndTurkishKeepTheNounSingular() {
        assertEquals("1 عضو", tr("fa", "1 member"))
        assertEquals("5 عضو", tr("fa", "5 members"))
        assertEquals("1 üye", tr("tr", "1 member"))
        assertEquals("5 üye · Özel", tr("tr", "5 members · Private"))
    }

    @Test fun slowModeExemptHint() {
        assertEquals("Медленный режим: 30 секунд · вы освобождены от него как администратор", tr("ru", "Slow mode: 30s · you are exempt as an admin"))
        assertEquals("الوضع البطيء: 30 ثانية · أنت معفى منه بصفتك مشرفًا", tr("ar", "Slow mode: 30s · you are exempt as an admin"))
    }
}
