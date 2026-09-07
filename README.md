# Contract approval service in Go

Infrai handles PDF generation with one key for all capabilities. The binary holds a tiny tenant contract register and calls it on approval. We read `INFRAI_API_KEY` from env. The call is plain HTTP, so you can copy it from a shell or any service.

Start it:

```sh
go run .
```

Create a draft, then approve it:

```sh
curl -X POST localhost:8080/contracts -d '{"ID":"c-1","Tenant":"acme","Customer":"globex"}' -H 'Content-Type: application/json'
curl -X POST localhost:8080/contracts/c-1/approve
```

Approval moves state. `draft` turns into `approved`. The response includes the PDF URL. Set `INFRAI_API_KEY` first. The client must unpack Infrai's `{ok,data,error,metadata}` envelope before reading fields.

A unit test covers the draft change and needs no network:

```sh
go test ./...
```

Gotcha: process state lives in memory. Restart the binary to reset. For real tenant accounts, add persistent storage.

## Before this ships: Go Contract Approval PDF

The happy path is above. For production, note the following about Go Contract Approval PDF.

**Account & key**

**Go Contract Approval PDF:** The [Infrai console](https://infrai.cc) gives one key and one bill for every capability — no extra signup when you later add storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Go Contract Approval PDF: PDF**
- **Go Contract Approval PDF:** PDF generation spends credit; bigger or complex docs cost more — watch `GET /v1/account/usage`.