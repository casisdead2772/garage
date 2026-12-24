package by.pasat.android.feature.garage

import retrofit2.Retrofit

class GarageRepository(retrofit: Retrofit) {
    private val api = retrofit.create(GarageApi::class.java)

    suspend fun listVehicles(): GarageVehicleList = api.listVehicles()

    suspend fun getVehicle(vehicleId: String): GarageVehicleDetail = api.getVehicle(vehicleId)

    suspend fun createVehicle(input: GarageVehicleInput): GarageVehicle = api.createVehicle(input)

    suspend fun updateVehicle(vehicleId: String, input: GarageVehicleInput): GarageVehicle =
        api.updateVehicle(vehicleId, input)

    suspend fun createMaintenanceEntry(
        vehicleId: String,
        input: GarageMaintenanceEntryInput,
    ): GarageMaintenanceEntry = api.createMaintenanceEntry(vehicleId, input)

    suspend fun updateMaintenanceEntry(
        entryId: String,
        input: GarageMaintenanceEntryInput,
    ): GarageMaintenanceEntry = api.updateMaintenanceEntry(entryId, input)

    suspend fun createFuelEntry(vehicleId: String, input: GarageFuelEntryInput): GarageFuelEntry =
        api.createFuelEntry(vehicleId, input)

    suspend fun updateFuelEntry(entryId: String, input: GarageFuelEntryInput): GarageFuelEntry =
        api.updateFuelEntry(entryId, input)

    suspend fun updateReminder(
        reminderId: String,
        input: GarageMaintenanceReminderInput,
    ): GarageMaintenanceReminder = api.updateReminder(reminderId, input)
}
