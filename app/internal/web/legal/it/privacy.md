# Informativa sulla privacy

Versione {{VERSION}}. La presente informativa si applica dal {{VERSION}}.

> **Versione sintetica.** Questo riepilogo facilita la lettura dell'informativa. Non la sostituisce.
>
> - Raccogliamo **solo ciò che è necessario** per gestire il suo account: il suo indirizzo email, una forma protetta della sua password, le sue impostazioni e i suoi progressi di studio. Il nome visualizzato è facoltativo.
> - **Non** richiediamo genere, data di nascita, indirizzo, numero di telefono, documenti di identità né dati di pagamento.
> - **Nessuna pubblicità, nessun tracciamento, nessun cookie di analisi, nessuno script di terze parti.** Non vendiamo i suoi dati, non li condividiamo per finalità pubblicitarie e non li utilizziamo per addestrare modelli di intelligenza artificiale.
> - Può **scaricare** tutti i suoi dati ed **eliminare** autonomamente il suo account, in qualsiasi momento, dalla pagina dell'account.
> - Quando accetta i Termini di utilizzo e la presente informativa, conserviamo un **registro del consenso a prova di manomissione**. Dopo l'eliminazione dell'account tale registro viene conservato **senza il suo indirizzo email** fino a 5 anni, esclusivamente per dimostrare quanto concordato in caso di controversia legale (sezione 3).
> - **Le donazioni sono facoltative.** Si pagano su Ko-fi, non su questo sito, e non vediamo mai i dati della sua carta o del suo conto bancario (sezione 3).
> - La presente informativa è redatta in conformità al GDPR dell'UE e del Regno Unito, alla LGPD brasiliana e a normative analoghe di altri Paesi.

## 1. Chi è responsabile dei suoi dati

Il gestore di OpenCert Academy è il **titolare del trattamento** dei suoi dati personali (nella LGPD, il *controlador*). La denominazione legale e l'indirizzo postale del gestore sono indicati nella sezione 15.

Per qualsiasi domanda o richiesta in materia di protezione dei dati, può scrivere a **privacy@opencertacademy.com**. Tale indirizzo costituisce inoltre il nostro canale di comunicazione con gli interessati e con l'autorità brasiliana (ANPD) ai fini dell'articolo 41 della LGPD.

## 2. Ambito di applicazione della presente informativa

La presente informativa riguarda il sito web di OpenCert Academy, il suo account, i corsi e gli esami di pratica, nonché le email che le inviamo. Non riguarda i siti dei fornitori verso cui forniamo collegamenti (ad esempio le pagine di Microsoft, AWS o Cisco). Tali siti dispongono di proprie informative sulla privacy.

Se sceglie di fare una donazione, il pagamento avviene sulla nostra pagina Ko-fi. Ko-fi e il fornitore di pagamento che sceglie lì (per esempio Stripe o PayPal) gestiscono quel pagamento secondo le proprie informative sulla privacy.

## 3. I dati personali che trattiamo

