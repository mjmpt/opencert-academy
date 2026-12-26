---
id: az700-l-connectivity-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: de
title: Architektur, SKUs und Hub-Dienste von Virtual WAN
summary: Wähle eine Virtual-WAN-Architektur und stelle Hub-Gateways in einem Umfang bereit, der den Anforderungen für die Anbindung von Zweigstellen
  und Cloud-Umgebungen entspricht.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-about
  title: What is Azure Virtual WAN?
  checked: '2026-12-12'
  expect:
  - Azure Virtual WAN is a networking service that brings many networking
  - Connectivity automation from Virtual WAN Partner devices
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-site-to-site-portal
  title: Create a site-to-site connection using Virtual WAN
  checked: '2026-12-12'
  expect:
  - use Virtual WAN to connect to your resources
  - Create a virtual WAN Configure virtual hub Basic settings
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub?view=azure-cli-latest
  title: Azure CLI virtual hub reference
  checked: '2026-12-12'
  expect:
  - az network vhub list List virtual hubs. Extension GA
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
Ein Einzelhändler betreibt 140 Filialen, eine Belegschaft im Homeoffice und Workloads in mehreren Azure-Regionen. Jede Filiale verfügt über eine verwaltete SD-WAN-Appliance, und das Sicherheitsteam möchte ausgewählten Datenverkehr zentral überprüfen. Beim aktuellen Design kommen einzeln konfigurierte VPN-Gateways und viele manuell gepflegte Routen zum Einsatz. Das Plattformteam prüft Virtual WAN und muss entscheiden, welche SKU, welches Hub-Layout und welche Gateway-Skalierung zu den Serviceanforderungen passen.
:::

## Das musst du wissen

### Virtual WAN ist eine Orchestrierungs- und Transitarchitektur

Azure Virtual WAN bündelt Zweigstellenanbindung, Remote-User-VPN, ExpressRoute, VNet-Transit, Routing und Sicherheitsdienste in einer hubbasierten Architektur. Eine Virtual-WAN-Ressource ist der globale Container für die Steuerungsebene. Ein virtueller Hub ist ein regionales, von Microsoft verwaltetes Netzwerkkonstrukt, das Gateways und einen Hub-Router hostet. Virtuelle Netzwerke und Zweigstellen werden als Spokes mit Hubs verbunden.

Virtual WAN ist nützlich, wenn eine Organisation Konnektivität über viele Zweigstellen, Benutzer und Azure-Netzwerke zentral verwalten muss. Es automatisiert Teile des Konnektivitätsmodells, macht jedoch Routenplanung, Adressplanung, Abhängigkeiten von Anbietern oder Betriebstests nicht überflüssig. Ein Hub ist nicht dasselbe wie ein vom Kunden verwaltetes VNet. Der Adressbereich des Hubs muss so geplant werden, dass er sich nicht mit verbundenen Netzwerken überschneidet.

### Basic und Standard unterstützen unterschiedliche Architekturen

Basic ist für eine begrenzte Site-to-Site-VPN-Architektur vorgesehen. Standard unterstützt die umfassenderen Virtual-WAN-Funktionen, die für Transitdesigns in Produktionsumgebungen genutzt werden, darunter mehrere Gateway-Typen, VNet-Konnektivität und erweitertes Hub-Routing. Prüfe vor der SKU-Auswahl die aktuelle Funktionsmatrix, da sich die Verfügbarkeit einzelner Dienste ändern kann.

Der Virtual-WAN-Typ ist eine Entscheidung, die den gesamten Lebenszyklus betrifft. Ein Design, das transitive VNet-Konnektivität, ExpressRoute-Integration, Remote-User-Zugriff oder erweitertes Hub-Routing erfordert, benötigt in der Regel Standard. Gehe nicht davon aus, dass ein Basic-WAN später ohne Migration alle Standard-Funktionen bereitstellen kann. Richte deine Entscheidung nach den erforderlichen Diensten und dem Konnektivitätsmuster aus, nicht nur nach der Anzahl der Standorte.

### Hubs sind regional, die Gateway-Kapazität wird explizit festgelegt

Erstelle Hubs in den Azure-Regionen, in denen die Organisation Netzwerk-Transit benötigt. Stelle die erforderlichen Gateway-Typen in jedem Hub bereit, etwa Site-to-Site-VPN, Point-to-Site-VPN oder ExpressRoute. Ein Hub kann mehrere Gateway-Typen hosten. Jedes Gateway hat eine eigene Konfiguration für Skalierungseinheiten und ein eigenes Kapazitätsverhalten. Skalierungseinheiten sind keine einheitliche Maßeinheit für alle Gateway-Typen. Verwende daher die Dimensionierungsempfehlungen für den jeweiligen Dienst.

