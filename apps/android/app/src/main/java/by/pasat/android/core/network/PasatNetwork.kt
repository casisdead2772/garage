package by.pasat.android.core.network

import by.pasat.android.core.session.SessionManager
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import kotlinx.serialization.ExperimentalSerializationApi
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.Retrofit

@OptIn(ExperimentalSerializationApi::class)
class PasatNetwork(
    baseUrl: String,
    sessionManager: SessionManager,
    baseClient: OkHttpClient = OkHttpClient(),
) {
    private val authApiDelegate = lazy { retrofit.create(AuthApi::class.java) }
    private val client = baseClient.newBuilder()
        .addInterceptor(AuthorizationInterceptor(sessionManager))
        .authenticator(TokenAuthenticator(sessionManager, authApiDelegate))
        .build()
    val retrofit: Retrofit = Retrofit.Builder()
        .baseUrl(if (baseUrl.endsWith('/')) baseUrl else "$baseUrl/")
        .client(client)
        .addConverterFactory(ApiJson.asConverterFactory("application/json".toMediaType()))
        .build()

    val authApi: AuthApi by authApiDelegate
}
