package by.pasat.android.core.network

import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST

interface AuthApi {
    @POST("api/v1/auth/otp/request")
    suspend fun requestOtp(@Body request: OtpRequest): OtpAccepted

    @POST("api/v1/auth/otp/verify")
    suspend fun verifyOtp(@Body request: OtpVerification): AuthResponse

    @POST("api/v1/auth/refresh")
    suspend fun refreshSession(@Body request: RefreshRequest): AuthResponse

    @POST("api/v1/auth/logout")
    suspend fun logout(@Body request: RefreshRequest)

    @ProtectedApi
    @GET("api/v1/auth/me")
    suspend fun getCurrentUser(): UserDto
}
