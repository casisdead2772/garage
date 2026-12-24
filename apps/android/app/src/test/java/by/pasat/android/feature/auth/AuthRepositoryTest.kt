package by.pasat.android.feature.auth

import by.pasat.android.core.network.PasatNetwork
import by.pasat.android.core.session.SessionManager
import by.pasat.android.core.session.SessionTokens
import by.pasat.android.core.session.TokenStore
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test

class AuthRepositoryTest {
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
    fun `logout clears local session when server logout fails`() = runTest {
        val store = TestTokenStore(SessionTokens("access", "refresh"))
        val sessionManager = SessionManager(store)
        sessionManager.restoreSession()
        server.enqueue(
            MockResponse()
                .setResponseCode(500)
                .setHeader("Content-Type", "application/json")
                .setBody("""{"error":{"code":"internal_error","message":"Ошибка","request_id":"request-9"}}"""),
        )
        val repository = AuthRepository(
            PasatNetwork(server.url("/").toString(), sessionManager).authApi,
            sessionManager,
        )

        repository.logout()

        assertNull(store.getTokens())
        assertFalse(sessionManager.isAuthenticated.value)
        val request = server.takeRequest(5, TimeUnit.SECONDS)
        assertEquals("/api/v1/auth/logout", request?.path)
        assertNull(request?.getHeader("Authorization"))
        assertEquals(1, server.requestCount)
    }
}

private class TestTokenStore(initialTokens: SessionTokens?) : TokenStore {
    private val mutex = Mutex()
    private var tokens = initialTokens

    override suspend fun getTokens(): SessionTokens? = mutex.withLock { tokens }

    override suspend fun saveTokens(tokens: SessionTokens) = mutex.withLock {
        this.tokens = tokens
    }

    override suspend fun clearTokens() = mutex.withLock {
        tokens = null
    }
}
