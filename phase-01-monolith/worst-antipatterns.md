# MIC — Top 3 antipattern

## 1. God table / EAV: tutto il dominio in 2 tabelle generiche

**Cos'è.** 19 tipi di entità (cliente, articolo, ordine, fattura, movimento, …) vivono nella stessa `business_data`, distinti solo da `record_type`; le colonne sono anonime (`amount_1..4`, `text_1..5`, `date_1..3`, `payload_json`). Tutte le relazioni stanno in `business_relations`, distinte da una stringa `relation_type` (`database/schema.sql`). Il significato dei campi non è nello schema ma nei `toDto()`/`fromPayload()` dei controller (es. `ArticleController.php:20-55`).

**Perché fa male.**
- Lo schema **non documenta nulla**: per sapere cosa contiene `amount_2` devi leggere il PHP.
- **Zero vincoli DB**: niente foreign key, niente NOT NULL di dominio, niente CHECK. Le invarianti dipendono interamente dal codice; un bug o uno script che scrive a mano corrompe i dati senza che il DB protesti.
- **Tipi mescolati e indici generici**: stesse colonne/indici per 19 entità → query meno selettive, impossibile ottimizzare per un dominio.

**Costo di conviverci.** Ogni feature nuova rischia di rompere un dominio diverso (stesse colonne, stesso repository). Onboarding lento (la conoscenza è solo nel codice). È esattamente la ragione per cui serve lo Strangler Fig: nessun confine fisico da cui partire, vanno ricostruiti.

## 2. Stock derivato a runtime invece che materializzato (Warehouse)

**Cos'è.** La giacenza di magazzino non è un dato persistito: si **ricalcola a ogni lettura** sommando i `movimento` con un join a 4 vie tra `business_data` e `business_relations` (`MagazzinoController.php:48-62`). Anche i totali ordine vengono ricalcolati in PHP e denormalizzati nel `payload_json` della riga (`OrderController.php:135-199`).

**Perché fa male.**
- **Performance**: ogni `GET /giacenze` fa un join multiplo sulle tabelle generiche più grandi (1000+ `voce_listino`, 547 `ordine`…), senza una tabella di stock indicizzata.
- **Nessuna fonte di verità per lo stock**: non esiste un saldo autorevole, niente lock/transazioni sullo stock → race condition possibili su prenotazioni/scarichi concorrenti.
- **Logica di calcolo duplicata** tra magazzino, riga ordine e fattura: facile divergere.

**Costo di conviverci.** Lo stock corretto dipende dall'integrità di *tutti* i movimenti e di *tutte* le relazioni soft; un movimento orfano falsa la giacenza in silenzio. Questo è proprio ciò che il **Warehouse BC** in Go materializzerà (Article + InventoryLevel con `reserved ≤ quantity`).

## 3. Repository unico + riferimenti soft senza integrità referenziale

**Cos'è.** Un solo `Repository` media l'accesso di ogni dominio alle stesse 2 tabelle (`Repository.php`). Le relazioni sono `source_id`/`target_id` in `business_relations` **senza foreign key**; le `riga_ordine` puntano all'ordine con `parent_type`/`parent_id` polimorfici. La `delete()` deve ripulire a mano le relazioni perché il DB non fa cascade (`Repository.php:165-172`).

**Perché fa male.**
- **Nessun confine tra domini**: il confine è solo una convenzione di stringhe nel PHP. Qualunque controller può leggere/scrivere qualunque `record_type`.
- **Integrità a carico dell'app**: id orfani, relazioni pendenti e incoerenze non vengono impedite dal DB. Prova concreta nel seed: il `record_type` esiste sia come `magazzino` (36) sia come `Magazzino` (17) — **stessa entità, due valori**, nessun vincolo che lo impedisca.
- **Accoppiamento totale**: ogni cambiamento al repository o allo schema impatta tutti i domini insieme.

**Costo di conviverci.** Impossibile evolvere o scalare un dominio in isolamento; ogni refactor è cross-dominio e ad alto rischio. È il coupling strutturale che lo Strangler Fig taglia per primo, estraendo un BC alla volta dietro una facade.

---

### Sintesi (domande di uscita)
- *Scelta di design che rende MIC più difficile da cambiare in sicurezza* → lo **schema a 2 tabelle generiche senza vincoli** (#1): nessun confine fisico, invarianti solo nel codice. Rimedio: estrarre BC con schema proprio e vincoli reali (Strangler Fig).
- *Domini funzionali presenti* → Catalogo, Anagrafiche, Vendita, **Logistica/Warehouse**, Fiscale, Sistema — tutti convivono nelle stesse 2 tabelle e nello stesso repository.
