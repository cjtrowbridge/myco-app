# Configure an Android development project

Myco already supplies the shared Ebitengine UI in `internal/ui`, the binding in `mobile`, and the activity and manifest in `android`. Its debug package is `com.cjtrowbridge.myco`. Start at step 3 for this checkout. The first two steps describe the original boilerplate for other forks. Use a separate debug signing identity for each project.

Android 8 and later select the [adaptive launcher icon](../android/res/mipmap-anydpi-v26/myco.xml). A forest background fills the mask. The foreground uses the central 72 of 108 units to show the full root network. Older launchers fall back to the same transparent 192 px PNG the app uses from [the SVG master](../logo.svg). After edits, render with librsvg at 512 px and downsample to `internal/ui/logo.png`. The packager compiles that image as a drawable using aapt2. No SVG renderer ships in the application.

1. Put the shared game type, constructor, Update, Draw and Layout in a Go package such as `game`. Keep window creation and `RunGame` in the desktop entry point. Copy [the mobile binding](../examples/android/mobile.go.txt) to `mobile/game.go` and replace the example module import. If the game owns OS storage, supply the app-private path from the Activity.
2. Copy the [manifest](../examples/android/AndroidManifest.xml) and [Activity](../examples/android/MainActivity.java) to `android/`. Set your package ID, application name, minimum/target API and version. This minimal packager supports a manifest, Java Activity, bound library and its embedded assets. For a product with Android resources or other dependencies use an appropriate Android packaging project.
3. Initialize the decoder with `git submodule update --init third_party/speech/whisper.cpp`. Install CMake 3.22 or newer, Make and OpenJDK 21 (with java, javac, jar and keytool), Android SDK platform 35, build-tools 35.0.0 and NDK 27.2.12479018. Set `ANDROID_HOME` or use `.tools/android-sdk`. Install `github.com/hajimehoshi/ebiten/v2/cmd/ebitenmobile@v2.9.9` with `go install` and put the binary on PATH. Initial toolchain and module setup can require connectivity.
4. For a **new development identity**, create `.tools/` and generate its ignored debug key once with `keytool -genkeypair -keystore .tools/android-debug.keystore -storepass android -keypass android -alias androiddebugkey -keyalg RSA -validity 3650 -dname "CN=Local development"`. Restore the original key when updating an existing installed app. The sample password is for local debug signing only.
5. Invoke the normal build driver. Read the result for `releases/android/arm64/app/latest.apk`. The driver signs and checks the APK. With an authorized device, install that invocation’s result and launch your manifest’s activity. Verify input and offline restart via [interaction testing](../playbooks/interaction-testing.md). Comparisons of public update offers, store publication and release keys belong to the fork’s selected delivery workflow.

## Development updates

Myco checks the [signed development APK](https://raw.githubusercontent.com/cjtrowbridge/myco-app/main/releases/android/arm64/app/latest.apk) on cold launch, entering Settings and manual Check for updates. The first check can download the full APK, including on metered networks. After a byte match, send the GitHub ETag with subsequent checks for this installed version to avoid repeated downloads when unchanged. Concurrent checks share a request. GitHub can observe IP and timing. This direct HTTPS connection is a development-only exception. Exclude the updater and its permissions from a future onion-only distribution.

The debug packager chooses the higher of seconds since 2025-01-01 UTC and the previous local code plus one. Preserve the ignored signing key and local counter at `.tools/android-version`. Check that the version advances when changing machines.

After verification, commit `releases/android/arm64/app/latest.apk` with the source and push to main. Compare the raw file with the verified APK. Keep keys private. Older clients that check GitHub Releases need one manual upgrade to switch channels.

Install the first bundled speech build directly over builds through 63021409 because their 64 MiB ceiling blocks this APK. The new updater limits downloads to 100 MiB and compares SHA-256 with the installed APK. A changed file must carry the installed package and signer and a higher version code. Myco prompts before opening the Android installer with a read-only grant. If Android requests install permission, grant it and check again. Test rejection, cancellation and retained state across an installer handoff before claiming upgrade qualification.

## Bundled English speech

The Android build uses Apparat’s Pocket TTS English 18M graphs, Alba voice, ONNX Runtime 1.24.2 and Whisper Tiny English Q5_1 with CPU whisper.cpp. The first build needs network access for the pinned runtime, models and notices unless already cached under `.tools/pocket`. See [asset preparation](../scripts/pocket_assets.py), [native build](../scripts/android_speech.py) and [attribution](../android/speech/NOTICE). The APK includes the speech assets and notices. First use extracts Whisper weights to private cache. The speech code performs no downloads. Only the development updater requests GitHub.

Use Read / Stop on the text composer. Dictate requests Android microphone permission when needed. Grant it and tap again to start. Recognized phrases replace the selection or insert at the caret. Stop ends capture and lets the decoder finish the last phrase. Text remains editable. Recognition operates on short chunks and can mishear words, especially across chunk boundaries. Post is always explicit.

A voice memo and its waveform and transcript use a single stream of 16 kHz mono PCM. Each take is limited to two minutes. Read-aloud and playback stop before capture. Backgrounding stops the microphone. Check startup, denial, partial recognition, silence, Stop, review, playback, tab departure, Cancel and interruption independently. Audio hardware and language coverage require device trials.

## Draft recovery

Android uses `getFilesDir()/drafts` with backup disabled. Text is `draft-<24 hex digits>-0.txt`. A voice draft uses `draft-<id>-0.wav` and its recognized text uses `draft-<id>-1.txt`. These are private app data, not encrypted by Myco. Clear storage or uninstall removes them. Clearing cache leaves the drafts alone. Dictated text has no audio file. A pending WAV uses a temporary suffix until its header is complete. Startup attempts to recover unfinished takes. Desktop text drafts use the user configuration directory under `myco/drafts`.

Exercise two drafts across a process restart. Reopening and saving the same draft updates it. Cancel deletes the selected draft. Post consumes the draft and adds the result to the in-memory profile. Posted audio moves to session cache. Published samples still expire when the process exits. No remote exchange is implemented.

## Camera and system clearance

Keep the Ebitengine surface and Android button layer in one padded parent. On Android 11 and later the activity takes responsibility for fitting system bars and the display cutout. Apply the combined insets to all four edges whenever they change. Avoid adding overlapping heights or applying another offset inside Go. Older Android versions retain default window fitting. The inline text fields and floating toolbar share the same rectangle. Include the IME in the combined insets to keep them visible.

For A02 / UI-002, compare the app content and button bounds with the reported safe area in portrait and both landscape orientations. Open a conversation, rotate back, tap the composer and check that the keyboard leaves the editor and its actions reachable. Device-specific pixel counts belong in the observation record only.
