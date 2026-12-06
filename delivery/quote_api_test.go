package delivery_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/delivery"
)

type orderStoreFunc func(context.Context, string) (delivery.Order, bool, error)

func (f orderStoreFunc) FindOrder(ctx context.Context, id string) (delivery.Order, bool, error) {
	return f(ctx, id)
}

type geoServiceFunc func(context.Context, string) (delivery.Zone, error)

func (f geoServiceFunc) LookupZone(ctx context.Context, address string) (delivery.Zone, error) {
	return f(ctx, address)
}

func TestDeliveryQuoteAPI(t *testing.T) {
	tests := []struct {
		name     string
		order    delivery.Order
		zone     delivery.Zone
		wantJSON string
	}{
		{
			name:     "A1_regular_delivery",
			order:    delivery.Order{ID: "1", Total: 3000, WeightGrams: 7000, Address: "X"},
			zone:     delivery.Local,
			wantJSON: `{"order_id":"1","zone":"LOCAL","weight_g":7000,"delivery_cost":400}`,
		},
		{
			name:     "A2_free_delivery",
			order:    delivery.Order{ID: "2", Total: 8000, WeightGrams: 10000, Address: "Y"},
			zone:     delivery.Regional,
			wantJSON: `{"order_id":"2","zone":"REGIONAL","weight_g":10000,"delivery_cost":0}`,
		},
		{
			name:     "A3_overweight",
			order:    delivery.Order{ID: "3", Total: 4000, WeightGrams: 35000, Address: "Z"},
			zone:     delivery.Regional,
			wantJSON: `{"order_id":"3","zone":"REGIONAL","weight_g":35000,"reason_code":"OVERWEIGHT","reason":"превышение веса"}`,
		},
		{
			name: "A4_pickup_only",
			order: delivery.Order{
				ID: "4", Total: 6000, WeightGrams: 4000, Address: "W",
				Items: []delivery.Item{{Status: "AVAILABLE"}, {Status: "PICKUP_ONLY"}},
			},
			zone:     delivery.Regional,
			wantJSON: `{"order_id":"4","zone":"REGIONAL","weight_g":4000,"reason_code":"PICKUP_ONLY","reason":"есть товар PICKUP_ONLY"}`,
		},
		{
			name:     "invalid_weight",
			order:    delivery.Order{ID: "5", Total: 8000, WeightGrams: 0, Address: "V"},
			zone:     delivery.Regional,
			wantJSON: `{"order_id":"5","zone":"REGIONAL","weight_g":0,"reason_code":"INVALID_WEIGHT","reason":"вес должен быть положительным"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := orderStoreFunc(func(_ context.Context, id string) (delivery.Order, bool, error) {
				if id != tt.order.ID {
					t.Fatalf("FindOrder получил ID %q, ожидается %q", id, tt.order.ID)
				}
				return tt.order, true, nil
			})
			geo := geoServiceFunc(func(_ context.Context, address string) (delivery.Zone, error) {
				if address != tt.order.Address {
					t.Fatalf("LookupZone получил адрес %q, ожидается %q", address, tt.order.Address)
				}
				return tt.zone, nil
			})

			response := requestQuote(store, geo, tt.order.ID)
			if response.Code != http.StatusOK {
				t.Fatalf("HTTP %d, ожидается 200, ответ: %s", response.Code, response.Body)
			}
			contentType, _, err := mime.ParseMediaType(response.Header().Get("Content-Type"))
			if err != nil || contentType != "application/json" {
				t.Fatalf("ожидается Content-Type application/json, получено %q", response.Header().Get("Content-Type"))
			}

			got := decodeFields(t, response.Body.Bytes())
			want := decodeFields(t, []byte(tt.wantJSON))
			if !maps.Equal(got, want) {
				t.Errorf("ответ: %q, ожидается: %s", response.Body.String(), tt.wantJSON)
			}
		})
	}
}

func TestDeliveryQuoteAPIErrors(t *testing.T) {
	unavailable := errors.New("dependency unavailable")
	tests := []struct {
		name       string
		found      bool
		storeErr   error
		zone       delivery.Zone
		geoErr     error
		wantStatus int
	}{
		{name: "unknown_order", wantStatus: http.StatusNotFound},
		{name: "store_error", storeErr: unavailable, wantStatus: http.StatusInternalServerError},
		{name: "geo_error", found: true, geoErr: unavailable, wantStatus: http.StatusBadGateway},
		{name: "invalid_zone", found: true, zone: "UNKNOWN", wantStatus: http.StatusBadGateway},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := orderStoreFunc(func(_ context.Context, id string) (delivery.Order, bool, error) {
				return delivery.Order{ID: id, Total: 3000, WeightGrams: 7000, Address: "X"}, tt.found, tt.storeErr
			})
			geo := geoServiceFunc(func(_ context.Context, _ string) (delivery.Zone, error) {
				if !tt.found || tt.storeErr != nil {
					t.Fatal("Geo вызван после неудачного поиска заказа")
				}
				return tt.zone, tt.geoErr
			})

			response := requestQuote(store, geo, "1")
			if response.Code != tt.wantStatus {
				t.Errorf("HTTP %d, ожидается %d, ответ: %s", response.Code, tt.wantStatus, response.Body)
			}
		})
	}
}

func requestQuote(store delivery.OrderStore, geo delivery.GeoService, id string) *httptest.ResponseRecorder {
	handler := delivery.NewHandler(delivery.NewService(store, geo))
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/orders/"+id+"/delivery-quote", nil)
	handler.ServeHTTP(response, request)
	return response
}

func decodeFields(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("невалидный ответ %q: %v", data, err)
	}
	return fields
}
