---
id: "itil-l-4.2b"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-4.2"]
lang: "it"
title: "Applicare i principi guida ai conflitti"
summary: "Applicare i principi guida quando tirano una decisione in direzioni diverse."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Guiding Principles", "make better decisions"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Contesto operativo
Un servizio sanitario territoriale deve ridurre gli errori di prenotazione degli appuntamenti senza perdere fiducia in quartieri svantaggiati dove l'accesso digitale è a macchia. Un fornitore propone automazione completa e chiusura del canale telefonico. I clinici citano partire da dove si è e mantenere le cose semplici, i manager citano valore e visibilità, e i gruppi di pazienti richiedono collaborazione prima che qualsiasi canale chiuda. Il responsabile del servizio deve risolvere la tensione tra principi in pubblico, con un pilota che prova il progresso invece di un dibattito che ripete slogan.
:::

## Ciò che deve sapere

### I conflitti sono normali e informativi

I principi guida confliggono perché ciascuno protegge un bene diverso. Concentrarsi sul valore protegge gli esiti. Partire da dove si è protegge la capacità provata. L'iterazione protegge la velocità di apprendimento. La collaborazione protegge la comprensione condivisa. Il pensiero olistico protegge l'intero flusso. La semplicità protegge l'usabilità. L'automazione protegge l'efficienza su scala. Nominare il bene che ogni lato protegge trasforma una lotta di slogan in una discussione sui compromessi con bisogni di evidenze.

In uno scenario, riformuli ogni posizione come il principio che serve e il rischio che teme. Quella riformulazione di solito rivela quale evidenza risolverebbe la discussione.

### Il feedback risolve ciò che il dibattito non può

L'iterazione con feedback converte la tensione tra principi in affermazioni verificabili. Un pilota delimitato su un mix di canali può mostrare insieme errori di prenotazione, lacune di accesso, carico del personale e fiducia dei pazienti. La visibilità condivide quei risultati con ogni gruppo colpito, inclusi i pazienti che non usano canali digitali. Le decisioni prese dopo feedback visibile portano una legittimità che le sole previsioni non possono fabbricare.

Preferisca un pilota con misure di successo concordate prima a ulteriore advocacy. L'opzione che definisce le misure prima del rollout di solito riflette più principi insieme.

### Registri il compromesso quando i principi confliggono

I principi confliggono nelle decisioni reali. La semplicità argomenta contro un controllo che il pensiero olistico richiede. La velocità di iterazione argomenta contro la profondità di feedback che il focus sul valore richiede. I team maturi non fingono che un principio vinca sempre. Registrano il conflitto, il bilancio scelto, il responsabile e l'evidenza che riaprirebbe la decisione. Quel record trasforma l'uso dei principi da retorica in giudizio verificabile.

Preferisca le risposte con un compromesso nominato, un responsabile e un trigger di riapertura. L'invocazione silenziosa dei principi non risolve nulla.

### Chiuda i conflitti con una decisione registrata

I conflitti tra principi raramente si risolvono con più dibattito. Si risolvono quando un decisore nominato registra il bilancio scelto, l'evidenza considerata e la data o il trigger per la revisione. Il record libera il team di eseguire senza riaprire la discussione, e dà al miglioramento continuo qualcosa di concreto da verificare poi. Gli accordi non documentati decadono in folklore, dove ogni lato ricorda un accordo diverso e il conflitto ritorna al prossimo incidente.

Un conflitto è risolto quando compromesso, responsabile e trigger di revisione sono scritti. Qualsiasi cosa di meno è una pausa, non una risoluzione.

### Il pensiero olistico protegge gli esclusi

L'applicazione olistica chiede chi sopporta il costo quando una scelta localmente efficiente vince. Chiudere i telefoni può accelerare la prenotazione digitale escludendo residenti con accesso a macchia, spostando il costo in appuntamenti mancati e code in clinica. Un record olistico nomina i gruppi colpiti, l'accesso alternativo e la mitigazione prima che le affermazioni di efficienza siano accettate. Equità e accesso sono componenti del valore qui, non decorazione di pubbliche relazioni.

