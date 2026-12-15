package backoffice

import (
	"context"
	"errors"
	"testing"

	"github.com/gr4vy/gr4vy-go/models/components"
	"github.com/gr4vy/gr4vy-go/models/operations"
	"github.com/gr4vy/gr4vy-go/test/harness"
)

// TestNetworkTokenEnrollments enrolls a merchant of its own, because an
// enrollment turns on network tokens for the whole merchant account. The sandbox
// simulates the card scheme.
func TestNetworkTokenEnrollments(t *testing.T) {
	m, err := harness.SetupMerchant()
	if errors.Is(err, harness.ErrNoPrivateKey) {
		t.Skipf("skipping live E2E: %v", err)
	}
	if err != nil {
		t.Fatalf("set up merchant: %v", err)
	}
	t.Cleanup(func() { harness.DeleteMerchantAccount(m.PrivateKey, m.MerchantAccountID) })

	ctx := context.Background()
	enrollments := m.Client.MerchantAccounts.NetworkTokenEnrollments

	created, err := enrollments.Create(ctx, m.MerchantAccountID, operations.CreateCreateNetworkTokenEnrollmentBodyMastercard(
		components.MastercardNetworkTokenEnrollmentCreate{
			LegalName:   "E2E Merchant Ltd",
			DisplayName: "E2E Merchant",
			WebsiteURL:  "https://www.example.com",
		},
	))
	if err != nil {
		t.Fatalf("create network token enrollment: %v", err)
	}
	if created.Scheme != components.CardSchemeMastercard {
		t.Errorf("scheme = %q, want mastercard", created.Scheme)
	}
	if created.Status != components.NetworkTokenEnrollmentStatusSucceeded {
		t.Errorf("status = %q, want succeeded", created.Status)
	}

	list, err := enrollments.List(ctx, operations.ListNetworkTokenEnrollmentsRequest{
		MerchantAccountID: m.MerchantAccountID,
	})
	if err != nil {
		t.Fatalf("list network token enrollments: %v", err)
	}
	if items := list.Result.Items; len(items) != 1 || items[0].ID != created.ID {
		t.Errorf("list returned %d enrollments, want only %s", len(items), created.ID)
	}

	fetched, err := enrollments.Get(ctx, m.MerchantAccountID, created.ID)
	if err != nil {
		t.Fatalf("get network token enrollment: %v", err)
	}
	if fetched.ID != created.ID {
		t.Errorf("id = %q, want %q", fetched.ID, created.ID)
	}
}
