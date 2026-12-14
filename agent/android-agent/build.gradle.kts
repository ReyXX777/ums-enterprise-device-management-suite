plugins { id("com.android.library") id("org.jetbrains.kotlin.android") }
android { namespace="com.ums.mdm"; compileSdk=34; defaultConfig{ minSdk=26 } }
dependencies { implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.8.0"); implementation("com.squareup.retrofit2:retrofit:2.11.0"); implementation("com.squareup.okhttp3:okhttp:4.12.0") }
