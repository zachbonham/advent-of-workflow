# Advent of Workflow: working agreement

This is my fork (zachbonham/advent-of-workflow) of diagrid-labs/advent-of-workflow: twelve Dapr Workflow challenges, published as GitHub issues on the upstream repo. Read `README.md` for the rules and `PLAN.md` for my conventions. For each challenge, fetch the issue first and treat its acceptance criteria as the spec.

## Environment (Windows)

- .NET 10 SDK, Dapr CLI and runtime 1.19, initialised with **Podman** (`dapr init --container-runtime podman`). Never use or assume Docker.
- The Dapr Dev Dashboard (`diagrid-dev-dashboard`, http://localhost:9090) is how runs are verified.
- The shell is PowerShell. Give commands in PowerShell syntax (`Invoke-RestMethod`, not `curl -X`).

## Conventions

- **Language:** C# by default. Folder per challenge: `challenge-NN-dotnet/`. A Go version, if I ask for one, goes in `challenge-NN-go/`.
- **One branch and one PR per challenge**, branch named after the folder (for example `challenge-01-dotnet`). Use git worktrees when working on more than one challenge at once.
- **PRs target my fork only:** always `gh pr create --repo zachbonham/advent-of-workflow --base main`. Never open PRs or issues on diagrid-labs repos.
- **I open the leaderboard submission issue myself.** Don't create it, but put the submission checklist in the PR description.
- Keep Claude co-author attribution on commits.

## App shape (reuse across challenges)

- ASP.NET minimal API with the `Dapr.Workflow` NuGet package (1.19.x), plus `AddDaprWorkflow` registering each workflow and activity class.
- `POST /start`: with no body, runs the challenge's fixed input, waits for completion and returns `{ instanceId, status, output }`. `GET /status/{instanceId}` returns the same shape.
- Each challenge folder has: `dapr.yaml` (for `dapr run -f .`), `Properties/launchSettings.json` (a fixed port per challenge, 51NN), `start.http`, `.gitignore` (bin/obj) and a `README.md` with a Mermaid diagram, run steps, expected output and Dev Dashboard checks.
- Workflow, activity and record names must read clearly in the Event History, because reviewers match them against the source. Use `nameof(...)` when scheduling.
- Keep workflow code deterministic: no `DateTime.Now`, `Guid.NewGuid()`, I/O or randomness inside `RunAsync` of a workflow. Use `context.CurrentUtcDateTime` and `context.NewGuid()`, and put side effects in activities.
- Hard-code reference data unless the challenge says otherwise.

## Definition of done for each challenge

1. `dotnet build` is clean.
2. `dapr run -f .` starts, `POST /start` returns `Completed` with the output the challenge expects, and you've checked the required reported number.
3. The Event History shows the expected activities in the expected order (check through the Dev Dashboard or `GET /status`).
4. Commit, push, and open the PR. The description covers how to run, how to verify (what to look for in the Event History) and the submission checklist: challenge number, link, screenshot, pasted output and the optional Diagrid bonus.
5. Tell me when it's ready for my screenshot.

## Diagrid bonus (optional)

If I ask for it, run the same workflow on Diagrid using the `diagrid` plugin. The evidence is the workflow graph under Monitoring > Workflows. It never replaces the Dapr OSS run.
