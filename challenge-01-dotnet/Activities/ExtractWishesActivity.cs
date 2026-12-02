using System.Text.RegularExpressions;
using Dapr.Workflow;

namespace PneumaticTube.Activities;

/// <summary>Step 1: find catalogue keywords in the letter text and return their codes in catalogue order.</summary>
public sealed class ExtractWishesActivity(ILogger<ExtractWishesActivity> logger) : WorkflowActivity<Letter, ExtractedWishes>
{
    public override Task<ExtractedWishes> RunAsync(WorkflowActivityContext context, Letter letter)
    {
        var codes = ReferenceData.Catalogue
            .Where(entry => Regex.IsMatch(letter.Text, $@"\b{Regex.Escape(entry.Keyword)}\b", RegexOptions.IgnoreCase))
            .Select(entry => entry.Code)
            .ToList();

        logger.LogInformation("ExtractWishes {LetterId}: [{Codes}]", letter.LetterId, string.Join(", ", codes));
        return Task.FromResult(new ExtractedWishes(letter.LetterId, letter.ChildName, codes));
    }
}
