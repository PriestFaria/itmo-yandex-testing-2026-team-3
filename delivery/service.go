package delivery

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/tariff"
)

const PickupOnly = "PICKUP_ONLY"

type Zone = tariff.Zone
type RefusalCode = tariff.RefusalCode

const (
	Local                = tariff.Local
	Regional             = tariff.Regional
	Remote               = tariff.Remote
	RefusalInvalidWeight = tariff.InvalidWeight
	RefusalOverweight    = tariff.Overweight
	RefusalPickupOnly    = tariff.PickupOnly
)

type Item struct {
	Status string `json:"status"`
}

type Order struct {
	ID          string `json:"order_id"`
	Total       int64  `json:"order_total"`
	WeightGrams int64  `json:"weight_g"`
	Address     string `json:"delivery_address"`
	Items       []Item `json:"items"`
}

type OrderStore interface {
	FindOrder(ctx context.Context, id string) (Order, bool, error)
}

type GeoService interface {
	LookupZone(ctx context.Context, address string) (Zone, error)
}

var (
	ErrNotImplemented = errors.New("delivery: not implemented")
	ErrOrderNotFound  = errors.New("order not found")
	ErrGeoUnavailable = errors.New("zone classification unavailable")
)

type Offer struct {
	Zone         Zone
	WeightGrams  int64
	DeliveryCost int64
}

type Refusal struct {
	Zone        Zone        `json:"zone"`
	WeightGrams int64       `json:"weight_g"`
	Code        RefusalCode `json:"reason_code"`
	Reason      string      `json:"reason"`
}

type Quote struct {
	OrderID string
	Offer   *Offer
	Refusal *Refusal
}

type Service struct {
	orders OrderStore
	geo    GeoService
}

func NewService(orders OrderStore, geo GeoService) *Service {
	return &Service{orders: orders, geo: geo}
}

func (s *Service) QuoteDelivery(ctx context.Context, id string) (Quote, error) {
	order, found, err := s.orders.FindOrder(ctx, id)
	if err != nil {
		return Quote{}, fmt.Errorf("find order %q: %w", id, err)
	}
	if !found {
		return Quote{}, ErrOrderNotFound
	}

	zone, err := s.geo.LookupZone(ctx, order.Address)
	if err != nil {
		return Quote{}, fmt.Errorf("%w: %w", ErrGeoUnavailable, err)
	}
	if !zone.Valid() {
		return Quote{}, fmt.Errorf("%w: invalid zone %q", ErrGeoUnavailable, zone)
	}

	pickupOnly := slices.ContainsFunc(order.Items, func(item Item) bool {
		return item.Status == PickupOnly
	})
	quote := Quote{OrderID: order.ID}
	if code := tariff.Eligibility(order.WeightGrams, pickupOnly); code != "" {
		quote.Refusal = &Refusal{
			Zone: zone, WeightGrams: order.WeightGrams,
			Code: code, Reason: refusalReason(code),
		}
		return quote, nil
	}

	cost, err := tariff.Price(zone, order.Total, order.WeightGrams)
	if err != nil {
		return Quote{}, fmt.Errorf("price delivery for order %q: %w", id, err)
	}
	quote.Offer = &Offer{Zone: zone, WeightGrams: order.WeightGrams, DeliveryCost: cost}
	return quote, nil
}

func refusalReason(code RefusalCode) string {
	switch code {
	case RefusalInvalidWeight:
		return "вес должен быть положительным"
	case RefusalOverweight:
		return "превышение веса"
	case RefusalPickupOnly:
		return "есть товар PICKUP_ONLY"
	default:
		return "доставка недоступна"
	}
}
