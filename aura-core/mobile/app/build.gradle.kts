plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "id.imuii.aura"
    compileSdk = 34

    defaultConfig {
        applicationId = "id.imuii.aura"
        minSdk = 26
        targetSdk = 34
        versionCode = 1
        versionName = "1.0.0-fsd"

        buildConfigField("String", "API_BASE_URL", "\"https://aura.imuii.id\"")
        buildConfigField("String", "SUPABASE_URL", "\"https://fwvywtrtrykphttthaib.supabase.co\"")
        buildConfigField(
            "String",
            "SUPABASE_ANON_KEY",
            "\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6ImZ3dnl3dHJ0cnlrcGh0dHRoYWliIiwicm9sZSI6ImFub24iLCJpYXQiOjE3ODg1MTQ3MDEsImV4cCI6MjEwNDA5MDcwMX0.cJ9r7feXgbVO9M4_gNmYoC2yRb4U7TfNyYKi1mzUXFU\""
        )
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }
    buildFeatures {
        buildConfig = true
    }
}

dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("com.google.android.material:material:1.12.0")
    implementation("androidx.browser:browser:1.8.0")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.4")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.8.1")
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
}
