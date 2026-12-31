# Verification and qualification

This document specifies checks to run as capabilities arrive. The current repository supplies documentation checks, driver regressions and Go session tests. The product scenarios below are acceptance procedures awaiting implementation and execution. They are not results.

## Evidence

Start with the smallest observation that could disprove the claim. Define normal, adverse and recovery outcomes before changing behavior. Reproduce a defect first. Keep the smallest failing trace as a regression. Add a complete user journey whenever a path crosses components. Check outcomes independently of the mechanism that produced them. Review error branches even when line coverage is high.

Use the Myco ID in the plan and test name or fixture metadata. Record one verdict per requirement, environment, build and method. Keep the report close to the work. For example:

| ID and case | Environment and action | Expected observation | Actual observation and evidence | Verdict |
| --- | --- | --- | --- | --- |
| NAV-001 · switch with draft | Candidate phone build, type then change tabs twice | Same draft, target, caret and scroll anchor | Illustrative empty result | Untested |
| FEED-004 · independent discovery | Four isolated profiles, original author stopped | Fresh fourth reader verifies the publication from the third alone | Upstream provider discovery unavailable | Blocked |

Record revision, artifact identity, dependencies, build flags, command or exact inputs, platform, device, viewport, locale, toolchain, workload, seed, timing conditions and thresholds as applicable. Include observed values, sanitized evidence location, responsible person or task, remaining gaps and retest disposition. Use synthetic data, disposable profiles and authorized devices. Keep raw traces, microphone data, secrets, contacts and private screenshots out of the repository.

- **Pass** requires every stated observation in that environment.
- **Fail** blocks the affected claim. Preserve the failing seed or trace, correct the cause and rerun.
- **Blocked** identifies a missing prerequisite. **Skipped** records a deliberate omission. **Untested** means no observation. All three leave the claim open.
- **Unsupported** requires an explicit scope decision. A negative research result can close the investigation while leaving a feature unavailable.

For example, an emulator can demonstrate a back action in that emulator. Physical input, battery, screen reader performance and microphone behavior on a phone need their own observations. Track produced, launched, exercised and qualified artifacts separately.

## Documentation

Run from the host root with Python 3.10+:

```sh
python3 -m unittest discover -s scripts -p test_docs.py -v
python3 -m unittest discover -s scripts
```

The first command exercises the ten governing files. Use simple relative inline Markdown links with one unwrapped target, unique plain section headings and the existing table layouts. Keep verification links and roadmap groups explicit. The checker covers this convention, not arbitrary Markdown or external URL availability.

1. Resolve local paths and heading fragments outside code. Reject workstation paths and optional checkout dependencies. Verify the root reaches every owner. Detect upward, peer and cyclic authority links. Supporting files and historical evidence are leaves.
2. Check stable ID uniqueness, primary roadmap coverage, correct section destinations and a testing anchor per contract. Detect missing or cyclic milestone prerequisites. Exercise negative cases including broken links, missing mappings and duplicate IDs.
3. Try a clean host tree without submodules, private history or ignored assets. Starting separately from the public and contributor entry points, find the first task, a forbidden shortcut, the disposition of an inconclusive study and a complete acceptance path. Read the actual content for consistency. Check cited upstream revisions and external references separately when relying on them.

## Build

Run the second command above for the documentation and existing build regression suite. The driver tests substitute controlled build outcomes. Check no feasible targets, a failed target alongside an old artifact and a failed fresh build that must not launch. The expected simulated failure messages can appear during successful tests. Check the test runner's verdict.

When changing the A00 gate, run deterministic application tests and applicable static and source checks before app compilation by the canonical host path. Inject one failing test and then a failed source check. A compiler marker must stay absent in each case. Demonstrate nonzero propagation from a failed compiler and no successful product status from an empty test command. Remove the faults and rerun to a fresh artifact. The current gate covers Python checks, Go session tests and host vet.

Use `python3 scripts/build.py --verify` on a configured host. Record which feasible targets succeeded, which were excluded and why, and whether timestamps and hashes belong to this invocation. Use `python3 scripts/run_artifact.py --fresh` for a new host build and launch. Verify the exact artifact being described. See [build steps](../playbooks/build-and-release.md). Keep application traffic observations separate from toolchain downloads.

## Navigation

Build a tiny fixture with two same-named people with different IDs, a group, a multi-screen history, a long post and a missing attachment. Mark sample data visibly. Drive the [real controls](../playbooks/interaction-testing.md) on the target build and inspect the resulting route, displayed content and subsequent operation.

