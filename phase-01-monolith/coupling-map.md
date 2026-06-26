# MIC — Coupling map

## Come sono *davvero* stoccati i dati

**Due tabelle per tutto** (`database/schema.sql`):

### `business_data` — 1 tabella, 19 `record_type`
Colonne generiche; il significato dipende dal `record_type` e vive nel `toDto()`/`fromPayload()` del controller, **non** nello schema.

Esempio `articolo` (`ArticleController.php:20-55`):
`code`=SKU, `name`=nome, `amount_1`=prezzo_listino, `amount_2`=qta_minima, `text_1`=categoria, `text_2`=codice IVA, `payload_json`={unita, peso_kg}.

Distribuzione reale nel seed (per volume):

| record_type | righe | record_type | righe |
|---|---|---|---|
| listino | 1045 | utente | 208 |
| voce_listino | 1000 | movimento | 200 |
| ordine | 547 | audit_log | 200 |
| riga_ordine | 418 | cliente | 166 |
| articolo | 239 | fattura | 106 |
| contatto | 100 | magazzino | 36 (+17 "Magazzino"!) |
| pagamento | 50 | fornitore | 34 |
| sconto | 10 | categoria | 8 |
| agente | 7 | nota_credito | 6 |
| aliquota_iva | 5 | | |

### `business_relations` — 1 tabella, tutte le relazioni N-N e 1-N
`source_id`, `target_id`, `relation_type` (stringa), `amount`, `metadata`. **Nessuna foreign key reale** verso business_data: i riferimenti sono "soft", validati solo dal codice PHP.

Relazioni nel seed:

| relation_type | n | source → target |
|---|---|---|
| voce_di_listino | 1000 | voce → listino |
| articolo_di_voce | 1000 | voce → articolo |
| articolo_in_riga_ordine | 418 | riga → articolo |
| iva_di_riga | 418 | riga → aliquota_iva |
| movimento_in_magazzino | 200 | movimento → magazzino |
| movimento_di_articolo | 200 | movimento → articolo |
| categoria_di_articolo | 200 | articolo → categoria |
| cliente_di_ordine | 100 | ordine → cliente |
| listino_di_ordine | 100 | ordine → listino |
| fattura_di_ordine / cliente_di_fattura | 80 / 80 | fattura → ordine / cliente |
| agente_di_ordine | 68 | ordine → agente |
| pagamento_di_fattura | 50 | pagamento → fattura |
| sconto_su_ordine | 15 | ordine → sconto |
| nota_credito_di_fattura | 6 | nota → fattura |

C'è anche un riferimento **polimorfico** diretto via colonne: `riga_ordine` punta all'ordine con `parent_type='ordine' + parent_id` (`OrderController.php:88-91`), non via business_relations.

## Chi legge/scrive i dati di chi (couplings di dominio)

```
                 ┌─────────── CATALOGO ───────────┐
   categoria ◄── articolo ──► aliquota_iva (via codice text_2 + iva_di_riga)
                    ▲   ▲
       voce_listino─┘   │ articolo_di_voce
       (listino)        │
                        │ articolo_in_riga_ordine
   VENDITA:  cliente ◄─ ordine ─► listino, agente, sconto
                          │ parent_id
                       riga_ordine ──► articolo + aliquota_iva
                          │
   FISCALE:  fattura ─► ordine + cliente ;  pagamento ─► fattura ; nota_credito ─► fattura
                        │
   WAREHOUSE: movimento ─► articolo + magazzino   (giacenza = SUM(movimento.amount))
```

### Couplings che un'estrazione dovrebbe rompere

1. **Warehouse → Catalogo (il più importante).**
   La giacenza non esiste come dato: si **calcola** sommando i `movimento` per articolo/magazzino con un join a 4 vie tra le due tabelle generiche (`MagazzinoController.php:48-62`). Un `movimento` è legato all'articolo via `movimento_di_articolo` e al magazzino via `movimento_in_magazzino` (`MovimentoController.php:68-70`). Estrarre il **Warehouse BC** significa: decidere chi possiede `articolo` (anche Vendita/Catalogo lo legge) e materializzare lo stock invece di ricalcolarlo via la tabella relazioni condivisa.

2. **Vendita ↔ Catalogo, dentro la riga ordine.**
   `addRiga` (`OrderController.php:121-176`) legge il prezzo dell'articolo (`articolo->amount1`), risolve l'aliquota IVA per **codice stringa** (`text_2` → lookup `aliquota_iva`), calcola imponibile/IVA/totale e li **denormalizza** nel `payload_json` della riga. I totali ordine sono ricalcolati in PHP (`recalcOrdine`, `OrderController.php:178-199`). La logica di prezzo/IVA è incollata tra ordine e articolo.

3. **Fiscale → Vendita.**
   `fattura` è legata a `ordine` (`fattura_di_ordine`) e duplica cliente (`cliente_di_fattura`) e i totali imponibile/iva/totale dell'ordine. Pagamenti e note di credito pendono dalla fattura. Estrarre Vendita o Fiscale richiede di spezzare questi riferimenti soft.

4. **Tutto → `Repository` (coupling strutturale).**
   Ogni dominio passa dallo **stesso** `Repository` sulle **stesse** 2 tabelle. Non c'è confine fisico tra domini: il confine esiste solo come convenzione (`record_type` + `relation_type`) nel codice PHP. Questo è il coupling che lo Strangler Fig deve tagliare per primo.

## Risposta alla domanda di uscita
*Se estraiamo un pezzo per primo (Warehouse), quale dipendenza dobbiamo gestire?* → La dipendenza **Warehouse → Articolo**: il magazzino non possiede l'articolo ma lo referenzia, e la giacenza è derivata dai movimenti via la tabella relazioni condivisa. Va decisa la ownership dell'articolo e materializzato lo stock nel nuovo servizio.
