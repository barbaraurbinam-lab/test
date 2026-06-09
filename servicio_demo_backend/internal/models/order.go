package models

type OrderStatus string

const (
    StatusPending   OrderStatus = "PENDING"
    StatusPaid      OrderStatus = "PAID"
    StatusCancelled OrderStatus = "CANCELLED"
)

type Order struct {
    ID         string      `json:"id"`
    CustomerID string      `json:"customer_id"`
    Country    string      `json:"country"`
    Items      []OrderItem `json:"items"`
    Total      float64     `json:"total"`
    Status     OrderStatus `json:"status"`
}

type OrderItem struct {
    SKU      string  `json:"sku"`
    Quantity int     `json:"quantity"`
    Price    float64 `json:"price"`
}

type CreateOrderRequest struct {
    CustomerID string      `json:"customer_id"`
    Country    string      `json:"country"`
    Items      []OrderItem `json:"items"`
}
