# Progress tracker

This page shows the status of every milestone and feature of the [product document](../product.md). Change a status here in the same commit as the work it describes.

## Milestones

| # | Milestone | Starts after | Checks passed | Status |
|---|---|---|---|---|
| 0 | [Reposition](0-reposition.md) | the product document, approved | 0 of 6 | plan written, not approved |
| 1 | [Decide](1-decide.md) | milestone 0 | 0 of 9 | plan written, not approved |
| 2 | [Host](2-host.md) | milestone 1 | 0 of 9 | outline written, not approved |
| 3 | [One minute](3-one-minute.md) | milestones 1 and 2 | 0 of 10 | outline written, not approved |
| 4 | [Evidence](4-evidence.md) | milestones 1 and 3 | 0 of 10 | outline written, not approved |
| 5 | [Volume](5-volume.md) | milestones 1 and 3 | 0 of 6 | outline written, not approved |
| 6 | [Trust](6-trust.md) | milestones 1 and 3 | 0 of 8 | outline written, not approved |
| 7 | [Other tools](7-other-tools.md) | milestones 2 and 4 | 0 of 4 | outline written, not approved |
| 8 | [Learn](8-learn.md) | milestones 4 and 6 | 0 of 5 | outline written, not approved |

"Checks passed" counts the ticked lines under "Done when" in the milestone's document.

## Features