Schätze die Anzahl der Zweigstellen, die gleichzeitigen Remote-Benutzer, den Durchsatz, die Routenanzahl und die erwartete Failover-Last ab. Ein Gateway, das nur für die durchschnittliche Auslastung dimensioniert ist, kann bei einem regionalen Vorfall unzureichend sein. Berücksichtige die Anzahl der VPN-Tunnel und die Leistungsfähigkeit der verbundenen Zweigstellengeräte. Ein Gateway im Hub macht nicht automatisch jeden Spoke erreichbar. Dafür müssen Zuordnungen, Routenverteilung und Routing-Absichten konfiguriert sein.

### Wähle Architekturtypen und Dienste gezielt aus

Die Virtual-WAN-Topologie kann mit einem einzelnen Hub oder mehreren regionalen Hubs aufgebaut werden. Ein einzelner Hub reduziert die Anzahl der Komponenten, bildet aber eine größere Fehler- und Latenzdomäne. Mit mehreren Hubs lässt sich der Transit näher an Workloads und Zweigstellen platzieren. Dafür sind klare Richtlinien für Inter-Hub-Verbindungen und Routen erforderlich.

Zum Dienstumfang können VPN-Konnektivität, ExpressRoute, VNet-Transit, Azure Firewall und Drittanbieter-NVAs gehören. Wähle die Dienste passend zu den Datenflüssen aus. Beispielsweise kann eine Filiale per SD-WAN mit einem VPN-Hub verbunden werden, während ein Azure-Anwendungs-VNet für den Transit mit demselben Hub verbunden ist. Ist eine Überprüfung verpflichtend, leite den relevanten Datenverkehr über den ausgewählten Firewall- oder NVA-Pfad und überprüfe das Routing für den Rückverkehr.

| Bedarf | Virtual-WAN-Designelement | Designfrage |
| --- | --- | --- |
| Verbindung von Zweigstellen mit Azure | Site-to-Site-VPN-Gateway oder Partnerautomatisierung | Wie viele Standorte und Tunnel müssen unterstützt werden? |
| Zugriff für Mitarbeiter im Homeoffice | Point-to-Site-Gateway | Welche Anforderungen gelten für Authentifizierung und Client-Skalierung? |
| Zugriff über private Leitung | ExpressRoute-Gateway | Welche Leitungen, Regionen und Routen werden benötigt? |
| VNet-Transit | Standard-Hub und VNet-Verbindungen | Welche Spokes können miteinander kommunizieren, und über welchen Pfad? |
| Zentrale Überprüfung | Azure Firewall oder unterstützte NVA-Integration | Welche Routenpräfixe müssen durch die Überprüfung geleitet werden? |
| Regionale Wiederherstellung | Mehrere Hubs und getestete alternative Pfade | Was geschieht, wenn ein Hub oder eine Region nicht verfügbar ist? |

## So funktioniert es in der Praxis

Der Einzelhändler beginnt mit zwei Standard-Virtual-WAN-Hubs in der Nähe seiner wichtigsten Azure-Regionen. Das Netzwerkteam erfasst die Standorte der Filialen, Gerätetypen der Zweigstellen, gleichzeitige Benutzer, Anwendungspräfixe und regionale Abhängigkeiten. Es ermittelt, welche Filialen Partnerautomatisierung nutzen und für welche manuell konfigurierte Site-to-Site-Tunnel erforderlich sind.

Das Plattformteam erstellt die Virtual-WAN-Ressource und regionale Hubs mit sich nicht überschneidenden Adressbereichen. Es stellt die erforderlichen VPN- und ExpressRoute-Gateways bereit und wählt Skalierungseinheiten anhand der aktuellen Kapazitätsempfehlungen und gemessenen Spitzenlasten aus. Jedes VNet wird mit dem vorgesehenen Hub verbunden. Anschließend definiert das Team Routen-Zuordnungen und Routenverteilung, sodass Routen für Filialen, VNets und Remote-Benutzer nur dort sichtbar sind, wo sie benötigt werden.

Ein Betriebsarbeitsblatt kann das Design dokumentieren:

```text
WAN-SKU: Standard
Hubregion: North Europe, Hubpräfix: 10.250.0.0/23
Filialanbindung: Partner-SD-WAN zum Site-to-Site-VPN-Gateway
Azure-Anbindung: Spoke-VNets mit regionalem Hub verbunden
Inspektion: ausgewählte Internet- und Ost-West-Präfixe über NVA
Prüfung: Filialroute, effektive VNet-Route, Rückweg, Failover
```

