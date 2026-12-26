---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: de
title: Einen Dienst mit Azure Private Link service veröffentlichen
summary: Den Private Link service auf Anbieterseite hinter einem Standard Load Balancer erstellen, Genehmigungen verwalten und die Verbindung
  zum Endpunkt des Verbrauchers planen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Eine Finanzplattform stellt eine Reporting-API bereit, die Anwendungen in mehreren Azure-Abonnements nutzen. Das Serviceteam veröffentlicht derzeit einen öffentlichen Endpunkt und teilt Zugriffsschlüssel mit jedem Verbraucher. Die Sicherheitsabteilung möchte, dass sich jeder Verbraucher über sein eigenes virtuelles Netzwerk verbindet, und der Anbieter soll jede Verbindung genehmigen. Sie sind dafür verantwortlich, die Anbieterseite mit Azure Private Link service zu entwerfen und den Workflow für den privaten Endpunkt des Verbrauchers zu erläutern.
:::

## Was Sie wissen müssen

### Rollen von Verbraucher und Anbieter

Azure Private Link stellt private Verbindungen zwischen einem virtuellen Netzwerk eines Verbrauchers und einem unterstützten Dienst bereit. Ein privater Endpunkt ist eine Netzwerkschnittstelle im virtuellen Netzwerk des Verbrauchers mit einer privaten IP-Adresse. Sie repräsentiert den Dienst für Clients in diesem Netzwerk. Der Verbraucher initiiert die Verbindung. Der Anbieter erhält keine allgemeine Route in das Netzwerk des Verbrauchers. Die Verbindung verläuft nur in eine Richtung, vom Verbraucher zum Dienst.

Bei Azure-Plattformdiensten wählt der Verbraucher beim Erstellen des Endpunkts eine unterstützte Ressource und eine Zielunterressource aus. Für einen Dienst, der Ihrer Organisation oder einem Partner gehört, kann der Anbieter einen Private Link service hinter einem Standard Load Balancer veröffentlichen. Verbraucher erstellen private Endpunkte mithilfe der Ressourcen-ID oder des Alias des Dienstes. Dieses Modell ermöglicht getrennten Verbrauchernetzwerken den Zugriff auf den Anbieter, ohne jedes Verbraucher-VNet per Peering zu verbinden oder die Anwendung als öffentlichen Dienst bereitzustellen.

Ein Private Link service ist nicht dieselbe Ressource wie ein privater Endpunkt. Der Anbieter erstellt den Dienst und steuert die Annahme von Verbindungen. Der Verbraucher erstellt den Endpunkt und steuert dessen Platzierung im lokalen Subnetz sowie die DNS-Integration. Halten Sie diese Zuständigkeiten in Diagrammen und Runbooks getrennt. Der Anbieter muss den Alias oder die Ressourcen-URI über einen separaten Kanal weitergeben und festlegen, wer Anforderungen genehmigen darf. Der Verbraucher muss vor der Zugriffsanforderung bestätigen, dass das Ziel echt ist.

### Den Anbieterdienst erstellen

Bei der Standardarchitektur für Anbieter befindet sich die Anwendung hinter einem Azure Standard Load Balancer. Der Private Link service verweist auf eine Frontend-IP-Konfiguration dieses Load Balancers und verwendet eine NAT-IP-Konfiguration aus einem Anbietersubnetz. Für den Dienst sieht der Datenverkehr der Verbraucher so aus, als käme er aus dem NAT-Adresspool. Die Anwendung muss diese Quelladressen daher als Pfad über den Private Link service behandeln und darf nicht davon ausgehen, dass die ursprüngliche Clientadresse im Backend sichtbar ist.

Planen Sie die Kapazität des NAT-Subnetzes und die Adresszuweisung, bevor Sie den Dienst erstellen. Microsoft empfiehlt, für eine Standardbereitstellung mindestens acht NAT-IP-Adressen im Subnetz bereitzustellen. Die NAT-Adressen sind nicht die Adressen der Verbraucherendpunkte. Sie werden anbieter-seitig für den übersetzten Datenverkehr verwendet. Vermeiden Sie Überschneidungen und die beiläufige Wiederverwendung in nicht zusammenhängenden Entwürfen. Wenn der Dienst über mehrere Frontendkonfigurationen bereitgestellt wird oder ein hohes Verbindungsvolumen hat, prüfen Sie die dokumentierten Anforderungen an Skalierung und Subnetz für die tatsächliche Topologie.

