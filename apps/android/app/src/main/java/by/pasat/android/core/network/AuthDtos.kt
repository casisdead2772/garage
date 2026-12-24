package by.pasat.android.core.network

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class OtpRequest(
    @SerialName("phone") val phone: String,
)

@Serializable
data class OtpAccepted(
    @SerialName("status") val status: String,
    @SerialName("challenge_id") val challengeId: String,
    @SerialName("test_code") val testCode: String? = null,
)

@Serializable
data class OtpVerification(
    @SerialName("challenge_id") val challengeId: String,
    @SerialName("code") val code: String,
)

@Serializable
data class RefreshRequest(
    @SerialName("refresh_token") val refreshToken: String,
)

@Serializable
data class UserDto(
    @SerialName("id") val id: String,
    @SerialName("phone") val phone: String,
    @SerialName("display_name") val displayName: String,
    @SerialName("roles") val roles: List<String>,
)

@Serializable
data class AuthResponse(
    @SerialName("access_token") val accessToken: String,
    @SerialName("refresh_token") val refreshToken: String,
    @SerialName("expires_in") val expiresIn: Long,
    @SerialName("refresh_expires_in") val refreshExpiresIn: Long,
    @SerialName("user") val user: UserDto,
)
