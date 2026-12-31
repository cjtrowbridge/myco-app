# Configure an Android development project

Myco already supplies the shared Ebitengine UI in `internal/ui`, the binding in `mobile`, and the activity and manifest in `android`. Its debug package is `com.cjtrowbridge.myco`. Start at step 3 for this checkout. The first two steps describe the original boilerplate for other forks. Use a separate debug signing identity for each project.

The launcher and app use the same transparent 192 px PNG from [the SVG master](../logo.svg). After edits, render with librsvg at 512 px and downsample to `internal/ui/logo.png`. The packager compiles that image as a drawable using aapt2. No SVG renderer ships in the application.

1. Put the shared game type, constructor, Update, Draw and Layout in a Go package such as `game`. Keep window creation and `RunGame` in the desktop entry point. Copy [the mobile binding](../examples/android/mobile.go.txt) to `mobile/game.go` and replace the example module import. If the game owns OS storage, supply the app-private path from the Activity.
2. Copy the [manifest](../examples/android/AndroidManifest.xml) and [Activity](../examples/android/MainActivity.java) to `android/`. Set your package ID, application name, minimum/target API and version. This minimal packager supports a manifest, Java Activity, bound library and its embedded assets. For a product with Android resources or other dependencies use an appropriate Android packaging project.
3. Install OpenJDK 21 (with java, javac, jar and keytool), Android SDK platform 35, build-tools 35.0.0 and NDK 27.2.12479018. Set `ANDROID_HOME` or use `.tools/android-sdk`. Install `github.com/hajimehoshi/ebiten/v2/cmd/ebitenmobile@v2.9.9` with `go install` and put the binary on PATH. Initial toolchain and module setup can require connectivity.
4. For a **new development identity**, create `.tools/` and generate its ignored debug key once with `keytool -genkeypair -keystore .tools/android-debug.keystore -storepass android -keypass android -alias androiddebugkey -keyalg RSA -validity 3650 -dname "CN=Local development"`. Restore the original key when updating an existing installed app. The sample password is for local debug signing only.
5. Invoke the normal build driver. Read the result for `releases/android/arm64/app/latest.apk`. The driver signs and checks the APK. With an authorized device, install that invocation’s result and launch your manifest’s activity. Verify input and offline restart via [interaction testing](../playbooks/interaction-testing.md). Comparisons of public update offers, store publication and release keys belong to the fork’s selected delivery workflow.

## Development updates

This repo currently builds **only a development APK**. On a cold launch, on entering Settings and on manual Check for updates, the Android activity checks the latest public GitHub Release for `cjtrowbridge/myco-app`. Concurrent checks share a request. The UI stays usable during a check. A missing release or unavailable service leaves the installed app in place. GitHub can observe a direct HTTPS request, including IP and timing. This is a development-only network exception. Exclude this updater and its permissions from a future onion-only distribution.

The debug packager chooses a new version code from seconds since 2025-01-01 UTC or the previous local code plus one, whichever is higher. Preserve the original ignored signing key. The local counter is under `.tools/android-version`. Check that the candidate is newer than the installed and published versions when changing machines.

When publishing is authorized, use the build driver's printed asset name `myco-<versionCode>.apk` for the signed arm64 `latest.apk`. Use one such asset on the latest stable GitHub Release. The updater reads the GitHub asset size and SHA-256 digest. A push to main alone does not distribute an APK. Do not upload the signing key or a private access token.

The app prompts before a transfer. If Android requires permission to install from this source, return after granting it and check again. A candidate must be at most 64 MiB, match the expected size and digest, carry the installed package and signer and have the advertised higher code. Android handles installation after a read-only file grant and user confirmation. Reject an invalid candidate. Verify each of these failure cases, cancellation and retained state across a real installer handoff before making a release claim.

## Camera and system clearance

Keep the Ebitengine surface and Android button layer in one padded parent. On Android 11 and later the activity takes responsibility for fitting system bars and the display cutout. Apply the combined insets to all four edges whenever they change. Avoid adding overlapping heights or applying another offset inside Go. Older Android versions retain default window fitting. The native draft dialog handles its keyboard separately.

For A02 / UI-002, compare the app content and button bounds with the reported safe area in portrait and both landscape orientations. Open a conversation, rotate back, tap the composer and check that the keyboard leaves the editor and its actions reachable. Device-specific pixel counts belong in the observation record only.
