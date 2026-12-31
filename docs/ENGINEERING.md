# Demoscene engineering

Choose the simplest complete design that people can use, understand, maintain and verify. A candidate must preserve correctness, accessibility, privacy, safety, recovery, compatibility and adopted resource limits. If no candidate qualifies, identify the obstacle and keep the affected capability open. Never buy a smaller executable by dropping the only accessible route or a required check.

## What counts as cost

| Who pays | Look for | Ask |
| --- | --- | --- |
| Device | Installed and temporary bytes, dependencies loaded, CPU and GPU time, peak memory, wakeups, energy, writes and network transfers | Does anything keep working while the screen is hidden or the app is idle? |
| Developer | Code and concepts to understand, dependency graph, maintenance, platform branches, debugging and agent context | Can one person trace a tap through cancellation and teardown? |
| Operator | Setup, external services, configuration, permissions, upgrades and recovery | Can a fresh install open local data without a server, key in a config file or model download? |
| Participant | Decisions, gestures, attention, ambiguity, waiting and sensory load | Can someone finish the ordinary task with safe defaults and discover additional control when needed? |

Count the cost across devices. Encoding once can save hundreds of transfers. Moving computation to every reader or requiring a separate process can be expensive even if the immediate code change is small. A simple loop with meaningful names is preferable to code golf.

## Decision order

Before writing code name the outcome, the state owner, the smallest useful failing observation, the protected behavior and the stopping condition. Trace startup, action, error, interruption and cleanup. Try these in order.

1. **Remove work.** Keep the outcome and eliminate activity, such as parsing a hidden article every frame.
2. **Remove steps.** Avoid temporary copies, repeated conversion, duplicated decisions, unnecessary prompts or round trips.
3. **Reuse existing facts.** Use an existing verified content ID, a measured control rectangle or a current state transition.
4. **Use Go directly.** Try concrete values, explicit functions, a loop and the standard library. A few repeated lines may be cheaper than coupling unrelated policies.
5. **Write a small original solution** for the specific Myco behavior. Share when callers have the same contract and reason to change.
6. **Evaluate a focused dependency.** Compare total cost, reliability, maintenance and interoperability. Use established reviewed implementations for security primitives from the outset. Leave protocol authority with libmyco.
7. **Add machinery for an observed need.** State the failure, evidence, simpler alternatives, new states, ownership, bounds, shutdown and regression case. Measure whether the added complexity paid for itself.

For a dependency inspect production imports, transitive packages, additional assets, native libraries, toolchains, initialization, sockets, telemetry, licenses, upgrade path, package size and runtime behavior. Include setup on a clean machine. For example, compare native controls or focused Ebitengine code with a widget library by implementing one real editable multilingual conversation and testing assistive access, resize, memory and input. A blank window benchmark cannot select the winner.

## Working defaults

| Concern | Default and threshold for expansion |
| --- | --- |
| Code layout | Group by a responsibility with a real caller. Extract a package for a clear boundary. Avoid forwarding wrappers, general plugin hosts, service locators and speculative transport abstractions. |
| State | One durable owner per fact. Store an ID and a reading anchor instead of copying a library-owned transcript. Give derived views a size bound, invalidation rule and release point. |
| Parsing | Check limits before allocation and again while consuming bytes. Stream where practical. Preserve the previous verified version if a replacement fails. Reject unsupported input visibly. |
| Drawing | Compute visible rows, reuse measured geometry for drawing and input, and skip hidden work. Reflow affected text on width, font or style changes. Test a long message and a long history separately. |
| Assets | Prefer small editable primitives, shared geometry and tintable icons. Measure procedural CPU cost against precomputed assets. Package a font and icon strategy with verified coverage for advertised languages. |
| Time | Advance animations only while useful. Recompute relative timestamps at a visible change. Let required transport maintenance have an explicit cost. Avoid continuous polling for a status the owner already supplies. |
| Storage | Reuse immutable verified bytes. Keep retention claims independent. Bound temporary reservations, including simultaneous writes and cancelled work. |
| Failures | Return actionable state at the boundary. Preserve a draft on failure. Surface partial success. Avoid silent data substitution or a retry loop with no deadline. |
| Diagnostics | Keep local diagnostics small and redacted. Use synthetic identifiers in reports. Exclude transcripts, private media, subscriptions, contacts, keys and microphone buffers. No analytics SDK. |
| Settings | Provide one understandable default for each consequential policy. Explain effect and cost where the user decides. Expose advanced controls progressively. |

