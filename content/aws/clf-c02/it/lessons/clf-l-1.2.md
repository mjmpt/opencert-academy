---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: it
title: "Progettare bene su AWS: i sei pilastri del Well-Architected Framework"
summary: "Operational Excellence, Security, Reliability, Performance Efficiency, Cost Optimization e Sustainability, i principi di progettazione alla base e come una revisione Well-Architected trasforma i rilievi in miglioramenti."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Postmortem della piattaforma di prenotazione odontoiatrica
Una piattaforma SaaS di prenotazione per cliniche dentistiche ha subito due gravi incidenti in un trimestre: un ingegnere stanco ha compromesso un load balancer con un clic manuale in console alle 02:00, e un singolo server di database si è guastato senza standby causando un ripristino da backup di cinque ore. Nel frattempo la fattura AWS mensile è salita del 40% con traffico invariato. Una revisione con **AWS Well-Architected Framework** classifica ogni lacuna nei **sei pilastri** e trasforma i compromessi architetturali in interventi prioritari.
:::

## I sei pilastri dell'AWS Well-Architected Framework

L'**AWS Well-Architected Framework** guida i team a costruire sistemi cloud **sicuri, affidabili, efficienti, convenienti e sostenibili**. Conosca tutti i sei pilastri e riconosca a quale pilastro appartiene ogni errore o buona pratica:

| Pilastro | Obiettivo principale | Principi e pratiche distintive | Rilievo sulla piattaforma clinica |
|---|---|---|---|
| **1. Operational Excellence** | Gestire e monitorare i sistemi; migliorare continuamente i processi | Operazioni come codice, **modifiche frequenti, piccole e reversibili**, perfezionare i runbook, imparare da analisi post-incidente senza colpe | Modifica manuale in console alle 02:00 al load balancer di produzione |
| **2. Security** | Proteggere dati, identità e sistemi | Solida base di identità (minimo privilegio, MFA), tracciabilità via log, sicurezza su tutti i livelli, crittografia in transito e a riposo | Tre ingegneri condividono lo stesso login amministratore |
| **3. Reliability** | Ripristinare automaticamente dai guasti e soddisfare la domanda | Testare le procedure di ripristino, **ripristino automatico dai guasti**, scalabilità orizzontale su più AZ, smettere di stimare la capacità | Database singolo senza standby Multi-AZ; ripristini mai testati |
| **4. Performance Efficiency** | Usare le risorse di calcolo in modo efficiente al cambiare dei requisiti | Rendere accessibili tecnologie avanzate (gestite/serverless), diventare globali in pochi minuti, sperimentare i tipi di risorse corretti | Scelta di livelli ottimali di calcolo e archiviazione per la latenza |
| **5. Cost Optimization** | Evitare spese superflue garantendo valore di business | Implementare Cloud Financial Management, adottare modello a consumo, misurare l'efficienza, right-sizing e spegnimento risorse inattive | Istanze dev/test accese 24x7; picco del 40% in fattura con traffico stabile |
| **6. Sustainability** | Ridurre l'impatto ambientale ed energetico dei carichi cloud | Massimizzare l'utilizzo delle risorse, adottare servizi gestiti/condivisi, scegliere hardware efficiente, eliminare dati/log non necessari | Conservazione indefinita di log grezzi in archiviazione calda |

## Principi di progettazione cloud trasversali ai pilastri

- **Progettare per i guasti**: preveda che dischi, istanze e AZ possano guastarsi e progetti il failover automatico.
- **Disaccoppiare i componenti**: inserisca code (come Amazon SQS) tra i livelli affinché un worker lento non blocchi il frontend.
- **Implementare l'elasticità e pensare in parallelo**: scali orizzontalmente con più istanze ben dimensionate anziché acquistare un unico server enorme.
- **Automatizzare**: distribuisca tramite Infrastructure as Code e pipeline CI/CD così ogni modifica è ripetibile e reversibile.

## Condurre revisioni con lo strumento gratuito AWS Well-Architected Tool

L'**AWS Well-Architected Tool** nella AWS Management Console è **gratuito** e supporta **Lens** specializzate (come Serverless, SaaS o Generative AI). Una revisione è un confronto architetturale costruttivo, non un audit superato/bocciato, che evidenzia **High-Risk Issues (HRIs)**, registra compromessi consapevoli tra pilastri e traccia i progressi attraverso **milestone** salvate.

