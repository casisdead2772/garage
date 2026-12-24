package by.pasat.android.feature.catalog

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ServiceTagDto(
    @SerialName("kind") val kind: String = "specialization",
    @SerialName("slug") val slug: String,
    @SerialName("name_ru") val nameRu: String,
    @SerialName("level") val level: String? = null,
)

@Serializable
data class WorkDto(
    @SerialName("id") val id: String,
    @SerialName("slug") val slug: String,
    @SerialName("name_ru") val nameRu: String,
    @SerialName("level") val level: String,
)

@Serializable
data class ServiceOfferDto(
    @SerialName("id") val id: String,
    @SerialName("name") val name: String,
    @SerialName("description") val description: String = "",
    @SerialName("duration_minutes") val durationMinutes: Int,
    @SerialName("price_kind") val priceKind: String = "unknown",
    @SerialName("price_minor") val priceMinor: Long? = null,
    @SerialName("price_to_minor") val priceToMinor: Long? = null,
    @SerialName("price_includes") val priceIncludes: String = "labor",
    @SerialName("price_conditions") val priceConditions: String = "",
    @SerialName("work") val work: WorkDto? = null,
)

@Serializable
data class AutoServicePointDto(
    @SerialName("id") val id: String,
    @SerialName("name") val name: String,
    @SerialName("name_ru") val nameRu: String? = null,
    @SerialName("category") val category: String,
    @SerialName("phone") val phone: String? = null,
    @SerialName("address") val address: String? = null,
    @SerialName("city") val city: String? = null,
    @SerialName("latitude") val latitude: Double,
    @SerialName("longitude") val longitude: Double,
    @SerialName("website") val website: String? = null,
    @SerialName("opening_hours") val openingHours: String? = null,
    @SerialName("description") val description: String? = null,
    @SerialName("brand") val brand: String? = null,
    @SerialName("image_url") val imageUrl: String? = null,
    @SerialName("time_zone") val timeZone: String,
    @SerialName("price_category") val priceCategory: String? = null,
    @SerialName("booking_mode") val bookingMode: String,
    @SerialName("claim_status") val claimStatus: String,
    @SerialName("verification_status") val verificationStatus: String,
    @SerialName("quality_flags") val qualityFlags: List<String> = emptyList(),
    @SerialName("tags") val tags: List<ServiceTagDto>,
    @SerialName("services") val services: List<ServiceOfferDto> = emptyList(),
    @SerialName("source_url") val sourceUrl: String? = null,
    @SerialName("source_attribution") val sourceAttribution: String? = null,
)

@Serializable
data class AutoServicePointListDto(
    @SerialName("items") val items: List<AutoServicePointDto>,
    @SerialName("total") val total: Int,
    @SerialName("next_cursor") val nextCursor: String?,
)

enum class CatalogCategory(val apiValue: String) {
    CAR_REPAIR("car_repair"),
    CAR_WASH("car_wash"),
    TYRES("tyres"),
    VEHICLE_INSPECTION("vehicle_inspection"),
    CAR_DETAILING("car_detailing"),
}

enum class CatalogPriceCategory(val apiValue: String) {
    ECONOMY("economy"),
    MEDIUM("medium"),
    PREMIUM("premium"),
}

data class CatalogQuery(
    val q: String? = null,
    val categories: Set<CatalogCategory> = emptySet(),
    val priceCategory: CatalogPriceCategory? = null,
    val openNow: Boolean = false,
    val hasPhone: Boolean = false,
    val hasWebsite: Boolean = false,
    val hasAddress: Boolean = false,
    val excludeDuplicates: Boolean = false,
    val cursor: String? = null,
    val limit: Int = DEFAULT_PAGE_SIZE,
) {
    init {
        require(q == null || q.length <= MAX_QUERY_LENGTH)
        require(limit in 1..MAX_PAGE_SIZE)
    }

    companion object {
        const val DEFAULT_PAGE_SIZE = 24
        const val MAX_PAGE_SIZE = 1000
        const val MAX_QUERY_LENGTH = 200
    }
}
