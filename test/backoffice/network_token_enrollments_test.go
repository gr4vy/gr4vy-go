package backoffice

import (
	"context"
	"testing"

	"github.com/gr4vy/gr4vy-go/models/components"
	"github.com/gr4vy/gr4vy-go/models/operations"
	"github.com/gr4vy/gr4vy-go/test/harness"
)

// TestNetworkTokenEnrollmentsAreReached exercises the network token enrollment
// endpoints. List is a 2xx and get hits a missing id. Create sends an http://
// website, which the API rejects before it contacts the card scheme, so the test
// never enrolls a merchant.
func TestNetworkTokenEnrollmentsAreReached(t *testing.T) {
	m := harness.Merchant(t)
	ctx := context.Background()
	enrollments := m.Client.MerchantAccounts.NetworkTokenEnrollments

	if _, err := enrollments.List(ctx, operations.ListNetworkTokenEnrollmentsRequest{
		MerchantAccountID: m.MerchantAccountID,
	}); err != nil {
		t.Fatalf("list network token enrollments: %v", err)
	}

	harness.Reaches(t, "network_token_enrollments.create", func() error {
		_, err := enrollments.Create(ctx, m.MerchantAccountID, operations.CreateCreateNetworkTokenEnrollmentBodyMastercard(
			components.MastercardNetworkTokenEnrollmentCreate{
				LegalName:   "E2E Merchant Ltd",
				DisplayName: "E2E Merchant",
				WebsiteURL:  "http://example.com",
			},
		))
		return err
	})
	harness.Reaches(t, "network_token_enrollments.get", func() error {
		_, err := enrollments.Get(ctx, m.MerchantAccountID, harness.MissingID)
		return err
	})
}
