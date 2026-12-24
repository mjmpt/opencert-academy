---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: it
title: "Servizi di IA e machine learning su AWS"
summary: "Servizi IA pronti all'uso per documenti, testo, immagini, voce e chat, Amazon SageMaker AI per creare i propri modelli e Amazon Bedrock e Amazon Q per l'IA generativa."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Strategia di automazione IA per la gestione sinistri
Un'assicurazione elabora manualmente 5.000 moduli PDF di sinistro scansionati al giorno, desidera segnalazioni telefoniche fuori orario, vuole smistare i reclami in base al sentiment, fornire riassunti delle pratiche ai liquidatori e far costruire a due data scientist un modello proprietario antifrode. Scegliere il livello giusto tra **API IA AWS pronte all'uso**, **IA generativa (Bedrock / Q)** e **Amazon SageMaker AI** evita di costruire infrastruttura ML personalizzata quando un'API chiavi in mano risolve già il problema.
:::

## Tre livelli di IA e Machine Learning su AWS

| Livello IA | Chi lo utilizza | Infrastruttura e competenze ML richieste | Servizi AWS |
|---|---|---|---|
| **1. Servizi IA pronti all'uso** | Sviluppatori che chiamano un'API gestita | **Zero competenze ML**; pagamento per chiamata API | **Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate, Kendra** |
| **2. Servizi di IA generativa** | Sviluppatori, amministratori IT e utenti business | Prompting, RAG, integrazione API (nessuna gestione di cluster GPU) | **Amazon Bedrock** (API modelli fondazionali), **Amazon Q** (assistente IA Developer e Business) |
| **3. Piattaforma ML personalizzata** | Data scientist e ingegneri ML | Costruire, addestrare, ottimizzare e distribuire modelli personalizzati sui propri dati | **Amazon SageMaker AI** |

## Abbinamento rapido dei servizi IA CLF-C02

| Requisito di business | Servizio AWS esatto | Elemento distintivo |
|---|---|---|
| Estrarre testo stampato/manoscritto, **moduli e tabelle** da PDF scansionati | **Amazon Textract** | Supera l'OCR di base restituendo coppie chiave-valore strutturate |
| Analizzare **sentiment**, frasi chiave, entità o lingua in un testo | **Amazon Comprehend** | Natural Language Processing (NLP) per significato e smistamento email critiche |
| Analizzare **immagini e video** (oggetti, scene, volti, contenuti non sicuri) | **Amazon Rekognition** | Computer vision (es. verifica foto di danni ai veicoli) |
| Creare **chatbot conversazionali** (voce e testo) | **Amazon Lex** | Stesso motore conversazionale di Alexa; si integra con Amazon Connect |
| Convertire **testo in parlato naturale** | **Amazon Polly** | Legge ad alta voce lo stato di un sinistro al telefono |
| Convertire **audio registrato in testo** | **Amazon Transcribe** | Trasforma chiamate del call center in trascrizioni ricercabili |
| Tradurre testo tra lingue | **Amazon Translate** | Traduzione automatica neurale rapida |
| **Ricerca aziendale di documenti** in linguaggio naturale | **Amazon Kendra** | Ricerca intelligente su archivi interni di polizze |
| Creare app IA generativa con **foundation models** tramite un'unica API | **Amazon Bedrock** | Accesso serverless a modelli fondazionali Amazon e terzi, knowledge base RAG e agenti |
| **Assistente IA generativa** pronto per codice o conoscenze aziendali | **Amazon Q** | **Q Developer** (codice/troubleshooting AWS) e **Q Business** (Q&A aziendale controllato) |
| Creare, addestrare, ottimizzare e distribuire **modelli ML personalizzati** | **Amazon SageMaker AI** | Notebook gestiti, job di training, tuning ed endpoint di inferenza (es. scoring antifrode) |

## Automatizzare la ricezione sinistri con supervisione IA responsabile