| Feature | Name | Milestone | Issue | Status |
|---|---|---|---|---|
| F1 | Record | 1 | not filed | not started |
| F2 | Decision on the row | 1 | not filed | not started |
| F3 | Row values from a form | 1 | not filed | not started |
| F4 | Errors that stay | 1 | [#359](https://github.com/livetemplate/tinkerdown/issues/359) | not started |
| F5 | Start line | 2 | not filed | not started |
| F6 | Done signal | 2 | not filed | not started |
| F7 | Free port and real version | 2 | not filed | not started |
| F8 | Check with data | 3 | not filed | not started |
| F9 | Guide for review surfaces | 3 | not filed | not started |
| F10 | Evidence beside the row | 4 | not filed | not started |
| F11 | Correct, then approve | 4 | not filed | not started |
| F12 | Sample by risk | 5 | not filed | not started |
| F13 | Counts by field | 5 | not filed | not started |
| F14 | Who is at the browser | 6 | not filed | not started |
| F15 | Countersign | 6 | not filed | not started |
| F16 | Inside a host page | 7 | not filed | not started |
| F17 | Time on a row | 6 | not filed | not started |
| F18 | Building blocks | 3 | not filed | not started |
| F19 | House style on any page | 3 | not filed | not started |
| F20 | Decisions on request | 2 | not filed | not started |
| F21 | Scheduled reviews | 5 | not filed | not started |
| F22 | Start from blocks | 3 | not filed | not started |
| F23 | Work from an API or an MCP server | 2 | not filed | not started |
| F24 | Benchmark | 1 | not filed | not started |
| F25 | Tinkerdown as an MCP server | 7 | not filed | not started |
| F26 | Open in the desktop app | 2 | not filed | not started |
| F27 | Comment on the work | 4 | [#282](https://github.com/livetemplate/tinkerdown/issues/282), in part | not started |
| F28 | Ready pages for known tools | 7 | not filed | not started |
| F29 | Pick the better of two | 4 | not filed | not started |
| F30 | Reason tags | 4 | not filed | not started |
| F31 | Outcomes beside decisions | 6 | not filed | not started |
| F32 | Rows from a JSON document | 2 | not filed | not started |
| F33 | Evidence on every row | 3 | not filed | not started |
| F34 | Test items | 6 | not filed | not started |
| F35 | Decide first | 4 | not filed | not started |
| F36 | Closing quiz | 6 | not filed | not started |
| F37 | Lessons from decisions | 8 | not filed | not started |
| F38 | Team taste | 8 | not filed | not started |
| F39 | First rule | 2 | not filed | not started |
| F40 | Insights | 8 | not filed | not started |

## Demos

Each demo is a page in the gallery. Eight run on real data. Six run on made-up data and say so at the top, because they show the page, not that it works with the real tool.

| Demo | Data | Milestone | Status |
|---|---|---|---|
| **Cloud cleanup** | made up: 60 resources | 1 | not started |
| **Old Docker images**: which can go | real: the images on your own computer | 1 | not started |
| **Vulnerabilities from Trivy** | real: a scan of a public image | 1, with reasons to tap from 4 | not started |
| **Claims in the product document**, each beside its source | real: [its evidence](../product.md#evidence) | 4 | not started |
| **Tool calls** to correct before they run | made up | 4 | not started |
| **Waiting runs** from three frameworks | made up | 4 | not started |
| **Expert scoring** of 50 answers | made up | 4 | not started |
| **AI security findings** on a pull request | made up | 4 | not started |
| **500 issue labels**, checked by a sample | real: public GitHub issues, labelled by an agent | 5 | not started |
| **500 expense categories**, checked by a sample | made up | 5 | not started |
| **A review of our own decisions** | real: the decision files the other demos leave | 6 | not started |
| **Headlines for our own README** | real: versions an agent writes for this project | 2, with a pick of two from 8 | not started |
| **Our own benchmark runs** | real: runs that Harbor failed | 7 | not started |
| **Row changes in handcar** | real: a migration run on a sample database | 7 | not started |

The leaked-secret page is a ready page in milestone 7.

## Claims to check before the merge

The product document and the README describe the finished product in the present tense. All milestones reach `main` together, so each claim below needs its check first. A claim that fails is changed in both texts.

| Claim | Check | Milestone | Status |
|---|---|---|---|
| Reviews teach agents the team's standards and taste | the ten headline runs, five with a rule and five without | 2 | not checked |
| Work needs fewer corrections with each review | the insights page, on our own reviews | 8 | not checked. No study was found that shows it |
| A page is ready in under 60 seconds | the benchmark's median build | 3 | not checked. 3.4 to 15 minutes in v0.12.5 |
| That is faster than writing one from scratch | [the same refund review](from-scratch-test/README.md), five builds each | 3 | not checked. Four times slower in v0.12.5 |
| The agent writes about 20 lines | the length of the benchmark's pages | 3 | not checked |
| A page with its own look is refused | `TestDecisionPageRefusesCSS` | 3 | not checked |
| Verdict buttons look alike and show the word that gets saved | `TestLabelsMatchTheRecord` | 3 | not checked |
| Each item shows its source | `TestCheckNeedsEvidence` | 3 | not checked |
| Every decision has the same format | the tests of [milestone 1](1-decide.md) | 1 | not checked |
| The advice can stay hidden until the pick | `TestDecideFirstE2E` | 4 | not checked |
| Test items show how many errors reviewers catch | `TestTestItemsE2E` and `TestTestItemsStayOut` | 6 | not checked |
| A review ends with a quiz | `TestClosingQuizE2E` | 6 | not checked |
| Decisions become rules for the next agent, and a person accepts each one | `TestFirstRuleE2E`, then `TestLessonsAccept` and `TestGuidePrintsTeamRules` | 2 and 8 | not checked |
| A shared page cannot run programs on your computer | the existing tests for pages from a URL, run again at the end | all | not checked for the new parts |

## Log

| Date | What changed |
|---|---|
| 2026-12-24 | The product document was approved and committed |
| 2026-12-25 | The milestone documents and this tracker were written |
| 2026-12-25 | F29, F30 and F31 were added from the Proofmark research, and the sampling review now states only what its random rows prove |
| 2026-12-25 | A consistency check across all documents: tracker items 22 and 23 added, and the issues of F4 and F27 linked |
| 2026-12-26 | The stories from security tools and F32 were added, and the pitch at the top was rewritten |
| 2026-12-26 | Full plans for milestones 0 and 1, and outlines with decisions, files and checks for 2 to 7. The lists, the benchmark and the tool tables moved there from the product document |
| 2026-12-26 | Milestones 4, 5 and 6 now also wait for milestone 3, because their pages use its building blocks |
| 2026-12-26 | The order was agreed as a proposal with the session that moves Tinkerdown to a new core and client. Tracker items 26 to 32 added |
| 2026-12-26 | The review settled tracker items 26 to 30 and 32. `literate-counter-include` goes too, which leaves 17 example folders |
| 2026-12-26 | The product document now says why a page in house style beats one written from scratch. Tracker item 33 added, and the benchmark builds one review both ways |
| 2026-12-26 | The review settled that house style is enforced: from milestone 3, a page that takes decisions cannot have CSS of its own (tracker item 34) |
| 2026-12-26 | The review chose twelve demos: seven on real data and five on made-up data. Tracker item 35 added |
| 2026-12-26 | The user stories moved to [their own document](../user-stories.md), and the demos are listed here |
| 2026-12-26 | The goal now says when speed matters and when it does not. A [first test](skip-test/README.md) found no agent that skipped a slow page. Tracker items 36 and 37 added |
| 2026-12-26 | The goal now covers token cost, measured on the two timed builds. Tracker item 38 added |
| 2026-12-26 | The product document now says what others have studied. Tracker item 17 is raised to high, because a faster review was not a more accurate one |
| 2026-12-26 | The review put accuracy first in the goal, and chose all the changes that could make reviewers more accurate. F33, F34 and F35 added, and F15 hides the first verdict |
| 2026-12-26 | The AI security findings page became the thirteenth demo, in milestone 4 |
| 2026-12-26 | A first test built one refund review with and without Tinkerdown, and the page written from scratch was faster. Milestone 3 now has to be at least as fast, with no more tokens. It also fixes the words and the look of the verdict buttons |
| 2026-12-26 | The user decided that all milestones reach `main` together. The product text is now in the present tense, and the README uses it. A list of claims to check before the merge added, with tracker items 42 and 43 |
| 2026-12-26 | The move to the new LiveTemplate core comes later than expected: about a week after a release planned for 1 to 2 January 2027. The click part of milestone 1 waits for it |
| 2026-12-27 | The vision now opens with what Tinkerdown is for, and covers taste, the closing quiz and learning from decisions. F36 to F38, a proposed milestone 8 and tracker items 44 to 47 added |
| 2026-12-27 | The review settled the closing quiz and taste. The quiz is in milestone 6, and [milestone 8](8-learn.md) has its outline. A fourteenth demo, on headlines, and tracker item 48 added |
| 2026-12-27 | The review folded the guide into `new`, so an agent builds a page with two commands in place of three |
| 2026-12-27 | The review made the loop the product: review, decide, learn. The slogan, the pitch and the goal now say so. Milestone 2 tests it with one rule (F39), and milestone 8 adds the insights page (F40). Tracker items 49 to 51 added |
