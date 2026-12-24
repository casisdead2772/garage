package by.pasat.android.feature.catalog

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory

@OptIn(ExperimentalCoroutinesApi::class)
class CatalogViewModelTest {
    private lateinit var server: MockWebServer
    private lateinit var repository: CatalogRepository

    @Before
    fun setUp() {
        Dispatchers.setMain(StandardTestDispatcher())
        server = MockWebServer()
        server.start()
        repository = CatalogRepository(
            Retrofit.Builder()
                .baseUrl(server.url("/"))
                .addConverterFactory(
                    Json { ignoreUnknownKeys = true }
                        .asConverterFactory("application/json".toMediaType()),
                )
                .build(),
        )
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
        server.shutdown()
    }

    @Test
    fun `search is debounced and only latest query is requested`() = runTest {
        server.enqueue(MockResponse().setBody(listJson(items = emptyList())))
        server.enqueue(MockResponse().setBody(listJson(items = emptyList())))
        val viewModel = CatalogViewModel(repository)
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoading }

        viewModel.onQueryChange("а")
        advanceTimeBy(200)
        viewModel.onQueryChange("авто")
        advanceTimeBy(349)
        runCurrent()
        assertEquals(1, server.requestCount)

        advanceTimeBy(1)
        runCurrent()

        val request = server.nextRequest()
        viewModel.uiState.first { !it.isLoading }
        assertEquals("авто", request.requestUrl!!.queryParameter("q"))
        assertNullCursor(request.requestUrl!!.queryParameter("cursor"))
        assertFalse(viewModel.uiState.value.isLoading)
    }

    @Test
    fun `filter change resets cursor and starts immediate reload`() = runTest {
        server.enqueue(MockResponse().setBody(listJson(items = emptyList())))
        server.enqueue(MockResponse().setBody(listJson(items = emptyList())))
        val viewModel = CatalogViewModel(repository)
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoading }

        viewModel.onCategoryToggle(CatalogCategory.CAR_REPAIR)
        runCurrent()

        val request = server.nextRequest()
        viewModel.uiState.first { !it.isLoading }
        assertEquals(listOf("car_repair"), request.requestUrl!!.queryParameterValues("category"))
        assertNullCursor(request.requestUrl!!.queryParameter("cursor"))
        assertEquals(setOf(CatalogCategory.CAR_REPAIR), viewModel.uiState.value.selectedCategories)
    }

    @Test
    fun `price and open now filters reload reset cursor and persist on next page`() = runTest {
        server.enqueue(MockResponse().setBody(listJson(items = emptyList())))
        server.enqueue(
            MockResponse().setBody(
                listJson(items = listOf(serviceJson()), nextCursor = FIRST_SERVICE_ID),
            ),
        )
        server.enqueue(
            MockResponse().setBody(
                listJson(items = listOf(serviceJson(id = SECOND_SERVICE_ID, name = "Второй"))),
            ),
        )
        server.enqueue(MockResponse().setBody(listJson(items = emptyList())))
        val viewModel = CatalogViewModel(repository)
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoading }

        viewModel.onPriceCategoryChange(CatalogPriceCategory.PREMIUM)
        viewModel.onOpenNowChange(true)
        runCurrent()

        val filteredRequest = server.nextRequest()
        viewModel.uiState.first { !it.isLoading }
        assertEquals("premium", filteredRequest.requestUrl!!.queryParameter("price_category"))
        assertEquals("true", filteredRequest.requestUrl!!.queryParameter("open_now"))
        assertNullCursor(filteredRequest.requestUrl!!.queryParameter("cursor"))
        assertEquals(CatalogPriceCategory.PREMIUM, viewModel.uiState.value.priceCategory)
        assertTrue(viewModel.uiState.value.openNow)

        viewModel.loadNextPage()
        runCurrent()

        val nextPageRequest = server.nextRequest()
        viewModel.uiState.first { !it.isLoadingMore }
        assertEquals("premium", nextPageRequest.requestUrl!!.queryParameter("price_category"))
        assertEquals("true", nextPageRequest.requestUrl!!.queryParameter("open_now"))
        assertEquals(FIRST_SERVICE_ID, nextPageRequest.requestUrl!!.queryParameter("cursor"))
        assertEquals(
            listOf(FIRST_SERVICE_ID, SECOND_SERVICE_ID),
            viewModel.uiState.value.services.map(AutoServicePointDto::id),
        )

        viewModel.onPriceCategoryChange(null)
        viewModel.onOpenNowChange(false)
        runCurrent()

        val resetRequest = server.nextRequest()
        viewModel.uiState.first { !it.isLoading }
        assertEquals(null, resetRequest.requestUrl!!.queryParameter("price_category"))
        assertEquals("false", resetRequest.requestUrl!!.queryParameter("open_now"))
        assertNullCursor(resetRequest.requestUrl!!.queryParameter("cursor"))
        assertEquals(null, viewModel.uiState.value.priceCategory)
        assertFalse(viewModel.uiState.value.openNow)
    }

    @Test
    fun `next page uses cursor and removes duplicate ids`() = runTest {
        server.enqueue(
            MockResponse().setBody(
                listJson(
                    items = listOf(serviceJson()),
                    total = 2,
                    nextCursor = FIRST_SERVICE_ID,
                ),
            ),
        )
        server.enqueue(
            MockResponse().setBody(
                listJson(
                    items = listOf(
                        serviceJson(),
                        serviceJson(id = SECOND_SERVICE_ID, name = "Второй"),
                    ),
                    total = 2,
                ),
            ),
        )
        val viewModel = CatalogViewModel(repository)
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoading }

        viewModel.loadNextPage()
        runCurrent()

        val request = server.nextRequest()
        viewModel.uiState.first { !it.isLoadingMore }
        assertEquals(FIRST_SERVICE_ID, request.requestUrl!!.queryParameter("cursor"))
        assertEquals(
            listOf(FIRST_SERVICE_ID, SECOND_SERVICE_ID),
            viewModel.uiState.value.services.map(AutoServicePointDto::id),
        )
        assertEquals(null, viewModel.uiState.value.nextCursor)
        assertFalse(viewModel.uiState.value.hasLoadMoreError)
    }

    @Test
    fun `next page error keeps items and retry succeeds`() = runTest {
        server.enqueue(
            MockResponse().setBody(
                listJson(items = listOf(serviceJson()), nextCursor = FIRST_SERVICE_ID),
            ),
        )
        server.enqueue(MockResponse().setResponseCode(500))
        val viewModel = CatalogViewModel(repository)
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoading }

        viewModel.loadNextPage()
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoadingMore }

        assertTrue(viewModel.uiState.value.hasLoadMoreError)
        assertEquals(listOf(FIRST_SERVICE_ID), viewModel.uiState.value.services.map { it.id })

        server.enqueue(MockResponse().setBody(listJson(items = listOf(serviceJson()))))
        viewModel.loadNextPage()
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoadingMore }

        assertFalse(viewModel.uiState.value.hasLoadMoreError)
        assertEquals(listOf(FIRST_SERVICE_ID), viewModel.uiState.value.services.map { it.id })
    }

    private fun assertNullCursor(cursor: String?) {
        assertEquals(null, cursor)
    }
}
