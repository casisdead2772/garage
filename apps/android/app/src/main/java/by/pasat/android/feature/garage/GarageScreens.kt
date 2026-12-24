package by.pasat.android.feature.garage

import pl.garage.android.BuildConfig

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import by.pasat.android.R
import java.time.LocalDate
import kotlin.math.abs

private const val NEW_REMINDER = "new"

@Composable
fun GarageScreen(
    viewModel: GarageViewModel,
    onVehicleSelected: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsState()
    var showCreateVehicle by rememberSaveable { mutableStateOf(false) }

    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = stringResource(R.string.garage_screen_title),
                    style = MaterialTheme.typography.headlineMedium,
                )
                TextButton(onClick = viewModel::refresh, enabled = !state.isLoading && !state.isSaving) {
                    Text(stringResource(R.string.garage_refresh))
                }
            }
        }
        item {
            Button(
                onClick = { showCreateVehicle = true },
                enabled = !state.isSaving,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text(stringResource(R.string.garage_add_vehicle))
            }
        }
        if (state.isLoading) {
            item { LinearProgressIndicator(modifier = Modifier.fillMaxWidth()) }
        }
        if (state.error == GarageError.LOAD) {
            item { LoadErrorCard(onRetry = viewModel::refresh) }
        }
        if (state.vehicles.isNotEmpty()) {
            item {
                Text(
                    text = stringResource(
                        R.string.garage_total_cost,
                        formatMoney(state.totalCostMinor, state.currency),
                    ),
                    style = MaterialTheme.typography.titleMedium,
                )
            }
        }
        if (!state.isLoading && state.vehicles.isEmpty() && state.error != GarageError.LOAD) {
            item {
                Text(
                    text = stringResource(R.string.garage_empty),
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        items(state.vehicles, key = { it.id }) { vehicle ->
            VehicleListItem(vehicle = vehicle, onClick = { onVehicleSelected(vehicle.id) })
        }
        if (state.isLoading && state.vehicles.isEmpty()) {
            item {
                Box(modifier = Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator()
                }
            }
        }
    }

    if (showCreateVehicle) {
        VehicleEditorDialog(
            vehicle = null,
            isSaving = state.isSaving,
            showSaveError = state.error == GarageError.SAVE,
            onDismiss = { showCreateVehicle = false },
            onSave = { input ->
                viewModel.createVehicle(input) { showCreateVehicle = false }
            },
        )
    }
}

@Composable
fun VehicleDetailScreen(
    viewModel: VehicleDetailViewModel,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsState()
    var editor by remember { mutableStateOf<GarageEditor?>(null) }
    val detail = state.detail

    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                TextButton(onClick = onBack, enabled = !state.isSaving) {
                    Text(stringResource(R.string.garage_back))
                }
                TextButton(onClick = viewModel::refresh, enabled = !state.isLoading && !state.isSaving) {
                    Text(stringResource(R.string.garage_refresh))
                }
            }
        }
        if (state.isLoading) {
            item { LinearProgressIndicator(modifier = Modifier.fillMaxWidth()) }
        }
        if (state.error == GarageError.LOAD) {
            item { LoadErrorCard(onRetry = viewModel::refresh) }
        }
        if (detail == null && state.isLoading) {
            item {
                Box(modifier = Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator()
                }
            }
        }
        if (detail != null) {
            item {
                VehicleSummaryCard(
                    vehicle = detail,
                    onEdit = { editor = GarageEditor.Vehicle },
                    enabled = !state.isSaving,
                )
            }
            item {
                SectionHeader(
                    title = stringResource(R.string.garage_reminders),
                    actionLabel = null,
                    onAction = null,
                )
            }
            if (detail.reminders.isEmpty()) {
                item { EmptySectionText(stringResource(R.string.garage_reminders_empty)) }
            } else {
                item {
                    Text(
                        text = stringResource(
                            R.string.garage_active_reminders,
                            detail.reminders.count { it.isActive },
                        ),
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
            items(detail.reminders, key = { it.id }) { reminder ->
                ReminderCard(
                    reminder = reminder,
                    onEdit = { editor = GarageEditor.Reminder(reminder) },
                    enabled = !state.isSaving,
                )
            }
            item {
                SectionHeader(
                    title = stringResource(R.string.garage_fuel_stats),
                    actionLabel = stringResource(R.string.garage_add_fuel),
                    onAction = { editor = GarageEditor.NewFuel },
                    enabled = !state.isSaving,
                )
            }
            item { FuelStatsCard(stats = detail.fuelStats) }
            item {
                Text(
                    text = stringResource(R.string.garage_fuel_hint),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            items(detail.fuelEntries, key = { it.id }) { entry ->
                FuelEntryCard(
                    entry = entry,
                    onEdit = { editor = GarageEditor.EditFuel(entry) },
                    enabled = !state.isSaving,
                )
            }
            item {
                SectionHeader(
                    title = stringResource(R.string.garage_maintenance_history),
                    actionLabel = stringResource(R.string.garage_add_maintenance),
                    onAction = { editor = GarageEditor.NewMaintenance },
                    enabled = !state.isSaving,
                )
            }
            if (detail.entries.isEmpty()) {
                item { EmptySectionText(stringResource(R.string.garage_maintenance_empty)) }
            }
            items(detail.entries, key = { it.id }) { entry ->
                MaintenanceEntryCard(
                    entry = entry,
                    onEdit = { editor = GarageEditor.EditMaintenance(entry) },
                    enabled = !state.isSaving,
                )
            }
        }
    }

    when (val currentEditor = editor) {
        GarageEditor.Vehicle -> if (detail != null) {
            VehicleEditorDialog(
                vehicle = detail.toVehicle(),
                isSaving = state.isSaving,
                showSaveError = state.error == GarageError.SAVE,
                onDismiss = { editor = null },
                onSave = { input -> viewModel.updateVehicle(input) { editor = null } },
            )
        }
        GarageEditor.NewMaintenance -> if (detail != null) {
            MaintenanceEditorDialog(
                vehicle = detail,
                entry = null,
                isSaving = state.isSaving,
                showSaveError = state.error == GarageError.SAVE,
                onDismiss = { editor = null },
                onSave = { input -> viewModel.createMaintenanceEntry(input) { editor = null } },
            )
        }
        is GarageEditor.EditMaintenance -> MaintenanceEditorDialog(
            vehicle = requireNotNull(detail),
            entry = currentEditor.entry,
            isSaving = state.isSaving,
            showSaveError = state.error == GarageError.SAVE,
            onDismiss = { editor = null },
            onSave = { input ->
                viewModel.updateMaintenanceEntry(currentEditor.entry.id, input) { editor = null }
            },
        )
        GarageEditor.NewFuel -> if (detail != null) {
            FuelEditorDialog(
                vehicle = detail,
                entry = null,
                isSaving = state.isSaving,
                showSaveError = state.error == GarageError.SAVE,
                onDismiss = { editor = null },
                onSave = { input -> viewModel.createFuelEntry(input) { editor = null } },
            )
        }
        is GarageEditor.EditFuel -> FuelEditorDialog(
            vehicle = requireNotNull(detail),
            entry = currentEditor.entry,
            isSaving = state.isSaving,
            showSaveError = state.error == GarageError.SAVE,
            onDismiss = { editor = null },
            onSave = { input -> viewModel.updateFuelEntry(currentEditor.entry.id, input) { editor = null } },
        )
        is GarageEditor.Reminder -> ReminderEditorDialog(
            reminder = currentEditor.reminder,
            isSaving = state.isSaving,
            showSaveError = state.error == GarageError.SAVE,
            onDismiss = { editor = null },
            onSave = { input ->
                viewModel.updateReminder(currentEditor.reminder.id, input) { editor = null }
            },
        )
        null -> Unit
    }
}

private sealed interface GarageEditor {
    data object Vehicle : GarageEditor
    data object NewMaintenance : GarageEditor
    data class EditMaintenance(val entry: GarageMaintenanceEntry) : GarageEditor
    data object NewFuel : GarageEditor
    data class EditFuel(val entry: GarageFuelEntry) : GarageEditor
    data class Reminder(val reminder: GarageMaintenanceReminder) : GarageEditor
}

@Composable
private fun VehicleListItem(vehicle: GarageVehicle, onClick: () -> Unit) {
    Card(onClick = onClick, modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Text(
                text = "${vehicle.make} ${vehicle.model}",
                style = MaterialTheme.typography.titleLarge,
            )
            Text(
                text = vehicle.modelYear?.let { stringResource(R.string.garage_year_value, it) }
                    ?: stringResource(R.string.garage_year_not_specified),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            if (vehicle.licensePlate.isNotBlank()) {
                Text(text = vehicle.licensePlate, style = MaterialTheme.typography.bodyMedium)
            }
            Text(text = formatOdometer(vehicle.currentOdometerKm))
            Text(
                text = stringResource(R.string.garage_entries_count, vehicle.entriesCount),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Text(
                text = formatMoney(vehicle.totalCostMinor, vehicle.currency),
                style = MaterialTheme.typography.titleSmall,
            )
        }
    }
}

@Composable
private fun VehicleSummaryCard(
    vehicle: GarageVehicleDetail,
    onEdit: () -> Unit,
    enabled: Boolean,
) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "${vehicle.make} ${vehicle.model}",
                    style = MaterialTheme.typography.headlineSmall,
                    modifier = Modifier.weight(1f),
                )
                TextButton(onClick = onEdit, enabled = enabled) {
                    Text(stringResource(R.string.garage_edit))
                }
            }
            vehicle.modelYear?.let {
                Text(stringResource(R.string.garage_year_value, it))
            }
            if (vehicle.licensePlate.isNotBlank()) Text(vehicle.licensePlate)
            Text(
                text = formatOdometer(vehicle.currentOdometerKm),
                style = MaterialTheme.typography.titleMedium,
            )
            Text(formatMoney(vehicle.totalCostMinor, vehicle.currency))
            if (vehicle.notes.isNotBlank()) {
                Text(
                    text = vehicle.notes,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
private fun SectionHeader(
    title: String,
    actionLabel: String?,
    onAction: (() -> Unit)?,
    enabled: Boolean = true,
) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(text = title, style = MaterialTheme.typography.titleLarge)
        if (actionLabel != null && onAction != null) {
            Button(onClick = onAction, enabled = enabled) { Text(actionLabel) }
        }
    }
}

@Composable
private fun EmptySectionText(text: String) {
    Text(text = text, color = MaterialTheme.colorScheme.onSurfaceVariant)
}

@Composable
private fun LoadErrorCard(onRetry: () -> Unit) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Text(
                text = stringResource(R.string.garage_load_error),
                color = MaterialTheme.colorScheme.error,
            )
            TextButton(onClick = onRetry) { Text(stringResource(R.string.garage_retry)) }
        }
    }
}

