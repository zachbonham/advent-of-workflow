# Challenge 02: Assembly Bay Seven (Go)

The Go version of `challenge-02-dotnet`. It is the same workflow with the same names, input and output, so the two Event Histories should match row for row.

One Dapr workflow, `AssemblyBayWorkflow`, that builds a crate of toys in parallel (fan-out / fan-in). It schedules one `ManufactureActivity` per toy **without waiting**, keeps the tasks, then waits for all of them together and builds the crate manifest from their results.

```mermaid
flowchart LR
    In(["CrateOrder: CR-7, 6 toy codes"]) --> F{{"fan out: schedule all"}}
    F --> M1["ManufactureActivity: TRAIN"]
    F --> M2["ManufactureActivity: DOLL"]
    F --> M3["ManufactureActivity: KITE"]
    F --> M4["ManufactureActivity: ROBOT"]
    F --> M5["ManufactureActivity: YOYO"]
    F --> M6["ManufactureActivity: DRUM"]
    M1 & M2 & M3 & M4 & M5 & M6 --> J{{"fan in: wait for all"}}
    J --> Out(["CrateManifest"])
```

| Name | Kind | In | Out |
|---|---|---|---|
| `AssemblyBayWorkflow` | workflow | `CrateOrder` (crateId, toys) | `CrateManifest` (crateId, toyCount, builtCount, defectiveToys, totalWeightGrams) |
| `ManufactureActivity` | activity, once per toy | toy code | `ManufacturedToy` (toy, weightGrams, defective) |

`ManufactureActivity` looks the toy up in a hard-coded catalogue (`toyCatalogue` in `models.go`) and never throws: a defective toy is a result. Each one takes 500 ms on the bench, so the parallel run shows in the timings (about 0.9 s in total, against 3 s in sequence). The manifest is built only from the activity results: defective toys in input order, and the sum of the weights of the toys that are not defective.

## Prerequisites

- Go 1.26+
- Dapr CLI and runtime 1.19+, initialised with Podman: `dapr init --container-runtime podman`
- Dapr Dev Dashboard: `diagrid-dev-dashboard` (http://localhost:9090)

## How the fan-out is written

```go
tasks := make([]workflow.Task, 0, len(crate.Toys))
for _, toy := range crate.Toys { // every activity is scheduled here, none awaited
    tasks = append(tasks, ctx.CallActivity(ManufactureActivity, workflow.WithActivityInput(toy)))
}
for i, task := range tasks {     // ...and only then waited for
    if err := task.Await(&toys[i]); err != nil { return nil, err }
}
```

The Go SDK has no `WhenAll`. Awaiting tasks that are all already scheduled is the Go fan-in: the six activities run in parallel and the workflow resumes once the last one has finished.

## Files

| File | Contents |
|---|---|
| `workflow.go` | `AssemblyBayWorkflow` |
| `activities.go` | `ManufactureActivity` |
| `models.go` | Records and the toy catalogue |
| `main.go` | Registry, worker, and the `POST /start` and `GET /status/{instanceId}` endpoints |

## Run

```powershell
cd challenge-02-go
dapr run -f .
```

Or, without the multi-app run file:

```powershell
dapr run --app-id assembly-bay-go -- go run .
```

The API listens on http://localhost:5202. The .NET and Go versions use different app IDs and ports (5102 and 5202), so both can run at the same time.

## Start an instance

Use `start.http` (VS Code REST Client), or:

```powershell
Invoke-RestMethod -Method Post http://localhost:5202/start | ConvertTo-Json -Depth 5
```

With no body, `POST /start` uses the fixed challenge input (`CR-7`: TRAIN, DOLL, KITE, ROBOT, YOYO, DRUM). It waits for the run to finish and returns the instance ID, the status and the output.

## Expected output

```json
{
  "instanceId": "crate-CR-7-xxxxxx",
  "status": "Completed",
  "output": {
    "crateId": "CR-7",
    "toyCount": 6,
    "builtCount": 5,
    "defectiveToys": ["YOYO"],
    "totalWeightGrams": 5000
  }
}
```

Reported number: **`totalWeightGrams` = 5000** (1200 + 450 + 300 + 2100 + 950; YOYO is defective and not counted).

## Verify in the Dev Dashboard

1. Run `diagrid-dev-dashboard` and open http://localhost:9090.
2. Open **Workflows**, filter to app `assembly-bay-go`, then click the `crate-CR-7-…` instance.
3. Scroll to **Event History**. After `ExecutionStarted` (`AssemblyBayWorkflow`) there are **six `TaskScheduled` rows for `ManufactureActivity` in a row (event IDs 0–5) before the first `TaskCompleted`**. That is the fan-out. The six `TaskCompleted` rows follow, then `ExecutionCompleted` with the manifest.
4. Screenshot the part of the Event History with the six `TaskScheduled` rows for the submission.

The same history is available from the CLI:

```powershell
dapr workflow history <instanceId> --app-id assembly-bay-go
```
