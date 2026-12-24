package by.pasat.android.feature.catalog

import java.util.concurrent.TimeUnit
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest

internal const val FIRST_SERVICE_ID = "00000000-0000-0000-0000-000000000001"
internal const val SECOND_SERVICE_ID = "00000000-0000-0000-0000-000000000002"

internal fun MockWebServer.nextRequest(): RecordedRequest =
    requireNotNull(takeRequest(5, TimeUnit.SECONDS)) { "Timed out waiting for HTTP request" }

internal fun serviceJson(
    id: String = FIRST_SERVICE_ID,
    name: String = "Автосервис",
): String =
    """
    {
      "id": "$id",
      "name": "$name",
      "category": "car_repair",
      "latitude": 53.9006,
      "longitude": 27.5590,
      "time_zone": "UTC",
      "booking_mode": "none",
      "claim_status": "unclaimed",
      "verification_status": "unverified",
      "tags": []
    }
    """.trimIndent()

internal fun listJson(
    items: List<String>,
    total: Int = items.size,
    nextCursor: String? = null,
): String =
    """
    {
      "items": [${items.joinToString(",")}],
      "total": $total,
      "next_cursor": ${nextCursor?.let { "\"$it\"" } ?: "null"}
    }
    """.trimIndent()
