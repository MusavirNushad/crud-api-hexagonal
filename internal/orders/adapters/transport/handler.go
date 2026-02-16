package transport

import (
	"net/http"

	"github.com/MusavirNushad/crud_api_hex/internal/orders/application"
	"github.com/MusavirNushad/crud_api_hex/pkg/serializer"
	"github.com/gorilla/mux"
)

type OrderHandler struct {
	svc application.OrderService
}

func NewOrderHandler(svc application.OrderService) OrderHandler {
	return OrderHandler{
		svc: svc,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateOrderRequest
	
	err := serializer.Read(r, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Validate request
	if err := req.ValidateOrder(); err != nil {
		http.Error(w, "Validation error: "+err.Error(), http.StatusBadRequest)
		return
	}
	
	order, err := req.MapToDomain()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	err = h.svc.CreateOrder(ctx, order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	err = serializer.Write(w, http.StatusCreated, map[string]string{
		"message": "Order created successfully",
		"id":      string(order.ID()),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	orderID := vars["id"]
	
	if orderID == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	
	order, err := h.svc.GetOrder(ctx, orderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	response := &OrderResponseDTO{}
	response.MapFromDomain(order)
	
	err = serializer.Write(w, http.StatusOK, response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *OrderHandler) PayOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	orderID := vars["id"]
	
	if orderID == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	
	err := h.svc.PayOrder(ctx, orderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	err = serializer.Write(w, http.StatusOK, map[string]string{
		"message": "Order paid successfully",
		"id":      orderID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *OrderHandler) ShipOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	orderID := vars["id"]
	
	if orderID == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	
	err := h.svc.ShipOrder(ctx, orderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	err = serializer.Write(w, http.StatusOK, map[string]string{
		"message": "Order shipped successfully",
		"id":      orderID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}



func (h *OrderHandler) ChangeAddress(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	orderID := vars["id"]
	
	if orderID == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	
	var req ChangeAddressRequest
	err := serializer.Read(r, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Validate request
	if err := req.ValidateAddress(); err != nil {
		http.Error(w, "Validation error: "+err.Error(), http.StatusBadRequest)
		return
	}
	
	address, err := req.MapToDomain()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	err = h.svc.ChangeAddress(ctx, orderID, address)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	err = serializer.Write(w, http.StatusOK, map[string]string{
		"message": "Address changed successfully",
		"id":      orderID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}


