//go:build windows

package bootstrap

func withAsdfInstallLock(fn func() error) error {
	return fn()
}
