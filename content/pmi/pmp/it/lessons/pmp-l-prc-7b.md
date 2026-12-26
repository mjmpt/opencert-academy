---
id: pmp-l-prc-7b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: it
title: "Pianificare e ottimizzare la qualità: costo, conformità e miglioramento"
summary: "Gestisca il costo della qualità, assicuri la conformità regolamentare e guidi il miglioramento continuo dalle review."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario di progetto
Un anno dopo il rilancio della dashboard, il lead qualità riesamina il registro dei costi. Le review di prevenzione e i test di valutazione costano 50000 annualmente. I fallimenti interni catturati prima della release costano 45000 in rilavorazione. I fallimenti esterni che raggiungono gli ospedali costano 60000 in supporto, crediti e una penalità contrattuale. Un audit regolamentare trova anche record di calibrazione completi ma cronologia modifiche archiviata in thread di posta invece che nel sistema controllato. Il lead deve gestire il costo della qualità come problema di ottimizzazione, chiudere la lacuna di archiviazione della conformità e trasformare le review di qualità in miglioramento che riduca il costo totale invece di aggiungere peso di processo.
:::

## Costo della qualità, conformità e miglioramento

### Il costo della qualità rende l'ottimizzazione un problema di numeri

**Il costo della qualità rende l'ottimizzazione un problema di numeri**: Il costo della qualità totalizza costi di prevenzione, valutazione, fallimento interno e fallimento esterno così che la spesa per la qualità possa essere ottimizzata invece che argomentata. Il registro della dashboard legge prevenzione 20000, valutazione 30000, fallimento interno 45000, fallimento esterno 60000, totalizzando 155000 annualmente. Il fallimento esterno domina, che segnala sottoinvestimento in prevenzione e valutazione nonostante il loro costo visibile. Spostare 15000 in review progettuali e test automatizzati di ricostruzione plausibilmente taglia fallimento interno ed esterno più del costo dello spostamento. La regola di ottimizzazione è marginale: spendi la prossima unità dove riduce di più il costo totale e fermati quando ulteriore prevenzione costa più del fallimento che rimuove. Senza il registro, i dibattiti sulla qualità scambiano aneddoti mentre la categoria costosa si nasconde.

Valuti il costo della qualità in base al fatto che tutte e quattro le categorie siano totalizzate e la prossima spesa segua la riduzione marginale.

### La sostenibilità entra nel quadro dei costi di qualità

**La sostenibilità entra nel quadro dei costi di qualità**: Il costo della qualità include conseguenze di spreco e rilavorazione oltre le fatture. Le release rifiutate bruciano tempo dei clinici ospedalieri, le ripetute esecuzioni degli strumenti consumano reagenti e i cicli di patch di emergenza portano rischio incidente. Le review di qualità della dashboard registrano quindi effetti di sostenibilità accanto al denaro: esecuzioni ripetute evitate, energia da cicli di ricostruzione prevenuti e ore dei clinici restituite. Queste voci rafforzano i casi di prevenzione che i soli costi di licenza sottostimano, perché una review progettuale che previene un rifiuto ospedaliero risparmia ore dei clinici in nove siti. La sostenibilità modella anche le scelte di strumenti, favorendo controlli automatizzati che corrono economicamente rispetto a cicli manuali che bruciano ripetutamente tempo specialistico scarso. La qualità ottimizzata protegge insieme pazienti, budget e capacità del personale.

Valuti l'integrazione della sostenibilità in base al fatto che spreco evitato e ore compaiano accanto al denaro nel registro qualità.

### La conformità regolamentare richiede prove controllate, non posta

**La conformità regolamentare richiede prove controllate, non posta**: La conformità fallisce silenziosamente quando le prove vivono in luoghi non controllati. I record di calibrazione erano completi nella sostanza, eppure la cronologia modifiche stava in thread di posta su cui l'auditor non poteva fare affidamento come record controllati. Il modello correttivo è sistemico: definire la posizione controllata per tipo di record, migrare la cronologia basata su thread, limitare i diritti di modifica e aggiungere un controllo di archiviazione al gate di release. Le review di conformità campionano allora direttamente il sistema controllato. Non è burocrazia fine a se stessa. In un dominio regolamentato il record è parte del prodotto, perché ospedali e regolatori agiscono sulla cronologia quanto sulla lettura corrente. La disciplina di archiviazione al rilascio previene findings di audit che nessuna quantità di ingegneria corretta può compensare.