1. Check tab order and labels, active cue and heading. Activate each destination using touch, pointer, keyboard and controller where supported. Use Back on a child, overlay and root. Assert one action and expected focus per input.
2. Select the second person, scroll to an older message, enter distinctive text and move the caret. Open a thread, switch tabs and return. Add an incoming message above the anchor. Check history position, focus, correct audience and unchanged draft. Remove the selected entity and verify a safe explained fallback.
3. Try portrait, landscape and wide windows, then resize just below, at and above the selected breakpoint with large text and the keyboard open. Exercise independent scrolling, divider limits and its alternative. Hit the edge and outside of a target. Cancel a drag. The last item, PTT and Send must remain reachable without overlap.
4. Render first use, loading, partial, denied, unavailable, stale and retry states. Navigate away during a slow operation. A late response cannot move selection or re-enable an unauthorized action.
5. Compare representative images under pinned fonts, scale, locale and time. Review clipping, overflow, alignment, active and focus states manually. Pair visual evidence with actual actions. An input command returning success proves only it was issued.

## Access

For each supported platform record assistive tool and version, language, scale, orientation and input device. Inspect the OS accessibility tree. With a real screen reader, locate the requested tab, select an unread group, read the speaker and reply relationship, compose, correct, cancel, follow a publisher and read an offline article. Confirm announced roles, enabled states, focus return, safe announcement of incoming activity and no traps. Test the same operations without voice, gestures or color as the sole cue.

Try large text, magnification, reduced motion before launch, monochrome, high contrast and independently toggled sound and haptics. Measure foreground and actual composited background luminance for body, muted, pressed, selected and focused states against predeclared targets. Confirm meaning while animations are off. Check that focus and current content survive theme changes.

Enter composed and decomposed café, joined emoji, right-to-left text, a very long word and supported mixed scripts. Select, edit, delete and wrap near the viewport edge using the actual input method. Confirm no accidental Send during composition. Check missing glyph behavior. With images unavailable, read descriptions, captions, warnings and transcripts in order. Repeat after transformation and encoding. Record human usability observations and limitations alongside automation.

## Speech

Start with a clean supported install in a disconnected environment with no cached optional models. Record bundled bytes, selected language, runtime, cold and warm start, time to first useful sound or text, peak and settled memory, CPU and energy. Predeclare quality and responsiveness criteria by task and language. Use consented or synthetic samples plus real microphone trials. Include quiet and noisy conditions and varied voices. Check intelligibility and correction effort alongside transcript error measures.

- Read one message, a quoted thread, unread sequence, long article, warning and interface label. Verify speaker changes and skip hidden material. Select voice and speed, pause, resume, replace and stop. Background the app or lose audio focus during a private message. Verify actual cessation and resource release.
- Dictate into a selection in each supported editor. Confirm partial words update one span, corrections persist, and stopping leaves editable text. Say “send” literally. Inspect the recipient and publication state for unintended effects. Cancel, change chats mid-utterance and inject a late completion.
- Compare hold, toggle, keyboard and visible cancellation. Switch explicitly to voice recording, replay and discard. Confirm a dictation session never becomes a sent recording. Deny or revoke permission, remove a voice and simulate memory pressure. Inspect recovery and capture shutdown.
- For commands, test a known route, two identical names, a near match, silence, background noise and a forbidden action. Expect safe clarification or cancellation. Check the active destination and effective authority. Record packaged behavior separately from a deterministic recognizer substitute.

## Consumer

Build the smallest independent consumer from published documentation in a separate module when the library exists. Exercise valid, invalid and simultaneous opens, partial setup failure, slow event reading, cancellation, close twice and offline reopen. Check identity and resource lifetimes. With a missing key or wrong profile preserve the original, report recovery and never silently create a replacement.

For the terminal and graphical demonstrations, repeat publish, follow, offline read and private text from independent data directories. Compare public IDs, bytes, recipient results, coverage and errors. Inspect imports, data access and network privileges. No assumed filenames or copied database. Report operations that require guessing a contract. Run the upstream pure-Go consumer check separately from the graphical artifact.

## Recovery

Use disposable profiles and a controlled clock. Start with a saved draft, display preferences, two feeds sharing one retained image, a manual save, accepted text and a pending announcement. Interrupt before and after each durable boundary. Reorder two saves, fill storage, suspend and reopen offline. Compare to the last successful state. Retry with current data. Restore a missed event with a public reread and inject a late older result.

For upgrades, use a copy of each supported old profile. Check identity, subscriptions, manual pins, history, settings, style choices and drafts before and after migration. Interrupt migration and repeat it. Try a newer unsupported profile, a corrupt record and invalid preference changes. Check prior data, clear user feedback and explicit recovery. Never perform a destructive rehearsal against a real profile.

## Privacy

