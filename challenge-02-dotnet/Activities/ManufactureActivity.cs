using Dapr.Workflow;

namespace AssemblyBay.Activities;

/// <summary>
/// Builds one toy: looks the code up in the catalogue and returns its weight and whether it is defective.
/// Never throws: a defective toy is a result, not an error.
/// </summary>
public sealed class ManufactureActivity(ILogger<ManufactureActivity> logger) : WorkflowActivity<string, ManufacturedToy>
{
    public override async Task<ManufacturedToy> RunAsync(WorkflowActivityContext context, string toy)
    {
        // A short bench time, so the parallel run is visible in the Event History timestamps.
        await Task.Delay(TimeSpan.FromMilliseconds(500));

        // The spec only covers catalogue toys. An unknown code is reported as defective with no weight rather than thrown.
        var result = ToyCatalogue.Entries.TryGetValue(toy, out var entry)
            ? new ManufacturedToy(toy, entry.WeightGrams, entry.Defective)
            : new ManufacturedToy(toy, 0, Defective: true);

        logger.LogInformation("Manufacture {Toy}: {WeightGrams} g, defective={Defective}", result.Toy, result.WeightGrams, result.Defective);
        return result;
    }
}
