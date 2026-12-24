package by.pasat.android.feature.catalog

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class CatalogDtoTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun `required fields and absent optional fields follow contract`() {
        val service = json.decodeFromString<AutoServicePointDto>(
            serviceJson().removeSuffix("}") + ",\"future_field\":\"ignored\"}",
        )

        assertEquals(FIRST_SERVICE_ID, service.id)
        assertEquals("Автосервис", service.name)
        assertEquals("car_repair", service.category)
        assertEquals("UTC", service.timeZone)
        assertTrue(service.tags.isEmpty())
        assertTrue(service.qualityFlags.isEmpty())
        assertNull(service.nameRu)
        assertNull(service.phone)
        assertNull(service.address)
        assertNull(service.website)
        assertNull(service.openingHours)
        assertNull(service.description)
        assertNull(service.priceCategory)
        assertNull(service.sourceUrl)
    }

    @Test
    fun `all snake case fields and nullable cursor are decoded`() {
        val response = json.decodeFromString<AutoServicePointListDto>(
            """
            {
              "items": [{
                "id": "$FIRST_SERVICE_ID",
                "name": "Service",
                "name_ru": "Сервис",
                "category": "car_wash",
                "phone": "+48501112233",
                "address": "Главная, 1",
                "city": "Город",
                "latitude": 53.9,
                "longitude": 27.56,
                "website": "https://example.com",
                "opening_hours": "Пн-Пт 09:00-18:00",
                "description": "Описание",
                "brand": "Brand",
                "image_url": "https://example.com/image.jpg",
                "time_zone": "UTC",
                "price_category": "economy",
                "booking_mode": "none",
                "claim_status": "claimed",
                "verification_status": "verified",
                "quality_flags": ["possible_duplicate"],
                "tags": [{"slug": "wash", "name_ru": "Мойка"}],
                "source_url": "https://source.example.com",
                "source_attribution": "Source"
              }],
              "total": 1,
              "next_cursor": null
            }
            """.trimIndent(),
        )

        val service = response.items.single()
        assertEquals("Сервис", service.nameRu)
        assertEquals("Главная, 1", service.address)
        assertEquals("Пн-Пт 09:00-18:00", service.openingHours)
        assertEquals("economy", service.priceCategory)
        assertEquals(listOf("possible_duplicate"), service.qualityFlags)
        assertEquals("wash", service.tags.single().slug)
        assertEquals("Мойка", service.tags.single().nameRu)
        assertNull(service.tags.single().level)
        assertEquals("Source", service.sourceAttribution)
        assertEquals(1, response.total)
        assertNull(response.nextCursor)
    }

    @Test
    fun `service offers and all price formats follow public contract`() {
        val service = json.decodeFromString<AutoServicePointDto>(
            serviceJson().removeSuffix("}") + """,
              "services": [{
                "id": "00000000-0000-0000-0000-000000000010",
                "name": "Замена колодок",
                "description": "Передняя ось",
                "duration_minutes": 90,
                "price_kind": "range",
                "price_minor": 12050,
                "price_to_minor": 18000,
                "price_includes": "labor",
                "price_conditions": "Зависит от крепежа"
              }]
            }
            """.trimIndent(),
        )

        val offer = service.services.single()
        assertNull(offer.work)
        assertEquals(90, offer.durationMinutes)
        assertEquals(12050L, offer.priceMinor)
        assertEquals("1 ч 30 мин", formatServiceOfferDuration(offer.durationMinutes))
        assertEquals("120,50–180 PLN", formatServiceOfferPrice(offer, "уточняется"))
        assertEquals("от 120,50 PLN", formatServiceOfferPrice(offer.copy(priceKind = "from", priceToMinor = null), "уточняется"))
        assertEquals("120,50 PLN", formatServiceOfferPrice(offer.copy(priceKind = "exact", priceToMinor = null), "уточняется"))
        assertEquals("уточняется", formatServiceOfferPrice(offer.copy(priceKind = "unknown", priceMinor = null, priceToMinor = null), "уточняется"))
        assertEquals("1\u00a0234\u00a0567,89 PLN", formatMoney(123456789))
    }

    @Test
    fun `global work levels and offer work are decoded`() {
        val service = json.decodeFromString<AutoServicePointDto>(
            serviceJson()
                .replace(
                    "\"tags\": []",
                    """
                    "tags": [
                      {"slug": "diagnostics", "name_ru": "Диагностика", "level": "basic"},
                      {"slug": "engine-repair", "name_ru": "Ремонт двигателя", "level": "specialized"},
                      {"kind": "vehicle_make", "slug": "audi", "name_ru": "Audi", "level": null}
                    ]
                    """.trimIndent(),
                )
                .removeSuffix("}") + """,
              "services": [{
                "id": "00000000-0000-0000-0000-000000000010",
                "work": {
                  "id": "00000000-0000-0000-0000-000000000020",
                  "slug": "engine-repair",
                  "name_ru": "Ремонт двигателя",
                  "level": "specialized"
                },
                "name": "Ремонт двигателя",
                "duration_minutes": 240,
                "price_kind": "unknown",
                "price_source_type": "external_url",
                "price_source_attribution": "Прайс сервиса"
              }]
            }
            """.trimIndent(),
        )

        assertEquals(listOf("basic", "specialized", null), service.tags.map { it.level })
        val work = requireNotNull(service.services.single().work)
        assertEquals("00000000-0000-0000-0000-000000000020", work.id)
        assertEquals("engine-repair", work.slug)
        assertEquals("Ремонт двигателя", work.nameRu)
        assertEquals("specialized", work.level)
    }
}
