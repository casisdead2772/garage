package by.pasat.android.core.session

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

class SessionManager(
    private val tokenStore: TokenStore,
) {
    private val _isAuthenticated = MutableStateFlow(false)
    val isAuthenticated: StateFlow<Boolean> = _isAuthenticated.asStateFlow()

    suspend fun restoreSession(): Boolean {
        val restored = tokenStore.getTokens() != null
        _isAuthenticated.value = restored
        return restored
    }

    suspend fun getTokens(): SessionTokens? {
        val tokens = tokenStore.getTokens()
        if (tokens == null) {
            _isAuthenticated.value = false
        }
        return tokens
    }

    suspend fun saveSession(tokens: SessionTokens) {
        tokenStore.saveTokens(tokens)
        _isAuthenticated.value = true
    }

    suspend fun clearSession() {
        try {
            tokenStore.clearTokens()
        } finally {
            _isAuthenticated.value = false
        }
    }
}
