package by.pasat.android.feature.garage

import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.PATCH
import retrofit2.http.POST
import retrofit2.http.Path

interface GarageApi {
    @GET("api/v1/garage/vehicles")
    suspend fun listVehicles(): GarageVehicleList

    @POST("api/v1/garage/vehicles")
    suspend fun createVehicle(@Body input: GarageVehicleInput): GarageVehicle

    @GET("api/v1/garage/vehicles/{id}")
    suspend fun getVehicle(@Path("id") vehicleId: String): GarageVehicleDetail

    @PATCH("api/v1/garage/vehicles/{id}")
    suspend fun updateVehicle(
        @Path("id") vehicleId: String,
        @Body input: GarageVehicleInput,
    ): GarageVehicle

    @POST("api/v1/garage/vehicles/{id}/entries")
    suspend fun createMaintenanceEntry(
        @Path("id") vehicleId: String,
        @Body input: GarageMaintenanceEntryInput,
    ): GarageMaintenanceEntry

    @PATCH("api/v1/garage/entries/{id}")
    suspend fun updateMaintenanceEntry(
        @Path("id") entryId: String,
        @Body input: GarageMaintenanceEntryInput,
    ): GarageMaintenanceEntry

    @POST("api/v1/garage/vehicles/{id}/fuel-entries")
    suspend fun createFuelEntry(
        @Path("id") vehicleId: String,
        @Body input: GarageFuelEntryInput,
    ): GarageFuelEntry

    @PATCH("api/v1/garage/fuel-entries/{id}")
    suspend fun updateFuelEntry(
        @Path("id") entryId: String,
        @Body input: GarageFuelEntryInput,
    ): GarageFuelEntry

    @PATCH("api/v1/garage/reminders/{id}")
    suspend fun updateReminder(
        @Path("id") reminderId: String,
        @Body input: GarageMaintenanceReminderInput,
    ): GarageMaintenanceReminder
}
