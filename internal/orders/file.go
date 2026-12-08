package orders

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/delivery"
)

type FileStore struct {
	orders map[string]delivery.Order
}

var _ delivery.OrderStore = (*FileStore)(nil)

func OpenFile(path string) (*FileStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("orders file: %w", err)
	}
	var list []delivery.Order
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("orders file %s: %w", path, err)
	}
	orders := make(map[string]delivery.Order, len(list))
	for _, order := range list {
		if _, exists := orders[order.ID]; exists {
			return nil, fmt.Errorf("orders file %s: duplicate order ID %q", path, order.ID)
		}
		orders[order.ID] = order
	}
	return &FileStore{orders: orders}, nil
}

func (s *FileStore) FindOrder(_ context.Context, id string) (delivery.Order, bool, error) {
	order, found := s.orders[id]
	return order, found, nil
}