Diese Adressen und Dienstauswahlen sind Beispiele, keine Bereitstellungsbefehle. Vor dem Erstellen der Ressourcen überprüft das Team die regionale Verfügbarkeit, die Kapazität der Hub-Präfixe, Gateway-Skalierungsoptionen, Berechtigungen, Kontingente und die Einsatzbereitschaft der Anbieter. Es richtet eine Pilotfiliale und einen Test-Spoke ein, prüft den Datenverkehr in beide Richtungen und erweitert die Bereitstellung anschließend in kontrollierten Gruppen. Die Überwachung sollte den Tunnelstatus, Routenänderungen, Gateway-Metriken und die Erreichbarkeit auf Anwendungsebene umfassen.

### Hub-Bestand mit Azure CLI überprüfen

Die Virtual-WAN-Befehlsgruppe wird von der virtual-wan-CLI-Erweiterung bereitgestellt. Liste die Hubs in der ausgewählten Ressourcengruppe auf, bevor du sie mit dem regionalen Design vergleichst:

```bash
az network vhub list --resource-group rg-network --output table
```

Dieser Inventarbefehl ist schreibgeschützt. Vergleiche die Region und das Adresspräfix jedes Hubs mit dem Kapazitätsarbeitsblatt und dem IPAM-Eintrag.

### Praxisbeispiel: Anforderungen der Filialen in Hub-Tests umsetzen

Die Zahl von 140 Filialen des Einzelhändlers beantwortet für sich genommen nicht die Kapazitätsfrage. Ermitteln Sie die Zahl gleichzeitiger Verbindungen, die erwartete Bandbreite, die Verkehrsrichtung, die regionale Platzierung der Arbeitslasten und welche Datenströme zentral überprüft werden müssen. Trennen Sie Anforderungen für den Transit zwischen Filialen und Azure vom Fernzugriff durch Nutzende, da dafür unterschiedliche Gatewaydienste und Richtlinien gelten können. Legen Sie fest, welche Hub-Routentabellen Filialpräfixe empfangen und welche Arbeitslastpräfixe sie lernen dürfen. Definieren Sie eine klare Grenze für Datenverkehr, der nicht in ein anderes Segment geleitet werden darf. Ordnen Sie jede regionale Arbeitslast dem vorgesehenen Hub zu und bestimmen Sie, wie sich Routen verhalten, wenn eine Region oder ein Anbieterpfad ausfällt. Das Plattformteam sollte einen Pilotbetrieb mit repräsentativen Filialen und einer kontrollierten Arbeitslast durchführen, effektive Routen prüfen und Durchsatz sowie Failover festhalten, bevor der Entwurf ausgeweitet wird. Prüfen Sie den Inspektionspfad mit genehmigtem Testdatenverkehr und bestätigen Sie, dass nicht ausgewählter Datenverkehr der dokumentierten Route folgt. Gatewaygröße und SKU sollten sich an diesen Messwerten und den Dienstfunktionen orientieren, nicht an einer geratenen Eins-zu-eins-Zuordnung zur Filialzahl. So erhält der Einkauf eine belastbare Entscheidungsgrundlage und der Betrieb eine wiederholbare Migrationsprüfliste.

