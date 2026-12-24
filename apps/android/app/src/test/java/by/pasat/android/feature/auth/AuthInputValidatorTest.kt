package by.pasat.android.feature.auth

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AuthInputValidatorTest {
    @Test
    fun `phone follows the international API contract`() {
        assertTrue(AuthInputValidator.isPhoneValid("+48500000001"))
        assertTrue(AuthInputValidator.isPhoneValid("+48500000002"))
        assertFalse(AuthInputValidator.isPhoneValid("+1234567"))
        assertFalse(AuthInputValidator.isPhoneValid("+1234567890123456"))
        assertFalse(AuthInputValidator.isPhoneValid("+012345678"))
        assertFalse(AuthInputValidator.isPhoneValid("375290000001"))
    }

    @Test
    fun `otp contains exactly six digits`() {
        assertTrue(AuthInputValidator.isCodeValid("123456"))
        assertFalse(AuthInputValidator.isCodeValid("12345"))
        assertFalse(AuthInputValidator.isCodeValid("1234567"))
        assertFalse(AuthInputValidator.isCodeValid("12345a"))
    }
}
