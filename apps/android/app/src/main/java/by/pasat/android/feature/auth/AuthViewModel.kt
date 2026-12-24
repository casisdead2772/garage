package by.pasat.android.feature.auth

import pl.garage.android.BuildConfig

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import by.pasat.android.core.network.ApiException
import by.pasat.android.core.network.UserDto
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

object AuthInputValidator {
    private val phonePattern = Regex("^\\+[1-9][0-9]{7,14}$")
    private val codePattern = Regex("^[0-9]{6}$")

    fun isPhoneValid(phone: String): Boolean = phonePattern.matches(phone)
    fun isCodeValid(code: String): Boolean = codePattern.matches(code)
}

enum class AuthStage {
    PHONE,
    CODE,
    ACCOUNT,
}

data class AuthUiState(
    val stage: AuthStage = AuthStage.PHONE,
    val phone: String = BuildConfig.PHONE_PREFIX,
    val code: String = "",
    val challengeId: String? = null,
    val testCode: String? = null,
    val user: UserDto? = null,
    val isLoading: Boolean = false,
    val error: String? = null,
)

class AuthViewModel(
    private val repository: AuthRepository,
) : ViewModel() {
    private val _uiState = MutableStateFlow(AuthUiState())
    val uiState: StateFlow<AuthUiState> = _uiState.asStateFlow()

    init {
        viewModelScope.launch {
            repository.sessionManager.isAuthenticated.collect { authenticated ->
                if (!authenticated) {
                    _uiState.update { AuthUiState(phone = it.phone) }
                }
            }
        }
    }

    fun onPhoneChanged(phone: String) {
        val filtered = phone.filter { it.isDigit() || it == '+' }.take(PHONE_INPUT_LENGTH)
        _uiState.update { it.copy(phone = filtered, error = null) }
    }

    fun onCodeChanged(code: String) {
        _uiState.update {
            it.copy(code = code.filter(Char::isDigit).take(OTP_LENGTH), error = null)
        }
    }

    fun requestOtp() {
        val state = _uiState.value
        if (state.isLoading) return
        if (!AuthInputValidator.isPhoneValid(state.phone)) {
            _uiState.update { it.copy(error = "Введите телефон в международном формате, например ${BuildConfig.PHONE_EXAMPLE}.") }
            return
        }

        viewModelScope.launch {
            _uiState.update { it.copy(isLoading = true, error = null) }
            try {
                val accepted = repository.requestOtp(state.phone)
                _uiState.update {
                    it.copy(
                        stage = AuthStage.CODE,
                        code = "",
                        challengeId = accepted.challengeId,
                        testCode = accepted.testCode,
                        isLoading = false,
                    )
                }
            } catch (exception: CancellationException) {
                throw exception
            } catch (exception: Exception) {
                _uiState.update { it.copy(isLoading = false, error = exception.safeMessage()) }
            }
        }
    }

    fun verifyOtp() {
        val state = _uiState.value
        val challengeId = state.challengeId
        if (state.isLoading || challengeId == null) return
        if (!AuthInputValidator.isCodeValid(state.code)) {
            _uiState.update { it.copy(error = "Введите шестизначный код.") }
            return
        }

        viewModelScope.launch {
            _uiState.update { it.copy(isLoading = true, error = null) }
            try {
                val user = repository.verifyOtp(challengeId, state.code)
                _uiState.update {
                    it.copy(
                        stage = AuthStage.ACCOUNT,
                        code = "",
                        challengeId = null,
                        testCode = null,
                        user = user,
                        isLoading = false,
                    )
                }
            } catch (exception: CancellationException) {
                throw exception
            } catch (exception: Exception) {
                _uiState.update { it.copy(isLoading = false, error = exception.safeMessage()) }
            }
        }
    }

    fun backToPhone() {
        if (_uiState.value.isLoading) return
        _uiState.update {
            it.copy(
                stage = AuthStage.PHONE,
                code = "",
                challengeId = null,
                testCode = null,
                error = null,
            )
        }
    }

    fun restoreSession() {
        if (_uiState.value.isLoading) return
        viewModelScope.launch {
            _uiState.update { it.copy(isLoading = true, error = null) }
            try {
                val user = repository.restoreSession()
                _uiState.update {
                    if (user == null) {
                        AuthUiState(phone = it.phone)
                    } else {
                        it.copy(
                            stage = AuthStage.ACCOUNT,
                            user = user,
                            isLoading = false,
                        )
                    }
                }
            } catch (exception: CancellationException) {
                throw exception
            } catch (exception: Exception) {
                _uiState.update { it.copy(isLoading = false, error = exception.safeMessage()) }
            }
        }
    }

    fun logout() {
        if (_uiState.value.isLoading) return
        viewModelScope.launch {
            _uiState.update { it.copy(isLoading = true, error = null) }
            try {
                repository.logout()
                _uiState.update { AuthUiState(phone = it.phone) }
            } catch (exception: CancellationException) {
                throw exception
            } catch (exception: Exception) {
                _uiState.update {
                    AuthUiState(phone = it.phone, error = exception.safeMessage())
                }
            }
        }
    }

    private fun Throwable.safeMessage(): String =
        (this as? ApiException)?.message ?: GENERIC_ERROR

    companion object {
        fun factory(repository: AuthRepository): ViewModelProvider.Factory =
            object : ViewModelProvider.Factory {
                override fun <T : ViewModel> create(modelClass: Class<T>): T {
                    require(modelClass.isAssignableFrom(AuthViewModel::class.java)) {
                        "Unsupported ViewModel class: ${modelClass.name}"
                    }
                    @Suppress("UNCHECKED_CAST")
                    return AuthViewModel(repository) as T
                }
            }

        private const val PHONE_INPUT_LENGTH = 16
        private const val OTP_LENGTH = 6
        private const val GENERIC_ERROR = "Не удалось выполнить запрос. Попробуйте ещё раз."
    }
}