| Categoria | Nel dettaglio | Fonte |
|---|---|---|
| Dati dell'account | Indirizzo email (obbligatorio). Password, memorizzata esclusivamente come hash Argon2id: non memorizziamo né visualizziamo mai la password in chiaro. Lingua preferita. Impostazione dell'aspetto (sistema, chiaro o scuro). | Lei, al momento della registrazione o della modifica delle impostazioni |
| Profilo facoltativo | Nome visualizzato, qualora scelga di inserirne uno. Può lasciarlo vuoto o rimuoverlo in qualsiasi momento. | Lei |
| Registro del consenso | Ogni accettazione dei Termini di utilizzo e della presente informativa: documento, versione, impronta SHA-256 del testo esatto mostrato, lingua, data e ora (UTC), modalità (ad esempio il modulo di registrazione), stringa user-agent del browser (primi 200 caratteri) e hash con chiave del suo indirizzo IP e del suo indirizzo email. Si veda "Il registro del consenso" di seguito. La sua conferma di avere almeno 16 anni (non memorizziamo la sua data di nascita). | Lei, alla registrazione e quando accetta una nuova versione |
| Dati di sicurezza | Segreto per l'accesso in due passaggi (memorizzato in forma cifrata), codici di recupero (memorizzati come hash), conteggio dei tentativi di accesso falliti e tempi di blocco, collegamenti monouso per la conferma dell'email e la reimpostazione della password (memorizzati come hash). | Generati dalla piattaforma |
| Dati di sessione | Un identificatore di sessione (memorizzato come hash), la data di avvio e di ultimo utilizzo della sessione e la stringa user-agent del browser, affinché possa visualizzare e terminare le sue sessioni nella pagina dell'account. | Il suo browser |
| Dati di apprendimento | Lezioni contrassegnate come completate. Esami di pratica svolti: le domande mostrate, le sue risposte, il punteggio complessivo e per dominio, gli orari di inizio e fine. | Il suo utilizzo della piattaforma |
| Segnalazioni di problemi | Il testo scritto quando segnala un problema relativo a una lezione o a una domanda, insieme all'elemento e alla lingua. | Lei |
| Email di servizio | Le email che le inviamo: conferma dell'email, reimpostazione della password, avvisi di sicurezza, avviso di inattività. | Generati dalla piattaforma |
| Dati tecnici | Il suo indirizzo IP. Lo utilizziamo solo in memoria, come breve hash, per limitare gli abusi (ad esempio troppi tentativi di accesso). Non è memorizzato in forma leggibile nel nostro database né nei nostri log; il registro del consenso conserva solo un suo hash con chiave (si veda sotto). I log del nostro server conservano solo il metodo, il percorso della pagina, lo stato e la durata di ciascuna richiesta. | Il suo dispositivo |
| Messaggi di contatto | Ciò che invia tramite la pagina Contatti: nome, indirizzo e-mail, argomento, oggetto, messaggio, lingua della pagina e data. Se al momento dell'invio ha effettuato l'accesso, il messaggio è collegato anche al suo account. | Lei |
| Dati delle donazioni | Se dona tramite Ko-fi: l'importo, la data e il nome, il messaggio e l'indirizzo e-mail che Ko-fi trasmette a chi riceve una donazione. Non riceviamo mai i dati della sua carta o del suo conto bancario. | Ko-fi, quando dona |

### Il registro del consenso

Dobbiamo poter dimostrare che lei ha accettato i Termini di utilizzo e la presente informativa, in quale versione e in quale data. A tal fine manteniamo un registro del consenso:

- **Cosa contiene.** Una voce per documento ogni volta che lo accetta (alla registrazione, o nuovamente dopo una modifica dei documenti) e una voce per documento quando elimina il suo account ("revocato all'eliminazione"). Ciascuna voce include i campi elencati nella tabella precedente.
- **Nessun IP o email leggibile.** Il suo indirizzo IP e il suo indirizzo email sono memorizzati esclusivamente come **hash con chiave** (HMAC-SHA256 con una chiave segreta custodita solo sul nostro server). Un hash con chiave non può essere riconvertito nell'indirizzo originale. Consente solo di verificare se un determinato indirizzo corrisponde, ad esempio qualora lei, o un'autorità giudiziaria, chieda informazioni su uno specifico account.
- **A prova di manomissione.** Le voci possono essere solo aggiunte. Il database rifiuta modifiche ed eliminazioni e ogni voce contiene un hash della voce precedente (una catena di hash). Qualsiasi successiva modifica, rimozione o riordinamento interrompe la catena, che verifichiamo regolarmente.
- **Dopo l'eliminazione dell'account.** Le voci rimangono, ma il collegamento al suo account viene rimosso. Conservano solo le versioni dei documenti, le date, la modalità, il testo del browser e gli hash con chiave. Le conserviamo per **5 anni dopo l'eliminazione dell'account** (il consueto termine di prescrizione per le azioni legali), dopodiché le eliminiamo.
- **Perché.** Per adempiere al nostro obbligo legale di dimostrare il consenso e l'accettazione (GDPR art. 5(2) e 7(1); LGPD art. 8, paragrafo 2) e per accertare, esercitare o difendere un diritto in sede giudiziaria (GDPR art. 6(1)(c) e (f), art. 17(3)(b) ed (e); LGPD art. 7, II e VI, e art. 16, I).
- **Il suo accesso.** La pagina del suo account elenca gli accordi accettati e il download dei dati include il registro completo.

