---
id: itil-l-1.5b
exam: itil5f
lang: it
title: "Clienti, utenti, sponsor e partner"
summary: "Distinguere cliente, utente, sponsor e partner nelle decisioni sulle relazioni di servizio."
---

## Scenario

Un'università introduce un servizio di calcolo per la ricerca usato dai dottorandi, acquistato con budget di facoltà, sponsorizzato dal prorettore e gestito con un partner cloud esterno. Una modifica alla quota di storage delizia lo sponsor, irrita gli utenti intensivi e viola una clausola di supporto del partner che nessuno ha letto ad alta voce. Il responsabile del servizio deve separare chi paga, chi usa, chi decide e chi fornisce, perché la revisione dell'incidente continua a mescolare queste voci in un'unica riunione arrabbiata senza una decisione responsabile.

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
users: doctoral candidates, task impact listed
customer: faculties, cost effect listed
sponsor: deputy vice chancellor, rationale recorded
partner: cloud provider, clause checked
decision owner: research service owner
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

## Riepilogo

- il record degli stakeholder del calcolo di ricerca Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Cliente, utente e sponsor svolgono ruoli diversi**: L'utente consuma il servizio direttamente e ne vive la qualità a livello di attività.
- **Partner e fornitori supportano a condizioni diverse**: Un fornitore fornisce beni o servizi in base a un contratto con deliverable definiti.
- **L'enfasi sui ruoli cambia nel ciclo di vita**: Le stesse persone tengono ruoli di sponsor, cliente e utente, ma l'enfasi cambia nel tempo.
- **L'influenza d'acquisto non è esperienza d'uso**: Sponsor e clienti plasmano domanda, finanziamento e criteri di accettazione.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
