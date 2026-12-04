---
id: clf-l-3.7
exam: clf-c02
lang: it
title: "Servizi di intelligenza artificiale e machine learning su AWS"
summary: "Servizi di IA già pronti per documenti, testo, immagini, voce e chat, Amazon SageMaker AI per costruire modelli propri, e Amazon Bedrock e Amazon Q per l'IA generativa."
---

## Scenario

Una compagnia assicurativa riceve ogni giorno 5.000 moduli di sinistro sotto forma di PDF scansionati, e gli impiegati digitano a mano i campi nel sistema sinistri. I clienti vogliono denunciare un sinistro per telefono anche fuori dall'orario di ufficio. Il team reclami legge ogni email per individuare quelle dei clienti arrabbiati, e il team di data science, composto da due persone, vuole costruire un modello che preveda quali sinistri siano probabilmente fraudolenti. Il responsabile delle operazioni chiede all'architetto cloud quali servizi AWS aiutino ciascun gruppo e quali richiedano competenze di machine learning.

## Cosa è necessario sapere

### Tre livelli di IA su AWS

AWS offre intelligenza artificiale e machine learning a tre livelli. Più si costruisce in autonomia, più si ottiene controllo e più competenze servono.

| Livello | Cosa si ottiene | Competenze necessarie | Esempi |
|---|---|---|---|
| **Servizi di IA** | Un modello addestrato dietro un'API per un compito comune | Gli sviluppatori chiamano un'API; nessuna competenza ML | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate |
| **Servizi di IA generativa** | Foundation model e assistenti | Prompting, integrazione nelle applicazioni | Amazon Bedrock, Amazon Q |
| **Piattaforma ML** | Strumenti per costruire, addestrare e distribuire modelli propri | Data scientist e ingegneri ML | Amazon SageMaker AI |

### Servizi di IA già pronti

| Servizio | Compito | Esempio nelle assicurazioni |
|---|---|---|
| **Amazon Textract** | Estrae testo stampato e manoscritto, moduli e tabelle da documenti scansionati | Leggere i campi del modulo di sinistro |
| **Amazon Comprehend** | Elaborazione del linguaggio naturale: entità, frasi chiave, sentiment, lingua | Segnalare le email arrabbiate in base al sentiment negativo |
| **Amazon Rekognition** | Analizza immagini e video: oggetti, scene, volti, testo, contenuti non adatti | Verificare che le foto dei danni mostrino un veicolo |
| **Amazon Lex** | Costruisce interfacce conversazionali (chatbot) con voce e testo | Denuncia telefonica dei sinistri fuori orario |
| **Amazon Polly** | Trasforma il testo in voce naturale | Leggere ad alta voce lo stato del sinistro sulla linea telefonica |
| **Amazon Transcribe** | Trasforma la voce in testo | Trascrivere le chiamate registrate per la revisione |
| **Amazon Translate** | Traduce il testo tra lingue diverse | Tradurre i sinistri inviati in altre lingue |
| **Amazon Kendra** | Ricerca intelligente nei documenti aziendali | Cercare nei documenti delle polizze ponendo una domanda |

Questi servizi si pagano in base all'uso. Si inviano i dati all'API e si ricevono i risultati. Non si scelgono server né si addestrano modelli, anche se alcuni servizi permettono di aggiungere etichette o vocabolari personalizzati.

### Amazon SageMaker AI

**Amazon SageMaker AI** è un servizio completamente gestito per costruire, addestrare e distribuire modelli di machine learning. Offre notebook per la preparazione dei dati, addestramento gestito su risorse di calcolo scalabili, ottimizzazione automatica dei modelli ed endpoint per servire le previsioni. I data scientist lo usano quando nessun servizio già pronto è adatto, come un modello antifrode addestrato sulla storia dei sinistri della compagnia. SageMaker AI elimina il lavoro di costruzione e gestione dell'infrastruttura ML; non elimina la necessità di capire i dati e il modello.

### Amazon Bedrock

**Amazon Bedrock** dà accesso a **foundation model** di Amazon e di altre aziende di IA attraverso un'unica API. Si possono usare per generare testo, riassumere, rispondere a domande e costruire agenti, senza gestire l'infrastruttura. È possibile personalizzare i modelli con i propri dati e collegarli alla conoscenza aziendale tramite il recupero di informazioni. Bedrock si adatta ad applicazioni di IA generativa, come la redazione di risposte ai clienti o il riassunto di lunghi fascicoli di sinistro.

### Amazon Q

