# Architecture and ownership

This is the design for the graphical client. The current starter has no node. The pinned libmyco specification describes a future public Go API with unresolved names, storage, protocol profiles and limits. Start with one process and direct calls. The following lines describe responsibilities, without prescribing a package, worker or service per line.

```text
touch · keyboard · controller · assistive actions · local speech
                              ↓
           Myco views, drafts and explicit user actions
               ↙                            ↘
local presentation and media         documented public operations
                                      ↓                  ↑
                            libmyco state and permissions
                            publication and private delivery
                            discovery and onion transport
```

## Ownership

| Fact or operation | Owner | What Myco may do |
| --- | --- | --- |
| Author identity, trusted feed ID, contact credentials, signed revisions | libmyco under the owner's authority | Request setup, inspect public identity and explain trust or recovery decisions. Keep device access, endpoint, publisher identity and private contact distinct. |
| Accepted posts, messages, receipts, membership, subscriptions and verified content | libmyco | Read selected records through public calls. Keep temporary bounded views and restore position by stable ID. |
| Authority to serve, network budgets and retention claims | Device owner through libmyco | Present separate choices, request changes and show effective policy, accounting, conflicts and rejection. |
| Draft text, cursor, unfinished local edits | Myco on this device | Bind to account, audience, conversation and optional parent. Recover after interruption. Discard only on explicit choice or confirmed handoff. |
| Selected views, focus, appearance, accessibility and reading position | Myco | Persist meaningful preferences locally. Derive rows from known content. Rebuild after a notification gap. |
| Capture, transcription, rendering, transforms, encoding and previews | Myco with platform permission | Process explicitly selected inputs locally. Keep originals intact. Track temporary costs, stop and dispose. |
| Original files, notification and recording permissions | User and platform | Request the smallest capability when invoked. Handle cancellation, loss of access and revocation. |

A single My Profile view does not imply one universal identifier. Sharing a feed must not disclose all contacts, a private address or every identity controlled by the device. Display names can collide. Offer the stable public identifier for disambiguation. Resolve backup, rotation, recovery and multi-device authority with libmyco before promising them.

## Public API and lifecycle

1. Open the selected local profile. Create an identity only through intentional setup. A lost key, incompatible profile, failed unlock or interrupted migration needs recovery options. Preserve existing bytes.
2. Show verified local material and settings while the network is unready. Distinguish first use, loading, empty, locked, offline with data and offline without data. Explain missing introductions separately from a failed lookup.
3. Use a documented command for one user intention. Bind the operation to its original actor, target, audience and current authority. Preserve incomplete state and reconcile accepted work by a durable result across restart.
4. Treat updates as prompts to refresh the affected view. After a missed notification or reconnect, reread authoritative records. Handle late results for the old view without moving the current cursor or repeating an accepted effect.
5. On suspension stop capture, release playback and transient work, and preserve drafts. On exit release app resources and close the node. If the node is closed, availability through this device may end. Avoid implied always-on hosting or guaranteed background delivery.

Use a versioned local representation for app-owned preferences and drafts. Serialize snapshot selection with ordering of saves, validate writes and recover the last good state. Test loss of space during replacement. Scope private drafts to their profile and protect them according to the adopted device policy. Avoid storing private data in global settings, crash reports or exports. Resolve protection and deletion policy before real private use.

