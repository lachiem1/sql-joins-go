package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

type PortfolioSummary struct {
	UserName      string  `json:"user_name"`
	Exchange      string  `json:"exchange"`
	Currency      string  `json:"currency"`
	TotalTrades   int     `json:"total_trades"`
	TotalInvested float64 `json:"total_invested"`
	RealizedPnL   float64 `json:"realized_pnl"`
}

// performing calculations within SQL query to work out profit or loss
// group by groups all trades made by a user on a given exchange
// order by sorts based on a condition, in this case by profit/loss in descending order
func RunFinancialAggregation(conn *pgx.Conn, ctx context.Context) {
	query := `
		SELECT 
			u.name AS user_name,
			e.id AS exchange,
			e.currency,
			COUNT(t.trade_id) AS total_trades,
			SUM(t.quantity * t.buy_price) AS total_invested,
			SUM(COALESCE((t.sell_price - t.buy_price) * t.quantity, 0)) AS realized_pnl
		FROM users u
		INNER JOIN trades t ON u.id = t.user_id
		INNER JOIN exchanges e ON t.exchange_id = e.id
		GROUP BY u.id, u.name, e.id, e.currency
		ORDER BY realized_pnl DESC;
	`

	rows, err := conn.Query(ctx, query)
	if err != nil {
		log.Fatalf("Aggregation query failed: %v\n", err)
	}
	defer rows.Close()

	var summaries []PortfolioSummary

	for rows.Next() {
		var s PortfolioSummary
		err := rows.Scan(
			&s.UserName,
			&s.Exchange,
			&s.Currency,
			&s.TotalTrades,
			&s.TotalInvested,
			&s.RealizedPnL,
		)
		if err != nil {
			log.Fatalf("Failed to scan aggregation row: %v\n", err)
		}
		summaries = append(summaries, s)
	}

	fmt.Println("\n~~~ SQL Query #2: Trade Profit/Loss Per User Per Exchange ~~~")
	jsonData, _ := json.MarshalIndent(summaries, "", "  ")
	fmt.Println(string(jsonData))
}
