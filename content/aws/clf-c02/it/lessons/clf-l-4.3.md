---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: it
title: "AWS Support e risorse tecniche: scegliere il percorso di escalation corretto"
summary: "Abbini i livelli attuali di AWS Support alle esigenze di escalation tecnica, distingua Trusted Advisor da AWS Health e individui documentazione, partner, marketplace o canale abusi."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Interruzione del checkout alle 03:00
L'API di checkout di un rivenditore regionale non è raggiungibile durante una promozione festiva. L'ingegnere di guardia ha bisogno di assistenza tecnica, di un avviso di manutenzione AWS specifico per l'account e di prove su un possibile rischio di configurazione. Il responsabile operativo chiede inoltre se il piano di supporto includa un contatto designato per le revisioni architetturali. Il team deve instradare ogni richiesta al servizio e al livello corretti anziché aprire un solo ticket generico.
:::

## Scegliere un piano di supporto dal requisito

| Piano attuale | Da usare quando il ticket richiede | Confine di servizio da ricordare |
|---|---|---|
| **Basic Support** | Assistenza account o fatturazione, aumenti di quota, documentazione, forum e visibilità base sullo stato dei servizi. | Non prevede casi tecnici con Cloud Support Engineers. Include un sottoinsieme selezionato di controlli Trusted Advisor. |
| **AWS Business Support+** | Accesso 24x7 a Cloud Support Engineers via telefono, web e chat, più oltre 500 controlli Trusted Advisor e AWS Support API. | La guida AWS attuale indica meno di 30 minuti per il contatto umano sui casi business-critical di sistema fermo. Verifichi sempre la pagina corrente del piano. |
| **AWS Enterprise Support** | Un Technical Account Manager (TAM) designato, revisioni strategiche e risposta fino a 15 minuti per casi critici di produzione. | Il TAM designato e il coinvolgimento proattivo approfondito distinguono questo livello. |
| **AWS Unified Operations** | Partnership operativa più profonda per carichi critici, con TAM designato e Domain Specialist Engineer, guida architetturale, gestione eventi e runbook. | È il livello di collaborazione più elevato, non solo un altro nome per il supporto standard. |

I diritti e i nomi dei piani sono cambiati. Al **24 dicembre 2026**, AWS elenca Basic, AWS Business Support+, AWS Enterprise Support e AWS Unified Operations come offerta attuale. I clienti esistenti su Developer Support e Business Support classico possono proseguire o passare a un piano nuovo prima del 1° gennaio 2027. I clienti Enterprise On-Ramp vengono migrati a Enterprise Support al rinnovo o in lotti periodici nel corso del 2026 con preavviso via email. AWS indica un'eccezione per GovCloud (US), dove restano disponibili i piani storici. Non presenti un nome storico come nuovo piano selezionabile in una Regione commerciale ordinaria.

Gli obiettivi di risposta pubblicati descrivono il primo contatto umano per gravità e piano, non la promessa di risoluzione completa entro quel tempo. Per avere un TAM designato occorre Enterprise Support o superiore; passare da Basic a Business Support+ apre casi tecnici ma non assegna un TAM. Nessun piano di supporto sostituisce un rollback testato.

## Instradare l'incidente verso una fonte precisa di prove

Durante il blocco del checkout separi i sintomi applicativi dagli eventi lato AWS. L'AWS Health Dashboard mostra modifiche programmate specifiche dell'account e risorse interessate; gli eventi possono essere instradati con Amazon EventBridge verso il canale incidenti. Dashboard ed EventBridge sono disponibili a tutti i clienti AWS, mentre l'accesso alla AWS Health API dipende dal piano e dalla Regione. Un evento pubblico di stato del servizio non prova che le risorse del rivenditore siano coinvolte.

AWS Trusted Advisor risponde invece a un'altra domanda: «La nostra configurazione AWS presenta problemi o opportunità di ottimizzazione?». Copre ottimizzazione costi, prestazioni, sicurezza, tolleranza ai guasti, limiti di servizio ed eccellenza operativa. Basic Support include tutti i controlli Service Limits e alcuni controlli di sicurezza e tolleranza ai guasti (talvolta con aggiornamento manuale); Business Support+, Enterprise Support e Unified Operations forniscono tutti i controlli e l'accesso API. Trusted Advisor consiglia ma non applica automaticamente ogni modifica e non è il feed di un'interruzione AWS.

