# Go CRUD REST API with PostgreSQL

A small REST API for learning Go. Items are stored in PostgreSQL and remain
available after the API stops.

## Set up PostgreSQL

Install and start PostgreSQL, then create a database:

```powershell
psql -U postgres -c "CREATE DATABASE go_crud;"
```

If `psql` is not on your PATH, run the command from PostgreSQL's SQL Shell
(psql) instead:

```sql
CREATE DATABASE go_crud;
```

## Run the API

In PowerShell, from this project directory, set the connection string and start
the server:

```powershell
$env:DATABASE_URL = "postgres://postgres:your_password@localhost:5432/go_crud?sslmode=disable"
go run .
```

Replace `your_password` with your PostgreSQL password. Keep the connection
string in an environment variable rather than putting credentials in source
code. The `sslmode=disable` option is for local development; use your database
provider's recommended SSL settings for a remote database.

The API listens at `http://localhost:8080` and creates the `items` table on
startup if it does not already exist. Keep this PowerShell window open while
using the API.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/items` | List all items |
| `POST` | `/items` | Create an item |
| `GET` | `/items/{id}` | Get one item |
| `PUT` | `/items/{id}` | Replace an item's title |
| `DELETE` | `/items/{id}` | Delete an item |

Open a second PowerShell window to try the endpoints:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/items -ContentType "application/json" -Body '{"title":"Learn Go"}'
Invoke-RestMethod -Method Get -Uri http://localhost:8080/items
Invoke-RestMethod -Method Get -Uri http://localhost:8080/items/1
Invoke-RestMethod -Method Put -Uri http://localhost:8080/items/1 -ContentType "application/json" -Body '{"title":"Build a Go API"}'
Invoke-RestMethod -Method Delete -Uri http://localhost:8080/items/1
```

Run the API tests with:

```powershell
go test ./...
```
