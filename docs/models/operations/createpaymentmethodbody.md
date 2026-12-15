# CreatePaymentMethodBody


## Supported Types

### CardPaymentMethodCreate

```go
createPaymentMethodBody := operations.CreateCreatePaymentMethodBodyCardPaymentMethodCreate(components.CardPaymentMethodCreate{/* values here */})
```

### RedirectPaymentMethodCreate

```go
createPaymentMethodBody := operations.CreateCreatePaymentMethodBodyRedirectPaymentMethodCreate(components.RedirectPaymentMethodCreate{/* values here */})
```

### CheckoutSessionPaymentMethodCreate

```go
createPaymentMethodBody := operations.CreateCreatePaymentMethodBodyCheckoutSessionPaymentMethodCreate(components.CheckoutSessionPaymentMethodCreate{/* values here */})
```

### PlaidPaymentMethodCreate

```go
createPaymentMethodBody := operations.CreateCreatePaymentMethodBodyPlaidPaymentMethodCreate(components.PlaidPaymentMethodCreate{/* values here */})
```

### ACHBankPaymentMethodCreate

```go
createPaymentMethodBody := operations.CreateCreatePaymentMethodBodyACHBankPaymentMethodCreate(components.ACHBankPaymentMethodCreate{/* values here */})
```

### BACSBankPaymentMethodCreate

```go
createPaymentMethodBody := operations.CreateCreatePaymentMethodBodyBACSBankPaymentMethodCreate(components.BACSBankPaymentMethodCreate{/* values here */})
```

### SEPABankPaymentMethodCreate

```go
createPaymentMethodBody := operations.CreateCreatePaymentMethodBodySEPABankPaymentMethodCreate(components.SEPABankPaymentMethodCreate{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch createPaymentMethodBody.Type {
	case operations.CreatePaymentMethodBodyTypeCardPaymentMethodCreate:
		// createPaymentMethodBody.CardPaymentMethodCreate is populated
	case operations.CreatePaymentMethodBodyTypeRedirectPaymentMethodCreate:
		// createPaymentMethodBody.RedirectPaymentMethodCreate is populated
	case operations.CreatePaymentMethodBodyTypeCheckoutSessionPaymentMethodCreate:
		// createPaymentMethodBody.CheckoutSessionPaymentMethodCreate is populated
	case operations.CreatePaymentMethodBodyTypePlaidPaymentMethodCreate:
		// createPaymentMethodBody.PlaidPaymentMethodCreate is populated
	case operations.CreatePaymentMethodBodyTypeACHBankPaymentMethodCreate:
		// createPaymentMethodBody.ACHBankPaymentMethodCreate is populated
	case operations.CreatePaymentMethodBodyTypeBACSBankPaymentMethodCreate:
		// createPaymentMethodBody.BACSBankPaymentMethodCreate is populated
	case operations.CreatePaymentMethodBodyTypeSEPABankPaymentMethodCreate:
		// createPaymentMethodBody.SEPABankPaymentMethodCreate is populated
}
```
