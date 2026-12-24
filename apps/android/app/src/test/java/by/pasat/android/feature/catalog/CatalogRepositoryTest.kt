package by.pasat.android.feature.catalog

import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory

class CatalogRepositoryTest {
    private lateinit var server: MockWebServer
    private lateinit var repository: CatalogRepository

    @Before
    fun setUp() {
        server = MockWebServer()
        server.start()
        val json = Json { ignoreUnknownKeys = true }
        repository = CatalogRepository(
            Retrofit.Builder()
                .baseUrl(server.url("/"))
                .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
                .build(),
        )
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    @Test
    fun `list sends repeated categories filters cursor and limit`() = runTest {
        server.enqueue(
            MockResponse().setBody(listJson(items = listOf(serviceJson()), nextCursor = SECOND_SERVICE_ID)),
        )

        val response = repository.list(
            CatalogQuery(
                q = "  мойка  ",
                categories = linkedSetOf(CatalogCategory.CAR_WASH, CatalogCategory.TYRES),
                priceCategory = CatalogPriceCategory.MEDIUM,
                openNow = true,
                hasPhone = true,
                hasWebsite = true,
                hasAddress = true,
                excludeDuplicates = true,
                cursor = FIRST_SERVICE_ID,
                limit = 24,
            ),
        )

        val url = server.nextRequest().requestUrl!!
        assertEquals("/api/v1/auto-service-points", url.encodedPath)
        assertEquals("мойка", url.queryParameter("q"))
        assertEquals(listOf("car_wash", "tyres"), url.queryParameterValues("category"))
        assertEquals("medium", url.queryParameter("price_category"))
        assertEquals("true", url.queryParameter("open_now"))
        assertEquals("true", url.queryParameter("has_phone"))
        assertEquals("true", url.queryParameter("has_website"))
        assertEquals("true", url.queryParameter("has_address"))
        assertEquals("true", url.queryParameter("exclude_duplicates"))
        assertEquals(FIRST_SERVICE_ID, url.queryParameter("cursor"))
        assertEquals("24", url.queryParameter("limit"))
        assertEquals(FIRST_SERVICE_ID, response.items.single().id)
        assertEquals(SECOND_SERVICE_ID, response.nextCursor)
    }

    @Test
    fun `blank query and empty categories are omitted`() = runTest {
        server.enqueue(MockResponse().setBody(listJson(items = emptyList())))

        repository.list(CatalogQuery(q = "   "))

        val url = server.nextRequest().requestUrl!!
        assertNull(url.queryParameter("q"))
        assertTrue(url.queryParameterValues("category").isEmpty())
        assertNull(url.queryParameter("price_category"))
        assertEquals("false", url.queryParameter("open_now"))
        assertEquals("false", url.queryParameter("has_phone"))
        assertEquals(CatalogQuery.DEFAULT_PAGE_SIZE.toString(), url.queryParameter("limit"))
    }

    @Test
    fun `get requests service by id and decodes response`() = runTest {
        server.enqueue(MockResponse().setBody(serviceJson(id = SECOND_SERVICE_ID, name = "Детали")))

        val service = repository.get(SECOND_SERVICE_ID)

        val request = server.nextRequest()
        assertEquals("GET", request.method)
        assertEquals("/api/v1/auto-service-points/$SECOND_SERVICE_ID", request.path)
        assertEquals(SECOND_SERVICE_ID, service.id)
        assertEquals("Детали", service.name)
    }
}
