package by.pasat.android

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import by.pasat.android.navigation.PasatApp
import by.pasat.android.ui.theme.PasatTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            PasatTheme {
                PasatApp((application as PasatApplication).container)
            }
        }
    }
}
