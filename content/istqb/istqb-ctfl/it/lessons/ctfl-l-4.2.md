---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: it
title: "Partizionamento di equivalenza e analisi dei valori limite (2 e 3 valori)"
summary: "Suddividere input e output in classi di equivalenza disgiunte, calcolare la copertura EP e Each Choice e derivare test BVA a 2 e 3 valori con calcoli svolti della copertura."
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
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest unit testing framework (Python Docs)"
    checked: '2026-12-30'
    expect: [test case, test suite]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un bug di un'unità nel valore minimo di un ordine
Un servizio di checkout retail concede uno sconto fedeltà del 10% per totali interi dell'ordine da `$10` a `$50`, inclusi. Gli ordini inferiori a `$10` non ricevono sconti e quelli superiori a `$50` accedono a un livello diverso. Uno sviluppatore scrive per errore `if total < 50:` invece di `if total <= 50:`. Un rapido test smoke con `$25` passa, ma ogni cliente che ordina esattamente `$50` riceve il livello sbagliato. Il partizionamento di equivalenza raggruppa sistematicamente gli intervalli e l'analisi dei valori limite punta ai bordi dove si nascondono i bug di un'unità.
:::

## Fondamenti del partizionamento di equivalenza (FL-4.2.1)

Il **partizionamento di equivalenza (EP)** divide i dati in sottoinsiemi detti **partizioni di equivalenza**, ipotizzando che l'oggetto di test tratti nello stesso modo ogni elemento di una partizione. Se un valore rappresentativo rivela un difetto, un altro valore della stessa partizione dovrebbe rivelare lo stesso difetto. Testare un valore per partizione offre quindi un'ampia copertura con poche ripetizioni.

Le partizioni possono descrivere quasi ogni elemento di dati: input e output utente, parametri di configurazione, stati interni, intervalli temporali o campi API. Possono essere:

- **Continue o discrete** (intervalli di temperatura rispetto a quantità intere)
- **Ordinate o non ordinate** (età numeriche rispetto a codici di pagamento come `CARD`, `BANK`, `CASH`)
- **Finite o infinite** (codici di stato HTTP validi rispetto a tutti gli interi maggiori di `100`)

Due regole matematiche governano le partizioni valide: devono essere **non vuote** e **non sovrapporsi mai**. Ogni valore del dominio appartiene esattamente a una partizione.

### Partizioni valide e non valide

- Le **partizioni valide** contengono valori che la specifica prevede che il software accetti ed elabori normalmente.
- Le **partizioni non valide** contengono valori da rifiutare, ignorare o gestire tramite percorsi di errore, oppure valori per i quali la specifica non definisce alcuna elaborazione. I team dovrebbero accordarsi esplicitamente sulla definizione di valido e non valido per ogni funzionalità: un'organizzazione potrebbe considerare zero non valido per un campo quantità, mentre un'altra potrebbe trattarlo come comando valido per svuotare il carrello.

### Esempio EP svolto: quantità intera dell'ordine (da 1 a 100)

Supponiamo che un'API di magazzino accetti un intero `quantity` da `1` a `100`, inclusi. Gli ordini da `1` a `10` pagano la spedizione standard, quelli da `11` a `100` ricevono la tariffa per quantità maggiori e i valori fuori da `1..100` vengono rifiutati.

| ID partizione | Intervallo / valori | Validità | Comportamento atteso | Valore rappresentativo di esempio |
|---|---|---|---|---|
| **P1** | `< 1` (per esempio `0`, `-5`) | Non valida | Restituire `400 Bad Request` | `0` |
| **P2** | Da `1` a `10` | Valida | Accettare con spedizione standard | `5` |
| **P3** | Da `11` a `100` | Valida | Accettare con spedizione per quantità maggiori | `42` |
| **P4** | `> 100` (per esempio `101`, `500`) | Non valida | Restituire `400 Bad Request` | `150` |

Mantieni separate le **partizioni non valide**, invece di riunire `< 1` e `> 100` in un'unica classe generica. Testare solo `0` non confermerebbe che esiste il controllo di rifiuto superiore.

### Misurare la copertura EP e Each Choice

Nell'EP, ogni partizione identificata, valida o non valida, è un **elemento di copertura**:

```text
EP Coverage (%) = (Number of exercised partitions / Total number of identified partitions) * 100
```

Se una suite esegue `5` e `42` della tabella precedente, copre P2 e P3 ma salta P1 e P4. La copertura EP è `2 / 4 * 100 = 50%`. Per raggiungere il **100% di copertura EP**, occorre esercitare almeno una volta ogni partizione valida e non valida.

