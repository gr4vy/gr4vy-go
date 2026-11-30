# DlocalUPISubscriptionAmountOptionsType

Indicates the amount type for the subscription. Allowed values are: `FIXED`, `VARIABLE`.

## Example Usage

```go
import (
	"github.com/gr4vy/gr4vy-go/models/components"
)

value := components.DlocalUPISubscriptionAmountOptionsTypeFixed

// Open enum: custom values can be created with a direct type cast
custom := components.DlocalUPISubscriptionAmountOptionsType("custom_value")
```


## Values

| Name                                             | Value                                            |
| ------------------------------------------------ | ------------------------------------------------ |
| `DlocalUPISubscriptionAmountOptionsTypeFixed`    | FIXED                                            |
| `DlocalUPISubscriptionAmountOptionsTypeVariable` | VARIABLE                                         |