Cerchi nelle risposte corrette l'analisi dei gruppi colpiti. Le opzioni che contano solo risparmi medi ignorando gli utenti esclusi falliscono il test olistico.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per il pilota di prenotazione sanitaria e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Laboratorio decisionale: risolvere i conflitti tra principi

```oca-lab
{
  "id": "itil-l-4-2b-conflict-branch",
  "type": "branch",
  "title": "Risolvere i conflitti tra Guiding Principles nelle prenotazioni sanitarie territoriali",
  "prompt": "Prenda due decisioni consecutive di governance bilanciando efficienza, equità di accesso, evidenze iterative e chiusura delle decisioni.",
  "trademark": "Esercizio illustrativo di governance. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "start": "c1",
  "nodes": {
    "c1": {
      "prompt": "Passaggio 1: il vendor presenta un foglio che prevede risparmi del 32% se il servizio telefonico di prenotazione chiude al lancio e tutti i pazienti passano a un modulo web automatico. I rappresentanti dei pazienti avvertono che i quartieri con poca connettività perderanno appuntamenti medici. Cosa dovrebbe decidere il service owner?",
      "choices": [
        {
          "label": "Avviare un pilota circoscritto e trasparente con gruppi di pazienti e medici: semplificare prima il modulo web, mantenere aperto il canale telefonico e pubblicare errori di prenotazione, appuntamenti mancati e lacune di accesso per quartiere",
          "outcome": "Bilancia accesso olistico, iterazione, trasparenza e semplicità",
          "verdict": "best",
          "explain": "Il pensiero olistico mostra chi sostiene i costi nascosti della chiusura del canale telefonico (appuntamenti mancati e afflusso alle cliniche senza prenotazione). Un pilota iterativo con dati di quartiere pubblici risolve il conflitto con evidenze, non con medie previsionali.",
          "next": "c2"
        },
        {
          "label": "Chiudere subito il canale telefonico sulla base del risparmio medio del 32% previsto dal vendor, così l’automazione raggiunge più rapidamente la piena operatività",
          "outcome": "Ottimizza i costi locali danneggiando i pazienti esclusi",
          "verdict": "avoid",
          "explain": "Il risparmio medio nasconde gravi danni ai gruppi esclusi e trasferisce costi maggiori a valle, tra visite mancate e accessi non programmati, violando Focus on value e Think and work holistically."
        }
      ]
    },
    "c2": {
      "prompt": "Passaggio 2: dopo sei settimane di dati pilota, le istruzioni web semplificate riducono gli errori online del 60%, mentre due quartieri dipendono ancora molto dalle prenotazioni telefoniche. Medici e responsabili concordano di mantenere un presidio telefonico mirato insieme a promemoria online semplificati. Come dovrebbe chiudere il service owner questo conflitto tra principi?",
      "choices": [
        {
          "label": "Lasciare il compromesso informale negli appunti della riunione, così i team restano flessibili senza documentazione aggiuntiva",
          "outcome": "Gli accordi non registrati diventano nuove discussioni",
          "verdict": "avoid",
          "explain": "Gli accordi informali si trasformano in ricordi discordanti e vengono rimessi in discussione alla successiva revisione del budget o al prossimo incidente."
        },
        {
          "label": "Registrare il bilanciamento scelto, le evidenze del pilota per quartiere, il responsabile della decisione e il trigger specifico per riaprire in seguito la scelta dei canali",
          "outcome": "Accordo di governance verificabile",
          "verdict": "best",
          "explain": "Un conflitto tra principi è davvero risolto quando compromesso, evidenze di supporto, responsabile nominato e trigger di riesame sono registrati, consentendo un’esecuzione chiara e una verifica successiva tramite miglioramento continuo."
        }
      ]
    }
  }
}
```
## Come funziona nella pratica

Risuelva la decisione sul canale di prenotazione attraverso un pilota visibile con salvaguardie sull'accesso.

