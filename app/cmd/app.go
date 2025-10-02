package main

import (
	"context"
	"fmt"
	"log"
	"medods/internal/config"
	"medods/internal/repository"
	"medods/internal/routers"
	"medods/internal/usecase"
	"medods/pkg/postgres"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "medods/docs"
)

func main() {
	cfg := config.MastLoad()
	router := mux.NewRouter()

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	configLogger()

	pgDsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		cfg.Postgres.DB_USER,
		cfg.Postgres.DB_PASS,
		cfg.Postgres.DB_HOST,
		cfg.Postgres.DB_PORT,
		cfg.Postgres.DB_NAME,
	)
	pgClient, err := postgres.NewClient(context.Background(), 5, 3*time.Second, pgDsn, false)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	repositoryDoc := repository.NewDoctor(pgClient)
	usecaseDoc := usecase.NewDoctor(repositoryDoc)
	routerDoc := routers.NewDoctor(router, &usecaseDoc)
	routerDoc.Register()

	repositoryPat := repository.NewPatient(pgClient)
	usecasePat := usecase.NewPatient(repositoryPat)
	routerPat := routers.NewPatient(router, &usecasePat)
	routerPat.Register()


	logHandler := handlers.LoggingHandler(os.Stdout, router)

	log.Println("Start server....")
	http.ListenAndServe(cfg.HttpServer.Host + cfg.HttpServer.Port, logHandler)
}

func configLogger() {
	// // открыть файл (если нет — создать)
	// file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	// if err != nil {
	// 	logrus.Fatal("cannot open log file: ", err)
	// }

	// // настроить logrus
	// logrus.SetOutput(file) // 👈 пишем в файл
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)
}