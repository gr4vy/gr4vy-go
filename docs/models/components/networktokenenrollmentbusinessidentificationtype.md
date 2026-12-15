# NetworkTokenEnrollmentBusinessIdentificationType

Visa's business identification types, without the personal IDs (`SSN`,
`SIN`) and `BID`, which requires contacting Visa first.

## Example Usage

```go
import (
	"github.com/gr4vy/gr4vy-go/models/components"
)

value := components.NetworkTokenEnrollmentBusinessIdentificationTypeAbn

// Open enum: custom values can be created with a direct type cast
custom := components.NetworkTokenEnrollmentBusinessIdentificationType("custom_value")
```


## Values

| Name                                                              | Value                                                             |
| ----------------------------------------------------------------- | ----------------------------------------------------------------- |
| `NetworkTokenEnrollmentBusinessIdentificationTypeAbn`             | ABN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeAcn`             | ACN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeBin`             | BIN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeBir`             | BIR                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeBn`              | BN                                                                |
| `NetworkTokenEnrollmentBusinessIdentificationTypeBrn`             | BRN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeBrno`            | BRNO                                                              |
| `NetworkTokenEnrollmentBusinessIdentificationTypeCl`              | CL                                                                |
| `NetworkTokenEnrollmentBusinessIdentificationTypeCln`             | CLN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeCnpj`            | CNPJ                                                              |
| `NetworkTokenEnrollmentBusinessIdentificationTypeCorporateNumber` | CORPORATE_NUMBER                                                  |
| `NetworkTokenEnrollmentBusinessIdentificationTypeCr`              | CR                                                                |
| `NetworkTokenEnrollmentBusinessIdentificationTypeCuit`            | CUIT                                                              |
| `NetworkTokenEnrollmentBusinessIdentificationTypeEdrpou`          | EDRPOU                                                            |
| `NetworkTokenEnrollmentBusinessIdentificationTypeEin`             | EIN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeHkbr`            | HKBR                                                              |
| `NetworkTokenEnrollmentBusinessIdentificationTypeIni`             | INI                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeNationalID`      | NATIONAL_ID                                                       |
| `NetworkTokenEnrollmentBusinessIdentificationTypeNib`             | NIB                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeNid`             | NID                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeNzbn`            | NZBN                                                              |
| `NetworkTokenEnrollmentBusinessIdentificationTypePan`             | PAN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeRfc`             | RFC                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeRnc`             | RNC                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeRuc`             | RUC                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeRut`             | RUT                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeTc`              | TC                                                                |
| `NetworkTokenEnrollmentBusinessIdentificationTypeUen`             | UEN                                                               |
| `NetworkTokenEnrollmentBusinessIdentificationTypeUsci`            | USCI                                                              |
| `NetworkTokenEnrollmentBusinessIdentificationTypeVat`             | VAT                                                               |