# Configure an Android development project

Myco already supplies the shared Ebitengine UI in `internal/ui`, the binding in `mobile`, and the activity and manifest in `android`. Its debug package is `com.cjtrowbridge.myco`. Start at step 3 for this checkout. The first two steps describe the original boilerplate for other forks. Use a separate debug signing identity for each project.

Android 8 and later select the [adaptive launcher icon](../android/res/mipmap-anydpi-v26/myco.xml). A forest background fills the mask. The foreground uses the central 72 of 108 units to show the full root network. Older launchers fall back to the same transparent 192 px PNG the app uses from [the SVG master](../logo.svg). After edits, render with librsvg at 512 px and downsample to `internal/ui/logo.png`. The packager compiles that image as a drawable using aapt2. No SVG renderer ships in the application.

1. Put the shared game type, constructor, Update, Draw and Layout in a Go package such as `game`. Keep window creation and `RunGame` in the desktop entry point. Copy [the mobile binding](../examples/android/mobile.go.txt) to `mobile/game.go` and replace the example module import. If the game owns OS storage, supply the app-private path from the Activity.
2. Copy the [manifest](../examples/android/AndroidManifest.xml) and [Activity](../examples/android/MainActivity.java) to `android/`. Set your package ID, application name, minimum/target API and version. This minimal packager supports a manifest, Java Activity, bound library and its embedded assets. For a product with Android resources or other dependencies use an appropriate Android packaging project.
3. Install OpenJDK 21 (with java, javac, jar and keytool), Android SDK platform 35, build-tools 35.0.0 and NDK 27.2.12479018. Set `ANDROID_HOME` or use `.tools/android-sdk`. Install `github.com/hajimehoshi/ebiten/v2/cmd/ebitenmobile@v2.9.9` with `go install` and put the binary on PATH. Initial toolchain and module setup can require connectivity.
4. For a **new development identity**, create `.tools/` and generate its ignored debug key once with `keytool -genkeypair -keystore .tools/android-debug.keystore -storepass android -keypass android -alias androiddebugkey -keyalg RSA -validity 3650 -dname "CN=Local development"`. Restore the original key when updating an existing installed app. The sample password is for local debug signing only.
5. Invoke the normal build driver. Read the result for `releases/android/arm64/app/latest.apk`. The driver signs and checks the APK. With an authorized device, install that invocation’s result and launch your manifest’s activity. Verify input and offline restart via [interaction testing](../playbooks/interaction-testing.md). Comparisons of public update offers, store publication and release keys belong to the fork’s selected delivery workflow.

## Development updates

Myco checks the [signed development APK](https://raw.githubusercontent.com/cjtrowbridge/myco-app/main/releases/android/arm64/app/latest.apk) on cold launch, entering Settings and manual Check for updates. Each check downloads the full APK in the background, including on metered networks. Concurrent checks share a request. GitHub can observe IP and timing. This direct HTTPS connection is a development-only exception. Exclude the updater and its permissions from a future onion-only distribution.

The debug packager chooses the higher of seconds since 2025-01-01 UTC and the previous local code plus one. Preserve the ignored signing key and local counter at `.tools/android-version`. Check that the version advances when changing machines.

After verification, commit `releases/android/arm64/app/latest.apk` with the source and push to main. Compare the raw file with the verified APK. Keep keys private. Older clients that check GitHub Releases need one manual upgrade to switch channels.

The updater limits downloads to 64 MiB and compares SHA-256 with the installed APK. A changed file must carry the installed package and signer and a higher version code. Myco prompts before opening the Android installer with a read-only grant. If Android requests install permission, grant it and check again. Test rejection, cancellation and retained state across an installer handoff before claiming upgrade qualification.

## Voice memo posts

The microphone toolbar action opens a review screen. Record requests audio permission if needed. After granting permission tap Record again to begin. Stop and review before posting. Cancel, switch tabs or use Discard to delete the private preview. Backgrounding interrupts active recording. The two-minute AAC limit bounds each file. Posted audio stays in private cache for the session. Files are removed at activity teardown or next launch after interruption. Android may evict cache entries. There is no upload.

## Camera and system clearance

Keep the Ebitengine surface and Android button layer in one padded parent. On Android 11 and later the activity takes responsibility for fitting system bars and the display cutout. Apply the combined insets to all four edges whenever they change. Avoid adding overlapping heights or applying another offset inside Go. Older Android versions retain default window fitting. The inline text fields and floating toolbar share the same rectangle. Include the IME in the combined insets to keep them visible.

For A02 / UI-002, compare the app content and button bounds with the reported safe area in portrait and both landscape orientations. Open a conversation, rotate back, tap the composer and check that the keyboard leaves the editor and its actions reachable. Device-specific pixel counts belong in the observation record only.
