package service

import (
    "errors"
    "fmt"
    "time"

    "demo/order-service/internal/models"
    "demo/order-service/internal/repository"
)

type OrderService struct {
    repo          *repository.OrderRepository
    paymentClient *PaymentClient
}

func NewOrderService(repo *repository.OrderRepository, paymentClient *PaymentClient) *OrderService {
    return &OrderService{repo: repo, paymentClient: paymentClient}
}

func (s *OrderService) CreateOrder(req models.CreateOrderRequest) (models.Order, error) {
    if req.CustomerID == "" {
        return models.Order{}, errors.New("customer_id is required")
    }
    if req.Country == "" {
        return models.Order{}, errors.New("country is required")
    }
    if len(req.Items) == 0 {
        return models.Order{}, errors.New("at least one item is required")
    }

    total := 0.0
    for _, item := range req.Items {
        if item.SKU == "" || item.Quantity <= 0 || item.Price <= 0 {
            return models.Order{}, errors.New("invalid item")
        }
        total += float64(item.Quantity) * item.Price
    }

    order := models.Order{
        ID:         fmt.Sprintf("ORD-%d", time.Now().UnixNano()),
        CustomerID: req.CustomerID,
        Country:    req.Country,
        Items:      req.Items,
        Total:      total,
        Status:     models.StatusPending,
    }

    if err := s.paymentClient.AuthorizePayment(order.ID, order.Total); err != nil {
        return models.Order{}, err
    }

    order.Status = models.StatusPaid
    return order, s.repo.Save(order)
}

func (s *OrderService) GetOrder(id string) (models.Order, error) {
    return s.repo.FindByID(id)
}

func (s *OrderService) CancelOrder(id string) (models.Order, error) {
    order, err := s.repo.FindByID(id)
    if err != nil {
        return models.Order{}, err
    }
    if order.Status == models.StatusCancelled {
        return models.Order{}, errors.New("order already cancelled")
    }
    if order.Status == models.StatusPaid {
        return models.Order{}, errors.New("paid orders require refund flow before cancellation")
    }
    order.Status = models.StatusCancelled
    return order, s.repo.Save(order)
}
