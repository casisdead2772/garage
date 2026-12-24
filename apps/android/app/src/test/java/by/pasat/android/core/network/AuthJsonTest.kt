package by.pasat.android.core.network

import kotlinx.serialization.decodeFromString
import kotlinx.serialization.encodeToString
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Test

class AuthJsonTest {
    @Test
    fun `otp accepted tolerates unknown fields and absent test code`() {
        val accepted = ApiJson.decodeFromString<OtpAccepted>(
            """
            {
              "status": "accepted",
              "challenge_id": "challenge-1",
              "future_field": {"ignored": true}
            }
            """.trimIndent(),
        )

        assertEquals("challenge-1", accepted.challengeId)
        assertNull(accepted.testCode)
    }

    @Test
    fun `otp accepted reads development test code only when present`() {
        val accepted = ApiJson.decodeFromString<OtpAccepted>(
            """{"status":"accepted","challenge_id":"challenge-1","test_code":"123456"}""",
        )

        assertEquals("123456", accepted.testCode)
    }

    @Test
    fun `auth response maps snake case fields`() {
        val response = ApiJson.decodeFromString<AuthResponse>(
            authResponseJson(accessToken = "access", refreshToken = "refresh"),
        )

        assertEquals("access", response.accessToken)
        assertEquals("refresh", response.refreshToken)
        assertEquals(900L, response.expiresIn)
        assertEquals(2592000L, response.refreshExpiresIn)
        assertEquals("Pasat User", response.user.displayName)
    }

    @Test
    fun `refresh request uses contract field name`() {
        val encoded = ApiJson.encodeToString(RefreshRequest("refresh"))

        assertEquals("""{"refresh_token":"refresh"}""", encoded)
        assertFalse(encoded.contains("refreshToken"))
    }
}

internal fun authResponseJson(accessToken: String, refreshToken: String): String =
    """
    {
      "access_token": "$accessToken",
      "refresh_token": "$refreshToken",
      "expires_in": 900,
      "refresh_expires_in": 2592000,
      "user": {
        "id": "user-1",
        "phone": "+48500000001",
        "display_name": "Pasat User",
        "roles": ["client"]
      }
    }
    """.trimIndent()
