Sei il mio agente di coding. Lavori nella cartella `phase-03-skeleton/` del repo
mic-warehouse-handson. Devo costruire il DOMAIN LAYER in Go del Bounded Context "Warehouse" (CP3):
SOLO il dominio. NIENTE persistenza reale, NIENTE HTTP handler oltre /health, NIENTE framework.

## Contesto (leggi prima, non inventare il modello)
Se presenti, leggi per allinearti al modello già deciso nella fase 2:
`phase-02-analysis/tactical-ddd-warehouse.md`, `phase-02-analysis/ubiquitous-language.md`,
`phase-03-skeleton/README.md`. Poi riassumimi in 5 righe cosa sta nel Warehouse BC e cosa no,
PRIMA di scrivere codice, e aspetta mia conferma. Se quei file non ci sono, basta questo prompt:
è autosufficiente.

## Cosa costruire
Modulo Go `warehouse.local/core`, go 1.22, ZERO dipendenze esterne (solo standard library).
Struttura:
```
entities/sku.go          SKU            value object
entities/money.go        Money          value object
entities/inventory.go    InventoryLevel entity interna all'aggregate
entities/article.go      Article        aggregate root
events/events.go         ArticleCreated, InventoryAdjusted, StockReserved, PriceChanged + interfaccia DomainEvent
interfaces/repository.go ArticleRepository (SOLO interfaccia/port, nessuna implementazione)
main.go                  server net/http: GET /health -> {"status":"ok"} su :8081 (porta override via env PORT)
*_test.go                test che provano tutti gli invarianti
```

## Le 8 decisioni di design da rispettare (motivazione inclusa)

1. **Article è l'unico aggregate root.** Ha l'unico repository e si carica/salva intero, inventario
   incluso. Protegge l'invariante reserved≤quantity: l'aggregate è il confine transazionale.
   Alternativa scartata: inventario come aggregate separato → finestra di incoerenza.

2. **SKU e Money sono value object senza identità.** Struct con campi unexported, confronto per
   valore (metodo `Equals`), nessun ID, immutabili. Due valori uguali sono intercambiabili.
   Alternativa scartata: entity con ID o stringhe/interi nudi → niente validazione centralizzata.

3. **La regola prezzo > 0 sta sull'Article, non su Money.** `Money(0,"EUR")` è un Money valido
   (es. un importo nullo), ma un Article a prezzo 0 NO. Ogni regola al suo livello: invarianti di
   valore nel VO, invarianti di business sull'aggregate.

4. **ChangePrice mantiene la valuta e registra un fatto.** `ChangePrice(cents)` ricostruisce il
   Money con la valuta corrente (niente cambio valuta: è un flusso di migrazione separato), rifiuta
   prezzo ≤ 0, e REGISTRA un evento `PriceChanged` (non lo pubblica).
   Alternativa scartata: `ChangePrice(Money)` che accetta anche la valuta → cambi valuta silenziosi.

5. **InventoryLevel raggiungibile SOLO via Article.** Il costruttore e i mutatori (es. `adjust`,
   `reserve`) sono UNEXPORTED nello stesso package: solo Article li usa. All'esterno si espongono
   solo getter read-only (Quantity, Reserved, Available, ...). NESSUN repository proprio.
   La garanzia del confine è imposta dal compilatore, non dalla disciplina del chiamante.

6. **Una sola porta `ArticleRepository`, niente `InventoryRepository`.** Interfaccia con operazioni
   aggregate-level: `Save` (idempotente per lo stesso stato), `FindByID`, `FindBySKU`, `List`,
   `Delete`. Niente repository per l'inventario: lo esporrebbe a modifiche fuori dall'aggregate.
   L'implementazione (MySQL, dual-write) arriva in CP4 nel layer esterno: dependency inversion.

7. **Eventi recorded, non pubblicati.** L'aggregate fa append su una lista `pending`; un metodo tipo
   `PullEvents()` la drena e azzera. NIENTE publish/serialize nel dominio (lo farà un later layer in
   CP5, dopo la persistenza). Gli eventi portano SOLO campi primitivi (id, int, string), MAI tipi
   entità → dipendenza one-way `entities → events`, nessun import cycle.

8. **net/http standard library, non Echo.** Zero dipendenze esterne → build e test offline e
   deterministici. `main.go` è il composition root: l'UNICO punto con I/O HTTP.

## Invarianti da garantire e TESTARE (rifiuti inclusi)
- Article: `id` e `name` non vuoti; prezzo > 0; factory `NewArticle` fail-loud. Registra `ArticleCreated`.
- SKU: match `^[A-Z0-9-]{3,32}$` (maiuscole, cifre, trattini, lunghezza 3–32); factory rifiuta il resto.
- Money: cents ≥ 0; valuta tre lettere maiuscole `^[A-Z]{3}$` (ISO-4217); factory rifiuta input invalido.
- InventoryLevel: quantity ≥ 0, reserved ≥ 0, **reserved ≤ quantity**; una per (articolo, location).
- adjust: non porta quantity sotto zero né sotto il valore reserved corrente; registra `InventoryAdjusted`.
- reserve: qty > 0 e reserved+qty ≤ quantity (no over-reserve); registra `StockReserved`. Su location
  senza stock → errore. Un reserve fallito NON deve mutare lo stato.
- ChangePrice: rifiuta prezzo ≤ 0, mantiene la valuta, registra `PriceChanged`.
- PullEvents drena la lista (seconda chiamata → vuota).

## Layer purity (verifica con `go vet`)
I package `entities`, `events`, `interfaces` NON importano driver DB, framework HTTP né broker di
messaggi. Solo `main.go` importa `net/http`.

## Definition of done
- `go build ./...` e `go vet ./...` puliti.
- `go test ./... -v` verde, con test che coprono OGNI invariante sopra (inclusi i casi di rifiuto:
  id/name vuoti, price 0, SKU/Money malformati, over-reserve, quantity negativa, drop sotto reserved,
  drain di PullEvents).
- Wiring Docker: `Dockerfile` multi-stage (stage build, stage test, stage runtime con solo il binario)
  + `docker-compose.yml` con un servizio app e un servizio `test`, così `docker compose up --build`
  espone /health e `docker compose run --rm test` esegue i test. Se la porta 8081 è occupata sulla
  tua macchina, pubblica su un'altra porta host lasciando `:8081` dentro al container.
- `design-decisions.md` (mezza pagina): per ognuna delle 8 decisioni sopra scrivi decisione /
  regola o confine che protegge / alternativa scartata / allineamento con la clean architecture.

## Come lavoriamo
Proponimi PRIMA la struttura dei package e le firme dei tipi (senza corpo). Mi fermo, controllo,
poi implementi. Quando dici "fatto", lancia tu `go test ./... -v` e incollami l'output.
