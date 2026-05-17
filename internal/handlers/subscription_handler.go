package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"subscription-service/internal/models"
	"subscription-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SubscriptionHandler struct {
	svc *service.SubscriptionService
	log *slog.Logger
}

func NewSubscriptionHandler(svc *service.SubscriptionService, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc, log: log}
}

type CreateRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

// CreateSubscription godoc
// @Summary      Create subscription
// @Description  Create a new subscription for a user
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        request body CreateRequest true "Subscription info"
// @Success      201  {object}  models.Subscription
// @Failure      400  {object}  map[string]string
// @Router       /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Error("decode", "err", err)
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		http.Error(w, "invalid user_id UUID", http.StatusBadRequest)
		return
	}
	start, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "invalid start_date, use MM-YYYY", http.StatusBadRequest)
		return
	}
	var end *time.Time
	if req.EndDate != nil && *req.EndDate != "" {
		t, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			http.Error(w, "invalid end_date, use MM-YYYY", http.StatusBadRequest)
			return
		}
		end = &t
	}
	sub := &models.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   start,
		EndDate:     end,
	}
	if err := h.svc.Create(sub); err != nil {
		h.log.Error("create", "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// GetSubscription godoc
// @Summary      Get subscription by ID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "Subscription ID (UUID)"
// @Success      200  {object}  models.Subscription
// @Failure      404  {object}  map[string]string
// @Router       /subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	sub, err := h.svc.Get(id)
	if err != nil {
		h.log.Error("get", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if sub == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(sub)
}

// UpdateSubscription godoc
// @Summary      Update subscription
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id      path      string        true  "Subscription ID"
// @Param        request body      CreateRequest true  "Updated subscription data"
// @Success      200     {object}  models.Subscription
// @Failure      400     {object}  map[string]string
// @Failure      404     {object}  map[string]string
// @Router       /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	userID, _ := uuid.Parse(req.UserID)
	start, _ := time.Parse("01-2006", req.StartDate)
	var end *time.Time
	if req.EndDate != nil && *req.EndDate != "" {
		t, _ := time.Parse("01-2006", *req.EndDate)
		end = &t
	}
	sub := &models.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   start,
		EndDate:     end,
	}
	if err := h.svc.Update(sub); err != nil {
		h.log.Error("update", "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(sub)
}

// DeleteSubscription godoc
// @Summary      Delete subscription
// @Tags         subscriptions
// @Param        id   path      string  true  "Subscription ID"
// @Success      204  {object}  nil
// @Failure      400  {object}  map[string]string
// @Router       /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.svc.Delete(id); err != nil {
		h.log.Error("delete", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListSubscriptions godoc
// @Summary      List all subscriptions
// @Tags         subscriptions
// @Produce      json
// @Param        limit  query   int  false  "Limit per page"  default(100)
// @Param        offset query   int  false  "Offset" default(0)
// @Success      200    {array}  models.Subscription
// @Failure      500    {object}  map[string]string
// @Router       /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	subs, err := h.svc.List(limit, offset)
	if err != nil {
		h.log.Error("list", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(subs)
}

// AggregatePrice godoc
// @Summary      Aggregate total price for a period
// @Tags         subscriptions
// @Produce      json
// @Param        start   query   string  true  "Start month (MM-YYYY)"
// @Param        end     query   string  true  "End month (MM-YYYY)"
// @Param        user_id query   string  false "User ID (UUID)"
// @Param        service query   string  false "Service name"
// @Success      200     {object}  map[string]int
// @Failure      400     {object}  map[string]string
// @Router       /subscriptions/aggregate [get]
func (h *SubscriptionHandler) Aggregate(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	userIDStr := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service")

	var userID *uuid.UUID
	if userIDStr != "" {
		uid, err := uuid.Parse(userIDStr)
		if err != nil {
			http.Error(w, "invalid user_id", http.StatusBadRequest)
			return
		}
		userID = &uid
	}
	var svcNamePtr *string
	if serviceName != "" {
		svcNamePtr = &serviceName
	}
	total, err := h.svc.AggregateByPeriod(start, end, userID, svcNamePtr)
	if err != nil {
		h.log.Error("aggregate", "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]int{"total": total})
}
