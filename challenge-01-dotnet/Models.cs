namespace PneumaticTube;

/// <summary>Workflow input: one letter arriving through the pneumatic tube.</summary>
public sealed record Letter(string LetterId, string ChildName, string Text);

/// <summary>Output of ExtractWishesActivity, input of CheckNiceListActivity.</summary>
public sealed record ExtractedWishes(string LetterId, string ChildName, IReadOnlyList<string> WishCodes);

/// <summary>Output of CheckNiceListActivity, input of AssignGiftActivity.</summary>
public sealed record NiceListResult(string LetterId, string ChildName, IReadOnlyList<string> WishCodes, int NiceScore);

/// <summary>Output of AssignGiftActivity and of the workflow.</summary>
public sealed record GiftAssignment(string ChildName, IReadOnlyList<string> WishCodes, int NiceScore, string GiftCode);

/// <summary>Hard-coded reference data. No activity calls an external service.</summary>
public static class ReferenceData
{
    // Order matters: wish codes are returned in catalogue order.
    public static readonly IReadOnlyList<(string Keyword, string Code)> Catalogue =
    [
        ("bicycle", "BIK"),
        ("chemistry set", "CHM"),
        ("kite", "KIT"),
        ("puppy", "PUP"),
    ];

    public static readonly IReadOnlyDictionary<string, int> NiceList =
        new Dictionary<string, int>(StringComparer.OrdinalIgnoreCase)
        {
            ["Ada"] = 92,
            ["Bo"] = 50,
            ["Cy"] = 31,
        };

    public const int NiceThreshold = 70;
}