Nach dem Erstellen des Dienstes generiert Azure einen global eindeutigen Alias. Teilen Sie diesen Alias oder die Ressourcen-URI mit zugelassenen Verbrauchern. Konfigurieren Sie Sichtbarkeit und Berechtigungen für die automatische Genehmigung sorgfältig. Ein Dienst kann festlegen, welche Abonnements ihn sehen oder anfordern dürfen. Die Genehmigung bestimmt, ob eine angeforderte Verbindung nutzbar wird. Eine manuelle Genehmigung ist sinnvoll, wenn jeder Mandant geprüft werden muss. Die automatische Genehmigung kann den Betriebsaufwand für eine vertrauenswürdige Gruppe von Abonnements senken, sollte aber auf die vorgesehenen Identitäten beschränkt sein.

Der Anbieter kann eingehende Verbindungen privater Endpunkte prüfen und sie genehmigen oder ablehnen. Ein Endpunkt mit ausstehendem oder abgelehntem Status kann keinen Anwendungsdatenverkehr übertragen. Die Genehmigung ist nicht mit der Anwendungsautorisierung gleichzusetzen. Nach dem Verbindungsaufbau benötigt die Anwendung weiterhin eigene Identitätsprüfungen, Token, Zertifikate oder andere Kontrollen. Ein privater Netzwerkstandort beweist nicht, dass ein Aufrufer auf Finanzdaten zugreifen darf.

### Planung des Verbraucherendpunkts

Wählen Sie vor der Bereitstellung das VNet und Subnetz aus, in dem die Netzwerkschnittstelle des Endpunkts angelegt wird. Der Endpunkt muss sich in derselben Region und demselben Abonnement wie sein VNet befinden. Prüfen Sie die Subnetzrichtlinien und die verfügbare Adresskapazität. Für den gesamten Lebenszyklus belegt jeder Endpunkt eine private Adresse aus diesem Subnetz. Der Zieldienst kann mehrere Unterressourcen bereitstellen, etwa einen bestimmten Speicherdienstendpunkt. Bei Auswahl der falschen Unterressource kann eine gültige Netzwerkschnittstelle entstehen, die jedoch nicht die vorgesehene Anwendungskomponente erreicht.

Der Verbraucher gibt eine Ressourcen-ID oder einen Alias, eine Zielunterressource, eine Verbindungsmethode und optional eine Anforderungsnachricht an. Wenn der Verbraucher keine Rechte zur Genehmigung der anbieterseitigen Verbindung hat, verwenden Sie den Workflow für die manuelle Genehmigung und nennen Sie in der Nachricht Umgebung, Workload und Kontaktreferenz. Prüfen Sie anschließend den Verbindungsstatus. Nur eine genehmigte Verbindung kann Datenverkehr übertragen.

Ein privater Endpunkt ist über sein VNet, entsprechend per Peering verbundene VNets und lokale Umgebungen erreichbar, die über VPN oder ExpressRoute verbunden sind. Sowohl das Routing als auch DNS müssen funktionieren. Eine private Adresse allein stellt nicht sicher, dass der Client den Diensthostnamen in diese Adresse auflöst. Die DNS-Konfiguration wird in der begleitenden Lektion behandelt, gehört aber von Anfang an zum Entwurf des Endpunkts.

### Muster für Service Endpoints und Private Link service vergleichen

| Design | Einrichtung auf Anbieterseite | Einrichtung auf Verbraucherseite | Netzwerkergebnis |
| --- | --- | --- | --- |
| Privater Zugriff auf Azure PaaS | Unterstützte Azure-Ressource | Privater Endpunkt für Ressource und Unterressource | Private IP-Schnittstelle im VNet des Verbrauchers |
| Gemeinsamer Dienst einer Organisation | Standard Load Balancer und Private Link service | Privater Endpunkt mit Alias oder Ressourcen-ID | Privater Pfad des Verbrauchers zum Anbieterdienst |
| Service Endpoint | Service Endpoint im Subnetz aktiviert und Dienstfirewall aktualisiert | Keine Endpunkt-NIC und keine Genehmigung durch den Anbieter | VNet-Identität erreicht den öffentlichen Dienstendpunkt über das Azure-Netzwerk |
| VNet-Peering | VNet-Adressräume und Peeringrichtlinien | Peeringbeziehung in beiden Netzwerken | Erreichbarkeit auf Netzwerkebene zwischen den per Peering verbundenen VNets |

Verwenden Sie einen Private Link service, wenn ein Anbieter seinen eigenen Dienst vielen Verbraucher-VNets über unabhängige Verbindungen privat bereitstellen muss. Verwenden Sie Service Endpoints, wenn der Zugriff auf einen unterstützten Azure-Dienst über die Subnetzidentität gesteuert wird und kein Endpunkt mit privater IP-Adresse erforderlich ist. Verwenden Sie Peering für die Verbindung zwischen Netzwerken, wenn ein umfassender gerouteter Zugriff vorgesehen ist. Diese Muster lösen unterschiedliche Vertrauens- und Routingprobleme.

## So funktioniert es in der Praxis

