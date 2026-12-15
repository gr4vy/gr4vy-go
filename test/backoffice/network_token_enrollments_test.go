package backoffice

import (
	"context"
	"testing"

	"github.com/gr4vy/gr4vy-go/models/components"
	"github.com/gr4vy/gr4vy-go/models/operations"
	"github.com/gr4vy/gr4vy-go/test/harness"
)

// TestNetworkTokenEnrollmentsAreReached exercises the network token enrollment
// endpoints. The feature is off in the sandbox, so they answer 403. Create sends
// an http:// website, so the test never enrolls a merchant if it is turned on.
func TestNetworkTokenEnrollmentsAreReached(t *testing.T) {
	m := harness.Merchant(t)
	ctx := context.Background()
	enrollments := m.Client.MerchantAccounts.NetworkTokenEnrollments

	harness.Reaches(t, "network_token_enrollments.list", func() error {
		_, err := enrollments.List(ctx, operations.ListNetworkTokenEnrollmentsRequest{
			MerchantAccountID: m.MerchantAccountID,
		})
		return err
	})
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
