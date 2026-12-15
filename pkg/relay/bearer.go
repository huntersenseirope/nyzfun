// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package relay

import (
	"os"
	"strings"
)

// EnvPlatformRelayToken is read when RelayAPIBearer / config bearer is empty (Docker/legacy).
const EnvPlatformRelayToken = "MOBAZHA_PLATFORM_RELAY_TOKEN"

// BearerFromConfigOrEnv returns trimmed configured Bearer JWT, or the platform-relay
// env token when empty. Matches standalone managed escrow + Settlement HTTP relay wiring.
func BearerFromConfigOrEnv(configured string) string {
	b := strings.TrimSpace(configured)
	if b != "" {
		return b
	}
	return strings.TrimSpace(os.Getenv(EnvPlatformRelayToken))
}
