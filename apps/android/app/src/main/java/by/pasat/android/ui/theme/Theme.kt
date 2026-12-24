package by.pasat.android.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

private val Background = Color(0xFFF7F7F5)
private val Surface = Color(0xFFFFFFFF)
private val Text = Color(0xFF202B33)
private val Secondary = Color(0xFF667078)
private val Divider = Color(0xFFE3E4E0)
private val Accent = Color(0xFFD92D3A)
private val Pressed = Color(0xFFB82430)

private val PasatColorScheme = lightColorScheme(
    primary = Accent,
    onPrimary = Surface,
    primaryContainer = Pressed,
    onPrimaryContainer = Surface,
    secondary = Secondary,
    onSecondary = Surface,
    background = Background,
    onBackground = Text,
    surface = Surface,
    onSurface = Text,
    surfaceVariant = Background,
    onSurfaceVariant = Secondary,
    outline = Divider,
    outlineVariant = Divider,
    surfaceTint = Accent,
)

@Composable
fun PasatTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = PasatColorScheme,
        typography = Typography(),
        content = content,
    )
}
