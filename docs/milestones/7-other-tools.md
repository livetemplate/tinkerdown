# Milestone 7: Other tools

handcar and one other tool start review surfaces, and known tools get ready pages.

- **State:** Done: nothing. Next: approval of this outline, then the phases.
- **Starts after:** milestones 2 and 4.
- **Progress:** [the tracker](tracker.md).

The decisions, files and checks below are proposed. The work phases are written when this milestone starts, because the milestones before it change the code they name.

| Feature | Name |
|---|---|
| F16 | Inside a host page |
| F25 | Tinkerdown as an MCP server |
| F28 | Ready pages for known tools |

Each feature is described once, in [Features](../product.md#features).

## User stories

**An evaluation lead checks the scores.** "Show me the 40 runs Harbor failed, so I can confirm or overrule each score." No page is built, because the gallery has one. The agent runs one command:

```sh
tinkerdown serve github.com/livetemplate/tinkerdown/gallery/harbor-scores@v1.0.0 \
  --source file:./jobs/nightly --record ./jobs/nightly/decisions.jsonl
```

<img src="../assets/product/harbor-scores-phone.png" alt="Mockup of a score check: 38 of 40 failed runs left, one score marked wrong with a note, one marked right, and a run with no score" width="300">

This rests on decisions 1 to 4.

**An engineering manager reviews a plan in handcar.** "Review the migration plan with handcar." The plan changes 40 database rows. handcar starts a row diff and shows it inside its own page:

```sh
tinkerdown serve row-diff.md --until-done --allow-frame http://127.0.0.1:40013 \
  --source file:./changes.jsonl --record ./decisions.jsonl
```

This rests on decisions 5 and 6.

**An agent in any client builds a review.** "Let me go through these findings one by one." The agent has Tinkerdown as an MCP server, so it calls `guide`, `new`, `check` and `serve` with no shell. This rests on decisions 7 and 8.

## Decisions

Reasons are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. A ready page is a gallery page. It has a README, a saved sample of the tool's real output and a browser test.
2. A ready page names the tool's version it was tested with. The Trivy demo of milestone 1 becomes a ready page.
3. Harbor's scores come first. Trivy, Grype and Gitleaks come next.
4. A script that turns decisions into a tool's own format lives beside the page. The team runs it, and Tinkerdown never does.
5. No site may show a page inside its own, unless `--allow-frame` names that one address.
6. `--allow-frame` takes full addresses only, with no wildcard.
7. `tinkerdown mcp` starts the MCP server, over standard input and output.
8. An MCP caller passes programs to `serve` as the person would, and `--allow-exec` is set when the MCP server starts, never by a call.

Decision 3 is a proposal for tracker item 19, and decision 4 one for tracker item 20.

## What each tool gives and takes

The field names come from the tools' docs and code ([sources](../product.md#evidence)). None is tried against the tool.

### Evaluation tools

| Tool | The page reads | The tool takes back |
|---|---|---|
| **Harbor** | `result.json` in each run's folder (`task_name`, `verifier_result.rewards`, `agent_result.cost_usd`) and `verifier/test-stdout.txt` | Nothing: Harbor has no place for a person's answer. The decision file stays beside the job. `harbor trial regrade` scores a run again once the test is fixed |
| **Inspect AI** | The waiting call: `function` and `arguments` | The team's approver returns `approve`, `reject`, `terminate`, or `modify` with the changed arguments |
| **OpenAI Agents SDK** | Each waiting item: `agent.name`, `tool_name`, `arguments` | `state.approve(...)`, or `state.reject(...)` with a message. It takes no changed arguments |
| **LangGraph** | The value the run passed to `interrupt` | `Command(resume=...)` on the same thread: approve, edit or reject |
| **CrewAI** | The task output that its webhook sends | A POST to `/resume` with `execution_id`, `task_id`, `human_feedback` and `is_approve` |
| **Langfuse** | The answer and its source | A POST to `/api/public/scores` with `traceId`, `name`, `value` and `comment` |
| **Arize Phoenix** | The answer and its source | A POST to `/v1/span_annotations` with `span_id`, `annotator_kind: HUMAN` and a `result` |

Harbor is the nearest to build, because it reads files and sends nothing back. Each other row needs a short script, as decision 4 says.

### Security tools

| Tool | Stars on GitHub | The page reads | The tool takes back |
|---|---|---|---|
| **Trivy** | 41,000 | `trivy image -f json`: `VulnerabilityID`, `PkgName`, `InstalledVersion`, `FixedVersion`, `Severity`, `Fingerprint` | A VEX file with `--vex`, or `.trivyignore.yaml` with `id`, `expired_at` and `statement` |
| **Grype** | 13,000 | `grype <target> -o json`: `vulnerability.id`, `vulnerability.severity`, `artifact.name`, `artifact.version` | A VEX file with `--vex`, or an `ignore` rule with a `reason` in `.grype.yaml` |
| **Gitleaks** | 32,000 | `--report-format json`: `RuleID`, `File`, `StartLine`, `Commit`, `Fingerprint` | One `Fingerprint` per line in `.gitleaksignore` |
| **OSV-Scanner** | 12,000 | `--format json`: the package `name` and `version`, and each vulnerability `id` | `[[IgnoredVulns]]` in `osv-scanner.toml`, with `id`, `effectiveUntil` and `reason` |
| **Semgrep** | 18,000 | `check_id`, `path`, `start.line`, `extra.message`, `extra.severity` | A `nosemgrep` comment in the code. No file per finding |
| **Checkov** | 9,000 | `-o json`: `check_id`, `file_path`, `file_line_range`, `resource` | A `checkov:skip` comment in the code, with a reason |
| **Nuclei** | 34,000 | `-jsonl`, one line per finding: `template-id`, `info.severity`, `matched-at` | Whole templates only, by id or tag |
| **TruffleHog** | 30,000 | `--json`, one line per finding: `DetectorName`, `Verified`, `SourceMetadata` | A `trufflehog:ignore` comment in the code |
| **Prowler** | 15,000 | `-M json-ocsf`: `finding_info.uid`, `finding_info.title`, `severity`, `status_code` | A mute list in YAML, by account, check, region and resource |
| **Claude security review action** | 7,500 | its results file: `file`, `line`, `severity`, `category`, `description`, `exploit_scenario`, `confidence` | Nothing per finding. It reads a text file of false-positive instructions |
| **Any tool that writes SARIF**, such as CodeQL | | `ruleId`, `level`, `message`, `locations` | A `suppressions` entry with `status` and `justification` |

Trivy, Grype and Gitleaks are the nearest to build. None has a triage screen, each finding has a stable id, and what they take back is a file.

Three limits apply:

- **Some findings have no stable id.** TruffleHog, Nuclei and the Claude action give none, so the page builds its key from the rule, the file and the line.
- **Some tools take back less than one finding.** Nuclei leaves out whole templates, and Semgrep, Checkov and TruffleHog want a comment in the code. A person or an agent applies those from the decision file.
- **Some tools already are the triage screen.** DefectDojo, Dependency-Track and GitHub code scanning record a decision with a reason. A review surface adds a team's own layout there, and sends each decision to their API.

Most scanners write one JSON document, not one line per finding. [Milestone 2](2-host.md) reads the list inside it.

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `gallery/harbor-scores/` new?, `gallery/trivy/`, `gallery/grype/` new?, `gallery/gitleaks/` new?, `gallery/row-diff/` new? | the ready pages, each with its sample and script | 1 to 4 |
| `internal/server/server.go`, `internal/server/middleware.go` | `X-Frame-Options` and `frame-ancestors` follow the flag | 5, 6 |
| `internal/security/markup.go` | `StrictCSP`, for pages from a URL, follows it too | 5 |
| `cmd/tinkerdown/commands/mcp.go` new? | the four commands as MCP tools | 7, 8 |
| `internal/stream/` | one row per run from a folder of Harbor runs | 3 |

## Assumptions to verify before building

- A real Harbor job has the files its code names. The benchmark of milestone 1 gives the first one to read.
- `file:` reads a folder of `.http` or `.sql` files today. It does not read a folder of `result.json` files yet.
- handcar can show another address inside its page. Its own code changes belong in the handcar repository.
- Trivy's and Gitleaks' output today still has the fields in the table. For Trivy this was tried on 2026-12-26: a scan of `python:3.9-slim` gave 629 findings with every field.
- Trivy's `Fingerprint` is not enough as the only key. In that scan, one package installed in two folders gave two findings with the same fingerprint. The key also needs `PkgPath`, which operating system packages lack.

## Done when

- [ ] handcar starts a row diff from a plan review and reads its decisions. A test in the handcar repository covers it
- [ ] `TestHarborScoresE2E` serves the ready page on failed runs of our own benchmark (new)
- [ ] `TestAllowFrameE2E` shows a page inside the named address, and a browser refuses every other one (new)
- [ ] `TestMCPServer` calls `guide`, `new`, `check` and `serve` as MCP tools, and is refused a program without `--allow-exec` (new)

No box is ticked before its check has run. Every page is checked in a real browser, with console logs, server logs and WebSocket messages saved on failure.

## Constraints

- Framing stays forbidden by default (tracker item 11). A page cannot ask for it.
- A row can contain a secret (tracker item 25). The Gitleaks page is documented only with `--redact`, and its sample has no secret.
- A ready page is pinned by version or hash in every command the docs show.

## Not in this milestone

herdr, chat, CI and the agent frameworks are listed as [host tools](../product.md#how-a-host-tool-uses-it). None is tried yet, and none is promised here.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | Pages built into the program | A page could not be fixed without a release |
| 2 | Support any version | A tool's output changes, and the page would show empty rows |
| 3 | An agent framework first | Each one needs a script before the page can be tried. Harbor only needs its folder |
| 4 | Tinkerdown calls the tool | Tinkerdown would need a part for each tool, and each part could break |
| 5 | Allow all addresses on this machine | Any other local page could cover the buttons |
| 6 | Patterns such as `*.example.com` | One forgotten test site would be enough |
| 7 | A web address for the MCP server | It would need sign-in |
| 8 | A setting in each call | An agent could allow itself |
