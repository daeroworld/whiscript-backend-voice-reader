package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"voice/reader/configuration"
)

func main() {
	log.Printf("starting app")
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

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	<-sig
	return nil
}
