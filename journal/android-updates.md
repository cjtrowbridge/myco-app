# Development update checks · December 31, 2026

Scope under A18 is limited to Android development delivery. The approved change adds startup and Settings checks. The host owns this code. It does not change libmyco. Retain one background worker, join concurrent checks, prompt before download and never block startup on availability. Stop after observing the triggers on the attached device. Publishing a release remains separate.

Ran the canonical build with verification. Five feasible artifacts passed. On the Android 13 Pixel 4a, ADB installed over the original demo and started the activity. The previous and current APKs passed apksigner verification with the same certificate. The package stayed com.cjtrowbridge.myco and its code advanced from 1 to 63017504. Tested APK SHA-256 was 013635308a650d95e1e2180b9dac210416f5d8a6048583db0050b56bb4b6f0dd.

Observe `adb logcat -s MycoUpdate:I` during cold launch, opening Settings, tapping Check for updates, leaving and reopening Settings. The device reported startup, settings, manual and settings in order. All four completed with No public release found. The accessible Settings control showed the installed code and that result. The app remained interactive.

No APK was published. A newer release, corrupt download, signer mismatch, installer prompt and in-app upgrade remain untested. ADB replacement verifies a different path. GitHub checks use the direct development exception. No onion-only claim applies to this build.