Segua una sequenza semplice: annoti account, Regione, ID risorse, prima osservazione, messaggio d'errore e modifiche recenti; controlli AWS Health per eventi account; esamini dashboard pubbliche; poi telemetria operativa e rilievi Trusted Advisor. Verifichi sempre una raccomandazione nel proprio processo di change management prima della produzione.

## Trovare l'aiuto adatto all'attività

AWS Prescriptive Guidance offre pattern di migrazione, modernizzazione e operatività. AWS Knowledge Center contiene risposte a errori comuni e domande sui servizi. AWS re:Post è la piattaforma Q&A della community AWS con contributi di staff AWS e utenti. Documentazione e whitepaper sono disponibili anche senza piano tecnico a pagamento. Per un problema di produzione che richiede un ingegnere AWS occorre invece un piano con casi tecnici.

Per supporto esterno l'AWS Partner Network comprende partner di consulenza/servizi gestiti (Systems Integrator) e fornitori software (Independent Software Vendor). AWS Marketplace è il catalogo per scoprire, acquistare e distribuire software, dati e servizi di terze parti: i prodotti possono comparire sulla fattura AWS mantenendo termini di supporto propri del fornitore. AWS Professional Services sono servizi di consulenza interni di AWS.

Segnali sospetti abusi originati da risorse AWS (spam, port scanning, contenuti malevoli, DoS) al team **AWS Trust and Safety** tramite il canale dedicato, conservando IP sorgente, intervallo orario, destinazione e log senza contattare l'attore sospetto. Un normale caso di supporto non sostituisce tale segnalazione.

Per un'escalation via CLI recuperi prima i codici attuali di servizio e categoria (richiede Support API):

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## Applicare il percorso di escalation al caso checkout

Se il rivenditore conferma che il proprio endpoint RDS è irraggiungibile mentre gli health check falliscono, l'ingegnere annota ID database, Regione, ora di inizio, errore applicativo, ultima richiesta riuscita e rilascio recente. Se AWS Health mostra un evento o manutenzione RDS collegata, lo allega al ticket; l'assenza di eventi non dimostra che la configurazione applicativa sia corretta. I casi tecnici vanno aperti descrivendo impatto aziendale e prove osservate, non semplicemente «database giù».

Per accesso 24x7 agli ingegneri si adatta Business Support+; per un TAM designato alle revisioni annuali di architettura la soglia minima è Enterprise Support; Unified Operations è indicata per carichi critici con partnership operativa continua, specialisti, gestione eventi e runbook.

:::predict Un manager chiede due controlli: un avviso quando AWS pianifica una modifica su una risorsa RDS e una scansione ricorrente per storage non cifrato o altre raccomandazioni di configurazione. Quali servizi sono adatti e quale nota di piano conta per i casi tecnici?
Usi AWS Health (opzionalmente con Amazon EventBridge) per eventi lato AWS su account o risorse. Usi AWS Trusted Advisor per raccomandazioni di configurazione. Basic Support non include casi tecnici con Cloud Support Engineers; un piano tecnico a pagamento attuale come AWS Business Support+ li include. Un TAM designato fa parte di Enterprise Support.
:::

:::warning Non confondere evento, rilievo e risposta di un ingegnere
AWS Health segnala eventi AWS e risorse interessate. Trusted Advisor esamina la configurazione rispetto a controlli e raccomandazioni. Un caso di supporto offre un canale verso lo staff tecnico AWS ai clienti abilitati. Verifichi sempre ambito e prove correnti e imposti la gravità sull'impatto documentato.
:::

:::exam-lens Obiettivo clf-4.3 del CLF-C02: identificare risorse tecniche e opzioni di supporto
Basic copre assistenza account/fatturazione e aumenti di quota. Business Support+ offre casi tecnici 24x7 e tutti i controlli Trusted Advisor. Enterprise Support aggiunge un TAM designato e risposta più rapida ai casi critici di produzione. Unified Operations fornisce una guida operativa ancora più profonda. Trusted Advisor valuta la configurazione; AWS Health segnala eventi di servizio e account. Prescriptive Guidance, Knowledge Center e re:Post offrono auto-aiuto. AWS Marketplace è per prodotti di terze parti e AWS Trust and Safety gestisce le segnalazioni di abuso.
:::
