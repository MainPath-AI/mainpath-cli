//go:build windows

package confirm

import "fmt"

func EnsureAsdf() error {
	return fmt.Errorf("asdf is not installed")
}
