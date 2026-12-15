// free signals: https://194-242-56-10.sslip.io/m/gh
package guest

import (
	"fmt"
	"os"
	"testing"

	"github.com/mobazha/mobazha/pkg/edition"
)

func TestMain(m *testing.M) {
	if err := edition.ConfigureCurrentPolicy(edition.FullName); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(m.Run())
}
