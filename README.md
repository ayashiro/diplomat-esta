# Overseas Japanese census viewer

Shows how many Japanese nationals live in each country, by age, gender, and residency.
A Go server reads the survey workbook at startup and serves a TypeScript UI.

## Run

Requires Go 1.26 and Node.js 22.13 or later.

```sh
npm --prefix web ci
npm --prefix web run build
go run ./cmd/server
```

Open <http://localhost:8080>. The flags `-addr`, `-data`, and `-web` override the defaults.
If the `PORT` environment variable is set, the server listens on that port on all interfaces by
default.

## Check

```sh
go vet ./... && go test -cover ./...
npm --prefix web test
```

## Deploy to Cloud Run

The `Dockerfile` builds the UI and the server into one image. This command builds it with Cloud
Build and deploys it to the current `gcloud` project:

```sh
gcloud run deploy overseas-japanese-census --source . --region asia-northeast1 --max-instances 1
```

`gcloud` asks whether to allow unauthenticated access. Answer yes only if anyone on the internet
should be able to open the app. Deploying can incur Google Cloud charges.

## Data

Source: Ministry of Foreign Affairs of Japan, 外務省「海外在留邦人数調査統計」 (as of 1 October 2026).
Totals and percentages in the UI are calculated from it. The survey does not publish age and
gender combined, so the UI shows them separately. The server refuses to start if the workbook's
figures do not add up.