Der Finanzanbieter verfügt über `vnet-provider` und eine Anwendung hinter dem Standard Load Balancer `slb-reporting`. Die Anwendung lauscht am Backend-Port des Load Balancers. Der Anbieter erstellt einen Private Link service mit dem vorgesehenen Load-Balancer-Frontend und einem dedizierten NAT-Subnetz. Das Team weist ausreichend NAT-Adressen zu, bestätigt, dass sie sich nicht mit Anbieterrouten überschneiden, und konfiguriert den Dienst so, dass neue Mandanten manuell genehmigt werden müssen.

Der Diensteigentümer kopiert den generierten Alias in das Onboarding-Ticket des Verbrauchers. Der Techniker des Verbrauchers prüft den Alias über den genehmigten Kanal des Anbieters, erstellt einen privaten Endpunkt in `vnet-finance-app`, wählt die dokumentierte Zielunterressource aus und gibt eine Anforderungsnachricht wie `finance-prod reporting API change 1842` ein. Der Anbieter prüft das Abonnement, den Anforderer und die vorgesehene Umgebung, bevor er die Anforderung genehmigt. Beide Teams warten, bis der Verbindungsstatus „genehmigt“ lautet und die Bereitstellung des Endpunkts abgeschlossen ist.

Der Anbieter prüft den Zustand des Backends und die Anwendungsautorisierung. Der Verbraucher prüft die Namensauflösung und ruft die API mit dem üblichen Diensthostnamen auf. Er ersetzt den Hostnamen nicht durch eine fest codierte IP-Adresse, da dies DNS-basiertes Failover und das Verhalten bei der Zertifikatsnamensprüfung umgehen würde. Der Test des Verbrauchers muss aus dem VNet oder einem verbundenen Netzwerk stammen, das den privaten Endpunkt routen kann.

Ein guter Abnahmenachweis enthält die Ressourcen-ID des Endpunkts, die Zielressource, die Unterressource, die private IP-Adresse, das DNS-Ergebnis, den Genehmigungsstatus, den NAT-Adressbereich des Anbieters und eine erfolgreiche authentifizierte Anwendungsanforderung. Er enthält außerdem einen Negativtest, der zeigt, dass ein nicht genehmigter Endpunkt keine Verbindung herstellen kann. Der Anbieter überwacht Verbindungsanforderungen und lehnt veraltete oder nicht erkannte Anforderungen ab. Wenn ein Verbraucher außer Betrieb genommen wird, koordinieren beide Teams das Entfernen des Endpunkts und die Bereinigung der Verbindung.

Eine einfache Netzwerkskizze sieht so aus:

```text
Consumer-App -> private Endpunkt-IP des Consumers -> Private-Link-Netzwerk
             -> NAT-IP des Anbieters -> Standard Load Balancer -> Dienstinstanzen
```

Die Pfeile zeigen die Verbindungsrichtung. Sie bedeuten nicht, dass der Anbieter eine Sitzung im VNet des Verbrauchers initiieren kann. Wenn ein Sicherheitsprüfer nach der ursprünglichen Quelladresse des Verbrauchers im Backend fragt, erläutern Sie das NAT-Verhalten auf Anbieterseite. Verwenden Sie zur Zuordnung die Anwendungsidentität oder ein separat unterstütztes Signal zur Clientidentität.

