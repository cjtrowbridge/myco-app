# Requirements

## Reading the contract

These are Myco acceptance conditions. IDs are stable within this repository. Qualify upstream references as libmyco IDs. Preserve an ID across clarification and retire it with a reason if the promise is removed. Each row has one primary roadmap assignment and a named verification method. Apply relevant constraints again whenever the path changes. A mapped ID conveys no implementation status.

The four destinations, threaded private messages and groups, followed RSS stream, public profile and composer, packaged speech, publisher XSLT with reader overrides, media allowances and eventual image and video editing are product direction. The detailed contracts below translate that direction into proposed acceptance checks. Treat icons, pixel sizes, optional features, example limits, specific libraries and candidate implementations as open choices unless separately adopted. In particular, group chat is a Myco goal even though its upstream implementation is conditional.

**Core** means required for the stated capability from its first implementation. **Conditional** binds a feature if offered. **Research** requires a recorded conclusion, including a reproducible negative finding where appropriate. **Target** requires measurement before a number becomes a pass threshold. Every adopted device or user cap is binding. Proposed mechanisms and example values can change while the required observation stays fixed.

## Foundation

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| DOC-001 | Core | A reader with only the host checkout can locate intent, constraints, current state, next action and evidence. Each authority is reachable once as a document with one responsibility. Link cycles, broken anchors, duplicate IDs, unmapped work and circular prerequisites fail. | [Graph and handoff](TESTING.md#documentation) |
| TST-001 | Core | Trace each claim through a requirement, disprovable case, method, environment, observation and verdict. A skip, simulated result or narrower platform check cannot pass a broader claim. | [Trace audit](TESTING.md#evidence) |
| TST-002 | Core | Preserve a single local build route with visible feasibility and current artifacts. Before a product build qualifies, real deterministic checks must gate it. Failure or a missing check cannot certify a stale binary. | [Driver faults](TESTING.md#build) |
| ENG-001 | Core | Explain each new production dependency, abstraction or service with a concrete caller, simpler alternatives, failure prevented, lifecycle, ownership and cost. Demonstrate a clean build without optional reference trees, remote inference or test-only packages. | [Cost review](TESTING.md#resources) |
| ENG-002 | Core | Review each deliverable for removable work. Preserve behavior and budgets under the same workload after a change. Record keep, revise, revert or justified no change. | [Comparison](TESTING.md#resources) |
| RES-001 | Target | Report package bytes, incremental cost, startup, idle activity and loaded behavior on stated devices. Include the whole installed artifact and disclose unmeasured components. | [Baselines](TESTING.md#resources) |
| RES-002 | Core | Bound caches, workers, retries, timers, temporary files and per-input work. Saturation cannot silently lose accepted data. Cancellation, failed setup and shutdown release owned resources within declared tolerances. | [Overload](TESTING.md#resources) |

## Shell and navigation

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| UI-001 | Core | Display four named tabs in order, Chats, Feed, My Profile, Settings. Each has a stable identity, visible active cue beyond color, accessible name and an unambiguous heading. Keep Settings last. | [Shell](TESTING.md#navigation) |
| UI-002 | Core | Reflow a selector and detail between one and two panes as usable width changes. Independent scrolling, clipping, input bounds, keyboard clearance and the last visible control must remain correct. | [Reflow](TESTING.md#navigation) |
| UI-003 | Core | Distinguish busy, empty, denied, partial, offline, failed and retry states where applicable. Give a useful next action. No inert control, placeholder or diagnostic can imply completed work. | [State matrix](TESTING.md#navigation) |
| NAV-001 | Core | Restore route, item, scroll anchor, focus and draft across tab changes, incoming updates and resize. If a selection disappears, explain the fallback and return to a valid ancestor. | [Restoration](TESTING.md#navigation) |
| NAV-002 | Core | Back exits a child or transient surface one level at a time. Essential actions have explicit controls. A scroll, gesture cancellation or divider adjustment cannot activate an adjacent item. | [Input paths](TESTING.md#navigation) |
| UI-004 | Core | Settings display effective values and scope. Persist explicit choices locally, explain overrides and preserve prior settings on invalid change or failed write. | [Preferences](TESTING.md#recovery) |

## Inclusive operation

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| A11Y-001 | Core | Expose actual name, role, state, focus, order and actions for essential paths to platform assistive technology. Detect missing canvas semantics and focus traps. | [Screen reader](TESTING.md#access) |
| A11Y-002 | Core | Provide reachable, nonoverlapping controls via touch, pointer, keyboard and supported controllers. Permit alternatives to gestures, sustained pressure and speech. Denied recording permission preserves text use. | [Modes](TESTING.md#access) |
| A11Y-003 | Core | Preserve content, actions, selection and legibility across text scaling, light, dark, high contrast, still presentation and reduced motion. Sound and haptics vary independently. No forced flashing or autoplay. | [Perception](TESTING.md#access) |
| A11Y-004 | Core | Render, edit, wrap, select and delete supported text correctly with real input methods. Never submit a draft just because composition ended. | [Language cases](TESTING.md#access) |
| A11Y-005 | Core | Provide ways to author and access relevant media descriptions, captions or transcripts. Preserve available equivalents when styling or optimizing. Missing media cannot hide text. | [Alternatives](TESTING.md#access) |
| TTS-001 | Core | Package an offline voice for each baseline language claimed. Read messages, threads, unread sequences on request, posts, articles and interface text in useful order on first use. No private autoplay. | [Cold voice](TESTING.md#speech) |
| TTS-002 | Core | Support rate and available voice selection, pause, resume and Stop. Leaving a private context, losing focus or switching playback stops prior output. Failed synthesis releases resources and offers recovery. | [Playback](TESTING.md#speech) |
| STT-001 | Core | Dictate locally from first launch into messages, thread replies, posts and profile edits. Respect caret and selection, allow correction and require deliberate submission. No network or automatic send. | [Dictation](TESTING.md#speech) |
| STT-002 | Core | Cancellation restores the targeted edit. After a target switch, revocation or suspension no late recognition may alter another field, retain raw input or leave capture active. | [Interruption](TESTING.md#speech) |
| VOX-001 | Core | Distinguish dictation, recording an attachment and navigation. Indicate target and state. Provide hold, toggle, cancel and placement alternatives without obscuring controls. | [Intent](TESTING.md#speech) |
| VOX-002 | Conditional | Resolve supported commands locally through existing permission checks. Clarify ambiguity. Partial or ambiguous speech cannot activate a consequential action. | [Commands](TESTING.md#speech) |

## Client and privacy

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| API-001 | Core | Open, cancel, close and reopen via documented public calls. No internal imports, raw library storage access or privileged transport. A lost or locked profile cannot silently become a new identity. | [Lifecycle](TESTING.md#consumer) |
| API-002 | Core | A second consumer using published documentation can reproduce the reference client's publish, follow, offline read and private text operations. Record exact unsupported calls. | [Independence](TESTING.md#consumer) |
| OFF-001 | Core | Open local verified material and settings while disconnected. Preserve drafts, subscriptions and accepted work across suspend, restart and reconnect. Reconcile a missed event without duplicating effects or overwriting a newer state. | [Recovery](TESTING.md#recovery) |
| PRV-001 | Core | No ads, behavioral tracking, engagement pressure, automatic contact uploads or sensitive diagnostics. Separate public identity sharing from private addressing. Never disclose a draft through previews or reports. | [Disclosure](TESTING.md#privacy) |
| PRV-002 | Core | Obtain independent informed consent before advertising or serving public copies. Withdrawal stops future work under that grant. A separate active grant remains inspectable. No private material enters public replication. | [Grant changes](TESTING.md#replication) |
| NET-001 | Core | Restrict application traffic to the permitted onion operations. Host rendering, media, styles, voice, dependencies, redirects and retries must never silently open other paths or expose proxy functions. | [Whole process](TESTING.md#network) |
| NET-002 | Core | On transport loss visibly defer or fail network work within bounds. Allow cancellation. Preserve local reads and recover on permitted reconnect without a direct fallback. | [Outage](TESTING.md#network) |

## Publishing and reading

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| PRO-001 | Core | View and edit display name, avatar and biography. Show posts, media and private drafts separately. Share only the chosen public identity and support a reader preview. | [Profile](TESTING.md#publishing) |
| PUB-001 | Core | Create, recover, preview and explicitly publish short posts and articles with optional enclosures, descriptions and warnings. Label audience and replication consequences. A failure preserves unsent work. | [Composer](TESTING.md#publishing) |
| PUB-002 | Core | Publish RSS through the public API with stable item identity. Show local commit and announcement separately. Reconcile an interrupted attempt without claiming remote visibility or creating a duplicate. | [Round trip](TESTING.md#publishing) |
| FEED-001 | Core | Read followed posts together and per account. Support local ordering, filters, saving, individual articles and preserved position. Disclose missing media independently of readable text. | [Reading](TESTING.md#publishing) |
| FEED-002 | Core | Distinguish verified last seen, expired archive, stale, unresolved, invalid, conflicting and retracted states. Preserve legitimate history under policy. Never label an old copy globally current. | [Revisions](TESTING.md#publishing) |
| FEED-003 | Core | Follow and unfollow a trusted identifier. Persist selection, retain within policy and report gaps. Repeated follow cannot double storage. A shared object or manual save survives release of an unrelated claim. | [Retention](TESTING.md#replication) |
| FEED-004 | Core | Demonstrate independent discovery, attribution and reading through two successive provider departures. Report bounded unavailability when all providers leave and reconcile a newer publication after partition. | [Handoff](TESTING.md#replication) |
| XSL-001 | Core | Support publisher XSLT, global publisher opt-out, standard reader, global and per-feed personal XSLT, preview and reset. Preserve verified content, attribution, access preferences and position offline. | [Precedence](TESTING.md#styles) |
| XSL-002 | Core | Define supported XSLT and output profiles. Reject forbidden resource access and bound processing, memory and rendered output. Fall back to the standard view on unsafe, unsupported or missing input. | [Isolation](TESTING.md#styles) |
| XSL-003 | Research | Demonstrate processor feasibility and portable stylesheet association with an independent reader. Record coverage, resource costs and rejected options. A failed study leaves XSLT implementation open. | [Feasibility](TESTING.md#styles) |

## Conversations

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| CHAT-001 | Core | Approve, decline, inspect and block contacts by intended identity. A stranger, namesake or blocked sender cannot gain private access after restart. | [Consent](TESTING.md#messages) |
| CHAT-002 | Core | Present direct and group rows with time, private preview control and unread status. Open sender-aware history, preserve per-conversation drafts and keep the composer reachable. Offer reply and spoken playback. | [Conversation](TESTING.md#messages) |
| CHAT-003 | Core | Send confidential text to the intended authorized peer. Distinguish local acceptance, uncertain confirmation, recipient acknowledgment and failure. A retry never displays the same accepted message twice. | [Delivery](TESTING.md#messages) |
| CHAT-004 | Conditional | Presence, typing, read receipts and delayed storage require defined consent and expiry. Clear stale indicators. A storage receipt cannot become proof of recipient delivery. | [Signals](TESTING.md#messages) |
| THR-001 | Core | Quote a message, open its dedicated thread, reply in context and return to the parent. Preserve relationships across clients, history reorder and restart. Handle missing or inaccessible parents without disclosure. | [Relationships](TESTING.md#threads) |
| GRP-001 | Core | Support private group chat with explicit membership, sender attribution, ordering, leave and removal semantics. A removed member cannot receive future material under the new policy. Explain past access. | [Membership](TESTING.md#threads) |

## Media

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| DL-001 | Core | Apply declared per-kind and aggregate automatic download limits before and during retrieval. Show size, uncertainty or refusal. Explicit requests remain subject to consent and hard limits. | [Boundaries](TESTING.md#downloads) |
| DL-002 | Core | Count partial, temporary and retained usage across simultaneous requests. Protect existing saves under pressure, stop growth if necessary and explain remediation. | [Pressure](TESTING.md#downloads) |
| MED-001 | Core | Show private file offers with identity, type and size. Require acceptance. Cancel safely. Never expose partial or corrupt files, replace unrelated data or inherit public sharing policy. | [File cases](TESTING.md#downloads) |
| MED-002 | Core | Record, preview, discard, send and explicitly play voice and recorded video. Bound duration, decoded dimensions and memory. Unsupported media cannot trigger external downloads. | [Clips](TESTING.md#downloads) |
| ENC-001 | Core | Prepare a copy under a chosen byte target. Show estimate and measured size separately, preview quality and preserve originals. Never label an oversize result as fitting. Clean up failed and cancelled attempts. | [Size proof](TESTING.md#encoding) |
| ENC-002 | Core | Edit and encode images with crop, resize, rotation, quality, supported format conversion, metadata choices and thumbnail preview. Preserve orientation and access descriptions. | [Images](TESTING.md#encoding) |
| ENC-003 | Core | Trim, crop, rotate, resize and encode video with quality, frame rate, bitrate, thumbnail and caption controls. Keep audio synchronized. Refuse impractical targets with useful alternatives. | [Video](TESTING.md#encoding) |
| ENC-004 | Conditional | Audio editing supports preview, trim, normalization, bitrate and supported format choices. Preserve intelligibility, timing and available transcript on export. | [Audio](TESTING.md#encoding) |
| MED-003 | Research | Record separate feasibility results for calls, conferencing, broadcasts and any claimed Tox compatibility. A negative result cannot authorize weaker network or privacy rules. | [Trials](TESTING.md#experiments) |

## Release

| ID | Class | Observable contract and failure boundary | Verification |
| --- | --- | --- | --- |
| REL-001 | Core | Upgrade supported profiles with identity, subscriptions, pins, settings, drafts and readable history intact. Preserve recoverable prior data on interrupted or unsupported migration. | [Upgrade](TESTING.md#recovery) |
| REL-002 | Core | Publish a reproducible evidence matrix for shipped builds, platform limits, deployment choices, dependency review and independent security review. Withhold unsupported claims and unresolved violations. | [Release](TESTING.md#qualification) |
