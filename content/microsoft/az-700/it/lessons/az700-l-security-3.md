---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: it
title: Progettare e configurare i criteri WAF di Azure
summary: Posiziona i criteri WAF nel punto corretto di applicazione HTTP, ottimizza le regole gestite e personalizzate e passa dal rilevamento
  alla prevenzione usando le prove nei log.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
Un’azienda di vendita al dettaglio gestisce un negozio pubblico tramite Azure Front Door e un’applicazione regionale per gli ordini dietro Application Gateway. Una revisione della sicurezza richiede protezioni gestite contro gli attacchi web comuni, ma il team applicativo usa parametri di query personalizzati che possono causare falsi positivi. Il team deve scegliere il posizionamento WAF corretto, ottimizzare il comportamento dei criteri in sicurezza e associare i criteri al listener o all’endpoint previsto.
:::

## Informazioni essenziali

### Cosa valuta un WAF

Un firewall per applicazioni Web ispeziona le richieste HTTP alla ricerca di schemi associati agli attacchi a livello applicativo. I criteri WAF di Azure contengono la modalità operativa, i set di regole gestite, le regole personalizzate e le esclusioni. Le regole gestite forniscono logiche di rilevamento mantenute dal fornitore per le minacce comuni. Le regole personalizzate esprimono condizioni specifiche dell’applicazione, come restrizioni sugli indirizzi IP di origine o sugli attributi delle richieste. Le esclusioni impediscono l’ispezione di componenti selezionati della richiesta da parte di determinate regole gestite quando un falso positivo confermato influisce sul traffico legittimo.

Un’esclusione è un’eccezione circoscritta, non un modo per disattivare globalmente la protezione. Individua la regola, la variabile di corrispondenza e il selettore esatti che producono un falso positivo. Conferma che l’applicazione abbia davvero bisogno dell’input escluso. Limita l’eccezione al criterio applicabile più specifico e annota il motivo per cui esiste. Le esclusioni ampie possono nascondere contenuti dannosi in campi che devono comunque essere ispezionati.

### Posizionamento di Front Door e Application Gateway

Azure Front Door è un servizio edge globale adatto alle applicazioni esposte a Internet che richiedono un punto di ingresso HTTP globale e la distribuzione dal bordo. Il suo criterio WAF viene associato a risorse Front Door, come un dominio o un endpoint di route, in base all’ambito del criterio. Application Gateway è un servizio regionale di distribuzione delle applicazioni e il suo WAF protegge il traffico che lo attraversa. Il relativo criterio WAF può essere associato all’ambito del gateway, del listener o della regola basata sul percorso. L’ambito determina quali richieste ereditano il criterio.

Scegli la posizione del WAF in base al percorso effettivo della richiesta. Se gli utenti accedono tramite Front Door e poi raggiungono un’origine Application Gateway, entrambi i servizi possono far parte del percorso, ma ciascun criterio protegge il traffico nel proprio punto di applicazione. Non considerare un criterio WAF un filtro di rete indipendente che protegge un backend raggiungibile dagli utenti attraverso un’altra route non protetta. Se l’architettura richiede l’ispezione, limita i percorsi alternativi.

### Modalità di rilevamento e prevenzione

La modalità di rilevamento valuta le richieste e registra le corrispondenze senza bloccarle. Usala durante l’ottimizzazione iniziale o quando indaghi su un sospetto falso positivo. Non offre protezione attiva. La modalità di prevenzione applica l’azione configurata alle richieste corrispondenti, che di solito include il blocco e la registrazione. Pianifica una transizione controllata: osserva il traffico reale, esamina i log, modifica solo le esclusioni o le impostazioni delle regole giustificate, quindi abilita la prevenzione con monitoraggio e un piano di rollback.

Non dedurre che un criterio protegga il traffico solo perché esiste. Il criterio deve essere abilitato, associato all’ambito della risorsa corretto e trovarsi sul percorso del traffico. Verifica le impostazioni di diagnostica e consulta la destinazione corretta dei log WAF. Un criterio in modalità di rilevamento può segnalare corrispondenze simili ad attacchi e consentire comunque alla richiesta di raggiungere l’applicazione. Questo comportamento è utile durante l’ottimizzazione, ma non soddisfa un requisito di blocco delle richieste.

