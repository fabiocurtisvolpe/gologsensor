package main

import (
	"log"
	"log-sensor/internal/adapter/http"
	"log-sensor/internal/adapter/repository"
	"log-sensor/internal/config"
	"log-sensor/internal/usecase"
	"runtime"

	"github.com/gin-gonic/gin"
)

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	db, err := config.NewPostgresDB()
	if err != nil {
		log.Fatalf("erro ao conectar no banco: %v", err)
	}

	repo := repository.NewLogSensorPgRepository(db)
	uc := usecase.NewCreateLogSensorUseCase(repo)

	router := gin.Default()
	http.NewLogSensorHandler(router, uc)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
