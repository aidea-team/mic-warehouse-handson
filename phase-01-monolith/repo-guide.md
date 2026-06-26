# MIC — Guida ai file/cartelle (`phase-01-monolith/`)

## Livello container / infrastruttura

| Path | Cos'è |
|---|---|
| `docker-compose.yml` | Orchestrazione 3 servizi: `mic-app`, `mysql`, `adminer`. Porte 8088 / 3306 / 8082. |
| `Dockerfile` | Immagine `mic-app`: PHP 8.2-FPM Alpine + nginx + supervisord in un solo container. |
| `nginx.conf` | Reverse proxy: statici da `/app/public`, resto → PHP-FPM su `127.0.0.1:9000`. |
| `openapi.yaml` | Contratto API legacy delle rotte MIC (riferimento). |
| `README.md` / `README-IT.md` | Istruzioni del checkpoint 1 (questo). |

## Database

| Path | Cos'è |
|---|---|
| `database/schema.sql` | **Le sole 2 tabelle**: `business_data` (16+ tipi entità) + `business_relations` (tutte le relazioni). Generico di proposito. |
| `database/seed.sql` | Dati demo: ~5k record business_data, ~3.8k relazioni. Iniettato al primo boot del container mysql. |

## Applicazione PHP (`php-app/`)

### Entry point + plumbing (`php-app/` e `php-app/src/`)

| Path | Cos'è |
|---|---|
| `index.php` | **Front controller**. Autoloader PSR a mano, parsing richiesta, registrazione di ~60 rotte, dispatch, serializzazione JSON. |
| `src/Router.php` | Router minimale: pattern `:id` → regex, ritorna `[status, body]`. |
| `src/Database.php` | Wrapper PDO singleton con retry (attende MySQL al cold start). |
| `src/Repository.php` | **Cuore dati**: CRUD generico su business_data + gestione relazioni. Tutto il dominio passa qui. |

### Modelli (`php-app/src/Models/`)

| Path | Cos'è |
|---|---|
| `Models/BusinessData.php` | Envelope generico di una riga business_data (id, code, name, amount_1..4, text_1..5, date_1..3, payload). Nessun tipo di dominio. |
| `Models/BusinessRelation.php` | Envelope di una riga business_relations (source_id, target_id, relation_type, amount, metadata). |

### Controller (`php-app/src/Controllers/`) — 1 per entità + base

`BaseController.php` fornisce il CRUD generico (`index/show/create/update/destroy`); ogni controller concreto
definisce solo `type()` (il `record_type`), `toDto()` (colonne generiche → nomi parlanti) e `fromPayload()` (inverso).

| Dominio | Controller |
|---|---|
| Anagrafiche | `CustomerController`, `SupplierController`, `AgenteController`, `UserController` |
| Catalogo | `ArticleController`, `CategoryController`, `IvaController`, `ListinoController` |
| Vendita | `OrderController`, `ScontoController` |
| Logistica / **Warehouse** | `MagazzinoController`, `MovimentoController` |
| Fiscale | `InvoiceController`, `NotaCreditoController`, `PagamentoController` |
| Sistema | `DashboardController`, `AuditController`, `BaseController` |

> I controller con logica **oltre il CRUD** (override `create`, join custom): `OrderController` (righe + ricalcolo totali), `MovimentoController` (wiring articolo+magazzino), `MagazzinoController` (giacenze via 4-way join), `InvoiceController` (invio SDI mock), `ListinoController` (voci).

### Frontend (`php-app/public/`)

| Path | Cos'è |
|---|---|
| `public/index.html` | Shell SPA: menu laterale, topbar, contenitore view. Carica Chart.js da CDN. |
| `public/css/style.css` | Stili. |
| `public/js/app.js` | Bootstrap SPA + hash router (`MIC.boot()`). |
| `public/js/<sezione>.js` | Una view per sezione: `dashboard, articles, customers, suppliers, listini, orders, invoices, magazzino, sconti, agenti, settings`. |

## Dove guardare per...

- **Capire come è salvato un dato** → `database/schema.sql` + il `toDto()` del controller relativo.
- **Capire un coupling** → `Repository.php` (relazioni) + gli override `create()`/join nei controller.
- **Aggiungere/tracciare una rotta** → `index.php` (registrazione) → controller → `Repository.php`.
