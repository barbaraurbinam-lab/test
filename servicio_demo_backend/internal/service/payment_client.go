package service

import "errors"

type PaymentClient struct {
    baseURL string
}

func NewPaymentClient(baseURL string) *PaymentClient {
    return &PaymentClient{baseURL: baseURL}
}

func (c *PaymentClient) AuthorizePayment(orderID string, amount float64) error {
    if c.baseURL == "" {
        return errors.New("payment api url is not configured")
    }
    if amount <= 0 {
        return errors.New("amount must be greater than zero")
    }
    // Demo: aquí se llamaría al API externo de pagos.
    return nil
}
