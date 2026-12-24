package by.pasat.android.core.network

import by.pasat.android.core.session.SessionManager
import by.pasat.android.core.session.SessionTokens
import by.pasat.android.core.session.TokenStore
import java.util.concurrent.ConcurrentLinkedQueue
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import retrofit2.HttpException

class TokenAuthenticatorTest {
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
    fun `parallel unauthorized requests share refresh and rotated tokens`() = runTest {
        val store = InMemoryTokenStore(SessionTokens("old-access", "old-refresh"))
        val sessionManager = SessionManager(store)
        val refreshCalls = AtomicInteger()
        val oldRequests = CountDownLatch(2)
        val refreshBodies = ConcurrentLinkedQueue<String>()
        val successfulAuthorizations = ConcurrentLinkedQueue<String>()

        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/v1/auth/me" -> when (request.getHeader("Authorization")) {
                    "Bearer old-access" -> {
                        oldRequests.countDown()
                        if (!oldRequests.await(5, TimeUnit.SECONDS)) {
                            throw AssertionError("Requests did not reach the server in parallel")
                        }
                        jsonResponse(401, """{"error":{"code":"unauthorized","message":"Unauthorized","request_id":"request-1"}}""")
                    }

                    "Bearer new-access" -> {
                        successfulAuthorizations.add(request.getHeader("Authorization"))
                        jsonResponse(200, CURRENT_USER_JSON)
                    }

                    else -> jsonResponse(401, UNAUTHORIZED_JSON)
                }

                "/api/v1/auth/refresh" -> {
                    refreshCalls.incrementAndGet()
                    refreshBodies.add(request.body.readUtf8())
                    jsonResponse(200, authResponseJson("new-access", "new-refresh"))
                }

