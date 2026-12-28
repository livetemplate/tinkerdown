# Milestone 2: Host

A tool starts a review surface, feeds it from an API or an MCP server, and reads the decisions back. One of those tools is the next agent, which learns a first rule from what a person rejected.

- **State:** Done: nothing. Next: approval of this outline, then the phases.
- **Starts after:** milestone 1.
- **Progress:** [the tracker](tracker.md).

The decisions, files and checks below are proposed. The work phases are written when this milestone starts, because the milestones before it change the code they name.

| Feature | Name |
|---|---|
| F5 | Start line |
| F6 | Done signal |
| F7 | Free port and real version |
| F20 | Decisions on request |
| F23 | Work from an API or an MCP server |
| F26 | Open in the desktop app |
| F32 | Rows from a JSON document |
| F39 | First rule |

Each feature is described once, in [Features](../product.md#features).

## User stories

**A CI job waits for a person.** "Stop the release until someone has cleared the Trivy findings." The job starts the page on its own and waits:

```sh
trivy image -f json -o trivy.json api:latest
tinkerdown serve findings.md --until-done \
  --source file:./trivy.json#Results.Vulnerabilities --record ./decisions.jsonl
```

`serve` prints its first line, and the job posts the address to the reviewer. The command ends when the reviewer taps Done, and the job reads the file. This rests on decisions 1, 2, 3 and 5.

**A platform lead reviews straight from the API.** "Show me what the infra API wants to delete." No file is written on the way:

```sh
tinkerdown serve cleanup-review.md \
  --source https://infra.example.com/unused --record https://infra.example.com/decisions
```

This rests on decision 4.

**A tool in another language reads the decisions.** It asks the page's own address, so it needs no shared folder:

```sh
curl http://127.0.0.1:41873/decisions.json
```

This rests on decision 6.

**A rejected headline teaches the next agent.** A design lead has rejected 9 of 20 headlines, most with the note "too clever". The lead says: "Learn from what I rejected." The agent runs one command:

```sh
tinkerdown lessons ./decisions.jsonl --verdict reject
```

```text
headlines   9 rejected
  pricing   "too clever"
  docs      "too clever, say what it does"
  ...
```

It proposes one rule, and the lead accepts it on a page with Accept and Reject. The rule goes into `rules.md`, and the team's `AGENTS.md` points to that file. The next agent reads it before it writes a headline. This rests on decisions 11 to 13.

## Decisions

Reasons are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. The first line `serve` prints is `READY http://127.0.0.1:41873/`. Everything else goes to the error stream.
2. `serve` uses port 8080 when it is free, and another free port when it is not. `--port` stays exact.
3. The reviewer taps a `Done` button. That adds one line with `"done": true` and the counts, to every place decisions go.
4. A `--source` that starts with `http://` or `https://` is an API address. `http:FILE` still means a `.http` file.
5. The list inside a JSON document is named after `#`, by its field names. Each list on the way is opened, so no quoting is needed.
6. `--serve-decisions` answers at `/decisions.json`, from Tinkerdown's own log and not from the page's rows.
7. An MCP source is `mcp:SERVER/TOOL`. The server is looked up in the `.mcp.json` of the folder `serve` runs in.
8. An MCP source needs `--allow-exec` when its server is a program on this machine.
9. `--desktop` opens the address in the desktop app. The app starts no second server.
10. A source build takes its version from Go's build information.
11. `tinkerdown lessons` lists the decided rows with their notes. Tinkerdown writes no rule itself, because it runs no AI model.
12. A proposed rule is one line with its text and the rows it came from. A person accepts it on a review surface, like any other row.
13. `lessons accept` adds the accepted rules to one Markdown file, `rules.md`. The first time, it prints the line to add to `AGENTS.md`.

Decisions 5 and 7 are proposals for tracker items 24 and 22.

```mermaid
flowchart LR
  tool[Host tool]:::host --> serve[tinkerdown serve]:::td
  serve --> ready[READY line with the address]:::td
  ready --> tool
  tool --> person[Reviewer]:::person
  person --> done[Taps Done]:::person
  done --> line[Done line and exit]:::td
  line --> tool
  classDef host fill:#dbeafe,stroke:#1d4ed8,color:#111
  classDef td fill:#dcfce7,stroke:#15803d,color:#111
  classDef person fill:#fef3c7,stroke:#b45309,color:#111
```

## Contract

The done line has the same `surface`, `page`, `by` and `at` as a decision line:

```json
{"surface":"findings","page":"sha256:3f2a…","done":true,"decided":35,"left":2,"by":"ines","at":"2026-12-26T09:14:00Z"}
```

| Ends with | Meaning for the host tool |
|---|---|
| exit code 0 | the reviewer tapped Done |
| exit code 1 | `serve` could not start, or it failed |
| exit code 130 | someone stopped it before the reviewer was done |

A row from a nested list also gets the plain values of what it was found in, under `parent`. A Trivy finding so keeps the `Target` it belongs to.

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `cmd/tinkerdown/commands/serve.go` | the first line, the port, `--until-done`, `--serve-decisions`, `--desktop` | 1, 2, 3, 6, 9 |
| `cmd/tinkerdown/commands/source_flags.go` | API addresses, `mcp:` and the `#` path | 4, 5, 7 |
| `internal/stream/apisource.go` new?, `mcpsource.go` new?, `document.go` new? | the three new ways to read rows | 4, 5, 7 |
| `internal/server/server.go` | the `/decisions.json` route | 6 |
| `internal/decision/` | the done line | 3 |
| `desktop/main.go`, `desktop/app.go` | open an address given on the command line | 9 |
| `cmd/tinkerdown/main.go` | the version of a source build | 10 |
| `cmd/tinkerdown/commands/lessons.go` new?, `internal/lessons/` new? | `lessons` and `lessons accept` | 11, 13 |
| `gallery/rule-review/` new? | the page where a person accepts rules, its README and its browser test | 12 |
| `docs/reference/cli.md`, `docs/sources/stream.md` | the flags and the sources | 1 to 9, 11, 13 |

## Assumptions to verify before building

- No tool reads the lines `serve` prints today. The gallery's tests do, and they change with it.
- The official Go SDK for MCP can start a server from `.mcp.json` and call one tool.
- The desktop app's window can open an address of another process on this machine. Today it opens only its own.
- A followed document is read whole up to 4 MiB. A large Trivy file is bigger, so the limit follows milestone 1's 64 MiB.
- Item 25 in the tracker: a scanner's row can contain a secret, and Tinkerdown does not remove it.

## Done when

- [ ] `TestServeReadyLine` starts `serve` with port 8080 taken, and reads a working address from the first line (new)
- [ ] `TestServeDecisionsJSON` reads every decision line from `/decisions.json`, also after the last page is closed (new)
- [ ] `TestUntilDoneE2E` taps Done in a browser, and the command ends with code 0 and a done line (new)
- [ ] `TestSourceAPI` and `TestSourceMCP` feed one page from an API address and from an MCP tool (new)
- [ ] `TestSourceDocument` reads findings from a saved Trivy file and a SARIF file, with no pipeline (new)
- [ ] The same page opens in the desktop app. This is a manual check on macOS and Linux
- [ ] `tinkerdown version` prints a version on a source build
- [ ] `TestFirstRuleE2E` rejects a row with a note, accepts a rule from it in the browser, and finds the rule in `rules.md` (new)
- [ ] An agent writes the same headlines five times with the rule and five times without. A person who does not know which is which marks each headline that breaks the rule. The runs with the rule break it less often

No box is ticked before its check has run. Every page is checked in a real browser, with console logs, server logs and WebSocket messages saved on failure.

## Constraints

- Only a flag names an address, a file or an MCP server. The check for pages from a URL gets a test for each.
- Decision lines at `/decisions.json` are open to anyone who can open the page. The docs say so beside the flag.
- A reviewer's note is text from outside. An agent reads it as data, and only the text of an accepted rule goes into `rules.md`.
- The address in the first line is the one a browser can open, also with `--host`.

## Not in this milestone

Showing a page inside a host tool's own page is F16, in milestone 7. Rules from picks, tapped reasons and test items, a named person for each file, and the insights page are in [milestone 8](8-learn.md).

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | A `--json` mode | A tool would need to know the flag. One fixed word is enough, and handcar already prints the same one |
| 2 | Always a random port | A person who runs one page keeps the address they know |
| 3 | Stop when no row is left | The reviewer may still change a decision, or stop early on purpose |
| 4 | `api:` before the address | People already paste addresses. Today such a flag is taken for a program, and fails |
| 5 | `Results[].Vulnerabilities[]` as in `jq` | `zsh` reads the brackets as a file pattern, so the flag would need quotes |
| 6 | Read the rows on the page | Tinkerdown frees a list five minutes after the last page closes |
| 7 | A server's full command in the flag | It is long, and agents already keep their servers in `.mcp.json` |
| 8 | none considered | An MCP server is a program like any other |
| 9 | Let the desktop app start its own server | It would need every flag of `serve` again |
| 10 | A version file | It would be wrong between releases |
| 11 | Wait until milestone 8 | The main promise of the product would be tested last |
| 12 | Add rules without asking | A wrong rule would change all later work before anyone saw it |
| 13 | Three files from the start | One file is enough to test whether an agent follows a rule |
