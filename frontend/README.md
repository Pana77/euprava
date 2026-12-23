# Frontend

The React, TypeScript, and Vite application provides a responsive catalog connected to the Go API. Optional demo data is loaded into PostgreSQL using the seed command. Serbian Latin is the default, with a Cyrillic script switch.

## Run locally

Install Node.js 24 and npm, then run `npm ci` and `npm run dev` from this directory. Open `http://localhost:5173`.

## Run with Docker

From the repository root, run the following commands.

```powershell
docker build -t opengov-frontend ./frontend
docker run --rm -p 127.0.0.1:5173:5173 opengov-frontend
```

Open `http://localhost:5173`. Press Ctrl+C to stop the container. Rebuild after changing source files.

## Verification

Run `npm test` and `npm run build` from this directory. The tests cover script switching and category navigation. The build includes TypeScript checks.

## Phase 4 catalog

Start the Go API and PostgreSQL using the backend setup guide. Load the optional demonstration data with the seed command. The frontend now reads catalog data from the API. Its development proxy targets the backend on port 8080.

## Navigation and account views

The portal uses hash routes for the home, catalog, dataset detail, visualization, and account views. Catalog searches and record filters call the Go API. Published version history is read from the API.

Account, subscription, notification, login, and administration views explain their unavailable state until Keycloak and protected backend routes are configured. No credentials or tokens are stored by the current frontend.
