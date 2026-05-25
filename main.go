package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Exchange struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

type Trade struct {
	TradeID    string    `json:"trade_id"`
	UserID     string    `json:"user_id"`
	ExchangeID string    `json:"exchange_id"`
	Ticker     string    `json:"ticker"`
	Quantity   int       `json:"quantity"`
	BuyPrice   float64   `json:"buy_price"`
	SellPrice  *float64  `json:"sell_price"` // pointer handles NULL values gracefully, in case trader still holds the security
	TradedAt   time.Time `json:"traded_at"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env")
	}

	// env vars for the connection string
	dbUser := os.Getenv("PG_USER")
	dbPassword := os.Getenv("PG_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("PG_DB")

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	// sql queries: ----------------------------------
	// perform the first inner join and returns each joined row as object from inner_join.go
	RunInnerJoin(conn, ctx)

	// aggregates the profit/loss from all trades per user per exchange from financial_aggregation.go
	RunFinancialAggregation(conn, ctx)

	// nests all trades per user, under user_name/email from nested_hierarchy.go
	RunNestedJSONGrouping(conn, ctx)
	//----------------------------------

	// close connection to db when main function finishes
	defer conn.Close(ctx)
}
