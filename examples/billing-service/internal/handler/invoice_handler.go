package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/khosrotabar/go-rbac-api/examples/billing-service/internal/middleware"
	"github.com/khosrotabar/go-rbac-api/examples/billing-service/internal/service"
	"github.com/khosrotabar/go-rbac-api/pkg/rbacclient"
)

const invoiceBasePath = "/api/v1/invoices"

type InvoiceHandler struct {
	invoiceService *service.InvoiceService
	rbacClient     rbacclient.Client
}

func NewInvoiceHandler(invoiceService *service.InvoiceService, rbacClient rbacclient.Client) *InvoiceHandler {
	return &InvoiceHandler{
		invoiceService: invoiceService,
		rbacClient:     rbacClient,
	}
}

func (h *InvoiceHandler) Register(mux *http.ServeMux) {
	mux.Handle(invoiceBasePath, http.HandlerFunc(h.listOrCreate))
	mux.Handle(invoiceBasePath+"/", http.HandlerFunc(h.invoiceAction))
}

func (h *InvoiceHandler) listOrCreate(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		middleware.RequirePermission(h.rbacClient, "read", http.HandlerFunc(h.list)).ServeHTTP(w, r)
	case http.MethodPost:
		middleware.RequirePermission(h.rbacClient, "create", http.HandlerFunc(h.create)).ServeHTTP(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"success": false,
			"error": map[string]any{
				"code":    "METHOD_NOT_ALLOWED",
				"message": "method not allowed",
			},
		})
	}
}

func (h *InvoiceHandler) invoiceAction(w http.ResponseWriter, r *http.Request) {
	id, action, ok := parseInvoiceAction(r.URL.Path)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"error": map[string]any{
				"code":    "NOT_FOUND",
				"message": "invoice route not found",
			},
		})
		return
	}

	switch {
	case action == "approve" && r.Method == http.MethodPost:
		middleware.RequirePermission(h.rbacClient, "approve", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.approve(w, r, id)
		})).ServeHTTP(w, r)
	case action == "" && r.Method == http.MethodDelete:
		middleware.RequirePermission(h.rbacClient, "delete", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.delete(w, r, id)
		})).ServeHTTP(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"success": false,
			"error": map[string]any{
				"code":    "METHOD_NOT_ALLOWED",
				"message": "method not allowed",
			},
		})
	}
}

func (h *InvoiceHandler) list(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    h.invoiceService.List(),
	})
}

func (h *InvoiceHandler) create(w http.ResponseWriter, r *http.Request) {
	var req service.CreateInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error": map[string]any{
				"code":    "INVALID_JSON",
				"message": "invalid request body",
			},
		})
		return
	}
	if strings.TrimSpace(req.Customer) == "" || req.Amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error": map[string]any{
				"code":    "VALIDATION_ERROR",
				"message": "customer and positive amount are required",
			},
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    h.invoiceService.Create(req),
	})
}

func (h *InvoiceHandler) approve(w http.ResponseWriter, _ *http.Request, id string) {
	invoice, err := h.invoiceService.Approve(id)
	if err != nil {
		writeInvoiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    invoice,
	})
}

func (h *InvoiceHandler) delete(w http.ResponseWriter, _ *http.Request, id string) {
	if err := h.invoiceService.Delete(id); err != nil {
		writeInvoiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]any{
			"id":      id,
			"deleted": true,
		},
	})
}

func parseInvoiceAction(path string) (string, string, bool) {
	rest := strings.TrimPrefix(path, invoiceBasePath+"/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 1 && parts[0] != "" {
		return parts[0], "", true
	}
	if len(parts) == 2 && parts[0] != "" && parts[1] == "approve" {
		return parts[0], parts[1], true
	}

	return "", "", false
}

func writeInvoiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrInvoiceNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"error": map[string]any{
				"code":    "INVOICE_NOT_FOUND",
				"message": "invoice not found",
			},
		})
		return
	}

	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"success": false,
		"error": map[string]any{
			"code":    "INTERNAL_ERROR",
			"message": "internal server error",
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
