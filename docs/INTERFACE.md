# Interface and interaction

A person should recognize a messaging app as soon as they see Chats. They should be able to open a post, read it in a preferred style, start a private reply or write a publication without understanding how a node works. This is a design specification. All names and messages in the wireframes are fictional. Exact icons, dimensions, example text and default sorting are proposals to test.

## Shell

Explain failures where the person can act on them. Name the operation, give the specific cause and suggest a safe next step. If the cause is unknown, identify the last confirmed stage without guessing. Keep private content, paths and raw exceptions out of messages and logs. Show the whole explanation and expose it to assistive technology.

Keep a compact top strip in a fixed order. Use stable internal IDs independent of translation or icon. Give every tab an accessible name, selected state and visible focus. Keep an option for visible text labels. Pair selected color with a second cue such as an underline. Settings stays last. Start a fresh ordinary session in Chats unless a deliberate destination was chosen.

| ID | Proposed icon and visible title | Main activity | Wide selector → content |
| --- | --- | --- | --- |
| `chats` | 💬 Chats | Open or start a conversation | Conversations → history or thread |
| `feed` | 📰 Feed | Read followed accounts | All, accounts, saved → stream or article |
| `profile` | 🍄 My Profile | See my profile and create a post | Profile, posts, drafts, media → selection or editor |
| `settings` | ⚙ Settings | Control this device | Categories → controls |

**Local sample controls.** Swipe left to advance one tab or right to return. Stop at either end. Ignore a gesture begun before the preceding swipe has drawn. A later tap must never trigger a queued swipe. Keep development labels out of visible and accessible control names. Both Chats and Feed have 🔍 search and 🗄️ sorting and filtering. Toggle the order or cycle the category. Closing search clears its query. Each list keeps its own selection. In a conversation, type directly in the composer and tap Send on its right. Messages stay in memory for that conversation.

**Refresh.** On Chats, Feed and My Profile, drag down when the content is already at the top. Reveal the arrow between the tabs and the page. Release with the entire disc visible to refresh. Retracting the gesture below the threshold cancels it. Rotate the arrow during refresh and show a tappable retry message if the read fails. Preserve content, drafts and filters. F5 provides a keyboard shortcut. Settings has no page refresh. The current app rereads bundled records and combines them with session edits. Remote synchronization remains pending.

Float a shared toolbar above the bottom safe edge and keyboard. Space ✏️ (text), 🎤 (memo), 📷 (photo), 📹 (video) and 📝 (drafts) equally. Text and voice replace the entire content area and toolbar while leaving all tabs available. No tab appears or announces itself as selected during composition. Cancel restores the previous tab. Choosing any tab, including the current one, dismisses the composer without posting. Save unfinished posts on Back, tab change or suspension. Give each new post a separate identity. Drafts lists recent text and voice entries first and reopens the original entry for editing or review. Explicit Cancel removes that draft. Keep Post, red Cancel and the small Dictate button in that order under the text area. Dictate turns into Stop during capture. Read / Stop plays the current editor text on demand. Show a live input level waveform during dictation and memo capture. Put memo transcription under the recording controls. Review speech for errors before posting. Record, stop and review a voice memo separately from dictation. Only Post adds an entry to My Profile. Android delegates photo and video to the device camera. No capture returns to Myco yet. Local posts and messages expire with the sample session.

Published voice memos show 🔊 Voice Memo beside a Play button. Only the playing memo shows Stop. Wrap the transcript in quotation marks and omit the quote when there is no transcript. Keep the original transcript unchanged.

**Visual vocabulary.** Begin with Apparat's deep navy background, slate rectangular panels, thin group outlines, square icon tiles and prominent left-aligned heading. Use comfortable spacing within each control and larger gaps between groups. Keep the screen quiet, with no diagnostic footer, default decorative animation or reliance on color. Let the content provide most of the visual interest.

| Starting token | Value | Use and review |
| --- | --- | --- |
| Background | `#0F121C` | Main field |
| Panel | `#191E2E` | Conversation rows and incoming messages |
| Active | `#3E6096` | Selected tab and starting color for outgoing blocks |
| Primary text | `#FFFFFF` | Names, body and controls |
| Secondary text | `#94A0B8` | Timestamps on dark surfaces, subject to contrast checks |

Define distinct roles for focus, selected row, unread, requests, progress, warning and failure. Use text or shape alongside any accent. Retest every foreground against its actual surface, especially muted text on a blue tile. Supply light and high-contrast alternatives. Themes may change visual properties without moving an operation, changing its meaning or concealing a warning.

**Dimensions to try.** Begin with 28 logical units of icon artwork in 54-unit targets. Prefer all four visible without scrolling. Use measured text, safe areas, scale and target size to decide when to reflow, including large labels. Test Apparat's 760 logical units of available content width as a starting point for two panes. Collapse earlier if either pane becomes unusable. Keep a single source of geometry for paint, clipping, pointer targets and focus.

### Navigation behavior

