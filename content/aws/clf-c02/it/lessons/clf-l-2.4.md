---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: it
title: "Servizi di sicurezza: Shield, WAF, GuardDuty, Inspector, Security Hub e dove trovare aiuto"
summary: "Quale servizio AWS blocca gli attacchi, quale rileva le minacce, quale trova vulnerabilità o dati sensibili, come si integrano i controlli di rete e dove trovare consigli e prodotti di sicurezza."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Piano di risposta agli incidenti per una settimana difficile
Un rivenditore online di biglietti subisce attacchi per tre giorni consecutivi: martedì arriva un'inondazione DDoS volumetrica durante la vendita di un concerto, mercoledì i log mostrano credenziali trapelate usate da un IP malevolo e giovedì emerge una CVE su una libreria non aggiornata in due server web EC2. Associare ogni minaccia al preciso **servizio AWS di protezione, rilevamento, scansione e aggregazione** offre al team operativo una difesa unitaria.
:::

## Come si stratificano i servizi di sicurezza AWS dal bordo alla visibilità centrale

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "Associare DDoS, attacchi web, minacce attive e CVE ai giusti servizi di sicurezza AWS",
  "caption": "Shield assorbe le inondazioni DDoS, WAF filtra il traffico HTTP malevolo, GuardDuty rileva minacce attive dai log, Inspector scansiona le vulnerabilità software e Security Hub aggrega ogni rilievo.",
  "trademark": "Diagramma architetturale originale di OpenCert Academy basato sulla documentazione AWS. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "nodes": [
    { "id": "sh", "role": "Difesa DDoS", "label": "AWS Shield" },
    { "id": "waf", "role": "Filtro HTTP L7", "label": "AWS WAF" },
    { "id": "gd", "role": "Rilevamento minacce", "label": "Amazon GuardDuty" },
    { "id": "insp", "role": "Scansione CVE", "label": "Amazon Inspector" },
    { "id": "hub", "role": "Vista unica", "label": "AWS Security Hub" }
  ],
  "edges": [
    { "from": "sh", "to": "waf", "label": "traffico pulito L3/L4" },
    { "from": "waf", "to": "gd", "label": "log di esecuzione" },
    { "from": "gd", "to": "hub", "label": "rilievi di minaccia" },
    { "from": "insp", "to": "hub", "label": "rilievi CVE" }
  ],
  "steps": [
    {
      "label": "1. Assorbire le inondazioni DDoS volumetriche al bordo (AWS Shield)",
      "note": "Shield Standard è automatico e gratuito per tutti gli account AWS (protezione L3/L4 su CloudFront e Route 53). Shield Advanced a pagamento aggiunge mitigazione potenziata, accesso allo Shield Response Team (SRT) e protezione dai costi di scalabilità DDoS.",
      "activeNodes": ["sh"],
      "states": { "sh": "DDoS mitigato" },
      "badge": "Shield ferma le inondazioni; WAF ispeziona i payload HTTP"
    },
    {
      "label": "2. Filtrare richieste HTTP malevole e bot (AWS WAF)",
      "note": "Collegato a CloudFront, Application Load Balancers o API Gateway, AWS WAF blocca SQL injection, XSS, bot malevoli, traffico bloccato per area geografica e IP di scraping ad alta frequenza.",
      "activeNodes": ["sh", "waf"],
      "activeEdge": "sh->waf",
      "states": { "waf": "Regole SQLi / Rate" },
      "badge": "Usi AWS Firewall Manager per applicare regole WAF/Shield su Organizations"
    },
    {
      "label": "3. Rilevare compromissioni attive dai log (Amazon GuardDuty)",
      "note": "GuardDuty analizza CloudTrail, VPC Flow Logs e log DNS con threat intelligence e ML senza agenti per segnalare chiavi compromesse, crypto-mining o IP malevoli.",
      "activeNodes": ["gd"],
      "states": { "gd": "Chiave rubata segnalata" },
      "badge": "Servizio regionale: abiliti GuardDuty in ogni Regione attiva"
    },
    {
      "label": "4. Scansionare EC2, immagini ECR e Lambda alla ricerca di CVE (Amazon Inspector)",
      "note": "Inspector scansiona continuamente istanze EC2, immagini container ECR e funzioni Lambda per individuare vulnerabilità note ed esposizioni di rete involontarie, eseguendo nuove scansioni alla pubblicazione di nuove CVE.",
      "activeNodes": ["insp"],
      "states": { "insp": "CVE su libreria obsoleta" },
      "badge": "Deve scoprire PII sensibili in S3? Abbini Amazon Macie"
    },
    {
      "label": "5. Aggregare ogni rilievo e punteggio di postura (AWS Security Hub)",
      "note": "Security Hub raccoglie i rilievi di GuardDuty, Inspector, Macie e strumenti partner in un'unica dashboard multi-account valutata rispetto a standard di sicurezza (Amazon Detective supporta l'analisi delle cause).",
      "activeNodes": ["gd", "insp", "hub"],
      "activeEdge": "insp->hub",
      "states": { "hub": "Vista postura unificata" },
      "badge": "Trasforma avvisi sparsi in una coda prioritaria di azioni"
    }
  ]
}
```

## Matrice rapida dei servizi AWS di sicurezza e supporto

| Esigenza di sicurezza | Servizio AWS esatto | Parola chiave d'esame |
|---|---|---|
| **Protezione DDoS** | **AWS Shield** (**Standard** = gratuito automatico; **Advanced** = a pagamento + SRT + protezione costi) | Inondazione DDoS, L3/L4, Shield Response Team |
| **Filtro richieste web** | **AWS WAF** (su CloudFront, ALB, API Gateway) | SQL injection, XSS, blocco IP per frequenza, controllo bot |
| **Regole firewall multi-account** | **AWS Firewall Manager** | Gestione centrale di WAF, Shield Advanced e Security Groups su AWS Organizations |
| **Rilevamento minacce attive** | **Amazon GuardDuty** | Analizza CloudTrail, VPC Flow Logs, log DNS con ML e threat intel |
| **Scansione vulnerabilità software** | **Amazon Inspector** | Scansioni automatiche CVE ed esposizione rete su **EC2, ECR, Lambda** |
| **Scoperta dati sensibili in S3** | **Amazon Macie** | Rileva PII/carte di credito e bucket esposti in **Amazon S3** |
| **Indagine sulle cause profonde** | **Amazon Detective** | Visualizza grafi di attività per capire *perché* si è verificato un rilievo |
| **Rilievi e postura centralizzati** | **AWS Security Hub** | Aggrega rilievi GuardDuty/Inspector/Macie e controlla standard di sicurezza |
| **Firewall istanza e subnet** | **Security Groups** (stateful, solo allow) e **Network ACLs** (stateless, allow + deny) | Controlli di rete VPC |
| **Consigli di configurazione e prodotti terzi** | **AWS Trusted Advisor** (controlli sicurezza), **AWS Marketplace** (firewall di terzi), **AWS Knowledge Center / Security Center / Docs** | Chiudere porte aperte / MFA root mancante; acquistare appliance partner |

Abiliti rapidamente GuardDuty nella propria Regione attiva:

```bash
aws guardduty create-detector --enable --region eu-west-1
```

:::predict Preveda prima di controllare: un ingegnere desidera (1) trovare automaticamente librerie software obsolete con CVE note su EC2 e immagini container ECR e (2) rilevare automaticamente bucket con numeri di previdenza sociale esposti in Amazon S3. Quali due servizi AWS distinti risolvono queste due attività?
**1. Amazon Inspector** scansiona EC2, ECR e Lambda alla ricerca di vulnerabilità software (CVE) ed esposizioni di rete involontarie. **2. Amazon Macie** scopre dati sensibili (PII) e bucket configurati pubblicamente o non cifrati in **Amazon S3**.
:::

:::warning Errori comuni sui servizi di sicurezza AWS
- **Scegliere WAF per DDoS volumetrici invece di Shield**: **Shield** mitiga le inondazioni DDoS; **WAF** filtra il contenuto delle richieste HTTP/HTTPS (SQLi, XSS, limiti di frequenza).
- **Confondere GuardDuty con Inspector**: **GuardDuty** rileva *minacce attive* nei log (IP malevoli, chiavi rubate); **Inspector** cerca *vulnerabilità software (CVE)*.
- **Pensare che Shield Standard sia a pagamento**: Shield Standard è **gratuito e automatico** per ogni account AWS; **Shield Advanced** è la fascia a pagamento.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 2 (clf-2.4)
- Associ rapidamente le minacce: DDoS -> **Shield** (Standard gratuito vs Advanced a pagamento/SRT); SQLi/XSS/rate limit -> **WAF**; rilevamento minacce attive dai log -> **GuardDuty**; CVE su EC2/ECR/Lambda -> **Inspector**; dati sensibili S3 -> **Macie**; grafo cause profonde -> **Detective**; dashboard centrale -> **Security Hub**.
- Ricordi che **Trusted Advisor** consiglia come chiudere lacune di sicurezza (porte aperte, MFA root assente), mentre **AWS Marketplace** fornisce soluzioni di sicurezza di terze parti.
:::


## Classificare l'incidente in base alla domanda cui la prova deve rispondere

Per il traffico elevato di martedì separi prima la protezione della disponibilità dalle regole sulle richieste web. AWS Shield Standard offre protezione DDoS automatica; AWS WAF è una web ACL configurabile che confronta caratteristiche HTTP/HTTPS e applica regole allow, block, count o basate sulla frequenza. Una regola WAF non sostituisce la mitigazione DDoS di rete e trasporto. Per funzioni Shield Advanced a pagamento o accesso al team di risposta verifichi contratto ed eleggibilità.

L'avviso di mercoledì sulle credenziali trapelate è un ticket di rilevamento e risposta. Amazon GuardDuty analizza segnali di sicurezza e produce rilievi su attività sospette; non applica patch e non dimostra automaticamente quale dipendente possedesse la chiave. Conservi ID rilievo, account, Regione, risorsa o principal interessato, prima rilevazione e gravità, seguendo il processo approvato di contenimento. Non incolli credenziali nel ticket.

Il rapporto di giovedì sulla libreria obsoleta ricade anch'esso su Inspector. Inspector scopre continuamente istanze EC2, immagini ECR e funzioni Lambda supportate e segnala vulnerabilità o esposizioni di rete involontarie. Il team verifica che la risorsa rientri nell'ambito, individua pacchetto e responsabile e conferma il rilievo dopo una patch approvata.

La domanda sulla privacy relativa a identificativi dei clienti in S3 ricade su Amazon Macie, che aiuta a scoprire dati sensibili in S3 e valuta postura e accessi del bucket. Un rilievo richiede l'esame del proprietario dati autorizzato. Non copi dati reali in un esercizio di formazione.

AWS Security Hub e AWS Security Hub CSPM hanno ruoli correlati ma distinti nella documentazione AWS attuale. Security Hub offre un'esperienza unificata per dare priorità e rispondere ai rilievi, mentre Security Hub CSPM valuta la postura di sicurezza rispetto a standard e best practice. I rilievi GuardDuty e Inspector confluiscono in Security Hub. Un ticket operativo dovrebbe sempre indicare il servizio esatto che ha prodotto il rilievo.

Un breve verbale di triage indica cosa è successo, quale servizio fornisce la prima prova, cosa può dimostrare e cosa no. Security Hub aiuta a dare priorità tra i record; Trusted Advisor offre raccomandazioni sull'account e AWS Marketplace elenca prodotti partner. Nessuno dei due sostituisce l'indagine sul rilievo primario.

Mantenga questa lezione difensiva e focalizzata sulla scelta del servizio: conservi prove autorizzate, segua il piano incidenti e chieda al proprietario di approvare il contenimento.
