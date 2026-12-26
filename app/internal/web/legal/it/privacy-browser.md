# Informativa sulla privacy: edizione per browser

Versione 2026-12-26. Questa informativa riguarda l'edizione per browser di OpenCert Academy, cioè la versione del sito che funziona nel Suo browser e conserva i Suoi progressi sul Suo dispositivo.

> **In breve.**
>
> - **Non c'è un account** né un accesso. Se sceglie un soprannome, questo rimane nel browser in uso.
> - I Suoi **progressi restano nel Suo browser**, sul Suo dispositivo. Non ci vengono mai inviati e non possiamo vederli.
> - **Niente pubblicità, niente statistiche, niente tracciamento, niente cookie, niente script di terzi.**
> - Il sito è ospitato su **GitHub Pages**. Come ogni servizio di hosting, GitHub riceve il Suo indirizzo IP quando il browser carica una pagina (sezione 4).
> - Può **salvare, spostare e cancellare** i Suoi progressi in qualsiasi momento, dalla pagina I miei progressi.

## 1. Chi gestisce il sito

OpenCert Academy è un progetto open source. Il sito è un insieme di file semplici pubblicati dal repository del progetto su GitHub. Dietro non ci sono un nostro server, un database o un sistema di account.

## 2. Cosa resta sul Suo dispositivo

Il sito conserva alcuni elementi nella memoria del Suo browser. Restano sul Suo dispositivo e non vengono mai inviati a noi né ad altri.

| Elemento | Contenuto | Durata |
|---|---|---|
| `oca:progress` | Le lezioni segnate come completate, le Sue simulazioni d'esame (domande mostrate, risposte, punteggio, date), l'ultimo corso studiato e quando ha salvato l'ultimo file di backup. Piani di studio, percorsi formativi, cronologia dei ripassi, laboratori e progetti completati, preferiti e appunti | Finché non lo cancella |
| `oca:labs` | Identificativi dei laboratori completati e date di completamento | Finché non li cancella |
| `oca:sim:<id>` | Il punto in cui si trova in una simulazione non conclusa, così un ricaricamento non fa perdere nulla | Fino alla fine della simulazione, e al massimo 2 giorni |
| `oca:nickname`, `oca:rail` | Soprannome facoltativo e disposizione del menu laterale | Finché non li cancella |
| `oca:theme`, `oca:lang` | L'aspetto e la lingua scelti | Finché non li cancella |
| `oca:persist` | Se il browser ha accettato di conservare la memoria del sito | Finché non lo cancella |
| `oca:risk` | Che l'avviso sulla memoria è già stato mostrato in questa scheda | Fino alla chiusura della scheda |
| `oca-pages`, `oca-assets` | Copie di pagine, file di domande, font e immagini, così il sito e i corsi salvati per l'uso offline si aprono senza connessione | Finché non li cancella o il sito li sostituisce con copie più recenti |

Il sito chiede al browser di conservare questa memoria in modo permanente ("archiviazione persistente"). Decide il browser, che può comunque cancellarla, per esempio in una finestra privata o quando Lei cancella i dati di navigazione.

## 3. Il file di backup

Nella pagina I miei progressi può salvare i Suoi progressi in un file (`opencert-progress-<data>.json`) e caricarlo di nuovo in un altro browser o su un altro dispositivo. Il file viene creato dal browser e salvato dove sceglie Lei. Non viene mai caricato online. Chiunque abbia il file può leggere i Suoi progressi, quindi lo conservi come qualsiasi altro file personale.

Il file include i Suoi preferiti e appunti. Il soprannome e le risposte di una simulazione ancora in corso rimangono nel browser di origine.

## 4. Hosting: GitHub Pages

Il sito è servito da GitHub Pages, un servizio di GitHub, Inc. Quando il browser richiede una pagina, GitHub riceve la richiesta, compresi il Suo indirizzo IP e il testo user-agent del browser. GitHub dichiara di registrare l'indirizzo IP dei visitatori dei siti GitHub Pages per motivi di sicurezza. GitHub tratta questi dati secondo la propria informativa (docs.github.com, "GitHub General Privacy Statement"). Noi non riceviamo questi registri e non usiamo alcun servizio di statistiche, né di GitHub né di altri.

Il service worker che permette l'uso offline legge solo i file di questo sito. Il sito non carica nulla da altri domini: font, immagini e script arrivano tutti dallo stesso indirizzo.

## 5. Link e segnalazioni di problemi

Le lezioni rimandano alla documentazione dei produttori (per esempio pagine di Microsoft, AWS o Cisco). Quei siti hanno proprie informative sulla privacy.

I link "Segnala un problema" aprono una nuova issue nel repository del progetto su GitHub, con la domanda o la lezione già indicata. Non viene inviato nulla finché non invia Lei stesso la issue, con l'accesso al Suo account GitHub. Le issue sono pubbliche: non inserisca dati personali. Lì si applica l'informativa di GitHub.

## 6. Dati che non raccogliamo

Non raccogliamo né conserviamo dati personali che La riguardano. Quindi nessun account, nessun indirizzo email, nessun indirizzo IP, nessuna statistica d'uso, nessun cookie e nessun fingerprinting. Non vendiamo dati, non mostriamo pubblicità e non usiamo i Suoi dati per addestrare modelli di intelligenza artificiale.

## 7. Le Sue scelte e i Suoi diritti

Poiché non abbiamo dati personali che La riguardano, non c'è nulla che possiamo inviarLe, correggere o cancellare. Tutto ciò che il sito conserva è sul Suo dispositivo, sotto il Suo controllo:

- **Vederli e spostarli**: salvi un file di backup nella pagina I miei progressi.
- **Cancellarli**: usi "Cancella progressi" nella pagina I miei progressi, oppure cancelli i dati del sito nelle impostazioni del browser.
- **Conservarli**: salvi regolarmente un file di backup. Se cancella i dati del browser senza un backup, i progressi vanno persi per sempre.

Per i dati che GitHub ha sulla Sua visita, si rivolga a GitHub come indicato nella sua informativa. Può anche rivolgersi in qualsiasi momento all'autorità di protezione dei dati (in Italia, il Garante per la protezione dei dati personali).

## 8. Minori

I corsi preparano a certificazioni IT professionali. Il sito non raccoglie dati da nessuno, di nessuna età.

## 9. Modifiche a questa informativa

Se l'edizione per browser inizierà a trattare dati in modo nuovo, aggiorneremo prima questa informativa. La versione in alto indica quale informativa è in vigore.

## 10. Domande

Faccia le Sue domande su questa informativa nel repository del progetto su GitHub (il link "Segnala un problema" in fondo a ogni pagina). Le issue sono pubbliche, quindi non inserisca dati personali.
