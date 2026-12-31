---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: it
title: "Test white-box: copertura delle istruzioni, dei rami e valore pratico"
summary: "Spiegare il test delle istruzioni e dei rami con i grafi di flusso di controllo, dimostrare perché una copertura dei rami del 100% garantisce il 100% di copertura delle istruzioni ma non viceversa, valutare vantaggi e punti ciechi del test white-box e praticare la copertura completa dei rami in Python."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect: [branch coverage, statement, exit]
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect: [code coverage, branch coverage, coverage.py]
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [white box testing, internal]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un dashboard di fatturazione mostra tutte le righe verdi prima di un'interruzione fiscale
Un team di ingegneria SaaS richiede una copertura delle righe del 100% in CI prima di unire le pull request. Uno sviluppatore crea una funzione che inizializza `tax_rate = 0`, controlla `if is_taxable:` per recuperare l'aliquota statale (senza ramo `else`) e divide per `net_amount`. Un test unitario passa `is_taxable = True` e `net_amount = 100`, portando ogni riga eseguibile al 100% di copertura delle istruzioni. Quando un'organizzazione non profit esente da imposte invia un ordine, il ramo implicito `False` mai provato lascia arrivare in produzione un difetto di arrotondamento non gestito.
:::

## Test delle istruzioni e copertura delle istruzioni (FL-4.3.1)

Le tecniche di test white-box, dette anche basate sulla struttura, analizzano la **struttura interna** del codice invece di basarsi solo sulle specifiche esterne. Nel CTFL v4.0, due tecniche fondate sul codice costituiscono le conoscenze di base: **test delle istruzioni** e **test dei rami**. (I domini critici per la sicurezza e quelli specializzati aggiungono criteri più rigorosi, come MC/DC o la copertura delle reti neurali, che non rientrano nel livello Foundation.)

Nel **test delle istruzioni**, gli **elementi di copertura** sono le **istruzioni eseguibili** nell'oggetto di test. Dichiarazioni, commenti e righe vuote non sono istruzioni eseguibili. La copertura misura quante istruzioni sono state eseguite almeno una volta durante i test:

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

Quando una suite raggiunge il **100% di copertura delle istruzioni**, ogni istruzione eseguibile è stata eseguita almeno una volta. Se una riga contiene un bug di sintassi o logica incondizionato che genera sempre un errore quando viene raggiunta, eseguirla farà emergere il difetto.

### Cosa continua a sfuggire con il 100% di copertura delle istruzioni

Raggiungere il 100% di copertura delle istruzioni è utile, ma non garantisce mai codice privo di difetti per due motivi importanti:

1. **Difetti dipendenti dai dati**: una riga come `ratio = total / count` può essere eseguita senza errori durante un test con `count = 4`, raggiungendo il 100% e nascondendo un errore di divisione per zero quando `count = 0`.
2. **Esiti decisionali non testati**: se un'istruzione `if` non ha un blocco `else`, un singolo test con condizione `True` può eseguire ogni riga della funzione senza **testare cosa accade quando la condizione è `False`**.

