pluginManagement {
    // Kotlin 2.4 metadata needs R8 >= 9.1.29. AGP 8.13 ships an older copy.
    // https://developer.android.com/build/kotlin-support
    buildscript {
        repositories { google() }
        dependencies { classpath("com.android.tools:r8:9.1.57") }
    }
    repositories {
        google()
        mavenCentral()
        gradlePluginPortal()
    }
}
dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        mavenCentral()
    }
}
rootProject.name = "Gregal"
include(":app")
if (providers.gradleProperty("gregal.perf").isPresent) include(":benchmark")
