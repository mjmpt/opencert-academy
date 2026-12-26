---
id: "itil-l-1.5b"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-1.5"]
lang: "it"
title: "Clienti, utenti, sponsor e partner"
summary: "Distinguere cliente, utente, sponsor e partner nelle decisioni sulle relazioni di servizio."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/help-and-support/faq-itil"
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Disputa sul calcolo scientifico universitario
Il budget delle facoltà finanzia un servizio di calcolo usato dai dottorandi, sostenuto da un Deputy Vice Chancellor e gestito con un partner cloud. La dirigenza riduce le quote di storage da un giorno all’altro: i ricercatori perdono simulazioni e comprano spazio personale non autorizzato; il partner segnala la violazione di un impegno minimo. Distingua customer, user, sponsor e partner prima del compromesso.
:::

## Ciò che deve sapere

### Cliente, utente e sponsor svolgono ruoli diversi

L'utente consuma il servizio direttamente e ne vive la qualità a livello di attività. Il cliente è l'organizzazione o il gruppo che seleziona e finanzia il servizio e giudica il valore a livello di budget. Lo sponsor promuove l'investimento e porta la responsabilità organizzativa per la decisione di procedere. Una persona può tenere tutti e tre i ruoli in un contesto piccolo, eppure le grandi organizzazioni li separano, e gli scenari d'esame sfruttano apposta quella separazione.

Si chieda di chi è il giudizio descritto nello scenario. Un reclamo dell'utente sulla velocità e una preoccupazione del cliente sul costo totale possono entrambi essere validi mentre puntano ad azioni diverse.

### Partner e fornitori supportano a condizioni diverse

Un fornitore fornisce beni o servizi in base a un contratto con deliverable definiti. Un partner lavora in una relazione collaborativa più stretta verso un esito condiviso, spesso con pianificazione congiunta e rischio condiviso. La distinzione influisce su escalation, trasparenza e diritti di cambiamento. Trattare un partner come un fornitore distante perde la risoluzione congiunta dei problemi, mentre trattare un fornitore come un partner può creare impegni che nessuno ha finanziato.

Legga il linguaggio contrattuale nello scenario per gli indizi. Deliverable definiti e penali segnalano termini da fornitore. Obiettivi congiunti e pianificazione condivisa segnalano termini da partner. L'azione corretta segue il tipo di relazione reale.

### L'enfasi sui ruoli cambia nel ciclo di vita

Le stesse persone tengono ruoli di sponsor, cliente e utente, ma l'enfasi cambia nel tempo. Nella fase di investimento, sponsor e cliente dominano le decisioni su finanziamento e requisiti. Nella fase operativa, gli utenti dominano tramite esperienza, adozione e feedback. Partner e fornitori restano nelle proprie posizioni contrattuali per tutto il tempo. La gestione delle relazioni adatta forum e misure all'enfasi corrente invece di trattare la relazione come fissata alla data di firma.

Associ il ruolo dominante alla fase del ciclo di vita. Le domande di finanziamento appartengono agli sponsor, le domande quotidiane di valore agli utenti.

### L'influenza d'acquisto non è esperienza d'uso

Sponsor e clienti plasmano domanda, finanziamento e criteri di accettazione. Gli utenti plasmano il valore tramite pratica quotidiana e feedback. Una decisione che compiace lo sponsor rompendo le attività degli utenti emergerà poi come soluzioni alternative, acquisti ombra o bassa adozione. La gestione delle relazioni raccoglie quindi entrambi i livelli di evidenza e rende espliciti i compromessi quando confliggono, invece di lasciare che il detentore di budget più rumoroso risolva le questioni di esperienza.

Quando soddisfazione dello sponsor ed esperienza dell'utente confliggono, cerchi l'opzione che fa emergere entrambe le misure e assegna il compromesso al responsabile. Scavalcare in silenzio gli utenti accumula fallimento di adozione.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per il record degli stakeholder del calcolo di ricerca e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Come funziona nella pratica

Preparì il record di decisione degli stakeholder per la modifica della quota di storage, così ogni ruolo parla nella propria veste.

1. Registri l'impatto sugli utenti in termini di attività, con gruppi colpiti e comportamento di soluzione alternativa.
2. Registri l'effetto sul costo per il cliente e le motivazioni dello sponsor in termini di budget.
3. Dichiari la clausola del partner toccata dal cambiamento e il consenso o preavviso che richiede.
4. Assegni la decisione sul compromesso al service owner nominato con visibilità dello sponsor.
5. Scelga la mitigazione per gli utenti prima della data di cambiamento, non dopo il picco dei reclami.
6. Pubblichi il record così le revisioni successive vedranno quale giudizio di ruolo ha guidato la chiamata.

