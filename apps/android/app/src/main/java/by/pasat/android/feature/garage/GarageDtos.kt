package by.pasat.android.feature.garage

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class GarageVehicleInput(
    val make: String,
    val model: String,
    @SerialName("model_year") val modelYear: Int?,
    @SerialName("license_plate") val licensePlate: String,
    @SerialName("current_odometer_km") val currentOdometerKm: Int?,
    val notes: String,
)

@Serializable
data class GarageVehicle(
    val id: String,
    val make: String,
    val model: String,
    @SerialName("model_year") val modelYear: Int?,
    @SerialName("license_plate") val licensePlate: String,
    @SerialName("current_odometer_km") val currentOdometerKm: Int?,
    val notes: String,
    @SerialName("entries_count") val entriesCount: Int,
    @SerialName("total_cost_minor") val totalCostMinor: Long,
    val currency: String,
    @SerialName("created_at") val createdAt: String,
    @SerialName("updated_at") val updatedAt: String,
)

@Serializable
data class GarageVehicleList(
    val items: List<GarageVehicle>,
    @SerialName("total_cost_minor") val totalCostMinor: Long,
    val currency: String,
)

@Serializable
data class GarageMaintenanceEntryInput(
    val title: String,
    @SerialName("performed_on") val performedOn: String,
    @SerialName("odometer_km") val odometerKm: Int,
    @SerialName("cost_minor") val costMinor: Long?,
    val notes: String,
    @SerialName("reminder_id") val reminderId: String?,
    @SerialName("repeat_every_km") val repeatEveryKm: Int?,
    @SerialName("repeat_every_months") val repeatEveryMonths: Int?,
)

@Serializable
data class GarageMaintenanceEntry(
    val id: String,
    @SerialName("vehicle_id") val vehicleId: String,
    @SerialName("reminder_id") val reminderId: String?,
    val title: String,
    @SerialName("performed_on") val performedOn: String,
    @SerialName("odometer_km") val odometerKm: Int,
    @SerialName("cost_minor") val costMinor: Long?,
    val currency: String,
    val notes: String,
    @SerialName("created_at") val createdAt: String,
    @SerialName("updated_at") val updatedAt: String,
)

@Serializable
data class GarageMaintenanceReminderInput(
    val title: String,
    @SerialName("repeat_every_km") val repeatEveryKm: Int?,
    @SerialName("repeat_every_months") val repeatEveryMonths: Int?,
    @SerialName("is_active") val isActive: Boolean,
)

@Serializable
data class GarageMaintenanceReminder(
    val id: String,
    @SerialName("vehicle_id") val vehicleId: String,
    val title: String,
    @SerialName("repeat_every_km") val repeatEveryKm: Int?,
    @SerialName("repeat_every_months") val repeatEveryMonths: Int?,
    @SerialName("is_active") val isActive: Boolean,
    @SerialName("last_performed_on") val lastPerformedOn: String?,
    @SerialName("last_odometer_km") val lastOdometerKm: Int?,
    @SerialName("next_due_date") val nextDueDate: String?,
    @SerialName("next_due_odometer_km") val nextDueOdometerKm: Int?,
    @SerialName("remaining_km") val remainingKm: Int?,
    @SerialName("is_overdue") val isOverdue: Boolean,
    @SerialName("created_at") val createdAt: String,
    @SerialName("updated_at") val updatedAt: String,
)

@Serializable
data class GarageFuelEntryInput(
    @SerialName("fueled_on") val fueledOn: String,
    @SerialName("odometer_km") val odometerKm: Int,
    val liters: Double,
    @SerialName("cost_minor") val costMinor: Long?,
    @SerialName("full_tank") val fullTank: Boolean,
    val station: String,
    val notes: String,
)

@Serializable
data class GarageFuelEntry(
    val id: String,
    @SerialName("vehicle_id") val vehicleId: String,
    @SerialName("fueled_on") val fueledOn: String,
    @SerialName("odometer_km") val odometerKm: Int,
    val liters: Double,
    @SerialName("cost_minor") val costMinor: Long?,
    val currency: String,
    @SerialName("full_tank") val fullTank: Boolean,
    val station: String,
    val notes: String,
    @SerialName("distance_from_previous_full_km") val distanceFromPreviousFullKm: Int?,
    @SerialName("consumption_l_100km") val consumptionL100km: Double?,
    @SerialName("created_at") val createdAt: String,
    @SerialName("updated_at") val updatedAt: String,
)

@Serializable
data class GarageFuelStats(
    @SerialName("total_liters") val totalLiters: Double,
    @SerialName("total_cost_minor") val totalCostMinor: Long,
    val currency: String,
    @SerialName("tracked_distance_km") val trackedDistanceKm: Int,
    @SerialName("latest_consumption_l_100km") val latestConsumptionL100km: Double?,
    @SerialName("average_consumption_l_100km") val averageConsumptionL100km: Double?,
)

@Serializable
data class GarageVehicleDetail(
    val id: String,
    val make: String,
    val model: String,
    @SerialName("model_year") val modelYear: Int?,
    @SerialName("license_plate") val licensePlate: String,
    @SerialName("current_odometer_km") val currentOdometerKm: Int?,
    val notes: String,
    @SerialName("entries_count") val entriesCount: Int,
    @SerialName("total_cost_minor") val totalCostMinor: Long,
    val currency: String,
    @SerialName("created_at") val createdAt: String,
    @SerialName("updated_at") val updatedAt: String,
    val entries: List<GarageMaintenanceEntry>,
    val reminders: List<GarageMaintenanceReminder>,
    @SerialName("fuel_entries") val fuelEntries: List<GarageFuelEntry>,
    @SerialName("fuel_stats") val fuelStats: GarageFuelStats,
)