Valuti la conformità in base al fatto che un auditor possa campionare record controllati direttamente senza chiedere esportazioni di posta.

### Il miglioramento continuo viene dalle prove delle review

**Il miglioramento continuo viene dalle prove delle review**: Le review continue di qualità generano miglioramento quando i findings si convertono in modifiche possedute con effetti previsti sui costi. Le review della dashboard producono tre miglioramenti: controlli automatizzati convenzione flag nella pipeline di costruzione, un controllo di archiviazione calibrazione al gate di release e guida al personale sul turnaround dalle prove dei grafici di controllo. Ciascun miglioramento dichiara la categoria di fallimento che attacca e la riga di registro che dovrebbe ridurre l'anno successivo. La disciplina di miglioramento ritira anche strumenti che smettono di guadagnare il loro costo. Riesaminare il sistema qualità stesso, annualmente, mantiene proporzionati i processi man mano che i modelli di fallimento cambiano. L'ottimizzazione della qualità è quindi un ciclo: misurare costo, migliorare il processo che causa il costo dominante, rimisurare.

Valuti il miglioramento in base al fatto che i findings delle review diventino modifiche possedute mirate a una categoria di costo nominata.

## Pesare prevenzione e costi di fallimento

Ottimizzi il costo qualità della dashboard, chiuda la lacuna di archiviazione della conformità e converta le review in azioni di miglioramento.

1. Totalizzi il costo della qualità per categoria e identifichi il costo dominante di fallimento che guida il totale.
2. Sposti la spesa verso prevenzione e valutazione dove la riduzione marginale dei fallimenti supera il costo aggiunto.
3. Aggiunga spreco da rilavorazione, esecuzioni ripetute e ore dei clinici al registro qualità accanto ai costi monetari.
4. Sposti la cronologia modifiche nel sistema controllato con diritti di modifica e un controllo di archiviazione al gate di release.
5. Converta i findings delle review in miglioramenti posseduti, ciascuno mirato a una categoria di costo nominata.
6. Rimisuri il registro il trimestre successivo e ritiri le attività di qualità che non si ripagano più.

```text
ledger costo qualità (estratto, annuale)
prevenzione 20000, appraisal 30000, failure interno 45000, failure esterno 60000
totale 155000, failure esterno pari al 39 percento del totale
decisione: aggiungere 15000 alla prevenzione, flag automatico e controlli di ricostruzione
sostenibilità: run ripetuti evitati e ore cliniche registrate per release
compliance: cronologia change migrata, controllo filing gate attivo
```

Il registro rende l'argomento di ottimizzazione aritmetica invece che retorica. Il fallimento esterno a sessantamila rispetto a cinquantamila di prevenzione e valutazione dimostra che l'equilibrio corrente compra il fallimento costoso. Lo spostamento di quindicimila è giustificato dalla categoria che attacca e la rimisurazione del trimestre successivo verificherà l'affermazione. Migrare la cronologia modifiche chiude il finding di audit alla sua radice sistemica invece che scusandosi per l'archiviazione via posta.

| Categoria | Costo | Segnale di ottimizzazione |
|---|---|---|
| Prevenzione più valutazione | 50000 | Sottofinanziata rispetto al fallimento |
| Fallimento interno | 45000 | Rilavorazione ancora alta |
| Fallimento esterno | 60000 | Dominante, attaccare prima |

## Dove i piani di progetto si rompono

