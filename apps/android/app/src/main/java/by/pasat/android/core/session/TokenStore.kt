package by.pasat.android.core.session

data class SessionTokens(
    val accessToken: String,
    val refreshToken: String,
)

interface TokenStore {
    suspend fun getTokens(): SessionTokens?
    suspend fun saveTokens(tokens: SessionTokens)
    suspend fun clearTokens()
}
