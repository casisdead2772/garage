package by.pasat.android

import android.app.Application

class PasatApplication : Application() {
    val container: AppContainer by lazy { AppContainer(this) }
}
