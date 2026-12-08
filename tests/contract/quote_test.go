package contract

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/delivery"
)

type orderStore struct{ order delivery.Order }

func (s orderStore) FindOrder(_ context.Context, id string) (delivery.Order, bool, error) {
	return s.order, id == s.order.ID, nil
}

type localGeo struct{}

func (localGeo) LookupZone(context.Context, string) (delivery.Zone, error) {
	return delivery.Local, nil
}

func quoteBody(t *testing.T, order delivery.Order) map[string]any {
	t.Helper()
	handler := delivery.NewHandler(delivery.NewService(orderStore{order}, localGeo{}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/orders/"+order.ID+"/delivery-quote", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}
	var body map[string]any
	decoder := json.NewDecoder(response.Body)
	decoder.UseNumber()
	if err := decoder.Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestC3OfferSchema(t *testing.T) {
	body := quoteBody(t, delivery.Order{ID: "1", Total: 3000, WeightGrams: 7000, Address: "X", Items: []delivery.Item{{Status: "STANDARD"}}})
	want := map[string]any{"order_id": "1", "zone": "LOCAL", "weight_g": json.Number("7000"), "delivery_cost": json.Number("400")}
	if !reflect.DeepEqual(body, want) {
		t.Fatalf("body = %#v, want %#v", body, want)
	}
}

func TestC4RefusalSchema(t *testing.T) {
	cases := []struct {
		name, id     string
		grams        int64
		status, code string
	}{
		{"overweight", "3", 35000, "STANDARD", "OVERWEIGHT"},
		{"pickup_only", "4", 4000, "PICKUP_ONLY", "PICKUP_ONLY"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := quoteBody(t, delivery.Order{ID: tc.id, Total: 4000, WeightGrams: tc.grams, Address: "X", Items: []delivery.Item{{Status: tc.status}}})
			if _, ok := body["delivery_cost"]; ok {
				t.Fatalf("refusal has delivery_cost: %#v", body)
			}
			reason, ok := body["reason"].(string)
			if !ok || reason == "" {
				t.Fatalf("reason = %#v", body["reason"])
			}
			weight, _ := json.Marshal(tc.grams)
			want := map[string]any{"order_id": tc.id, "zone": "LOCAL", "weight_g": json.Number(weight), "reason_code": tc.code, "reason": reason}
			if !reflect.DeepEqual(body, want) {
				t.Fatalf("body = %#v, want %#v", body, want)
			}
		})
	}
}
