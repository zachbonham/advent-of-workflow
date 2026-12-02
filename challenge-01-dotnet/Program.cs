using Dapr.Workflow;
using PneumaticTube;
using PneumaticTube.Activities;
using PneumaticTube.Workflows;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddDaprWorkflow(options =>
{
    options.RegisterWorkflow<LetterTubeWorkflow>();
    options.RegisterActivity<ExtractWishesActivity>();
    options.RegisterActivity<CheckNiceListActivity>();
    options.RegisterActivity<AssignGiftActivity>();
});

var app = builder.Build();

// The challenge's fixed input. POST /start with no body uses it.
var defaultLetter = new Letter(
    "L-0042",
    "Ada",
    "Dear Santa, I would like a Bicycle, a Chemistry Set and a puppy. Love, Ada");

// Schedules one workflow instance, waits for it to finish and returns its output.
app.MapPost("/start", async (HttpRequest request, DaprWorkflowClient client, CancellationToken ct) =>
{
    var letter = request.ContentLength > 0
        ? await request.ReadFromJsonAsync<Letter>(ct) ?? defaultLetter
        : defaultLetter;

    var instanceId = $"letter-{letter.LetterId}-{Guid.NewGuid().ToString("N")[..6]}";
    await client.ScheduleNewWorkflowAsync(nameof(LetterTubeWorkflow), instanceId, letter);

    using var timeout = CancellationTokenSource.CreateLinkedTokenSource(ct);
    timeout.CancelAfter(TimeSpan.FromSeconds(30));
    var state = await client.WaitForWorkflowCompletionAsync(instanceId, cancellation: timeout.Token);

    return Results.Ok(new
    {
        instanceId,
        status = state.RuntimeStatus.ToString(),
        output = state.ReadOutputAs<GiftAssignment>(),
    });
});

app.MapGet("/status/{instanceId}", async (string instanceId, DaprWorkflowClient client) =>
{
    var state = await client.GetWorkflowStateAsync(instanceId, getInputsAndOutputs: true);
    return state is null || !state.Exists
        ? Results.NotFound()
        : Results.Ok(new { instanceId, status = state.RuntimeStatus.ToString(), output = state.ReadOutputAs<GiftAssignment>() });
});

app.Run();
