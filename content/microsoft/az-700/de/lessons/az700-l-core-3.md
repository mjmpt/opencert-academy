---
id: az700-l-core-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: de
title: VNet-Verbindungen herstellen und den Datenverkehr mit Peerings und Routen steuern
summary: Mit VNet-Peering, Gatewaytransit, Service Chaining und benutzerdefinierten Routen gezielte Datenverkehrspfade aufbauen und Fehler beheben.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-peering-overview
  title: Virtual network peering (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - keeping all traffic on Microsoft's private backbone infrastructure
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-udr-overview
  title: User-defined routes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - You can override some of the Azure system routes with custom routes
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
Ein regionaler Gesundheitsdienstleister verlagert seine Abrechnungsanwendung nach Azure. Das VNet der Anwendung muss ein VNet mit freigegebenen Diensten erreichen und den für die Überprüfung bestimmten Datenverkehr über eine Firewall-Appliance im Hub leiten. Ein direktes Peering-Design scheint im Diagramm zu funktionieren, aber der Datenverkehr von einem Spoke erreicht keinen zweiten Spoke über den Hub. Vor dem Änderungsfenster muss das Weiterleitungsmodell eindeutig festgelegt werden.
:::

## Was Sie wissen müssen

### Peering ermöglicht direkte private Konnektivität

Azure-VNet-Peering verbindet zwei VNets über das Microsoft-Backbone. Die VNets bleiben separate Ressourcen, aber ihre Adressbereiche sind entsprechend den effektiven Routen und Sicherheitsregeln über die Peeringverbindung erreichbar. Peering eignet sich, wenn Workloads eine private Verbindung mit niedriger Latenz benötigen, ohne dass sich zwischen den VNets ein VPN-Gateway befindet. Adressbereiche, Subnetzgrenzen und Netzwerksicherheitsgruppen werden dadurch nicht zusammengeführt.

Peering ist nicht transitiv. Wenn VNet A mit dem Hub-VNet B und B mit VNet C gepeert ist, erhält A nicht automatisch eine Route zu C über B. Dieses Verhalten verhindert, dass ein Diagramm mit zwei Peeringverbindungen fälschlich als allgemeiner Router verstanden wird. Wenn Spokes miteinander kommunizieren müssen, richten Sie ein explizites Weiterleitungsdesign ein, beispielsweise mit einer Netzwerkvirtual Appliance (NVA) im Hub und benutzerdefinierten Routen, oder verwenden Sie eine verwaltete Konnektivitätsarchitektur, die die erforderliche Routenverteilung unterstützt.

Prüfen Sie vor dem Erstellen eines Peerings, ob beide VNets Präfixe aus den zugewiesenen Bereichen der Organisation verwenden und ob die Verbindungseinstellungen die vorgesehene Verkehrsrichtung unterstützen. Peering wird durch ein Ressourcenpaar dargestellt. Jede Seite hat eigene Einstellungen und einen eigenen Status. Wenn verschiedene Teams zuständig sind, stimmen Sie die Genehmigung ab.

### Gatewaytransit und Service Chaining

Ein Peering kann einem VNet ermöglichen, ein Gateway in seinem Peer zu verwenden. Das VNet, dem das Gateway gehört, aktiviert den Gatewaytransit für sein Peering. Das VNet, das das Gateway verwenden soll, aktiviert die Verwendung des Remotegateways. Dies wird Gatewaytransit genannt. Damit lässt sich die Konnektivität zu lokalen Netzwerken zentralisieren. Der Hub wird dadurch jedoch nicht zu einem allgemeinen Transitrouter für alle gepeerten Spokes.

Beim Service Chaining wird der Datenverkehr aus einem Spoke über einen Dienst in einem anderen VNet geleitet, häufig über eine Firewall oder NVA. Das Peering stellt den privaten Pfad zwischen den VNets bereit. Routingtabellen legen fest, ob ein Subnetz den betreffenden Datenverkehr an die Appliance sendet. Für die Netzwerkschnittstelle der Appliance muss außerdem IP-Weiterleitung aktiviert sein. Auch das Betriebssystem oder die Konfiguration der virtuellen Appliance muss Pakete weiterleiten. Eine Route zur Appliance reicht nicht aus, wenn die Appliance nicht weiterleiten kann oder der Rückweg anders verläuft.

Prüfen Sie beim Gatewaytransit beide Seiten des Peerings und die Routenankündigungen des Gateways. Beim NVA-Service-Chaining prüfen Sie die Routentabelle des Spokes, die Weiterleitungseinstellung der Appliance, die Netzwerksicherheitsgruppen, die Firewallrichtlinie und die Rückroute. Diese Kontrollen lösen unterschiedliche Probleme. Peering stellt die Erreichbarkeit her, eine Route wählt den nächsten Hop und die Appliance wendet ihre eigene Weiterleitungs- und Überprüfungslogik an.

### Topologien mit Azure Virtual Network Manager im großen Maßstab verwalten

Azure Virtual Network Manager zentralisiert die Gruppierung und Konfiguration von VNets über Abonnements und Mandanten hinweg. Netzwerkgruppen legen fest, welche VNets an einer Topologie teilnehmen. Eine Konnektivitätskonfiguration kann eine Mesh- oder Hub-and-Spoke-Konnektivität festlegen und anschließend für den vorgesehenen Geltungsbereich bereitgestellt werden. Das ist hilfreich, wenn eine Organisation eine einheitliche Topologie über viele Abonnements hinweg verwalten muss, statt jedes Peering manuell zu erstellen.

Eine Hub-and-Spoke-Konfiguration stellt die Konnektivität zwischen Spokes und einem Hub her. Abhängig von den ausgewählten Einstellungen können Spokes auch direkte Verbindungen untereinander erhalten, und ein Spoke kann das Hubgateway verwenden. Dies ist eine explizite Einstellung für eine verwaltete Topologie und ändert nicht die allgemeine Regel, dass Peering allein nicht transitiv ist. Prüfen Sie vor der Bereitstellung die Gruppenmitgliedschaft, die Topologieauswahl, den Bereitstellungsbereich und die daraus entstehenden Verbindungen. Virtual Network Manager koordiniert die Konnektivität. UDRs und Appliances bestimmen weiterhin die Überprüfung des Datenverkehrs und die Routenauswahl, sofern erforderlich.

### Benutzerdefinierte Routen steuern die nächsten Hops von Subnetzen

Azure erstellt Systemrouten für verbundene Netzwerke und Plattformverhalten. Eine Routentabelle mit benutzerdefinierten Routen (UDRs) kann für ein Subnetz anwendbare Systemrouten überschreiben. Eine Route besteht aus einem Adresspräfix und einem Next-Hop-Typ sowie gegebenenfalls einer Next-Hop-Adresse. Verknüpfen Sie die Routentabelle mit dem Subnetz, dessen ausgehender Datenverkehr diesen Pfad nehmen soll. Routentabellen werden nicht als einzelne Routingrichtlinie dem gesamten VNet zugeordnet.

Zu den üblichen Next-Hop-Typen gehören Virtual network, Virtual network gateway, Internet und Virtual appliance. Bei einer Route zu einer virtuellen Appliance wird die private IP-Adresse der Appliance angegeben. Der gewählte nächste Hop muss zum vorgesehenen Pfad passen und erreichbar sein. Eine Standardroute von 0.0.0.0/0 zu einer Hubfirewall leitet beispielsweise nicht anderweitig zugeordneten IPv4-Datenverkehr an diese Firewall. Ein spezifischeres Präfix kann dagegen einen direkten Pfad für einen bestimmten Bereich erhalten. Beim Longest-Prefix-Matching wird die spezifischste anwendbare Route gewählt. Bei Präfixen gleicher Länge gelten die Regeln zur Routenauswahl von Azure; prüfen Sie diese in den effektiven Routen.

Forced Tunneling ist ein Routingdesign, bei dem der an das Internet bestimmte Datenverkehr über ein lokales Netzwerk oder einen Überprüfungspunkt statt direkt ins Internet geleitet wird. Eine UDR kann 0.0.0.0/0 an ein virtuelles Netzwerkgateway oder eine NVA leiten. Prüfen Sie jedoch die Plattformdienstanforderungen für das Subnetz. Einige verwaltete Dienste benötigen bestimmte Routen oder Serviceendpunkte, und Einstellungen zur Routenverteilung können sich auf die effektiven Routen auswirken. Gehen Sie nicht davon aus, dass eine Standardroute jedes plattformspezifische Verhalten überschreibt.

Bei einer Routentabelle kann die Routenverteilung für über das Gateway gelernte Routen aktiviert oder deaktiviert sein. Ist die Verteilung deaktiviert, werden möglicherweise keine Gatewayrouten in den effektiven Routen des Subnetzes angezeigt. Das ist in bewusst isolierten Designs nützlich, kann aber auch die erwartete Konnektivität unterbrechen. Prüfen Sie nach dem Verknüpfen einer Tabelle die effektiven Routen einer Netzwerkschnittstelle. Die konfigurierte Routenliste ist nur eine Eingabe. Die Ansicht der effektiven Routen zeigt das kombinierte Ergebnis für diese Schnittstelle.

### Fehler beheben, indem Sie dem Paketpfad folgen

Beginnen Sie mit den Quell- und Ziel-IP-Adressen und dem Subnetz jeder Schnittstelle. Bestimmen Sie die erwartete Route an der Quelle und prüfen Sie anschließend die effektive Route und den nächsten Hop. Prüfen Sie, ob das Peering verbunden ist und ob sich die Adressbereiche überschneiden. Zeigt die Route auf eine Firewall, bestätigen Sie, dass die Firewall eine Route zum Ziel hat und ihre Sicherheitsrichtlinie den Datenverkehr zulässt. Testen Sie abschließend den Rückweg. Eine erfolgreiche ausgehende Route beweist nicht, dass das Ziel über einen passenden Pfad antworten kann.

Tools von Network Watcher helfen dabei, verschiedene Ebenen einzugrenzen. IP flow verify prüft anhand einer angegebenen Schnittstelle und eines Datenflusses, ob Netzwerksicherheitsgruppenregeln ein Paket zulassen oder ablehnen. Next hop meldet den nächsten Hop, den Azure anhand einer VM-Netzwerkschnittstelle für eine Zieladresse auswählt. Connection troubleshoot testet die Konnektivität zwischen einer Azure-VM und einem Ziel und kann das Pfadproblem melden. Verwenden Sie das Tool, dessen Fragestellung zum Fehler passt. Ein Ergebnis, das die NSG-Regeln zulässt, beweist nicht, dass DNS die Adresse auflöst, eine Firewall den Datenverkehr zulässt oder am Ziel der Port Verbindungen annimmt.

## So funktioniert es in der Praxis

Ein Spoke-Subnetz unter 10.42.1.0/24 muss Datenverkehr zur Claims-Datenbank unter 10.80.4.10 über eine Hub-NVA unter 10.40.1.4 senden. Hub und Spoke sind gepeert, und die Routentabelle des Spokes ist mit dem AnwendungsSubnetz verknüpft. Eine Route für das Datenbankpräfix leitet Pakete an die NVA. In Azure CLI lassen sich die Routentabelle und die Route wie folgt erstellen:

```bash
az network route-table create \
  --resource-group rg-network-prod \
  --name rt-claims-spoke \
  --location eastus

az network route-table route create \
  --resource-group rg-network-prod \
  --route-table-name rt-claims-spoke \
  --name claims-db-via-hub-nva \
  --address-prefix 10.80.4.0/24 \
  --next-hop-type VirtualAppliance \
  --next-hop-ip-address 10.40.1.4

az network vnet subnet update \
  --resource-group rg-claims-prod \
  --vnet-name vnet-claims-east \
  --name snet-app \
  --route-table rt-claims-spoke
```

Die Befehle erstellen und verknüpfen Ressourcen der Steuerungsebene. Sie konfigurieren weder die Paketweiterleitung auf der NVA noch geben sie Datenverkehr in der Firewall frei oder erstellen das Peering. Diese Aufgaben müssen separat in der Änderung eingeplant werden. Prüfen Sie vor der Bereitstellung, ob 10.40.1.4 die vorgesehene Schnittstelle der Appliance ist, das Routenpräfix nicht breiter als nötig ist und die NVA eine Route zu 10.80.4.0/24 hat.

Prüfen Sie nach der Verknüpfung die effektiven Routen der VM-Schnittstelle im Portal im Bereich für Support und Problembehandlung der Netzwerkschnittstelle. Alternativ können Sie die Routentabelle über Azure CLI abfragen. Mit Next hop in Network Watcher lässt sich der ausgewählte nächste Hop für ein Ziel bestätigen. Führen Sie IP flow verify separat aus, wenn eine NSG das Paket blockieren könnte. Halten Sie Quell-IP, Ziel-IP, Protokoll und Zielport im Ticket fest, damit der Test wiederholbar ist.

Bei der Überprüfung wird anschließend ein repräsentativer Datenfluss in beiden Richtungen getestet. Ein TCP-Verbindungsversuch von der VM zur Datenbankadresse sollte über die NVA laufen. Die Protokolle der NVA sollten die passende Quelle und das passende Ziel anzeigen. Das DatenbankSubnetz muss eine Rückroute zum Spoke haben, entweder über das erwartete Peeringverhalten oder, abhängig von der Topologie, über eine entsprechende Route zur Appliance. Umgeht das Antwortpaket eine zustandsbehaftete Firewall, kann die ursprüngliche Verbindung fehlschlagen, obwohl das weitergeleitete Paket akzeptiert wurde.

| Designentscheidung | Einsatzbereich | Vor der Genehmigung prüfen |
| --- | --- | --- |
| Direktes VNet-Peering | Zwei VNets benötigen private Konnektivität ohne Transit-Hop | Nicht überlappende Präfixe, Status beider Peerings, NSGs und effektive Routen |
| Gatewaytransit | Ein Spoke soll das VPN- oder ExpressRoute-Gateway eines Peers verwenden | Transit auf der Gatewayseite aktiviert, Verwendung des Remotegateways auf der Spokeseite aktiviert |
| NVA-Service-Chaining | Der Datenverkehr muss über eine Überprüfung oder eine benutzerdefinierte Appliance laufen | UDR-Zuordnung, IP-Weiterleitung, Appliance-Richtlinie und symmetrischer Rückweg |
| UDR zu einem Gateway | Ein Subnetz benötigt eine gezielte Route zu einem lokalen Gateway | Gateway-Routenverteilung, Absicht des Forced Tunneling und dienstspezifische Einschränkungen |

:::predict Für den Claims-Spoke `10.42.1.0/24` gibt es eine Route zu `10.80.4.0/24` über die Hub-NVA `10.40.1.4`, aber die Verbindung schlägt fehl, nachdem der Hinweg die Appliance erreicht hat. Was sollte die für die Änderung verantwortliche Person vor einer Routenanpassung prüfen?

Bestätigen Sie, dass die Routentabelle dem Quellsubnetz zugeordnet ist, die NVA-Schnittstelle und Richtlinie den vorgesehenen Datenfluss zulassen und die Rückroute auf der Datenbankseite durch den kompatiblen Hub-Inspektionspfad verläuft. Vergleichen Sie die effektiven Routen und Appliance-Nachweise in beide Richtungen. Ein Routeneintrag oder Peering-Status allein belegt keine durchgängige Verbindung.
:::

:::warning Häufige Fehler
- Annehmen, dass Hub-Peering die Spokes automatisch verbindet. Peering ist nicht transitiv. Richten Sie deshalb eine explizite Routingarchitektur ein.
- Peering wie eine Firewall behandeln. Netzwerksicherheitsgruppen und Appliance-Regeln steuern den Datenverkehr weiterhin.
- Eine UDR hinzufügen, aber vergessen, die Routentabelle mit dem Quellsubnetz zu verknüpfen. Dann wirkt sich die Route nicht auf dieses Subnetz aus.
- Datenverkehr an eine NVA senden, ohne die Weiterleitung zu aktivieren oder den Datenfluss in ihrer Richtlinie zuzulassen. Prüfen Sie die Appliance und die Azure-Schnittstelleneinstellungen.
- Nur die Route in Hinrichtung prüfen. Bei zustandsbehafteter Überprüfung wird häufig ein passender Rückweg benötigt.
- Ein NSG-Ergebnis, das den Datenverkehr zulässt, als Ende-zu-Ende-Nachweis behandeln. Prüfen Sie DNS, Routing, Firewallrichtlinie, Listenerstatus und Rückroute separat.
:::

:::exam-lens Prüfungsschwerpunkte
- Erkennen, dass VNet-Peering nicht transitiv ist und nicht überlappende Adressbereiche erfordert.
- Gatewaytransiteinstellungen auswählen, wenn ein Spoke das Gateway eines Peers verwenden soll.
- UDRs verwenden, um den nächsten Hop für den Datenverkehr eines Subnetzes auszuwählen, und erkennen, wo die Routentabelle verknüpft werden muss.
- Direktes Peering von Service Chaining über eine NVA unterscheiden.
- Network-Watcher-Diagnosen danach auswählen, ob es um NSG-Filterung, den ausgewählten nächsten Hop oder Ende-zu-Ende-Konnektivität geht.
:::

## Zusammenfassung

- Peering stellt direkte private Konnektivität her, bietet aber keinen automatischen Transit über einen Hub.
- Gatewaytransit gibt die Gatewaykonnektivität über explizite Peeringeinstellungen frei.
- UDRs ändern den nächsten Hop für den Datenverkehr eines Subnetzes, wenn die Routentabelle damit verknüpft ist.
- NVA-Routing erfordert Weiterleitung, eine Richtlinie und einen gültigen Rückweg.
- Die Tools von Network Watcher beantworten unterschiedliche Diagnosefragen. Verwenden Sie das Ergebnis, das zur vermuteten Ebene passt.
