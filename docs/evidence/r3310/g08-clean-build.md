# G08 clean build from NEW_ROOT (2026-12-11)
- ./gradlew :app:clean :app:assembleDebug RC=0 (gradle 8.9, openjdk@17, external SDK/cache)
- Note: app-debug.apk on this branch state is the lightweight client build (1.06MB);
  v14 OwnerCandidate (183MB, runtime-core bundled) remains the preserved recovery artifact.
- Clean build toolchain verified fully functional from /Volumes/B003/OpenPocket-Dev.
