// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// +build !darwin
// +build !linux
// +build !netbsd
// +build !openbsd

package repo

// CheckAndSetUlimit is a no-op on non-unix systems
func CheckAndSetUlimit() error {
	return nil
}