```text
Prime 3 correzioni della revisione Well-Architected della app di prenotazione:
1. Reliability:            Attivare DB Multi-AZ in standby + esercitazioni trimestrali di ripristino (compromesso: costo DB più alto accettato)
2. Operational Excellence: Sostituire le modifiche manuali in console con pipeline Infrastructure as Code revisionate
3. Cost Optimization:      Arrestare automaticamente gli ambienti dev/test fuori dall'orario lavorativo
Prossimo sprint (Security): Ritirare il login admin condiviso -> account individuali IAM Identity Center + MFA
```

## Verificare la revisione clinica prima di dare priorità a un rilievo

L'AWS Well-Architected Tool registra le risposte di revisione per un workload nominato. Un controllo di sola lettura conferma che il team clinico stia osservando il workload corretto e poi esamina soltanto i riepiloghi delle risposte del pilastro Reliability. Il fixture seguente usa un ID fittizio e output simulati localmente. Questi comandi non aggiornano alcun workload, non cambiano risposte, non creano milestone e non inviano richieste ad AWS. In un account reale utilizzi un'identità autorizzata di sola lettura e verifichi Regione e proprietario prima di affidarsi al risultato.

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "Ispezionare la revisione Well-Architected della clinica",
  "prompt": "Confermi il workload Dental Booking Platform e il proprietario in us-east-1. Quindi elenchi solo le risposte del pilastro Reliability per la lens Well-Architected.",
  "trademark": "Fixture locale illustrativo AWS CLI basato sulla documentazione AWS CLI. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "Verifica di sola lettura AWS CloudShell",
  "envBadge": "Fixture locale simulato",
  "welcome": "Istantanea revisione clinica. Workload atteso: Dental Booking Platform, proprietario Clinic Cloud Team, Regione us-east-1. Nessuna richiesta AWS viene inviata.",
  "helpText": "Attività 1 conferma nome del workload, proprietario e Regione. Attività 2 legge le risposte Reliability nella revisione corrente. Nessuna attività crea una milestone Well-Architected o salva modifiche in AWS.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "Attività 1: identifichi il workload della clinica. Verifichi che WorkloadId sia l'ID del fixture, WorkloadName sia Dental Booking Platform, ReviewOwner sia Clinic Cloud Team e AwsRegions contenga us-east-1.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "Nome, proprietario, ID e Regione del workload corrispondono al ticket della clinica. Questo conferma quale revisione ha interrogato; non dimostra che l'architettura rispetti già la pratica del pilastro.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Verifichi prima il nome del workload e il proprietario della revisione. Ispezioni solo dopo le risposte del pilastro per questo esatto ID e Regione."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "Mantenga l'ID esatto del workload, la Regione us-east-1 e i campi di query così da poter controllare nome, proprietario e ambito."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "Attività 2: dopo il controllo di identità, elenchi le risposte della lens Well-Architected di questo workload per il pilastro Reliability e ispezioni i valori di rischio restituiti.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "La query è limitata a Reliability e restituisce due riepiloghi simulati. HIGH e MEDIUM sono valori di rischio della revisione, non probabilità di interruzione, risultati di test o prova che un controllo funzioni. Legga la risposta completa e le prove a supporto prima di definire una priorità.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "L'ID del workload appartiene a us-east-1. Un ResourceNotFoundException in us-west-2 non fornisce informazioni sulle risposte Reliability nella Regione corretta."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security è un altro pilastro. Questa attività richiede prove Reliability, quindi usi --pillar-id reliability."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Mantenga l'ID verificato del workload, la Regione, l'alias ufficiale wellarchitected, il pilastro reliability e i cinque campi richiesti."
        }
      ]
    }
  ]
}
```

I due comandi rispondono a domande diverse. `get-workload` controlla il record del workload, compresi nome, proprietario della revisione e Regioni AWS associate. `list-answers` restituisce i riepiloghi per una lens selezionata con `PillarId`, `QuestionTitle`, applicabilità e un valore di rischio come `HIGH` o `MEDIUM`. Le stringhe `QuestionId` in questo output simulato sono ID fittizi della clinica, non ID ufficiali di best practice AWS. Una valutazione `HIGH` è un rilievo da indagare, non una probabilità misurata di guasto, e un riepilogo non sostituisce un test di ripristino. Per il rilievo sul database la clinica necessita ancora di un'esercitazione controllata di restore che misuri il tempo di recupero e verifichi prenotazioni di esempio. Definisca una condizione di arresto e un percorso di ripristino testato prima di ogni modifica in produzione.

## Trasformare i rilievi dei sei pilastri in un piano di intervento ordinato

Il team clinico dovrebbe evitare di trattare ogni risposta della revisione come ugualmente urgente. Può ordinare il lavoro per impatto sui clienti, probabilità e tempo necessario a ridurre l'esposizione, assegnando un responsabile e una prova a ogni voce. In questo incidente il primo sprint affronta Reliability perché un ripristino di cinque ore blocca direttamente le prenotazioni. Il team testa il ripristino da un backup recente in un ambiente isolato, registra il tempo di recupero e verifica la presenza di una prenotazione di esempio e del relativo log di audit. Solo dopo che la procedura è ripetibile programma il passaggio a Multi-AZ. Uno standby riduce l'impatto di un guasto di AZ, ma non sostituisce backup né test di ripristino.

La seconda priorità è Operational Excellence. La modifica al load balancer che ha causato l'incidente delle 02:00 dovrebbe passare a una pipeline Infrastructure as Code revisionata. Un ambiente di test o staging può convalidare la modifica prima della produzione e la distribuzione dovrebbe supportare una versione precedente nota. Come prove valgono un rilascio riuscito, un esercizio di rollback e una traccia di audit che identifichi revisore e operatore. Questo riduce le variazioni manuali, ma non dimostra da solo la sicurezza dell'app o il ripristino del database.

La terza priorità analizza l'aumento del 40% in fattura a traffico invariato. Cost Explorer aiuta il proprietario a raggruppare la spesa per servizio, account o tag. Il team dovrebbe confrontare periodi uguali e verificare istanze di sviluppo inattive, crescita dello storage e trasferimenti dati imprevisti prima di toccare la capacità produttiva. Un obiettivo può essere spiegare almeno il 95% della spesa mensile per proprietario e servizio e spegnere un ambiente di sviluppo fuori dalla finestra approvata. È un controllo interno della clinica, non una soglia del framework.

Anche Security e Sustainability ricevono azioni tracciate pur non essendo la prima modifica in produzione. Per Security sostituisca l'identità amministratore condivisa con identità nominative, MFA e ruoli con minimo privilegio, poi verifichi che CloudTrail registri principal distinti. Per Sustainability definisca una regola di conservazione per i log grezzi e verifichi se le query dispongono ancora dei dati necessari dopo lo spostamento o la scadenza delle copie più vecchie. Per Performance Efficiency esegua un test di carico su una ricerca appuntamenti tipica e confronti la configurazione scelta con l'obiettivo di latenza. Non scelga un'istanza più grande guardando solo la CPU se la latenza dipende da attese sul database o da un servizio esterno lento.

Un foglio di lavoro pratico ha quindi sei righe, ciascuna con descrizione del rischio, prove, proprietario, scadenza e nuovo test. Lo strumento registra risposte e milestone, mentre il team resta responsabile di confermare l'efficacia di ogni intervento. Un rilievo ad alto rischio stimola indagine e priorità, non prova un guasto attuale. Allo stesso modo, accettare un compromesso dovrebbe includere motivazione e condizione di riesame.

:::predict Preveda prima di controllare: un team aggiunge un database Multi-AZ in standby per migliorare il ripristino dopo un guasto di istanza o di zona, accettando il raddoppio della stima. Quali due pilastri sono in compromesso deliberato e quale strumento gratuito della console AWS traccia questa decisione e le milestone?
**Reliability** (guadagnata) contro **Cost Optimization** (sacrificata), documentate e tracciate tramite l'**AWS Well-Architected Tool** gratuito.
:::

:::warning Errori comuni d'esame sul Well-Architected Framework
- **Inserire crittografia o IAM sotto Reliability**: identità, logging e crittografia appartengono a **Security**; failover, backup e ripristino appartengono a **Reliability**.
- **Dimenticare Sustainability**: è il sesto pilastro e compare spesso in domande su massimizzazione dell'utilizzo, eliminazione di dati obsoleti o scelta di istanze efficienti dal punto di vista energetico.
- **Confondere Performance Efficiency con Cost Optimization**: scegliere risorse di calcolo o serverless più veloci per migliorare la latenza è **Performance Efficiency**; ridurre la spesa a parità di valore di business è **Cost Optimization**.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 1 (clf-1.2)
- Memorizzi tutti i **sei pilastri**: **Operational Excellence**, **Security**, **Reliability**, **Performance Efficiency**, **Cost Optimization** e **Sustainability**.
- Associ correttamente le pratiche: operazioni come codice / piccole modifiche reversibili -> **Operational Excellence**; failover testato e Multi-AZ -> **Reliability**; minimo privilegio e crittografia -> **Security**; massimizzare l'utilizzo ed eliminare dati inutilizzati -> **Sustainability**.
- Ricordi che l'**AWS Well-Architected Tool** è **gratuito**, usa **Lens**, individua rischi High/Medium e registra compromessi e milestone.
:::
