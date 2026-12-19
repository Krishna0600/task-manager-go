# TaskManager

A small full-stack task manager: a responsive browser dashboard served by Go, backed by a PostgreSQL REST API. It supports creating, listing, completing, filtering, and deleting tasks.

## Requirements

- Go 1.25+
- PostgreSQL 16+, or Docker Desktop with Compose

## Run locally with Docker PostgreSQL

Start the database:

```powershell
docker-compose up -d
```

The schema is mounted into PostgreSQL's initialization directory, so a new database volume is initialized automatically. For an existing volume, apply it manually if needed:

```powershell
Get-Content schema.sql | docker exec -i taskmanager-db psql -U taskmanager -d taskmanager
```

Run the API:

```powershell
go run .
```

Open the dashboard at `http://localhost:8080`. The API is available from the same origin. Set `PORT` to use another port and `DATABASE_URL` to connect to a non-local PostgreSQL instance.

## Endpoints

- `GET /health` — API health response
- `GET /tasks` — list tasks; supports `?search=learn&sort=newest|oldest|title`
- `POST /tasks` — create a task: `{"title":"Learn Go"}`
- `PUT /tasks/:id` — edit title and/or set completion: `{"title":"Learn Go"}` or `{"completed":true}`
- `DELETE /tasks/:id` — delete a task

Example PowerShell requests:

```powershell
Invoke-RestMethod http://localhost:8080/health
Invoke-RestMethod http://localhost:8080/tasks
Invoke-RestMethod -Method Post -Uri http://localhost:8080/tasks -ContentType 'application/json' -Body '{"title":"Learn Go"}'
Invoke-RestMethod -Method Put -Uri http://localhost:8080/tasks/1 -ContentType 'application/json' -Body '{"completed":true}'
Invoke-RestMethod -Method Delete -Uri http://localhost:8080/tasks/1
```

## Test

With PostgreSQL available, run:

```powershell
go test ./...
go vet ./...
```

Database integration tests reset the `tasks` table before each test. If PostgreSQL is unavailable, those tests are skipped while the health test still runs.

## Deployment notes

Deploy the Go service to a platform that supports Go and provide a managed PostgreSQL connection string through `DATABASE_URL`. Set `PORT` from the platform environment when required. Before public deployment, add authentication, request logging, migrations, CORS policy, and a production frontend.
