// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package payment

import (
	"testing"

	"github.com/mobazha/mobazha/pkg/models"
	"github.com/stretchr/testify/require"
)

func TestShouldInvokeAsyncPaymentVerifiedHandler_BuyerAndVendor(t *testing.T) {
	require.True(t, shouldInvokeAsyncPaymentVerifiedHandler(&models.Order{
		MyRole: string(models.RoleVendor),
	}))
	require.True(t, shouldInvokeAsyncPaymentVerifiedHandler(&models.Order{
		MyRole: string(models.RoleBuyer),
	}))
	require.False(t, shouldInvokeAsyncPaymentVerifiedHandler(nil))
}