- Keep tabs and current page heading outside the scrolling body. Put the relevant title on a child page. A visible Back button and platform Back return one level, dismissing an active transient surface first. Avoid stacked copies of the same destination.
- Remember the selected ID, child route, focused element, reading anchor and draft independently for each tab. Switching tabs suspends the view. Returning restores it. If an item vanishes, explain and return to its nearest valid parent.
- Narrow screens alternate list and detail at full width. Wide screens keep both, independently scrollable. A draggable divider may adjust usable widths. Supply a non-drag alternative. Resizing keeps the current selection and editor. Threads reuse detail space.
- Keep controls reachable above the input method, safe areas and speech affordance. Distinguish dragging from tapping. Provide visible controls for any essential swipe, long press, shortcut or voice action.
- Do not auto-open a new incoming item. When reading older content, show a reachable new-items indicator. Maintain the anchored item and offset until the person chooses to move.
- Show loading with a bounded way out, a useful empty action, and a retry for failure. Preserve usable local content while refreshing. Keep ordinary activity visible without covering controls or relying on a transient toast.

## Chats

### Narrow list

```text
[💬] [📰] [🍄] [⚙]
Chats                         + New
[ Search conversations             ]

PINNED
┌──────────────────────────────────┐
│ Note to Self                     │
│ Seed order for next year         │
└──────────────────────────────────┘
CONVERSATIONS
┌──────────────────────────────────┐
│ Alice                     10:42  │
│ Sounds good!           2 unread  │
└──────────────────────────────────┘
┌──────────────────────────────────┐
│ Community Garden · group         │
│ Bob · Which gate?      3 unread  │
└──────────────────────────────────┘
[ Contact requests (1)             ]
```

Use large outlined rows with a name, optional avatar, local preview, timestamp and explicit unread count. Consider one recency-ordered list for groups and individuals with optional filters, pinned rows, Note to Self and local search. Allow sensitive preview suppression. Never sort by engagement. New opens choices for an intended contact or group. If there are no conversations, explain how to accept an invitation or add a contact. A request needs an explicit decision before communication. Provide identity inspection, decline and block.

### Narrow conversation

```text
[💬] [📰] [🍄] [⚙]
[‹ Back]  Community Garden     [More]
                 Today
┌────────────────────────┐
│ Alice            10:30 │
│ Which gate tomorrow?   │
└────────────────────────┘
[3 replies · Open thread]
           ┌────────────────────────┐
           │ You                    │
           │ East gate, around noon │
           │ 10:32 · Acknowledged   │
           └────────────────────────┘
[Bob · Voice clip · 0:12]     [Play]

[+] [ Write a message… ] [Mic] [Send]
```

Use left-aligned incoming and right-aligned outgoing blocks with speaker names in groups and a nonspatial spoken equivalent. Wrap long text and preserve paragraph breaks, selection and literal punctuation. Timestamp and delivery status are subordinate but discoverable. Keep a fixed, growing composer with a bounded height, then scroll its text. Retain the intended audience when the keyboard appears.

### Wide conversation

```text
[💬] [📰] [🍄] [⚙]
Chats                    + New
┌─────────────────────────┬─────────────────────────────────────────┐
│ Search                  │ Community Garden · Group        [More] │
│ PINNED                  │                                         │
│ Note to Self            │ Alice · Which gate tomorrow?            │
│                         │ [3 replies · Open thread]               │
│ CONVERSATIONS           │                                         │
│ Alice                 2 │                You · East gate at noon  │
│ > Community Garden    3 │                         Acknowledged    │
│ Charlie                 │                                         │
│                         │ Bob · Voice clip · 0:12          [Play] │
│ Contact requests      1 │                                         │
│                         │ [+] [ Write a message… ] [Mic] [Send]  │
└─────────────────────────┴─────────────────────────────────────────┘
```

**Reply and thread.** Offer Reply, Open thread, Read aloud and Copy from an accessible message action. Reply shows a removable, speaker-labeled quotation above the composer. A thread shows the source once and orders replies below it. Identify the thread target in the composer. Back returns to the originating message with focus there. A missing parent gets a neutral placeholder. Never leak text across a membership boundary. If the user loses permission, stop submission and explain draft recovery.

**Delivery.** Preserve a draft until local acceptance. One accepted operation has one visible message, even on retry. Use terms such as Pending, Accepted here, Acknowledged, Confirmation unknown and Failed with details and a safe next step. Acknowledged describes the supported recipient acknowledgment. Only show read status with explicit support and permission.

**Groups.** Show name, participant context, authorized membership actions and visible Leave. Explain what happens to prior history. Distinguish group membership from following a publisher. For blocked contacts, removed members and unavailable capabilities, make the reason clear and prevent stale controls from acting. File offers show type, bytes, sender, acceptance, decline and progress with Cancel. Recorded speech requires its own explicit action.

## Feed

Open directly on the combined stream on a phone. Offer the selector as a child view. Start with most recent first, stable ties and an explicit fallback for unknown times. Show local freshness independently of a publisher's date. Preserve place when refreshing or changing order. Provide filtering by account or content type, access to saved posts and individual profiles. With no subscriptions, offer Follow using a trusted identifier. Explain separately when a network introduction is needed.