### Set di regole gestite e regole personalizzate

I set di regole gestite e le relative versioni disponibili dipendono dal prodotto e dal piano WAF. Prima di scegliere un set di regole, consulta la documentazione aggiornata del prodotto. Un set di regole più recente può migliorare la copertura, ma anche modificare le corrispondenze e aumentare i falsi positivi. Prova gli aggiornamenti del set in modalità di rilevamento, esamina i log e verifica il comportamento rappresentativo dell’applicazione prima di passare alla prevenzione.

Le regole gestite e quelle personalizzate hanno scopi diversi. Le regole gestite rilevano schemi di attacco noti nei componenti delle richieste. Le regole personalizzate codificano criteri locali, come consentire un intervallo noto di un partner o bloccare un metodo non consentito. L’ordine di valutazione e l’azione sono importanti. Una regola personalizzata di autorizzazione può influire sull’applicazione delle ispezioni successive, a seconda del prodotto e della semantica delle regole. Consulta la documentazione delle regole specifica di Front Door o Application Gateway invece di supporre che una regola con la stessa etichetta si comporti allo stesso modo in entrambi i prodotti.

### Confrontare le decisioni sui criteri

| Esigenza | WAF di Front Door | WAF di Application Gateway |
| --- | --- | --- |
| Proteggere un punto di ingresso HTTP globale | Associare il criterio all’ambito Front Door che riceve il dominio o la route | Non è il punto di applicazione edge globale |
| Proteggere un listener di gateway regionale | Può ispezionare prima al bordo, ma non sostituisce l’ambito del gateway | Associare il criterio all’ambito del gateway, del listener o del percorso, secondo necessità |
| Osservare possibili falsi positivi | La modalità di rilevamento registra le corrispondenze e consente le richieste | La modalità di rilevamento registra le corrispondenze e consente le richieste |
| Bloccare le richieste corrispondenti | La modalità di prevenzione applica le azioni configurate | La modalità di prevenzione applica le azioni configurate |
| Esentare un campo della richiesta con falso positivo confermato | Configurare un’esclusione circoscritta nel criterio | Configurare un’esclusione circoscritta nel criterio |

## Come funziona nella pratica

Il team del negozio inizia con un criterio WAF di Front Door in modalità di rilevamento. L’API degli ordini dietro Application Gateway ha un proprio criterio perché il listener regionale è anche un punto di ingresso diretto per il traffico dei partner approvati. Il team di sicurezza individua un argomento di query chiamato `searchText` che attiva una regola gestita per un formato di query legacy documentato.

Usa il portale per creare il criterio per il prodotto corretto, seleziona un set di regole gestite appropriato e supportato dal piano distribuito e inizia in modalità di rilevamento. Associa il criterio Front Door al dominio o alla route Front Door previsti. Per Application Gateway, seleziona il gateway, il listener o la regola di percorso che gestisce effettivamente la richiesta. Evita di applicare un criterio a livello di listener a un host non pertinente con requisiti diversi.

Un ciclo di ottimizzazione sicuro si svolge così:

1. Invia il normale traffico del negozio e dell’API attraverso il punto di applicazione WAF. Verifica che l’origine non sia raggiungibile tramite un percorso pubblico non previsto.
2. Abilita i log di diagnostica e annota l’ora, il percorso della richiesta, la regola corrispondente, l’azione e l’ambito del criterio per ogni evento segnalato.
3. Riproduci la richiesta legittima in un ambiente di test e conferma quale componente preciso della richiesta ha attivato la corrispondenza.
4. Aggiungi un’esclusione circoscritta per la variabile e il selettore esatti solo se l’applicazione ne ha bisogno. Non esentare l’intera stringa di query per silenziare una sola corrispondenza.
5. Esegui di nuovo i test sulla richiesta legittima e su richieste rappresentative simili ad attacchi. Un test che conferma solo la richiesta aziendale può non rilevare un bypass troppo ampio.
6. Passa alla modalità di prevenzione dopo che i responsabili hanno accettato le prove nei log e le esclusioni. Monitora le richieste bloccate e conserva una procedura di rollback.

