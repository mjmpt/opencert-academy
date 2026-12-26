---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: de
title: Routing im Virtual Hub und Netzwerk-Virtual-Appliances
summary: Steuern Sie Virtual-WAN-Routetabellen, Propagierung und Pfade über Drittanbieter-NVAs für einen vorhersehbaren Cloud-Transit.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
Ein Softwareunternehmen verbindet Entwicklungs-, Produktions- und Shared-Services-VNets mit einem Virtual-WAN-Hub. Eine Firewall-NVA eines Drittanbieters untersucht den Datenverkehr zwischen ausgewählten Anwendungsebenen und einem über ExpressRoute verbundenen Rechenzentrum. Nach einer Routenaktualisierung erreicht ein Spoke das Rechenzentrum, der Rückverkehr kommt jedoch nicht an. Der Netzwerkadministrator muss Routenassoziation, Propagierung und Next-Hop-Verhalten untersuchen, ohne jedes Präfix durch die NVA zu leiten.
:::

## Was Sie wissen müssen

### Der Hub-Router ermöglicht Transit

Ein virtueller Hub enthält einen von Microsoft verwalteten Router, der das Routing zwischen verbundenen Gateways und virtuellen Netzwerken übernimmt. Er kann Transit zwischen verbundenen VNets und Gateways bereitstellen. Die Hub-Routetabelle stellt Ziele und Next Hops dar, die von mit dem Hub verbundenen Ressourcen verwendet werden. Sie ersetzt nicht die Prüfung der Routen auf der Spoke-NIC, der NVA, dem lokalen Router und dem Anwendungs-Subnetz.

Beim Routing im virtuellen Hub bestimmen Routetabellen und Routenbezeichnungen, welche Routen einer Verbindung zugeordnet werden und welche Routen sie propagiert. Die Assoziation steuert, welche Routetabelle vom Datenverkehr verwendet wird, der über eine Verbindung eingeht. Die Propagierung steuert, welche Routetabellen die Präfixe der Verbindung lernen. Dies sind getrennte Vorgänge. Eine Verbindung kann eine Routetabelle verwenden, während ihre Routen in andere Tabellen propagiert werden.

### Routenassoziation und Propagierung legen Richtlinien fest

Beginnen Sie mit den Anforderungen an den Datenverkehr. Legen Sie fest, welche VNets, Branches und Gateways direkt miteinander kommunizieren, welche über eine Inspektion geleitet werden und welche isoliert sein sollen. Definieren Sie anschließend Routetabellen und Bezeichnungen, um diese Gruppen abzubilden. Vermeiden Sie einen Entwurf, bei dem alle Verbindungen dieselbe Standardtabelle verwenden, nur weil dies die einfachste anfängliche Einstellung ist.

Eine Route enthält ein Zielpräfix und Next-Hop-Informationen. Wenn mehrere Routen zutreffen, hängt die ausgewählte Route von der Präfixlänge und dem Routingverhalten ab. Eine propagierte Route, die in der erwarteten Tabelle fehlt, kann keinen Datenverkehr weiterleiten. Eine Route, die auf eine NVA verweist, kann dennoch fehlschlagen, wenn der NVA eine Rückroute fehlt, eine Sicherheitsrichtlinie den Datenverkehr blockiert oder die Appliance nicht für das gewählte Integrationsmodell konfiguriert ist.

Planen Sie bei zustandsbehafteter Inspektion symmetrische Pfade. Läuft der Hinverkehr über die NVA, während der Rückverkehr sie umgeht, verwirft die Firewall möglicherweise die Sitzung. Verfolgen Sie für jeden erforderlichen Datenfluss Quelle, Ziel, Next Hop für den Hinweg und Next Hop für den Rückweg. Stellen Sie sicher, dass die Routen an beiden Enden mit der Inspektionsrichtlinie übereinstimmen.

### Integrieren Sie eine NVA für ausgewählte Cloud-Pfade

Virtual WAN unterstützt die Integration von Drittanbieter-NVAs in einem virtuellen Hub für Konnektivitäts- und Sicherheitsmuster. Bereitstellungsmodell und unterstützte Produkte bestimmen, wie die Appliance bereitgestellt, skaliert und verwaltet wird. Befolgen Sie die aktuellen Integrationsanweisungen des Anbieters und die Microsoft-Supportmatrix für das ausgewählte Produkt. Gehen Sie nicht davon aus, dass eine beliebige VM in einem Hub dieselbe verwaltete Routingintegration bietet wie ein unterstütztes NVA-Angebot.