Quando una funzionalità ha **più parametri indipendenti**, per esempio `quantity` con 4 partizioni e `region` con 3, il criterio combinato più semplice è la **copertura Each Choice**. Ogni partizione di ogni parametro deve comparire in almeno un caso di test. Nell'esempio bastano **4 casi di test** per ottenere il 100% Each Choice, ripetendo un valore di regione nel quarto caso, invece di provare tutte le `4 * 3 = 12` coppie. Each Choice **non** verifica le combinazioni dei parametri: se le interazioni comportano rischi, usa tabelle decisionali o approcci pairwise.

:::predict Un modulo di prenotazione accetta un numero di passeggeri da 1 a 6, inclusi e interi, e la classe `Economy`, `Business` o `First`. Quanti casi di test **minimi** raggiungono il 100% Each Choice includendo conteggi di passeggeri validi e non validi?
Il numero di passeggeri ha **3 partizioni**: non valida inferiore (`< 1`), valida (`1..6`) e non valida superiore (`> 6`). La classe del posto ha **3 partizioni valide** (più una non valida se sono possibili codici errati). Ignorando una classe non valida, bastano **3 casi di test** per coprire in parallelo le tre partizioni del numero di passeggeri e le tre classi, per esempio `(0, Economy)`, `(3, Business)` e `(8, First)`. Nella pratica, evita di combinare due input non validi nello stesso test se il primo controllo può mascherare il secondo.
:::

## Analisi dei valori limite (FL-4.2.2)

L'**analisi dei valori limite (BVA)** concentra i dati di test sui bordi delle partizioni di equivalenza. Gli sviluppatori spesso sbagliano gli operatori relazionali (`<` invece di `<=`, `>` invece di `>=`), commettono errori di un'unità negli indici o omettono del tutto i controlli sui confini.

La BVA si applica **solo alle partizioni ordinate**, cioè quando gli elementi seguono una sequenza significativa e ogni valore compreso tra due elementi della partizione appartiene anch'esso alla partizione. Puoi applicarla a totali numerici, età, lunghezze di stringa e date, ma **non** a insiemi non ordinati come codici paese o colori.

### BVA a 2 valori e BVA a 3 valori

CTFL v4.0 definisce due varianti BVA, diverse per gli elementi di copertura associati a ciascun confine:

| Aspetto | BVA a 2 valori | BVA a 3 valori |
|---|---|---|
| **Elementi di copertura per confine** | **2 elementi**: il valore limite e il suo **vicino più prossimo** nella partizione adiacente | **3 elementi**: il limite e i **due vicini** immediati, uno interno e uno esterno |
| **Include elementi lontani dal limite?** | No, ogni elemento è sul bordo di una partizione | Sì, include un vicino interno accanto a ogni limite |
| **Rigore** | Standard, meno test | Maggiore, rileva modifiche relazionali che la BVA a 2 valori non rileva |
| **Formula di copertura** | `(Exercised 2-value items / Total 2-value items) * 100` | `(Exercised 3-value items / Total 3-value items) * 100` |

### Calcolo svolto: intervallo intero `[10, 50]`

Considera una soglia intera per un codice promozionale: i valori `< 10` non sono validi o idonei, quelli da `10` a `50` inclusi sono idonei e quelli `> 50` non appartengono al livello promozionale. Il limite minimo della partizione valida è `10` e quello massimo è `50`.

Elenchiamo con attenzione tutti gli elementi di copertura:

| Punto limite | Elementi BVA a 2 valori | Elementi BVA a 3 valori |
|---|---|---|
| Bordo inferiore (`10`, adiacente non valido `9`) | `9`, `10` | `9`, `10`, `11` |
| Bordo superiore (`50`, adiacente non valido `51`) | `50`, `51` | `49`, `50`, `51` |
| **Totale di elementi distinti** | **4 elementi**: `{9, 10, 50, 51}` | **6 elementi**: `{9, 10, 11, 49, 50, 51}` |

Calcoliamo alcuni punteggi di copertura:

- Supponiamo che la suite esegua `{10, 25, 50}`.
  - Con **BVA a 2 valori**, gli elementi esercitati sono `{10, 50}` (`25` non è un elemento limite). Copertura = `2 / 4 * 100 = 50%`.
  - Con **BVA a 3 valori**, sono ancora `{10, 50}` (`25` non è né limite né vicino). Copertura = `2 / 6 * 100 = 33.3%`.
- Supponiamo che la suite esegua `{9, 10, 50, 51}`.
  - Con **BVA a 2 valori**: `4 / 4 * 100 = 100%`.
  - Con **BVA a 3 valori**: `4 / 6 * 100 = 66.7%` (mancano `11` e `49`).

### Perché la BVA a 3 valori rileva bug che sfuggono a quella a 2

Supponiamo che la specifica dica: *"Concedere il coupon quando `amount <= 10`."*

