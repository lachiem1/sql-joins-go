# Practicing SQL joins using mock trading data for different mock users

## Docker commands

### 1. Database lifecycle (locally)
Start database in the background, download the postgres image if not done:
```bash
docker compose up -d
```

Stop database containers:
```bash
docker compose down
```

Stop database and completely wipe data + volumes:
```bash
docker compose down -v
```

View status of running containers to verify port `5432` is mapped to the pg db:
```bash
docker ps
```

### 2. Database logs
View recent db logs:
```bash
docker logs <DB_NAME>
```

### 3. Database tables schema initialisation and data seeding
Apply tables structure from local `init_table_schemas.sql` file:
```bash
docker exec -i <CONTAINER_NAME> psql -U <PG_USER> -d <DB_NAME> < init_table_schemas.sql
```

Populate (seed) tables with records from local `seed_mock_data.sql` file:
```bash
docker exec -i <CONTAINER_NAME> psql -U <PG_USER> -d <DB_NAME> < seed_mock_data.sql
```

Apply performance optimisation (create indexes on foreign keys to enable index scanning)
```bash
docker exec -i <CONTAINER_NAME> psql -U <PG_USER> <DB_NAME> < indexes.sql
```

### 4. Interactive CLI
Log directly into psql cli inside the container:
```bash
docker exec -it <CONTAINER_NAME> psql -U <PG_USER> -d <DB_NAME=#>
```
* *Inside the `DB_NAME=#`:*
    * `\dt` = list all tables
    * `\d trades` = view details/indexes of trades table
    * `\q` = exist psql cli

## Table Schemas

### 1. `users`
Stores unique profile records for every trader.
* **`id`** (`UUID`, Primary Key): Auto-generated unique identifier.
* **`name`** (`VARCHAR`): The trader's legal or display name.
* **`email`** (`VARCHAR`, Unique): User's email address, enforced to prevent duplicates.

### 2. `exchanges`
Global lookup table for different stock exchanges.
* **`id`** (`VARCHAR`, Primary Key): Short code identifier (e.g., `NYSE`, `ASX`, `LSE`).
* **`name`** (`VARCHAR`): Full name of the exchange.
* **`currency`** (`VARCHAR`): Base trading currency (e.g., `USD`, `AUD`, `GBP`).

### 3. `trades`
A unified transaction ledger that links users to their trades.
* **`trade_id`** (`UUID`, Primary Key): Auto-generated unique transaction tracking ID.
* **`user_id`** (`UUID`, Foreign Key): Maps directly to `users.id`.
* **`exchange_id`** (`VARCHAR`, Foreign Key): Maps directly to `exchanges.id` to identify where the asset was bought/sold.
* **`ticker`** (`VARCHAR`): Stock asset ticker symbol (e.g., `AAPL`, `CBA`).
* **`quantity`** (`INT`): Total share volume traded (constrained to values `> 0`).
* **`buy_price`** (`NUMERIC`): Purchase price per share.
* **`sell_price`** (`NUMERIC`, Nullable): Sale price per share (remains blank if the position is still open).