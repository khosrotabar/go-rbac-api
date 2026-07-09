package service

import (
	"errors"
	"sync"
	"time"

	"github.com/khosrotabar/go-rbac-api/examples/billing-service/internal/model"
)

var ErrInvoiceNotFound = errors.New("invoice not found")

type InvoiceService struct {
	mu       sync.RWMutex
	invoices map[string]model.Invoice
}

func NewInvoiceService() *InvoiceService {
	now := time.Now().UTC()
	return &InvoiceService{
		invoices: map[string]model.Invoice{
			"inv_001": {
				ID:        "inv_001",
				Customer:  "Acme Corp",
				Amount:    1250.75,
				Status:    "pending",
				CreatedAt: now.Add(-48 * time.Hour),
			},
			"inv_002": {
				ID:        "inv_002",
				Customer:  "Globex",
				Amount:    875.50,
				Status:    "pending",
				CreatedAt: now.Add(-24 * time.Hour),
			},
		},
	}
}

func (s *InvoiceService) List() []model.Invoice {
	s.mu.RLock()
	defer s.mu.RUnlock()

	invoices := make([]model.Invoice, 0, len(s.invoices))
	for _, invoice := range s.invoices {
		invoices = append(invoices, invoice)
	}

	return invoices
}

func (s *InvoiceService) Create(req CreateInvoiceRequest) model.Invoice {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := "inv_" + time.Now().UTC().Format("20060102150405")
	invoice := model.Invoice{
		ID:        id,
		Customer:  req.Customer,
		Amount:    req.Amount,
		Status:    "pending",
		CreatedAt: time.Now().UTC(),
	}
	s.invoices[id] = invoice

	return invoice
}

func (s *InvoiceService) Approve(id string) (model.Invoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	invoice, ok := s.invoices[id]
	if !ok {
		return model.Invoice{}, ErrInvoiceNotFound
	}
	invoice.Status = "approved"
	s.invoices[id] = invoice

	return invoice, nil
}

func (s *InvoiceService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.invoices[id]; !ok {
		return ErrInvoiceNotFound
	}
	delete(s.invoices, id)

	return nil
}

type CreateInvoiceRequest struct {
	Customer string  `json:"customer"`
	Amount   float64 `json:"amount"`
}
