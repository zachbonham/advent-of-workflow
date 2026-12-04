using Dapr.Workflow;
using AssemblyBay;
using AssemblyBay.Activities;
using AssemblyBay.Workflows;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddDaprWorkflow(options =>
{
    options.RegisterWorkflow<AssemblyBayWorkflow>();
    options.RegisterActivity<ManufactureActivity>();
});

var app = builder.Build();

// The challenge's fixed input. POST /start with no body uses it.
var defaultCrate = new CrateOrder("CR-7", ["TRAIN", "DOLL", "KITE", "ROBOT", "YOYO", "DRUM"]);

// Schedules one workflow instance, waits for it to finish and returns its output.
app.MapPost("/start", async (HttpRequest request, DaprWorkflowClient client, CancellationToken ct) =>
{
    var crate = request.ContentLength > 0
        ? await request.ReadFromJsonAsync<CrateOrder>(ct) ?? defaultCrate
        : defaultCrate;

    var instanceId = $"crate-{crate.CrateId}-{Guid.NewGuid().ToString("N")[..6]}";
    await client.ScheduleNewWorkflowAsync(nameof(AssemblyBayWorkflow), instanceId, crate);

    using var timeout = CancellationTokenSource.CreateLinkedTokenSource(ct);
    timeout.CancelAfter(TimeSpan.FromSeconds(30));
    var state = await client.WaitForWorkflowCompletionAsync(instanceId, cancellation: timeout.Token);

    return Results.Ok(new
    {
        instanceId,
        status = state.RuntimeStatus.ToString(),
        output = state.ReadOutputAs<CrateManifest>(),
    });
});

app.MapGet("/status/{instanceId}", async (string instanceId, DaprWorkflowClient client) =>
{
    var state = await client.GetWorkflowStateAsync(instanceId, getInputsAndOutputs: true);
    return state is null || !state.Exists
        ? Results.NotFound()
        : Results.Ok(new { instanceId, status = state.RuntimeStatus.ToString(), output = state.ReadOutputAs<CrateManifest>() });
});

app.Run();