**Amazon Q** è l'assistente di IA generativa di AWS. **Amazon Q Developer** aiuta sviluppatori e personale IT a scrivere, spiegare e risolvere problemi nel codice e a capire le risorse AWS. **Amazon Q Business** risponde a domande e completa attività usando le fonti dati dell'azienda, con controlli di accesso.

### Quale scegliere

| Esigenza | Scelta |
|---|---|
| Un compito comune come OCR, traduzione o voce | Un servizio di IA (Textract, Translate, Transcribe) |
| Un chatbot o un bot vocale | Amazon Lex |
| Un'applicazione di IA generativa basata su foundation model | Amazon Bedrock |
| Un assistente per sviluppatori o per la conoscenza aziendale | Amazon Q |
| Un modello personalizzato addestrato sui propri dati | Amazon SageMaker AI |

## Come funziona nella pratica

L'architetto associa l'esigenza di ciascun team a un servizio.

```text
Team              Esigenza                           Servizio
Acquisizione sinistri Lettura di 5.000 moduli scansionati al giorno  Amazon Textract (moduli e tabelle)
Call center       Denuncia vocale dei sinistri fuori orario  Bot Amazon Lex, voce Amazon Polly,
                                                      tramite il contact center
Reclami           Trovare le email arrabbiate        Sentiment di Amazon Comprehend
Data science      Modello di previsione delle frodi  Amazon SageMaker AI
Gestori sinistri  Riassunti di fascicoli lunghi      Modello foundation di Amazon Bedrock
```

### Il flusso di acquisizione

1. Un PDF scansionato arriva in un bucket S3.
2. Un evento S3 avvia una funzione Lambda.
3. La funzione chiama Textract per analizzare il documento alla ricerca di moduli e tabelle.
4. Textract restituisce coppie chiave e valore, come "Policy number" e il suo valore, con un punteggio di affidabilità.
5. La funzione scrive i campi nel database dei sinistri. I campi con affidabilità bassa passano a un impiegato per la verifica.

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

Gli impiegati smettono di digitare ogni campo e controllano solo quelli incerti.

### Il modello antifrode

Il team di data science esporta due anni di sinistri etichettati su S3, prepara le caratteristiche in un notebook di SageMaker AI, addestra un modello su risorse di calcolo gestite e lo distribuisce a un endpoint. Il sistema sinistri chiama l'endpoint per ottenere un punteggio di rischio per ogni nuovo sinistro. Il modello va riaddestrato man mano che cambiano i modelli di frode, e il team lo pianifica ogni trimestre.

### Uso responsabile

L'architetto aggiunge al progetto due regole. Una persona verifica ogni sinistro segnalato dal modello prima che venga respinto, e il team controlla i risultati del modello tra i gruppi di clienti per individuare eventuali distorsioni ingiuste. AWS documenta le pratiche di IA responsabile sia per Bedrock sia per SageMaker AI, e l'esame si aspetta che si sappia che la verifica umana e il monitoraggio restano responsabilità del cliente.

## Errori comuni

- **Scegliere SageMaker AI per un compito che un servizio di IA già svolge.** Se Textract o Translate sono adatti, usarli; non serve addestramento.
- **Confondere Lex con Polly e Transcribe.** Lex costruisce la conversazione. Polly legge il testo ad alta voce. Transcribe converte la voce in testo.
- **Pensare che Bedrock addestri i modelli da zero.** Dà accesso a foundation model esistenti, che si possono personalizzare.
- **Confondere Comprehend con Textract.** Textract estrae il testo dai documenti. Comprehend ne individua il significato.
- **Dare per scontato che l'output dell'IA non richieda verifica.** Mantenere una persona nel processo per le decisioni che riguardano i clienti.

## Focus sull'esame

- Associare un'attività aziendale a un servizio di IA già pronto come Textract, Comprehend, Rekognition, Lex, Polly, Transcribe o Translate.
- Sapere che SageMaker AI serve a costruire, addestrare e distribuire modelli personalizzati.
- Riconoscere Amazon Bedrock come il servizio per foundation model e applicazioni di IA generativa.
- Identificare Amazon Q come l'assistente di IA generativa per sviluppatori e utenti aziendali.
- Capire che i servizi di IA non richiedono competenze ML, mentre SageMaker AI sì.

## Riepilogo

- I servizi di IA di AWS espongono modelli addestrati tramite API per documenti, testo, immagini, voce e chat.
- Textract legge i documenti, Comprehend analizza il testo, Rekognition analizza immagini e video.
- Lex costruisce chatbot; Polly parla; Transcribe ascolta; Translate traduce.
- SageMaker AI costruisce, addestra e distribuisce modelli personalizzati.
- Bedrock dà accesso a foundation model; Amazon Q è l'assistente di IA generativa.
