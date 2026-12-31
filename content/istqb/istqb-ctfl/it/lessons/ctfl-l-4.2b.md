---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: it
title: "Test delle tabelle decisionali: tabelle complete, ridotte, a ingresso limitato e a ingresso esteso"
summary: "Modellare regole aziendali complesse con più condizioni tramite tabelle decisionali a ingresso limitato ed esteso, eliminare regole impossibili, ridurre colonne ridondanti, calcolare la copertura delle regole fattibili e fare pratica con un valutatore interattivo delle policy di checkout."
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [validation, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Una collisione silenziosa tra promozioni durante il checkout festivo
Un team e-commerce definisce tre promozioni distinte: i membri fedeltà ricevono il 10% di sconto, gli ordini da `$100` in su hanno diritto alla spedizione gratuita e gli articoli in saldo lampo non possono essere combinati con gli sconti per membri. Nessuno riunisce le tre regole in un unico punto. Nel fine settimana del lancio, un membro acquista `$120` di elettronica in saldo lampo e riceve sia lo sconto vietato sia la spedizione express gratuita. I margini si riducono finché l'ufficio finanziario blocca le promozioni. Le tabelle decisionali trasformano regole testuali intricate in una matrice non ambigua che rivela ogni combinazione mancante o in conflitto.
:::

## Quando usare il test delle tabelle decisionali (FL-4.2.3)

Il partizionamento di equivalenza e l'analisi dei valori limite sono efficaci su singoli campi e intervalli. Il software aziendale, però, combina spesso **più condizioni interagenti** per decidere quali azioni eseguire. Il **test delle tabelle decisionali** è una tecnica black-box progettata proprio per requisiti in cui gli esiti dipendono da combinazioni di condizioni.

Ogni tabella decisionale organizza la logica in righe e colonne:

- **Righe superiori (condizioni)**: input, flag o predicati aziendali valutati prima di agire.
- **Righe inferiori (azioni)**: output, calcoli, autorizzazioni o aggiornamenti di stato risultanti.
- **Colonne (regole decisionali)**: ogni colonna definisce una combinazione unica di valori delle condizioni associata alle azioni esatte da eseguire.

Le tabelle decisionali sono anche un potente **controllo statico** durante l'analisi dei requisiti: celle di azione vuote rivelano omissioni, regole duplicate con output diversi evidenziano contraddizioni e colonne impossibili rivelano formulazioni poco curate.

### Notazione standard delle tabelle CTFL v4.0

| Sezione | Simbolo | Significato |
|---|---|---|
| **Condizione** | `T` | La condizione è vera, cioè soddisfatta |
| **Condizione** | `F` | La condizione è falsa, cioè non soddisfatta |
| **Condizione** | `-` | **Irrilevante**: il valore non influenza l'esito dell'azione |
| **Condizione** | `N/A` | **Impossibile**: la condizione non può essere vera o applicarsi logicamente alla regola |
| **Azione** | `X` | L'azione deve essere eseguita |
| **Azione** | *(vuota)* | L'azione **non** deve essere eseguita |

I team possono adottare simboli personalizzati, per esempio `Y`/`N` o `Yes`/`No`, purché la legenda sia chiara.

## Tabelle decisionali a ingresso limitato e a ingresso esteso

Le tabelle decisionali hanno due forme strutturali, in base al fatto che le righe contengano flag esclusivamente booleani o categorie con più valori:

| Caratteristica | Tabella a ingresso limitato | Tabella a ingresso esteso |
|---|---|---|
| **Valori delle condizioni** | Solo booleani (`T`, `F`, oltre a `-` o `N/A`) | Più valori (intervalli, partizioni, codici distinti come `Gold`, `Silver`, `Guest`) |
| **Valori delle azioni** | Solo booleani (`X` o vuoto) | Più valori (per esempio percentuali di sconto `0%`, `10%`, `20%`, o tariffe `Standard`, `Express`) |
| **Numero di regole nella tabella completa** | `2^n` per `n` condizioni booleane | Prodotto del numero di valori (`k1 * k2 * ... * kn`) |
| **Uso più adatto** | Flag binari di policy, controlli di idoneità, verifiche di accesso | Prezzi a livelli, fasce fiscali, matrici di spedizione |

Per esempio, una tabella di spedizione **a ingresso esteso** può codificare una sola riga `Order total` con valori `< $50`, `$50 to $99`, `>= $100` invece di tre righe booleane separate. Le tabelle estese restano compatte quando gli input rappresentano partizioni di equivalenza chiare.

## Esempio svolto: tabella decisionale completa e ridotta

Considera una regola di checkout e-commerce con **tre condizioni booleane** (`n = 3`), che produce `2^3 = 8` colonne in una **tabella decisionale completa, non ridotta**:

- **C1**: il cliente è un **membro fedeltà**?
- **C2**: l'ordine contiene un **articolo pericoloso o sovradimensionato**?
- **C3**: il subtotale dell'ordine è **`>= $100`**?

Regole aziendali:
1. Gli articoli pericolosi o sovradimensionati **non** ricevono mai spedizione gratuita o sconti express. Si applica la tariffa di spedizione; lo sconto fedeltà del 10% resta valido per i membri idonei.
2. Gli ordini non pericolosi **>= $100** ricevono la **spedizione gratuita**.
3. I membri fedeltà ricevono il **10% di sconto** indipendentemente dal subtotale.

### Tabella decisionale completa a ingresso limitato (8 regole)

| Condizione / Azione | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: Membro fedeltà?** | T | T | T | T | F | F | F | F |
| **C2: Articolo pericoloso/sovradimensionato?** | T | T | F | F | T | T | F | F |
| **C3: Subtotale >= $100?** | T | F | T | F | T | F | T | F |
| **A1: Applica sconto del 10%** | X | X | X | X | | | | |
| **A2: Concedi spedizione gratuita** | | | X | | | | X | |
| **A3: Addebita spedizione standard** | X | X | | X | X | X | | X |

Osserva le coppie di colonne con esiti identici:

- **R1 e R2** applicano entrambe `A1` e `A3` indipendentemente da C3 (`T` o `F`). Si uniscono in una regola con `C3 = -`.
- **R5 e R6** applicano entrambe solo `A3` indipendentemente da C3 (`T` o `F`). Si uniscono in una regola con `C3 = -`.

### Tabella decisionale ridotta (6 regole)

| Condizione / Azione | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1: Membro fedeltà?** | T | T | T | F | F | F |
| **C2: Articolo pericoloso/sovradimensionato?** | T | F | F | T | F | F |
| **C3: Subtotale >= $100?** | `-` | T | F | `-` | T | F |
| **A1: Applica sconto del 10%** | X | X | X | | | |
| **A2: Concedi spedizione gratuita** | | X | | | X | |
| **A3: Addebita spedizione standard** | X | | X | X | | X |

Unire le colonne in cui una condizione non influenza l'esito riduce i casi di test da **8 a 6** senza perdere completezza logica. Gli algoritmi formali di minimizzazione algebrica non rientrano nel syllabus CTFL v4.0; all'esame si uniscono visivamente le coppie ovvie.

### Gestire combinazioni impossibili

Supponiamo di aggiungere una regola di dominio a una **diversa** funzionalità di checkout: *"Un account ospite non può avere un livello fedeltà"*. Se C1 è `Utente autenticato?` e C2 è `Livello fedeltà attivo?`, la combinazione `(C1 = F, C2 = T)` è **logicamente impossibile**, cioè una regola **non fattibile**.

- Segna la cella della condizione impossibile con `N/A` oppure **elimina l'intera colonna** quando crei la suite eseguibile.
- Le colonne impossibili **vanno escluse dal denominatore della copertura**, perché nessun input di test valido può esercitarle.

:::predict Una tabella di policy inizia con 4 condizioni booleane (`2^4 = 16` colonne complete). L'analisi rivela che 4 colonne sono logicamente impossibili. Qual è la copertura se la suite esegue 9 colonne fattibili distinte?
Nel denominatore si contano **solo le colonne fattibili**: `16-4 = 12`. Quindi la copertura è `9 / 12 * 100 = 75%`, non `9 / 16 = 56.25%`.
:::

## Calcolo della copertura e crescita esponenziale

Nel test delle tabelle decisionali, gli **elementi di copertura** sono le colonne con combinazioni di condizioni **fattibili**:

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

Il **100% di copertura** richiede almeno un caso di test per ogni colonna fattibile, nella tabella completa fattibile o nella sua versione ridotta correttamente.

Un limite pratico da considerare è la crescita **esponenziale** della tabella completa rispetto al numero di condizioni booleane (`2^n`).

| Condizioni booleane (`n`) | Colonne della tabella completa (`2^n`) | Mitigazione pratica |
|---|---|---|
| 3 | 8 | Verificare direttamente tutte le colonne fattibili |
| 4 | 16 | Eliminare regole impossibili e ridurre condizioni irrilevanti |
| 6 | 64 | Ridurre con decisione e dare priorità alle regole a rischio elevato |
| 10 | 1,024 | Separare tabelle indipendenti più piccole o applicare una selezione basata sul rischio |

Suddividere una tabella enorme in tabelle più piccole e coerenti, per esempio separando prezzi e spedizioni, mantiene realistica la manutenzione dei test preservando una buona copertura.

## Laboratorio interattivo: valutare le regole di sconto e spedizione del checkout

Usa il valutatore di policy qui sotto per simulare come regole aziendali interagenti producano decisioni **ALLOW** o **DENY**. La valutazione **deny-overrides** fa sì che una regola esplicita `DENY` abilitata prevalga su una regola `ALLOW`; le richieste senza corrispondenze ricevono per impostazione predefinita un `DENY` implicito. Attiva o disattiva le caselle affinché ogni richiesta di checkout corrisponda all'esito atteso.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Valutatore delle regole decisionali di sconto e spedizione del checkout",
  "prompt": "Configura le regole affinché i membri fedeltà ricevano sconti e spedizione gratuita sugli ordini standard, gli ordini grandi degli ospiti ottengano spedizione gratuita e gli articoli pericolosi e gli sconti fedeltà agli ospiti restino bloccati.",
  "trademark": "ISTQB è un marchio registrato dell’International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata a ISTQB né approvata da ISTQB.",
  "rules": [
    {"id": "r1-member-discount", "effect": "ALLOW", "subject": "loyalty_member", "action": "apply:Discount10", "resource": "Cart*", "enabled": true},
    {"id": "r2-member-free-ship", "effect": "ALLOW", "subject": "loyalty_member", "action": "ship:FreeStandard", "resource": "CartStandard", "enabled": false},
    {"id": "r3-guest-large-free-ship", "effect": "ALLOW", "subject": "guest_over100", "action": "ship:FreeStandard", "resource": "CartStandard", "enabled": false},
    {"id": "r4-block-hazardous-free", "effect": "DENY", "subject": "*", "action": "ship:FreeStandard", "resource": "CartHazardous", "enabled": false},
    {"id": "r5-legacy-guest-discount", "effect": "ALLOW", "subject": "guest_over100", "action": "apply:Discount10", "resource": "Cart*", "enabled": true}
  ],
  "requests": [
    {"label": "Un membro fedeltà acquista un carrello standard (sconto 10%)", "subject": "loyalty_member", "action": "apply:Discount10", "resource": "CartStandard", "expect": "ALLOW", "explain": "La regola fedeltà r1 attiva concede lo sconto del 10% al membro."},
    {"label": "Un membro fedeltà spedisce un carrello standard >= $100 (spedizione gratuita)", "subject": "loyalty_member", "action": "ship:FreeStandard", "resource": "CartStandard", "expect": "ALLOW", "explain": "Abilita r2 per concedere la spedizione standard gratuita agli ordini fedeltà idonei."},
    {"label": "Un ospite acquista un carrello standard >= $100 (spedizione gratuita)", "subject": "guest_over100", "action": "ship:FreeStandard", "resource": "CartStandard", "expect": "ALLOW", "explain": "Abilita r3 per concedere la spedizione standard gratuita ai carrelli ospite idonei."},
    {"label": "Un membro fedeltà richiede la spedizione gratuita per un carrello pericoloso", "subject": "loyalty_member", "action": "ship:FreeStandard", "resource": "CartHazardous", "expect": "DENY", "explain": "Abilita r4: la regola esplicita DENY prevale sui vantaggi di spedizione per gli articoli pericolosi."},
    {"label": "Un ospite richiede lo sconto fedeltà del 10% su un carrello standard", "subject": "guest_over100", "action": "apply:Discount10", "resource": "CartStandard", "expect": "DENY", "explain": "Disabilita la regola legacy configurata erroneamente r5, così gli ospiti non possono ottenere sconti riservati ai membri."}
  ]
}
```

Una regola esplicita `DENY` per carrelli pericolosi blocca chiaramente la spedizione gratuita anche quando una regola `ALLOW` corrisponde al livello del cliente. È il modo in cui i motori di policy reali rappresentano le eccezioni nelle tabelle decisionali ridotte.

:::warning Non ridurre regole con effetti collaterali diversi
Prima di unire due colonne, verifica che **ogni singola riga di azione** corrisponda, inclusi registrazione, notifiche di audit e messaggi di errore. Unire colonne con lo stesso valore di ritorno principale ma un avviso e-mail diverso nasconde silenziosamente un difetto.
:::

:::exam-lens Insidie delle tabelle decisionali nel CTFL v4.0 FL-4.2.3
- La dimensione della tabella completa con `n` condizioni booleane è **`2^n`**. Ricontrolla i calcoli prima di sottrarre le colonne impossibili.
- **Escludi le regole impossibili** dal denominatore della copertura e verifica se una regola ridotta `-` rappresenta due colonne unite quando associ i casi di test alle regole.
- Distingui l'ingresso **limitato** (`T`/`F`, `X`/vuoto) da quello **esteso** (partizioni multi-valore, intervalli o esiti nominati).
- Ricorda che le tabelle decisionali eccellono nel **trovare lacune e contraddizioni nei requisiti** e sono utili sia nelle revisioni statiche sia nella progettazione dinamica dei test.
:::