**Public API gaps to exercise.** A client must be able to enumerate subscriptions, page history, inspect a verified revision and missing enclosures, recover after missed events, inspect or change serving grants, read effective budgets, disambiguate uncertain commits and associate a reply with its parent. The initial API sketch does not settle these operations. Give the library a minimal independent consumer example for each gap. Keep the feature blocked where only private imports, a database shortcut, privileged dialer or duplicate protocol would work. [Verify with a second client](TESTING.md#consumer).

## Network boundary

**Current development exception.** The Android debug APK contacts GitHub directly for [development updates](android.md#development-updates). This discloses request timing and address to GitHub. The following onion-only contract applies to the intended product. Retire or replace direct checks before claiming it.

The proposed library maps typed identifiers to permitted onion service operations. Application exchanges, including discovery, redirects, attachments, retries and media, stay within that boundary. Account separately for required Tor infrastructure. Never substitute an exit circuit, public gateway, normal web request, public swarm, arbitrary proxy, direct peer connection or external name lookup on outage.

The host controls additional surfaces. Keep app icons, fonts, baseline speech and supported decoders local. No automatic URL previews, web fonts, external XML resources, analytics, codec downloads or hidden update probes. A link in an article is content. Treat external handoff as an unresolved explicit policy and keep it inert until decided. Audit optional additions such as voice packs under the same policy. Check actual process behavior independently of library tests in [network trials](TESTING.md#network).

Explain limits honestly. A peer may retain a public copy. Serving a rare item may suggest readership. A signature authenticates evidence for the intended identity without guaranteeing truth, harmless content, global freshness or permanent availability. Do not infer private delivery permissions from network reachability.

## Publication path

1. Compose a draft in My Profile. Confirm the author and public audience. Preview the text, accessible descriptions, proposed styling and separate enclosures. Complete preparation before requesting publication.
2. Through libmyco publish RSS with durable item IDs and verified immutable objects. The proposed model uses IPFS content addressing and a signed IPNS update. A local commit and network announcement are distinct. If announcement fails, keep the local result and offer a safe retry.
3. Follow a trusted feed identifier. A network introduction helps reach peers. It cannot identify the author. Provider discovery must find a willing source without the user supplying that replica's address.
4. Read verified item data with revision, expiry, last check and enclosure coverage. A delivery failure preserves the previous verified view. Identify conflicts at equal sequence, uncertain freshness, a readable expired archive, unresolved names and explicit retractions separately. A replica cannot extend the author's record.
5. Apply local ordering and presentation. Following grants bounded retention of selected verified content. Ask separately before advertising or serving. Explain consequences before activation. Stop new announcements and serves under a withdrawn grant. Show other grants that still apply.

**Example.** Two feeds and a manual save refer to one image. Releasing one subscription removes its claim. The manual save persists. Removing consent to serve affects future offers under that grant independently of whether the bytes are still readable. A new lower allowance may require stopping growth and offering recovery choices. Never discard protected saves silently.

## XSLT boundary

Support publisher-supplied XSLT for RSS, a standard view with publisher styling disabled and user-authored global or per-feed XSLT. Preserve verified source bytes. Styling is a local, replaceable interpretation. The app owns the outer frame, sender, attribution, status, consent, warnings, transfer controls and accessible original.

Proposed path to evaluate before selecting an engine:

```text
verified item or feed + chosen local stylesheet
    → bounded transformation of that publication alone
    → validate allowed semantic output
    → native layout, accessible reading order and speech
```

- Define a versioned stylesheet reference and coverage under the publication format with libmyco. Test exchange without changing the underlying RSS meaning. A client without XSLT must still read the content. No remote URLs are resolved as part of presentation.
- Supply only the chosen public input. Exclude device paths, contacts, private messages, preferences, other subscriptions and secrets. No network or file reads, external entities, script, extension callbacks, dynamic imports or unapproved resource resolution. Apply the same limits to personal styles.
- Bound source and stylesheet lengths, depth, expansion, steps or cancellable execution time, output nodes, text and decoded resources. Establish enforceable controls before accepting a processor. Merely hiding a result from a runaway operation cannot bound the work.
- Reject unsafe or unsupported output, keep the reader usable, explain fallback and retain the user's choice for correction. Preserve focus and anchor by stable item ID. Run the [stylesheet tests](TESTING.md#styles) against actual processors.

Open choices include XSLT version and subset, packaging, output vocabulary and whether a suitable implementation fits each platform. A narrow implementation must document its compatibility. A custom theme language alone would leave XSLT outstanding.

## Private conversations

Authenticate an explicitly approved contact before private exchange. Scope authorization to the operation and audience. Keep publication data and private messages separate even when they refer to the same person or matching bytes. Private attachments need recipient acceptance and budget checks. Never route them through public replication.

Model a send as a draft, submission, local acceptance and a separate confirmation or failure. If the outcome is uncertain, show that state and reconcile before retry. A mailbox storing ciphertext proves storage only. A remote acknowledgment needs documented scope. Read receipts, typing and presence need separate permission if offered.

**Thread proposal.** Exchange a stable message ID, conversation ID and optional parent ID within the same authorized conversation. Derive the thread view from verified relationships and preserve ordering across clients. Display a missing, inaccessible or removed parent without exposing unauthorized text. Reject cross-conversation references and cyclic traversal. Bound deep histories. Agree on wire representation, history and recovery semantics with libmyco before claiming interoperable threads.

Groups require explicit membership, an ordering rule, leave and removal behavior, and a statement of which prior history remains visible. On reconnect recheck membership before applying queued actions. A removed participant must not receive future material under the new membership. Delayed delivery across non-overlapping sessions is a separate capability with consent, storage, expiry and duplicate-handling decisions.

## Media budgets

Separate the sender's publication limit, a suggested optimization target, the recipient's automatic transfer policy and the device's retention and serving allowances. Recommended size can never guarantee automatic receipt.

- For public content, evaluate media kind, current connection policy, user and feed preferences, byte cap, remaining aggregate allowance and available working space. A hard limit wins. Unknown size or an over-limit file waits for a decision. Manual approval cannot override hard resource limits.
- For private content check the recipient's grant first. Never interpret a public download setting as permission for private transfers. Retention and forwarding remain independent.
- Check actual bytes during transfer. Account for concurrent reservations, previews, partial files, indexes, decoded dimensions, frame count, duration, scratch space and final storage. Keep the text usable when media is missing or declined.
- Preserve originals. Try pass-through when eligible, then the least destructive edit that meets size and quality constraints. Reserve scratch space, encode locally, measure the result, preview, then publish the selected version through the public API. Clean up on cancellation and restart. If no acceptable result fits, offer a trim, changed quality, explicit larger publication where permitted or cancellation.

A clip target can be estimated from remaining bytes after audio and container overhead divided by duration. Variable encoding makes the measured output decisive. Use finite attempts and keep the user in control of quality and costs.

### Candidate allowances for experiments

These are test inputs from the initial design discussion. They grant no download permission and set no shipping defaults. Use decimal units (1 KB = 1,000 bytes and 1 MB = 1,000,000 bytes). Keep text parser limits independent of automatic transfer policy.

| Object | Candidate automatic ceiling per object |
| --- | --- |
| Avatar or thumbnail | 128 KB |
| Text post | 256 KB |
| Still image | 1 MB |
| Animated image | 2 MB |
| Voice recording | 2 MB |
| Audio attachment | 5 MB |
| Recorded video | 10 MB |
| Other or unknown attachment | Manual |

Try these with unmetered Wi-Fi, metered service and roaming. Compare per-account, conversation and group adjustments with simpler global policies. A stricter applicable policy wins. A manual-only choice wins over an automatic allowance. Classify from verified data before decoding and handle a mismatch conservatively. Evaluate a rolling aggregate byte allowance alongside disk and peak-memory limits. A thousand small images can overwhelm a low-end device even if each meets the per-item cap.

For example, with an image cap of 1,000,000 bytes and only 600,000 bytes left in the rolling allowance, a 700,000-byte image waits. Show the binding reason and when the allowance resets. A user can defer, decline or change an authorized preference. Never implicitly spend tomorrow's budget. Select initial defaults only after [boundary and pressure trials](TESTING.md#downloads).
