package by.pasat.android.feature.catalog

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import by.pasat.android.R

@Composable
fun CatalogScreen(
    viewModel: CatalogViewModel,
    onServiceClick: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()

    CatalogContent(
        state = state,
        onQueryChange = viewModel::onQueryChange,
        onCategoryToggle = viewModel::onCategoryToggle,
        onPriceCategoryChange = viewModel::onPriceCategoryChange,
        onOpenNowChange = viewModel::onOpenNowChange,
        onHasPhoneChange = viewModel::onHasPhoneChange,
        onHasWebsiteChange = viewModel::onHasWebsiteChange,
        onHasAddressChange = viewModel::onHasAddressChange,
        onExcludeDuplicatesChange = viewModel::onExcludeDuplicatesChange,
        onReload = viewModel::reload,
        onLoadNextPage = viewModel::loadNextPage,
        onServiceClick = onServiceClick,
        modifier = modifier,
    )
}

@Composable
private fun CatalogContent(
    state: CatalogUiState,
    onQueryChange: (String) -> Unit,
    onCategoryToggle: (CatalogCategory) -> Unit,
    onPriceCategoryChange: (CatalogPriceCategory?) -> Unit,
    onOpenNowChange: (Boolean) -> Unit,
    onHasPhoneChange: (Boolean) -> Unit,
    onHasWebsiteChange: (Boolean) -> Unit,
    onHasAddressChange: (Boolean) -> Unit,
    onExcludeDuplicatesChange: (Boolean) -> Unit,
    onReload: () -> Unit,
    onLoadNextPage: () -> Unit,
    onServiceClick: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = androidx.compose.foundation.layout.PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = stringResource(R.string.catalog_title),
                    style = MaterialTheme.typography.headlineSmall,
                )
                TextButton(onClick = onReload) {
                    Text(stringResource(R.string.catalog_reload))
                }
            }
        }

        item {
            OutlinedTextField(
                value = state.query,
                onValueChange = onQueryChange,
                modifier = Modifier.fillMaxWidth(),
                label = { Text(stringResource(R.string.catalog_search_label)) },
                singleLine = true,
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                keyboardActions = KeyboardActions(onSearch = { onReload() }),
            )
        }

        item {
            Text(
                text = stringResource(R.string.catalog_categories),
                style = MaterialTheme.typography.titleMedium,
            )
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                CatalogCategory.entries.forEach { category ->
                    FilterChip(
                        selected = category in state.selectedCategories,
                        onClick = { onCategoryToggle(category) },
                        label = { Text(categoryLabel(category.apiValue)) },
                    )
                }
            }
        }

        item {
            Text(
                text = stringResource(R.string.catalog_price_category),
                style = MaterialTheme.typography.titleMedium,
            )
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                FilterChip(
                    selected = state.priceCategory == null,
                    onClick = { onPriceCategoryChange(null) },
                    label = { Text(stringResource(R.string.catalog_price_category_any)) },
                )
                CatalogPriceCategory.entries.forEach { priceCategory ->
                    FilterChip(
                        selected = state.priceCategory == priceCategory,
                        onClick = { onPriceCategoryChange(priceCategory) },
                        label = { Text(priceCategoryLabel(priceCategory)) },
                    )
                }
            }
        }

        item {
            Text(
                text = stringResource(R.string.catalog_filters),
                style = MaterialTheme.typography.titleMedium,
            )
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                FilterChip(
                    selected = state.openNow,
                    onClick = { onOpenNowChange(!state.openNow) },
                    label = { Text(stringResource(R.string.catalog_filter_open_now)) },
                )
                FilterChip(
                    selected = state.hasPhone,
                    onClick = { onHasPhoneChange(!state.hasPhone) },
                    label = { Text(stringResource(R.string.catalog_filter_has_phone)) },
                )
                FilterChip(
                    selected = state.hasWebsite,
                    onClick = { onHasWebsiteChange(!state.hasWebsite) },
                    label = { Text(stringResource(R.string.catalog_filter_has_website)) },
                )
                FilterChip(
                    selected = state.hasAddress,
                    onClick = { onHasAddressChange(!state.hasAddress) },
                    label = { Text(stringResource(R.string.catalog_filter_has_address)) },
                )
                FilterChip(
                    selected = state.excludeDuplicates,
                    onClick = { onExcludeDuplicatesChange(!state.excludeDuplicates) },
                    label = { Text(stringResource(R.string.catalog_filter_exclude_duplicates)) },
                )
            }
        }

        if (state.total > 0 && !state.isLoading && !state.hasError) {
            item {
                Text(
                    text = stringResource(R.string.catalog_results_count, state.total),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }

        when {
            state.isLoading -> {
                item {
                    LoadingState(stringResource(R.string.catalog_loading))
                }
            }

            state.hasError -> {
                item {
                    ErrorState(
                        title = stringResource(R.string.catalog_error_title),
                        message = stringResource(R.string.catalog_error_description),
                        onRetry = onReload,
                    )
                }
            }

            state.services.isEmpty() -> {
                item {
                    EmptyState()
                }
            }
        }

        items(
            items = state.services,
            key = AutoServicePointDto::id,
        ) { service ->
            ServiceCard(
                service = service,
                onClick = { onServiceClick(service.id) },
            )
        }

        if (state.services.isNotEmpty() && !state.isLoading && !state.hasError) {
            when {
                state.isLoadingMore -> {
                    item {
                        LoadingState(stringResource(R.string.catalog_loading_more))
                    }
                }

                state.hasLoadMoreError -> {
                    item {
                        ErrorState(
                            message = stringResource(R.string.catalog_load_more_error),
                            onRetry = onLoadNextPage,
                        )
                    }
                }

                state.nextCursor != null -> {
                    item {
                        OutlinedButton(
                            onClick = onLoadNextPage,
                            modifier = Modifier.fillMaxWidth(),
                        ) {
                            Text(stringResource(R.string.catalog_load_more))
                        }
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ServiceCard(
    service: AutoServicePointDto,
    onClick: () -> Unit,
) {
    val name = service.displayName()
    val openDescription = stringResource(R.string.catalog_open_service, name)

    ElevatedCard(
        onClick = onClick,
        modifier = Modifier
            .fillMaxWidth()
            .semantics { contentDescription = openDescription },
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Text(text = name, style = MaterialTheme.typography.titleLarge)
            Row(
                modifier = Modifier.horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                StatusLabel(categoryLabel(service.category))
                if (service.verificationStatus == "verified") {
                    StatusLabel(stringResource(R.string.catalog_verified))
                }
                if ("possible_duplicate" in service.qualityFlags) {
                    StatusLabel(stringResource(R.string.catalog_possible_duplicate))
                }
            }
            service.address?.takeIf(String::isNotBlank)?.let { address ->
                Text(text = address, style = MaterialTheme.typography.bodyLarge)
            }
            service.city?.takeIf(String::isNotBlank)?.let { city ->
                Text(
                    text = city,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            service.phone?.takeIf(String::isNotBlank)?.let { phone ->
                Text(text = phone, style = MaterialTheme.typography.bodyMedium)
            }
            service.brand?.takeIf(String::isNotBlank)?.let { brand ->
                Text(
                    text = brand,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
private fun StatusLabel(text: String) {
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
private fun LoadingState(description: String) {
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
private fun ErrorState(
    message: String,
    onRetry: () -> Unit,
    title: String? = null,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        title?.let {
            Text(text = it, style = MaterialTheme.typography.titleLarge)
        }
        Text(
            text = message,
            style = MaterialTheme.typography.bodyLarge,
            textAlign = TextAlign.Center,
        )
        Button(onClick = onRetry) {
            Text(stringResource(R.string.catalog_retry))
        }
    }
}

@Composable
private fun EmptyState() {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Text(
            text = stringResource(R.string.catalog_empty_title),
            style = MaterialTheme.typography.titleLarge,
        )
        Text(
            text = stringResource(R.string.catalog_empty_description),
            textAlign = TextAlign.Center,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
internal fun categoryLabel(category: String): String = when (category) {
    CatalogCategory.CAR_REPAIR.apiValue -> stringResource(R.string.catalog_category_car_repair)
    CatalogCategory.CAR_WASH.apiValue -> stringResource(R.string.catalog_category_car_wash)
    CatalogCategory.TYRES.apiValue -> stringResource(R.string.catalog_category_tyres)
    CatalogCategory.VEHICLE_INSPECTION.apiValue ->
        stringResource(R.string.catalog_category_vehicle_inspection)
    CatalogCategory.CAR_DETAILING.apiValue -> stringResource(R.string.catalog_category_car_detailing)
    else -> category
}

@Composable
private fun priceCategoryLabel(priceCategory: CatalogPriceCategory): String = when (priceCategory) {
    CatalogPriceCategory.ECONOMY -> stringResource(R.string.catalog_price_category_economy)
    CatalogPriceCategory.MEDIUM -> stringResource(R.string.catalog_price_category_medium)
    CatalogPriceCategory.PREMIUM -> stringResource(R.string.catalog_price_category_premium)
}

internal fun AutoServicePointDto.displayName(): String =
    nameRu?.takeIf(String::isNotBlank) ?: name
