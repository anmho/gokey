package main

import (
	"log"
	"net/http"

	"github.com/anmho/gokey/gen/proto/kvstore/v1/kvstorev1connect"
	"github.com/anmho/gokey/internal/server"
	"github.com/cockroachdb/pebble"
)


func main() {
	db, err := pebble.Open("pebble", nil)
	if err != nil {
		log.Fatalln(err)
	}

	kvHandler := server.New(db)

	mux := http.NewServeMux()
	path, handler := kvstorev1connect.NewKeyValueStoreServiceHandler(
		kvHandler,
	)

	mux.Handle(path, handler)
	p := new(http.Protocols)
	
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)

	s := http.Server{
		Addr: "localhost:8080",
		Handler: mux,
		Protocols: p,
	}

	s.ListenAndServe()
}