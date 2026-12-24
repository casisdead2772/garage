package by.pasat.android.core.network

import by.pasat.android.core.session.SessionManager
import kotlinx.coroutines.runBlocking
import okhttp3.Interceptor
import okhttp3.Response

class AuthorizationInterceptor(
    private val sessionManager: SessionManager,
) : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response {
        val request = chain.request()
        if (!ApiRequestPolicy.requiresAuthentication(request)) {
            return chain.proceed(request)
        }

        val accessToken = runBlocking { sessionManager.getTokens() }?.accessToken
        val authorizedRequest = if (accessToken == null) {
            request
        } else {
            request.newBuilder()
                .header(AUTHORIZATION_HEADER, "Bearer $accessToken")
                .build()
        }
        return chain.proceed(authorizedRequest)
    }

    internal companion object {
        const val AUTHORIZATION_HEADER = "Authorization"
    }
}
