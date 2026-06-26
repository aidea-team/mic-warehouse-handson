Agente di coding in `phase-03-skeleton/` (repo mic-warehouse-handson). Costruisci il DOMAIN LAYER
Go del BC "Warehouse" (CP3): solo dominio, niente persistenza/HTTP oltre /health, niente framework.

Fonte di verità del DESIGN: leggi `phase-03-skeleton/design-decisions.md` e implementa ESATTAMENTE
quelle 8 decisioni (aggregate root unico, value object senza identità, prezzo>0 sull'Article,
ChangePrice mantiene valuta + evento, InventoryLevel solo via Article, una sola porta repository,
eventi recorded non pubblicati, net/http). Leggi anche `phase-03-skeleton/README.md` per gli
acceptance criteria e `phase-02-analysis/tactical-ddd-warehouse.md` + `ubiquitous-language.md` per il modello.
Prima di scrivere codice, riassumimi in 5 righe cosa hai capito da design-decisions.md.

Modulo `warehouse.local/core`, go 1.22, zero dipendenze esterne. Struttura:
entities/{sku,money,inventory,article}.go · events/events.go · interfaces/repository.go ·
main.go (GET /health→{"status":"ok"} :8081) · *_test.go

Done:
- `go build ./...` e `go vet ./...` puliti (entities/events/interfaces senza import DB/HTTP/broker).
- `go test ./... -v` verde, coprendo OGNI invariante e regola descritta in design-decisions.md
  (rifiuti inclusi: id/name vuoti, price 0, SKU/Money malformati, over-reserve, quantity negativa,
  drop sotto reserved, drain di PullEvents).
- Dockerfile multi-stage + docker-compose con servizio app e servizio test
  (`docker compose up` espone /health, `docker compose run --rm test` gira i test).

Proponimi prima le firme dei tipi, mi fermo a controllare, poi implementi.
A fine lavoro lancia `go test ./... -v` e incolla l'output.
