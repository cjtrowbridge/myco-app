# Myco

**A demoscene-simple ipfs-over-tor rss pubsub and chat client that comes with everything built-in. It's a peer-to-peer signal + twitter with no servers or organization.**

Use **Chats** to talk privately with a person or a group, **Feed** to read people you follow, and **My Profile** to write something of your own. Choose how the app looks, what it reads aloud and how much of your device to share in **Settings**. The aim is to make everyday communication work on modest hardware, including for people who rely on speech, assistive technology or an intermittent connection.

**Status — local interactive sample.** The [app](cmd/app/main.go) uses an [Amanita icon](logo.svg) and four tabs. Open Field Notes, edit a draft and return after visiting Feed. Hide and restore a conversation to try the missing-selection fallback. Drafts and text size last only for this session. Messaging, publishing and speech remain unimplemented. The Android development build makes direct HTTPS requests to GitHub for [update checks](docs/android.md#development-updates) at startup, on opening Settings and on manual request. See [Pixel 4a results](journal/first-myco-build.md) and the [roadmap](ROADMAP.md#milestones).

## What makes a reader part of the press?

Alice publishes a neighborhood bulletin. Bob follows her, keeps recent posts and chooses to make those public copies available to others. Alice switches off her phone. Charlie has Alice's feed identifier and a way into the network. He can discover Bob's copy and check Alice's authorship independently. If Charlie also agrees to share, the next reader can get the bulletin after Bob disconnects.

That's the experience we want to prove. Reading yesterday's cached article on Bob's phone is a useful first step. The decisive test is a **new reader** finding it after the publisher leaves, without anyone telling them where the copy lives. If every willing host goes offline, Myco should say what's still readable here and what it cannot fetch.

A reader might prefer large type and spoken articles to a publisher's visual theme. They might keep text offline, skip a large clip and decline to serve anything. All are full participants. Someone who posts a video should see whether it fits a recommended download allowance and be able to make a smaller copy before publishing.

## One client among many

libmyco is the mycelium. Myco is one mushroom. The proposed Go library handles identity, authenticated RSS updates, content addressing, discovery, consent, replication and private delivery over Tor onion services. Myco supplies the reading, composing and conversation experience. Any other client should be able to perform the same network operations from the documented public API. A missing operation is valuable feedback for the library.

Myco should feel familiar to someone who uses Signal. Apparat's compact tab strip and responsive conversation selector give the app a visual starting point. STMPCK informs its economy, sensory choices and respect for attention. These references guide design. They imply no protocol compatibility, security equivalence or runtime dependency.

## Foundational commitments

1. **Demoscene first.** Spend as little code, memory, storage, bandwidth, energy, setup and attention as a complete, readable solution requires. Count the work moved into dependencies or onto other people.
2. **Prove it works.** Decide how to observe success, failure and recovery before implementing a claim. Use independent checks where a component could agree with its own mistake.
3. **Simplify continuously.** Trace a whole operation, remove redundant work and repeat the same measurements and regression checks. Stop once the outcome and budgets hold.
4. **Build access in from the start.** Support real assistive technology, adjustable text, sensory preferences and packaged offline speech input and output. A person must be able to decline the microphone and still participate.
5. **Keep the path short.** Open a conversation, read a post or start writing without learning about peer discovery, codecs or storage internals.
6. **Show what changed.** Use direct interaction and clear feedback. Pair icons, color, sound and motion with equivalent descriptions or controls.
7. **People own their participation.** Authors control publication. Readers control ordering, filtering, what they keep and what they serve. Messaging requires consent.
8. **Cooperate by choice.** Explain the benefit, resource cost and possible disclosure before offering a copy to others. Let people withdraw without losing their own reading access.
9. **Readers control presentation.** Support publisher XSLT, a standard reader and personal overrides. Changing styles preserves content, attribution, reading position and accessibility choices.
10. **Respect privacy and attention.** No ads, tracking, telemetry, compulsory engagement, manufactured urgency or automatic contact uploads. Keep private conversation and public publishing visibly distinct.
11. **Expect interruption.** Open local material promptly. Preserve drafts, subscriptions and accepted work through suspension, disconnection, restart and upgrades.
12. **Report only what is known.** Distinguish local acceptance from remote receipt, an archive from current information and missing media from missing text. An author check cannot prove a statement true or a replica permanent.
13. **Make efficiency cooperative.** A smaller attachment saves work on every device that receives it. Offer useful quality at a target size, preserve originals and respect each recipient's limits.
14. **Stay an ordinary client.** Use documented public calls. Another application must be able to reproduce the underlying operations without privileged access.
15. **Protect continuity and choice.** Preserve established behavior and user data, describe format limits and keep publications readable across different clients and themes.
16. **Keep development small.** Give each decision one home. Use the shortest plan and smallest meaningful check that protect the outcome. Keep expensive test machinery out of the distributed app.

## Build the sample

Use Python 3.10+, Go compatible with the [module's Go 1.26.4 directive](go.mod) and host development libraries for Ebitengine v2.9.9. A native Linux desktop build needs a C toolchain and the relevant graphics and X11 development headers. Initial toolchain and module downloads may need network access. From the checkout root run the following, using `python` on Windows if appropriate.

```sh
python3 -m unittest discover -s scripts
python3 scripts/build.py
python3 scripts/run_artifact.py --list
```

The first command checks documentation and build-driver behavior. The second requires those checks, session tests and Go vet before it attempts every feasible target and reports exclusions under `reports/build/`. Look under `releases/{goos}/{goarch}/app/` for successful artifacts. Use `make build` on Unix for the same build or `python3 scripts/run_artifact.py --fresh` to build and launch the host demo. See [development commands](scripts/README.md) and [build and release notes](playbooks/build-and-release.md). Android packaging requires additional setup. No deployment is configured.

A plain checkout suffices for the documentation and desktop sample. To inspect the pinned library, run `git submodule update --init libmyco`. The optional governance framework, reference checkouts and any model service are unnecessary for the above commands.

## Find a decision

| Question | Owner |
| --- | --- |
| How should a human or agent change this project? | [Contributor instructions](AGENTS.md) |
| What works, what's next and what depends on libmyco? | [Roadmap](ROADMAP.md) |
| What did we learn from existing applications? | [Prior art](PRIOR_ART.md) |
| Who owns the data, operations and authority? | [Architecture](docs/ARCHITECTURE.md) |
| How do we choose and simplify implementations? | [Engineering](docs/ENGINEERING.md) |
| What does each screen show and do? | [Interface](docs/INTERFACE.md) |
| How should speech, input and assistive technology work together? | [Accessibility](docs/ACCESSIBILITY.md) |
| What exactly has to be true? | [Requirements](docs/REQUIREMENTS.md) |
| How will we know? | [Verification](docs/TESTING.md) |

For example, trace [media preparation](ROADMAP.md#media-and-distribution) to the [encoding contract](docs/REQUIREMENTS.md#media) and its [boundary tests](docs/TESTING.md#encoding). Each promise is a goal until supported by evidence for a named build and device.

## License

The repository contains [CC BY-NC-SA 4.0](LICENSE). No license change is proposed by this documentation. See [provenance and distribution decisions](PRIOR_ART.md#distribution) for open questions about reuse and bundled materials.
