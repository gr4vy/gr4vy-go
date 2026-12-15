# CreateNetworkTokenEnrollmentBody


## Supported Types

### VisaNetworkTokenEnrollmentCreate

```go
createNetworkTokenEnrollmentBody := operations.CreateCreateNetworkTokenEnrollmentBodyVisa(components.VisaNetworkTokenEnrollmentCreate{/* values here */})
```

### MastercardNetworkTokenEnrollmentCreate

```go
createNetworkTokenEnrollmentBody := operations.CreateCreateNetworkTokenEnrollmentBodyMastercard(components.MastercardNetworkTokenEnrollmentCreate{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch createNetworkTokenEnrollmentBody.Type {
	case operations.CreateNetworkTokenEnrollmentBodyTypeVisa:
		// createNetworkTokenEnrollmentBody.VisaNetworkTokenEnrollmentCreate is populated
	case operations.CreateNetworkTokenEnrollmentBodyTypeMastercard:
		// createNetworkTokenEnrollmentBody.MastercardNetworkTokenEnrollmentCreate is populated
}
```
