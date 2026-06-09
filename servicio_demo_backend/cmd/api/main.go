package main

import (
    "log"
    "net/http"
    "os"

    "demo/order-service/internal/handlers"
    "demo/order-service/internal/repository"
    "demo/order-service/internal/service"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    repo := repository.NewOrderRepository()
    paymentClient := service.NewPaymentClient(os.Getenv("PAYMENT_API_URL"))
    orderService := service.NewOrderService(repo, paymentClient)
    orderHandler := handlers.NewOrderHandler(orderService)

    mux := http.NewServeMux()
    mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
    mux.HandleFunc("GET /orders/", orderHandler.GetOrder)
    mux.HandleFunc("POST /orders/cancel/", orderHandler.CancelOrder)
    mux.HandleFunc("GET /health", orderHandler.Health)

    log.Printf("Order service running on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, mux))
}
