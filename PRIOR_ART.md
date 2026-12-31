# Design lineage

This inventory records why a pattern is useful to Myco and where the comparison ends. Revisions identify the material reviewed. They carry no claim of current compatibility or fitness for distribution.

## Reference policy

Study behavior, document the principle in this repository and implement Myco's own solution. For each borrowed idea, name a concrete task, a way the pattern could fail and a check on the resulting application. Never run or package a reference checkout as part of Myco. Avoid dependencies on someone's local filesystem, screenshots or private conversations. Only the separately selected public libmyco API is intended to enter the product from these project checkouts.

## Apparat

[Apparat at 58e10447](https://github.com/cjtrowbridge/apparat/tree/58e10447ccb537eef483302e710ad43c37263c89) uses a game engine for an operational console. Its Comrades page shows how little machinery a familiar chat layout requires.

| Observation | Adaptation and limit |
| --- | --- |
| [Stable tab descriptors](https://github.com/cjtrowbridge/apparat/blob/58e10447ccb537eef483302e710ad43c37263c89/internal/hud/tabs.go) separate ID, icon, label and accessible description. Seven destinations in the reviewed code, Settings last. | Keep a compact four-destination strip and a fixed heading. Preserve identity on translation or icon changes. Test visible labels and assistive names at large sizes. |
| [Icon controls](https://github.com/cjtrowbridge/apparat/blob/58e10447ccb537eef483302e710ad43c37263c89/internal/adapters/gui/tab_icons.go) use 28-unit artwork in nominal 54-unit buttons. A blue active tile sits on a dark navy field. | Start with similar geometry. Add a shape cue to selection. Ensure icons render offline and give every item a visible text alternative. |
| [Comrades data](https://github.com/cjtrowbridge/apparat/blob/58e10447ccb537eef483302e710ad43c37263c89/internal/hud/mockup_sections.go) groups a fictional guide and contacts including Self. Color-outlined rows are easy to target. | Give a row to each conversation. Add a short preview, time and unread state. Consider Note to Self and pinned items. Omit NPCs, cluster status, debug footer and compute controls. |
| [Selector and detail](https://github.com/cjtrowbridge/apparat/blob/58e10447ccb537eef483302e710ad43c37263c89/internal/adapters/gui/master_detail.go) divide the window with a draggable separator or switch pages on a small screen. The mock transcript uses labeled text rows and an inert Send handler. | Retain context through resize and Back. Use speaker-aware blocks, a reachable composer and evidence of actual receipt. A functioning text field cannot prove delivery. |
| The Android Comrades capture from November 2026 shows five tabs, low-contrast section labels and a circular PTT button covering part of a row. A December build capture shows the expanded strip on Projects. | Preserve the family resemblance. Reserve room for speech controls and test the very last row. These captures document different builds. No current hands-on chat trial is claimed. |
| The [speech notes](https://github.com/cjtrowbridge/apparat/blob/58e10447ccb537eef483302e710ad43c37263c89/README.md) describe local Whisper Tiny English dictation and Android playback with packaged Pocket TTS 18M Alba. | Evaluate first-use offline speech, focus, editing and cancellation. Benchmark size, supported languages and quality independently. Neither model nor its runtime has been selected for Myco. |

Apparat also separates durable ownership from the current display. Carry that lesson into offline recovery. Its daemon, cluster permissions, agent sessions, release automation and tab count solve other problems.

## STMPCK

[STMPCK at c1b2914](https://github.com/cjtrowbridge/stmpck/tree/c1b2914c07de5ff1666c81f0f23157bb7b49fc14) puts the shortest route to a chosen activity first. It separates sensory presentation from game rules, gives stillness a place alongside vivid rendering, and protects attention and familiar behavior.

- Keep a reader's place across changes of theme, text size and motion. Verify this with a long post while incoming updates arrive.
- Separate sound, motion and haptics. Give a person who wants rich feedback and a person who wants stillness access to the same operations. Its eight-level game scale is inspiration for a possible appearance control.
- Its [preview strategy](https://github.com/cjtrowbridge/stmpck/blob/c1b2914c07de5ff1666c81f0f23157bb7b49fc14/docs/previews.md) spends work once and limits visible playback. For a feed, use small previews, bounded decoding and no hidden playback. Measure a long scroll, then idle.
- In its [lessons for EBE](https://github.com/cjtrowbridge/stmpck/blob/c1b2914c07de5ff1666c81f0f23157bb7b49fc14/docs/lessons-for-ebe.md), art represents actual state. In Myco a progress indicator should follow real bytes and delivery marks should follow actual acknowledgments.

Game-specific gestures, assets, scoring and store mechanics stay outside the client.

## libmyco

[Specification at 2047cd1](https://github.com/cjtrowbridge/libmyco/tree/2047cd10cb83b75358f194a84d310530d67f1dd4) proposes a small Go library. The roadmap describes an external consumer, publisher-independent discovery, private messaging and a terminal-first Myco demonstration. Its tests call for a second independent consumer. The API names are sketches. No usable module exists at this revision.

| Source contract | Consequence for this client |
| --- | --- |
| [API-001 and API-002](https://github.com/cjtrowbridge/libmyco/blob/2047cd10cb83b75358f194a84d310530d67f1dd4/docs/REQUIREMENTS.md) | Exercise only documented public operations. Treat a missing read, resume or policy operation as a finding. |
| NET, PRV, ID and SEC families | Preserve identity distinctions, permissions and onion-only application exchanges. Check host-created traffic separately. |
| PUB, REP, DSC and STO families | Keep authorship, availability, retention and freshness separate. Verify discovery after two provider departures. |
| MSG, AV and INT families | Keep private attachments separate from public copies. Treat group membership, delayed delivery, calls and interoperability according to their individual evidence. |
| [Engineering](https://github.com/cjtrowbridge/libmyco/blob/2047cd10cb83b75358f194a84d310530d67f1dd4/docs/ENGINEERING.md) and [testing](https://github.com/cjtrowbridge/libmyco/blob/2047cd10cb83b75358f194a84d310530d67f1dd4/docs/TESTING.md) | Measure complete costs, set limits, disprove claims with independent observations and accept negative research outcomes. Its minimal-consumer targets and pure-Go constraints have a different scope from a graphical speech-enabled application. |

## Other influences

- **Signal** is the user's interaction reference for a recognizable conversation list, message grouping, context replies, attachments and group discussions. Thread views are a Myco requirement. No particular Signal version, asset, transport, account model or assurance is assumed.
- **[EBE Boilerplate at 9b692fa](https://github.com/cjtrowbridge/ebe-boilerplate/tree/9b692fa3ad6ffb95aecd0df26c6d7a434717f8aa)** provided the starter source, build matrix, controls guidance and examples. Preserve the local driver and distinguish a compiled artifact from a tested experience. Android packaging needs a chosen application identity. The example games and web chat do not establish platform support.
- **[Agentic Pipelines at ba69eeb](https://github.com/cjtrowbridge/agentic-pipelines/tree/ba69eeb99ee8333d4a1ad349dd598b7d9d8b2b54)** informs planning, explicit ownership and reproducible evidence. Its optional workflows do not add an inference or orchestration requirement to the host.

## Distribution

Keep the current repository license intact. Before shipping, inventory exact versions of libraries, speech runtimes, weights, voices, fonts, emoji, media codecs, artwork and fixtures. Record provenance, modification, distribution terms, notices, relevant review and unresolved obligations for each. Treat embedded assets and downloaded additions separately. A similar app shipping a voice provides no permission to redistribute it here. Decide how distribution and downstream reuse will work before making broad licensing promises. Keep an author's choice of publication terms separate from a device owner's decision to serve a copy.
