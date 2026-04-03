package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/agent/service"
)

func GenerateText(ctx context.Context, prompt string) (string, error) {
	return service.GenerateText(ctx, prompt)
}

