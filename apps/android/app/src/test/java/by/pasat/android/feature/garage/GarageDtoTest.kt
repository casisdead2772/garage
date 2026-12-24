package by.pasat.android.feature.garage

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class GarageDtoTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun `vehicle detail decodes flat allOf JSON with nullable contract fields`() {
        val detail = json.decodeFromString<GarageVehicleDetail>(DETAIL_JSON)

        assertEquals("vehicle-1", detail.id)
        assertEquals("Volkswagen", detail.make)
        assertEquals("Passat B3", detail.model)
        assertNull(detail.modelYear)
        assertNull(detail.currentOdometerKm)
        assertEquals(9_000_000_000L, detail.totalCostMinor)
        assertEquals(1, detail.entries.size)
        assertEquals("reminder-1", detail.entries.single().reminderId)
        assertNull(detail.entries.single().costMinor)
        assertEquals("Замена масла", detail.reminders.single().title)
        assertNull(detail.reminders.single().nextDueDate)
        assertEquals(258500, detail.reminders.single().nextDueOdometerKm)
        assertEquals(42.5, detail.fuelEntries.single().liters, 0.0)
        assertNull(detail.fuelEntries.single().consumptionL100km)
        assertEquals(8.4, detail.fuelStats.averageConsumptionL100km!!, 0.0)
        assertNull(detail.fuelStats.latestConsumptionL100km)
    }

    private companion object {
        const val DETAIL_JSON = """
            {
              "id": "vehicle-1",
              "make": "Volkswagen",
              "model": "Passat B3",
              "model_year": null,
              "license_plate": "1234 AB-7",
              "current_odometer_km": null,
              "notes": "",
              "entries_count": 2,
              "total_cost_minor": 9000000000,
              "currency": "PLN",
              "created_at": "2024-01-01T10:00:00Z",
              "updated_at": "2024-01-02T10:00:00Z",
              "entries": [{
                "id": "entry-1",
                "vehicle_id": "vehicle-1",
                "reminder_id": "reminder-1",
                "title": "Замена масла",
                "performed_on": "2024-01-02",
                "odometer_km": 248500,
                "cost_minor": null,
                "currency": "PLN",
                "notes": "",
                "created_at": "2024-01-02T10:00:00Z",
                "updated_at": "2024-01-02T10:00:00Z"
              }],
              "reminders": [{
                "id": "reminder-1",
                "vehicle_id": "vehicle-1",
                "title": "Замена масла",
                "repeat_every_km": 10000,
                "repeat_every_months": null,
                "is_active": true,
                "last_performed_on": "2024-01-02",
                "last_odometer_km": 248500,
                "next_due_date": null,
                "next_due_odometer_km": 258500,
                "remaining_km": 10000,
                "is_overdue": false,
                "created_at": "2024-01-02T10:00:00Z",
                "updated_at": "2024-01-02T10:00:00Z"
              }],
              "fuel_entries": [{
                "id": "fuel-1",
                "vehicle_id": "vehicle-1",
                "fueled_on": "2024-01-03",
                "odometer_km": 248600,
                "liters": 42.5,
                "cost_minor": 10500,
                "currency": "PLN",
                "full_tank": false,
                "station": "АЗС",
                "notes": "",
                "distance_from_previous_full_km": null,
                "consumption_l_100km": null,
                "created_at": "2024-01-03T10:00:00Z",
                "updated_at": "2024-01-03T10:00:00Z"
              }],
              "fuel_stats": {
                "total_liters": 42.5,
                "total_cost_minor": 10500,
                "currency": "PLN",
                "tracked_distance_km": 500,
                "latest_consumption_l_100km": null,
                "average_consumption_l_100km": 8.4
              }
            }
        """
    }
}