                else -> jsonResponse(404, NOT_FOUND_JSON)
            }
        }
        val api = PasatNetwork(server.url("/").toString(), sessionManager).authApi

        val users = listOf(
            async(Dispatchers.IO) { api.getCurrentUser() },
            async(Dispatchers.IO) { api.getCurrentUser() },
        ).awaitAll()

        assertEquals(listOf("user-1", "user-1"), users.map { it.id })
        assertEquals(1, refreshCalls.get())
        assertEquals(listOf("""{"refresh_token":"old-refresh"}"""), refreshBodies.toList())
        assertEquals(2, successfulAuthorizations.size)
        assertTrue(successfulAuthorizations.all { it == "Bearer new-access" })
        assertEquals(SessionTokens("new-access", "new-refresh"), store.getTokens())
        assertEquals(5, server.requestCount)
    }

    @Test
    fun `failed refresh clears session and does not retry original request`() = runTest {
        val store = InMemoryTokenStore(SessionTokens("old-access", "old-refresh"))
        val sessionManager = SessionManager(store)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/v1/auth/refresh",
                "/api/v1/auth/me",
                -> jsonResponse(401, UNAUTHORIZED_JSON)
                else -> jsonResponse(404, NOT_FOUND_JSON)
            }
        }
        val api = PasatNetwork(server.url("/").toString(), sessionManager).authApi

        try {
            api.getCurrentUser()
            fail("Expected HTTP 401")
        } catch (exception: HttpException) {
            assertEquals(401, exception.code())
        }

        assertNull(store.getTokens())
        assertEquals(2, server.requestCount)
    }

    @Test
    fun `server error during refresh preserves session`() = runTest {
        val store = InMemoryTokenStore(SessionTokens("old-access", "old-refresh"))
        val sessionManager = SessionManager(store)
        sessionManager.restoreSession()
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/v1/auth/refresh" -> jsonResponse(500, INTERNAL_ERROR_JSON)
                "/api/v1/auth/me" -> jsonResponse(401, UNAUTHORIZED_JSON)
                else -> jsonResponse(404, NOT_FOUND_JSON)
            }
        }
        val api = PasatNetwork(server.url("/").toString(), sessionManager).authApi

        try {
            api.getCurrentUser()
            fail("Expected HTTP 401")
        } catch (exception: HttpException) {
            assertEquals(401, exception.code())
        }

        assertEquals(SessionTokens("old-access", "old-refresh"), store.getTokens())
        assertTrue(sessionManager.isAuthenticated.value)
    }

    @Test
    fun `network failure during refresh preserves session`() = runTest {
        val store = InMemoryTokenStore(SessionTokens("old-access", "old-refresh"))
        val sessionManager = SessionManager(store)
        sessionManager.restoreSession()
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/v1/auth/refresh" -> MockResponse()
                    .setSocketPolicy(SocketPolicy.DISCONNECT_AT_START)
                "/api/v1/auth/me" -> jsonResponse(401, UNAUTHORIZED_JSON)
                else -> jsonResponse(404, NOT_FOUND_JSON)
            }
        }
        val api = PasatNetwork(server.url("/").toString(), sessionManager).authApi

        try {
            api.getCurrentUser()
            fail("Expected HTTP 401")
        } catch (exception: HttpException) {
            assertEquals(401, exception.code())
        }

        assertEquals(SessionTokens("old-access", "old-refresh"), store.getTokens())
        assertTrue(sessionManager.isAuthenticated.value)
    }

    @Test
    fun `request is retried at most once after refresh`() = runTest {
        val store = InMemoryTokenStore(SessionTokens("old-access", "old-refresh"))
        val sessionManager = SessionManager(store)
        val refreshCalls = AtomicInteger()
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/v1/auth/refresh" -> {
                    refreshCalls.incrementAndGet()
                    jsonResponse(200, authResponseJson("new-access", "new-refresh"))
                }
                "/api/v1/auth/me" -> jsonResponse(401, UNAUTHORIZED_JSON)
                else -> jsonResponse(404, NOT_FOUND_JSON)
            }
        }
        val api = PasatNetwork(server.url("/").toString(), sessionManager).authApi

        try {
            api.getCurrentUser()
            fail("Expected HTTP 401")
        } catch (exception: HttpException) {
            assertEquals(401, exception.code())
        }

        assertEquals(1, refreshCalls.get())
        assertEquals(3, server.requestCount)
        assertEquals(SessionTokens("new-access", "new-refresh"), store.getTokens())
    }

    @Test
    fun `public auth endpoints neither send bearer nor refresh on unauthorized`() = runTest {
        val store = InMemoryTokenStore(SessionTokens("access", "refresh"))
        val sessionManager = SessionManager(store)
        server.enqueue(jsonResponse(401, UNAUTHORIZED_JSON))
        val api = PasatNetwork(server.url("/").toString(), sessionManager).authApi

        try {
            api.requestOtp(OtpRequest("+48500000001"))
            fail("Expected HTTP 401")
        } catch (exception: HttpException) {
            assertEquals(401, exception.code())
        }

        val request = server.takeRequest(5, TimeUnit.SECONDS)
        assertEquals("/api/v1/auth/otp/request", request?.path)
        assertNull(request?.getHeader("Authorization"))
        assertEquals(1, server.requestCount)
        assertEquals(SessionTokens("access", "refresh"), store.getTokens())
    }
}

private class InMemoryTokenStore(initialTokens: SessionTokens?) : TokenStore {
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

private fun jsonResponse(status: Int, body: String): MockResponse = MockResponse()
    .setResponseCode(status)
    .setHeader("Content-Type", "application/json")
    .setBody(body)

private const val CURRENT_USER_JSON =
    """{"id":"user-1","phone":"+48500000001","display_name":"Pasat User","roles":["client"]}"""
private const val UNAUTHORIZED_JSON =
    """{"error":{"code":"unauthorized","message":"Unauthorized","request_id":"request-1"}}"""
private const val NOT_FOUND_JSON =
    """{"error":{"code":"not_found","message":"Not found","request_id":"request-2"}}"""
private const val INTERNAL_ERROR_JSON =
    """{"error":{"code":"internal_error","message":"Unavailable","request_id":"request-3"}}"""
