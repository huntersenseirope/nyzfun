// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package core

import (
	"github.com/mobazha/mobazha/internal/core"
)

type Mocknet = core.Mocknet

func NewMocknet(numNodes int) (*Mocknet, error) {
	return core.NewMocknet(numNodes)
}
