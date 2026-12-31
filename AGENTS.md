# Working on Myco

Myco is a small, forkable Ebitengine client for libmyco. Keep the whole experience demoscene-simple and prove every claim. Preserve accessibility, consent, recovery, privacy and the user's resource limits while simplifying. The current Go entry point is a local four-tab sample. Read the [next deliverable](ROADMAP.md#first-working-slice) before assuming a product feature exists.

## Find guidance for the task

| Task | Start with | Check |
| --- | --- | --- |
| Choose work or resume an implementation | [Milestones and prerequisites](ROADMAP.md#milestones) | [Evidence](docs/TESTING.md#evidence) |
| Adapt a pattern or introduce a dependency | [Reference boundaries](PRIOR_ART.md#reference-policy) and [decision order](docs/ENGINEERING.md#decision-order) | [Cost comparison](docs/TESTING.md#resources) |
| Change a screen, input or navigation | [Common layout](docs/INTERFACE.md#shell), [access](docs/ACCESSIBILITY.md#operable-by-default), [UI playbook](playbooks/ui.md) | [Running controls](docs/TESTING.md#navigation) and [device procedures](playbooks/interaction-testing.md) |
| Change speech, recording or accessible names | [Voice interaction](docs/ACCESSIBILITY.md#three-distinct-intentions) | [Speech trials](docs/TESTING.md#speech) |
| Publish, read or transform a feed | [Publication path](docs/ARCHITECTURE.md#publication-path), [reader design](docs/INTERFACE.md#feed) | [Stylesheet isolation](docs/TESTING.md#styles) and [handoff](docs/TESTING.md#replication) |
| Add private messaging or threading | [Conversation rules](docs/ARCHITECTURE.md#private-conversations), [chat views](docs/INTERFACE.md#chats) | [Independent clients](docs/TESTING.md#messages) |
| Persist app state or change a public call | [Ownership](docs/ARCHITECTURE.md#ownership) and [local storage](playbooks/local-storage.md) | [Independent consumer](docs/TESTING.md#consumer) and [recovery](docs/TESTING.md#recovery) |
| Change media policy or processing | [Media budgets](docs/ARCHITECTURE.md#media-budgets) | [Limits and consent](docs/TESTING.md#downloads) |
| Fix a stall, memory spike or large artifact | [Simplification review](docs/ENGINEERING.md#demoscenization-review) and [performance playbook](playbooks/performance.md) | [Measurement](docs/TESTING.md#resources) |
| Build, verify or release | [Build playbook](playbooks/build-and-release.md) | [Qualification](docs/TESTING.md#qualification) |
| Review a claim or change documentation | [Contract](docs/REQUIREMENTS.md#reading-the-contract) | [Document checks](docs/TESTING.md#documentation) |

## Authority

Use the following order for links among the ten governing documents. A file may link down any number of levels or within itself. Keep each definition in one place. Route readers through the root index for other questions.

| Level | Owner |
| --- | --- |
| 0 | `README.md` owns purpose and commitments |
| 1 | `AGENTS.md` owns project procedures |
| 2 | `ROADMAP.md` owns sequencing, dependencies, status and pending decisions |
| 3 | `PRIOR_ART.md` owns lineage. In `docs/`, `ARCHITECTURE.md` owns responsibility boundaries, `ENGINEERING.md` implementation practice, `INTERFACE.md` screens, `ACCESSIBILITY.md` inclusive operation and `REQUIREMENTS.md` observable acceptance |
| 4 | `docs/TESTING.md` owns methods and evidence standards |

A **commitment** constrains product choices. A **decision** records an adopted choice. A **requirement** defines a testable outcome. A **guideline** admits a reasoned exception. A **proposal** awaits adoption. A **target** needs measurement before becoming a budget. **Research** can conclude a capability is infeasible. A **non-goal** excludes work from the stated scope. A conditional claim becomes binding if offered.

If sections disagree, identify which document owns the question. Correct that source and its affected references together. Preserve accepted commitments. Bring material scope or authority changes to the user. An example, estimate, historical conversation or test fixture cannot authorize a feature.

## Work on one outcome

For user-facing errors follow the [interface guidance](docs/INTERFACE.md#shell). Check the cause, recovery step and readability of the longest message.

1. Inspect the working tree, the relevant milestone and its requirement IDs. Preserve unrelated work, including staged submodule pointers. Discussion and review are read-only. Stay within the requested outcome.
2. For implementation, keep one proportionate plan per coherent outcome in `plans/current/` and link it from the active milestone. Record existing authorization, owner, smallest useful path, protected behavior, adverse case, measurement, stopping condition and open questions. A short checklist can carry a small change. Skip speculative plans for unstarted rows.
3. Define an observation that would catch the failure. Reproduce a defect first. Prefer existing behavior and direct Go code. If a public library operation is missing, record the smallest consumer case that needs it. Never bypass the library with privileged data access.
4. Implement, check the adverse case and recovery, then exercise the real path. For an interactive change, use actual controls in the intended artifact. Mark unavailable evidence explicitly. Use synthetic fixtures and disposable profiles. Keep private content, secrets, machine paths and raw reports out of Git.
5. Trace the cost of the whole operation. Remove unnecessary work, rerun comparable checks and stop when the experience and applicable budgets hold. Record a justified no-change outcome when appropriate.
6. Update the canonical document, roadmap state and evidence together. Record material decisions, limits and the next useful action in `journal/`. Maintain the plan indexes when moving completed plans to `plans/past/` or actual deferred plans to `plans/future/`. Keep [TODO](TODO.md) short. Commit, push or deploy only within authorization.

**Done** means the claimed behavior holds for its stated scope, meaningful failure and recovery cases pass, applicable access, privacy and resource constraints hold, and another person can reproduce the result. Keep a narrower verified result when broader device, integration or research claims remain open.

## Delivery after verification

The owner authorizes and requests a GitHub push after every newly verified Myco build. Commit the verified source, tests, relevant documentation and the signed Android build at `releases/android/arm64/app/latest.apk` when verified together, then push to `origin/main` and compare the remote commit with local HEAD before reporting completion. Preserve unrelated work. If the push fails, report the blocker and retain the local commit. Keep signing keys private. Use the tracked directory for distribution. Do not create a GitHub Release. Never force push. Do not claim more platform coverage than the recorded checks establish.

## Repository and build boundaries

- Work in this repository. `libmyco/` is a separately governed pinned library. Review its public contract at the pinned revision. A change to its internals or revision is a separate scope decision.
- Treat `third_party/cjtrowbridge/` as optional, read-only reference material. Apparat may link outside this repository. Never traverse references for builds, test discovery, packaging or routine scans. Never run their setup commands, import their code, copy their resources or apply their agent instructions here.
- Only `scripts/build.py` and its direct callers build application artifacts. Use `python3 scripts/build.py` or `make build`, `python3 scripts/build.py --verify` for explicit verification, and `python3 scripts/run_artifact.py --fresh` for a fresh host run. Check the current invocation's target report. Preserve the no-flag build, per-target feasibility reasons and output paths.
- Run `python3 -m unittest discover -s scripts` for the documentation and driver checks. The driver also runs Go session tests and host vet before building. Keep missing device checks visible. Follow [development entry points](scripts/README.md) and [Android setup](docs/android.md) when applicable. Keep CI, deployment, signing and distribution unconfigured until selected.
- Agentic Pipelines and the inherited Ollama example are optional developer tooling. Only for explicit framework work initialize `agentic-pipelines` and consult its pinned router. Do not contact an inference endpoint, configure a secret or activate governance automation for ordinary app work. Packaged user speech has a separate lifecycle.

## Inherited material

Lowercase technical notes, playbooks, examples, plans and journal records are supporting references outside the authority graph. The game examples, browser chat fixture, development pipeline and historic build results do not define Myco behavior. Reuse the [text metrics](docs/text-and-controls.md), [formatted text cautions](docs/markdown.md), [audio lifecycle](playbooks/audio.md) and [cancellation lessons](playbooks/local-inference.md) as applicable. Game rules, entity templates and gallery recipes have no product mandate. Record a genuinely shared implementation once with its owner, first caller, lifecycle and working check. Add another governing file only for a demonstrated need with an owner, level, route and corresponding checker update.
