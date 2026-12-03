# Functions

## Store.GetAllocationDrift(ctx Context, groups []AllocationGroup) (\*AllocationDrift, error)

1. Read the registered instruments and resolve each group's members: the assets, never liabilities, whose class, tax category or id the group names. A holding in two groups is an error; a name that matches nothing is kept to be reported.
2. Take the series of the gross value of all assets by snapshot date; a date on which an asset has no gross value is left out.
3. Judge each group on every date of the series: above its maximum or below its minimum, compared by cross multiplication so no division rounds it, and never on a date with no assets.
4. For a group outside its band on the latest date, find the start of the stay: the day after the most recent day on a different side, or the first day of the series.
5. Read each member's allocation and value on the latest date.
6. If there is no series or the latest date has no assets, return nil.

#### Errors

- **1.** return ErrInvalidInput for a holding in two groups, or the wrapped error of the registry.
- **2-5.** return the wrapped database error.

A group with a minimum and no members has allocation zero and is below it, which makes a missing holding visible.
