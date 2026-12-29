//go:build !linux

package main

import (
	"context"
	"fmt"
)

func watchBait(ctx context.Context, paths []string, a *Alerter) error {
	return fmt.Errorf("sorveglianza esche disponibile solo su Linux")
}
