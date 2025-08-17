package main

import (
	"bank-api/internal/config"
	"bank-api/internal/handlers"
	"bank-api/internal/repositories"
	"bank-api/internal/services"
	"bank-api/internal/utils"
	"bank-api/scheduler"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("config load error: %v", err)
	}
	utils.InitLogger(cfg.LogLevel)

	db, err := config.NewPostgresDB(cfg)
	if err != nil {
		logrus.Fatalf("db connection error: %v", err)
	}
	defer db.Close()

	// Репозитории
	userRepo := repositories.NewUserRepository(db)
	accountRepo := repositories.NewAccountRepository(db)
	cardRepo := repositories.NewCardRepository(db) // теперь доступен
	txRepo := repositories.NewTransactionRepository(db)
	creditRepo := repositories.NewCreditRepository(db)
	scheduleRepo := repositories.NewPaymentScheduleRepository(db)

	// Сервисы
	authSvc := services.NewAuthService(userRepo, cfg.JWTSecret, 24*time.Hour)
	accountSvc := services.NewAccountService(accountRepo)
	txSvc := services.NewTransactionService(accountRepo, txRepo, db)
	cardSvc := services.NewCardService(cardRepo, []byte(cfg.HMACSecret),
		cfg.PgpPubKeyPath, cfg.PgpPrivKeyPath, cfg.PgpPassphrase)
	creditSvc := services.NewCreditService(creditRepo, scheduleRepo)
	analyticsSvc := services.NewAnalyticsService(txRepo, creditRepo)
	//emailSvc := services.NewEmailService(cfg)
	//cbrSvc := services.NewCBRService(5.0) // маржа +5%

	// Хендлеры
	authH := handlers.NewAuthHandler(authSvc)
	accountH := handlers.NewAccountHandler(accountSvc)
	txH := handlers.NewTransactionHandler(txSvc)
	cardH := handlers.NewCardHandler(cardSvc)
	creditH := handlers.NewCreditHandler(creditSvc)
	analyticsH := handlers.NewAnalyticsHandler(analyticsSvc)

	r := mux.NewRouter()
	// Public
	r.HandleFunc("/register", authH.Register).Methods("POST")
	r.HandleFunc("/login", authH.Login).Methods("POST")

	// Protected
	authRouter := r.PathPrefix("/").Subrouter()
	authRouter.Use(utils.JWTMiddleware(cfg.JWTSecret))

	authRouter.HandleFunc("/accounts", accountH.CreateAccount).Methods("POST")
	authRouter.HandleFunc("/accounts", accountH.ListAccounts).Methods("GET")
	authRouter.HandleFunc("/accounts/{id}/deposit", accountH.Deposit).Methods("POST")
	authRouter.HandleFunc("/accounts/{id}/withdraw", accountH.Withdraw).Methods("POST")

	authRouter.HandleFunc("/transfer", txH.Transfer).Methods("POST")

	authRouter.HandleFunc("/cards", cardH.GenerateCard).Methods("POST")
	authRouter.HandleFunc("/cards", cardH.ListCards).Methods("GET")

	authRouter.HandleFunc("/credits", creditH.CreateCredit).Methods("POST")
	authRouter.HandleFunc("/credits/{creditId}/schedule", creditH.GetPaymentSchedule).Methods("GET")

	authRouter.HandleFunc("/analytics", analyticsH.GetAnalytics).Methods("GET")
	authRouter.HandleFunc("/accounts/predict", analyticsH.PredictBalance).Methods("GET")

	schedCtx, schedCancel := context.WithCancel(context.Background())
	defer schedCancel()

	scheduler.StartCreditOverdueProcessor(schedCtx, creditSvc)

	srv := &http.Server{
		Handler:      r,
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	logrus.Infof("Server starting on port %s", cfg.ServerPort)
	logrus.Fatal(srv.ListenAndServe())
}
