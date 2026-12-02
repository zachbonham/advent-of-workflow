using Dapr.Workflow;

namespace PneumaticTube.Activities;

/// <summary>Step 3: from the wishes and score, return GIFT-&lt;first wish&gt;-&lt;digits&gt; or COAL-&lt;digits&gt;.</summary>
public sealed class AssignGiftActivity(ILogger<AssignGiftActivity> logger) : WorkflowActivity<NiceListResult, GiftAssignment>
{
    public override Task<GiftAssignment> RunAsync(WorkflowActivityContext context, NiceListResult input)
    {
        var digits = new string(input.LetterId.Where(char.IsDigit).ToArray());

        // Spec is silent on a nice child with no recognised wishes; treat that as coal.
        var giftCode = input.NiceScore >= ReferenceData.NiceThreshold && input.WishCodes.Count > 0
            ? $"GIFT-{input.WishCodes[0]}-{digits}"
            : $"COAL-{digits}";

        logger.LogInformation("AssignGift {ChildName}: {GiftCode}", input.ChildName, giftCode);
        return Task.FromResult(new GiftAssignment(input.ChildName, input.WishCodes, input.NiceScore, giftCode));
    }
}
