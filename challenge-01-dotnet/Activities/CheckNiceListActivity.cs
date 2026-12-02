using Dapr.Workflow;

namespace PneumaticTube.Activities;

/// <summary>Step 2: look up the child's nice-list score and pass it on together with the wishes.</summary>
public sealed class CheckNiceListActivity(ILogger<CheckNiceListActivity> logger) : WorkflowActivity<ExtractedWishes, NiceListResult>
{
    public override Task<NiceListResult> RunAsync(WorkflowActivityContext context, ExtractedWishes wishes)
    {
        // A child missing from the nice list scores 0 (and so gets coal).
        var score = ReferenceData.NiceList.GetValueOrDefault(wishes.ChildName, 0);

        logger.LogInformation("CheckNiceList {ChildName}: {Score}", wishes.ChildName, score);
        return Task.FromResult(new NiceListResult(wishes.LetterId, wishes.ChildName, wishes.WishCodes, score));
    }
}