:::predict Considera una funzione di tre righe: `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. Se un test chiama la funzione con `amount = 20`, qual è la copertura delle istruzioni?
**Copertura delle istruzioni del 100%.** Con `amount = 20` viene eseguita ogni riga eseguibile. Tuttavia, il percorso implicito `False` (quando `amount >= 50`) non è mai stato esercitato e metà della logica decisionale resta senza test.
:::

## Test dei rami e copertura dei rami (FL-4.3.2)

Per modellare rigorosamente gli esiti decisionali, i tester white-box rappresentano il codice con un **grafo di flusso di controllo (CFG)**, in cui i nodi rappresentano blocchi di istruzioni e gli archi diretti rappresentano possibili trasferimenti del controllo.

Un **ramo** è un **trasferimento del controllo tra due nodi** del grafo. I rami sono di due tipi:

- **Rami incondizionati**: flusso diretto da un blocco al successivo, senza decisioni.
- **Rami condizionali**: trasferimenti regolati dall'esito di una decisione, per esempio:
  - esiti `True` e `False` di una decisione `if ... then` o `if ... else`
  - singoli rami `case` (e il caso predefinito) di un blocco `switch` o `match`
  - decisioni di **ingresso o prosecuzione** e di **uscita** da un ciclo

Nel **test dei rami**, gli **elementi di copertura** sono i **rami** del grafo:

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

Quando una suite raggiunge il **100% di copertura dei rami**, ogni trasferimento incondizionato e condizionale del controllo è stato eseguito almeno una volta.

### Perché il 100% dei rami implica il 100% delle istruzioni

Le domande d'esame verificano spesso la relazione matematica di **inclusione** fra queste metriche:

> **Il 100% di copertura dei rami garantisce il 100% di copertura delle istruzioni, ma il 100% di copertura delle istruzioni NON garantisce il 100% di copertura dei rami.**

La ragione deriva direttamente dalla struttura del flusso di controllo. Ogni istruzione eseguibile raggiungibile si trova in un nodo del CFG raggiunto attraverso almeno un ramo. Se i test percorrono **ogni ramo**, entrano inevitabilmente in **ogni nodo** ed eseguono quindi **ogni istruzione raggiungibile**. Il contrario non vale quando una condizione non ha un blocco `else`: un ramo vuoto non contiene istruzioni aggiuntive da eseguire, quindi si può raggiungere il 100% delle istruzioni mentre la copertura dei rami si ferma al 50%.

### Esempio svolto: confronto tra copertura delle istruzioni e dei rami

Considera questa piccola funzione di sconto con due istruzioni `if` indipendenti e senza blocchi `else`:

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Conta gli esiti decisionali condizionali:
- Decisione **D1** (`amount >= 100`): ramo `D1_T` (verso S3) e ramo `D1_F` (salta S3 e passa direttamente a S4).
- Decisione **D2** (`is_member`): ramo `D2_T` (verso S5) e ramo `D2_F` (salta S5 e passa a S6).
- Totale dei rami condizionali: **4** (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Input del caso di test | Istruzioni esercitate (su 6) | Copertura istruzioni | Rami esercitati (su 4) | Copertura rami |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66,7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **TC1 + TC2 insieme** | S1 fino a S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

La tabella dimostra chiaramente entrambe le regole:
- **1 caso di test** (`TC1`) basta per il **100% di copertura delle istruzioni**.
- Servono almeno **2 casi di test** (`TC1` e `TC2`) per il **100% di copertura dei rami**.
- Anche con copertura dei rami del 100%, alcune **combinazioni di percorsi** (come `(120, False)` e `(80, True)`) restano ineseguite. Per questo il test dei rami non rileva tutti i bug che richiedono una specifica sequenza di rami.

### Riepilogo: copertura delle istruzioni e dei rami

| Dimensione | Copertura delle istruzioni | Copertura dei rami |
|---|---|---|
| **Elemento di copertura** | Istruzioni eseguibili | Trasferimenti del flusso di controllo (condizionali e incondizionati) |
| **Testa un `else` implicito vuoto?** | No | Sì |
| **Include l'altra metrica?** | No (è più debole) | Sì (100% dei rami implica 100% delle istruzioni) |
| **Rileva difetti dipendenti dai dati, per esempio `/ 0`?** | Non garantito | Non garantito |
| **Garantisce tutte le combinazioni di percorso?** | No | No |
| **Strumenti comuni** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Laboratorio Python interattivo: raggiungere il 100% di copertura dei rami

Lo script seguente tiene traccia del fatto che entrambe le decisioni condizionali (`amount >= 100` e `is_member`) prendano i rami `True` e `False`. Attualmente `cases` contiene un solo caso di test, quindi copre **2 rami su 4 (50%)**. Aggiungi un caso di test minimo per eseguire tutti e **4 i rami (100%)**.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Raggiungere il 100% di copertura dei rami con input minimi",
  "prompt": "Aggiungi un caso di test all’elenco cases affinché amount >= 100 e is_member prendano entrambi i rami True e False, stampando: 4 100",
  "trademark": "ISTQB è un marchio registrato dell’International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata a ISTQB né approvata da ISTQB.",
  "hint": "Mantieni [120, True] e aggiungi [80, False] a cases, così entrambe le decisioni condizionali eseguono gli esiti True e False.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [{"match": "TODO", "why": "Rimuovi il commento TODO dopo aver aggiunto il secondo caso di test a cases."}],
  "tests": [
    {"name": "Raggiunge 4 rami su 4 (100%)", "expectOutput": "4 100", "okMsg": "Tutti e 4 i rami condizionali sono stati esercitati (copertura dei rami del 100%).", "failMsg": "Output atteso '4 100'. Aggiungi un caso di test in cui amount < 100 e is_member è False."},
    {"name": "Usa la funzione hit_member", "mustMatch": "hit_member\\(c\\[1\\]\\)", "failMsg": "Chiama hit_member(c[1]) invece di codificare direttamente covered = 4."}
  ]
}
```

## Valore più ampio e limiti del test white-box (FL-4.3.3)

Il test white-box offre tre vantaggi ingegneristici distinti che il solo test black-box non può fornire:

1. **Funziona anche con specifiche deboli o obsolete**: poiché esamina l'implementazione reale, il tester può analizzare rami, cicli e gestori degli errori anche se la documentazione dei requisiti è rimasta indietro rispetto al codice.
2. **Misura oggettivamente la copertura**: i soli test black-box non mostrano quanta parte del codice sorgente sia stata eseguita. Gli strumenti segnalano righe e rami non esercitati e aiutano a individuare punti ciechi da verificare con test mirati.
3. **Si applica anche in modo statico durante simulazioni**: non è necessario attendere una build eseguibile. Esaminare pseudocodice, diagrammi di flusso o codice non ancora compilabile con simulazioni mentali applica il ragionamento white-box durante i test statici.

Il test white-box ha però un importante punto cieco strutturale: i **difetti di omissione**. Se un requisito dice *"applica un supplemento del 5% agli ordini internazionali"* e lo sviluppatore dimentica del tutto di scrivere l'istruzione `if`, gli strumenti di copertura dei rami segnaleranno il 100% sul codice che non include la funzionalità. Per questo le tecniche white-box e black-box devono sempre convivere nella strategia di test.

:::warning Rincorrere il 100% senza asserzioni significative crea una messinscena
Un test che esegue ogni ramo senza controllare valori restituiti, eccezioni o effetti collaterali ottiene il 100% di copertura dei rami e rileva lo 0% dei difetti. Misura la copertura per individuare **aree non testate**, mai come sostituto di asserzioni solide e controlli black-box basati sul rischio.
:::

:::exam-lens Verifiche essenziali CTFL v4.0 per il capitolo 4.3
- **La copertura dei rami include quella delle istruzioni**: 100% dei rami -> 100% delle istruzioni; 100% delle istruzioni **non** garantisce il 100% dei rami.
- Ricorda i **difetti di omissione**: il test white-box esamina ciò che **esiste** nel codice e fatica a rilevare **requisiti del tutto mancanti**.
- Ricorda l'**uso statico**: il ragionamento white-box si applica a **simulazioni** di pseudocodice o codice non pronto durante le revisioni.
- Nei quesiti CFG sul numero minimo di casi di test, verifica con attenzione se le condizioni `if` sono **in sequenza** (spesso combinabili in due test, tutto True e tutto False) o **annidate** (conta ogni ramo distinto).
:::
