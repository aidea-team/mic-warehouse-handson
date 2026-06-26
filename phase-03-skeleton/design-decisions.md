# Warehouse BC — Design decisions (CP3)

Le scelte non ovvie del domain layer. Per ognuna: **decisione**, **regola/confine che protegge**,
**alternativa scartata**, **allineamento con la clean architecture** del target CP2.

## 1. Article è l'unico aggregate root
- **Decisione.** Solo `Article` ha un repository e si carica/salva intero, inventario incluso.
- **Protegge.** L'invariante `reserved ≤ quantity` per (articolo, location): se l'inventario fosse
  manipolabile a sé, nessuno garantirebbe la consistenza rispetto all'articolo. L'aggregate è il
  confine transazionale.
- **Scartata.** Inventario come aggregate separato → due transazioni, finestra di incoerenza tra
  articolo e stock.
- **Clean arch.** Il dominio espone un solo punto di mutazione coerente; i layer esterni non
  conoscono la struttura interna.

## 2. SKU e Money sono value object senza identità
- **Decisione.** Struct con campi unexported, confronto per valore (`Equals`), nessun ID.
- **Protegge.** L'immutabilità e la validità: due Money uguali sono intercambiabili; non esiste un
  "Money diverso ma con stesso valore". La valuta non cambia perché non c'è setter.
- **Scartata.** SKU/Money come entity con ID o come stringhe/interi nudi → niente validazione
  centralizzata, codici malformati che entrano nel dominio.
- **Clean arch.** Le regole di formato (`^[A-Z0-9-]{3,32}$`, ISO-4217) vivono nei factory `NewSKU`/
  `NewMoney`: un solo ingresso, fail-loud, impossibile costruire un valore invalido.

## 3. Prezzo > 0 sull'Article, non su Money
- **Decisione.** `Money(0,"EUR")` è valido; un Article a prezzo 0 no. La regola sta su `NewArticle`/
  `ChangePrice`.
- **Protegge.** La separazione tra "valore monetario legale" (può essere zero: uno sconto, un saldo)
  e "prezzo di vendita di un articolo" (regola di business più stretta).
- **Scartata.** Vietare lo zero dentro Money → Money non sarebbe più riusabile per importi nulli.
- **Clean arch.** Ogni regola al suo livello: invarianti di valore nel VO, invarianti di business
  sull'aggregate.

## 4. ChangePrice mantiene la valuta e registra un fatto
- **Decisione.** `ChangePrice(cents)` ricostruisce `Money` con la valuta corrente e registra
  `PriceChanged`. Cambiare valuta è un flusso di migrazione separato, non questo metodo.
- **Protegge.** L'invariante "la valuta di un articolo non cambia per caso". Un cambio valuta avrebbe
  implicazioni contabili che non appartengono a un semplice ritocco di prezzo.
- **Scartata.** `ChangePrice(Money)` che accetta anche valuta → cambi valuta silenziosi.
- **Clean arch.** Il dominio è esplicito su cosa è lecito; le conseguenze (ricalcoli, notifiche)
  restano fuori, guidate dall'evento.

## 5. InventoryLevel raggiungibile solo via Article
- **Decisione.** Costruttore (`newInventoryLevel`) e mutatori (`adjust`, `reserve`) sono **unexported**;
  all'esterno solo getter read-only via `Article.InventoryAt`.
- **Protegge.** Il confine dell'aggregate: nessuno può creare o mutare uno stock saltando l'Article,
  che è l'unico a poter garantire gli invarianti.
- **Scartata.** Mutatori pubblici → lo stock muta fuori dall'aggregate, `reserved ≤ quantity` non più
  garantito.
- **Clean arch.** La garanzia è imposta dal compilatore, non da disciplina del chiamante.

## 6. Una sola porta ArticleRepository, niente InventoryRepository
- **Decisione.** `interfaces/ArticleRepository` con operazioni aggregate-level (Save idempotente,
  find/list/delete). Nessun repository per InventoryLevel.
- **Protegge.** L'unità dell'aggregate: salvare/caricare inventario separatamente lo esporrebbe a
  modifiche fuori confine. Save idempotente per lo stesso stato evita doppie scritture.
- **Scartata.** `InventoryRepository` → due sorgenti di verità per lo stesso aggregate, confine rotto.
- **Clean arch.** Il dominio definisce la **porta**; l'implementazione (MySQL, dual-write) arriva in
  CP4 nel layer esterno. Dependency inversion: il dominio non dipende dalla persistenza.

## 7. Eventi recorded, non pubblicati
- **Decisione.** L'aggregate fa `append` su una lista `pending`; `PullEvents()` la drena. Nessun
  publish/serialize nel dominio.
- **Protegge.** La purezza del dominio e l'atomicità: gli eventi si pubblicano solo dopo che lo stato
  è persistito (un later layer in CP5), evitando di emettere fatti per transazioni poi fallite.
- **Scartata.** Publish immediato dentro i metodi → side-effit fuori transazione, dominio accoppiato
  al broker.
- **Clean arch.** Eventi con soli campi primitivi (no tipi entità): dipendenza one-way
  `entities → events`, nessun import cycle, nessun broker nel dominio.

## 8. net/http stdlib invece di Echo per /health
- **Decisione.** `main.go` usa `net/http`. Echo (suggerito dal README) è opzionale.
- **Protegge.** Zero dipendenze esterne → build e test offline, deterministici; il dominio resta
  l'unica cosa che conta in questa fase.
- **Scartata.** Echo subito → dipendenza e go.sum per un solo endpoint banale.
- **Clean arch.** `main.go` è il composition root: l'unico punto con I/O HTTP. I package di dominio
  (`entities`, `events`, `interfaces`) non importano né HTTP né DB — verificato con `go vet`.
