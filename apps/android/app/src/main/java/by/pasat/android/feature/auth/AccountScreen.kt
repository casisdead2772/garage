package by.pasat.android.feature.auth

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import by.pasat.android.core.network.UserDto
import by.pasat.android.ui.theme.PasatTheme

@Composable
fun AccountScreen(
    viewModel: AuthViewModel,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsState()
    AccountScreen(
        user = state.user,
        isLoading = state.isLoading,
        error = state.error,
        onLogout = viewModel::logout,
        modifier = modifier,
    )
}

@Composable
fun AccountScreen(
    user: UserDto?,
    isLoading: Boolean,
    error: String?,
    onLogout: () -> Unit,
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
                Text("Профиль", style = MaterialTheme.typography.headlineMedium)
                Spacer(modifier = Modifier.height(24.dp))
                Text(
                    text = user?.let { currentUser ->
                        currentUser.displayName.ifBlank { currentUser.phone }
                    }.orEmpty(),
                    style = MaterialTheme.typography.titleLarge,
                )
                if (user != null) {
                    Spacer(modifier = Modifier.height(8.dp))
                    Text(user.phone, style = MaterialTheme.typography.bodyLarge)
                }
                error?.let {
                    Spacer(modifier = Modifier.height(12.dp))
                    Text(it, color = MaterialTheme.colorScheme.error)
                }
                Spacer(modifier = Modifier.height(24.dp))
                Button(
                    onClick = onLogout,
                    modifier = Modifier.fillMaxWidth(),
                    enabled = !isLoading,
                ) {
                    if (isLoading) {
                        CircularProgressIndicator(modifier = Modifier.size(20.dp))
                    } else {
                        Text("Выйти")
                    }
                }
            }
        }
    }
}