Use distinct synthetic markers for a draft, address, key, message, subscription, recording and profile field. Compare what the owner, intended recipient, stranger, former member, serving peer and blocked contact can actually see. Inspect UI previews, public profile exports, diagnostics, defaults, reports, persisted temporary data and observed outbound traffic. Combine marker searches with a manual data-flow review. Inventory dependencies and check for tracking, attention pressure and silent contact sharing.

## Network

Observe the exact whole application in a controlled environment with outward traffic denied by default. Record attempted destinations, including blocked attempts and DNS, at the OS boundary and in transport observations. Inventory required Tor infrastructure separately. Review enabled circuit roles and public API capabilities with the library. Socket observations alone cannot establish an onion-only guarantee.

Test startup, invitations, discovery, feed links, styles, fonts, media, speech, redirects, retries, suspension and close. Exercise disconnection before open, during transfer and on network change. No unexplained external attempt, exit, raw fallback or proxy is acceptable. Check cancellation, a bounded error, readable local content and correct reconnect. Repeat permitted live operations only with authorized test peers. Record limits of isolation and any unavailable observation.

## Publishing

Preview a profile and share its public ID with an independent reader. Verify drafts and private identifiers stay local. Compose a short post and a long article with a warning, description and enclosure. Cancel, reload, publish, interrupt announcement after local acceptance and retry. Inspect a second reader and independent RSS parser for author, stable IDs, exact version, accessible content and one accepted result.

Test two publishers, ties and missing timestamps, filters, save, long-form reading, offline restart and reading position. Drop an enclosure and ensure the text remains. With controlled time, provide an older version, corrupt bytes, same-sequence conflict, expired record, uncertain clock, retraction and valid subsequent revision. Verify preserved history, explicit status and safe recovery. A signature alone cannot establish global freshness.

## Styles

Document the processor, accepted XSLT version and subset, fixture versions, input association, output vocabulary and enforced limits. Compare a publisher theme and two visibly different personal XSLT styles with a standard reader. Exercise inherited preferences, global opt-out, per-feed override, preview, reset, offline restart and missing stylesheet. Inspect original bytes, title, attribution, warning, focus, reading anchor and accessible order after each operation. Check compatibility with an independent reader that ignores styling.

Use synthetic fixtures for unsupported syntax, external references, file access, excessive depth, output growth, timed cancellation and forbidden elements. Instrument actual attempted reads and connections, resource peaks and return to normal work. Expect bounded rejection and standard rendering with accessible recovery. A fallback on every input cannot establish XSLT support. Demonstrate at least one correct transformation of each claimed kind.

## Replication

Use isolated stores and a reproducible simulation, then separate processes with authorized onion peers. Record initial knowledge, clock, seed, actual providers, requests, transferred bytes, verified identifiers and UI results. Avoid a shared test lookup table that solves discovery for the system.

1. Alice publishes. Bob follows twice, retains one copy and opts into serving. Compare a reader who declines. Check actual announcements, visibility and disclosure.
2. Stop Alice. Give a fresh Charlie only the trusted feed ID and independent introduction. Verify discovery of Bob and authentication of Alice's item. Supplying Bob's address fails the claim.
3. Charlie agrees to serve. Stop Bob. A fourth reader with an empty store must now obtain the item through Charlie. Check both provenance and actual source.
4. Remove the last provider. Check bounded unavailability for a new reader and correctly labeled local history for an existing one. Rejoin with a newer publication after partition and deliver an older record late.
5. Withdraw serving, inspect future responses and announcements, then repeat with a second independent grant. Unfollow one of two feeds referencing a manual save. Verify remaining rights and byte accounting.

Generate bounded sequences of follow, withdraw, transfer, reorder, disconnect, expire and restart as complexity grows. Compare after each step with a small independent model of accepted versions, grants and retention claims. Minimize failing traces and save the seed and regression.

## Messages

Use two independent clients plus an unauthorized observer. Test request, refusal, consent, a same-named stranger, blocking, restart and subsequent denial. Open a row and check sender, timestamp, unread changes and privacy of previews. Type and submit using the actual composer. Compare local state with recipient content and intermediary observations. Delay, reorder and duplicate deliveries. Disconnect before confirmation and retry. Expect one accepted copy and truthful status.

Where supported, opt into typing, presence and read signals separately, then revoke them. Check expiry through disconnect and blocking. For delayed storage test refusal, quota, expiry, duplicate suppression and a revoked recipient. Verify that an intermediary's receipt is distinguishable from the intended peer's acknowledgment.

## Threads

Quote a parent, open the thread, reply and return. Check preserved target, participant labels, count, drafts, scroll and focus on both clients after reload. Deliver the parent last, then omit it. Try duplicate, cyclic, deeply nested and cross-conversation relationships. Preserve a bounded usable view without leaking inaccessible content.

