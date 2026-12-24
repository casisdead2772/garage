package by.pasat.android.feature.auth

import by.pasat.android.core.network.PasatNetwork
import by.pasat.android.core.session.SessionManager
import by.pasat.android.core.session.SessionTokens
import by.pasat.android.core.session.TokenStore
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class AuthViewModelTest {
    private val dispatcher = StandardTestDispatcher()
    private lateinit var server: MockWebServer

    @Before
    fun setUp() {
        Dispatchers.setMain(dispatcher)
        server = MockWebServer()
        server.start()
    }

    @After
    fun tearDown() {
        server.shutdown()
        Dispatchers.resetMain()
    }

    @Test
    fun `cleared session resets account state`() = runTest(dispatcher) {
        val store = ViewModelTokenStore(SessionTokens("access", "refresh"))
        val sessionManager = SessionManager(store)
        sessionManager.restoreSession()
        server.enqueue(
            MockResponse()
                .setHeader("Content-Type", "application/json")
                .setBody(CURRENT_USER_JSON),
        )
        val repository = AuthRepository(
            PasatNetwork(server.url("/").toString(), sessionManager).authApi,
            sessionManager,
        )
        val viewModel = AuthViewModel(repository)
        viewModel.restoreSession()
        runCurrent()
        assertEquals("/api/v1/auth/me", server.takeRequest(5, TimeUnit.SECONDS)?.path)
        val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(5)
        while (viewModel.uiState.value.stage != AuthStage.ACCOUNT && System.nanoTime() < deadline) {
            runCurrent()
            Thread.sleep(10)
        }
        assertEquals(AuthStage.ACCOUNT, viewModel.uiState.value.stage)

        sessionManager.clearSession()
        advanceUntilIdle()

        assertEquals(AuthStage.PHONE, viewModel.uiState.value.stage)
        assertNull(viewModel.uiState.value.user)
    }

    private companion object {
        const val CURRENT_USER_JSON =
            """{"id":"user-1","phone":"+48500000001","display_name":"Pasat User","roles":["client"]}"""
    }
}

private class ViewModelTokenStore(initialTokens: SessionTokens?) : TokenStore {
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