```bash
# Estrae moduli e tabelle da un sinistro sintetico di una pagina nel bucket di formazione.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

Verifichi che l'output segnali una pagina e contenga i tipi di blocco Textract pertinenti per moduli e tabelle. Questo comando richiede un'analisi a pagamento quando eseguito contro AWS: usi un account di formazione autorizzato e un documento sintetico di una pagina nella stessa Regione (i documenti multipagina usano il flusso asincrono). Indirizzi i campi mancanti o a bassa confidenza a un operatore mantenendo i valori estratti come bozza. Per il modello antifrode su **SageMaker AI**, liquidatori umani esaminano ogni segnalazione prima di decidere sul sinistro.

:::predict Preveda prima di controllare: un architetto customer service deve (1) convertire chiamate registrate in trascrizioni testuali, (2) individuare le email dei clienti che esprimono rabbia e (3) costruire un assistente IA generativa che riassuma pratiche lunghe usando foundation models senza gestire GPU. Nomini tutti e tre i servizi AWS esatti.
**1. Amazon Transcribe** (voce a testo), **2. Amazon Comprehend** (sentiment / NLP) e **3. Amazon Bedrock** (API serverless di foundation models per riassunti e app di IA generativa).
:::

:::warning Confusioni comuni d'esame su IA e ML
- **Scegliere SageMaker AI quando esiste già un'API IA pronta**: non addestri un modello OCR o di traduzione personalizzato se **Textract** o **Translate** funzionano subito.
- **Confondere Lex, Polly e Transcribe**: **Lex** = chatbot conversazionale; **Polly** = testo a voce (parla); **Transcribe** = voce a testo (ascolta).
- **Confondere Textract con Comprehend**: **Textract** estrae testo, moduli e tabelle dai documenti; **Comprehend** estrae *significato e sentiment* dal testo.
- **Supporre che Bedrock addestri foundation models da zero**: Bedrock espone **foundation models** pre-addestrati via API da personalizzare o collegare ai dati aziendali.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.7 IA/ML)
- Associ immediatamente tutte le API pronte: **Textract** (documenti/moduli), **Comprehend** (NLP/sentiment), **Rekognition** (immagini/video), **Lex** (chatbot), **Polly** (testo a voce), **Transcribe** (voce a testo), **Translate** (traduzione) e **Kendra** (ricerca aziendale intelligente).
- Distingua **Amazon Bedrock** (API serverless per **foundation models**), **Amazon Q** (assistente IA Developer e Business) e **Amazon SageMaker AI** (costruire/addestrare/distribuire modelli ML personalizzati).
:::


## Esaminare una richiesta IA prima di scegliere un servizio

Il team sinistri richiede un assistente che riassuma le polizze e segnali quali sezioni di una pratica richiedono revisione umana. Il prodotto necessita di un modello fondazionale esistente, recupero dai documenti aziendali approvati e controllo delle risposte. Amazon Bedrock è il primo servizio da valutare perché fornisce accesso gestito ai foundation models e strumenti per applicazioni generative. «Gestito» non significa però che ogni risposta sia sempre corretta o che dati sensibili possano essere inviati senza revisione.

Un altro ticket chiede al gruppo data science di prevedere le frodi usando lo storico interno dei sinistri, attributi strutturati ed etichette approvate. Amazon SageMaker AI supporta l'intero ciclo di sviluppo: preparazione dati, training, tuning, valutazione e rilascio. Un job di training in SageMaker AI non decide la politica di rigetto dei sinistri: un revisore umano resta responsabile delle decisioni sfavorevoli.

AWS dispone inoltre della piattaforma più ampia **Amazon SageMaker**, che comprende funzionalità di dati, analitica e IA. Il nome del servizio d'esame **Amazon SageMaker AI** identifica il servizio di sviluppo e distribuzione modelli. Non descriva l'intera piattaforma SageMaker come un semplice notebook e non la usi per rendere intercambiabili Bedrock e SageMaker AI.

### Accettare, rimandare o respingere l'ambito IA proposto

Per il pilota dell'assistente definisca un set di accettazione senza dati personali, verifichi le citazioni delle fonti e testi domande prive di risposta nel corpus approvato. Accetti il pilota solo se rifiuta di inventare clausole non supportate, rispetta i ruoli e consente ai revisori umani di distinguere testo generato e testo sorgente. Per il modello antifrode mantenga un ticket separato con dataset versionato, data di split, tasso di falsi positivi atteso e soglia di revisione manuale.

:::warning L'IA gestita richiede comunque un responsabile decisionale
Amazon Bedrock riduce il lavoro infrastrutturale per le app con foundation models e Amazon SageMaker AI gestisce l'infrastruttura di sviluppo modelli. Nessun servizio sostituisce la verifica aziendale su diritti dei dati, accessi, accuratezza, bias, privacy e decisioni rilevanti. Mantenga il testo generato come supporto finché un responsabile non lo verifica.
:::

:::exam-lens Scelta del servizio per l'obiettivo clf-3.7
Utilizzi servizi pronti come Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate e Kendra quando la capacità è già disponibile come API gestita. Usi Amazon Bedrock per applicazioni di IA generativa con foundation models. Usi Amazon SageMaker AI per costruire, addestrare, ottimizzare o distribuire un modello personalizzato. Riconosca che SageMaker è la piattaforma più ampia e SageMaker AI il servizio IA specifico. Scelga il servizio più semplice adatto e mantenga supervisione umana sulle decisioni importanti.
:::
