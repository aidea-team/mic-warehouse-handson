# MIC — Page map

SPA vanilla JS, routing a hash (`#/rotta`). Shell in `php-app/public/index.html`, una view JS per sezione in `php-app/public/js/`. Ogni view chiama l'API `/api/...` (envelope `{data}` o `{data, meta}`).

## Schermate nel menu laterale (`index.html:18-33`)

| # | Voce menu | Rotta | View JS | API principale | A cosa serve |
|---|---|---|---|---|---|
| 1 | 📊 Dashboard | `#/dashboard` | `dashboard.js` | `GET /api/dashboard/kpi` | KPI di business + grafici (Chart.js da CDN) |
| 2 | 📦 Articoli | `#/articles` | `articles.js` | `/api/articles` | Catalogo prodotti (SKU, prezzo listino, qta minima, IVA, categoria) |
| 3 | 👥 Clienti | `#/customers` | `customers.js` | `/api/customers` (+ `/:id/orders`, `/:id/invoices`) | Anagrafica clienti + drill su ordini/fatture |
| 4 | 🏭 Fornitori | `#/suppliers` | `suppliers.js` | `/api/suppliers` | Anagrafica fornitori |
| 5 | 📋 Listini | `#/listini` | `listini.js` | `/api/listini` (+ `/:id/voci`) | Listini prezzi e relative voci (articolo→prezzo) |
| 6 | 🛒 Ordini | `#/orders` | `orders.js` | `/api/orders` (+ `/:id/righe`) | Ordini di vendita + righe ordine |
| 7 | 🧾 Fatture | `#/invoices` | `invoices.js` | `/api/invoices` (+ `/:id/invia-sdi`) | Fatture + invio SDI (mock) |
| 8 | 📦 Magazzino | `#/magazzino` | `magazzino.js` | `/api/magazzini` (+ `/:id/giacenze`), `/api/movimenti` | Magazzini, giacenze calcolate, movimenti di stock |
| 9 | 💰 Sconti | `#/sconti` | `sconti.js` | `/api/sconti` | Regole di sconto applicabili agli ordini |
| 10 | 👨‍💼 Agenti | `#/agenti` | `agenti.js` | `/api/agenti` | Agenti di vendita (associati agli ordini) |

### Sezione "Impostazioni" (`index.html:29-32`)

| # | Voce menu | Rotta | View JS | API principale | A cosa serve |
|---|---|---|---|---|---|
| 11 | 🏷️ Categorie | `#/categories` | `settings.js` | `/api/categories` | Categorie merceologiche degli articoli |
| 12 | 📑 Aliquote IVA | `#/iva` | `settings.js` | `/api/iva-rates` | Aliquote IVA (codice → percentuale) |
| 13 | ⚙️ Utenti | `#/users` | `settings.js` | `/api/users` | Utenti applicativi |

## Funzioni esposte solo via API (nessuna voce di menu dedicata)

Registrate in `index.php` ma senza schermata propria nel menu:

- `GET/POST/PUT/DELETE /api/movimenti` — movimenti di magazzino (usati dalla view Magazzino)
- `/api/note-credito` — note di credito (`NotaCreditoController`)
- `/api/pagamenti` — pagamenti fattura (`PagamentoController`)
- `/api/audit-log` — log di audit (`AuditController`)

## Note trasversali

- **Topbar**: ricerca globale (`#global-search`) e chip utente **hardcoded** "Michele Mondora / admin" (`index.html:48-54`) — nessun login reale.
- **Dipendenza esterna**: Chart.js caricato da `cdn.jsdelivr.net` (`index.html:9`) — la GUI non è self-contained offline.
- **CRUD uniforme**: ogni sezione (tranne Dashboard) espone la quintetto `index/show/create/update/destroy` via l'helper `$crud` in `index.php:91-97`.
