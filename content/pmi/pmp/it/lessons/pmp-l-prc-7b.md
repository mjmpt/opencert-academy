---
id: pmp-l-prc-7b
exam: pmp
lang: it
title: "Pianificare e ottimizzare la qualità: costo, conformità e miglioramento"
summary: "Gestisca il costo della qualità, assicuri la conformità regolamentare e guidi il miglioramento continuo dalle review."
---

## Scenario

Un anno dopo il rilancio della dashboard, il lead qualità riesamina il registro dei costi. Le review di prevenzione e i test di valutazione costano 50000 annualmente. I fallimenti interni catturati prima della release costano 45000 in rilavorazione. I fallimenti esterni che raggiungono gli ospedali costano 60000 in supporto, crediti e una penalità contrattuale. Un audit regolamentare trova anche record di calibrazione completi ma cronologia modifiche archiviata in thread di posta invece che nel sistema controllato. Il lead deve gestire il costo della qualità come problema di ottimizzazione, chiudere la lacuna di archiviazione della conformità e trasformare le review di qualità in miglioramento che riduca il costo totale invece di aggiungere peso di processo.

## Cosa è necessario sapere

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

La verifica richiede una osservazione nuova, non il ricordo dell'azione appena compiuta. Riapra il registro per il registro del costo della qualità e le azioni di miglioramento e confronti il valore precedente, la decisione presa e il valore successivo negli stessi campi. Verifichi anche la persistenza insieme al risultato immediato: un accordo archiviato nel posto sbagliato, una data rivista che non è mai arrivata alla programmazione condivisa o una nota su uno stakeholder archiviata nel gruppo sbagliato supereranno un controllo rapido e falliranno alla revisione successiva. Osservi anche lateralmente gli elementi vicini. Se un piano è cambiato, confermi che il registro, la backlog o la lista di comunicazione correlati puntino ancora alla versione corrente. Registri la fonte esatta consultata, la data e il campo che ha dimostrato il successo, così un revisore può ripetere il controllo senza chiederLe di ricostruire il ragionamento. Tale abitudine trasforma una risposta plausibile in prova, e la prova è ciò che le opzioni di scenario premiano quando due scelte suonano utili ma solo una corrisponde all'obiettivo dichiarato, al vincolo e al momento del ciclo di vita del progetto.

## Come funziona nella pratica

Ottimizzi il costo qualità della dashboard, chiuda la lacuna di archiviazione della conformità e converta le review in azioni di miglioramento.

1. Totalizzi il costo della qualità per categoria e identifichi il costo dominante di fallimento che guida il totale.
2. Sposti la spesa verso prevenzione e valutazione dove la riduzione marginale dei fallimenti supera il costo aggiunto.
3. Aggiunga spreco da rilavorazione, esecuzioni ripetute e ore dei clinici al registro qualità accanto ai costi monetari.
4. Sposti la cronologia modifiche nel sistema controllato con diritti di modifica e un controllo di archiviazione al gate di release.
5. Converta i findings delle review in miglioramenti posseduti, ciascuno mirato a una categoria di costo nominata.
6. Rimisuri il registro il trimestre successivo e ritiri le attività di qualità che non si ripagano più.

```text
cost of quality ledger (extract, annual)
prevention 20000, appraisal 30000, internal failure 45000, external failure 60000
total 155000, external failure is 39 percent of total
decision: add 15000 prevention, automated flag and reconstruction checks
sustainability: avoided repeat runs and clinician hours logged per release
compliance: change history migrated, gate filing check live
```

Il registro rende l'argomento di ottimizzazione aritmetica invece che retorica. Il fallimento esterno a sessantamila rispetto a cinquantamila di prevenzione e valutazione dimostra che l'equilibrio corrente compra il fallimento costoso. Lo spostamento di quindicimila è giustificato dalla categoria che attacca e la rimisurazione del trimestre successivo verificherà l'affermazione. Migrare la cronologia modifiche chiude il finding di audit alla sua radice sistemica invece che scusandosi per l'archiviazione via posta.

| Categoria | Costo | Segnale di ottimizzazione |
|---|---|---|
| Prevenzione più valutazione | 50000 | Sottofinanziata rispetto al fallimento |
| Fallimento interno | 45000 | Rilavorazione ancora alta |
| Fallimento esterno | 60000 | Dominante, attaccare prima |

## Errori comuni

- **Dibattere la qualità senza il registro.** Gli aneddoti proteggono attività preferite mentre il costo dominante si nasconde.
- **Più prevenzione ovunque.** Spesa oltre il beneficio marginale alza il costo totale sembrando virtuosa.
- **Conformità per posta.** Sostanza corretta in luoghi non controllati fallisce ancora l'affidabilità in audit.
- **Review che archiviano findings.** Output di review non convertito è teatro di miglioramento con verbali allegati.
- **Ignorare i costi di spreco.** Ore di rilavorazione e esecuzioni ripetute appartengono all'economia della qualità.

## Focus sull'esame

- Totalizzi tutte e quattro le categorie di costo della qualità e ottimizzi al margine.
- Includi spreco, rilavorazione e tempo dei clinici nel costo della qualità, con effetti di sostenibilità dichiarati.
- Tenga prove di conformità in sistemi controllati campionati direttamente dagli auditor.
- Converta i findings delle review in miglioramenti posseduti mirati a categorie nominate di costo, poi rimisuri.

## Riepilogo

- Il costo della qualità rende l'ottimizzazione un problema di numeri: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- La sostenibilità entra nel quadro dei costi di qualità: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- La conformità regolamentare richiede prove controllate, non posta: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- Il miglioramento continuo viene dalle prove delle review: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- Lavori sul registro del costo della qualità e sulle azioni di miglioramento in un ordine fisso: osservi, decida con le persone giuste, registri, poi verifichi con una lettura nuova.
- Scelga l'opzione che protegge l'obiettivo del progetto e le persone che devono usare il risultato, non l'opzione che sembra soltanto attiva.
