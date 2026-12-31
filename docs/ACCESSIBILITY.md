# Accessible operation

Design for people with different sensory, motor, language, attention and memory needs from the first control. Someone may enjoy vivid visuals, prefer stillness, rely on speech and use a keyboard on different days. No diagnosis, compulsory tutorial or single “accessible mode” should determine what they can do.

## Operable by default

For each reachable view record its purpose, title, entry, next actions, return path, reading order, focus after a change, visible status and recovery. Include dialogs, permission prompts, warnings, overlays, errors and empty states. Exercise the complete task with real people and supported assistive tools before broad claims.

- **Semantics.** Give every operation a name, role, value or state, enabled condition and actionable alternative. For example, announce “Community Garden, group, three unread, selected” rather than reading the icon filename. A thread control includes its reply count and parent context. A disabled control explains why.
- **Actual platform access.** Establish early how the Ebitengine surface exposes text, selection, focus, bounds and actions to the OS. Try native semantic elements or a small platform bridge driven by the same control facts. Inspect the accessibility tree and operate the app with a real screen reader. Drawing labels or reading them with Myco's voice alone leaves this work open.
- **Input parity.** Make essential tasks possible with touch, pointer, keyboard and supported controllers. Offer visible controls for every essential long press, gesture, drag or voice command. Use a visible focus ring, predictable movement and escape. Restore focus after Back, resize and dismiss. No microphone or camera permission is necessary to read or type.
- **Comfort.** Give controls generous nonoverlapping targets, visible pressed states and separation between destructive and routine actions. Avoid time-critical gestures. Support toggle alternatives to sustained pressure. Preserve a person's place on interruptions. Do not silently submit when the input method confirms a composition.
- **Readable text.** Measure and draw with the same font shaping, fallback and bounds. Support adjustable type, wrapping, line spacing, large text and zoom without hiding actions. Test combining marks, joined emoji, mixed scripts, bidirectional examples and input methods for advertised languages. A cursor, deletion or abbreviation acts on a perceived character.
- **Perception.** Pair color, motion and sound with durable text or shape. As initial design targets, try at least 4.5:1 for ordinary text and 3:1 for large text, focus and meaningful control boundaries. Measure real composited states and document size definitions before qualification. Test light, dark and high contrast, magnification and a monochrome view.
- **Attention.** Avoid surprise playback, flashing, forced motion, countdowns, streaks and repeated nags. Separate sound, haptics, motion and automatic media preferences. Respect reduced motion from first paint. A still view preserves color choices and all information. Store explicit overrides locally.
- **Live updates.** Preserve the current focus and article or message anchor. Announce important status once, coalesce repeated progress and let users request details. Never interrupt dictation to read an incoming message or announce private content by default.

The transferable lesson from STMPCK is equivalent operation across presentations. A bounded intensity scale from a monochrome view to richer feedback is a proposal. Start with the fewest independent choices that meet actual needs. Never tie loudness or vibration to a visual setting.

## Three distinct intentions

| Action | What is captured or emitted | How it ends |
| --- | --- | --- |
| Dictate | Local speech becomes editable text in the named draft | Stop finalizes an edit. Cancel restores the original range. Send or Publish is a separate intentional action. |
| Record a voice message | An explicit recording in the selected conversation | Stop yields a private preview. Allow replay, discard or an explicit send to that recipient. |
| Give a command | A short local utterance for navigation outside an editor | Execute an unambiguous permitted navigation or ask for clarification. Never dispatch a partial recognition. |

Keep these modes visibly and audibly distinguishable. Label the current target before capture. A microphone button in an editor means Dictate. Recording an audio attachment requires its own clearly named action. No implicit change of mode when connectivity, focus, permissions or recognition fail.

### Push to talk

Adapt Apparat's prominent circular PTT control. Give it a descriptive accessible name such as “Dictate message to Alice” and visible state. Reserve space beside the composer or in an unobstructed area. Support hold and release, tap to start and stop, keyboard activation, cancellation, repositioning or hiding with another reachable route. Keep the last row, keyboard and Send reachable.

Show Idle, Listening, Processing, Review, Cancelled and Unavailable as appropriate. Expose permission denial, unavailable language, missing voice, memory pressure and interrupted input with a usable next step. On permission revocation or backgrounding, release capture, reject late results and preserve the last intentional draft. Show when recording has ended.

**Proposed commands.** “Open Chats”, “Open Feed”, “Read this post”, “Stop reading” and “Open Alice” should use the same destinations and permission checks as ordinary controls. When two names match, offer a small accessible choice. Keep raw dictated words literal in an editor, even if they sound like commands. Never send, publish, grant sharing or change audience from a recognition guess.

## Packaged speech

The intended baseline includes local speech synthesis and recognition on first supported launch without network, a model service or an initial download. Determine initial languages, voices, devices and acceptable quality by measurement. Report gaps individually. Optional languages cannot substitute for a missing baseline. Evaluate distribution cost, terms, input privacy and network policy before selecting additional packs.

**Text to speech.** Offer Read aloud for a message, chronological thread, article, post, selected range and interface help. Let a person opt into reading unread messages sequentially with a clear scope and end. Include speaker changes, quotations, media descriptions, headings and warnings in a useful order. Respect hidden content and request explicit playback for private material. Provide pause, resume, stop, voice and rate. Keep access to the source text. Stop on leaving a private context, backgrounding, loss of audio focus or replacement by another request. Avoid competing narration when a screen reader is active.

**Speech to text.** Support message, thread reply, post, profile and other editable text. Insert at the caret or replace the selected range. Update a provisional span in place. Keep correction, undo, review and cancellation available. A stale result cannot change the next editor. Keep microphone buffers and intermediate transcripts local, transient and absent from diagnostics. Persist only the resulting user draft under its normal protections.

**Runtime.** Measure packaged assets separately and in the complete install. Load on demand when appropriate, bound input duration and working memory, and release model resources on pressure. Compare cold activation with reuse. A failed component leaves readable text, ordinary editing and a recovery path. Text fallback alone cannot pass a promised speech requirement.

## Media and personal themes

Prompt for image descriptions, captions or transcripts as appropriate. Preserve them through encoding and presentation changes. Offer text equivalents for audio-only cues, placeholders with size and availability, accessible playback controls and explicit download choices. Avoid surprise disclosure of sensitive content through spoken previews.

Publisher and personal styles must preserve reading order, actionable names, protected author and audience details, warnings, text scaling and the reader's choice of reduced motion. Always offer the app-controlled original view. Restoring the standard theme keeps the same item and reading anchor.

Use [assistive device checks](TESTING.md#access) and [packaged speech trials](TESTING.md#speech). Record what worked by device, input method, language and task. A good voice score does not establish screen reader support.
