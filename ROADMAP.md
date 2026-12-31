# Myco roadmap

The first useful product proof is a person reading a publication from a willing reader after the author disconnects. The first engineering proof is smaller. Put the four destinations on screen, move between them and keep the user's place through interruption. Prove this with a tiny local example before adding network dependencies.

**Current checkout.** A00 and the local A01 demonstration have [build and Pixel 4a evidence](journal/first-myco-build.md). The upstream library at `2047cd1` remains a specification. No live exchanges are implemented.

## Milestones

A rows belong to this app. M references describe the upstream library roadmap at the pinned revision. **Needs** lists direct app prerequisites for the complete outcome. A dash means no app prerequisite. Independent sketches and small feasibility trials can run earlier with synthetic input. Evidence for fixtures, actual integration and physical devices stays separate.

| ID | Observable outcome | Needs | libmyco or external prerequisite | State and main uncertainty |
| --- | --- | --- | --- | --- |
| A00 | Navigate the governing set, check its structure and run real host gates | — | None | Verified · local gate |
| A01 | Open four tabs and return to a sample selection | A00 | None | Verified local sample · [A00 and A01 execution plan](plans/past/2026-12-30-23-49-50_first-myco-build.md) |
| A02 | Operate the same views on narrow and wide screens with assistive input | A01 | Platform semantics and text input | [Shell interactions](plans/past/2026-12-31-01-13-09_shell.md) · [Pixel checks](journal/shell.md) · [Swipe plan](plans/past/2026-12-31-01-27-00_swipes.md) · [Refresh plan](plans/past/2026-12-31-01-30-00_refresh.md) · [Composer](plans/past/2026-12-31-01-41-00_composer.md) · [Tab selection](plans/past/2026-12-31-01-56-28_tab-selection.md) · [Error reporting](plans/past/2026-12-31-12-13-00_errors.md) · [Voice memo posts](plans/past/2026-12-31-14-45-30_memo-posts.md) · qualify assistive operation |
| A03 | Read and dictate locally from first launch | A02 | Packageable offline runtimes and models | [Speech and drafts](plans/past/2026-12-31-02-00-00_speech-drafts.md) · [Android evidence](journal/speech-drafts.md) · quality, license, language and footprint trials |
| A04 | Open and recover a local profile through published calls | A00 | M01, M02, M03b before live traffic | Waiting · no importable library |
| A05 | Preview a profile, create a draft and publish locally | A02, A04 | M05a, M06a | Waiting · item and profile representation |
| A06 | Read verified posts and offline archives | A05 | M05b, M06b and M07a for live subscriptions | Waiting · query and coverage API |
| A07 | Use publisher and personal XSLT with accessible fallback | A06 | Portable stylesheet association | Planned · processor isolation study first |
| A08 | Follow, keep and optionally serve under limits | A06 | M07a, M07b | Waiting · grant inspection and withdrawal |
| A09 | Demonstrate independent discovery after two departures | A08 | M04b, M08a, M08b | Waiting · discovery unproven |
| A10 | Establish contact and exchange private direct text | A02, A04 | M09a, M09b | Waiting · history and receipt semantics |
| A11 | Exchange replies and navigate a persistent thread | A10 | Public message reference contract | Waiting · interoperability gap |
| A12 | Conduct private group discussions with membership changes | A10, A11 | M12a | Waiting · conditional upstream, intended product capability |
| A13 | Accept files and recorded messages under download limits | A08, A10 | M10b, M11a, M11b | Waiting · media and file policy |
| A14 | Prepare and preview an image under a target size | A13 | Selected media profile | Planned · quality and temporary cost |
| A15 | Edit and fit a recorded video to a budget | A14 | Selected codecs and devices | Planned · encode time, heat and memory |
| A16 | Repeat the reference operations in independent applications | A09, A10 | M13 terminal demonstration | Waiting · public API parity |
| A17 | Decide which advanced communication modes are viable | A10, A13 | M14–M16 as applicable | Research · individual negative conclusions valid |
| A18 | Qualify a declared release scope on actual devices | A03, A07, A12, A15, A16 | M17 for stable library claims | [Delivery plan](plans/past/2026-12-31-01-04-09_android-directory.md) · [Android development checks](journal/android-updates.md) · release pending |