Der NVA-Pfad kann je nach Architektur und Konfiguration zur Inspektion von Branch-zu-VNet-, VNet-zu-VNet- oder anderen genehmigten Datenflüssen verwendet werden. Definieren Sie die Datenverkehrsklassen, bevor Sie die Propagierung ändern. Leiten Sie nur die relevanten Ziele über die Appliance. Sorgen Sie dafür, dass Verwaltungs- und Integritätsdatenverkehr erreichbar bleibt, und richten Sie explizite Rückpfade ein. Führt die NVA eine Quell-NAT aus, dokumentieren Sie die Auswirkungen auf Protokolle, Zulassungslisten und die Problembehandlung.

### Beginnen Sie die Diagnose beim Routenzustand

Kann ein Spoke ein Ziel nicht erreichen, bestätigen Sie zuerst, dass die VNet-Verbindung bereitgestellt und der vorgesehenen Routetabelle zugeordnet ist. Prüfen Sie, ob das Zielpräfix in dieser Tabelle vorhanden ist und ob der ausgewählte Next Hop dem Entwurf entspricht. Untersuchen Sie anschließend die Route und Richtlinie der NVA, das nachgelagerte Gateway oder den lokalen Router sowie die Rückroute. Effektive Routen auf einer VM-NIC helfen festzustellen, ob Subnetzrouten, Systemrouten oder UDRs den erwarteten Pfad verändern.

Network Watcher und Tools zur Verbindungsproblembehandlung können helfen, Azure-Pfadprobleme einzugrenzen. Sie belegen jedoch nicht, dass die Richtlinie einer Drittanbieter-Appliance den Datenfluss erlaubt. Ordnen Sie Routennachweise den Sitzungprotokollen und Paketmitschnitten der Appliance zu, sofern dies genehmigt ist. Halten Sie Zeitstempel und Angaben zum Fünf-Tupel fest, damit die Azure- und Anbieter-Teams die Nachweise abgleichen können.

| Konfigurationskonzept | Auswirkung | Diagnosefrage |
| --- | --- | --- |
| Routetabellenassoziation | Wählt die von einer Verbindung verwendete Tabelle aus | Welche Routen verwendet diese Quelle? |
| Routenpropagierung | Gibt die Routen einer Verbindung an Tabellen weiter | Welche Tabellen haben das Zielpräfix gelernt? |
| Routenbezeichnung | Gruppiert das Propagierungsverhalten für Verbindungen | Gehört die vorgesehene Verbindung zu dieser Propagierungsgruppe? |
| NVA-Next-Hop | Leitet ausgewählten Datenverkehr über eine Appliance | Verfügt die Appliance über Hin- und Rückrouten? |
| Sicherheitsrichtlinie | Erlaubt oder verweigert Datenflüsse an der Appliance | Zeigen die Protokolle die erwartete Regel und Sitzung? |

## So funktioniert es in der Praxis

Der Administrator wählt eine bestimmte Quell-VM im Entwicklungs-VNet und eine Dienstadresse im Rechenzentrum aus. Er prüft die der VNet-Verbindung zugeordnete Routetabelle und bestätigt, dass das Präfix des Rechenzentrums vorhanden ist. Die ausgewählte Route sollte den Datenverkehr dieser Klasse an die NVA weiterleiten. Anschließend untersucht er die eigene Routetabelle der NVA und bestätigt eine Route zum über ExpressRoute verbundenen Pfad.

Für die Rückrichtung prüft der Administrator, ob der Router des Rechenzentrums über den vorgesehenen Hub-Pfad eine Route zum Entwicklungspräfix hat. Er stellt sicher, dass die Antwort denselben zustandsbehafteten Inspektionspfad durchläuft. Ist dies nicht der Fall, korrigiert er anhand der genehmigten Topologie die Propagierung oder Routenrichtlinie. Er validiert die Verbindung mit einer kontrollierten TCP-Verbindung und gleicht den Datenfluss mit dem Sitzungsprotokoll der NVA ab.

Der Problembehandlungsbericht sollte konkrete Pfade erfassen:

```text
Datenverkehr: 10.30.4.12:ephemeral -> 10.90.8.25:443
Spoke-Zuordnung: rt-app-inspection
Zielroute: 10.90.0.0/16 über Hub-NVA
NVA-Ausgangsroute: 10.90.0.0/16 über ExpressRoute-Pfad
Rückroute: 10.30.0.0/16 über denselben Hub-Inspektionspfad
Nachweis: effektive VM-Route, Hub-Routentabelle, NVA-Sitzungsprotokoll
```

