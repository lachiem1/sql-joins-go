package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

// this struct contains the result of an inner join query across the 3 tables
type UserTradeReport struct {
	UserName         string   `json:"user_name"`
	UserEmail        string   `json:"user_email"`
	Ticker           string   `json:"ticker"`
	Quantity         int      `json:"quantity"`
	BuyPrice         float64  `json:"buy_price"`
	SellPrice        *float64 `json:"sell_price"` // pointer for trades that are still open (NULL value)
	ExchangeName     string   `json:"exchange_name"`
	ExchangeCurrency string   `json:"exchange_currency"`
}

func RunInnerJoin(conn *pgx.Conn, ctx context.Context) {
	// query joins 3 tables:
	// first looks at the users tables
	// matches the primary key of the users table (user_id) with the foreign key (user_id of trades table)
	// matches the exchange_id from the trades table with the foreign key (exchange_id of exchanges table)
	// this basically means for each trade, get the matching user info and exchange info
	// joined schema has these columns: user_name | user_email | ticker | quantity | buy_price | sell_price | exchange_name | currency
	query := `
		SELECT
			u.name AS user_name,
			u.email AS user_email,
			t.ticker,
			t.quantity,
			t.buy_price,
			t.sell_price,
			e.name AS exchange_name,
			e.currency AS exchange_currency
		FROM users u
		INNER JOIN trades t ON u.id = t.user_id
		INNER JOIN exchanges e ON t.exchange_id = e.id
		ORDER BY u.name ASC, t.ticker ASC
	`

	rows, err := conn.Query(ctx, query)
	if err != nil {
		log.Fatalf("Inner join query failed: %v\n", err)
	}
	defer rows.Close()

	var userTradeReports []UserTradeReport

	for rows.Next() {
		var userTradeReport UserTradeReport

		err := rows.Scan(
			&userTradeReport.UserName,
			&userTradeReport.UserEmail,
			&userTradeReport.Ticker,
			&userTradeReport.Quantity,
			&userTradeReport.BuyPrice,
			&userTradeReport.SellPrice, // Automatically handles text/NULL mapping via pointer
			&userTradeReport.ExchangeName,
			&userTradeReport.ExchangeCurrency,
		)
		if err != nil {
			log.Fatalf("Failed to scan row: %v\n", err)
		}

		userTradeReports = append(userTradeReports, userTradeReport)
	}

	if err = rows.Err(); err != nil {
		log.Fatalf("Error during row processing: %v\n", err)
	}

	jsonData, err := json.MarshalIndent(userTradeReports, "", "  ")
	if err != nil {
		log.Fatalf("JSON formatting failed: %v\n", err)
	}

	fmt.Println("\n~~~ SQL Query #1: List All Trades Across All Users and All Exchanges")
	fmt.Println(string(jsonData))
}
