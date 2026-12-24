package by.pasat.android.core.security

import android.content.Context
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import by.pasat.android.core.session.SessionTokens
import java.security.KeyStore
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class EncryptedTokenStoreTest {
    private val context = InstrumentationRegistry.getInstrumentation().targetContext
    private val preferences = context.getSharedPreferences(PREFERENCES_NAME, Context.MODE_PRIVATE)
    private val store = EncryptedTokenStore(context)

    @Before
    fun setUp() {
        deleteSessionKey()
        runBlocking { store.clearTokens() }
    }

    @After
    fun tearDown() {
        runBlocking { store.clearTokens() }
        deleteSessionKey()
    }

    @Test
    fun tokensAreEncryptedAndEachWriteUsesANewIv() = runBlocking {
        val tokens = SessionTokens("test-access-token", "test-refresh-token")

        store.saveTokens(tokens)
        val firstAccess = preferences.getString(KEY_ACCESS_TOKEN, null)
        val firstRefresh = preferences.getString(KEY_REFRESH_TOKEN, null)
        store.saveTokens(tokens)
        val secondAccess = preferences.getString(KEY_ACCESS_TOKEN, null)

        assertNotNull(firstAccess)
        assertNotNull(firstRefresh)
        assertNotNull(secondAccess)
        assertFalse(firstAccess!!.contains(tokens.accessToken))
        assertFalse(firstRefresh!!.contains(tokens.refreshToken))
        assertNotEquals(firstAccess, secondAccess)
        assertEquals(tokens, store.getTokens())
    }

    @Test
    fun unavailableKeyClearsStoredSession() = runBlocking {
        store.saveTokens(SessionTokens("test-access-token", "test-refresh-token"))
        deleteSessionKey()

        assertNull(store.getTokens())
        assertFalse(preferences.contains(KEY_ACCESS_TOKEN))
        assertFalse(preferences.contains(KEY_REFRESH_TOKEN))
    }

    private fun deleteSessionKey() {
        KeyStore.getInstance("AndroidKeyStore").apply {
            load(null)
            deleteEntry(KEY_ALIAS)
        }
    }

    private companion object {
        const val PREFERENCES_NAME = "pasat.secure.session"
        const val KEY_ACCESS_TOKEN = "access_token"
        const val KEY_REFRESH_TOKEN = "refresh_token"
        const val KEY_ALIAS = "pasat.session.aes"
    }
}
