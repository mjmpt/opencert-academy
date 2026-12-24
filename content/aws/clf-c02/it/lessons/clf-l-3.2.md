---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: it
title: "Infrastruttura globale AWS: Regioni, Availability Zones ed Edge Location"
summary: "Com'è distribuita AWS nel mondo, come scegliere una Regione, come le Availability Zones offrono alta disponibilità e quando usare Edge Location, Local Zones, Wavelength o Outposts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Decisione infrastrutturale di una banca online tedesca
Una banca digitale tedesca distribuisce il proprio portale clienti su AWS con tre requisiti rigorosi: i dati dei clienti devono restare nell'UE, il portale deve sopravvivere all'incendio di un data center senza intervento manuale e i clienti in Brasile devono smettere di attendere secondi per immagini statiche e brochure pubbliche. Scegliere **Regione**, assetto **Multi-AZ** e distribuzione **Edge Location** risponde a tutti e tre senza violare la residenza dei dati UE.
:::

## Scegliere una Regione AWS in ordine di priorità

Una **Regione AWS** (come Europe Frankfurt, `eu-central-1`) è un cluster geografico isolato di data center. Una Regione costituisce un confine geografico per molte risorse, ma verifichi sempre il comportamento di residenza e replica dei singoli servizi. Valuti le Regioni candidate in quattro passaggi precisi:

1. **Conformità e residenza dei dati (primo filtro)**: obblighi legali o normativi (come la residenza UE) eliminano subito le Regioni non idonee.
2. **Prossimità e latenza**: scelga la Regione idonea più vicina alla maggioranza degli utenti.
3. **Disponibilità di servizi e funzionalità**: verifichi che tutti i servizi AWS e le famiglie EC2 necessari siano disponibili in quella Regione.
4. **Prezzi**: confronti le tariffe unitarie regionali solo dopo aver soddisfatto conformità, latenza e disponibilità dei servizi.

## Availability Zones contro Edge Location, Local Zones, Wavelength e Outposts

| Livello infrastrutturale | Cos'è fisicamente | Scopo principale | Esempio bancario / aziendale |
|---|---|---|---|
| **Availability Zone (AZ)** | Uno o più data center distinti in una Regione con alimentazione, raffreddamento e rete privata a bassa latenza indipendenti | **Alta disponibilità** in una Regione distribuendo su **due o più AZ** | Eseguire EC2 Auto Scaling + RDS Multi-AZ su `eu-central-1a/1b/1c` per sopravvivere a un incendio di data center |
| **Edge Location** | Rete globale di siti di caching/edge in molte più città rispetto alle Regioni | Alimenta **Amazon CloudFront** (CDN), **Route 53** e **AWS Global Accelerator** | Memorizzare in cache immagini e script pubblici vicino agli utenti brasiliani mentre i dati conto UE restano a Francoforte |
| **AWS Local Zones** | Compute/storage AWS collocati direttamente in grandi aree metropolitane | Latenza di pochi millisecondi per media, gaming o carichi in tempo reale in città | Trading o rendering a bassa latenza in una specifica metropoli |
| **AWS Wavelength** | Infrastruttura AWS integrata nelle **reti 5G degli operatori di telecomunicazioni** | Latenza ultra-bassa per dispositivi mobili e connessi in 5G | Veicoli connessi 5G o AR mobile in tempo reale |
| **AWS Outposts** | Rack/server gestiti da AWS installati **nel proprio data center locale** | Elaborazione e residenza locale dei dati usando API e servizi AWS nativi | Sistemi di fabbrica o ospedale che devono restare fisicamente in sede |

Nomi AZ e ID AZ hanno scopi diversi. In alcune Regioni storiche e contesti di account, un nome logico come `us-east-1a` può puntare a zone fisiche diverse tra account; un ID AZ come `use1-az1` identifica la stessa zona fisica per tutti gli account.

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

## Confrontare resilienza Single-AZ, Multi-AZ e Multi-Region

| Modello | Sopravvive a | Utilizzo tipico |
|---|---|---|
| **Single-AZ** | Solo al riavvio di un singolo processo | Ambienti dev/test a basso costo |
| **Multi-AZ** | Incendio completo o blackout di un data center / AZ | **Standard di produzione** (Auto Scaling + RDS Multi-AZ) |
| **Multi-Region** | Raro evento dell'intera Regione; riduce anche la latenza globale | App globali mission-critical disposte a finanziare replica e failover cross-Region |

