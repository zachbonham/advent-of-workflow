using Dapr.Workflow;
using PneumaticTube.Activities;

namespace PneumaticTube.Workflows;

/// <summary>
/// Task chaining: each activity is scheduled by the workflow and receives the previous activity's output.
/// </summary>
public sealed class LetterTubeWorkflow : Workflow<Letter, GiftAssignment>
{
    public override async Task<GiftAssignment> RunAsync(WorkflowContext context, Letter letter)
    {
        var wishes = await context.CallActivityAsync<ExtractedWishes>(nameof(ExtractWishesActivity), letter);
        var niceResult = await context.CallActivityAsync<NiceListResult>(nameof(CheckNiceListActivity), wishes);
        var gift = await context.CallActivityAsync<GiftAssignment>(nameof(AssignGiftActivity), niceResult);
        return gift;
    }
}
