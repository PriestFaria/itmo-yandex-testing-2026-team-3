package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/delivery"
	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/geo"
	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/orders"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8080", "адрес HTTP-входа")
	ordersPath := flag.String("orders", "fixtures/orders.json", "файл заказов")
	geoFixture := flag.String("geo-fixture", "fixtures/geo.json", "файл детерминированного Geo")
	geoURL := flag.String("geo-url", "", "HTTP-endpoint Geo; непустое значение включает HTTP вместо заглушки")
	flag.Parse()

	store, err := orders.OpenFile(*ordersPath)
	if err != nil {
		log.Fatalf("delivery: %v", err)
	}

	var geoService delivery.GeoService
	if *geoURL != "" {
		httpGeo, err := geo.NewHTTP(*geoURL, nil)
		if err != nil {
			log.Fatalf("delivery: %v", err)
		}
		geoService = httpGeo
	} else {
		staticGeo, err := geo.OpenStatic(*geoFixture)
		if err != nil {
			log.Fatalf("delivery: %v", err)
		}
		geoService = staticGeo
	}

	handler := delivery.NewHandler(delivery.NewService(store, geoService))
	log.Printf("delivery: слушаю %s", *listen)
	if err := http.ListenAndServe(*listen, handler); err != nil {
		log.Fatalf("delivery: %v", err)
	}
}