### Verifica della password rispetto a violazioni note

Quando sceglie una password, verifichiamo se compare in violazioni di dati note utilizzando il servizio "Pwned Passwords" di Have I Been Pwned. Inviamo esclusivamente i **primi 5 caratteri di un hash SHA-1** della password. La password stessa e il suo indirizzo email non vengono mai inviati e il servizio non può risalire alla sua password da tale prefisso.

## 4. Dati che non raccogliamo

- **Non** richiediamo genere, data di nascita, indirizzo di residenza, numero di telefono, fotografia, documenti di identità né dati di pagamento.
- **Non** trattiamo categorie particolari di dati personali (quali dati relativi alla salute, alla religione, all'origine etnica, alle opinioni politiche, all'orientamento sessuale o dati biometrici). La preghiamo di non inserire tali informazioni nel nome visualizzato o nelle segnalazioni di problemi.
- **Non** utilizziamo tracker pubblicitari, analitici o di social media, pixel, tecniche di fingerprinting né script di terze parti.
- **Non** vendiamo né concediamo in locazione dati personali e non li condividiamo per pubblicità comportamentale cross-context.
- **Non** utilizziamo i suoi dati personali per addestrare modelli di intelligenza artificiale.

Qualora in futuro desiderassimo raccogliere ulteriori dati, ad esempio per certificati a pagamento, aggiorneremo preventivamente la presente informativa indicandole cosa cambia e perché.

## 5. Finalità del trattamento e base giuridica

| Finalità | Dati utilizzati | Base giuridica ai sensi del GDPR | Base giuridica ai sensi della LGPD |
|---|---|---|---|
| Creare e gestire il suo account, mostrare i corsi, salvare i progressi e gli esami di pratica | Dati dell'account, profilo, apprendimento, sessione | Esecuzione di un contratto, art. 6(1)(b) | Esecuzione di un contratto, art. 7, V |
| Inviare email di servizio (conferma, reimpostazione della password, avvisi di sicurezza) | Indirizzo email, email di servizio | Esecuzione di un contratto, art. 6(1)(b) | Esecuzione di un contratto, art. 7, V |
| Mantenere sicuri gli account e il servizio: protezione dell'accesso, accesso in due passaggi, verifica delle violazioni, limiti agli abusi, log | Dati di sicurezza, sessione e dati tecnici | Legittimo interesse (un servizio sicuro per tutti), art. 6(1)(f) | Legittimo interesse, art. 7, IX, ed esecuzione di un contratto |
| Conservare la prova di quali termini e informativa sono stati accettati, anche dopo l'eliminazione | Registro del consenso | Obbligo legale di dimostrare il consenso, art. 6(1)(c) in combinato disposto con art. 5(2) e 7(1); legittimo interesse all'accertamento e alla difesa di diritti in sede giudiziaria, art. 6(1)(f) | Obbligo legale, art. 7, II, con art. 8, §2; esercizio regolare di diritti in procedimenti giudiziari, amministrativi o arbitrali, art. 7, VI; conservazione ai sensi dell'art. 16, I |
| Applicare le regole di conservazione (account non confermati e inattivi, avviso di inattività) | Indirizzo email, date dell'account e di utilizzo | Obbligo legale di limitazione della conservazione, art. 6(1)(c) in combinato disposto con art. 5(1)(e) | Termine del trattamento, art. 15 e 16 |
| Gestire le segnalazioni di problemi e migliorare i contenuti | Segnalazioni di problemi | Legittimo interesse (contenuti accurati), art. 6(1)(f) | Legittimo interesse, art. 7, IX |
| Rispondere alle sue richieste e adempiere agli obblighi di legge | Qualsiasi dato necessario per la richiesta | Obbligo legale, art. 6(1)(c) | Obbligo legale o regolamentare, art. 7, II |
| Rispondere ai messaggi inviati tramite la pagina Contatti | Messaggi di contatto | Legittimo interesse (rispondere a chi ci scrive), art. 6(1)(f) | Legittimo interesse, art. 7, IX |
| Tenere le registrazioni contabili delle donazioni e ringraziare chi dona | Dati delle donazioni | Obbligo legale di conservare registrazioni contabili e fiscali, art. 6(1)(c); legittimo interesse per ringraziarla, art. 6(1)(f) | Obbligo legale o regolamentare, art. 7, II; legittimo interesse, art. 7, IX |