@Composable
private fun ReminderCard(
    reminder: GarageMaintenanceReminder,
    onEdit: () -> Unit,
    enabled: Boolean,
) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = reminder.title,
                    style = MaterialTheme.typography.titleMedium,
                    modifier = Modifier.weight(1f),
                )
                TextButton(onClick = onEdit, enabled = enabled) {
                    Text(stringResource(R.string.garage_edit))
                }
            }
            if (reminder.isOverdue && reminder.isActive) {
                Text(
                    text = stringResource(R.string.garage_reminder_overdue),
                    color = MaterialTheme.colorScheme.error,
                    style = MaterialTheme.typography.labelLarge,
                )
            }
            if (!reminder.isActive) {
                Text(stringResource(R.string.garage_reminder_disabled))
            } else {
                reminder.nextDueOdometerKm?.let {
                    Text(stringResource(R.string.garage_next_due_odometer, formatOdometer(it)))
                }
                reminder.nextDueDate?.let {
                    Text(stringResource(R.string.garage_next_due_date, formatGarageDate(it)))
                }
                reminder.remainingKm?.let { remaining ->
                    Text(
                        text = if (remaining < 0) {
                            stringResource(R.string.garage_odometer_exceeded, formatOdometer(abs(remaining)))
                        } else {
                            stringResource(R.string.garage_remaining, formatOdometer(remaining))
                        },
                        color = if (remaining < 0) {
                            MaterialTheme.colorScheme.error
                        } else {
                            MaterialTheme.colorScheme.onSurface
                        },
                    )
                }
            }
            reminder.repeatEveryKm?.let {
                Text(stringResource(R.string.garage_repeat_km, formatOdometer(it)))
            }
            reminder.repeatEveryMonths?.let {
                Text(stringResource(R.string.garage_repeat_months, it))
            }
        }
    }
}

