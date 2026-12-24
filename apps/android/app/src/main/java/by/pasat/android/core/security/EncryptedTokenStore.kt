package by.pasat.android.core.security

import android.content.Context
import android.content.SharedPreferences
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import by.pasat.android.core.session.SessionTokens
import by.pasat.android.core.session.TokenStore
import java.io.IOException
import java.security.GeneralSecurityException
import java.security.InvalidKeyException
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

class EncryptedTokenStore(
    context: Context,
) : TokenStore {
    private val preferences: SharedPreferences = context.applicationContext.getSharedPreferences(
        PREFERENCES_NAME,
        Context.MODE_PRIVATE,
    )
    private val mutex = Mutex()

    override suspend fun getTokens(): SessionTokens? = mutex.withLock {
        withContext(Dispatchers.IO) {
            val encryptedAccess = preferences.getString(KEY_ACCESS_TOKEN, null)
            val encryptedRefresh = preferences.getString(KEY_REFRESH_TOKEN, null)

            if (encryptedAccess == null && encryptedRefresh == null) {
                return@withContext null
            }
            if (encryptedAccess == null || encryptedRefresh == null) {
                resetStorage()
                return@withContext null
            }

            try {
                SessionTokens(
                    accessToken = decrypt(encryptedAccess),
                    refreshToken = decrypt(encryptedRefresh),
                )
            } catch (_: GeneralSecurityException) {
                resetStorage()
                null
            } catch (_: IllegalArgumentException) {
                resetStorage()
                null
            }
        }
    }

    override suspend fun saveTokens(tokens: SessionTokens) = mutex.withLock {
        require(tokens.accessToken.isNotBlank()) { "Access token must not be blank" }
        require(tokens.refreshToken.isNotBlank()) { "Refresh token must not be blank" }

        withContext(Dispatchers.IO) {
            val (encryptedAccess, encryptedRefresh) = encrypt(tokens)
            val stored = preferences.edit()
                .putString(KEY_ACCESS_TOKEN, encryptedAccess)
                .putString(KEY_REFRESH_TOKEN, encryptedRefresh)
                .commit()
            if (!stored) {
                throw IOException("Unable to persist session")
            }
        }
    }

    override suspend fun clearTokens() = mutex.withLock {
        withContext(Dispatchers.IO) {
            if (!preferences.edit().clear().commit()) {
                throw IOException("Unable to clear session")
            }
        }
    }

    private fun encrypt(tokens: SessionTokens): Pair<String, String> {
        return try {
            encryptWithCurrentKey(tokens.accessToken) to encryptWithCurrentKey(tokens.refreshToken)
        } catch (_: InvalidKeyException) {
            resetStorage()
            encryptWithCurrentKey(tokens.accessToken) to encryptWithCurrentKey(tokens.refreshToken)
        }
    }

    private fun encryptWithCurrentKey(value: String): String {
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.ENCRYPT_MODE, getOrCreateKey())
        val ciphertext = cipher.doFinal(value.toByteArray(Charsets.UTF_8))
        return listOf(
            FORMAT_VERSION,
            Base64.encodeToString(cipher.iv, Base64.NO_WRAP),
            Base64.encodeToString(ciphertext, Base64.NO_WRAP),
        ).joinToString(FIELD_SEPARATOR)
    }

    private fun decrypt(value: String): String {
        val fields = value.split(FIELD_SEPARATOR, limit = 3)
        if (fields.size != 3 || fields[0] != FORMAT_VERSION) {
            throw GeneralSecurityException("Unsupported session format")
        }

        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(
            Cipher.DECRYPT_MODE,
            getExistingKey(),
            GCMParameterSpec(GCM_TAG_LENGTH_BITS, Base64.decode(fields[1], Base64.NO_WRAP)),
        )
        val plaintext = cipher.doFinal(Base64.decode(fields[2], Base64.NO_WRAP))
        return String(plaintext, Charsets.UTF_8)
    }

    private fun getExistingKey(): SecretKey {
        val keyStore = keyStore()
        return keyStore.getKey(KEY_ALIAS, null) as? SecretKey
            ?: throw GeneralSecurityException("Session key is unavailable")
    }

    private fun getOrCreateKey(): SecretKey {
        val keyStore = keyStore()
        keyStore.getKey(KEY_ALIAS, null)?.let { return it as SecretKey }

        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, ANDROID_KEY_STORE)
        generator.init(
            KeyGenParameterSpec.Builder(
                KEY_ALIAS,
                KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT,
            )
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setKeySize(KEY_SIZE_BITS)
                .build(),
        )
        return generator.generateKey()
    }

    private fun keyStore(): KeyStore = KeyStore.getInstance(ANDROID_KEY_STORE).apply {
        load(null)
    }

    private fun resetStorage() {
        runCatching { preferences.edit().clear().commit() }
        runCatching { keyStore().deleteEntry(KEY_ALIAS) }
    }

    private companion object {
        const val PREFERENCES_NAME = "pasat.secure.session"
        const val KEY_ACCESS_TOKEN = "access_token"
        const val KEY_REFRESH_TOKEN = "refresh_token"
        const val KEY_ALIAS = "pasat.session.aes"
        const val ANDROID_KEY_STORE = "AndroidKeyStore"
        const val TRANSFORMATION = "AES/GCM/NoPadding"
        const val FORMAT_VERSION = "v1"
        const val FIELD_SEPARATOR = ":"
        const val KEY_SIZE_BITS = 256
        const val GCM_TAG_LENGTH_BITS = 128
    }
}
