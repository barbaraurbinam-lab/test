package repository

import (
    "errors"
    "sync"

    "demo/order-service/internal/models"
)

type OrderRepository struct {
    mu     sync.RWMutex
    orders map[string]models.Order
}

func NewOrderRepository() *OrderRepository {
    return &OrderRepository{orders: map[string]models.Order{}}
}

func (r *OrderRepository) Save(order models.Order) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.orders[order.ID] = order
    return nil
}

func (r *OrderRepository) FindByID(id string) (models.Order, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    order, ok := r.orders[id]
    if !ok {
        return models.Order{}, errors.New("order not found")
    }
    return order, nil
}