```text
[💬] [📰] [🍄] [⚙]
Feed                  [Filter] [Follow]
Offline · checked yesterday
┌─────────────────────────────────────┐
│ Alice · Garden journal              │
│ First flowers                       │
│ The beds near the gate opened today.│
│ [Photo · 640 KB · View]             │
│ [Read] [Save] [Appearance]          │
└─────────────────────────────────────┘
│ Weekly walk · clip 48.6 MB          │
│ Above your automatic limit          │
│ [Download 48.6 MB] [Keep text only] │
```

A row carries the author, publication, time, title or lead, media summary and any material qualification. Let short posts stand alone. Open long posts at readable width with headings, paragraphs, media descriptions and a route to the original accessible text. Save means protect a local copy under the stated policy. Explain partial coverage. Sharing a reference, serving copies and sending a private message are distinct actions. Public reactions, replies and reposts need explicit format support before offering them.

**Follow flow.** Inspect the intended publisher and identifier. Offer bounded offline retention and separate media preferences. Explain what peers might infer and offer an independent serving choice. Confirm and show coverage. Unfollow explains which saves remain and which grant will end. Retraction changes the current publication view. An older retained copy stays visibly historical according to policy.

**Styles.** Offer Standard, Publisher and Personal choices with a preview, reset and an always-reachable plain reader. Support global opt-out, global personal XSLT and per-feed personal XSLT. Apply constraints in this order:

1. Safety, resource policy, protected application controls and explicit accessibility choices always hold.
2. A deliberate Standard or plain-reader selection bypasses styling. A global publisher opt-out prohibits publisher styles across feeds.
3. An explicit per-feed selection wins over an inherited default within those constraints. A personal per-feed theme wins over a global personal theme.
4. Inherit a global personal choice where applicable. Use an allowed publisher style when requested or enabled and no higher choice applies.
5. If a selected transformation is absent, unsafe or unsupported, fall back directly to Standard, explain the issue and offer to change it. Never silently try a different custom theme.

A blocked publisher theme may still coexist with a locally selected personal theme. Preview changes against a long article, a short post and missing media. Newspaper, large-print, gallery, monochrome and podcast layouts are ideas for fixtures. Keep app-owned sender, warnings and consent outside transformed content.

## My Profile

```text
[💬] [📰] [🍄] [⚙]
My Profile                     [Edit]
[Avatar] Alice · Garden journal
Notes from the east gate
[Share public profile]     [Preview]
[             + Create post          ]
[Posts] [Media] [Drafts]
First flowers · Published locally
               Announcement pending
```

Scroll the heading, photo, name, biography and posts together under the tab strip. Show display name, avatar, biography, public identifier, publication history and a prominent Create post action. Explain the public fields before saving. Offer a shareable public identity with selectable text and an optional QR representation. A private contact invitation is a different action. Keep drafts and private details out of public previews and profile sharing.

**Create.** Choose the author if necessary. Show “Public post” and where it will appear. Support short text or a titled article, media, alt text, captions, warnings, optional supported feed styling, a saveable draft and a reader preview. Announce size, unmet limits and excluded items. Require deliberate Publish and explain that recipients can retain copies after retraction. A failed attempt preserves the draft. If committed locally, show the publication and its announcement state without encouraging duplicate submission.

**Prepare media.** Choose → inspect → optimize a copy → preview → use. Display original, recommended target, estimated and final bytes separately. Show dimensions, duration and visible quality compromises as applicable. Offer the simplest fitting result first. Preserve manual control and cancellation. For example, a 48.6 MB clip may need trimming. If no version fits, say why and offer another edit or an explicit larger attachment if permitted. Never claim every follower will retrieve it automatically.

## Settings

Use a short selector of categories and one detail page at a time. Show the effective value, unit and scope, explain constraints and return focus to the originating control on Back.

| Category | Controls and consequences |
| --- | --- |
| Appearance and access | Theme, typography, icon labels, motion, sound, haptics, input and focus options |
| Speech | Local language and voice availability, rate, dictation, push-to-talk mode, placement, preview and Stop |
| Privacy and contacts | Requests, blocks, preview policy, group permissions and opt-in transient signals |
| Reading | Ordering, filters, publisher opt-out, global theme and individual feed overrides |
| Downloads and storage | Effective automatic limits by type and connection, totals, protected saves, pending bytes, stop or free space |
| Cooperative hosting | Grants, disclosure, bandwidth, available copies, withdrawal and other active claims |
| Media quality | Suggested target, image and video preferences, preview and reset |
| Identity and recovery | Active profile, public IDs, supported recovery actions and consequences of loss |
| Network, about and diagnostics | Last check, current limitations, version and small redacted local diagnostics |

Test the [navigation paths](TESTING.md#navigation) and [accessible equivalents](TESTING.md#access) together. Do not present inert controls as functional settings.
