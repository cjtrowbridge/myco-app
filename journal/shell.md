# Local shell on Pixel 4a · December 31, 2026

The Android 13 Pixel 4a ran the local sample. Build 63018980 replaced the modal draft editor and added tab swipes, list tools and the revised icon. Searching Feed for Mika showed Mika’s posts. With the toolbar candidate, filter Chats to Groups and Feed to Field notes. Verify separate results, then tap Write, type a sample, tap Post and find it at the top of My Profile. Both Android camera intents resolved to dedicated system camera activities. No media was recorded or imported.

The first vertical drag after a tab swipe sometimes failed on the toolbar candidate. Ebitengine 2.9.9 ignores Android CANCEL in its touch map. The game view now receives UP for a cancelled single touch. Native controls retain CANCEL. On build 63019211, swipe from Chats to Feed and immediately drag up, then repeat for My Profile. Both lists moved on the first drag. Swipe across Fern’s row and return. The row stayed closed. Open Fern, type directly, tap Send and observe one outgoing bubble, an empty field and the toolbar above the keyboard.

The canonical verification passed all five feasible artifacts and the session tests including blank and duplicate sends. Signed arm64 APK size was 4,936,235 bytes, up 69,632 from the pre-change build. SHA-256 was 5440cfdc7b4fae06729add0fe8698f5b43ba0702672355d68adb082295304e83. This covers a portrait local sample. Long text can be ellipsized. Full accessibility, other devices and remote delivery remain open.

## Rapid input and profile scrolling

Build 63019639 removed demo labels and added a check for UI copy. Android suppresses gestures begun while a swipe awaits a draw acknowledgment. It requests frames until that acknowledgment. Idle rendering stays on demand.

Build 63019693 passed ten Python checks, Go verification and all five feasible targets. On the Pixel 4a, two quick 35 ms left swipes from Chats reached Profile. A neutral tap left the screen pixel-identical. The original occasional delayed transition did not reproduce reliably before the change, so timing on other phones remains open. Dragging the avatar moved the heading and posts together. Scrolling to the last card, switching to Feed and returning preserved the same screen. Dragging down restored the header. The post editor stayed visible above the toolbar and keyboard. Signed APK size remained 4,936,235 bytes.

## Pull to refresh

Build 63019973 passed all five feasible targets, ten Python checks and the session tests. The signed Android APK grew by 28,672 bytes to 4,964,907 bytes. The three bundled pages are read on demand during refresh. Session edits remain separate. Fast reads get one visible 650 ms turn. There is no remote synchronization.

On Pixel 4a, drag down from a chat row. The row stays closed and the Android search and filter controls move with the canvas. Hold through a full reveal, release, then observe the arrow rotate and disappear. Swipe horizontally to Feed, My Profile and Settings and repeat. The first two refreshed and Settings remained stationary. Scroll Feed down, drag back to the beginning and check that it takes a new pull to refresh. Release a partial pull and verify the page returns without a spinner. Session tests cover retraction below threshold, repeat release, chat history position, invalid data retention and retry after an injected failure. Failure rendering was not exercised on hardware.

## Full-page composer and adaptive icon

Build 63020571 passed verification for five feasible targets, Go session tests and vet, and ten Python checks. APK size 4,977,271 bytes. The packaged mipmap resolves to the original PNG on legacy systems and adaptive XML on API 26 and later. Pixel 4a App info showed the root network reaching the circular edge.

On Pixel 4a, type two lines into New post. Dismiss through Chats, Feed, Settings and My Profile, reopening between attempts. The profile stayed unchanged. Open Write and tap Post once. Both lines appeared in one profile entry. Open Voice memo, tap Record with microphone permission unset, dismiss the system prompt and confirm the denial status. No audio was recorded. On a consenting device, still check live recording, interruptions, maximum duration, preview, discard and playback after posting. Remote publication remains outside this sample.

## Composer tab selection

Build 63021409 passed the five feasible build targets. On Pixel 4a, open New post from Chats and check all four tab backgrounds, underlines and accessibility names. None indicated selection. Tapping Feed closed the editor and selected Feed. Opening Voice memo cleared selection again. Cancel restored Feed.