Nei casi in cui ci basiamo sul legittimo interesse, abbiamo verificato che su tali interessi non prevalgano i suoi diritti. Può opporsi in qualsiasi momento (sezione 10).

## 6. Cookie e memoria del browser

Utilizziamo esclusivamente cookie di prima parte necessari al funzionamento del sito o destinati a ricordare una scelta da lei effettuata. Nessuno di essi effettua tracciamento e nessuno viene condiviso con terzi. Per questo motivo non mostriamo alcun banner sui cookie.

| Cookie | Finalità | Durata |
|---|---|---|
| `oca_session` (`__Host-oca_session` in produzione) | Mantiene attivo l'accesso | 30 giorni, oppure fino alla disconnessione |
| `oca_csrf` (`__Host-oca_csrf` in produzione) | Protegge i moduli da attacchi cross-site request forgery | Fino alla chiusura del browser |
| `lang` | Ricorda la lingua selezionata | 1 anno |
| `oca_theme` | Ricorda l'aspetto selezionato (sistema, chiaro o scuro) | 1 anno |

Quando ha effettuato l'accesso, la lingua e l'aspetto vengono salvati anche nel suo account, così da seguirla sugli altri dispositivi.

Il sito conserva anche due piccoli elementi nella memoria locale del suo browser. Restano sul suo dispositivo, non ci vengono mai inviati e può rimuoverli in qualsiasi momento con "Cancella i dati su questo dispositivo" nella pagina del suo account, oppure nelle impostazioni del browser.

| Elemento | Finalità | Durata |
|---|---|---|
| `oca:sim:<id>` | Conserva le sue risposte in un esame di prova non concluso, così un ricaricamento o una scheda chiusa non fanno perdere nulla | Fino all'invio dell'esame, al massimo 2 giorni |
| `oca:support` | Ricorda quando ha chiuso il promemoria per le donazioni e da quanto tempo sta leggendo, così il promemoria compare di rado | Finché non lo cancella |

## 7. Destinatari dei dati

Non vendiamo né cediamo i suoi dati a terzi per loro finalità proprie. Ci avvaliamo di un numero ristretto di fornitori di servizi (**responsabili del trattamento**, nella LGPD *operadores*) che trattano i dati esclusivamente secondo le nostre istruzioni e in forza di un accordo sul trattamento dei dati:

| Tipo di fornitore | Dati trattati | Finalità |
|---|---|---|
| Fornitore di hosting (server virtuale) | Tutti i dati memorizzati dalla piattaforma | Gestire il funzionamento della piattaforma |
| Rete di distribuzione dei contenuti e sicurezza (Cloudflare) | Indirizzo IP e dati delle richieste, in transito | Distribuire rapidamente le pagine e bloccare gli attacchi |
| Servizio di invio email (ad esempio Amazon SES) | Indirizzo email e contenuto delle email | Inviare le email di servizio |
| Have I Been Pwned | Solo prefisso di hash di 5 caratteri (non è un dato personale) | Verifica della compromissione della password |
| Fornitore della casella e-mail del nostro team | Messaggi di contatto inoltrati al nostro team | Per leggere il suo messaggio e rispondere |

I nomi e le sedi dei fornitori di hosting e di posta elettronica saranno indicati qui prima del lancio pubblico.