Un criterio Application Gateway può essere creato tramite il portale o con risorse ARM/Bicep. Una dichiarazione semplificata della risorsa mostra il concetto di associazione; in produzione, valori come il tipo e la versione del set di regole devono corrispondere ai valori attualmente supportati dal gateway distribuito.

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

Questa risorsa del criterio richiede ancora una configurazione delle regole gestite e un’associazione all’ambito Application Gateway previsto. Prima della distribuzione, controlla la versione dell’API e lo schema nella documentazione Microsoft aggiornata. Una dichiarazione incompleta del criterio non è una configurazione WAF pronta per la produzione.

Quando una richiesta viene bloccata dopo il passaggio alla prevenzione, correla la richiesta del client con il log WAF e la regola corrispondente. Se l’evento è legittimo, individua la modifica di ottimizzazione sicura più circoscritta. Se è dannoso, mantieni il blocco e usa il log come prova dell’incidente. Controlla separatamente la risposta dell’applicazione, perché anche l’autorizzazione dell’applicazione o un altro proxy possono generare un 403.

### Revisione della regolazione WAF

Mantenere precise le evidenze della richiesta: prodotto, listener o route, sorgente, timestamp, percorso della richiesta, regola corrispondente, azione e componente indicato nel log. Front Door e Application Gateway possono ispezionare entrambi la richiesta; identificare quindi quale punto di enforcement ha generato l'evento. Una risposta riuscita all'edge non dimostra che il gateway regionale abbia accettato la stessa richiesta e l'esclusione di una policy non si applica a un'altra.

