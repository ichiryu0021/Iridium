//go:build !windows

package update

import (
	"context"
	"errors"
)

func replaceElevated(context.Context, string, string, string) error {
	return errors.New("elevated replacement is only used on Windows")
}
