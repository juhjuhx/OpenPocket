# Proguard rules for OpenPocket Lite release build
# Keep OpenPocket classes
-keep class app.openpocket.client.** { *; }

# Keep Java Native Interface (JNI) methods
-keepclasseswithmembers class * {
    native <methods>;
}

# Keep OpenCode runtime entries
-keep class * extends java.lang.Thread

# Don't shrink across multi-dex
-dontobfuscate
-dontoptimize
-dontusemixedcaseclassnames
-dontskipnonpubliclibraryclassmembers
