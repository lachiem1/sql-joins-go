package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

type NestedTrade struct {
	Ticker    string   `json:"ticker"`
	Quantity  int      `json:"quantity"`
	BuyPrice  float64  `json:"buy_price"`
	SellPrice *float64 `json:"sell_price"`
	Exchange  string   `json:"exchange"`
	Currency  string   `json:"currency"`
}

type UserPortfolioReport struct {
	UserName  string        `json:"user_name"`
	UserEmail string        `json:"user_email"`
	Trades    []NestedTrade `json:"user_trades"`
}

// json_agg is a postgres function, it catches all the json objects and puts them into a json array of objects
// json_build_object is also a pg fn, it converts each joined row into an object with keys and values
func RunNestedJSONGrouping(conn *pgx.Conn, ctx context.Context) {
	query := `
		SELECT 
			u.name AS user_name,
			u.email AS user_email,
			json_agg(
				json_build_object(
					'ticker', t.ticker,
					'quantity', t.quantity,
					'buy_price', t.buy_price,
					'sell_price', t.sell_price,
					'exchange', e.id,
					'currency', e.currency
				)
			) AS user_trades
		FROM users u
		INNER JOIN trades t ON u.id = t.user_id
		INNER JOIN exchanges e ON t.exchange_id = e.id
		GROUP BY u.id, u.name, u.email
		ORDER BY u.name;
	`

	rows, err := conn.Query(ctx, query)
	if err != nil {
		log.Fatalf("Nested JSON query failed: %v\n", err)
	}
	defer rows.Close()

	var reports []UserPortfolioReport

	for rows.Next() {
		var r UserPortfolioReport
		var rawTrades json.RawMessage

		err := rows.Scan(
			&r.UserName,
			&r.UserEmail,
			&rawTrades,
		)
		if err != nil {
			log.Fatalf("Failed to scan nested JSON row: %v\n", err)
		}

		if err := json.Unmarshal(rawTrades, &r.Trades); err != nil {
			log.Fatalf("Failed to unmarshal nested trades: %v\n", err)
		}

		reports = append(reports, r)
	}

	fmt.Println("\n~~~ SQL Query #3: Hierarchical, Nested User Trade History ~~~")
	jsonData, _ := json.MarshalIndent(reports, "", "  ")
	fmt.Println(string(jsonData))
}
