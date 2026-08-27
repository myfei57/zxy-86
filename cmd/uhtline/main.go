package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"uhtline/internal/console"
	"uhtline/internal/store"
)

func main() {
	storePath := flag.String("store", "uhtline.json", "file path for the persistent store")
	addr := flag.String("addr", ":8080", "listen address for the control console")
	webRoot := flag.String("web", "web", "directory that holds the frontend pages")
	showVersion := flag.Bool("version", false, "print the console version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(console.Version())
		return
	}

	s := store.Open(*storePath)
	defer s.Close()

	if err := console.Seed(s); err != nil {
		log.Fatalf("seed defaults: %v", err)
	}

	server := console.NewServer(s, *webRoot)
	log.Printf("UHTLine control console listening on %s", *addr)
	if err := http.ListenAndServe(*addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
