android {
    namespace = "org.example.brisa"
    defaultConfig {
        applicationId = "org.example.brisa"
        minSdk = 26
        targetSdk = 35
        versionCode = 354
        versionName = "2.1.48-vents"
    }
    buildTypes {
        debug { applicationIdSuffix = ".debug" }
        release { isMinifyEnabled = true }
    }
}
