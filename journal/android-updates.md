# Development update checks · December 31, 2026

Scope under A18 is limited to Android development delivery. The approved change adds startup and Settings checks. The host owns this code. It does not change libmyco. Retain one background worker, join concurrent checks, prompt before download and never block startup on availability. Stop after observing the triggers on the attached device. Publishing a release remains separate.

Ran the canonical build with verification. Five feasible artifacts passed. On the Android 13 Pixel 4a, ADB installed over the original demo and started the activity. The previous and current APKs passed apksigner verification with the same certificate. The package stayed com.cjtrowbridge.myco and its code advanced from 1 to 63017504. Tested APK SHA-256 was 013635308a650d95e1e2180b9dac210416f5d8a6048583db0050b56bb4b6f0dd.

Observe `adb logcat -s MycoUpdate:I` during cold launch, opening Settings, tapping Check for updates, leaving and reopening Settings. The device reported startup, settings, manual and settings in order. All four completed with No public release found. The accessible Settings control showed the installed code and that result. The app remained interactive.

No APK was published. A newer release, corrupt download, signer mismatch, installer prompt and in-app upgrade remain untested. ADB replacement verifies a different path. GitHub checks use the direct development exception. No onion-only claim applies to this build.

## Direct repository delivery supersedes the release check

At the owner's direction, follow Apparat and stmpck. Each check downloads the raw APK from main and compares SHA-256 against the installed APK. The prompt now precedes installation. See [development updates](../docs/android.md) for network cost and publication steps.

All five feasible targets passed verification. Commit 9c5f181 includes build 63018301 signed with the previous development identity. The public raw APK matched the local 4,866,603 bytes exactly, SHA-256 5cac783f76a658153e0b3744a87704e5d1f835cc83a9b170132c66b2e33d25cd. Installed the downloaded copy over the previous build via ADB on Pixel 4a. Cold launch, entering Settings and manual check each logged No newer build. Next test a newer signed build through the installer and verify state retention. Rejection and cancellation remain unqualified.

## Diagnostic messages for build 63058565

The first speech APK was 74,635,081 bytes. The previous updater rejected transfers above 67,108,864 bytes and collapsed exceptions into “Check unavailable”. Install a current APK over those older builds once. The Pixel 10 version and exact failure were unavailable.

Run the scripts test suite with a JDK to reproduce the old limit and exercise current boundaries, HTTP responses, network errors and private path suppression. All 11 tests passed. The verified build produced five feasible artifacts. On the Pixel 4a an in-place install over 63022566 launched successfully. Opening Settings joined the startup check and the wrapped status showed the older remote version and retry guidance. Other Android error branches still need individual device fault injection.
