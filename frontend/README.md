# Frontend

The React, TypeScript, and Vite application provides a responsive portal shell, category navigation, and a searchable demonstration catalog. Data is currently local to the interface and is not connected to the Go API. Serbian Latin is the default, with a Cyrillic script switch.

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
