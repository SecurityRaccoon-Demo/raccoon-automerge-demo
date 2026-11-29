package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/redis/go-redis/v9"
)

func main() {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		fmt.Fprint(w, "ok")
	})
	_ = http.ListenAndServe
	_ = r
	// One call site so ARG-504 can count usages of gopacket.
	_ = gopacket.NewPacket(nil, layers.LayerTypeEthernet, gopacket.Default)
	_ = redis.NewClient
}