Die Werte sind Beispiele. Verwenden Sie genehmigte Adressen und fügen Sie keine vertraulichen Paketinhalte in ein Ticket ein. Testen Sie nach einer Änderung beide Richtungen und einen zweiten Anwendungsdatenfluss. Prüfen Sie, ob nicht betroffene Präfixe weiterhin ihre vorgesehenen Pfade verwenden. Speichern Sie die Routen vor und nach der Änderung, damit ein Rollback die vorherige Assoziation oder Propagierung wiederherstellen kann.

### Routetabellen mit Azure CLI auflisten

Verwenden Sie den Befehl für Hub-Routetabellen, um die verfügbaren Richtlinientabellen zu prüfen. Dies ist eine schreibgeschützte Abfrage.

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

Untersuchen Sie anschließend die relevante Tabelle und vergleichen Sie ihre Präfixe und Next Hops mit dem vorgesehenen Datenfluss. Die CLI-Abfrage validiert weder die eigene Sicherheitsrichtlinie der NVA noch das Rückrouting.

:::predict Der Datenfluss `10.30.4.12:ephemeral -> 10.90.8.25:443` wählt `rt-app-inspection` und einen Zielhop über die Hub-NVA aus, doch im Spoke kommt keine Antwort an. Welche Pfadnachweise sollte die zuständige Fachkraft als Nächstes vergleichen?

Prüfen Sie die ausgehende NVA-Route zu `10.90.0.0/16`, die Sitzungshinweise der Appliance und die Rückroute für `10.30.0.0/16` durch denselben zustandsbehafteten Inspektionspfad. Vergleichen Sie die Hub-Routentabelle und die effektive VM-Route mit dem vorgesehenen Datenfluss, bevor Sie die Weitergabe oder Zuordnung ändern. Die Hinroute allein zeigt nicht, ob das Antwortpaket den kompatiblen Pfad genommen hat.
:::

:::warning Häufige Stolperfallen
- Assoziation und Propagierung verwechseln. Die eine wählt die Tabelle einer Verbindung aus, die andere steuert, in welchen Tabellen ihre Routen gelernt werden.
- Jedes Präfix ohne Prüfung der Kapazität oder der Rückroute über eine NVA leiten. Beschränken Sie die Inspektion auf den erforderlichen Datenverkehr.
- Annehmen, dass die Sichtbarkeit einer Azure-Route beweist, dass ein Paket die Appliance durchlaufen hat. Prüfen Sie die Richtlinie der NVA und die Sitzungsnachweise.
- Asymmetrisches Routing durch eine zustandsbehaftete Firewall ignorieren. Verfolgen Sie beide Richtungen.
- Ein nicht unterstütztes, allgemeines Appliance-Modell bereitstellen und eine verwaltete Hub-Integration erwarten. Bestätigen Sie das unterstützte Produkt und die Bereitstellungsmethode.
- Nur von der Quell-VM aus Fehler suchen. Prüfen Sie auch den Hub, die NVA und die Rückroute auf der Zielseite.
:::

:::exam-lens Prüfungsschwerpunkte
- Routing im virtuellen Hub anhand von Tabellen, Assoziationen, Propagierung und Bezeichnungen erklären.
- Die Routetabelle und den Next Hop bestimmen, die einen Datenfluss verarbeiten sollen.
- Eine unterstützte Drittanbieter-NVA für die Cloud-Konnektivität integrieren.
- Fehlende Routen und asymmetrische Rückpfade diagnostizieren.
- Selektive Inspektion beibehalten und die Auswirkungen auf nicht betroffene Routen überprüfen.
:::

## Zusammenfassung

- Der Hub-Router ermöglicht Transit zwischen verbundenen Gateways und VNets.
- Assoziation und Propagierung steuern unterschiedliche Aspekte des Routingverhaltens.
- Die NVA-Integration hängt vom unterstützten Bereitstellungsmodell ab.
- Zustandsbehaftete Inspektion erfordert die Analyse des Hin- und Rückpfads.
- Verwenden Sie Routetabellen, effektive Routen und Appliance-Protokolle gemeinsam.
- Validieren Sie Änderungen mit begrenztem Umfang in beide Richtungen und bewahren Sie Rollback-Nachweise auf.