La modalità Detection può aiutare il proprietario a osservare le corrispondenze durante la regolazione, ma non le blocca. La modalità Prevention può bloccare una richiesta legittima quando una regola gestita interpreta come sospetto un campo specifico dell'applicazione. Riprodurre la richiesta in ambiente di test, determinare se l'applicazione ha bisogno del campo e circoscrivere ogni eccezione al selettore e alla policy più specifici. Poi testare una richiesta aziendale normale e una richiesta rappresentativa simile a un attacco. Far esaminare il risultato ai responsabili applicativi e sicurezza prima di promuovere la modifica. Se le evidenze non confermano un falso positivo, mantenere la protezione e indagare il comportamento applicativo.
:::predict Una policy WAF Application Gateway in modalità Prevention blocca un webhook partner, mentre le richieste Front Door allo storefront riescono. Il log WAF indica una regola gestita e un campo specifico della richiesta. Che cosa deve verificare l'operatore prima di modificare la policy?
Confermare che la richiesta sia entrata dal listener Application Gateway previsto, esaminare la regola e il campo corrispondenti e riprodurre il webhook legittimo in ambiente controllato. Se l'applicazione richiede quel campo, valutare solo un'esclusione circoscritta per la variabile e il selettore confermati, quindi ritestare richieste legittime e simili ad attacchi. Tenere separate le evidenze Front Door perché le policy proteggono punti di enforcement diversi. Non disabilitare globalmente il set di regole gestite per ripristinare una singola richiesta.
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "Regolare un falso positivo WAF senza indebolire la policy",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "In modalità Detection, il log WAF Application Gateway mostra una corrispondenza di regola gestita su `searchText` per un webhook partner valido. Che cosa deve fare il proprietario della policy prima di abilitare Prevention?",
      "choices": [
        {
          "label": "Riprodurre la richiesta valida, confermare il campo necessario e testare un'esclusione circoscritta insieme a richieste simili ad attacchi.",
          "verdict": "best",
          "outcome": "Il proprietario può correggere il conflitto applicativo confermato verificando al contempo che i pattern dannosi restino rilevabili.",
          "explain": "Le esclusioni devono mirare alla variabile e al selettore confermati più specifici. Convalidare il traffico aziendale e input rappresentativi simili ad attacchi prima di cambiare l'enforcement.",
          "next": "second"
        },
        {
          "label": "Disabilitare il set di regole gestite perché vi ha corrisposto una richiesta valida.",
          "verdict": "avoid",
          "outcome": "La modifica rimuove protezioni più ampie senza stabilire che tutto il traffico corrispondente sia sicuro.",
          "explain": "Un singolo falso positivo non giustifica la disabilitazione di rilevamenti gestiti non correlati. Riprodurre la richiesta e identificare prima la regola e la variabile esatte."
        }
      ]
    },
    "second": {
      "prompt": "L'esclusione è stata testata. Che cosa va controllato prima di dichiarare che il WAF protegge lo storefront e il percorso partner?",
      "choices": [
        {
          "label": "Affidarsi al nome della risorsa policy e a una risposta positiva dello storefront come prova per entrambi i percorsi.",
          "verdict": "avoid",
          "outcome": "Il percorso partner potrebbe rimanere senza protezione anche se la richiesta allo storefront riesce.",
          "explain": "L'esistenza di una policy non prova l'associazione o l'enforcement su ogni percorso. Convalidare ogni ambito di prodotto e le relative evidenze di richiesta."
        },
        {
          "label": "Verificare l'associazione della policy negli ambiti effettivi di Front Door e Application Gateway, quindi confermare che nessun percorso diretto non previsto aggiri l'ispezione.",
          "verdict": "best",
          "outcome": "La revisione controlla che ogni percorso di richiesta raggiunga la policy prevista per il relativo punto di enforcement.",
          "explain": "Una policy WAF protegge solo il traffico che raggiunge il suo ambito associato. Controllare route e listener effettivi e testare ogni percorso alternativo verso l'origine."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- **Lasciare un criterio di produzione in modalità di rilevamento.** Il rilevamento segnala le corrispondenze ma le consente. Al termine dell’ottimizzazione, passa alla prevenzione quando il requisito di blocco è attivo.
- **Creare un criterio senza associarlo.** Verifica l’ambito del criterio sull’endpoint Front Door o sul listener e sulla route Application Gateway effettivi.
- **Supporre che il criterio edge protegga l’accesso diretto all’origine.** Esamina i percorsi pubblici alternativi e chiudi quelli che aggirano il punto di applicazione previsto.
- **Aggiungere un’esclusione ampia per un singolo falso positivo.** Esenta solo il componente della richiesta e la regola esatti che sono stati convalidati.
- **Copiare la scelta del set di regole tra prodotti senza verificarne il supporto.** Conferma il piano, il prodotto e la versione attuale del set di regole.
- **Considerare una richiesta bloccata come prova che sia stato il WAF a bloccarla.** Prima di modificare la configurazione, correla timestamp, criterio, regola e log di diagnostica.
:::

:::exam-lens Argomenti d’esame
- Scegli il posizionamento del WAF di Front Door o Application Gateway in base all’architettura del traffico.
- Distingui la modalità di rilevamento dalla modalità di prevenzione e descrivi l’effetto sulle richieste.
- Configura un criterio con regole gestite, regole personalizzate ed esclusioni con ambito circoscritto.
- Scegli un ambito di associazione del criterio adeguato per domini, gateway, listener o percorsi.
- Diagnostica un falso positivo usando i log WAF prima di ottimizzare il criterio.
:::

## Riepilogo

- I criteri WAF contengono modalità, regole ed esclusioni.
- La modalità di rilevamento osserva e registra. La modalità di prevenzione applica le azioni configurate.
- Front Door e Application Gateway proteggono punti diversi di un percorso HTTP.
- L’ambito di associazione del criterio determina quali richieste ricevono protezione.
- Ottimizza i falsi positivi usando prove e definendo esclusioni circoscritte.
- Verifica che i percorsi diretti all’origine non aggirino il WAF previsto.