Uno sviluppatore scrive per errore `if amount == 10:` invece di `if amount <= 10:`.

- La **BVA a 2 valori** sceglie `10` (limite di `<= 10`) e `11` (vicino più prossimo in `> 10`).
  - Input `10`: concessione attesa, concessione effettiva (PASS).
  - Input `11`: rifiuto atteso, rifiuto effettivo (PASS).
  - Il difetto **non viene rilevato**.
- La **BVA a 3 valori** sceglie `9`, `10` e `11`.
  - Input `9`: concessione attesa, rifiuto effettivo (FAIL: difetto rilevato subito).

Ricorda questo caso: quando l'operatore errato trasforma un controllo di intervallo in un controllo di uguaglianza, o lo sposta di due unità, la BVA a 2 valori può passare senza rilevare il problema, mentre quella a 3 valori rileva il vicino interno.

:::warning Considera la precisione dei dati quando calcoli i valori adiacenti
Il "vicino più prossimo" dipende dall'**incremento del tipo di dato**. Con importi interi in dollari, il vicino sotto `10` è `9`. Con valuta arrotondata a due decimali, il vicino sotto `10.00` è `9.99`, non `9.00`. Verifica sempre tipo e precisione indicati nella specifica prima di scegliere i limiti.
:::

## Laboratorio Python interattivo: generare insiemi BVA a 2 e 3 valori

Correggi `bva_2(low, high)` e `bva_3(low, high)` qui sotto affinché restituiscano gli elenchi esatti di elementi di copertura BVA a 2 e 3 valori per la partizione intera chiusa `[10, 50]`. Fai clic su **Run & Check** per provare il codice nel browser.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "Genera elementi di copertura BVA a 2 e 3 valori",
  "prompt": "Correggi bva_2 e bva_3 affinché restituiscano gli elementi ordinati BVA a 2 valori [9, 10, 50, 51] e a 3 valori [9, 10, 11, 49, 50, 51] per l’intervallo intero chiuso [10, 50].",
  "trademark": "ISTQB è un marchio registrato dell’International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata a ISTQB né approvata da ISTQB.",
  "hint": "bva_2 restituisce [low-1, low, high, high+1]. bva_3 aggiunge i vicini interni low+1 e high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [{"match": "TODO", "why": "Sostituisci entrambi i commenti TODO e restituisci l'elenco completo dei valori limite."}],
  "tests": [
    {"name": "Stampa gli elenchi BVA esatti a 2 e 3 valori", "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]", "okMsg": "Gli insiemi BVA a 2 valori (4 elementi) e a 3 valori (6 elementi) corrispondono a [10, 50].", "failMsg": "Output atteso:\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"},
    {"name": "Calcola dinamicamente i vicini interni", "mustMatch": "low\\s*\\+\\s*1", "failMsg": "Usa low+1 e high-1 dentro bva_3 invece di codificare direttamente i numeri."},
    {"name": "Nessun elenco di output codificato", "mustNotMatch": "\\[9,\\s*10,\\s*11", "failMsg": "Ricava gli elenchi dai parametri low e high invece di codificare valori letterali."}
  ]
}
```

## Evitare il doppio conteggio dei confini condivisi

Quando due partizioni intere **valide** sono contigue (per esempio `P1 = 1..10` e `P2 = 11..20`), i valori limite si sovrappongono nella BVA a 3 valori:

- Il limite massimo di `P1` (`10`) genera `{9, 10, 11}` nella BVA a 3 valori.
- Il limite minimo di `P2` (`11`) genera `{10, 11, 12}`.
- L'insieme degli elementi di copertura **distinti** nel punto di giunzione è `{9, 10, 11, 12}`: 4 valori unici, non 6.

Deduplica sempre i valori limite prima di calcolare il denominatore della percentuale BVA, perché ogni valore dello spazio di input si conta una sola volta come elemento di copertura distinto.

:::exam-lens Controlli rapidi di calcolo per CTFL v4.0 FL-4.2.1 e FL-4.2.2
- Conta **tutte** le partizioni valide e non valide nei quesiti sulla copertura EP e verifica se i valori elencati ricadono nella stessa partizione (i duplicati si contano una volta sola).
- Verifica se le partizioni sono **ordinate o non ordinate**: la BVA **non** si applica a colori, sistemi operativi o metodi di pagamento.
- Per distinguere **BVA a 2 valori** e **BVA a 3 valori**, controlla se il quesito nomina esplicitamente 2 o 3 valori, oppure descrive un difetto `if x == 10` che richiede il vicino interno (`9`).
- Verifica sempre la **precisione** (`1` per gli interi, `0.01` per i centesimi, `0.1` per i decimi) prima di calcolare i valori adiacenti.
:::