This sequence separates local profile access from network readiness. A10 can proceed alongside publication work when its own prerequisites hold. A17 is outside the critical path. Include each research dependency only when claiming that capability. An early, explicitly scoped preview can collect evidence without representing completion of A18.

## Acceptance map

Each ID below has one primary assignment. Carry it forward on every affected path. Apply the [engineering review](docs/ENGINEERING.md#demoscenization-review) and [evidence rules](docs/TESTING.md#evidence) from the outset. Exercises below identify a useful stopping point and a failure worth catching.

### First working slice

- **A00** — [DOC-001, TST-001, TST-002](docs/REQUIREMENTS.md#foundation). Check the documentation, run the driver regressions, then add a failing first app test and prove the local build gate stops before compiling on failure. The inherited driver and separate test commands alone leave that last obligation open.
- **A01** — [UI-001, NAV-001](docs/REQUIREMENTS.md#shell-and-navigation) and [ENG-001, ENG-002, RES-001, RES-002](docs/REQUIREMENTS.md#foundation). Replace the starter in the first product change. Exercise [tab identity and restoration](docs/INTERFACE.md#shell) using two fictional conversations and one local sample post. Measure against the starter. No speech or node required for this limited proof.
- **A02** — [UI-002, UI-003, UI-004, NAV-002](docs/REQUIREMENTS.md#shell-and-navigation) and [A11Y-001, A11Y-002, A11Y-003, A11Y-004](docs/REQUIREMENTS.md#inclusive-operation). Focus the second conversation, type a draft, switch tabs, resize across the split threshold and return. Remove the selected item. Confirm a safe fallback, an announced reason and usable input on a real target.
- **A03** — [TTS-001, TTS-002, STT-001, STT-002, VOX-001, VOX-002](docs/REQUIREMENTS.md#inclusive-operation). Launch offline with packaged speech. Read, pause, dictate, correct and cancel. Change targets mid-utterance and observe where late results go. Test navigation commands separately if included.

**Next action.** A02 should exercise the [accessible input paths](docs/TESTING.md#access) on the existing shell, starting with TalkBack, focus restoration and keyboard navigation.

### Publication and conversation

- **A04** — [API-001, OFF-001, PRV-001, NET-001, NET-002](docs/REQUIREMENTS.md#client-and-privacy). Open offline, interrupt a write, reopen a damaged profile and cancel setup. Mark live network checks blocked until the permitted transport exists. Apply host privacy restrictions to every earlier prototype.
- **A05** — [PRO-001, PUB-001, PUB-002](docs/REQUIREMENTS.md#publishing-and-reading). Preview the public audience, save a draft, commit locally, interrupt announcement and resume without duplicate posts. Inspect the public result from another reader.
- **A06** — [FEED-001, FEED-002](docs/REQUIREMENTS.md#publishing-and-reading). Read two accounts with overlapping media. Disconnect and open an expired archive. Keep a valid text item readable after a bad enclosure or conflicting revision.
- **A07** — [XSL-001, XSL-002, XSL-003](docs/REQUIREMENTS.md#publishing-and-reading). Start the [processor study](docs/ARCHITECTURE.md#xslt-boundary) with one local fixture. Then exchange a styled feed, override it and reject an unsafe style while keeping text and identity visible. Keep support open if no processor qualifies.
- **A08** — [FEED-003](docs/REQUIREMENTS.md#publishing-and-reading) and [PRV-002](docs/REQUIREMENTS.md#client-and-privacy). Compare two subscribers with different serving choices. Withdraw one grant. Verify what a peer can retrieve and which local saves survive.
- **A09** — [FEED-004](docs/REQUIREMENTS.md#publishing-and-reading). Run the [four-reader handoff](docs/TESTING.md#replication) through actual controls and independent stores. Remove the last provider. Supplying the replica address or reusing a warm cache fails the discovery claim.
- **A10** — [CHAT-001, CHAT-002, CHAT-003, CHAT-004](docs/REQUIREMENTS.md#conversations). Approve, exchange, disconnect before confirmation, reconcile and block. Verify the recipient count. M10a governs optional signals. M12b is required for delivery across non-overlapping sessions.
- **A11** — [THR-001](docs/REQUIREMENTS.md#conversations). Exchange quoted replies, navigate into and out of a thread, restart and reconcile a missing parent. A local-only visual grouping leaves the contract open.
- **A12** — [GRP-001](docs/REQUIREMENTS.md#conversations). Test a group thread, remove a disconnected participant and reconnect. Verify subsequent traffic and disclosure of earlier history. Escalate any need to change the membership contract.

### Media and distribution

- **A13** — [DL-001, DL-002, MED-001, MED-002](docs/REQUIREMENTS.md#media) and [A11Y-005](docs/REQUIREMENTS.md#inclusive-operation). Cross byte limits, deny a file, cancel a transfer and recover space. Apply download caps before enabling **any** automatic media, including earlier feed experiments. Keep media manual until the relevant checks hold.
- **A14** — [ENC-001, ENC-002](docs/REQUIREMENTS.md#media). Offer the shortest useful image workflow. Verify the encoded file and its description, preserve the original and handle an impossible budget.
- **A15** — [ENC-003, ENC-004](docs/REQUIREMENTS.md#media). Trim and re-encode video with captions. Check sync, quality, output bytes and cancellation. Qualify audio tools separately if offered.
- **A16** — [API-002](docs/REQUIREMENTS.md#client-and-privacy). Honor libmyco's terminal-first demonstration. Use the graphical application as the candidate second independent consumer. Run publish, follow, offline read and private messaging from both. Local UI experiments can proceed earlier. Resolve any change to the upstream sequence explicitly before claiming M13.
- **A17** — [MED-003](docs/REQUIREMENTS.md#media). Separate voice, video, group, broadcast and stock-client studies. Measure one narrow mode at a time. Record unsupported outcomes without changing privacy or network commitments.
- **A18** — [REL-001, REL-002](docs/REQUIREMENTS.md#release). Rehearse migration, perform [qualification](docs/TESTING.md#qualification) and document actual supported combinations. A working cross-build cannot establish device behavior.

## Decisions to settle with evidence

| Before | Decision and smallest useful trial |
| --- | --- |
| Locking the widget stack | Compare direct Ebitengine controls with a focused UI dependency on one editable, accessible conversation across two widths. Test real platform semantics before scaling the design. |
| Selecting models and platforms | Try packaged local speech on a constrained device. Record languages, terms, cold latency, footprint and usability. Choose first release targets from evidence. |
| Taking real user data | Resolve account recovery, draft protection, public identifiers, notification previews, migration and data removal limits. |
| Committing to stylesheet compatibility | Compare XSLT processors and document accepted input, safe execution limits, output and fallback. Demonstrate personal overrides independently of publisher availability. |
| Enabling automatic media | Adopt measured limits by type and connection, aggregate allowance, decoded caps, reservation policy, suggested encoder targets and quality floors. |
| Promising distribution | Decide release destinations, signing, terms for software and bundled assets, update behavior and independent review. A mandatory central host, ads and behavioral analytics are outside product scope. |

### Ideas without a delivery commitment

Consider private message editing, reactions, disappearing messages, public replies, citations, reposts, custom ranking and additional speech languages only after specifying authority, interoperability, access and cost. For example, a local expiry timer cannot promise erasure from another device. Keep these ideas distinct from private thread references and the required ability to override presentation. Preserve ordinary text, recorded media and accessible interaction independently of any live call experiments.

## Closing work

Link an active plan only when starting a coherent outcome. Record the exact revision, environment, passed cases, failures, resource costs and limits in the plan or journal. Update the affected state and link the evidence here. Keep blocked and conditional cases explicit. A feasibility decision closes only the research question. Preserve separately useful results even if a larger integration remains unavailable.
