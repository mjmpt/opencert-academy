---
id: az700-l-core-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: de
title: Azure-Netzwerkadressräume und Subnetzlayouts planen
summary: Nicht überlappende Adressbereiche auswählen, Subnetze passend zu Azure-Reservierungen und Dienstanforderungen dimensionieren und öffentliche
  IP-Ressourcen für Konnektivität und Ausfallsicherheit planen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-faq
  title: Virtual Network FAQ (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A virtual network is a representation of your own network in the
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-addresses
  title: Public IP addresses (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Public IP addresses allow Internet resources to communicate inbound to Azure resources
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
Ein regionales Vertriebsunternehmen verlagert seine Lageranwendung nach Azure. Der vorgeschlagene Bereich 10.40.0.0/16 überschneidet sich mit einem Partnernetzwerk, das per VPN verbunden werden soll. Außerdem lässt der Entwurf für die Subnetze keinen Raum für die Einführung privater Endpunkte. Sie sollen den Adressplan überarbeiten, bevor die Landing Zone bereitgestellt wird.
:::

## Was Sie wissen müssen

### Mit Adresszuweisung und Konnektivität beginnen

Ein virtuelles Azure-Netzwerk (VNet) bildet eine private Adressgrenze für Ressourcen wie virtuelle Computer. Sein Adressraum besteht aus einem oder mehreren CIDR-Präfixen. Subnetze teilen diesen Raum in kleinere Präfixe auf und bilden die Platzierungsgrenze für Workloads und bestimmte Azure-Netzwerkdienste. Ein VNet macht sich überschneidende Netzwerke nicht routbar. Wenn ein VNet mit einem anderen VNet, einem Standortnetzwerk oder einem Partner kommunizieren muss, müssen die Präfixe so geplant werden, dass die Routenauswahl eindeutig ist.

Erfassen Sie alle Netzwerke, die jetzt oder später verbunden werden könnten: Hub- und Spoke-VNets, lokale Bereiche, Zweigstellennetzwerke, Partnerbereiche, per Peering verbundene Umgebungen sowie Adresspools für Container oder Appliances. Halten Sie sowohl aktuelle Zuweisungen als auch reservierte zukünftige Bereiche fest. Eine Überschneidung kann dazu führen, dass Peering oder VPN-Routing fehlschlägt, obwohl beide Seiten ansonsten korrekt konfiguriert sind. Network Address Translation kann manchmal eine unvermeidbare Überschneidung lösen, erhöht aber die Komplexität des Betriebs. Sie sollte keine standardmäßige Alternative zu einem sauberen Zuweisungsplan sein.

Verwenden Sie einen ausreichend großen privaten Bereich für das erwartete Wachstum, weisen Sie aber kein riesiges Präfix zu, ohne die Auswirkungen auf Routentabellen und Governance zu verstehen. Azure unterstützt das Hinzufügen von Adressbereichen zu einem vorhandenen VNet, vorbehaltlich der Dienstbeschränkungen. Die Größe eines Subnetzes lässt sich jedoch nicht ohne Weiteres direkt ändern, wenn es bereits Ressourcen enthält. Berücksichtigen Sie bei der ersten Zuweisung die spätere Platzierung von Diensten.

### Nutzbare Adressen berechnen, nicht nur die Präfixgröße

Ein CIDR-Präfix beschreibt den gesamten Adressblock. Bei IPv4 umfasst ein /24 256 Adressen und ein /27 32. Azure reserviert fünf Adressen in jedem Subnetz. Die ersten vier und die letzte Adresse können keinen Ressourcen zugewiesen werden. Ein /27 bietet daher 27 zuweisbare Adressen, nicht 32. Das ist bei kleinen Subnetzen für Appliances, Jump Hosts oder Integrationsdienste wichtig.

Planen Sie für die Anzahl der Netzwerkschnittstellen oder Dienstinstanzen, nicht nur für die Zahl der virtuellen Computer, die am ersten Tag sichtbar sind. Ein virtueller Computer kann mehrere NICs und private IP-Konfigurationen haben. Plattformdienste können beim Skalieren oder Aktualisieren Adressen belegen. Für einige delegierte Subnetze und verwaltete Netzwerkdienste gelten Mindestanforderungen an Präfixe. Prüfen Sie die aktuellen dienstspezifischen Anforderungen, bevor Sie eine Subnetzgrenze endgültig festlegen.

Ein gängiger Entwurf trennt Subnetze nach Funktion und Richtlinie: Anwendungsworkloads, Datendienste, Verwaltung, Firewall oder Network Virtual Appliance sowie private Endpunkte. So entstehen klare Bereiche, in denen Netzwerksicherheitsgruppen und Routentabellen angewendet werden können. Erstellen Sie nicht für jeden einzelnen virtuellen Computer ein eigenes Subnetz. Eine übermäßig kleinteilige Segmentierung erschwert die Adressverwaltung und die Richtlinienprüfung, ohne die Sicherheit automatisch zu verbessern.

### Subnetze innerhalb des VNets halten und Überschneidungen vermeiden

Jedes Subnetzpräfix muss in einen dem VNet zugewiesenen Adressbereich passen. Subnetze desselben VNets dürfen sich nicht überschneiden. Wenn zwei VNets per Peering verbunden werden, dürfen sich ihre Adressräume nicht überschneiden. Ein VNet kann mehrere Adresspräfixe haben, um Wachstum oder Migration zu unterstützen. Die Präfixe müssen dennoch gegenüber verbundenen Netzwerken eindeutig sein.

Bei einer Hub-and-Spoke-Topologie wird für gewöhnlich ein größerer Bereich für den Hub reserviert und den Spokes werden eindeutige Bereiche zugewiesen. Ein Hub könnte beispielsweise 10.60.0.0/20 verwenden, während Workload-Spokes separate /20-Bereiche wie 10.60.16.0/20 und 10.60.32.0/20 nutzen. Teilen Sie innerhalb jedes VNets die Subnetze an Grenzen auf, die Raum für das Wachstum von Diensten lassen. Übernehmen Sie dieses Beispiel nicht als allgemeingültigen Standard. Die tatsächlichen Bereiche müssen anhand der maßgeblichen IPAM-Daten der Organisation geprüft werden.

### Öffentliche IP-Ressourcen gezielt auswählen

Eine öffentliche IP-Ressource stellt eine internetfähige Adresse bereit, die unterstützten Azure-Ressourcen zugeordnet werden kann. Sie ist von der privaten Adresse getrennt, die innerhalb eines VNets zugewiesen wird. Verwenden Sie eine öffentliche Adresse nur, wenn der Entwurf einen internetseitig erreichbaren Endpunkt oder ein bestimmtes Muster für ausgehenden Datenverkehr erfordert. Öffentliche Erreichbarkeit sollte mit den passenden Dienst-, Filter- und Überwachungsmaßnahmen kombiniert werden.

Öffentliche IP-Adressen haben eine SKU, eine IP-Version, eine Zuweisungsmethode und eine Routingpräferenz. Die SKU Standard ist derzeit für die meisten neuen Entwürfe die passende Wahl. Öffentliche IP-Adressen der SKU Basic wurden am 30. September 2025 eingestellt. Ein neuer Bereitstellungsplan sollte sich daher nicht auf Basic stützen. Bei statischer Zuweisung bleibt die Adresse während der Lebensdauer einer Ressource stabil. Bei dynamischer Zuweisung kann sie sich ändern, wenn eine Ressource beendet oder gelöscht und neu erstellt wird. Das hängt von der Ressource und ihrer Konfiguration ab. Wenn eine Partnerfirewall eine Adresse zulässt, ist eine stabile Zuweisung wichtig.

Zonenredundante oder zonenspezifische Bereitstellungsoptionen beeinflussen die Ausfallsicherheit in unterstützten Regionen. Eine zonenredundante öffentliche IP kann über mehrere Verfügbarkeitszonen hinweg bereitgestellt werden. Eine zonale Adresse ist einer bestimmten Zone zugeordnet. Prüfen Sie vor der Auswahl die regionale Verfügbarkeit und die Zonenunterstützung des zugehörigen Dienstes. Eine ausfallsichere öffentliche Adresse allein macht die Anwendung nicht ausfallsicher. Frontend, Backend, Integritätsprüfungen und Failover-Entwurf müssen ebenfalls einen Zonen- oder Instanzausfall verkraften.

### Zuweisungsentscheidungen vergleichen

| Entwurfsentscheidung | Verwenden, wenn | Vor der Genehmigung prüfen |
| --- | --- | --- |
| Größeres VNet-Präfix | Mehrere Subnetze und zukünftige Workloads Platz benötigen | Überschneidungen mit verbundenen Netzwerken und Routenumfang |
| Kleineres Subnetz | Ein klar abgegrenzter Dienst einen bekannten, stabilen Adressbedarf hat | Fünf von Azure reservierte IPv4-Adressen und dienstspezifische Mindestgrößen |
| Statische öffentliche IP | DNS-Einträge, Partnerzulassungslisten oder stabiler eingehender Datenverkehr von der Adresse abhängen | SKU-Kompatibilität sowie Unterstützung in Region und Zone |
| Dynamische öffentliche IP | Der Verbraucher keine dauerhaft gleichbleibende Adresse benötigt | Ob Beenden, erneute Bereitstellung oder Neuzuweisung die Adresse ändert |
| Zusätzliches VNet-Präfix | Eine bestehende Zuweisung planmäßig erweitert werden muss | Überschneidungen mit Peering und VPN sowie Einschränkungen bei der Subnetzplatzierung |

## So funktioniert es in der Praxis

Dem Netzwerkteam steht für eine neue Produktionsregion 10.80.0.0/16 zur Verfügung. Im Rechenzentrum wird 10.0.0.0/8 verwendet. Der vorgeschlagene Bereich überschneidet sich damit und muss verworfen werden. IPAM bestätigt, dass 172.22.0.0/16 über alle aktuellen und geplanten Verbindungen hinweg ungenutzt ist. Das Team weist dem Hub 172.22.0.0/20 und dem ersten Anwendungs-Spoke 172.22.16.0/20 zu. Der Spoke benötigt ein Anwendungssubnetz, ein Subnetz für private Endpunkte und Platz für ein zukünftiges Integrationssubnetz.

Ein /24 umfasst 256 IPv4-Adressen, von denen 251 Azure zuweisen kann. Für die erste Anwendungsebene ist das großzügig bemessen, kann aber unnötig groß sein, wenn das Subnetz nur für einen kleinen, festgelegten Appliance-Pool vorgesehen ist. Ein /27 umfasst insgesamt 32 und davon 27 zuweisbare Adressen. Das Team prüft die geplante Skalierung und die Dienstanforderungen, bevor es ein Präfix auswählt. Es setzt die Anzahl der virtuellen Computer bei der Erstbereitstellung nicht mit dem gesamten Kapazitätsbedarf gleich.

Die folgenden Azure CLI-Befehle erstellen das VNet und zwei anfängliche Subnetze. Sie verwenden explizite Präfixe, damit Prüfende den bereitgestellten Plan mit dem IPAM-Eintrag vergleichen können. Das Beispiel dient der Veranschaulichung und setzt voraus, dass die Ressourcengruppe vorhanden ist und die Region die geplanten Dienste unterstützt.

```bash
az network vnet create \
  --resource-group rg-network-prod \
  --name vnet-prod-east \
  --location eastus \
  --address-prefixes 172.22.16.0/20 \
  --subnet-name snet-app \
  --subnet-prefixes 172.22.16.0/24

az network vnet subnet create \
  --resource-group rg-network-prod \
  --vnet-name vnet-prod-east \
  --name snet-private-endpoints \
  --address-prefixes 172.22.17.0/24
```

Vor der Bereitstellung gleicht die prüfende Person die Bereiche mit IPAM ab und kontrolliert, dass kein vorhandenes Subnetz eines der beiden Präfixe verwendet. Das Subnetz für private Endpunkte ist bewusst getrennt, da dafür möglicherweise andere Netzwerkrichtlinien gelten als für das Anwendungssubnetz. Das Team hält 172.22.18.0/24 als reservierten Bereich für eine zukünftige Integration fest, statt ein leeres Subnetz ohne Zuständigkeit oder Zweck anzulegen.

Wenn eine internetseitig erreichbare Anwendung ein stabiles Frontend benötigt, erstellt das Team eine statische öffentliche IP der SKU Standard und ordnet sie dem ausgewählten Ingress-Dienst zu. Eine stabile Adresse vereinfacht DNS und Partnerzulassungslisten. Die öffentliche IP-Ressource muss jedoch vom Dienst und der Region unterstützt werden. Bei der Bereitstellungsprüfung wird außerdem kontrolliert, ob ein zonenredundantes Frontend verfügbar ist und ob das Backend über ein unabhängiges, auf Integritätsprüfungen basierendes Failover verfügt.

:::predict Der vorgeschlagene VNet-Adressbereich `10.40.0.0/16` überschneidet sich mit einem Partnerbereich, der per VPN verbunden werden muss. IPAM bestätigt, dass `172.22.0.0/16` ungenutzt ist. Welche Adressentscheidung sollte die prüfende Person vor der Bereitstellung verlangen?

Lehnen Sie den überlappenden Bereich ab und verwenden Sie den genehmigten, überschneidungsfreien Plan `172.22.0.0/16`. Weisen Sie Hub und Spoke unterschiedliche Präfixe zu, behalten Sie ein separates Subnetz für Private Endpoints vor und dokumentieren Sie einen reservierten Block für spätere Integrationen. Prüfen Sie vor der Genehmigung in IPAM erneut alle bestehenden und geplanten Partner-, Zweigstellen-, Container- und VNet-Bereiche.
:::

```oca-lab
{
  "id": "az700-core1-address-plan-v1",
  "type": "branch",
  "title": "Adressplankonflikt beheben",
  "start": "overlap",
  "nodes": {
    "overlap": {
      "prompt": "Der Entwurf `10.40.0.0/16` überschneidet sich mit einem Partnerbereich, der für die VPN-Verbindung benötigt wird. Was sollte die prüfende Person tun?",
      "choices": [
        {
          "label": "Behalten Sie `10.40.0.0/16` bei, weil der Partner eine andere Ressourcengruppe verwendet.",
          "verdict": "avoid",
          "outcome": "Der Adresskonflikt bleibt bestehen und kann die Routenauswahl mehrdeutig machen.",
          "explain": "Grenzen von Ressourcengruppen ändern die IP-Routen nicht und beseitigen keine Überschneidung."
        },
        {
          "label": "Lehnen Sie die Überschneidung ab und genehmigen Sie einen überschneidungsfreien Bereich erst, nachdem IPAM ihn für alle geplanten Verbindungen bestätigt hat.",
          "verdict": "best",
          "outcome": "Der VNet-Plan lässt sich ohne mehrdeutige Partnerrouten verbinden.",
          "explain": "Der vorgeschlagene Bereich kollidiert mit einem bekannten VPN-Peer. IPAM und das vollständige Verbindungsinventar zeigen, ob eine Alternative verfügbar ist.",
          "next": "capacity"
        }
      ]
    },
    "capacity": {
      "prompt": "IPAM bestätigt, dass `172.22.0.0/16` ungenutzt ist. Was sollte der endgültige Plan festhalten?",
      "choices": [
        {
          "label": "Weisen Sie den gesamten Bereich einem Anwendungs-Subnetz zu und legen Sie die Dienstgrenzen nach der Bereitstellung fest.",
          "verdict": "avoid",
          "outcome": "Spezielle Anforderungen der Dienste und künftiges Wachstum hätten dann keine geprüfte Abgrenzung.",
          "explain": "Größe und Zweck des Subnetzes sollten vor der Bereitstellung geplant werden. Dazu gehören Richtlinien für private Endpoints und die erwartete Skalierung."
        },
        {
          "label": "Weisen Sie geprüfte Präfixe für Hub und Spoke zu, reservieren Sie ein separates Subnetz für Private Endpoints und dokumentieren Sie Platz für künftige Integrationen.",
          "verdict": "best",
          "outcome": "Der genehmigte Plan lässt ausdrücklich Raum für aktuelle und geplante Netzwerkdienste.",
          "explain": "Das Unterrichtsbeispiel verwendet getrennte Hub- und Spoke-Bereiche `/20` und reserviert für die Integration ein `/24`, statt ein Subnetz ohne Zuständigkeit anzulegen."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- Jede Adresse in einem Subnetz als zuweisbar zählen. Ziehen Sie von der Gesamtzahl jedes Subnetzes die fünf von Azure reservierten IPv4-Adressen ab.
- Nur die Azure-Seite eines VPN planen. Erfassen Sie Partner-, Zweigstellen-, Container- und zukünftige VNet-Bereiche, bevor Sie Präfixe auswählen.
- Subnetzpräfixe als nicht überlappend behandeln, weil sie sich in unterschiedlichen Ressourcengruppen befinden. Ressourcengruppen ändern das IP-Routing nicht.
- Eine öffentliche IP verwenden, obwohl ein privater Endpunkt oder verwalteter Ingress besser zur Anforderung passt. Öffentliche Erreichbarkeit vergrößert die Angriffsfläche und kann die Umsetzung von Kontrollen erschweren.
- Für einen Endpunkt in einer Partnerzulassungsliste eine dynamische Adresse auswählen. Verwenden Sie eine stabile Zuweisung, wenn der Verbraucher darauf angewiesen ist, dass die Adresse gleich bleibt.
- Annehmen, eine zonenredundante öffentliche IP allein gewährleiste die Verfügbarkeit der Anwendung. Prüfen Sie auch das Failover-Design für Frontend und Backend.
:::

:::exam-lens Prüfungsschwerpunkte
- Die zuweisbare IPv4-Kapazität nach Abzug der fünf von Azure reservierten Adressen berechnen.
- Adressüberschneidungen zwischen VNets und verbundenen Netzwerken als Hindernis für den Entwurf erkennen.
- Adresspräfixe auswählen, die Platz für Subnetze und geplantes Dienstwachstum lassen.
- VNet-Adressräume von den kleineren Präfixen unterscheiden, die Subnetzen zugewiesen werden.
- Statisches oder dynamisches sowie zonales oder zonenredundantes Verhalten öffentlicher IP-Adressen passend zur genannten Abhängigkeit und Anforderung an die Ausfallsicherheit auswählen.
:::

## Zusammenfassung

- Erfassen Sie alle verbundenen und geplanten Netzwerke, bevor Sie VNet-Präfixe zuweisen.
- Sorgen Sie dafür, dass sich VNet-Adressräume und ihre Subnetze nicht überschneiden.
- Azure reserviert fünf IPv4-Adressen in jedem Subnetz.
- Dimensionieren Sie Subnetze anhand der erwarteten Dienstskalierung und dokumentierter Mindestgrößen.
- Verwenden Sie öffentliche IP-Ressourcen nur für eine klar definierte Anforderung an eingehenden oder ausgehenden Datenverkehr.
- Stimmen Sie SKU, Zuweisungsmethode und Zonenauswahl der öffentlichen IP auf den Dienst und seine Verbraucher ab.