:::predict Preveda prima di controllare: un ospedale deve mantenere la telemetria sensibile dei pazienti fisicamente nel proprio edificio continuando a creare EC2 ed EBS con API AWS standard. Nel frattempo una startup di telecomunicazioni necessita di latenza ultra-bassa dentro una rete 5G mobile. Quali due estensioni infrastrutturali AWS sono adatte?
**1. AWS Outposts** (hardware gestito da AWS installato direttamente nel data center dell'ospedale). **2. AWS Wavelength** (compute e storage AWS integrati nelle reti 5G degli operatori telefonici).
:::

:::warning Trappole d'esame sull'infrastruttura globale
- **Scegliere una Regione per il prezzo più basso prima della conformità**: **conformità e residenza dei dati** vengono sempre al primo posto.
- **Confondere Availability Zones ed Edge Location**: i carichi girano nelle **AZ** dentro una Regione; le **Edge Location** memorizzano in cache e accelerano il traffico (CloudFront, Route 53, Global Accelerator).
- **Confondere Local Zones, Wavelength e Outposts**: **Local Zones** = grandi città metropolitane; **Wavelength** = rete 5G degli operatori; **Outposts** = rack nel proprio data center.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.2)
- Ordini i quattro **fattori di scelta della Regione**: **Conformità/residenza -> Latenza -> Disponibilità servizi -> Prezzi**.
- Ricordi che **Multi-AZ** (2+ Availability Zones con alimentazione e rete indipendenti) è lo standard di alta disponibilità in una Regione.
- Associ correttamente l'infrastruttura edge/ibrida: **CloudFront Edge Locations** (cache CDN), **Local Zones** (ms a cifra singola in città), **Wavelength** (reti 5G telecom) e **Outposts** (rack AWS nel proprio data center).
:::


## Trasformare una richiesta geografica in prove

Per il portale bancario la decisione parte dal requisito di residenza dei dati dei clienti. Compili una lista ristretta solo con Regioni approvate dal responsabile legale. Verifichi poi la disponibilità della famiglia EC2, delle opzioni database, dei servizi di sicurezza e delle funzioni di supporto richieste. Confronti la latenza dalle popolazioni reali di utenti soltanto tra Regioni idonee. Il prezzo è un confronto finale, non un motivo per aggirare un vincolo normativo.

Registri nel ticket architetturale il codice esatto della Regione, ad esempio `eu-central-1`, anziché il solo nome della città. Confermi dove verranno archiviati backup, log, esportazioni di supporto e repliche cross-Region. Un database primario a Francoforte con backup replicati in un'altra Regione può violare il vincolo originario.

## Usare gli ID AZ quando più account devono condividere la stessa zona fisica

La mappatura dei nomi delle Availability Zone presenta un'importante eccezione legata a Regione ed età dell'account. Nelle Regioni storiche con mappatura indipendente, un account creato prima di novembre 2025 può associare `us-east-1a` a una zona fisica diversa rispetto a un altro account. In quelle stesse Regioni gli account creati da novembre 2025 ricevono la stessa mappatura dei nomi. Tutte le altre Regioni usano una mappatura uniforme. Pertanto `eu-central-1a` nello scenario bancario non dimostra che quella Regione adotti la vecchia mappatura per account.

Per la collocazione cross-account preferisca l'ID AZ quando la zona fisica deve coincidere. `use1-az1` identifica la stessa zona fisica per tutti gli account su `us-east-1`. La query CLI in questa lezione restituisce sia `ZoneName` sia lo stabile `ZoneId`.

Due AZ offrono un'opportunità progettuale, non alta disponibilità automatica. L'applicazione deve eseguire capacità indipendente in ogni zona, il livello dati deve gestire il guasto previsto e gli health check devono escludere i target non disponibili. Una singola istanza EC2 in una subnet resta una dipendenza Single-AZ anche in una Regione con tre zone.

## Scegliere l'estensione edge che corrisponde al reale confine di latenza

Per immagini pubbliche lente dal Brasile con dati UE, le Edge Location di CloudFront possono memorizzare in cache oggetti statici pubblici vicino agli utenti mentre l'origine rimane in una Regione approvata. Non copi record sensibili in una cache edge solo per velocizzare la consegna. Per rendering vicino a una metropoli valuti una Local Zone; per latenza minima in rete 5G mobile valuti Wavelength; per hardware gestito fisicamente nella propria sede valuti Outposts.

## Validare il percorso di rete, non solo la sede scelta

Per un magazzino ibrido Site-to-Site VPN è spesso la via iniziale più rapida su internet esistente, mentre Direct Connect richiede circuito dedicato e punto di consegna per banda prevedibile. La VPN esistente può restare come backup se routing e failover sono progettati e testati. Una VPN non sopravvive alla perdita del suo unico collegamento ISP. Una decisione su Regione o zona viene accettata solo quando le prove coprono residenza approvata, disponibilità servizi, latenza, posizionamento AZ e test di ripristino.
