# First Myco build · December 31, 2026

[Execution plan](../plans/past/2026-12-30-23-49-50_first-myco-build.md). Scope is A00 and the local A01 demonstration on the changes following 9fb5982. Linux amd64, Go 1.26.4, Python 3.13.5, Ebitengine 2.9.9, OpenJDK 21, SDK 35, NDK 27.2.12479018. Debug ID `com.cjtrowbridge.myco`. The local environment used installed SDKs and a new ignored debug signing key. No reference project code entered the build.

## Build gate and ownership

- DOC-001, TST-001, TST-002. Run `python3 -m unittest discover -s scripts -v`, `go test -race ./internal/session` and `python3 scripts/build.py --verify`. The rename alone changed the module declaration. Both Go listing commands matched the planned paths and four then-configured artifacts verified. Android became the fifth after adding the binding.
- The initial selection test lost the second chat on tab change. The driver returned failure before building targets. After fixing selection, a separate temporary invalid field reference failed vet and again stopped the build. Removed the injected fault. The suite also checks empty commands, failed checks and stale launch prevention. The restored gate passed eight Python tests, Go session tests and host vet. The session race check passed separately.
- Linux, Windows amd64 and 386, Android arm64 and JS/WASM passed artifact checks. Windows and WASM were not launched. The signed APK measured 4,858,411 bytes, SHA-256 `e9c192a10f472344a7928ad15810fa37b51fed7d3395848bccd73ca503d1014d`.
- ENG-001, ENG-002. Session owns selection and draft state keyed by stable sample ID. One Ebitengine layout supplies both drawing and Android button bounds. Use Android's editor for input method support. Go's bundled fonts use the existing x/image dependency and its x/text indirect dependency. The logo is rasterized once for distribution. No new widget framework, services, permissions or credentials are needed at runtime.

## Pixel 4a observations

Physical Android 13, 1080 × 2340 at 440 dpi. Install the verified APK with `adb -s SERIAL install -r releases/android/arm64/app/latest.apk`. Launch with `adb -s SERIAL shell am start -W -n com.cjtrowbridge.myco/org.ebe.host.MainActivity`. Use synthetic input only. The final cold activity start reported 420 ms. This measures Android activity startup, not time to usable interaction.

1. UI-001. Inspect the four named controls with UI Automator, tap all four via ADB and check active underline, page headings and sample content. Toggle Larger text in Settings. An early build reused a cached face after scaling. The final build keys faces by size and preference.
2. NAV-001. Tap Field Notes at (440,1090), swipe the transcript down, tap the draft at (410,2076), type Morels42 and choose Keep draft. Visit Feed, My Profile and Settings, then return to Chats. Field Notes, the highlighted draft and the older message remain. UI Automator exposed the named tabs, Back, Hide and the draft target.
3. An initial landscape trial changed the first visible message. Store the reading offset from the top with a separate follow-latest state. Added TestNAV001Rotation. Repeated portrait → landscape → portrait. The selected row, “Mika: Good morning, everyone!” and draft stayed visible in the two-pane view and on return. Restored the phone's original free rotation policy.
4. Tap Hide on the active chat. The list reports unavailability and offers Restore sample. Restore and reopen. The draft and history return. Android Back returns to the list, which shows the draft. A further 15 Feed/Chats round trips ended with zero different pixels in the application area and the same draft description.

## Cost and limits

RES-001 and RES-002 observations. Linux starter and final app were each launched locally, allowed about 2.5 seconds to settle and sampled for four idle seconds using process CPU ticks and resident memory. Starter 10,561,048 bytes, 118,044 KiB RSS and 7.5% of a CPU. Final 11,680,328 bytes, 133,192 KiB RSS and no CPU ticks observed. The shell requests input-driven rendering. Single samples and different initial window sizes limit comparison. This is not a battery or performance guarantee. Pixel total PSS after batches of five tab round trips was 100,200, 98,908 and 98,724 KiB. No upward trend in this short trial.

Full assistive navigation, transcript semantics, native focus retention, Unicode editing parity, desktop input journeys, long soaks, frame timings, allocations, GPU and power remain unqualified. The samples are session-only and cannot send, persist or publish. Next, A02 should test TalkBack and keyboard traversal, including focus recovery after native view changes.

## Android clearance follow-up · A02 / UI-002

On December 31, 2026 build 63017824 passed the canonical checks and five artifact checks. Installed on the Android 13 Pixel 4a via ADB. Screen captures and UI Automator showed the shared drawing and control area at (0,136)–(1080,2274) in portrait, (136,77)–(2340,1014) in one landscape direction and (0,77)–(2204,1014) in the other. The camera margin moved sides without doubling. Opened Field Notes, returned to portrait and tapped the composer. The native editor and both actions were visible above the keyboard. Restored free rotation. The Pixel 10 Pro XL and pre-Android 11 behavior remain untested for this revision.
