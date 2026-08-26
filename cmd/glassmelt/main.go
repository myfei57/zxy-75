package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"glassmelt/internal/audit"
	"glassmelt/internal/batch"
	"glassmelt/internal/burner"
	"glassmelt/internal/console"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/feeder"
	"glassmelt/internal/forehearth"
	"glassmelt/internal/furnace"
	"glassmelt/internal/lehr"
	"glassmelt/internal/mold"
	"glassmelt/internal/ns"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

func main() {
	addr := os.Getenv("GLASSMELT_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	dataDir := os.Getenv("GLASSMELT_DATA")
	if dataDir == "" {
		dataDir = filepath.Join(".", "data")
	}
	storePath := filepath.Join(dataDir, "glassmelt.json")
	storage, err := store.New(storePath)
	if err != nil {
		log.Fatal(err)
	}
	bus := event.New()
	namespace := ns.New(storage)
	auditor := audit.New(storage)
	anneal := curve.New("lehr-default", []curve.Point{
		{Elapsed: 0, Temp: 560},
		{Elapsed: 900, Temp: 480},
		{Elapsed: 1800, Temp: 380},
		{Elapsed: 2700, Temp: 220},
	})
	if err := anneal.Validate(); err != nil {
		log.Fatal(err)
	}
	furn := furnace.New(storage, bus)
	charger := batch.New(storage, bus)
	burn := burner.New(storage, bus)
	tem := temp.New(storage, bus, anneal, burn)
	fore := forehearth.New(storage, bus, tem)
	feed := feeder.New(storage, bus, fore)
	moldCtl := mold.New(storage, bus, feed)
	lehrCtl := lehr.New(storage, bus, tem, anneal)
	server, err := console.New(storage, bus, namespace, auditor, furn, charger, burn, tem, fore, feed, moldCtl, lehrCtl, anneal, "web")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("glassmelt %s listening on %s", server.NamespaceLabel(), addr)
	if err := http.ListenAndServe(addr, server.Router()); err != nil {
		log.Fatal(err)
	}
}
