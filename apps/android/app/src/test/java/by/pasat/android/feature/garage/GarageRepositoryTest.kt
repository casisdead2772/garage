package by.pasat.android.feature.garage

import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.jsonObject
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory

class GarageRepositoryTest {
    private lateinit var server: MockWebServer
    private lateinit var repository: GarageRepository
    private val json = Json { ignoreUnknownKeys = true }

    @Before
    fun setUp() {
        server = MockWebServer()
        server.start()
        val retrofit = Retrofit.Builder()
            .baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
        repository = GarageRepository(retrofit)
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    @Test
    fun `list and detail use GET routes and decode responses`() = runTest {
        enqueue(VEHICLE_LIST_JSON)
        enqueue(DETAIL_JSON)

        val list = repository.listVehicles()
        val detail = repository.getVehicle("vehicle-1")

        assertEquals(9_000_000_000L, list.totalCostMinor)
        assertEquals("vehicle-1", detail.id)
        assertRequest(server.takeRequest(), "GET", "/api/v1/garage/vehicles")
        assertRequest(server.takeRequest(), "GET", "/api/v1/garage/vehicles/vehicle-1")
    }

    @Test
    fun `vehicle create and patch use complete OpenAPI input`() = runTest {
        enqueue(VEHICLE_JSON, 201)
        enqueue(VEHICLE_JSON)
        val input = GarageVehicleInput(
            make = "Volkswagen",
            model = "Passat B3",
            modelYear = null,
            licensePlate = "1234 AB-7",
            currentOdometerKm = 248500,
            notes = "",
        )
        val expectedBody = """
            {
              "make":"Volkswagen",
              "model":"Passat B3",
              "model_year":null,
              "license_plate":"1234 AB-7",
              "current_odometer_km":248500,
              "notes":""
            }
        """.trimIndent()

        repository.createVehicle(input)
        assertRequest(server.takeRequest(), "POST", "/api/v1/garage/vehicles", expectedBody)
        repository.updateVehicle("vehicle-1", input)
        assertRequest(server.takeRequest(), "PATCH", "/api/v1/garage/vehicles/vehicle-1", expectedBody)
    }

    @Test
    fun `maintenance create and patch preserve reminder id and repeat intervals`() = runTest {
        enqueue(MAINTENANCE_JSON, 201)
        enqueue(MAINTENANCE_JSON)
        val input = GarageMaintenanceEntryInput(
            title = "Замена масла",
            performedOn = "2024-01-02",
            odometerKm = 248500,
            costMinor = null,
            notes = "Масло и фильтр",
            reminderId = null,
            repeatEveryKm = 10000,
            repeatEveryMonths = 12,
        )
        val createBody = """
            {
              "title":"Замена масла",
              "performed_on":"2024-01-02",
              "odometer_km":248500,
              "cost_minor":null,
              "notes":"Масло и фильтр",
              "reminder_id":null,
              "repeat_every_km":10000,
              "repeat_every_months":12
            }
        """.trimIndent()

        repository.createMaintenanceEntry("vehicle-1", input)
        assertRequest(
            server.takeRequest(),
            "POST",
            "/api/v1/garage/vehicles/vehicle-1/entries",
            createBody,
        )

        val updateInput = input.copy(reminderId = "reminder-1", costMinor = 18000)
        repository.updateMaintenanceEntry("entry-1", updateInput)
        val update = server.takeRequest()
        assertEquals("PATCH", update.method)
        assertEquals("/api/v1/garage/entries/entry-1", update.path)
        val body = json.parseToJsonElement(update.body.readUtf8())
        assertEquals("reminder-1", body.jsonObjectValue("reminder_id"))
        assertEquals(18000L, body.jsonObjectValue("cost_minor"))
    }

    @Test
    fun `fuel create and patch include liters full tank station notes and cost`() = runTest {
        enqueue(FUEL_JSON, 201)
        enqueue(FUEL_JSON)
        val input = GarageFuelEntryInput(
            fueledOn = "2024-01-03",
            odometerKm = 248600,
            liters = 42.5,
            costMinor = 10500,
            fullTank = false,
            station = "АЗС",
            notes = "95",
        )
        val expectedBody = """
            {
              "fueled_on":"2024-01-03",
              "odometer_km":248600,
              "liters":42.5,
              "cost_minor":10500,
              "full_tank":false,
              "station":"АЗС",
              "notes":"95"
            }
        """.trimIndent()

        repository.createFuelEntry("vehicle-1", input)
        assertRequest(
            server.takeRequest(),
            "POST",
            "/api/v1/garage/vehicles/vehicle-1/fuel-entries",
            expectedBody,
        )
        repository.updateFuelEntry("fuel-1", input)
        assertRequest(
            server.takeRequest(),
            "PATCH",
            "/api/v1/garage/fuel-entries/fuel-1",
            expectedBody,
        )
    }

    @Test
    fun `reminder update is the only standalone reminder request`() = runTest {
        enqueue(REMINDER_JSON)
        val input = GarageMaintenanceReminderInput(
            title = "Замена масла",
            repeatEveryKm = 10000,
            repeatEveryMonths = null,
            isActive = false,
        )

        repository.updateReminder("reminder-1", input)

        assertRequest(
            server.takeRequest(),
            "PATCH",
            "/api/v1/garage/reminders/reminder-1",
            """
                {
                  "title":"Замена масла",
                  "repeat_every_km":10000,
                  "repeat_every_months":null,
                  "is_active":false
                }
            """.trimIndent(),
        )
    }

    private fun enqueue(body: String, status: Int = 200) {
        server.enqueue(
            MockResponse()
                .setResponseCode(status)
                .setHeader("Content-Type", "application/json")
                .setBody(body),
        )
    }

    private fun assertRequest(
        request: RecordedRequest,
        method: String,
        path: String,
        expectedBody: String? = null,
    ) {
        assertEquals(method, request.method)
        assertEquals(path, request.path)
        if (expectedBody != null) {
            assertEquals(
                json.parseToJsonElement(expectedBody),
                json.parseToJsonElement(request.body.readUtf8()),
            )
        }
    }

    private fun JsonElement.jsonObjectValue(key: String): Any? {
        val primitive = jsonObject.getValue(key) as? JsonPrimitive
        return when {
            primitive == null -> null
            primitive.isString -> primitive.content
            primitive.content == "null" -> null
            else -> primitive.content.toLongOrNull() ?: primitive.content
        }
    }

    private companion object {
        const val VEHICLE_JSON = """
            {
              "id":"vehicle-1",
              "make":"Volkswagen",
              "model":"Passat B3",
              "model_year":null,
              "license_plate":"1234 AB-7",
              "current_odometer_km":248500,
              "notes":"",
              "entries_count":2,
              "total_cost_minor":9000000000,
              "currency":"PLN",
              "created_at":"2024-01-01T10:00:00Z",
              "updated_at":"2024-01-02T10:00:00Z"
            }
        """
        const val VEHICLE_LIST_JSON = """
            {"items":[$VEHICLE_JSON],"total_cost_minor":9000000000,"currency":"PLN"}
        """
        const val MAINTENANCE_JSON = """
            {
              "id":"entry-1",
              "vehicle_id":"vehicle-1",
              "reminder_id":"reminder-1",
              "title":"Замена масла",
              "performed_on":"2024-01-02",
              "odometer_km":248500,
              "cost_minor":null,
              "currency":"PLN",
              "notes":"",
              "created_at":"2024-01-02T10:00:00Z",
              "updated_at":"2024-01-02T10:00:00Z"
            }
        """
        const val REMINDER_JSON = """
            {
              "id":"reminder-1",
              "vehicle_id":"vehicle-1",
              "title":"Замена масла",
              "repeat_every_km":10000,
              "repeat_every_months":null,
              "is_active":false,
              "last_performed_on":null,
              "last_odometer_km":null,
              "next_due_date":null,
              "next_due_odometer_km":null,
              "remaining_km":null,
              "is_overdue":false,
              "created_at":"2024-01-02T10:00:00Z",
              "updated_at":"2024-01-02T10:00:00Z"
            }
        """
        const val FUEL_JSON = """
            {
              "id":"fuel-1",
              "vehicle_id":"vehicle-1",
              "fueled_on":"2024-01-03",
              "odometer_km":248600,
              "liters":42.5,
              "cost_minor":10500,
              "currency":"PLN",
              "full_tank":false,
              "station":"АЗС",
              "notes":"95",
              "distance_from_previous_full_km":null,
              "consumption_l_100km":null,
              "created_at":"2024-01-03T10:00:00Z",
              "updated_at":"2024-01-03T10:00:00Z"
            }
        """
        const val DETAIL_JSON = """
            {
              "id":"vehicle-1",
              "make":"Volkswagen",
              "model":"Passat B3",
              "model_year":null,
              "license_plate":"1234 AB-7",
              "current_odometer_km":248500,
              "notes":"",
              "entries_count":2,
              "total_cost_minor":9000000000,
              "currency":"PLN",
              "created_at":"2024-01-01T10:00:00Z",
              "updated_at":"2024-01-02T10:00:00Z",
              "entries":[$MAINTENANCE_JSON],
              "reminders":[$REMINDER_JSON],
              "fuel_entries":[$FUEL_JSON],
              "fuel_stats":{
                "total_liters":42.5,
                "total_cost_minor":10500,
                "currency":"PLN",
                "tracked_distance_km":0,
                "latest_consumption_l_100km":null,
                "average_consumption_l_100km":null
              }
            }
        """
    }
}