```text
Registro dei compromessi stakeholder (modifica quota storage ricerca):
- Utenti (ricercatori dottorali): interruzione dei job attivi, serve un percorso di migrazione archivio di 30 giorni
- Customer (facoltà): servono fasce prevedibili di addebito storage per laboratorio
- Sponsor (Deputy VC): richiesta riduzione trimestrale del costo storage del 12%
- Partner (cloud provider): clausola di impegno minimo richiede preavviso di 45 giorni prima di ridurre la fascia
- Responsabile: Research Service Owner coordina il rollout per fasi senza perdita di job
```

Il record impedisce la fusione dei ruoli durante una revisione accesa. La soddisfazione dello sponsor resta evidenza reale, eppure non può cancellare per volume il fallimento delle attività dell'utente. I termini del partner sono letti prima che gli impegni si induriscano. Il responsabile può ora valutare apertamente il compromesso e finanziare la mitigazione mentre gli utenti si fidano ancora del servizio.

| Ruolo | Giudica in base a | Diritto di decisione tipico |
|---|---|---|
| Utente | Successo dell'attività ed esperienza | Segnala, adotta, ricorre a soluzioni alternative |
| Cliente | Valore dell'esito rispetto al costo | Seleziona e finanzia il servizio |
| Sponsor | Coerenza strategica e responsabilità | Promuove l'investimento |
| Partner | Termini di esito congiunto | Consente secondo i termini di partnership |

## Errori comuni

- **Lasciare che chi paga parli per gli utenti.** L'approvazione del budget non prova il successo quotidiano delle attività.
- **Lasciare che gli utenti stabiliscano da soli i compromessi di budget.** L'esperienza conta, eppure le scelte di finanziamento appartengono ai ruoli cliente.
- **Ignorare le clausole del partner.** I termini collaborativi contengono comunque regole vincolanti di preavviso e consenso.
- **Fondere sponsor e owner.** Lo sponsor finanzia la decisione, mentre il service owner porta il rischio operativo.
- **Nascondere i conflitti.** I compromessi non registrati tornano poi come fallimento di adozione e spesa ombra.

## Focus d'esame

- Separi utente, cliente, sponsor e fornitore o partner prima di pesare le evidenze.
- Associ ogni giudizio nello scenario al ruolo autorizzato a esprimerlo.
- Faccia emergere esplicitamente i conflitti tra sponsor e utente e assegni il responsabile del compromesso.
- Verifichi i termini di partnership o fornitore prima di promettere date di cambiamento.

:::predict Quale errore di governance provoca acquisti cloud non autorizzati dopo la rimozione della chat serale?
Un responsabile di budget approva la rimozione della chat serale senza consultare i dottorandi che eseguono job notturni. Due mesi dopo acquistano crediti cloud non autorizzati. Quale errore di governance è avvenuto? L’autorità sul budget ha prevalso sull’esperienza degli utenti senza valutare né mitigare l’impatto, creando workaround che indeboliscono controllo dei costi e governance.
:::

:::warning Confusione tra ruoli nella governance
Chi paga non rappresenta automaticamente chi usa il servizio ogni giorno. Gli utenti forniscono evidenze sui compiti, ma non impegnano da soli il budget istituzionale. Verifichi clausole, preavvisi e capacità del partner prima di annunciare cambiamenti. Sponsor e service owner hanno responsabilità distinte.
:::

:::exam-lens Punti d’esame sui ruoli di stakeholder
Distingua user quotidiano, customer che definisce requisiti e paga, sponsor che autorizza budget e supplier che eroga prestazioni contrattuali. Un partner collabora su pianificazione ed esiti. Quando costo ed esperienza sono in conflitto, esamini entrambe le evidenze, le clausole del partner e il piano di mitigazione del responsabile.
:::

## Riepilogo

- il record degli stakeholder del calcolo di ricerca Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Cliente, utente e sponsor svolgono ruoli diversi**: L'utente consuma il servizio direttamente e ne vive la qualità a livello di attività.
- **Partner e fornitori supportano a condizioni diverse**: Un fornitore fornisce beni o servizi in base a un contratto con deliverable definiti.
- **L'enfasi sui ruoli cambia nel ciclo di vita**: Le stesse persone tengono ruoli di sponsor, cliente e utente, ma l'enfasi cambia nel tempo.
- **L'influenza d'acquisto non è esperienza d'uso**: Sponsor e clienti plasmano domanda, finanziamento e criteri di accettazione.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
