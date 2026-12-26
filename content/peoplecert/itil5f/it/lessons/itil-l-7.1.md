---
id: "itil-l-7.1"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-7.1"]
lang: "it"
title: "ITIL con DevOps"
summary: "Spiegare come ITIL e DevOps si completano a vicenda nel ciclo di vita di prodotto e servizio."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/help-and-support/faq-itil"
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Stallo tra pipeline di rilascio e comitato cambiamenti
Un team rilascia e testa più volte al giorno, ma le release aspettano tre settimane il CAB mensile. Operations teme deploy senza dashboard, runbook e rollback provato. ITIL e DevOps devono lavorare insieme nello stesso ciclo di vita, combinando velocità, evidenze e obiettivi di servizio.
:::

## Ciò che deve sapere

### Un unico ciclo di vita, forze complementari

ITIL e DevOps sono complementari quando applicati attraverso un unico ciclo di vita di prodotto e servizio. DevOps contribuisce con feedback veloce, pipeline automatizzate di costruzione e test, infrastructure as code e proprietà stretta dell'esito da parte dei team di prodotto. ITIL contribuisce con obiettivi di servizio, governance, disciplina su fornitori e rischio, e pratiche strutturate per incidenti, problemi, cambiamenti e miglioramento continuo. Nessuno sostituisce l'altro. DevOps senza disciplina di servizio rilascia velocemente in debito operativo. ITIL senza feedback DevOps governa una pipeline lenta che impara troppo tardi.

Scelga la complementarità rispetto alla sostituzione. Le opzioni d'esame che forzano una scelta tra ITIL e DevOps di solito descrivono la trappola, non la risposta.

### Dove le pratiche si incastrano

Le pratiche ITIL si incastrano con le routine DevOps in punti concreti. L'abilitazione dei cambiamenti consuma evidenze della pipeline come test automatizzati, revisione tra pari e storia delle distribuzioni invece di raccogliere firme. La gestione degli incidenti alimenta i backlog di prodotto con dati sulle cause di fallimento, mentre la gestione dei problemi trasforma gli incidenti ripetuti in correzioni ingegneristiche. Gli obiettivi di livello di servizio fissano target di affidabilità contro cui le pipeline testano. Le revisioni di miglioramento continuo combinano metriche di erogazione con esiti di servizio, così velocità e stabilità migliorano insieme invece di scambiarsi.

Nomini il punto di incastro in uno scenario: evidenze della pipeline nelle decisioni sui cambiamenti, dati sugli incidenti negli elementi del backlog, obiettivi di servizio nei test della pipeline.

### La responsabilità condivisa batte i muri dei passaggi

La proprietà in stile DevOps significa che i team di prodotto portano i servizi nell'esercizio con monitoraggio, runbook e prontezza del supporto integrati. La proprietà di servizio ITIL significa che un responsabile nominato osserva esiti, esperienza e miglioramento continuo attraverso fornitori e team. La combinazione rimuove il muro in cui lo sviluppo dichiara finito e le operazioni ereditano sorprese. Turni di reperibilità, revisioni senza colpa e obiettivi di servizio posseduti congiuntamente rendono reale il modello condiviso. La governance assicura poi esiti e rischio senza ricostruire il muro in forma cartacea.

Preferisca le opzioni con proprietà congiunta, obiettivi condivisi e cicli di feedback. Respinga i modelli di passaggio in cui ogni lato ottimizza solo la propria fase.

### L'automazione serve esiti governati

L'automazione della pipeline eccelle nelle meccaniche ripetibili: costruzione, test, distribuzione e ritorno indietro. La governance ITIL decide quali esiti l'automazione deve provare prima del rilascio e quali rischi richiedono giudizio umano. Le evidenze automatizzate permettono all'abilitazione dei cambiamenti di muoversi alla velocità della pipeline mantenendo la qualità di audit. Pratiche di affidabilità come i budget di errore trasformano gli obiettivi di servizio in decisioni di rilascio. La coppia funziona quando l'automazione fornisce evidenze e la governance fornisce soglie, invece che uno dei lati rivendichi l'intero lavoro.

Abbini ogni affermazione sull'automazione all'esito governato che prova. La velocità con evidenze è il modello complementare.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per il blocco dei rilasci del gruppo software e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Come funziona nella pratica

Incastri una pipeline DevOps con le pratiche ITIL per un servizio digitale.

