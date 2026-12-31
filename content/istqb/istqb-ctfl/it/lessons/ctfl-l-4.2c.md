---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: it
title: "Test di transizione di stato: diagrammi, tabelle di stato e criteri di copertura"
summary: "Modellare i cicli di vita con stati, eventi, guardie e azioni, tradurre diagrammi di stato in tabelle che rivelano transizioni non valide e confrontare copertura di tutti gli stati, transizioni valide (0-switch), tutte le transizioni e sequenze multi-switch."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Test Analysis]
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [black box testing, functional]
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [verification, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un rimborso duplicato causato da una transizione di stato non valida
Un negozio online modella gli ordini negli stati `Draft`, `Paid`, `Shipped` e `Delivered`, con l'azione `Cancel` disponibile prima della spedizione. Durante un timeout mobile, un cliente tocca **Cancel** due volte dopo che un addetto del magazzino ha contrassegnato il pacco come `Shipped`. Poiché l'API non ha mai bloccato `Cancel` nello stato `Shipped`, il sistema emette un rimborso completo mentre il pacco è già sul camion delle consegne. Il test di transizione di stato mappa sia i percorsi validi sia i salti vietati, così i bug del ciclo di vita emergono prima del rilascio.
:::

## Elementi dei modelli di transizione di stato (FL-4.2.4)

Molti componenti software si comportano diversamente in base alla **storia** e non solo all'input corrente. La stessa chiamata `cancel()` riesce per un ordine `Paid` e deve fallire per un ordine `Delivered`. Il **test di transizione di stato** modella questi comportamenti dipendenti dalla storia con quattro concetti fondamentali:

- **Stato**: condizione o modalità in cui il sistema resta in attesa di eventi, per esempio `Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`.
- **Evento**: causa esterna o interna che può avviare una transizione, per esempio `pay`, `ship`, `deliver`, `cancel`.
- **Condizione di guardia**: condizione booleana tra parentesi quadre (`[guard]`) che deve essere vera perché la transizione avvenga, per esempio `[payment approved]`, `[stock reserved]`.
- **Azione**: operazione svolta durante la transizione, scritta dopo una barra (`/action`), come `/charge card` o `/send receipt`.

La sintassi standard dell'etichetta di transizione unisce questi elementi:

```text
event [guard condition] / action
```

Le condizioni di guardia e le azioni sono facoltative: omettile se non esistono o non aggiungono valore all'obiettivo di test. Le transizioni sono cambiamenti **istantanei** da uno stato di origine a uno stato di destinazione.

### Percorso interattivo del ciclo di vita dell'ordine

Esamina le transizioni valide del ciclo di vita di un ordine e-commerce:

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Macchina a stati del ciclo di vita dell'ordine",
  "title": "Stati e transizioni validi di un ordine e-commerce",
  "caption": "Segui il modo in cui eventi, guardie e azioni conducono un ordine da Draft a Delivered o Cancelled.",
  "trademark": "ISTQB è un marchio registrato dell’International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata a ISTQB né approvata da ISTQB.",
  "nodes": [
    {"id": "draft", "label": "Bozza", "sub": "Carrello creato"},
    {"id": "paid", "label": "Pagato", "sub": "Fondi autorizzati"},
    {"id": "shipped", "label": "Spedito", "sub": "Affidato al corriere"},
    {"id": "delivered", "label": "Consegnato", "sub": "Ricezione confermata"},
    {"id": "cancelled", "label": "Annullato", "sub": "Ordine chiuso"}
  ],
  "steps": [
    {"label": "Bozza -> Pagato", "note": "Evento: submit_payment [card approved] / capture_funds. Sposta l'ordine da Draft a Paid e blocca i prezzi degli articoli.", "activeNodes": ["draft", "paid"]},
    {"label": "Pagato -> Spedito", "note": "Evento: dispatch [inventory picked] / notify_carrier. Dopo la spedizione non è più consentito l'annullamento standard da parte del cliente.", "activeNodes": ["paid", "shipped"]},
    {"label": "Spedito -> Consegnato", "note": "Evento: confirm_delivery / close_invoice. Completa il ciclo di evasione in avanti.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Bozza -> Annullato", "note": "Evento: cancel / release_cart. Le bozze non pagate abbandonate o ritirate terminano senza richiedere un rimborso.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Pagato -> Annullato", "note": "Evento: cancel [before pickup] / issue_refund. Se avviene prima della spedizione, annulla il pagamento e rimette a magazzino gli articoli.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## Diagrammi di stato e tabelle di stato

Un **diagramma di stato** offre agli stakeholder una panoramica visiva rapida dei percorsi validi. Il suo punto cieco è ciò che *non* disegna: le transizioni vietate sono facili da ignorare perché non appaiono come frecce.

Una **tabella di stato** è la rappresentazione tabellare equivalente. Le **righe** rappresentano gli stati correnti, le **colonne** gli eventi, incluse eventuali varianti di guardia, e le **celle** mostrano lo stato di destinazione e le azioni risultanti. In particolare, le **celle vuote rivelano esplicitamente transizioni non valide** da rifiutare o ignorare con una gestione appropriata.

| Stato corrente \ Evento | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Bozza** | Pagato / `capture_funds` | *(non valido)* | *(non valido)* | Annullato / `release_cart` |
| **Pagato** | *(non valido)* | Spedito / `notify_carrier` | *(non valido)* | Annullato / `issue_refund` |
| **Spedito** | *(non valido)* | *(non valido)* | Consegnato / `close_invoice` | *(non valido)* |
| **Consegnato** | *(non valido)* | *(non valido)* | *(non valido)* | *(non valido)* |
| **Annullato** | *(non valido)* | *(non valido)* | *(non valido)* | *(non valido)* |

La tabella di stato mostra subito il numero di casi:

- **Stati totali**: `5` (`Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`).
- **Transizioni valide**: `5` celle compilate (`Draft->Paid`, `Draft->Cancelled`, `Paid->Shipped`, `Paid->Cancelled`, `Shipped->Delivered`).
- **Transizioni non valide**: `15` celle vuote (`5 * 4 = 20` celle totali meno `5` transizioni valide).

Un caso di test costruito da un modello di stato è normalmente una **sequenza di eventi** che parte da uno stato iniziale e controlla gli stati e le azioni risultanti a ogni passo. Un caso di test esercita spesso più transizioni in sequenza: per esempio, `Draft -> Paid -> Shipped -> Delivered` copre 3 transizioni valide in un singolo flusso end-to-end.

:::warning Verifica una sola transizione non valida per caso di test
Quando controlli transizioni non valide, inserisci **un solo tentativo di evento non valido** in ogni caso di test. Se concatenassi due tentativi non validi e il primo causasse un crash o corrompesse l'ordine, potresti non sapere se il secondo controllo funziona. Isolare le transizioni non valide evita il **mascheramento dei difetti**, in cui un difetto ne nasconde un altro.
:::

## Confronto tra criteri di copertura

CTFL v4.0 si concentra su tre criteri formali ordinati dal più debole al più forte:

| Criterio di copertura | Elementi di copertura | Formula | Forza e uso tipico |
|---|---|---|---|
| **Copertura di tutti gli stati** | Ogni stato distinto | `(States visited / Total states) * 100` | **Più debole**: può visitare tutti gli stati saltando frecce valide |
| **Copertura delle transizioni valide** *(0-switch)* | Ogni singola transizione valida | `(Valid transitions exercised / Total valid transitions) * 100` | **Più usata**: garantisce il 100% di copertura degli stati |
| **Copertura di tutte le transizioni** | Ogni cella della tabella di stato, valida e non valida | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **Più forte delle tre**: garantisce copertura di tutti gli stati e delle transizioni valide; riferimento per software critico per la missione o la sicurezza |

### Calcolo svolto della copertura sulla tabella degli ordini

Supponiamo che un team esegua **due** casi di test che iniziano da `Draft`:

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery` (visita `Draft`, `Paid`, `Shipped`, `Delivered`; copre 3 transizioni valide).
- **TC2**: `cancel` (visita `Draft`, `Cancelled`; copre 1 transizione valida: `Draft->Cancelled`).

Misuriamo ogni criterio:

1. **Copertura di tutti gli stati**: visita `{Draft, Paid, Shipped, Delivered, Cancelled}` = `5 / 5 * 100 = 100%`.
2. **Copertura delle transizioni valide (0-switch)**: copre `4` transizioni valide su `5` (manca `Paid->Cancelled`). Copertura = `4 / 5 * 100 = 80%`.
3. **Copertura di tutte le transizioni**: copre `4` valide e `0` non valide = `4 / 20 * 100 = 20%`.

Per portare al **100% la copertura delle transizioni valide**, aggiungi **TC3**: `submit_payment` -> `cancel` (`Draft->Paid->Cancelled`), che esercita la transizione mancante `Paid->Cancelled`. Con TC3 si raggiungono `5 / 5 = 100%` delle transizioni valide e `5 / 20 = 25%` di tutte le transizioni. Per il **100% di tutte le transizioni** occorre tentare anche ciascuna delle 15 celle vuote, in genere con un caso negativo isolato per cella, verificando il messaggio di errore e che l'ordine resti nello stato precedente.

:::predict Perché la copertura 0-switch delle transizioni valide è strettamente più forte della copertura di tutti gli stati?
Ogni transizione valida entra o esce da stati. Per ottenere il 100% delle transizioni valide in un modello connesso, i test devono percorrere ogni freccia e quindi visitare ogni stato almeno una volta. Il contrario non vale: come mostra TC1 + TC2, sono stati visitati tutti e 5 gli stati, ma il percorso di rimborso cruciale `Paid->Cancelled` non è stato testato.
:::

### Oltre 0-switch: nota breve sulle sequenze 1-switch

Nella letteratura più ampia sui test, oltre i tre criteri fondamentali CTFL v4.0, **0-switch** indica il test di singole transizioni valide (`A -> B`), mentre **1-switch** verifica **coppie di transizioni consecutive** valide (`A -> B -> C`). Le sequenze 1-switch rilevano difetti sottili di stato residuo, per esempio quando un ordine passa da `Draft -> Paid -> Cancelled` senza cancellare un flag coupon prima di un nuovo checkout. Per l'esame CTFL v4.0, ricorda che **copertura delle transizioni valide equivale a copertura 0-switch** e concentra i calcoli sui tre criteri del syllabus: tutti gli stati, transizioni valide e tutte le transizioni.

## Suggerimento pratico: attenzione alle frecce duplicate dipendenti da guardie

Quando due transizioni condividono lo stesso stato di origine e lo stesso nome di evento ma hanno **guardie mutuamente esclusive**, per esempio `submit_payment [card valid]` -> `Paid` e `submit_payment [card declined]` -> `PaymentFailed`, considerale **due transizioni valide distinte** sia nel diagramma sia nella tabella. Separa le intestazioni di colonna o elenca esplicitamente ogni condizione di guardia, così nessun ramo sparisce dal conteggio della copertura.

:::exam-lens Verifiche d'esame CTFL v4.0 per FL-4.2.4
- Memorizza la sintassi standard: **`event [guard] / action`**.
- I **diagrammi di stato** nascondono visivamente le transizioni non valide; le **tabelle di stato** le mostrano esplicitamente nelle celle vuote.
- **Evita il mascheramento dei difetti** verificando **una transizione non valida per caso di test**, senza concatenare salti non validi.
- Ricorda la gerarchia: **100% di tutte le transizioni** implica **100% delle transizioni valide (0-switch)**, che implica **100% di tutti gli stati**.
- Verifica se il quesito chiede il numero minimo di **casi di test** (sequenze di eventi dallo stato iniziale) o il numero totale di **elementi di copertura** (stati o transizioni).
:::
