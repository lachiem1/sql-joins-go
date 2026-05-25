-- 1. clear existing data safely
TRUNCATE TABLE trades, exchanges, users RESTART IDENTITY CASCADE;
-- 'TRUNCATE TABLE': empties data but keeps the table schema intact
-- 'RESTART IDENTITY': guarantees that hidden internal indexes/counters get reset to 0
-- 'CASCADE': bypasses foreign key block by auto-wiping connected child records down the chain

-- 2. insert 5 test users
INSERT INTO users (name, email) VALUES
('John Frusciante', 'johnf@rhcp.com'),
('Mark Hoppus', 'mark@blink182.com'),
('Billie Joe Armstrong', 'billie@gday.com'),
('Chester Bennington', 'chester@lp.com'),
('Hayley Williams', 'hayley@paramore.com');

-- 3. Insert 3 stock exchanges
INSERT INTO exchanges (id, name, currency) VALUES
('NYSE', 'New York Stock Exchange', 'USD'),
('ASX', 'Australian Securities Exchange', 'AUD'),
('LSE', 'London Stock Exchange', 'GBP');

-- 4. insert 5 trades per user (25 total trades)
INSERT INTO trades (user_id, exchange_id, ticker, quantity, buy_price, sell_price) VALUES
-- John Frusciante trades:
((SELECT id FROM users WHERE email = 'johnf@rhcp.com'), 'NYSE', 'AAPL', 10, 175.50, 190.00),
((SELECT id FROM users WHERE email = 'johnf@rhcp.com'), 'NYSE', 'MSFT', 5, 400.00, NULL),
((SELECT id FROM users WHERE email = 'johnf@rhcp.com'), 'ASX', 'CBA', 50, 105.00, 112.00),
((SELECT id FROM users WHERE email = 'johnf@rhcp.com'), 'ASX', 'TLS', 200, 3.80, NULL),
((SELECT id FROM users WHERE email = 'johnf@rhcp.com'), 'LSE', 'BP', 150, 4.50, 4.80),

-- Mark Hoppus trades:
((SELECT id FROM users WHERE email = 'mark@blink182.com'), 'NYSE', 'NVDA', 15, 450.00, 480.00),
((SELECT id FROM users WHERE email = 'mark@blink182.com'), 'NYSE', 'AMD', 20, 160.00, NULL),
((SELECT id FROM users WHERE email = 'mark@blink182.com'), 'ASX', 'BHP', 100, 42.00, 40.50),
((SELECT id FROM users WHERE email = 'mark@blink182.com'), 'LSE', 'GSK', 80, 16.20, 17.00),
((SELECT id FROM users WHERE email = 'mark@blink182.com'), 'LSE', 'AZN', 12, 120.00, NULL),

-- Billie Joe Armstrong trades:
((SELECT id FROM users WHERE email = 'billie@gday.com'), 'NYSE', 'TSLA', 8, 180.00, 175.00),
((SELECT id FROM users WHERE email = 'billie@gday.com'), 'NYSE', 'AMZN', 12, 175.00, NULL),
((SELECT id FROM users WHERE email = 'billie@gday.com'), 'ASX', 'RIO', 30, 120.00, NULL),
((SELECT id FROM users WHERE email = 'billie@gday.com'), 'LSE', 'HSBA', 250, 6.10, 6.40),
((SELECT id FROM users WHERE email = 'billie@gday.com'), 'LSE', 'VOD', 500, 0.70, 0.68),

-- Chester Bennington trades:
((SELECT id FROM users WHERE email = 'chester@lp.com'), 'NYSE', 'META', 6, 490.00, 510.00),
((SELECT id FROM users WHERE email = 'chester@lp.com'), 'ASX', 'WBC', 75, 24.00, NULL),
((SELECT id FROM users WHERE email = 'chester@lp.com'), 'ASX', 'MQG', 15, 185.00, 192.00),
((SELECT id FROM users WHERE email = 'chester@lp.com'), 'LSE', 'LLOY', 1000, 0.50, NULL),
((SELECT id FROM users WHERE email = 'chester@lp.com'), 'LSE', 'BARC', 300, 1.80, 1.95),

-- Hayley Williams:
((SELECT id FROM users WHERE email = 'hayley@paramore.com'), 'NYSE', 'GOOGL', 14, 150.00, NULL),
((SELECT id FROM users WHERE email = 'hayley@paramore.com'), 'NYSE', 'NFLX', 4, 600.00, 625.00),
((SELECT id FROM users WHERE email = 'hayley@paramore.com'), 'ASX', 'ANZ', 90, 26.50, 28.00),
((SELECT id FROM users WHERE email = 'hayley@paramore.com'), 'ASX', 'CSL', 8, 290.00, NULL),
((SELECT id FROM users WHERE email = 'hayley@paramore.com'), 'LSE', 'BATS', 40, 24.00, 23.50);
