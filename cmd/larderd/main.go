// larderd serves the Larder contract over HTTP, from memory: what it holds
// is gone when it stops.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	larder "github.com/jimmidyson/larder-api"

	"github.com/jimmidyson/larder-service/internal/httpapi"
	"github.com/jimmidyson/larder-service/internal/store"
)

func main() {
	addr := os.Getenv("LARDER_ADDR")
	if addr == "" {
		addr = ":8088"
	}
	flag.StringVar(&addr, "addr", addr, "where to listen (default: LARDER_ADDR, else :8088)")
	empty := flag.Bool("empty", false, "start with an empty larder instead of the sample items")
	flag.Parse()

	s := store.New()
	if !*empty {
		day := func(in int) string { return time.Now().AddDate(0, 0, in).Format(larder.DateLayout) }
		for _, n := range []larder.NewItem{
			{Name: "Eggs", Quantity: 6, Unit: larder.UnitPiece, Expires: day(9)},
			{Name: "Oat milk", Quantity: 750, Unit: larder.UnitMillilitre, Expires: day(0)},
			{Name: "Rice", Quantity: 2000, Unit: larder.UnitGram},
			{Name: "Yoghurt", Quantity: 2, Unit: larder.UnitPiece, Expires: day(-1)},
		} {
			s.Add(n)
		}
	}
	srv := &http.Server{Addr: addr, Handler: httpapi.New(s), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("larderd listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