1. Mappi la realtà corrente delle prenotazioni per quartiere, canale, tipo di errore e sforzo del personale.
2. Co-progetti il pilota con gruppi di pazienti, clinici e fornitore sotto misure di successo condivise.
3. Piloti prompt digitali mantenendo attivo l'accesso telefonico, e misuri errori più esiti dei gruppi esclusi.
4. Semplifichi il modulo di prenotazione prima di automatizzare i promemoria, usando feedback di personale e pazienti.
5. Pubblichi i risultati settimanali a tutti i gruppi e regoli il mix di canali dalle evidenze.
6. Decida il futuro dei canali solo dopo che gli esiti del pilota provano valore per ogni gruppo colpito.

```text
Record di accordo prenotazioni sanità territoriale:
- Conflitto risolto: prenotazione web automatica rispetto all’accesso telefonico nei quartieri, in 14 distretti
- Evidenze pilota: errori web ridotti del 60%; 2 distretti con poca banda ancora dipendenti dal telefono al 65%
- Bilanciamento adottato: modulo web semplificato come canale principale e sportello telefonico dedicato mantenuto per 2 distretti
- Responsabile: Community Health Access Service Owner
- Trigger di riapertura: accesso banda larga > 85% oppure divario appuntamenti mancati < 2% per 2 trimestri
```

Il pilota onora principi in competizione senza arrendersi a nessuno di essi. Semplicità e preoccupazioni sul punto di partenza plasmano la progettazione. Valore e visibilità plasmano le misure. L'analisi olistica protegge i residenti che le medie nasconderebbero. L'automazione guadagna il suo posto solo dopo che il percorso semplificato si è provato con prenotazioni reali.

| Tensione | Principio che guida | Evidenza che la risolve |
|---|---|---|
| Automazione contro accesso | Pensare in modo olistico | Risultati del pilota per quartiere |
| Velocità contro fiducia | Progredire iterativamente | Feedback visibile e tassi di errore |
| Semplicità contro controlli | Partire da dove si è | Inventario del processo corrente |

## Errori comuni

- **Dichiarare un principio vincitore.** Vittorie sbilanciate creano fallimenti che gli altri principi avevano previsto.
- **Chiudere canali su risparmi previsti.** Gli utenti esclusi pagano costi che le medie nascondono.
- **Pilotare senza misure pubblicate.** I piloti nascosti convincono solo i loro sponsor.
- **Automatizzare un modulo confuso.** La velocità applicata alla confusione moltiplica gli abbandoni.
- **Consultare dopo la decisione.** La collaborazione prima dell'impegno cambia la qualità della progettazione.

## Focus d'esame

- Riformuli i conflitti come beni in competizione con rischi nominati.
- Risolva la tensione con piloti delimitati e misure visibili concordate prima.
- Verifichi i gruppi esclusi prima di accettare affermazioni di efficienza.
- Sequenzi semplificazione e punti di partenza provati prima dell'automazione.

:::predict Come valutare la previsione di risparmio del 32% senza escludere i pazienti con poco accesso a Internet?
Come valutare la previsione di risparmio del 32% senza escludere pazienti con poca connettività? Analizzare per quartiere gli errori, gli appuntamenti mancati e l’uso dei canali telefonici; eseguire un pilota visibile mantenendo il telefono, poi registrare evidenze, owner e trigger che riapre la decisione. Le medie nascondono danni ai gruppi esclusi e costi nelle cliniche walk-in.
:::

:::exam-lens Punti d’esame per itil-4.2b
Colleghi ogni posizione ai principi guida e ai rischi che protegge. Risolva le previsioni con un pilota delimitato, misure pubbliche e analisi separata dei gruppi colpiti. Registri compromesso, evidenze, owner e trigger di revisione.
:::

## Riepilogo

- il pilota di prenotazione sanitaria Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **I conflitti sono normali e informativi**: I principi guida confliggono perché ciascuno protegge un bene diverso.
- **Il feedback risolve ciò che il dibattito non può**: L'iterazione con feedback converte la tensione tra principi in affermazioni verificabili.
- **Registri il compromesso quando i principi confliggono**: I principi confliggono nelle decisioni reali.
- **Chiuda i conflitti con una decisione registrata**: I conflitti tra principi raramente si risolvono con più dibattito.
- **Il pensiero olistico protegge gli esclusi**: L'applicazione olistica chiede chi sopporta il costo quando una scelta localmente efficiente vince.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
