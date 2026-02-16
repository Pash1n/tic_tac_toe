package main

import (
	"src/pkg/di"

	"go.uber.org/fx"
)

func main() {
	fx.New(di.Container).Run()
}
