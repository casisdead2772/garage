package by.pasat.android.feature.garage

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class GarageFormattingTest {
    @Test
    fun `money parsing supports comma dot spaces and empty optional value`() {
        assertEquals(18000L, parseMoneyToMinor("180.00").getOrThrow())
        assertEquals(18050L, parseMoneyToMinor("180,50").getOrThrow())
        assertEquals(123456L, parseMoneyToMinor("1 234,56").getOrThrow())
        assertEquals(123456L, parseMoneyToMinor("1\u00a0234,56").getOrThrow())
        assertNull(parseMoneyToMinor("  ").getOrThrow())
        assertEquals(0L, parseMoneyToMinor("0").getOrThrow())
        assertEquals(Long.MAX_VALUE, parseMoneyToMinor("92233720368547758.07").getOrThrow())
    }

    @Test
    fun `money parsing rejects fractions below minor unit negatives and overflow`() {
        assertTrue(parseMoneyToMinor("0.001").isFailure)
        assertTrue(parseMoneyToMinor("-1").isFailure)
        assertTrue(parseMoneyToMinor("1e2").isFailure)
        assertTrue(parseMoneyToMinor("1.2.3").isFailure)
        assertTrue(parseMoneyToMinor("92233720368547758.08").isFailure)
    }

    @Test
    fun `money formatting and editable input do not use floating point`() {
        assertEquals("0,01 PLN", formatMoney(1, "PLN"))
        assertEquals("1\u00a0234,56 PLN", formatMoney(123456, "PLN"))
        assertEquals("90\u00a0000\u00a0000,00 PLN", formatMoney(9_000_000_000, "PLN"))
        assertEquals("180.5", formatMoneyInput(18050))
        assertEquals("", formatMoneyInput(null))
        assertEquals("0.01", formatMoneyInput(1))
    }

    @Test
    fun `other formatters use localized units and decimal separators`() {
        assertEquals("248\u00a0500 км", formatOdometer(248500))
        assertEquals("Пробег не указан", formatOdometer(null))
        assertEquals("42,5 л", formatLiters(42.5))
        assertEquals("8,7 л/100 км", formatConsumption(8.66))
        assertEquals("12 stycznia 2024", formatGarageDate("2024-01-12"))
    }

    @Test
    fun `numeric input validation follows API bounds`() {
        assertEquals(0, parseOdometer("0"))
        assertEquals(2_000_000, parseOdometer("2000000"))
        assertNull(parseOdometer("2000001"))
        assertNull(parseOdometer("1.5"))
        assertEquals(1900, parseYear("1900"))
        assertNull(parseYear("1899"))
        assertEquals(0.001, parseLiters("0,001")!!, 0.0)
        assertEquals(2000.0, parseLiters("2000")!!, 0.0)
        assertNull(parseLiters("0"))
        assertNull(parseLiters("NaN"))
        assertNull(parseLiters("2000.01"))
        assertTrue(parseOptionalInteger("", 1, 240).isSuccess)
        assertNull(parseOptionalInteger("", 1, 240).getOrThrow())
        assertTrue(parseOptionalInteger("0", 1, 240).isFailure)
        assertNull(parseGarageDate("2024-02-30"))
    }
}