- **Dibattere la qualità senza il registro.** Gli aneddoti proteggono attività preferite mentre il costo dominante si nasconde.
- **Più prevenzione ovunque.** Spesa oltre il beneficio marginale alza il costo totale sembrando virtuosa.
- **Conformità per posta.** Sostanza corretta in luoghi non controllati fallisce ancora l'affidabilità in audit.
- **Review che archiviano findings.** Output di review non convertito è teatro di miglioramento con verbali allegati.
- **Ignorare i costi di spreco.** Ore di rilavorazione e esecuzioni ripetute appartengono all'economia della qualità.

:::predict La finanza domanda perché il progetto preveda tempo extra per test automatizzati, peer review e controlli di bias AI prima del lancio. Come lo giustifica il Cost of Quality (COQ)?
I costi di prevenzione e valutazione (costo della conformità) sono molto inferiori ai **costi di fallimento** interni ed esterni (rilavorazione, interruzioni di produzione, multe regolamentari, churn dei clienti e danno reputazionale) sostenuti quando i difetti sfuggono.
:::

:::warning Verifichi la conformità accanto ai difetti del prodotto
Un consegnabile può passare ogni test funzionale e fallire comunque gli standard di accessibilità, privacy o sostenibilità. Includa criteri di conformità esplicitamente nelle checklist e negli audit di qualità.
:::

### Bilanciare i budget di prevenzione con l'esposizione al rischio

Abbini l'investimento in qualità proporzionalmente al costo del fallimento. Un dispositivo per la sicurezza del paziente o un registro finanziario regolamentato richiedono verifica rigorosa, tracciabilità e audit indipendenti, mentre un prototipo interno usa e getta può favorire controlli esplorativi più leggeri senza compromettere i confini di sicurezza o privacy fondamentali.

### Chiudere la lacuna di audit e testare l'investimento in qualità

Il lead qualità possiede il registro dei costi e il record delle azioni correttive. Il release manager possiede il nuovo controllo di archiviazione nel sistema controllato e il custode dei record di calibrazione possiede lo spostamento della cronologia dai thread di posta a quel sistema. Prima del successivo gate di release, il custode deve collegare ogni voce di cronologia modifiche al suo record di calibrazione, mentre il controllo degli accessi impedisce modifiche non tracciate. L'auditor dovrebbe poter selezionare un campione dalla posizione controllata e seguirlo senza chiedere a un membro del team di esportare posta. Questo chiude il difetto del sistema di prove invece di limitarsi a ripetere che i record di calibrazione stessi erano completi.

Il registro è la baseline per la decisione di prevenzione: 20.000 di prevenzione più 30.000 di valutazione, 45.000 di fallimento interno e 60.000 di fallimento esterno, per un costo totale annuo di 155.000. Il lead può spostare 15.000 in review progettuali e controlli automatizzati di ricostruzione, ma non dovrebbe rivendicare un risparmio prima di osservare i risultati. Il responsabile dell'automazione registra quali release della dashboard ricevono i controlli; il lead qualità registra difetti sfuggiti, rilavorazione, supporto e crediti ospedalieri e spreco da esecuzioni ripetute rispetto alle stesse definizioni di categoria. Alla successiva review trimestrale, confronti le quattro categorie con questa baseline e verifichi se il costo combinato di fallimento interno ed esterno sia sceso di più dei 15.000 aggiunti. Se la riduzione misurata non supera la spesa, riveda l'intervento invece di preservarlo perché è stato approvato. Registri i findings delle review come azioni con responsabile, data di scadenza, categoria target e data della prossima misurazione. La prova di chiusura è quindi una traccia di audit controllata, i controlli rilasciati e un registro comparabile, non una dichiarazione generica che la qualità è migliorata.

:::exam-lens Che cosa verifica l'ECO di luglio 2026
- Totalizzi tutte e quattro le categorie di costo della qualità e ottimizzi al margine.
- Includi spreco, rilavorazione e tempo dei clinici nel costo della qualità, con effetti di sostenibilità dichiarati.
- Tenga prove di conformità in sistemi controllati campionati direttamente dagli auditor.
- Converta i findings delle review in miglioramenti posseduti mirati a categorie nominate di costo, poi rimisuri.
:::
