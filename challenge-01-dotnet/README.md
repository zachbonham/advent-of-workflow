# Challenge 01: The Pneumatic Letter Tube (.NET)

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

The catalogue and nice list are hard-coded in `Models.cs`, and no activity makes a network call.

## Prerequisites

- .NET 10 SDK
- Dapr CLI and runtime 1.19+, initialised with Podman: `dapr init --container-runtime podman`
- Dapr Dev Dashboard: `diagrid-dev-dashboard` (http://localhost:9090)

## Run

```sh
cd challenge-01-dotnet
dapr run -f .
```

Or, without the multi-app run file:

```sh
dapr run --app-id pneumatic-tube -- dotnet run
```

The API listens on http://localhost:5101.

## Start an instance

Use `start.http` (VS Code REST Client or Visual Studio), or:

```sh
curl -X POST http://localhost:5101/start
```

```powershell
Invoke-RestMethod -Method Post http://localhost:5101/start | ConvertTo-Json -Depth 5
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
2. Open **Workflows**, then click the `letter-L-0042-…` instance.
3. Scroll to **Event History**. It should show `LetterTubeWorkflow` starting, then `TaskScheduled`/`TaskCompleted` pairs for `ExtractWishesActivity`, `CheckNiceListActivity` and `AssignGiftActivity` in that order, then `ExecutionCompleted`. Expand each `TaskScheduled` row to see that its input is the previous activity's output.
4. Screenshot the Event History for the submission.
