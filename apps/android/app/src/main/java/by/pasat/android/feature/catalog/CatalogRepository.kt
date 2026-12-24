package by.pasat.android.feature.catalog

import retrofit2.Retrofit

class CatalogRepository(retrofit: Retrofit) {
    private val api = retrofit.create(CatalogApi::class.java)

    suspend fun list(query: CatalogQuery = CatalogQuery()): AutoServicePointListDto =
        api.listAutoServicePoints(
            q = query.q?.trim()?.takeIf(String::isNotEmpty),
            categories = query.categories
                .map(CatalogCategory::apiValue)
                .takeIf(List<String>::isNotEmpty),
            priceCategory = query.priceCategory?.apiValue,
            openNow = query.openNow,
            hasPhone = query.hasPhone,
            hasWebsite = query.hasWebsite,
            hasAddress = query.hasAddress,
            excludeDuplicates = query.excludeDuplicates,
            cursor = query.cursor,
            limit = query.limit,
        )

    suspend fun get(id: String): AutoServicePointDto {
        require(id.isNotBlank())
        return api.getAutoServicePoint(id)
    }
}
