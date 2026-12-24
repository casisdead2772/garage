package by.pasat.android.core.network

import by.pasat.android.feature.auth.AuthRepository
import by.pasat.android.core.session.SessionManager
import by.pasat.android.core.session.SessionTokens
import by.pasat.android.core.session.TokenStore
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test

class ApiErrorTest {
    private lateinit var server: MockWebServer

    @Before
    fun setUp() {
        server = MockWebServer()
        server.start()
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    @Test
    fun `error response becomes safe structured api exception`() = runTest {
        server.enqueue(
            MockResponse()
                .setResponseCode(400)
                .setHeader("Content-Type", "application/json")
                .setBody(
                    """{"error":{"code":"invalid_phone","message":"Проверьте номер телефона.","request_id":"request-7"}}""",
                ),
        )
        val sessionManager = SessionManager(EmptyTokenStore)
        val repository = AuthRepository(
            PasatNetwork(server.url("/").toString(), sessionManager).authApi,
            sessionManager,
        )

        try {
            repository.requestOtp("+48500000001")
            fail("Expected ApiException")
        } catch (exception: ApiException) {
            assertEquals(400, exception.httpStatus)
            assertEquals("invalid_phone", exception.code)
            assertEquals("request-7", exception.requestId)
            assertEquals("Проверьте номер телефона.", exception.message)
        }
    }
}

private object EmptyTokenStore : TokenStore {
    override suspend fun getTokens(): SessionTokens? = null
    override suspend fun saveTokens(tokens: SessionTokens) = Unit
    override suspend fun clearTokens() = Unit
}
