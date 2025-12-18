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
	log.Printf("gRPC server listening on %s:%d\n", ctnr.Variable.Api.Ip, ctnr.Variable.Api.Port)
	go func() {
		if err := ctnr.DefineGrpc(); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()
	return <-errChan
}
