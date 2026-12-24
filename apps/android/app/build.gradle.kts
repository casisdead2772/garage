import java.util.Properties

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.android)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

val regionalProperties = Properties().apply {
    rootProject.file("regional.properties").inputStream().use { load(it) }
}
fun regionalSetting(key: String): String = regionalProperties.getProperty(key)?.takeIf { it.isNotBlank() }
    ?: error("Missing regional setting: $key")

val apiBaseUrlOverride = providers.gradleProperty("GARAGE_API_BASE_URL").orNull
val releaseApiBaseUrlOverride = providers.gradleProperty("GARAGE_RELEASE_API_BASE_URL").orNull

fun apiBaseUrl(defaultUrl: String): String {
    val url = apiBaseUrlOverride ?: defaultUrl
    require(url.startsWith("http://") || url.startsWith("https://")) {
        "GARAGE_API_BASE_URL must be an HTTP(S) URL"
    }
    require(url.endsWith("/")) { "GARAGE_API_BASE_URL must end with /" }
    return "\"$url\""
}

val releaseApiBaseUrl = releaseApiBaseUrlOverride ?: regionalSetting("release.api.base.url")
require(releaseApiBaseUrl.startsWith("https://")) {
    "Release API must use HTTPS"
}
require(releaseApiBaseUrl.endsWith("/")) { "Release API URL must end with /" }

android {
    namespace = "pl.garage.android"
    compileSdk = 35

    defaultConfig {
        applicationId = "pl.garage.android"
        buildConfigField("String", "LOCALE_LANGUAGE", "\"${regionalSetting("locale.language")}\"")
        buildConfigField("String", "LOCALE_COUNTRY", "\"${regionalSetting("locale.country")}\"")
        buildConfigField("String", "CURRENCY", "\"${regionalSetting("currency")}\"")
        buildConfigField("String", "PHONE_PREFIX", "\"${regionalSetting("phone.prefix")}\"")
        buildConfigField("String", "PHONE_EXAMPLE", "\"${regionalSetting("phone.example")}\"")
        minSdk = 26
        targetSdk = 35
        versionCode = 1
        versionName = "0.1.0"
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        manifestPlaceholders["usesCleartextTraffic"] = "false"
    }

    buildTypes {
        debug {
            buildConfigField(
                "String",
                "API_BASE_URL",
                apiBaseUrl("http://10.0.2.2:18080/"),
            )
            manifestPlaceholders["usesCleartextTraffic"] = "true"
        }
        release {
            isMinifyEnabled = false
            buildConfigField(
                "String",
                "API_BASE_URL",
                "\"$releaseApiBaseUrl\"",
            )
            manifestPlaceholders["usesCleartextTraffic"] = "false"
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
            )
        }
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }
}

dependencies {
    implementation(libs.androidx.core.ktx)
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.ui.graphics)
    implementation(libs.androidx.compose.ui.tooling.preview)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.navigation.compose)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.ktx)
    implementation(libs.androidx.compose.material.icons)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.retrofit)
    implementation(libs.retrofit.kotlinx.serialization)
    implementation(libs.okhttp)

    debugImplementation(libs.androidx.compose.ui.tooling)
    debugImplementation(libs.androidx.compose.ui.test.manifest)
    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.mockwebserver)
    testImplementation(libs.androidx.core.testing)
    androidTestImplementation(libs.androidx.test.junit)
    androidTestImplementation(libs.androidx.espresso.core)
    androidTestImplementation(platform(libs.androidx.compose.bom))
    androidTestImplementation(libs.androidx.compose.ui.test.junit4)
}