@Composable
private fun FuelStatsCard(stats: GarageFuelStats) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            StatisticRow(
                label = stringResource(R.string.garage_latest_consumption),
                value = stats.latestConsumptionL100km?.let(::formatConsumption)
                    ?: stringResource(R.string.garage_no_data),
            )
            StatisticRow(
                label = stringResource(R.string.garage_average_consumption),
                value = stats.averageConsumptionL100km?.let(::formatConsumption)
                    ?: stringResource(R.string.garage_no_data),
            )
            StatisticRow(
                label = stringResource(R.string.garage_total_liters),
                value = formatLiters(stats.totalLiters),
            )
            StatisticRow(
                label = stringResource(R.string.garage_total_spent),
                value = formatMoney(stats.totalCostMinor, stats.currency),
            )
            StatisticRow(
                label = stringResource(R.string.garage_tracked_distance),
                value = formatOdometer(stats.trackedDistanceKm),
            )
        }
    }
}

@Composable
private fun StatisticRow(label: String, value: String) {
    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
        Text(text = label, modifier = Modifier.weight(1f))
        Spacer(modifier = Modifier.width(16.dp))
        Text(text = value, style = MaterialTheme.typography.titleSmall)
    }
}

@Composable
private fun FuelEntryCard(
    entry: GarageFuelEntry,
    onEdit: () -> Unit,
    enabled: Boolean,
) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Text(
                text = "${formatLiters(entry.liters)} · ${stringResource(
                    if (entry.fullTank) R.string.garage_full_tank else R.string.garage_partial_tank,
                )}",
                style = MaterialTheme.typography.titleMedium,
            )
            Text("${formatGarageDate(entry.fueledOn)} · ${formatOdometer(entry.odometerKm)}")
            if (entry.station.isNotBlank()) Text(entry.station)
            Text(
                text = entry.costMinor?.let { formatMoney(it, entry.currency) }
                    ?: stringResource(R.string.garage_price_unspecified),
            )
            Text(
                text = entry.consumptionL100km?.let(::formatConsumption)
                    ?: stringResource(
                        if (entry.fullTank) {
                            R.string.garage_waiting_full_tank
                        } else {
                            R.string.garage_included_next_calculation
                        },
                    ),
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            entry.distanceFromPreviousFullKm?.let {
                Text(stringResource(R.string.garage_distance_for, formatOdometer(it)))
            }
            if (entry.notes.isNotBlank()) Text(entry.notes)
            TextButton(onClick = onEdit, enabled = enabled) {
                Text(stringResource(R.string.garage_edit_fuel))
            }
        }
    }
}

