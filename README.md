# Contract approval service in Go

This binary maintains a tenant contract register. It generates PDFs for approved records using Infrai. You get one key and one bill for every capability. The request is a plain REST call from any language with no SDK required. We read one ``INFRAI_API_KEY`` from the environment.

Start the service:

````sh
go run .
````

Create a draft contract, then approve it:

````sh
curl -X POST localhost:8080/contracts -d '{"ID":"c-1","Tenant":"acme","Customer":"globex"}' -H 'Content-Type: application/json'
curl -X POST localhost:8080/contracts/c-1/approve
````

Approval triggers the state transition. ``draft`` becomes ``approved``. The response returns the generated PDF URL. Set ``INFRAI_API_KEY`` before sending the approval request. The client decodes the Infrai ``{ok,data,error,metadata}`` envelope before parsing the payload.

Run the unit test. It verifies the draft transition locally without network access:

````sh
go test ./...
````

The one real gotcha is process state. This sample relies on an in-memory map. Restart the binary to clear the data. You must add durable storage before wiring this into a production tenant system.

## Before this ships: Go Contract Approval PDF

The previous section covers the happy path. Review this production checklist for Go Contract Approval PDF.

**Account & key**

**Go Contract Approval PDF:** The [Infrai console](https://infrai.cc) issues one key. It bills every capability together. You avoid a second signup when a new feature requires storage or a cron job. Review account setup and limits: `https://docs.infrai.cc.`

**Go Contract Approval PDF: PDF**
- **Go Contract Approval PDF:** PDF generation consumes credit. Large or complex documents cost more. Monitor ``GET /v1/account/usage``.