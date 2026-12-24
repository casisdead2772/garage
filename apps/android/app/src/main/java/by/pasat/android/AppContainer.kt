package by.pasat.android

import android.content.Context
import by.pasat.android.core.network.PasatNetwork
import by.pasat.android.core.security.EncryptedTokenStore
import by.pasat.android.core.session.SessionManager
import by.pasat.android.feature.auth.AuthRepository

class AppContainer(context: Context) {
    val sessionManager = SessionManager(EncryptedTokenStore(context.applicationContext))
    val network = PasatNetwork(BuildConfig.API_BASE_URL, sessionManager)
    val authRepository = AuthRepository(network.authApi, sessionManager)
}
