package by.pasat.android.feature.garage

import pl.garage.android.BuildConfig
import java.math.BigDecimal
import java.text.DecimalFormat
import java.text.DecimalFormatSymbols
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale

private val regionalLocale = Locale(BuildConfig.LOCALE_LANGUAGE, BuildConfig.LOCALE_COUNTRY)
private val decimalSymbols = DecimalFormatSymbols(regionalLocale).apply {
    groupingSeparator = '\u00a0'
    decimalSeparator = ','
}

internal fun parseMoneyToMinor(value: String): Result<Long?> = runCatching {
    val normalized = value
        .trim()
        .replace(" ", "")
        .replace("\u00a0", "")
        .replace("\u202f", "")
        .replace(',', '.')
    if (normalized.isEmpty()) return@runCatching null
    require(Regex("\\d+(?:\\.\\d{1,2})?").matches(normalized))
    BigDecimal(normalized).movePointRight(2).longValueExact()
}

internal fun formatMoneyInput(minor: Long?): String =
    minor?.let { BigDecimal.valueOf(it, 2).stripTrailingZeros().toPlainString() }.orEmpty()

internal fun formatMoney(minor: Long, currency: String): String =
    "${decimalFormat("#,##0.00").format(BigDecimal.valueOf(minor, 2))} $currency"

internal fun formatOdometer(value: Int?): String =
    value?.let { "${decimalFormat("#,##0").format(it)} км" } ?: "Пробег не указан"

internal fun formatLiters(value: Double): String =
    "${decimalFormat("#,##0.###").format(value)} л"

internal fun formatConsumption(value: Double): String =
    "${decimalFormat("#,##0.0").format(value)} л/100 км"

internal fun formatGarageDate(value: String): String =
    LocalDate.parse(value).format(
        DateTimeFormatter.ofLocalizedDate(FormatStyle.LONG).withLocale(regionalLocale),
    )

internal fun parseGarageDate(value: String): LocalDate? =
    runCatching { LocalDate.parse(value.trim()) }.getOrNull()

internal fun parseOdometer(value: String): Int? = parseInteger(value, 0, 2_000_000)

internal fun parseYear(value: String): Int? = parseInteger(value, 1900, 2200)

internal fun parseOptionalInteger(value: String, min: Int, max: Int): Result<Int?> = runCatching {
    if (value.isBlank()) return@runCatching null
    requireNotNull(parseInteger(value, min, max))
}

internal fun parseLiters(value: String): Double? {
    val decimal = runCatching {
        BigDecimal(value.trim().replace(',', '.'))
    }.getOrNull() ?: return null
    if (decimal <= BigDecimal.ZERO || decimal > BigDecimal(2000)) return null
    return decimal.toDouble().takeIf { it.isFinite() && it > 0.0 && it <= 2000.0 }
}

private fun parseInteger(value: String, min: Int, max: Int): Int? =
    value.trim().toIntOrNull()?.takeIf { it in min..max }

private fun decimalFormat(pattern: String): DecimalFormat =
    DecimalFormat(pattern, decimalSymbols).apply { isGroupingUsed = true }
