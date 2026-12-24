package by.pasat.android.feature.auth

import pl.garage.android.BuildConfig

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import by.pasat.android.ui.theme.PasatTheme

@Composable
fun LoginScreen(
    viewModel: AuthViewModel,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsState()
    LoginScreen(
        state = state,
        onPhoneChanged = viewModel::onPhoneChanged,
        onCodeChanged = viewModel::onCodeChanged,
        onRequestOtp = viewModel::requestOtp,
        onVerifyOtp = viewModel::verifyOtp,
        onBack = viewModel::backToPhone,
        modifier = modifier,
    )
}

@Composable
fun LoginScreen(
    state: AuthUiState,
    onPhoneChanged: (String) -> Unit,
    onCodeChanged: (String) -> Unit,
    onRequestOtp: () -> Unit,
    onVerifyOtp: () -> Unit,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    PasatTheme {
        Surface(modifier = modifier.fillMaxSize()) {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(24.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.Center,
            ) {
                Text(
                    text = if (state.stage == AuthStage.CODE) "Введите код" else "Вход в Garage",
                    style = MaterialTheme.typography.headlineMedium,
                )
                Spacer(modifier = Modifier.height(24.dp))

                if (state.stage == AuthStage.CODE) {
                    OutlinedTextField(
                        value = state.code,
                        onValueChange = onCodeChanged,
                        modifier = Modifier.fillMaxWidth(),
                        label = { Text("Код из SMS") },
                        enabled = !state.isLoading,
                        singleLine = true,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword),
                    )
                    state.testCode?.let { testCode ->
                        Spacer(modifier = Modifier.height(12.dp))
                        Text(
                            text = "Тестовый код: $testCode",
                            style = MaterialTheme.typography.bodyMedium,
                        )
                    }
                } else {
                    OutlinedTextField(
                        value = state.phone,
                        onValueChange = onPhoneChanged,
                        modifier = Modifier.fillMaxWidth(),
                        label = { Text("Телефон") },
                        placeholder = { Text(BuildConfig.PHONE_EXAMPLE) },
                        enabled = !state.isLoading,
                        singleLine = true,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
                    )
                }

                state.error?.let { error ->
                    Spacer(modifier = Modifier.height(12.dp))
                    Text(
                        text = error,
                        color = MaterialTheme.colorScheme.error,
                        style = MaterialTheme.typography.bodyMedium,
                    )
                }

                Spacer(modifier = Modifier.height(24.dp))
                Button(
                    onClick = if (state.stage == AuthStage.CODE) onVerifyOtp else onRequestOtp,
                    modifier = Modifier.fillMaxWidth(),
                    enabled = !state.isLoading,
                ) {
                    if (state.isLoading) {
                        CircularProgressIndicator(modifier = Modifier.size(20.dp))
                    } else {
                        Text(if (state.stage == AuthStage.CODE) "Подтвердить" else "Получить код")
                    }
                }

                if (state.stage == AuthStage.CODE) {
                    TextButton(onClick = onBack, enabled = !state.isLoading) {
                        Text("Изменить телефон")
                    }
                }
            }
        }
    }
}