@Composable
private fun MaintenanceEntryCard(
    entry: GarageMaintenanceEntry,
    onEdit: () -> Unit,
    enabled: Boolean,
) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Text(text = entry.title, style = MaterialTheme.typography.titleMedium)
            Text("${formatGarageDate(entry.performedOn)} · ${formatOdometer(entry.odometerKm)}")
            Text(
                text = entry.costMinor?.let { formatMoney(it, entry.currency) }
                    ?: stringResource(R.string.garage_price_unspecified),
            )
            if (entry.notes.isNotBlank()) Text(entry.notes)
            TextButton(onClick = onEdit, enabled = enabled) {
                Text(stringResource(R.string.garage_edit_maintenance))
            }
        }
    }
}

@Composable
private fun VehicleEditorDialog(
    vehicle: GarageVehicle?,
    isSaving: Boolean,
    showSaveError: Boolean,
    onDismiss: () -> Unit,
    onSave: (GarageVehicleInput) -> Unit,
) {
    var make by rememberSaveable(vehicle?.id) { mutableStateOf(vehicle?.make.orEmpty()) }
    var model by rememberSaveable(vehicle?.id) { mutableStateOf(vehicle?.model.orEmpty()) }
    var year by rememberSaveable(vehicle?.id) {
        mutableStateOf(vehicle?.modelYear?.toString().orEmpty())
    }
    var plate by rememberSaveable(vehicle?.id) { mutableStateOf(vehicle?.licensePlate.orEmpty()) }
    var odometer by rememberSaveable(vehicle?.id) {
        mutableStateOf(vehicle?.currentOdometerKm?.toString().orEmpty())
    }
    var notes by rememberSaveable(vehicle?.id) { mutableStateOf(vehicle?.notes.orEmpty()) }
    var validationError by rememberSaveable(vehicle?.id) { mutableStateOf<Int?>(null) }

    GarageFormDialog(
        title = stringResource(
            if (vehicle == null) R.string.garage_create_vehicle else R.string.garage_edit_vehicle,
        ),
        isSaving = isSaving,
        validationError = validationError,
        showSaveError = showSaveError,
        onDismiss = onDismiss,
        onSubmit = {
            val modelYear = if (year.isBlank()) null else parseYear(year)
            val currentOdometer = if (odometer.isBlank()) null else parseOdometer(odometer)
            if (
                make.trim().isEmpty() || make.trim().length > 80 ||
                model.trim().isEmpty() || model.trim().length > 120 ||
                (!year.isBlank() && modelYear == null) || (!odometer.isBlank() && currentOdometer == null) ||
                plate.trim().length > 32 || notes.trim().length > 5000
            ) {
                validationError = R.string.garage_validation_vehicle
            } else {
                validationError = null
                onSave(
                    GarageVehicleInput(
                        make = make.trim(),
                        model = model.trim(),
                        modelYear = modelYear,
                        licensePlate = plate.trim(),
                        currentOdometerKm = currentOdometer,
                        notes = notes.trim(),
                    ),
                )
            }
        },
    ) {
        GarageTextField(make, { make = it }, R.string.garage_make, !isSaving, maxLength = 80)
        GarageTextField(model, { model = it }, R.string.garage_model, !isSaving, maxLength = 120)
        GarageTextField(
            year,
            { year = it },
            R.string.garage_model_year,
            !isSaving,
            KeyboardType.Number,
            maxLength = 4,
        )
        GarageTextField(plate, { plate = it }, R.string.garage_license_plate, !isSaving, maxLength = 32)
        GarageTextField(
            odometer,
            { odometer = it },
            R.string.garage_current_odometer,
            !isSaving,
            KeyboardType.Number,
            maxLength = 7,
        )
        GarageTextField(
            notes,
            { notes = it },
            R.string.garage_notes,
            !isSaving,
            minLines = 3,
            maxLines = 5,
            maxLength = 5000,
        )
    }
}

