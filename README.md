# Satellite Telemetry Dashboard

Full-stack CRUD satellite telemetry application with a Go/SQLite backend (`localhost:8080`) and a React/TypeScript frontend (`localhost:5173`). Supports creating telemetry entries, filtering records by `satelliteId` and `status`, and deleting entries. Changes are reflected immediate on the frontend via state management.

## Prerequisites

- **Go:** Latest version (developed and verified with Go `1.27.5`)
- **Node.js & npm:** Installed (for running the Vite + React/TypeScript frontend)

## Getting Started

### 1. Start the Backend

Navigate to `backend/` and run the Go server:

```bash
cd backend
go run main.go
```

To seed sample test data on startup (schema creation still runs when omitted):

```bash
cd backend
go run main.go -useTestData
# NOTE: Any previous persisted data will be deleted, as this will drop and recreate the appropriate table before seeding!
```

The API listens on `http://localhost:8080`.

### 2. Start the Frontend

In a second terminal, navigate to `frontend/`, install dependencies if needed, and start the dev server:

```bash
cd frontend
npm install
npm run dev
```

The UI listens on `http://localhost:5173`. Navgiate to this URL in browser to interact!

## API & Features

- `GET /telemetry` — Returns telemetry records. Supports optional `satelliteId` and `status` query parameters using parameterized SQLite filtering.
- `POST /telemetry` — Validates numeric fields (`altitude`, `velocity`), requires all fields except for `status`, normalizes timestamps to UTC RFC 3339, persists and refreshes the table via `refreshTelemetry()` without a full page reload.
- `DELETE /telemetry/{id}` - deletes the satellite with the appropriate DB id, returning `204` if successful (`404` if missing), and updates the table while preserving active filters.

## Verification Checklist

1. Start `backend/` with `go run main.go -useTestData` and confirm rows load in `frontend/`.
2. Submit a new reading in the form and verify it appears automatically without a manual browser refresh.
3. Filter by `satelliteId` and/or `status`, then click **Clear filters**.
4. Delete a row and verify that the table updates without refreshing the browser.

## Assumptions & Future Improvements
- **Not a production-ready app**: As will be mentioned in other upcoming points, this is not a production-ready app. There would be many other changes needed (authentication, testing, containerization, CI/CD, and more) to make this a robust app.
- **Status field consistency:** Filtering uses a dropdown (`<select>`), while creation/entry allows free-text `status` input. With more time, I would unify both sides around a single controlled set of allowed statuses (enforced in both the UI and backend).
- **CORS configuration:** CORS is currently allowlisted for `http://localhost:5173`. Deploying the frontend to another origin requires updating the allowed origins (ideally via configuration/environment variables).
- **Read-side timestamp validation:** Timestamps are validated and normalized to UTC RFC 3339 on `POST /telemetry`, but not on read. Manual DB interaction or requests to the backend locally via `curl` with malformed timestamps would percolate into the application. Adding read-side checks for this formatting would harden that path.
- **Filter request load:** Typing in the `satelliteId` filter triggers a `GET /telemetry` request and table refresh per change. That is acceptable locally, but under multi-user production load it creates unnecessary server and database traffic. If accepting this, a production scenario would need to scale up both the backend and DB for the additional load. A simpler approach would be to have an "Apply Filters" button and fire the request + refresh the table once clicked.
- **Testing coverage:** Verification was primarily manual under time constraints. I would add automated backend tests for `GET`/`POST`/`DELETE` (including query combinations, invalid IDs, `404`s, and idempotent seeding) plus React component/integration tests for form submission, filtering, and delete state updates.
- **UI polish & and code cleanliness:** Given limited recent frontend work, I prioritized end-to-end functionality over visual design. A follow-up pass would clean up layout spacing, responsive behavior, loading indicators (avoiding full-table flicker on filter updates), and the code itself would have more appropriate organization and abstracting. 
- **Database concurrency & deployment lifecycle:** SQLite (`satellites.db`) is suitable for a single-user local run, not multi-writer cloud scale or ephemeral disks; production would move to a managed database, migrations, and environment-driven config.
- **Security:** The API currently assumes a trusted local environment without authentication.