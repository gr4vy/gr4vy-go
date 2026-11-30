# DlocalUPISubscriptionOptionsFrequency

Indicates the frequency for the subscription. Allowed values are: `WEEKLY`, `MONTHLY`, `SEMI_ANNUAL`, `ANNUAL`.

## Example Usage

```go
import (
	"github.com/gr4vy/gr4vy-go/models/components"
)

value := components.DlocalUPISubscriptionOptionsFrequencyWeekly

// Open enum: custom values can be created with a direct type cast
custom := components.DlocalUPISubscriptionOptionsFrequency("custom_value")
```


## Values

| Name                                              | Value                                             |
| ------------------------------------------------- | ------------------------------------------------- |
| `DlocalUPISubscriptionOptionsFrequencyWeekly`     | WEEKLY                                            |
| `DlocalUPISubscriptionOptionsFrequencyMonthly`    | MONTHLY                                           |
| `DlocalUPISubscriptionOptionsFrequencySemiAnnual` | SEMI_ANNUAL                                       |
| `DlocalUPISubscriptionOptionsFrequencyAnnual`     | ANNUAL                                            |