@Composable
private fun MaintenanceEditorDialog(
    vehicle: GarageVehicleDetail,
    entry: GarageMaintenanceEntry?,
    isSaving: Boolean,
    showSaveError: Boolean,
    onDismiss: () -> Unit,
    onSave: (GarageMaintenanceEntryInput) -> Unit,
) {
    val linkedReminder = vehicle.reminders.firstOrNull { it.id == entry?.reminderId }
    var title by rememberSaveable(entry?.id) { mutableStateOf(entry?.title.orEmpty()) }
    var performedOn by rememberSaveable(entry?.id) {
        mutableStateOf(entry?.performedOn ?: LocalDate.now().toString())
    }
    var odometer by rememberSaveable(entry?.id) {
        mutableStateOf((entry?.odometerKm ?: vehicle.currentOdometerKm)?.toString().orEmpty())
    }
    var cost by rememberSaveable(entry?.id) { mutableStateOf(formatMoneyInput(entry?.costMinor)) }
    var notes by rememberSaveable(entry?.id) { mutableStateOf(entry?.notes.orEmpty()) }
    var reminderSelection by rememberSaveable(entry?.id) {
        mutableStateOf(entry?.reminderId.orEmpty())
    }
    var repeatKm by rememberSaveable(entry?.id) {
        mutableStateOf(linkedReminder?.repeatEveryKm?.toString().orEmpty())
    }
    var repeatMonths by rememberSaveable(entry?.id) {
        mutableStateOf(linkedReminder?.repeatEveryMonths?.toString().orEmpty())
    }
    var validationError by rememberSaveable(entry?.id) { mutableStateOf<Int?>(null) }

    GarageFormDialog(
        title = stringResource(
            if (entry == null) R.string.garage_create_maintenance else R.string.garage_edit_maintenance,
        ),
        isSaving = isSaving,
        validationError = validationError,
        showSaveError = showSaveError,
        onDismiss = onDismiss,
        onSubmit = {
            val date = parseGarageDate(performedOn)
            val odometerValue = parseOdometer(odometer)
            val costValue = parseMoneyToMinor(cost)
            val repeatKmValue = parseOptionalInteger(repeatKm, 1, 2_000_000)
            val repeatMonthsValue = parseOptionalInteger(repeatMonths, 1, 240)
            val hasReminder = reminderSelection.isNotEmpty()
            val valid = title.trim().isNotEmpty() && title.trim().length <= 200 &&
                date != null && odometerValue != null && costValue.isSuccess &&
                notes.trim().length <= 10_000 && repeatKmValue.isSuccess && repeatMonthsValue.isSuccess
            if (!valid) {
                validationError = R.string.garage_validation_maintenance
            } else if (
                reminderSelection == NEW_REMINDER &&
                repeatKmValue.getOrThrow() == null && repeatMonthsValue.getOrThrow() == null
            ) {
                validationError = R.string.garage_validation_interval_required
            } else {
                validationError = null
                onSave(
                    GarageMaintenanceEntryInput(
                        title = title.trim(),
                        performedOn = requireNotNull(date).toString(),
                        odometerKm = requireNotNull(odometerValue),
                        costMinor = costValue.getOrThrow(),
                        notes = notes.trim(),
                        reminderId = reminderSelection.takeIf {
                            hasReminder && it != NEW_REMINDER
                        },
                        repeatEveryKm = if (hasReminder) repeatKmValue.getOrThrow() else null,
                        repeatEveryMonths = if (hasReminder) repeatMonthsValue.getOrThrow() else null,
                    ),
                )
            }
        },
    ) {
        GarageTextField(title, { title = it }, R.string.garage_maintenance_title, !isSaving, maxLength = 200)
        GarageTextField(
            performedOn,
            { performedOn = it },
            R.string.garage_performed_on,
            !isSaving,
            maxLength = 10,
        )
        GarageTextField(
            odometer,
            { odometer = it },
            R.string.garage_current_odometer,
            !isSaving,
            KeyboardType.Number,
            maxLength = 7,
        )
        GarageTextField(
            cost,
            { cost = it },
            R.string.garage_cost,
            !isSaving,
            KeyboardType.Decimal,
            labelFormatArg = BuildConfig.CURRENCY,
        )
        GarageTextField(
            notes,
            { notes = it },
            R.string.garage_notes,
            !isSaving,
            minLines = 3,
            maxLines = 5,
            maxLength = 10_000,
        )
        ReminderSelector(
            reminders = vehicle.reminders,
            selection = reminderSelection,
            enabled = !isSaving,
            onSelected = { selected ->
                reminderSelection = selected
                val reminder = vehicle.reminders.firstOrNull { it.id == selected }
                repeatKm = reminder?.repeatEveryKm?.toString().orEmpty()
                repeatMonths = reminder?.repeatEveryMonths?.toString().orEmpty()
            },
        )
        if (reminderSelection.isNotEmpty()) {
            GarageTextField(
                repeatKm,
                { repeatKm = it },
                R.string.garage_repeat_every_km,
                !isSaving,
                KeyboardType.Number,
                maxLength = 7,
            )
            GarageTextField(
                repeatMonths,
                { repeatMonths = it },
                R.string.garage_repeat_every_months,
                !isSaving,
                KeyboardType.Number,
                maxLength = 3,
            )
            Text(
                text = stringResource(R.string.garage_maintenance_reminder_hint),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun ReminderSelector(
    reminders: List<GarageMaintenanceReminder>,
    selection: String,
    enabled: Boolean,
    onSelected: (String) -> Unit,
) {
    var expanded by remember { mutableStateOf(false) }
    val selectedTitle = when {
        selection.isEmpty() -> stringResource(R.string.garage_no_reminder)
        selection == NEW_REMINDER -> stringResource(R.string.garage_new_reminder)
        else -> reminders.firstOrNull { it.id == selection }?.title
            ?: stringResource(R.string.garage_no_reminder)
    }
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(text = stringResource(R.string.garage_reminder), style = MaterialTheme.typography.labelLarge)
        Box {
            OutlinedButton(
                onClick = { expanded = true },
                enabled = enabled,
                modifier = Modifier.fillMaxWidth(),
            ) {
                Text(selectedTitle)
            }
            DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
                DropdownMenuItem(
                    text = { Text(stringResource(R.string.garage_no_reminder)) },
                    onClick = {
                        expanded = false
                        onSelected("")
                    },
                )
                DropdownMenuItem(
                    text = { Text(stringResource(R.string.garage_new_reminder)) },
                    onClick = {
                        expanded = false
                        onSelected(NEW_REMINDER)
                    },
                )
                reminders.forEach { reminder ->
                    DropdownMenuItem(
                        text = { Text(stringResource(R.string.garage_update_reminder, reminder.title)) },
                        onClick = {
                            expanded = false
                            onSelected(reminder.id)
                        },
                    )
                }
            }
        }
    }
}

@Composable
private fun FuelEditorDialog(
    vehicle: GarageVehicleDetail,
    entry: GarageFuelEntry?,
    isSaving: Boolean,
    showSaveError: Boolean,
    onDismiss: () -> Unit,
    onSave: (GarageFuelEntryInput) -> Unit,
) {
    var fueledOn by rememberSaveable(entry?.id) {
        mutableStateOf(entry?.fueledOn ?: LocalDate.now().toString())
    }
    var odometer by rememberSaveable(entry?.id) {
        mutableStateOf((entry?.odometerKm ?: vehicle.currentOdometerKm)?.toString().orEmpty())
    }
    var liters by rememberSaveable(entry?.id) { mutableStateOf(entry?.liters?.toString().orEmpty()) }
    var cost by rememberSaveable(entry?.id) { mutableStateOf(formatMoneyInput(entry?.costMinor)) }
    var fullTank by rememberSaveable(entry?.id) { mutableStateOf(entry?.fullTank ?: true) }
    var station by rememberSaveable(entry?.id) { mutableStateOf(entry?.station.orEmpty()) }
    var notes by rememberSaveable(entry?.id) { mutableStateOf(entry?.notes.orEmpty()) }
    var validationError by rememberSaveable(entry?.id) { mutableStateOf<Int?>(null) }

    GarageFormDialog(
        title = stringResource(
            if (entry == null) R.string.garage_add_fuel else R.string.garage_edit_fuel,
        ),
        isSaving = isSaving,
        validationError = validationError,
        showSaveError = showSaveError,
        onDismiss = onDismiss,
        onSubmit = {
            val date = parseGarageDate(fueledOn)
            val odometerValue = parseOdometer(odometer)
            val litersValue = parseLiters(liters)
            val costValue = parseMoneyToMinor(cost)
            if (
                date == null || odometerValue == null || litersValue == null || costValue.isFailure ||
                station.trim().length > 200 || notes.trim().length > 10_000
            ) {
                validationError = R.string.garage_validation_fuel
            } else {
                validationError = null
                onSave(
                    GarageFuelEntryInput(
                        fueledOn = requireNotNull(date).toString(),
                        odometerKm = requireNotNull(odometerValue),
                        liters = requireNotNull(litersValue),
                        costMinor = costValue.getOrThrow(),
                        fullTank = fullTank,
                        station = station.trim(),
                        notes = notes.trim(),
                    ),
                )
            }
        },
    ) {
        GarageTextField(fueledOn, { fueledOn = it }, R.string.garage_fueled_on, !isSaving, maxLength = 10)
        GarageTextField(
            odometer,
            { odometer = it },
            R.string.garage_current_odometer,
            !isSaving,
            KeyboardType.Number,
            maxLength = 7,
        )
        GarageTextField(
            liters,
            { liters = it },
            R.string.garage_liters,
            !isSaving,
            KeyboardType.Decimal,
        )
        GarageTextField(
            cost,
            { cost = it },
            R.string.garage_cost,
            !isSaving,
            KeyboardType.Decimal,
            labelFormatArg = BuildConfig.CURRENCY,
        )
        GarageTextField(station, { station = it }, R.string.garage_station, !isSaving, maxLength = 200)
        Row(verticalAlignment = Alignment.CenterVertically) {
            Checkbox(checked = fullTank, onCheckedChange = { fullTank = it }, enabled = !isSaving)
            Text(stringResource(R.string.garage_full_tank_checkbox))
        }
        Text(
            text = stringResource(R.string.garage_fuel_form_hint),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        GarageTextField(
            notes,
            { notes = it },
            R.string.garage_notes,
            !isSaving,
            minLines = 3,
            maxLines = 5,
            maxLength = 10_000,
        )
    }
}

@Composable
private fun ReminderEditorDialog(
    reminder: GarageMaintenanceReminder,
    isSaving: Boolean,
    showSaveError: Boolean,
    onDismiss: () -> Unit,
    onSave: (GarageMaintenanceReminderInput) -> Unit,
) {
    var title by rememberSaveable(reminder.id) { mutableStateOf(reminder.title) }
    var repeatKm by rememberSaveable(reminder.id) {
        mutableStateOf(reminder.repeatEveryKm?.toString().orEmpty())
    }
    var repeatMonths by rememberSaveable(reminder.id) {
        mutableStateOf(reminder.repeatEveryMonths?.toString().orEmpty())
    }
    var active by rememberSaveable(reminder.id) { mutableStateOf(reminder.isActive) }
    var validationError by rememberSaveable(reminder.id) { mutableStateOf<Int?>(null) }

    GarageFormDialog(
        title = stringResource(R.string.garage_edit_reminder),
        isSaving = isSaving,
        validationError = validationError,
        showSaveError = showSaveError,
        onDismiss = onDismiss,
        onSubmit = {
            val km = parseOptionalInteger(repeatKm, 1, 2_000_000)
            val months = parseOptionalInteger(repeatMonths, 1, 240)
            if (title.trim().isEmpty() || title.trim().length > 200 || km.isFailure || months.isFailure) {
                validationError = R.string.garage_validation_reminder
            } else if (km.getOrThrow() == null && months.getOrThrow() == null) {
                validationError = R.string.garage_validation_interval_required
            } else {
                validationError = null
                onSave(
                    GarageMaintenanceReminderInput(
                        title = title.trim(),
                        repeatEveryKm = km.getOrThrow(),
                        repeatEveryMonths = months.getOrThrow(),
                        isActive = active,
                    ),
                )
            }
        },
    ) {
        GarageTextField(title, { title = it }, R.string.garage_reminder_title, !isSaving, maxLength = 200)
        GarageTextField(
            repeatKm,
            { repeatKm = it },
            R.string.garage_repeat_every_km,
            !isSaving,
            KeyboardType.Number,
            maxLength = 7,
        )
        GarageTextField(
            repeatMonths,
            { repeatMonths = it },
            R.string.garage_repeat_every_months,
            !isSaving,
            KeyboardType.Number,
            maxLength = 3,
        )
        Row(verticalAlignment = Alignment.CenterVertically) {
            Switch(checked = active, onCheckedChange = { active = it }, enabled = !isSaving)
            Spacer(modifier = Modifier.width(12.dp))
            Text(stringResource(R.string.garage_reminder_is_active))
        }
    }
}

@Composable
private fun GarageFormDialog(
    title: String,
    isSaving: Boolean,
    validationError: Int?,
    showSaveError: Boolean,
    onDismiss: () -> Unit,
    onSubmit: () -> Unit,
    content: @Composable ColumnScope.() -> Unit,
) {
    var submitted by rememberSaveable { mutableStateOf(false) }

    AlertDialog(
        onDismissRequest = { if (!isSaving) onDismiss() },
        title = { Text(title) },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                content()
                val errorResource = validationError
                    ?: R.string.garage_save_error.takeIf { showSaveError && submitted }
                errorResource?.let {
                    Text(
                        text = stringResource(it),
                        color = MaterialTheme.colorScheme.error,
                        style = MaterialTheme.typography.bodyMedium,
                    )
                }
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    submitted = true
                    onSubmit()
                },
                enabled = !isSaving,
            ) {
                Text(stringResource(if (isSaving) R.string.garage_saving else R.string.garage_save))
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss, enabled = !isSaving) {
                Text(stringResource(R.string.garage_cancel))
            }
        },
    )
}

