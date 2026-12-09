# NetworkTokenEnrollmentErrorCode

## Example Usage

```go
import (
	"github.com/gr4vy/gr4vy-go/models/components"
)

value := components.NetworkTokenEnrollmentErrorCodeAlreadyConfigured

// Open enum: custom values can be created with a direct type cast
custom := components.NetworkTokenEnrollmentErrorCode("custom_value")
```


## Values

| Name                                               | Value                                              |
| -------------------------------------------------- | -------------------------------------------------- |
| `NetworkTokenEnrollmentErrorCodeAlreadyConfigured` | already_configured                                 |
| `NetworkTokenEnrollmentErrorCodeAlreadyRegistered` | already_registered                                 |
| `NetworkTokenEnrollmentErrorCodeProviderError`     | provider_error                                     |
| `NetworkTokenEnrollmentErrorCodeRejected`          | rejected                                           |
| `NetworkTokenEnrollmentErrorCodeTimeout`           | timeout                                            |