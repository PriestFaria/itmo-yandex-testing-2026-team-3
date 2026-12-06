package delivery

import (
	"encoding/json"
	"errors"
	"net/http"
)

type quoteResponse struct {
	OrderID      string      `json:"order_id"`
	Zone         Zone        `json:"zone"`
	WeightGrams  int64       `json:"weight_g"`
	DeliveryCost *int64      `json:"delivery_cost,omitempty"`
	ReasonCode   RefusalCode `json:"reason_code,omitempty"`
	Reason       string      `json:"reason,omitempty"`
}

func NewHandler(service *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{orderID}/delivery-quote", func(w http.ResponseWriter, r *http.Request) {
		quote, err := service.QuoteDelivery(r.Context(), r.PathValue("orderID"))
		if err != nil {
			switch {
			case errors.Is(err, ErrGeoUnavailable):
				http.Error(w, ErrGeoUnavailable.Error(), http.StatusBadGateway)
			case errors.Is(err, ErrOrderNotFound):
				http.Error(w, ErrOrderNotFound.Error(), http.StatusNotFound)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
			return
		}

		response := quoteResponse{OrderID: quote.OrderID}
		if quote.Refusal != nil {
			response.Zone = quote.Refusal.Zone
			response.WeightGrams = quote.Refusal.WeightGrams
			response.ReasonCode = quote.Refusal.Code
			response.Reason = quote.Refusal.Reason
		} else {
			response.Zone = quote.Offer.Zone
			response.WeightGrams = quote.Offer.WeightGrams
			response.DeliveryCost = &quote.Offer.DeliveryCost
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	})
	return mux
}