@Composable
private fun GarageTextField(
    value: String,
    onValueChange: (String) -> Unit,
    labelResource: Int,
    enabled: Boolean,
    keyboardType: KeyboardType = KeyboardType.Text,
    minLines: Int = 1,
    maxLines: Int = 1,
    maxLength: Int? = null,
    labelFormatArg: String? = null,
) {
    OutlinedTextField(
        value = value,
        onValueChange = { newValue ->
            if (maxLength == null || newValue.length <= maxLength) onValueChange(newValue)
        },
        label = {
            Text(if (labelFormatArg == null) stringResource(labelResource) else stringResource(labelResource, labelFormatArg))
        },
        enabled = enabled,
        keyboardOptions = KeyboardOptions(keyboardType = keyboardType),
        minLines = minLines,
        maxLines = maxLines,
        singleLine = minLines == 1 && maxLines == 1,
        modifier = Modifier.fillMaxWidth(),
    )
}

private fun GarageVehicleDetail.toVehicle() = GarageVehicle(
    id = id,
    make = make,
    model = model,
    modelYear = modelYear,
    licensePlate = licensePlate,
    currentOdometerKm = currentOdometerKm,
    notes = notes,
    entriesCount = entriesCount,
    totalCostMinor = totalCostMinor,
    currency = currency,
    createdAt = createdAt,
    updatedAt = updatedAt,
)
