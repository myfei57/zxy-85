package main

import (
	"flag"
	"log"
	"net/http"

	"kilnfiring/internal/cfg"
	"kilnfiring/internal/console"
)

func main() {
	addr := flag.String("addr", "", "http listen address")
	dataDir := flag.String("data", "", "data directory")
	webDir := flag.String("web", "", "web directory")
	flag.Parse()
	config := cfg.Default()
	if *addr != "" {
		config.HTTPAddr = *addr
	}
	if *dataDir != "" {
		config.DataDir = *dataDir
	}
	if *webDir != "" {
		config.WebDir = *webDir
	}
	server, err := console.New(config)
	if err != nil {
		log.Fatalf("start kiln console: %v", err)
	}
	server.Start()
	defer server.Stop()
	log.Printf("kiln console listening on %s", config.HTTPAddr)
	if err := http.ListenAndServe(config.HTTPAddr, server.Routes()); err != nil {
		log.Fatalf("serve kiln console: %v", err)
	}
}
