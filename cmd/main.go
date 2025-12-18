package main

import (
	"log"
	"voice/reader/configuration"
)

func main() {
	startContainer()
}

func startContainer() error {
	ctnr := configuration.NewContainer()
	errChan := make(chan error, 1)
	go func() {
		if err := ctnr.DefineGrpc(); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()
	return <-errChan
}
