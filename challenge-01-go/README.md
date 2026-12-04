# Challenge 01: The Pneumatic Letter Tube (Go)

The Go version of [`challenge-01-dotnet`](../challenge-01-dotnet). It is the same workflow with the same names, input and output, so the two Event Histories should match row for row.

One Dapr workflow, `LetterTubeWorkflow`, that chains three activities in strict sequence. Each activity gets the previous one's output:

```mermaid
flowchart LR
    In([Letter]) --> A[ExtractWishesActivity] -->|ExtractedWishes| B[CheckNiceListActivity] -->|NiceListResult| C[AssignGiftActivity] --> Out([GiftAssignment])
```

| Step | Activity | In | Out |
|---|---|---|---|
| 1 | `ExtractWishesActivity` | `Letter` | `ExtractedWishes` (letterId, childName, wishCodes) |
| 2 | `CheckNiceListActivity` | `ExtractedWishes` | `NiceListResult` (+ niceScore) |
| 3 | `AssignGiftActivity` | `NiceListResult` | `GiftAssignment` (childName, wishCodes, niceScore, giftCode) |

The catalogue and nice list are hard-coded in `models.go`, and no activity makes a network call.

## Side by side with .NET

| | .NET (`challenge-01-dotnet`) | Go (`challenge-01-go`) |
|---|---|---|
| SDK | `Dapr.Workflow` 1.19 | `github.com/dapr/durabletask-go/workflow` + `github.com/dapr/go-sdk/client` |
| Workflow | `Workflow<Letter, GiftAssignment>` class | `func LetterTubeWorkflow(ctx *workflow.WorkflowContext) (any, error)` |
| Activity | `WorkflowActivity<TIn, TOut>` class | `func XxxActivity(ctx workflow.ActivityContext) (any, error)` |
| Registration | `AddDaprWorkflow(o => o.RegisterWorkflow<…>())` | `workflow.NewRegistry()` + `AddWorkflow` / `AddActivity`, then `client.StartWorker` |
| Activity name | `nameof(ExtractWishesActivity)` | the function value `ExtractWishesActivity` (name taken by reflection) |
| App ID / port | `pneumatic-tube` / 5101 | `pneumatic-tube-go` / 5201 |

The app IDs and ports are different, so both versions can run at the same time.

## Files

| File | Contents |
|---|---|
| `workflow.go` | `LetterTubeWorkflow` |
| `activities.go` | The three activities |
| `models.go` | Records and reference data |
| `main.go` | Registry, worker, and the `POST /start` and `GET /status/{instanceId}` endpoints |

## Prerequisites

- Go 1.26+
- Dapr CLI and runtime 1.19+, initialised with Podman: `dapr init --container-runtime podman`
- Dapr Dev Dashboard: `diagrid-dev-dashboard` (http://localhost:9090)

## Run

```powershell
cd challenge-01-go
dapr run -f .
```

Or, without the multi-app run file:

```powershell
dapr run --app-id pneumatic-tube-go -- go run .
```

The API listens on http://localhost:5201.

## Start an instance

Use `start.http` (VS Code REST Client), or:

```powershell
Invoke-RestMethod -Method Post http://localhost:5201/start | ConvertTo-Json -Depth 5
```

With no body, `POST /start` uses the fixed challenge input. It waits for the run to finish and returns the instance ID, the status and the output.

## Expected output

```json
{
  "instanceId": "letter-L-0042-xxxxxx",
  "status": "Completed",
  "output": {
    "childName": "Ada",
    "wishCodes": ["BIK", "CHM", "PUP"],
    "niceScore": 92,
    "giftCode": "GIFT-BIK-0042"
  }
}
```

## Verify in the Dev Dashboard

1. Run `diagrid-dev-dashboard` and open http://localhost:9090.
2. Open **Workflows**, filter to app `pneumatic-tube-go`, then click the `letter-L-0042-…` instance.
3. Scroll to **Event History**. It should show `LetterTubeWorkflow` starting, then `TaskScheduled`/`TaskCompleted` pairs for `ExtractWishesActivity`, `CheckNiceListActivity` and `AssignGiftActivity` in that order, then `ExecutionCompleted`. Expand each `TaskScheduled` row to see that its input is the previous activity's output.
4. Screenshot the Event History for the submission.
