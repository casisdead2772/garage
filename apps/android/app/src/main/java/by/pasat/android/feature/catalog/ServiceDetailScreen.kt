package by.pasat.android.feature.catalog

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.widget.Toast
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import by.pasat.android.R

@Composable
fun ServiceDetailScreen(
    viewModel: ServiceDetailViewModel,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = androidx.compose.foundation.layout.PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                TextButton(onClick = onBack) {
                    Text(stringResource(R.string.catalog_back))
                }
                Text(
                    text = stringResource(R.string.catalog_detail_title),
                    style = MaterialTheme.typography.titleLarge,
                )
            }
        }

        when {
            state.isLoading -> {
                item {
                    DetailLoading()
                }
            }

            state.hasError -> {
                item {
                    DetailError(onRetry = viewModel::reload)
                }
            }

            state.service != null -> {
                item {
                    ServiceDetail(service = requireNotNull(state.service))
                }
            }
        }
    }
}

@Composable
private fun ServiceDetail(service: AutoServicePointDto) {
    val context = LocalContext.current
    val phone = service.phone?.trim()?.takeIf(String::isNotEmpty)
    val websiteUri = remember(service.website) { supportedWebsiteUri(service.website) }
    val noActivityMessage = stringResource(R.string.catalog_no_activity)

    Column(verticalArrangement = Arrangement.spacedBy(20.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(
                text = service.displayName(),
                style = MaterialTheme.typography.headlineMedium,
            )
            Row(
                modifier = Modifier.horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                DetailStatusLabel(categoryLabel(service.category))
                if (service.verificationStatus == "verified") {
                    DetailStatusLabel(stringResource(R.string.catalog_verified))
                }
                if ("possible_duplicate" in service.qualityFlags) {
                    DetailStatusLabel(stringResource(R.string.catalog_possible_duplicate))
                }
            }
        }

        val address = service.address?.takeIf(String::isNotBlank)
        val city = service.city?.takeIf(String::isNotBlank)
        if (address != null || city != null) {
            DetailSection(
                title = stringResource(R.string.catalog_address),
                value = listOfNotNull(address, city).joinToString(", "),
            )
        }

        DetailSection(
            title = stringResource(R.string.catalog_opening_hours),
            value = service.openingHours?.takeIf(String::isNotBlank)
                ?: if (phone != null) {
                    stringResource(R.string.catalog_hours_by_phone)
                } else {
                    stringResource(R.string.catalog_hours_unavailable)
                },
        )

        service.description?.takeIf(String::isNotBlank)?.let { description ->
            DetailSection(
                title = stringResource(R.string.catalog_description),
                value = description,
            )
        }

        service.brand?.takeIf(String::isNotBlank)?.let { brand ->
            DetailSection(
                title = stringResource(R.string.catalog_brand),
                value = brand,
            )
        }

        val specializations = service.tags.filter { it.kind != "vehicle_make" }
        val basicSpecializations = specializations.filter { it.level == "basic" }
        if (basicSpecializations.isNotEmpty()) {
            DetailSection(
                title = stringResource(R.string.catalog_basic_specializations),
                value = basicSpecializations.joinToString(separator = ", ") { it.nameRu },
            )
        }
        val specializedSpecializations = specializations.filter { it.level == "specialized" }
        if (specializedSpecializations.isNotEmpty()) {
            DetailSection(
                title = stringResource(R.string.catalog_specialized_specializations),
                value = specializedSpecializations.joinToString(separator = ", ") { it.nameRu },
            )
        }
        val otherSpecializations = specializations.filter { it.level == null }
        if (otherSpecializations.isNotEmpty()) {
            DetailSection(
                title = stringResource(R.string.catalog_specializations),
                value = otherSpecializations.joinToString(separator = ", ") { it.nameRu },
            )
        }

        val vehicleMakes = service.tags.filter { it.kind == "vehicle_make" }
        if (vehicleMakes.isNotEmpty()) {
            DetailSection(
                title = stringResource(R.string.catalog_vehicle_makes),
                value = vehicleMakes.joinToString(separator = ", ") { it.nameRu },
            )
        }

        if (service.services.isNotEmpty()) {
            ServiceOffers(service.services)
        }

        if (phone != null || websiteUri != null) {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(
                    text = stringResource(R.string.catalog_contacts),
                    style = MaterialTheme.typography.titleMedium,
                )
                phone?.let {
                    Text(text = it, style = MaterialTheme.typography.bodyLarge)
                    val callDescription = stringResource(R.string.catalog_call_service, it)
                    Button(
                        onClick = {
                            openDialer(context, it, noActivityMessage)
                        },
                        modifier = Modifier.semantics {
                            contentDescription = callDescription
                        },
                    ) {
                        Text(stringResource(R.string.catalog_call))
                    }
                }
                websiteUri?.let { uri ->
                    Text(text = uri.toString(), style = MaterialTheme.typography.bodyLarge)
                    val websiteDescription = stringResource(
                        R.string.catalog_open_website_service,
                        uri.toString(),
                    )
                    OutlinedButton(
                        onClick = {
                            openWebsite(context, uri, noActivityMessage)
                        },
                        modifier = Modifier.semantics {
                            contentDescription = websiteDescription
                        },
                    ) {
                        Text(stringResource(R.string.catalog_open_website))
                    }
                }
            }
        }

        service.sourceAttribution?.takeIf(String::isNotBlank)?.let { attribution ->
            Text(
                text = stringResource(R.string.catalog_source_attribution, attribution),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun ServiceOffers(offers: List<ServiceOfferDto>) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(
            text = stringResource(R.string.catalog_services_and_prices),
            style = MaterialTheme.typography.titleMedium,
        )
        Text(
            text = stringResource(R.string.catalog_estimated_prices),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        offers.forEach { offer ->
            Surface(
                color = MaterialTheme.colorScheme.surfaceVariant,
                shape = MaterialTheme.shapes.medium,
            ) {
                Column(
                    modifier = Modifier.fillMaxWidth().padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    Text(text = offer.name, style = MaterialTheme.typography.titleSmall)
                    offer.work?.let { work ->
                        Text(
                            text = listOf(
                                work.nameRu,
                                stringResource(
                                    if (work.level == "basic") {
                                        R.string.catalog_work_basic
                                    } else {
                                        R.string.catalog_work_specialized
                                    },
                                ),
                            ).joinToString(" · "),
                            style = MaterialTheme.typography.bodyMedium,
                        )
                    }
                    Text(
                        text = formatServiceOfferPrice(
                            offer = offer,
                            unknownPrice = stringResource(R.string.catalog_price_unknown),
                        ),
                        style = MaterialTheme.typography.titleMedium,
                        color = MaterialTheme.colorScheme.primary,
                    )
                    Text(
                        text = listOf(
                            formatServiceOfferDuration(offer.durationMinutes),
                            stringResource(
                                if (offer.priceIncludes == "labor_and_parts") {
                                    R.string.catalog_price_labor_and_parts
                                } else {
                                    R.string.catalog_price_labor
                                },
                            ),
                        ).joinToString(" · "),
                        style = MaterialTheme.typography.bodyMedium,
                    )
                    if (offer.description.isNotBlank()) {
                        Text(text = offer.description, style = MaterialTheme.typography.bodyMedium)
                    }
                    if (offer.priceConditions.isNotBlank()) {
                        Text(
                            text = stringResource(R.string.catalog_price_conditions, offer.priceConditions),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun DetailSection(
    title: String,
    value: String,
) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(text = title, style = MaterialTheme.typography.titleMedium)
        Text(text = value, style = MaterialTheme.typography.bodyLarge)
    }
}

@Composable
private fun DetailStatusLabel(text: String) {
    Surface(
        color = MaterialTheme.colorScheme.surfaceVariant,
        shape = MaterialTheme.shapes.small,
    ) {
        Text(
            text = text,
            modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
            style = MaterialTheme.typography.labelMedium,
        )
    }
}

@Composable
private fun DetailLoading() {
    val description = stringResource(R.string.catalog_detail_loading)
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        CircularProgressIndicator(
            modifier = Modifier.semantics { contentDescription = description },
        )
        Text(text = description, textAlign = TextAlign.Center)
    }
}

@Composable
private fun DetailError(onRetry: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            text = stringResource(R.string.catalog_detail_error),
            style = MaterialTheme.typography.bodyLarge,
            textAlign = TextAlign.Center,
        )
        Button(onClick = onRetry) {
            Text(stringResource(R.string.catalog_retry))
        }
    }
}

private fun supportedWebsiteUri(value: String?): Uri? {
    val uri = value?.trim()
        ?.takeIf(String::isNotEmpty)
        ?.let(Uri::parse)
        ?: return null
    val supportedScheme = uri.scheme.equals("http", ignoreCase = true) ||
        uri.scheme.equals("https", ignoreCase = true)
    return uri.takeIf { supportedScheme && !it.host.isNullOrBlank() }
}

private fun openDialer(
    context: Context,
    phone: String,
    errorMessage: String,
) {
    val intent = Intent(Intent.ACTION_DIAL, Uri.fromParts("tel", phone, null))
    startExternalActivity(context, intent, errorMessage)
}

private fun openWebsite(
    context: Context,
    uri: Uri,
    errorMessage: String,
) {
    startExternalActivity(context, Intent(Intent.ACTION_VIEW, uri), errorMessage)
}

private fun startExternalActivity(
    context: Context,
    intent: Intent,
    errorMessage: String,
) {
    try {
        context.startActivity(intent)
    } catch (_: ActivityNotFoundException) {
        Toast.makeText(context, errorMessage, Toast.LENGTH_SHORT).show()
    }
}
