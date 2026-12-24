package by.pasat.android.feature.catalog

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.StandardTestDispatcher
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
class ServiceDetailViewModelTest {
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
    fun `detail exposes error and retry loads service`() = runTest {
        server.enqueue(MockResponse().setResponseCode(404))
        val viewModel = ServiceDetailViewModel(repository, FIRST_SERVICE_ID)
        runCurrent()
        val failedRequest = server.nextRequest()
        viewModel.uiState.first { !it.isLoading }

        assertEquals("/api/v1/auto-service-points/$FIRST_SERVICE_ID", failedRequest.path)
        assertTrue(viewModel.uiState.value.hasError)
        assertFalse(viewModel.uiState.value.isLoading)

        val loadedJson = serviceJson(name = "Загруженный сервис")
            .replace(
                "\"tags\": []",
                "\"tags\": [{\"slug\": \"diagnostics\", \"name_ru\": \"Диагностика\", \"level\": \"basic\"}]",
            )
            .removeSuffix("}") + """,
              "services": [{
                "id": "00000000-0000-0000-0000-000000000010",
                "work": {
                  "id": "00000000-0000-0000-0000-000000000020",
                  "slug": "diagnostics",
                  "name_ru": "Диагностика",
                  "level": "basic"
                },
                "name": "Компьютерная диагностика",
                "duration_minutes": 60,
                "price_kind": "unknown"
              }]
            }
            """.trimIndent()
        server.enqueue(MockResponse().setBody(loadedJson))
        viewModel.reload()
        runCurrent()
        server.nextRequest()
        viewModel.uiState.first { !it.isLoading }

        assertFalse(viewModel.uiState.value.hasError)
        val service = requireNotNull(viewModel.uiState.value.service)
        assertEquals("Загруженный сервис", service.name)
        assertEquals("basic", service.tags.single().level)
        assertEquals("Диагностика", service.services.single().work?.nameRu)
        assertEquals("basic", service.services.single().work?.level)
    }
}
