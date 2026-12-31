# Offline speech and drafts on Android · December 31, 2026

Build 63022566 passed the five feasible artifact checks, Python tests, Go session tests, vet and APK signature verification. Signed arm64 size grew from 4,977,271 to 74,635,081 bytes including English speech. SHA-256 is f9425b5306f91f4b59ee32e18332cb69ca0230de1063a4bbbc9469411f4618e1. Previous updaters stop at 64 MiB. Install this build directly over the old package once. The larger updater now sends conditional requests after a byte match.

## Device observations

On the Pixel 4a, create two multiline text drafts via tab changes. Stop the process, launch, reopen and cancel one. Confirm only that draft disappears. Publish the other and check that Drafts is empty. Pressing Home initially lost the queued save during suspension. Retested synchronous save before suspension in the final build. Home, forced stop, relaunch and Drafts recovered both lines. Dismissing the Android microphone permission prompt preserved the draft. Cancel removed it. No private surroundings were recorded.

Read / Stop played a two-line editor fixture via the bundled Pocket TTS voice. The final cold test logged 2,618 ms to first playback, 2,420 ms of PCM and one buffer underrun despite six frames of initial buffering. Audio continuity needs further measurement.

## Isolated input test

A temporary separate package without microphone permission supplied the pinned whisper.cpp samples/jfk.wav fixture as 16 kHz mono PCM16 in paced 80 ms frames to the capture loop. The same JNI decoder and packaged weights ran on device. In the text composer, check insertion after a typed prefix, input waveform, Stop and return to microphone. An initial delayed redraw after Stop was fixed and retested without another tap. In Voice memo, check waveform, phrase updates while recording, Stop, tab exit, recovery through Drafts and playback. Leaving during capture also produced a recoverable audio draft. Recognition was approximate and misheard words at chunk boundaries. Removed the temporary package. The shipping APK has no fixture data or alternate audio source.

The final delivery adds a pause save, read-aloud buffering and a phrase boundary adjustment after the fixture trial. Full hardware recording, real-world transcription accuracy, Clear storage on a disposable profile and additional devices remain open. See [Android setup and limitations](../docs/android.md).

## Voice memo posts

On the Pixel 4a, use the isolated input test above. Record seven seconds, stop, wait for preview and choose Post. My Profile showed a speaker emoji, Voice Memo, a distinct Play button and a two-line transcript with opening and closing quotes. Tapping Play displayed Stop. Tapping Stop restored Play. Replaying to completion also restored Play. Checked the accessible action after both stops. Removed the disposable test package. No microphone or private draft was used.

The signed Myco build 63067660 installed in place and cold-launched on the Pixel 4a. All five feasible build targets verified. APK size remained 74,639,177 bytes.
