using Dapr.Workflow;
using AssemblyBay.Activities;

namespace AssemblyBay.Workflows;

/// <summary>
/// Fan-out / fan-in: schedules one ManufactureActivity per toy without awaiting, then waits for all of them
/// together and builds the crate manifest from their results.
/// </summary>
public sealed class AssemblyBayWorkflow : Workflow<CrateOrder, CrateManifest>
{
    public override async Task<CrateManifest> RunAsync(WorkflowContext context, CrateOrder crate)
    {
        // Fan out: schedule every activity first and keep the tasks.
        var tasks = crate.Toys
            .Select(toy => context.CallActivityAsync<ManufacturedToy>(nameof(ManufactureActivity), toy))
            .ToList();

        // Fan in: wait for all of them together. WhenAll keeps input order.
        var toys = await Task.WhenAll(tasks);

        return new CrateManifest(
            CrateId: crate.CrateId,
            ToyCount: toys.Length,
            BuiltCount: toys.Count(t => !t.Defective),
            DefectiveToys: toys.Where(t => t.Defective).Select(t => t.Toy).ToList(),
            TotalWeightGrams: toys.Where(t => !t.Defective).Sum(t => t.WeightGrams));
    }
}
