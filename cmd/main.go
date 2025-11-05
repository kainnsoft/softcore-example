package main

import (
	"context"
	"log"

	"gitlab-vv.devlib/auto/uz/softcore/internal/builder"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	app, err := builder.Build(ctx)
	if err != nil {
		log.Fatalf("api - Start: %v", err)
	}

	app.Run(ctx, cancel)
}
