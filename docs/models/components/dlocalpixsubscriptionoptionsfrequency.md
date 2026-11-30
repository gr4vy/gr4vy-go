# DlocalPIXSubscriptionOptionsFrequency

Indicates the frequency unit for the subscription. Allowed values are: `WEEKLY`, `MONTHLY`, `QUARTERLY`, `SEMI_ANNUAL`, `ANNUAL`.

## Example Usage

```go
import (
	"github.com/gr4vy/gr4vy-go/models/components"
)

value := components.DlocalPIXSubscriptionOptionsFrequencyWeekly

// Open enum: custom values can be created with a direct type cast
custom := components.DlocalPIXSubscriptionOptionsFrequency("custom_value")
```


## Values

| Name                                              | Value                                             |
| ------------------------------------------------- | ------------------------------------------------- |
| `DlocalPIXSubscriptionOptionsFrequencyWeekly`     | WEEKLY                                            |
| `DlocalPIXSubscriptionOptionsFrequencyMonthly`    | MONTHLY                                           |
| `DlocalPIXSubscriptionOptionsFrequencyQuarterly`  | QUARTERLY                                         |
| `DlocalPIXSubscriptionOptionsFrequencySemiAnnual` | SEMI_ANNUAL                                       |
| `DlocalPIXSubscriptionOptionsFrequencyAnnual`     | ANNUAL                                            |