Create a group with explicit members. Exercise concurrent replies, invite, decline, leave and removal. Partition a member during removal, publish new traffic and reconnect the old profile. Observe what it actually receives and can read. Inspect earlier history disclosure independently. A hidden button cannot prove membership enforcement.

## Downloads

Use declared caps in bytes. For every type exercise just below, exactly at and one byte over the cap with adequate remaining allowance. Then vary aggregate quota, available storage, metered policy, unknown length, false length, simultaneous reservations and a mid-transfer limit reduction. Inspect bytes requested, written, decoded and retained. Expect no automatic overrun, explicit recovery and no loss of existing protected data.

Accept, decline and cancel private files. Try a name collision, invalid filename, corrupt data and an interrupted transfer. Inspect destination, partial cleanup, other feeds and actual offers to peers. Record voice and video on an authorized test device. Preview, discard, resend intentionally and play only on request. Test inflated dimensions, excessive duration, malformed framing and unavailable codecs. Other conversations and the text of a post remain usable.

## Encoding

Record source hash, target in bytes, quality floor, temporary budget, allowed attempts and supported formats before the run. Compare pass-through, successful reduction and impossible targets. Inspect actual output length, independently decode it, check recipient policy separately and compare original hashes. Cancel during editing and encoding, exhaust scratch space and reopen. Check draft recovery and temporary cleanup.

| Input | Additional observations |
| --- | --- |
| Portrait photo with orientation metadata and text | Crop, rotate, resize, change format and quality. Check orientation, legibility, metadata choice, thumbnail and alt text. |
| Video with motion, speech, time marks and captions | Trim, crop, rotate and resize. Vary frame rate and bitrate. Inspect start, middle, end, sync, captions, thumbnail, heat and peak memory. |
| Optional audio edit with quiet and loud passages | Trim, normalize and change format or bitrate. Listen for clipping, compare transcript alignment and measure output size. |

Review intelligibility and visible quality at actual playback size. Report measured losses even on a successful fit. Never certify a target from the encoder's estimate.

## Resources

Compare baseline and candidate on the same device, OS, toolchain, build flags, content, viewport, scale and network conditions. State the cost hypothesis, thresholds, warmup, durations and repetitions first. Record spread, peak and tail behavior alongside typical results. Separate heavy profiling from timing. Inspect worker and buffer ownership throughout. Review the production dependency graph without optional checkout trees. Record incremental and complete costs without assuming components add linearly.

| Workload | Measure |
| --- | --- |
| Empty Go control, minimal library importer, Ebitengine starter, shell and full package | File and installed bytes, startup allocations, dependencies, fonts, icons, model weights, runtimes, codecs and test-only leakage |
| Cold open and warm return | Time to first useful local read, editable control, network readiness, first spoken or recognized text and first remote result |
| Disconnected, connected idle, background and screen off | CPU and GPU activity, resident memory, wakeups, handles, writes, traffic by purpose and measured energy |
| Long list, large image, scrolling during recognition or encoding | Frame-time distribution, missed frames, allocations, peak decoded memory, temporary disk, interaction delay and cancellation time |
| Repeated open, failed setup, full queues, cancel, close and soak | Settling tolerance, leaked work, blocked unrelated operations, stale buffers and abandoned reservations |

Use race checking where supported, controlled reorderings, finite fuzz runs on bounded parsers and longer isolated stress trials before release. Preserve failing seeds. Measure a low-end physical device before making energy or memory claims. A configured cap violation fails even when average use is low. Record whether to keep, revise or revert an optimization with the reason and regression results.

## Experiments

Before a trial specify the device, topology, codec, duration, group size, permitted transport, delay, dropout, quality and cost limits. Test voice, video, group, broadcast and independent stock-client exchanges separately. Observe consent, hangup, camera stop, removal, audio intelligibility, stalls, sync and bytes per participant under delay and interruption. Document actual clients and versions. Similar interface behavior cannot establish protocol interoperability. Record unsupported results without weakening constraints.

## Qualification

| Point | Minimum evidence |
| --- | --- |
| Each change | Focused positive, failure and recovery checks, preserved regression cases, documentation integrity and simplification review |
| Development build | Deterministic tests, static and source checks, driver outcomes and current artifact identity |
| Feature claim | Complete path in the delivered app, real inputs, relevant access, interoperability, privacy and cost evidence for the named environment |
| Release | Clean rebuild twice, explain differences, migration rehearsal, extended soak and fuzz, dependencies and distribution review, real devices and independent security assessment of the shipped scope |

Record a row per platform, architecture, version, feature and input mode. Include failures, remaining gaps, reviewer, disposition and retest. Exercise without development tools or reference trees on the destination. Distinguish cross-compiled, emulated and physical results. Do not qualify a release with unresolved violations of its commitments. Optional research can remain explicitly unavailable.
