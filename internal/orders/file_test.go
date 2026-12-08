package orders

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/delivery"
)

func TestFileStoreFindOrder(t *testing.T) {
	path := writeOrders(t, `[
		{"order_id":"1","order_total":3000,"weight_g":7000,"delivery_address":"X-local","items":[{"status":"STANDARD"}]},
		{"order_id":"2","order_total":8000,"weight_g":10000,"delivery_address":"X-regional","items":[{"status":"AVAILABLE"},{"status":"PICKUP_ONLY"}]}
	]`)

	store, err := OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile: неожиданная ошибка: %v", err)
	}

	order, found, err := store.FindOrder(context.Background(), "2")
	if err != nil {
		t.Fatalf("FindOrder: неожиданная ошибка: %v", err)
	}
	if !found {
		t.Fatal("FindOrder(\"2\"): заказ не найден, ожидается найденный")
	}
	assertOrder(t, order, delivery.Order{
		ID: "2", Total: 8000, WeightGrams: 10000, Address: "X-regional",
		Items: []delivery.Item{{Status: "AVAILABLE"}, {Status: "PICKUP_ONLY"}},
	})

	order, found, err = store.FindOrder(context.Background(), "404")
	if err != nil {
		t.Fatalf("FindOrder(\"404\"): неожиданная ошибка: %v", err)
	}
	if found {
		t.Fatal("FindOrder(\"404\"): заказ найден, ожидается отсутствующий")
	}
	if order.ID != "" {
		t.Errorf("FindOrder(\"404\"): ID = %q, ожидается пустой", order.ID)
	}
}

func TestFileStoreOpenErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"invalid_json", `[{"order_id":}]`},
		{"duplicate_ids", `[{"order_id":"1"},{"order_id":"1"}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := OpenFile(writeOrders(t, tt.content)); err == nil {
				t.Fatal("OpenFile: ошибка ожидается, получен nil")
			}
		})
	}

	t.Run("missing_file", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.json")
		if _, err := OpenFile(missing); err == nil {
			t.Fatal("OpenFile: ошибка ожидается, получен nil")
		}
	})
}

func writeOrders(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "orders.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("запись файла заказов: %v", err)
	}
	return path
}

func assertOrder(t *testing.T, got, want delivery.Order) {
	t.Helper()
	if got.ID != want.ID || got.Total != want.Total || got.WeightGrams != want.WeightGrams || got.Address != want.Address {
		t.Fatalf("заказ: ID=%q total=%d weight=%d address=%q, ожидается ID=%q total=%d weight=%d address=%q",
			got.ID, got.Total, got.WeightGrams, got.Address, want.ID, want.Total, want.WeightGrams, want.Address)
	}
	if len(got.Items) != len(want.Items) {
		t.Fatalf("заказ %q: товаров %d, ожидается %d", got.ID, len(got.Items), len(want.Items))
	}
	for i, item := range got.Items {
		if item.Status != want.Items[i].Status {
			t.Errorf("заказ %q: статус товара %d = %q, ожидается %q", got.ID, i, item.Status, want.Items[i].Status)
		}
	}
}