:::predict Ein privater Endpunkt für einen Consumer hat eine private IP-Adresse und der Client löst den Dienstnamen zu dieser Adresse auf. Der Verbindungsstatus beim Anbieter lautet jedoch weiterhin Pending. Sollte das Anwendungsteam zuerst den Dienst-Listener untersuchen?
Prüfen Sie zuerst gemeinsam mit den beiden Zuständigen die Genehmigung auf Anbieterseite und die Bereitstellung des Endpunkts. Bei ausstehender Genehmigung ist die Verbindung noch nicht nutzbar, auch wenn der Consumer eine Netzwerkschnittstelle und eine DNS-Antwort hat. Bestätigen Sie über den genehmigten Kanal die Ressource der Anfrage, das Abonnement und die vorgesehene Umgebung. Testen Sie nach der Genehmigung die authentifizierte Anwendungsanfrage und bewahren Sie den Verbindungsstatus als Abnahmenachweis auf.
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "Genehmigung durch den Anbieter und Berechtigung des Consumers prüfen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Der Consumer-Endpunkt hat eine private IP-Adresse und DNS löst den Namen dorthin auf. Die Verbindung beim Anbieter steht aber auf Pending. Was sollten die Zuständigen für die Anbindung zuerst prüfen?",
      "choices": [
        {
          "label": "Bestätigen Sie beim Anbieter die Zielressource und das Abonnement, holen Sie die Genehmigung ein und warten Sie, bis die Verbindung bereitgestellt ist.",
          "verdict": "best",
          "outcome": "Die Verbindung durchläuft die vorgesehene Genehmigungsgrenze des Anbieters, bevor die Anwendung getestet wird.",
          "explain": "Der Anbieter steuert die Veröffentlichung des Dienstes und die Annahme der Verbindung. Eine Netzwerkschnittstelle und eine DNS-Antwort beim Consumer beweisen nicht, dass die Dienstverbindung nutzbar ist.",
          "next": "second"
        },
        {
          "label": "Ersetzen Sie den Endpunkt durch eine öffentliche Route, damit die Anwendung den Dienst sofort erreicht.",
          "verdict": "avoid",
          "outcome": "Der Consumer umgeht die vorgesehene private Dienstverbindung, während die Anfrage beim Anbieter noch ungeklärt ist.",
          "explain": "Eine ausstehende Anfrage ist keine genehmigte Verbindung. Bestätigen Sie über den genehmigten Kanal die Zielressource und die anfragende Person. Warten Sie dann auf Genehmigung und Bereitstellung durch den Anbieter."
        }
      ]
    },
    "second": {
      "prompt": "Die Verbindung steht auf Approved und die API-Anfrage erreicht den Dienst, der mit einem Berechtigungsfehler antwortet. Was sollten beide Teams als Nächstes prüfen?",
      "choices": [
        {
          "label": "Genehmigen Sie alle ausstehenden Consumer-Anfragen, denn private IP-Konnektivität beweist, dass die Clients vertrauenswürdig sind.",
          "verdict": "avoid",
          "outcome": "Nicht überprüfte Consumer könnten einen Zugang erhalten, während der Berechtigungsfehler der Anwendung ungelöst bleibt.",
          "explain": "Ein privater Netzwerkstandort belegt weder die Identität des Aufrufers noch dessen Berechtigungen. Genehmigen Sie nur die vorgesehene Verbindung und setzen Sie die Anwendungsberechtigungen unabhängig davon durch."
        },
        {
          "label": "Prüfen Sie die Identität und die Berechtigungsentscheidung der Anwendung für die Anfrage. Lassen Sie den Pfad über den privaten Endpunkt unverändert.",
          "verdict": "best",
          "outcome": "Die Teams trennen die Netzwerkkonnektivität von der Zugriffsentscheidung der Anwendung.",
          "explain": "Private Link ermöglicht private Konnektivität, aber keine Anwendungsberechtigungen. Prüfen Sie die Identität des Aufrufers und die Dienstberechtigungen, ohne den Netzwerkzugriff auszuweiten."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- Die Anbieterressource als privaten Endpunkt bezeichnen. Der Anbieter veröffentlicht einen Private Link service. Der Verbraucher erstellt den privaten Endpunkt.
- Einen Basic Load Balancer für die Standardarchitektur eines Private Link service verwenden. Der dokumentierte Dienstpfad erfordert einen Standard Load Balancer.
- NAT-IP-Adressen als Adressen von Verbraucherendpunkten behandeln. Sie sind anbieterseitige Quelladressen für übersetzten Datenverkehr.
- Vergessen, dass bei ausstehender Genehmigung kein Datenverkehr möglich ist. Prüfen Sie den Verbindungsstatus auf beiden Seiten.
- Annehmen, dass der Anbieter Verbindungen zu Verbrauchern initiieren kann. Der Verbraucher initiiert die unidirektionale Verbindung.
- Private Konnektivität als einzige Autorisierungskontrolle verwenden. Erzwingen Sie auch Anwendungsidentität und das Prinzip der geringsten Berechtigung.
:::

:::exam-lens Prüfungsfokus
- Den anbieterseitigen Private Link service vom verbraucherseitigen privaten Endpunkt unterscheiden.
- Den Standard Load Balancer und das NAT-Subnetz des Anbieters in der Standardarchitektur des Dienstes erkennen.
- Für die Verbindung des Verbrauchers den Alias oder die Ressourcen-ID und die korrekte Zielunterressource verwenden.
- Die Verbindungsstatus „ausstehend“, „genehmigt“, „abgelehnt“ und „getrennt“ interpretieren.
- Je nach erforderlichem Umfang und Vertrauensbereich zwischen Private Link service, Service Endpoint und VNet-Peering wählen.
:::

## Zusammenfassung

- Mit einem Private Link service kann ein Anbieter seinen eigenen Dienst privat für Verbraucher-VNets bereitstellen.
- Eine Standardbereitstellung verwendet einen Standard Load Balancer und eine anbieterseitige NAT-IP-Konfiguration.
- Verbraucher erstellen private Endpunkte und initiieren Verbindungen mit einer Ressourcen-ID oder einem Alias.
- Der Anbieter kontrolliert die Genehmigung von Anforderungen. Die Anwendung kontrolliert weiterhin die Benutzerautorisierung.
- Planen Sie vor der Produktionsbereitstellung Adresskapazität, Zielunterressource, Routing und DNS.
