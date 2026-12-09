# NetworkTokenEnrollmentStatus

## Example Usage

```go
import (
	"github.com/gr4vy/gr4vy-go/models/components"
)

value := components.NetworkTokenEnrollmentStatusPending

// Open enum: custom values can be created with a direct type cast
custom := components.NetworkTokenEnrollmentStatus("custom_value")
```


## Values

| Name                                     | Value                                    |
| ---------------------------------------- | ---------------------------------------- |
| `NetworkTokenEnrollmentStatusPending`    | pending                                  |
| `NetworkTokenEnrollmentStatusProcessing` | processing                               |
| `NetworkTokenEnrollmentStatusSucceeded`  | succeeded                                |
| `NetworkTokenEnrollmentStatusFailed`     | failed                                   |