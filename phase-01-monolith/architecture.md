# MIC — Diagramma architetturale

## Componenti runtime (`docker-compose.yml`)

Tre container Docker:

| Container | Immagine | Porta host | Ruolo |
|---|---|---|---|
| `mic-app` | build locale (`Dockerfile`) | `8088→80` | nginx + PHP-FPM (un solo container, supervisord) |
| `mic-mysql` | `mysql:8.0` | `3306` | DB; schema+seed iniettati al primo boot |
| `mic-adminer` | `adminer:latest` | `8082→8080` | browser DB (server `mysql`, db `mic`, `root`/`root`) |

`mic-app` dipende da `mysql` con `condition: service_healthy` (healthcheck `mysqladmin ping`).

## Dentro `mic-app` (single image, `Dockerfile`)

PHP 8.2-FPM Alpine. **supervisord** (`Dockerfile:11-30`) tiene vivi due processi nello stesso container:
- **nginx** sulla :80 — serve statici, proxa il resto a PHP-FPM via TCP `127.0.0.1:9000`
- **php-fpm** — esegue `index.php`

Estensioni PHP: `pdo`, `pdo_mysql`. Nessun Composer (autoloader PSR fatto a mano in `index.php:34-40`).

## Flusso di una richiesta (browser → DB → browser)

```
Browser (SPA hash-routing)
   │  fetch /api/<risorsa>
   ▼
nginx :80  (nginx.conf)
   │  /css /js → file statici (try_files)
   │  tutto il resto → /index.php?$query_string  (fastcgi_pass php_fpm)
   ▼
index.php  (front controller, index.php:79)
   │  /api/* → handleApi()  ──► Router  (registra ~60 rotte, index.php:84-134)
   │  /        → public/index.html (shell SPA)
   ▼
Router::dispatch()  (Router.php:36)  — match regex pattern :id → [status, body]
   ▼
Controller  (es. ArticleController extends BaseController)
   │  toDto()      : business_data row → DTO "parlante"
   │  fromPayload(): payload API → colonne generiche amount_N/text_N
   ▼
Repository  (Repository.php)  — UNICO punto di accesso dati
   │  findByType / findById / create / update / delete
   │  relate / relationsFrom / relationsTo / rawAll / rawOne
   ▼
Database::get()  (Database.php)  — PDO singleton, retry 30× su cold start
   ▼
MySQL  (mic)  — 2 sole tabelle: business_data + business_relations
```

La risposta risale lo stesso percorso: il controller costruisce un DTO, `index.php:154-158`
serializza `[status, body]` in JSON (`{data}` o `{data, meta}`), nginx lo rimanda al browser.

## Punti architetturali chiave

- **Front controller unico** (`index.php`): un solo entrypoint, tutte le rotte registrate a mano a ogni richiesta.
- **Router minimale** (`Router.php`, 55 righe): pattern `:id` → regex, nessun middleware, nessun auth.
- **Repository generico** (`Repository.php`): tutto il dominio passa di qui; il significato delle colonne vive nei controller, non nel DB. **È il collo di bottiglia e il bersaglio dell'estrazione.**
- **Schema a 2 tabelle**: nessuna tabella per dominio. Vedi `coupling-map.md` e `worst-antipatterns.md`.
- **Stateless**: nessuna sessione, nessun login; l'utente in topbar è hardcoded.