1. Definisca obiettivi di servizio e budget di errore con il service owner prima che inizi il lavoro sulla pipeline.
2. Colleghi le evidenze della pipeline (test, revisioni, storia delle distribuzioni) alle decisioni di abilitazione dei cambiamenti.
3. Instradi incidenti e fallimenti ripetuti nel backlog di prodotto con dati sulle cause allegati.
4. Metta monitoraggio, runbook e test di ritorno indietro nella definizione di done per ogni rilascio.
5. Revisioni metriche di erogazione accanto agli esiti di servizio in un unico forum di miglioramento continuo.
6. Mantenga un service owner nominato responsabile degli esiti attraverso costruzione, esercizio e parti dei fornitori.

```text
Contratto rilascio DevOps + ITIL interbloccato:
- Obiettivo servizio: SLO checkout 99.9% e budget errori mensile definiti dal Service Owner
- Prova pipeline: test automatici, scansione sicurezza, peer review e rollback verificato
- Regola change: livello standard autorizzato automaticamente se la pipeline passa e il budget errori > 20%
- Ciclo feedback: incidenti P1/P2 e record Problem collegati automaticamente al backlog dello sprint successivo
```

Rilegga il modello: DevOps fornisce feedback veloce ed evidenziato dentro il ciclo di vita. ITIL fornisce obiettivi, governance e pratiche che trasformano quel feedback in esiti di servizio affidabili. Gli scenari premiano i punti di incastro, evidenze nei cambiamenti, fallimenti nel backlog, obiettivi nei test. Gli scenari puniscono i muri dei passaggi e la rivalità di processo, perché entrambi rallentano l'apprendimento mentre i consumatori sentono il ritardo.

| Capacità | Contributo DevOps | Contributo ITIL |
|---|---|---|
| Decisioni di rilascio | Test automatizzati ed evidenze di distribuzione | Livelli di rischio e governance dei cambiamenti |
| Affidabilità | Osservabilità e ritorno indietro veloce | Obiettivi di servizio e budget di errore |
| Cicli di apprendimento | Revisioni senza colpa e feedback rapido | Gestione dei problemi e miglioramento continuo |

## Errori comuni

- **Presentare ITIL o DevOps come vincitore.** Il ciclo di vita richiede insieme velocità di feedback e disciplina di servizio.
- **Comitati cartacei sui cambiamenti sopra le evidenze della pipeline.** Le decisioni basate sulle evidenze sono più veloci e più verificabili.
- **Consegnare build finite oltre i muri.** La proprietà deve includere l'operabilità dal primo sprint.
- **Misurare solo i conteggi delle distribuzioni.** Abbini metriche di erogazione a esiti di servizio ed esperienza.
- **Lasciare morire gli incidenti nei ticket.** I fallimenti ripetuti devono diventare correzioni nel backlog attraverso la gestione dei problemi.

## Focus d'esame

- Spieghi la complementarità: velocità di feedback DevOps con disciplina di servizio ITIL.
- Nomini incastri concreti: evidenze nei cambiamenti, incidenti nel backlog, obiettivi nei test.
- Preferisca proprietà condivisa e obiettivi congiunti ai muri dei passaggi.
- Abbini automazione a esiti governati e soglie.

:::predict Con 20 rilasci settimanali e guasti checkout doppi, quale parte dell’abbinamento ITIL e DevOps manca?
Se 20 rilasci automatici a settimana raddoppiano i guasti checkout, manca governance ITIL di affidabilità: SLO, error budget, standard di operabilità e feedback Problem Management. DevOps automatizza il build e deploy; ITIL definisce soglie e rischi da provare.
:::

:::warning Errori nell’abbinamento ITIL e DevOps
Non trattarli come alternative. Non bloccare deploy automatici a basso rischio con firme mensili se la pipeline produce evidenze adeguate. Conteggiare release misura attività, non valore. Gli incidenti ricorrenti devono alimentare il backlog engineering tramite Problem Management.
:::

:::exam-lens Punti d’esame per itil-7.1
Preferire complementarità sullo stesso ciclo di vita. Collegare evidenze CI/CD a Change Enablement, SLO e error budget ai gate, dati Incident/Problem ai backlog. Scegliere ownership condivisa con monitoraggio, runbook e rollback integrati.
:::

## Riepilogo

- il blocco dei rilasci del gruppo software Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Un unico ciclo di vita, forze complementari**: ITIL e DevOps sono complementari quando applicati attraverso un unico ciclo di vita di prodotto e servizio.
- **Dove le pratiche si incastrano**: Le pratiche ITIL si incastrano con le routine DevOps in punti concreti.
- **La responsabilità condivisa batte i muri dei passaggi**: La proprietà in stile DevOps significa che i team di prodotto portano i servizi nell'esercizio con monitoraggio, runbook e prontezza del supporto integrati.
- **L'automazione serve esiti governati**: L'automazione della pipeline eccelle nelle meccaniche ripetibili: costruzione, test, distribuzione e ritorno indietro.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