:::predict Der Einzelhändler hat 140 SD-WAN-Filialen, Arbeitslasten in mehreren Regionen und die Vorgabe, ausgewählten Datenverkehr zentral zu überprüfen. Viele manuell gepflegte VPN-Routen sind schwer zu verwalten. Welchen Entwurf für Virtual WAN sollte das Team prüfen?
Prüfen Sie Standard Virtual WAN mit regionalen Hubs und geeigneten VPN- oder SD-WAN-Verbindungen. Legen Sie anschließend Routentabellen und Sicherheitsprüfpfade für ausgewählten Datenverkehr fest. Dimensionieren Sie die Gatewaykapazität anhand der Anforderungen und testen Sie Erreichbarkeit zwischen Filialen und Arbeitslasten sowie das Prüfverhalten, bevor Sie manuell konfigurierte Gateways migrieren.
:::
```oca-lab
{
  "id": "az700-connectivity-4-vwan-hub-review",
  "type": "branch",
  "title": "Virtual-WAN-Hubs für verteilte Filialen planen",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "Der Einzelhändler hat 140 SD-WAN-Filialen, mehrere Azure-Regionen und ausgewählten Datenverkehr, der zentral geprüft werden muss. Welcher Entwurfsschritt kommt zuerst?",
      "choices": [
        {
          "label": "Erstellen Sie einen großen Hub und verbreiten Sie alle Routen überallhin, um den Verwaltungsaufwand zu verringern.",
          "verdict": "avoid",
          "outcome": "Eine breite Routenverbreitung kann Datenverkehr zwischen Segmenten ermöglichen, die laut Sicherheitsanforderung voneinander getrennt sein sollten.",
          "explain": "Zur Zentralisierung gehören ausdrücklich festgelegte Routinggrenzen. Definieren Sie Routentabellen und zulässige Pfade, statt eine allgemeine Verbreitung als sicher vorauszusetzen."
        },
        {
          "label": "Ordnen Sie Filial- und Arbeitslastpräfixe, den Bedarf an regionalen Anbindungen, den gleichzeitigen Datenverkehr und die prüfpflichtigen Datenströme zu.",
          "verdict": "best",
          "outcome": "Der Hub-Plan beruht auf Anforderungen an Konnektivität, Segmentierung und messbare Kapazität.",
          "explain": "Allein aus der Filialzahl lassen sich weder Hubgröße noch Routenrichtlinie bestimmen. Erfassen Sie Pfade und Prüfanforderungen, bevor Sie SKU und Kapazität wählen.",
          "next": "pilot"
        }
      ]
    },
    "pilot": {
      "prompt": "Der Hub-Aufbau ist entworfen. Was muss vor der Migration aller Filialen nachgewiesen werden?",
      "choices": [
        {
          "label": "Migrieren Sie zuerst alle Filialen und nutzen Sie Supporttickets, um fehlerhafte Routen oder Lücken bei der Prüfung aufzudecken.",
          "verdict": "avoid",
          "outcome": "Ein Routing- oder Prüfungsfehler kann die gesamte Umgebung betreffen, bevor das Team den Entwurf überprüft hat.",
          "explain": "Die Plattform braucht vor einer umfangreichen Migration einen kontrollierten repräsentativen Test. Prüfen Sie in einem Pilotbetrieb Erreichbarkeit, Segmentierung und Failover."
        },
        {
          "label": "Testen Sie repräsentative Filialpfade im Pilotbetrieb und prüfen Sie effektive Routen, die ausgewählte Datenverkehrsprüfung, den Durchsatz und das Failover in die vorgesehene Region.",
          "verdict": "best",
          "outcome": "Der Betrieb hat vor der breiten Migration beobachtete Nachweise zu Dienstpfaden und Wiederherstellungsverhalten.",
          "explain": "Ein Pilotbetrieb prüft, ob die Konfiguration den tatsächlichen Routing- und Sicherheitsanforderungen entspricht. Dokumentieren Sie die Ergebnisse anhand der genannten Arbeitslast- und Failover-Ziele."
        }
      ]
    }
  }
}
```

:::warning Häufige Stolperfallen
- Basic auswählen, weil damit zunächst ein Standort unterstützt wird, und erst später feststellen, dass Standard-Funktionen erforderlich sind. Erfasse vor der Bereitstellung alle Dienste, die in naher Zukunft benötigt werden.
- Virtual WAN als automatische Routingrichtlinie behandeln. Konfiguriere und überprüfe Zuordnungen, Routenverteilung und Routing-Absichten.
- Einen VNet- oder lokalen Adressbereich für einen Hub wiederverwenden. Reserviere in IPAM ein eindeutiges Hub-Präfix.
- Gateways nur anhand der Standortanzahl dimensionieren. Berücksichtige Durchsatz, Tunnel, gleichzeitige Verbindungen und Failover-Bedarf.
- Annehmen, dass jede Virtual-WAN-Funktion in jeder Region oder SKU verfügbar ist. Prüfe die aktuelle Supportmatrix.
- Einen einzelnen großen Hub einrichten, ohne die Auswirkungen eines regionalen Ausfalls zu testen. Definiere Wiederherstellungspfade und teste sie.
:::

:::exam-lens Prüfungsschwerpunkte
- Basic oder Standard anhand der Anforderungen an Konnektivität und Routing auswählen.
- Anforderungen für Zweigstellen, Remote-Benutzer, private Leitungen und VNets den Hub-Diensten zuordnen.
- Regionale Hubs und Gateway-Typen für die Topologie auswählen.
- Die Gateway-Skalierung anhand dienstspezifischer Kapazitätsanforderungen beurteilen.
- Fragen zur Adressplanung, zum Routing-Design und zur regionalen Ausfallsicherheit erkennen.
:::

## Zusammenfassung

- Virtual WAN zentralisiert Konnektivität mit einer globalen Ressource und regionalen Hubs.
- Standard bietet umfassendere Transit- und Routing-Funktionen für Produktionsumgebungen als Basic.
- Hubs hosten Gateway-Dienste und verbinden Zweigstellen und Azure-Netzwerke.
- Die erforderliche Gateway-Skalierung hängt vom Gateway-Typ und dem tatsächlichen Datenverkehrsprofil ab.
- Adressierung, Routen, Datenverkehrsüberprüfung und Failover bleiben explizite Designaufgaben.
- Teste die Konnektivität im Pilotbetrieb und überprüfe Rückpfade, bevor du die Bereitstellung erweiterst.
