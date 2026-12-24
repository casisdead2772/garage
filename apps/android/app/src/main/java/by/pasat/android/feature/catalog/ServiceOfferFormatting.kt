package by.pasat.android.feature.catalog

import pl.garage.android.BuildConfig
import java.math.BigDecimal
import java.text.DecimalFormat
import java.text.DecimalFormatSymbols
import java.util.Locale

private val regionalLocale = Locale(BuildConfig.LOCALE_LANGUAGE, BuildConfig.LOCALE_COUNTRY)

internal fun formatMoney(minor: Long, currency: String = BuildConfig.CURRENCY): String {
    val symbols = DecimalFormatSymbols(regionalLocale).apply {
        groupingSeparator = ' '
        decimalSeparator = ','
    }
    val formatter = DecimalFormat("#,##0.##", symbols).apply {
        minimumFractionDigits = if (minor % 100 == 0L) 0 else 2
    }
    val amount = formatter.format(BigDecimal.valueOf(minor, 2))
    return "$amount $currency"
}

internal fun formatServiceOfferPrice(offer: ServiceOfferDto, unknownPrice: String): String {
    val from = offer.priceMinor ?: return unknownPrice
    return when (offer.priceKind) {
        "from" -> "от ${formatMoney(from, offer.currency)}"
        "range" -> offer.priceToMinor?.let { to ->
            "${formatMoney(from, offer.currency).removeSuffix(" ${offer.currency}")}–${formatMoney(to, offer.currency)}"
        } ?: unknownPrice
        "exact" -> formatMoney(from, offer.currency)
        else -> unknownPrice
    }
}

internal fun formatServiceOfferDuration(minutes: Int): String {
    val hours = minutes / 60
    val remainder = minutes % 60
    return when {
        hours == 0 -> "$remainder мин"
        remainder == 0 -> "$hours ч"
        else -> "$hours ч $remainder мин"
    }
}
