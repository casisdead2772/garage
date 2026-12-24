package by.pasat.android.core.network

import by.pasat.android.core.session.SessionManager
import by.pasat.android.core.session.SessionTokens
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import okhttp3.Authenticator
import okhttp3.Request
import okhttp3.Response
import okhttp3.Route
import retrofit2.HttpException

class TokenAuthenticator(
    private val sessionManager: SessionManager,
    private val authApi: Lazy<AuthApi>,
) : Authenticator {
    private val refreshMutex = Mutex()

    override fun authenticate(route: Route?, response: Response): Request? {
        if (!ApiRequestPolicy.requiresAuthentication(response.request) || responseCount(response) >= 2) {
            return null
        }

        val failedAccessToken = response.request.header(AuthorizationInterceptor.AUTHORIZATION_HEADER)
            ?.removePrefix("Bearer ")

        return runBlocking {
            refreshMutex.withLock {
                val tokens = sessionManager.getTokens()
                if (tokens == null) {
                    sessionManager.clearSession()
                    return@withLock null
                }

                if (failedAccessToken != null && tokens.accessToken != failedAccessToken) {
                    return@withLock response.request.withAccessToken(tokens.accessToken)
                }

                try {
                    val refreshed = authApi.value.refreshSession(RefreshRequest(tokens.refreshToken))
                    val rotatedTokens = SessionTokens(
                        accessToken = refreshed.accessToken,
                        refreshToken = refreshed.refreshToken,
                    )
                    sessionManager.saveSession(rotatedTokens)
                    response.request.withAccessToken(rotatedTokens.accessToken)
                } catch (cancelled: CancellationException) {
                    throw cancelled
                } catch (exception: HttpException) {
                    if (exception.code() == 401) {
                        try {
                            sessionManager.clearSession()
                        } catch (_: Exception) {
                        }
                    }
                    null
                } catch (_: Exception) {
                    null
                }
            }
        }
    }

    private fun Request.withAccessToken(accessToken: String): Request = newBuilder()
        .header(AuthorizationInterceptor.AUTHORIZATION_HEADER, "Bearer $accessToken")
        .build()

    private fun responseCount(response: Response): Int {
        var count = 1
        var priorResponse = response.priorResponse
        while (priorResponse != null) {
            count++
            priorResponse = priorResponse.priorResponse
        }
        return count
    }
}
