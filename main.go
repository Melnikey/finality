package main

import (
    "log"
    "main.go/pkg/server"   
    "main.go/pkg/db" 
)

func main() {
    store, err := storage.New("scheduler.db")
    if err != nil {
        log.Fatalf("Ошибка подключения к базе данных: %v", err)
    }
    defer store.Close()
    srv := server.New(store, "7540") 
    srv.SetupRoutes()
    log.Println("Запускаем сервер на порту 7540...")
    if err := srv.Start(); err != nil {
        log.Fatal("Server failed:", err)
    }
}