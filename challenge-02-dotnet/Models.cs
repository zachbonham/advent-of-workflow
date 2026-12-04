namespace AssemblyBay;

/// <summary>Workflow input: one crate and the toy codes to build for it.</summary>
public sealed record CrateOrder(string CrateId, IReadOnlyList<string> Toys);

/// <summary>Output of ManufactureActivity: one toy off the bench.</summary>
public sealed record ManufacturedToy(string Toy, int WeightGrams, bool Defective);

/// <summary>Output of the workflow, built from the ManufactureActivity results.</summary>
public sealed record CrateManifest(
    string CrateId,
    int ToyCount,
    int BuiltCount,
    IReadOnlyList<string> DefectiveToys,
    int TotalWeightGrams);

/// <summary>Hard-coded reference data. No activity calls an external service.</summary>
public static class ToyCatalogue
{
    public static readonly IReadOnlyDictionary<string, (int WeightGrams, bool Defective)> Entries =
        new Dictionary<string, (int, bool)>(StringComparer.OrdinalIgnoreCase)
        {
            ["TRAIN"] = (1200, false),
            ["DOLL"] = (450, false),
            ["KITE"] = (300, false),
            ["ROBOT"] = (2100, false),
            ["DRUM"] = (950, false),
            ["BLOCKS"] = (600, false),
            ["PUZZLE"] = (350, false),
            ["YOYO"] = (80, true),
        };
}
