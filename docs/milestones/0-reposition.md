# Milestone 0: Reposition

The docs lead with review surfaces, unused parts are gone, and onefile lives in Tinkerdown as the gallery.

- **State:** Done: nothing. Next: phase 1, after this plan is approved.
- **Starts after:** the product document, approved.
- **Progress:** [the tracker](tracker.md). Each phase below has its own checks.

## User stories

**A new user reads the README.** "What does tinkerdown do?" The first screen has the slogan and the pitch of the product document, with the cleanup screenshot under it. This rests on decisions 1 and 2.

**A developer opens a gallery app.** "Show me my container logs in a page." The agent runs one command, and nothing is cloned:

```sh
tinkerdown serve --allow-exec github.com/livetemplate/tinkerdown/gallery/logs -- docker logs -f api
```

The old address, `github.com/livetemplate/onefile/logs`, still works. This rests on decisions 3 and 4.

**A contributor changes the server.** "Fix the filter bug in tinkerdown." One `go test ./...` covers the server and every gallery app at the same commit. This rests on decisions 5 and 6.

## Decisions

Reasons and rejected options are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. Every first screen a newcomer sees leads with the pitch of the product document.
2. The README describes the finished product in the present tense, with the text of the product document. A how-to page is written in the milestone that builds its feature.
3. onefile moves to `gallery/` with its git history, by `git subtree add`.
4. The onefile repository is archived after the move, not deleted.
5. The gallery's browser tests join Tinkerdown's Go module, in `gallery/e2e`.
6. A change to a gallery page starts CI, and CI runs the gallery's browser tests.
7. WASM sources go. WASM code blocks, which run in the browser, stay.
8. A page that still names a WASM source gets an error that says it was removed.
9. All 21 unused examples go. The literate guide shows the pattern of `literate-counter-include` in its own text.
10. `examples/gallery` becomes `examples/skills-gallery`, so one folder is called the gallery.
11. onefile's list of 20 planned tools is dropped. Its plans move to `gallery/plans`.
12. The gallery's `AGENTS.md` is the one agent guide in the repository.

```mermaid
flowchart LR
  one[onefile repository]:::old --> sub[git subtree add]:::step
  sub --> gal[gallery folder with history]:::new
  one --> arch[Archived, with a note]:::old
  gal --> test[One go test run]:::new
  test --> ci[CI on every page change]:::new
  classDef old fill:#fee2e2,stroke:#b91c1c,color:#111
  classDef step fill:#fef3c7,stroke:#b45309,color:#111
  classDef new fill:#dcfce7,stroke:#15803d,color:#111
```

## Docs to rewrite

Each doc below still presents Tinkerdown as a tool for throwaway internal apps.

| Doc | Change |
|---|---|
| `README.md` | Lead with [the pitch](../product.md) and the cleanup screenshot. Drop "Internal UIs cheap enough to throw away" and the v0.4.x banner |
| `docs/llms.txt`, `docs/llm-system-prompt.md`, `docs/guides/ai-generation.md` | Teach an agent to write a review surface first |
| `skills/tinkerdown`, `skills/tinkerdown-save` | The generator skill writes review surfaces. Its house style part stays |
| `docs/getting-started/` | The quickstart builds an approval queue from the cleanup sample, as it works today |
| `docs/guides/auto-rendering.md` | Stays, and shows a task list under review |
| `docs/guides/progressive-complexity.md`, `literate-docs.md` | Stay, move below the review surface guides, and lose links to removed examples. The literate guide gains a short page source that includes a code file |
| `docs/sources/wasm.md` | Removed with WASM sources |
| `docs/reference/cli.md` | The gallery's address replaces onefile's in the examples |
| `docs/reference/` | Stays, and loses the entries of removed features |
| `docs/landing-page.html` | Leads with the pitch, or goes if nothing links to it |
| `gallery/AGENTS.md` | Its patterns table leads with approve, evidence and sample. Its links to `v0.11.0` docs become relative |

The templates of `tinkerdown new` and the building blocks change in [milestone 3](3-one-minute.md). The quickstart changes again in [milestone 1](1-decide.md), when saving a decision needs no command.

## What goes, and what stays

Only WASM sources and unused examples go.