Possiamo inoltre comunicare dati qualora richiesto dalla legge, ad esempio per ottemperare a un provvedimento giudiziario valido, e solo nella misura strettamente necessaria. Qualora la piattaforma dovesse essere trasferita a un altro gestore, la informeremo prima del trasferimento dei suoi dati e potrà eliminare preventivamente il suo account.

Ko-fi non è uno dei nostri fornitori di servizi. Quando dona, Ko-fi e il suo fornitore di pagamento agiscono come titolari autonomi del trattamento, secondo le proprie informative sulla privacy. Riceviamo solo i dati della donazione elencati nella sezione 3.

## 8. Trasferimenti internazionali

Alcuni fornitori possono trattare i dati al di fuori del suo Paese, ad esempio negli Stati Uniti. Quando i dati lasciano lo Spazio Economico Europeo, il Regno Unito o il Brasile, li proteggiamo mediante uno degli strumenti riconosciuti dalla legge: una decisione di adeguatezza (come l'EU-US Data Privacy Framework, per i fornitori certificati), le Clausole Contrattuali Standard della Commissione Europea, l'International Data Transfer Addendum del Regno Unito o le clausole contrattuali standard approvate dall'ANPD. Può richiederci copia delle garanzie applicabili.

## 9. Periodo di conservazione dei dati

| Dati | Periodo di conservazione |
|---|---|
| Account, profilo, dati di apprendimento | Fino all'eliminazione dell'account. L'eliminazione li rimuove immediatamente dal database attivo. |
| Account il cui indirizzo email non viene mai confermato | Eliminati automaticamente 30 giorni dopo la registrazione |
| Account non utilizzati per 24 mesi | Inviamo un avviso via email. L'account viene eliminato 30 giorni dopo l'avviso, salvo accesso effettuato prima di tale termine. |
| Registro del consenso | Finché esiste il suo account e per 5 anni dopo l'eliminazione dell'account, senza il collegamento al suo account (si veda "Il registro del consenso" nella sezione 3) |
| Backup | Sovrascritti entro 35 giorni |
| Sessioni | Fino alla disconnessione, alla chiusura della sessione nella pagina dell'account o al decorso di 30 giorni. Le sessioni scadute vengono eliminate automaticamente. |
| Collegamenti monouso | 24 ore (conferma dell'email) o 1 ora (reimpostazione della password), inutilizzabili dopo il primo utilizzo ed eliminati automaticamente alla scadenza |
| Contatori di accessi falliti | Azzerati dopo un accesso riuscito |
| Segnalazioni di problemi | Conservate per la manutenzione dei contenuti. All'eliminazione dell'account, il collegamento tra la segnalazione e lei viene rimosso e rimane solo il testo. |
| Log del server (senza indirizzo IP) | Al massimo 30 giorni |
| Dati per la limitazione degli abusi (IP con hash) | Solo in memoria, per al massimo un'ora |
| Messaggi di contatto | 12 mesi dopo l'invio, poi cancellati automaticamente |
| Dati delle donazioni | Per il tempo richiesto dalla normativa contabile e fiscale (spesso fino a 10 anni) |

## 10. I suoi diritti

A seconda del Paese in cui risiede, dispone di alcuni o di tutti i seguenti diritti:

- **Accesso**: ottenere copia dei suoi dati.
- **Rettifica**: correggere dati inesatti.
- **Cancellazione**: ottenere l'eliminazione dei suoi dati.
- **Limitazione**: chiederci di limitare le modalità con cui utilizziamo i suoi dati.
- **Portabilità**: ricevere i suoi dati in un formato leggibile da dispositivo automatico.
- **Opposizione**: opporsi al trattamento basato sul legittimo interesse.
- **Revoca del consenso**: laddove il trattamento si basi sul consenso, in qualsiasi momento, senza pregiudicare il trattamento precedente. Può porre fine alla sua accettazione dei Termini di utilizzo e della presente informativa in qualsiasi momento eliminando il suo account; il registro del consenso conserva quindi una voce "revocato all'eliminazione" come descritto nella sezione 3. Poiché il registro risponde a un obbligo legale e alla difesa di diritti in sede giudiziaria, non viene cancellato su richiesta durante il suo periodo di conservazione, ma può sempre ottenerne copia.
- **Informazione**: conoscere quali fornitori ricevono i suoi dati e gli effetti del mancato conferimento dei dati.
- **Reclamo**: proporre reclamo a un'autorità di protezione dei dati.

Ai sensi della **LGPD** (art. 18) può inoltre chiedere conferma dell'esistenza del trattamento dei suoi dati e l'anonimizzazione, il blocco o la cancellazione dei dati non necessari. Ai sensi della legge della **California** può chiedere di conoscere, eliminare e correggere i suoi dati; non vendiamo né condividiamo dati personali e non le riserveremo mai alcun trattamento differenziato per l'esercizio dei suoi diritti.

**In autonomia.** Nella pagina del suo account può scaricare tutti i suoi dati in formato JSON, modificare il nome e le impostazioni, terminare le sessioni ed eliminare il suo account.

**Oppure scrivendoci** a privacy@opencertacademy.com. Rispondiamo entro un mese (GDPR) ed entro 15 giorni per una richiesta LGPD di conferma completa e accesso. Potremmo chiederle di confermare la richiesta dall'indirizzo email associato all'account, affinché nessun altro possa ottenere i suoi dati.

**Autorità.** Nell'UE può contattare l'autorità di protezione dei dati del suo Paese (elenco su edpb.europa.eu; in Italia il Garante per la protezione dei dati personali). Nel Regno Unito l'ICO (ico.org.uk). In Brasile l'ANPD (gov.br/anpd). Può rivolgersi a un'autorità in qualsiasi momento, ma apprezziamo la possibilità di risolvere prima il problema direttamente.

## 11. Sicurezza

Proteggiamo i suoi dati con misure adeguate al rischio, tra cui: HTTPS ovunque con HSTS; password sottoposte ad hash con Argon2id e verificate rispetto a violazioni note; accesso in due passaggi facoltativo; segreti per l'accesso in due passaggi memorizzati in forma cifrata; token di sessione e monouso memorizzati esclusivamente come hash; protezione contro gli attacchi cross-site; rigorosa politica di sicurezza dei contenuti senza script di terze parti; limiti di frequenza e blocco dell'account; log minimi senza indirizzi IP; e un registro del consenso di sola aggiunta con catena di hash che memorizza gli indirizzi IP ed email esclusivamente come hash con chiave.

Nessun sistema è perfettamente sicuro. Qualora una violazione dei dati personali comporti un rischio per i suoi diritti, informeremo l'autorità competente (entro 72 ore ai sensi del GDPR ed entro il termine stabilito dall'ANPD) e ne daremo comunicazione a lei senza ingiustificato ritardo, con indicazioni su come comportarsi.

## 12. Minori

OpenCert Academy non è destinata ai minori di 16 anni. Per creare un account è necessario avere almeno 16 anni. Qualora venissimo a conoscenza del fatto che un account appartiene a una persona di età inferiore, provvederemo a eliminarlo.

## 13. Decisioni automatizzate

Non adottiamo nei suoi confronti decisioni basate unicamente sul trattamento automatizzato che producano effetti giuridici o incidano in modo analogo significativamente sulla sua persona. I punteggi degli esami di pratica sono calcolati automaticamente, ma costituiscono esclusivamente un riscontro per lo studio.

## 14. Modifiche alla presente informativa

Aggiorneremo la presente informativa in caso di modifiche al nostro trattamento o qualora richiesto dalla legge. Se una modifica è rilevante, la informeremo via email o sul sito prima che diventi efficace. La versione e la data riportate in alto indicano sempre l'informativa in vigore.

## 15. Contatti

- Privacy e protezione dei dati: privacy@opencertacademy.com
- Domande generali: legal@opencertacademy.com

La denominazione legale e l'indirizzo postale del gestore saranno pubblicati in questa pagina prima del lancio pubblico.
