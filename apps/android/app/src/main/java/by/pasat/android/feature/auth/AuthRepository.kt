package by.pasat.android.feature.auth

import by.pasat.android.core.network.AuthApi
import by.pasat.android.core.network.OtpAccepted
import by.pasat.android.core.network.OtpRequest
import by.pasat.android.core.network.OtpVerification
import by.pasat.android.core.network.RefreshRequest
import by.pasat.android.core.network.UserDto
import by.pasat.android.core.network.apiCall
import by.pasat.android.core.session.SessionManager
import by.pasat.android.core.session.SessionTokens
import kotlinx.coroutines.CancellationException

class AuthRepository(
    private val authApi: AuthApi,
    val sessionManager: SessionManager,
) {
    suspend fun requestOtp(phone: String): OtpAccepted = apiCall {
        authApi.requestOtp(OtpRequest(phone))
    }

    suspend fun verifyOtp(challengeId: String, code: String): UserDto {
        val response = apiCall {
            authApi.verifyOtp(OtpVerification(challengeId, code))
        }
        sessionManager.saveSession(
            SessionTokens(
                accessToken = response.accessToken,
                refreshToken = response.refreshToken,
            ),
        )
        return response.user
    }

    suspend fun restoreSession(): UserDto? {
        if (!sessionManager.restoreSession()) {
            return null
        }
        return apiCall { authApi.getCurrentUser() }
    }

    suspend fun getCurrentUser(): UserDto = apiCall {
        authApi.getCurrentUser()
    }

    suspend fun logout() {
        try {
            val refreshToken = sessionManager.getTokens()?.refreshToken
            if (refreshToken != null) {
                apiCall { authApi.logout(RefreshRequest(refreshToken)) }
            }
        } catch (exception: CancellationException) {
            throw exception
        } catch (_: Exception) {
        } finally {
            sessionManager.clearSession()
        }
    }
}