| Area | Size today | Outcome | Reason |
|---|---|---|---|
| WASM sources | 270 lines in `internal/wasm`, plus the wazero dependency | remove | An agent cannot write a compiled module in a minute |
| Examples | 39 folders, 21 used by no test | remove 21, plus the WASM one | No test uses them |
| The onefile repository | 7 apps with READMEs, plans and browser tests | move in | The tool, its guide and its gallery change in one commit |
| Stream and merge sources, source flags, pages from a URL | 2,489 lines in `internal/stream` | keep | Every review surface is built from these |
| File, command, `.sql` and `.http` sources | part of `internal/source` | keep | They feed the work to be judged |
| SQLite, Postgres, REST and GraphQL sources | part of `internal/source` | keep | They work only in your own config file, never in a page from a URL |
| `validate`, the skills, `pkg/embedded` | 216 lines in `pkg/embedded` | keep | Agents and host tools use them |
| The `pii-access-approval` example | used by 5 tests | keep | It is already a review surface |
| Desktop app | 584 lines of Go, with its own release workflow | keep | A reviewer opens a review with no terminal, in [milestone 2](2-host.md) |
| Schedules, with Slack and email output | 1,828 lines in `internal/schedule`, 453 in `internal/output` | keep | Rebuilt in [milestone 5](5-volume.md) |
| Task lists and tables from plain Markdown | `auto_tasks.go`, `auto_tables.go` | keep | A reviewer checks and edits an agent's task list |
| Literate docs, show-source and presentation mode | 815 lines in `internal/include` | keep | They show rich documentation, such as the guide beside a review |
| Docs site mode | 619 lines in `internal/site` | keep | Four tests use it. It has no part in a review yet |
| Mermaid diagrams | 136 lines in `internal/diagrams` | keep | The diagram is a [building block](../product.md#building-blocks) |
| `tinkerdown new` | 12 app templates | keep 11 | The WASM template goes now. The rest are rebuilt in [milestone 3](3-one-minute.md) |
| `tinkerdown build` | one command | keep | It costs an agent no time |

The 21 example folders that go:

- `auto-table-multi`, `auto-table-rest`, `auto-table-sqlite`, `auto-tasks`, `chart-test`
- `computed-source`, `embed-counter`, `embed-shared-session`, `expense-tracker`, `literate-counter`
- `literate-counter-include`, `literate-linked`, `literate-linked-include`, `lvt-source-rest-test`, `markdown-data-bookmarks`
- `markdown-data-dashboard`, `mixed-tracks`, `standup-bot`, `stream-logs`, `team-tasks`, `two-line-todo`

`lvt-source-wasm-test` goes with WASM sources. That leaves 17 folders.

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `gallery/` new? | the onefile tree, with its history | 3, 11, 12 |
| `gallery/e2e/go.mod`, `go.sum` new? | deleted after the move | 5 |
| `gallery/e2e/helpers_test.go` new? | builds from this checkout, so `TINKERDOWN_SRC` defaults to `../..` | 5 |
| `.github/workflows/ci.yml` | page changes start it, and a gallery job runs the browser tests | 6 |
| `internal/wasm/`, `internal/source/source.go`, `internal/runtime/state.go`, `internal/config/config.go` | the WASM source and its settings go | 7, 8 |
| `cmd/tinkerdown/commands/`: `cli.go`, `blocks.go`, `new.go`, `cli_wasmsource_test.go`, `templates/wasm-source/` | the same | 7 |
| `go.mod`, `go.sum` | wazero goes | 7 |
| `examples/` | 22 folders go, one is renamed | 9, 10 |
| `internal/include/include.go` | comments that name removed examples | 9 |
| `saved_skills_gallery_test.go`, `saved_skills_gallery_e2e_test.go` | the renamed folder | 10 |
| `README.md`, `docs/`, `skills/` | the table above | 1, 2 |

## Assumptions to verify before building

- `git subtree add` keeps onefile's commits when the branch is merged. A squash merge would drop them.
- onefile's tests pass against the current Tinkerdown code, not only against v0.11.0.
- GitHub's Linux runners can run the tests that start Docker Chrome.
- No issue or doc outside the repository links to a removed example folder.
- The move to the new core and client has not started. See [Work that overlaps](#work-that-overlaps).

## Done when

- [ ] `README.md` and `docs/llms.txt` lead with the pitch of the product document, and the README shows the cleanup screenshot
- [ ] No file under `internal/wasm` is left, and `git grep -n 'type: wasm'` finds only the test of decision 8
- [ ] The 22 example folders are gone, and every folder left is used by a test
- [ ] `tinkerdown serve github.com/livetemplate/tinkerdown/gallery/logs` serves the logs app
- [ ] The gallery's browser tests run in Tinkerdown's own test run and pass
- [ ] `go test ./...` passes

The fourth line can only pass after the last milestone, because the address reads `main`, and all milestones reach `main` together. No box is ticked before its check has run.

## Phases

Each phase is one agent session. Each ends with `/simplify`, the full test run and its own commit.

### Phase 1: the gallery moves in

- **Audit.** Run onefile's browser tests against this checkout with `TINKERDOWN_SRC`. Fix a failure in onefile before the move.
- **Implementation.** Add the subtree. Delete the nested Go module, and add its tests to the main one. Give each browser test a name with `E2E`, because CI's fast job skips tests by that name. Change CI from `paths-ignore` to `paths`, since `**/*.md` would skip every gallery page.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `git merge-base --is-ancestor` finds onefile's first commit in the branch, with its hash unchanged
  - [ ] `go test ./gallery/...` passes in Docker Chrome
  - [ ] `TestModuleZipKeepsEmbeddedFiles` passes with the gallery in the module
  - [ ] By hand: serve `gallery/logs/index.md` with `gallery/e2e/testdata/logs/app.log`, and check it at phone width
- **Learn.** Note how long the gallery job takes in CI. If it is over ten minutes, record it on [#297](https://github.com/livetemplate/tinkerdown/issues/297).

### Phase 2: the removals

- **Audit.** Run `git grep -il wasm` and sort each hit into WASM sources or browser WASM blocks. Only the first group goes.
- **Implementation.** Remove the source, the template, its docs and the dependency. Remove the example folders and every link to them. Put the include pattern in the literate guide before its example goes.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `TestWasmSourceRemoved` (new) serves a page with `type: wasm` and reads the error of decision 8
  - [ ] The browser WASM block tests in `client/` still pass with `npm test`
  - [ ] A script lists `examples/*` and finds a test for each folder
  - [ ] `git grep -n literate-counter-include` finds only `CHANGELOG.md`, `docs/product.md` and `docs/milestones`, and `go test ./internal/include` passes
  - [ ] `grep wazero go.mod` prints nothing
- **Learn.** List any feature that lost its only example.

### Phase 3: the docs a newcomer reads first

- **Audit.** Count the docs that say "internal app", "internal tool" or "throw away". That list is the work of phases 3 and 4.
- **Implementation.** Rewrite the README, `docs/llms.txt`, the getting-started pages and the generator skills.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `skill_examples_test.go`, `captured_skills_test.go` and `style_guide_docs_test.go` pass
  - [ ] A fresh agent, given only the README, serves the quickstart page. This is a manual check
  - [ ] `handcar check` passes on each changed page
- **Learn.** Write down where the fresh agent got stuck. Milestone 3's guide starts from that list.

### Phase 4: the rest of the docs

- **Audit.** Check each remaining doc in the count against the code, since these docs have listed flags that do not exist.
- **Implementation.** Change the rest of the docs table. Prepare the note for the onefile repository.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] A script finds no broken relative link and no link to a removed file
  - [ ] `attribute_docs_test.go` passes, and so does the full `go test ./...`
  - [ ] After the merge, the logs app opens from its new address in a real browser
- **Learn.** Update the tracker, and note what the pitch still promises that no code does.

The onefile repository is archived only after the user says so, because it changes something public.

## Constraints

- A page cannot name a program to run or a file to open. Nothing in this milestone loosens that check.
- The seven old onefile addresses keep working.
- No feature is built here. The slow features are rebuilt in milestones [1](1-decide.md#what-is-slow-today) and [3](3-one-minute.md#what-is-slow-today).
- No commit skips a hook, and no browser test is skipped.

## Known gaps

- Docs site mode stays with no part in a review (tracker item 14). The README does not mention it.
- Issues [#216](https://github.com/livetemplate/tinkerdown/issues/216) and [#311](https://github.com/livetemplate/tinkerdown/issues/311) ask for writable WASM sources, and half of [#222](https://github.com/livetemplate/tinkerdown/issues/222) does. Each needs an answer from the user.

## Risks

- **High: a squash merge drops onefile's history.** The branch has to reach `main` with a merge commit.
- **Medium: a claim in the README turns out false.** The tracker lists [each claim to check before the merge](tracker.md#claims-to-check-before-the-merge). The quickstart uses only what works on the day it is written.

## Work that overlaps

Tinkerdown moves to a new LiveTemplate core and client in the `livetemplate_refactor` session. That session expects the move about a week after a LiveTemplate release planned for 1 to 2 January 2027. This is a rough estimate. It proposed that this milestone lands first, because the move then has fewer example lists to change. That no longer helps, because this milestone waits on its branch until all are done. The branch takes in the move from `main` instead. The move leaves out the 22 example folders that this milestone removes, so some of them can show faults on `main` until this branch lands. If one of them is kept after all, that session needs to know before its move starts.

- This milestone leaves the core and client versions in `go.mod` and `client/package.json` alone.
- It does not change `internal/server/websocket.go`, `auto_tables.go`, `auto_tasks.go` or `client/src/blocks/interactive-block.ts`.
- Both change lists in the examples, the docs and the generator skill. Each new or rewritten list here gets a `data-key`, which the new core needs.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | A separate page for review surfaces | The README would drift back to several purposes |
| 2 | Describe only what works on the day | The user chose the present tense. Nothing reaches `main` before all milestones are done, so no reader sees a claim before its feature |
| 3 | Copy the files in one commit, or rewrite the history into the subfolder | The reasons behind each app are in the history. A rewrite would change every hash that a pinned address names. The cost is that `git log gallery/logs` starts at the move |
| 4 | Delete the repository | Shared links and pinned pages would break |
| 5 | Keep a second Go module | `go test ./...` does not enter a nested module, so the tests would be forgotten |
| 6 | Run the browser tests only by hand | A page change is a `.md` change, and today CI ignores those |
| 7 | Remove both kinds of WASM | The settled removal names sources only |
| 8 | The general "unsupported source type" error | It does not tell the user that an upgrade caused it |
| 9 | Keep `literate-counter-include` with a new test | The README and the literate guide point to it, but a few lines in the guide show the same thing |
| 10 | Another name for the new folder | "Gallery" is the name in the product document and in the addresses |
| 11 | none considered | The review settled it |
| 12 | One guide per folder | The audit found three Tinkerdown versions named across onefile's docs |