### Concurrency and lifetime

Eliminate, precompute, reduce frequency and measure first. Keep blocking I/O, speech inference, transformations and encoding off the interactive path when they would block it. Introduce a worker only for actual blocking or demonstrated throughput demand. A job needs a caller, finite capacity, timeout or cancellation, ownership of buffers, ordering rule and cleanup after success, failure and shutdown.

For example, start dictation in a particular draft and capture the insertion range. If the user changes chats, cancel the operation and invalidate its target before accepting more input. A late final transcript cannot enter the new draft. Test the exact reordering with a controlled producer, then with the packaged engine. A race-free program can still apply results in the wrong order.

Avoid work proportional to every conversation or all history on a single change. If an event stream overflows, refresh the relevant durable view through a public call. Never keep accepted state solely in a transient queue. Repeated open and close should settle within a declared tolerance for handles, threads, buffers and timers.

## Demoscenization review

Apply this review to each deliverable, including the first working version. Keep it proportionate.

1. Exercise the normal path, a meaningful failure and recovery. Establish a [comparable baseline](TESTING.md#resources) for the complete outcome.
2. Follow the most expensive step from the user's action through shutdown. Identify what could be removed, combined, delayed until requested or done once.
3. State one falsifiable hypothesis. For a scrolling stall measure tail frame time and peak decoded pixels. For a confusing task measure required steps and failed attempts. Change one material variable at a time.
4. Repeat the same workload, observations and regression checks. Include overload and cancellation. Check for displaced costs such as increased battery drain or disk pressure.
5. Keep, revise or revert. Record measured difference, uncertainty, remaining limitations and why you stopped. A justified no-change conclusion is valid. Stop when acceptance and budgets hold.

**Example — two feeds, one photograph.** Measure bytes fetched and peak disk use when the same verified image appears in two feeds. Ask the existing content owner for it before adding a cache. Unfollow one feed, interrupt cleanup, reopen and inspect the other feed and a manual save. Count one stored object and distinct permissions. A smaller implementation that removes the last legitimate copy fails the review.

**Example — fitting a clip.** First try the original if it fits. Compare a short local trim with a full transcode. Measure output bytes, scratch space, memory, battery and visible quality. Keep a readable caption track. An encoding that meets the byte target by making speech unintelligible fails the task.

## Setting resource budgets

The pinned libmyco design proposes a minimal networked executable below 20 MB and settled resident memory below 64 MB with onion service ready. Those hypotheses describe a separate consumer. Measure that control, the graphical shell, each packaged speech runtime with its baseline weights, media support and the complete installed product. Retain the full result even when an optional capability dominates.

For each proposed device class choose a representative older phone or modest desktop, data set, cold and warm states and task. Before evaluating a candidate record a usable floor for responsiveness and quality, a peak working allowance and an idle settling interval. Aim for near-zero avoidable CPU, GPU, network activity and per-frame allocations at rest. Account for essential transport maintenance separately. Track artifact size, build time, dependency count and wakeups as well as user-visible latency. Adopt numerical budgets only from measured evidence and record each in the affected acceptance contract. A missed target calls for investigation. A hard cap violation blocks the claim.

## Keep the process small

Put expensive generators, profiling, simulated peers, failure injection and large corpora in development. Keep ordinary deterministic checks cheap. Prefer one useful example that exposes an awkward API to a hierarchy of wrappers. Reproduce defects with the smallest persistent regression case. Review the behavior and cost of the shipping graph separately from the test graph. Leave a short record of decisions and evidence where the next person will look.
