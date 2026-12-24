package by.pasat.android.feature.catalog

import retrofit2.http.GET
import retrofit2.http.Path
import retrofit2.http.Query

interface CatalogApi {
    @GET("api/v1/auto-service-points")
    suspend fun listAutoServicePoints(
        @Query("q") q: String? = null,
        @Query("category") categories: List<String>? = null,
        @Query("price_category") priceCategory: String? = null,
        @Query("open_now") openNow: Boolean = false,
        @Query("has_phone") hasPhone: Boolean = false,
        @Query("has_website") hasWebsite: Boolean = false,
        @Query("has_address") hasAddress: Boolean = false,
        @Query("exclude_duplicates") excludeDuplicates: Boolean = false,
        @Query("cursor") cursor: String? = null,
        @Query("limit") limit: Int = CatalogQuery.DEFAULT_PAGE_SIZE,
    ): AutoServicePointListDto

    @GET("api/v1/auto-service-points/{id}")
    suspend fun getAutoServicePoint(
        @Path("id") id: String,
    ): AutoServicePointDto
}
