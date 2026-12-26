---
id: az700-l-core-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: de
title: Azure DNS Private Resolver für die hybride Namensauflösung entwerfen
summary: Mit eingehenden und ausgehenden Endpunkten, Weiterleitungsregelsätzen und VNet-Verknüpfungen Azure- und lokale Namespaces über ein hybrides
  Netzwerk auflösen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
  title: Azure DNS Private Resolver overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure DNS Private Resolver is a fully managed, highly available service
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
  title: Create an Azure DNS Private Resolver (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - walks you through the steps to create an Azure DNS Private Resolver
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
Ein Hersteller verbindet seinen Azure-Hub über ExpressRoute mit zwei Rechenzentren. Das Azure-Anwendungsteam verwendet private DNS-Zonen, während die Rechenzentren Zonen für Fertigung und Verzeichnisdienste hosten. Administratoren verwalten DNS-Weiterleitungs-VMs in jeder Region. Nach einem Serverpatch kam es zu zeitweisen Auflösungsfehlern. Das Netzwerkteam möchte eine verwaltete DNS-Weiterleitung mit klaren Pfaden in beide Richtungen.
:::

## Was Sie wissen müssen

### Die beiden Richtungen des hybriden DNS

Bei der hybriden Namensauflösung gibt es zwei unterschiedliche Abfragerichtungen. Azure-Clients müssen möglicherweise Namen auflösen, die lokal gehostet werden. Lokale Clients müssen möglicherweise Namen auflösen, die in Azure Private DNS-Zonen gehostet werden. Ein einzelner Endpunkt löst nicht automatisch beide Richtungen ab. Azure DNS Private Resolver stellt verwaltete Endpunkte und Regelsätze bereit, damit DNS-Abfragen die Grenze zwischen Azure und lokalen Netzwerken überqueren können, ohne DNS-Weiterleitungs-VMs bereitzustellen.

Ein eingehender Endpunkt stellt DNS-Clients außerhalb seines virtuellen Netzwerks eine erreichbare Adresse bereit, an die sie Abfragen zur Azure-DNS-Auflösung senden können. Lokale Resolver können Abfragen für ausgewählte private Azure-Namespaces an diesen Endpunkt weiterleiten. Der Endpunkt befindet sich in einem Subnetz, das an den Resolverdienst delegiert ist, und erhält eine IP-Adresse aus diesem Subnetz. Clients benötigen weiterhin Netzwerkkonnektivität und Firewallregeln, die DNS-Datenverkehr zum Endpunkt zulassen.

Ein ausgehender Endpunkt dient als Quelle für Abfragen, die Azure gemäß Weiterleitungsregeln an externe DNS-Server sendet. Ein DNS-Weiterleitungsregelsatz enthält domänenspezifische Regeln und IP-Adressen der DNS-Zielserver. Der Regelsatz wird mit VNets verknüpft, damit deren Workloads das Weiterleitungsverhalten nutzen können. Dieser Pfad ist für Azure-Clients vorgesehen, die Unternehmenszonen auflösen müssen, die von lokalen DNS-Servern gehostet werden.

### Platzierung von Resolver-VNet und Endpunkten

Der Resolver ist einem VNet zugeordnet, und seine Endpunkte werden in delegierten Subnetzen bereitgestellt. Planen Sie dedizierte Subnetze für eingehende und ausgehende Endpunkte gemäß den aktuellen Bereitstellungsanforderungen. Verwenden Sie kein Subnetz wieder, in dem nicht zugehörige Workloads gehostet werden. Prüfen Sie vor der Bereitstellung in der aktuellen Dokumentation zu Azure DNS Private Resolver die erforderliche Delegierung, verfügbare Adressen und Subnetzeinschränkungen.

Das Resolver-VNet muss über einen Netzwerkpfad zu den DNS-Zielservern und zu den Clientnetzwerken verfügen, die seine Endpunkte verwenden. Dafür kommen VNet-Peering, VPN, ExpressRoute oder ein unterstütztes Hubdesign infrage. Ein Regelsatz kann DNS-Ziele festlegen, erstellt aber weder Routen noch Firewallberechtigungen. Überprüfen Sie die Erreichbarkeit der Adressen sowie die UDP- und TCP-DNS-Verarbeitung entlang des tatsächlichen Pfads.

Die Adresse des eingehenden Resolver-Endpunkts sollte für Clients als verwaltetes DNS-Ziel behandelt werden. Vermeiden Sie es, sie in zahlreichen einzelnen VM-Konfigurationen fest zu codieren, wenn ein zentraler lokaler Resolver die relevanten Zonen weiterleiten kann. Eine zentrale Weiterleitung vereinfacht die Clientkonfiguration und erleichtert die Prüfung des Abfragepfads.

### Regeln und Verknüpfungen von Regelsätzen

Eine Weiterleitungsregel ordnet ein Domänensuffix einer oder mehreren IP-Adressen von DNS-Servern zu. Beispielsweise kann eine Regel für `corp.example` Abfragen für Namen unter diesem Suffix an die lokalen DNS-Server der Organisation senden. Die Regel gehört zu einem Weiterleitungsregelsatz, der einem ausgehenden Endpunkt zugeordnet ist. Anschließend wird der Regelsatz mit einem oder mehreren VNets verknüpft, für die das Weiterleitungsverhalten gelten soll.

Regeln basieren auf Suffixen. Die spezifischste passende Regel sollte den vorgesehenen Namespace-Pfad abbilden. Vermeiden Sie überlappende Regeln, die dieselben Namen an unterschiedliche Ziele senden, es sei denn, das Vorrangverhalten ist eindeutig verstanden und getestet. Halten Sie Domäne, Zielresolver, zuständiges Team und verknüpfte VNets fest. Werden Zielserver während einer Rechenzentrumsmigration geändert, macht diese Dokumentation die Auswirkungen einer Änderung am Regelsatz sichtbar.

Die Verknüpfung eines Regelsatzes hat einen Geltungsbereich. Ein VNet, das nicht mit dem Regelsatz verknüpft ist, verwendet ihn nicht allein deshalb, weil es mit einem verknüpften VNet per Peering verbunden ist. Verknüpfen Sie den Regelsatz unter Berücksichtigung der Diensteinschränkungen mit jedem VNet, dessen Azure-DNS-Clients das konfigurierte Weiterleitungsverhalten benötigen. Überprüfen Sie dies von einer VM in jedem verknüpften VNet aus.

### Eingehende Auflösung mit privaten Zonen verbinden

Damit lokale Clients private Azure-Einträge auflösen können, leiten ihre DNS-Server das relevante Suffix an die IP-Adresse des eingehenden Resolver-Endpunkts weiter. Der Resolver kann Namen dann über Azure DNS auflösen, einschließlich Einträgen in Private DNS-Zonen, die gemäß dem Zonenv Verknüpfungsdesign für sein VNet sichtbar sind. Die Private DNS-Zone benötigt weiterhin korrekte Einträge und passende VNet-Verknüpfungen. Der eingehende Endpunkt erstellt keine private Zone und ergänzt keine fehlenden Einträge.

Damit Azure-Clients lokale Einträge auflösen können, ordnen Sie dem VNet den Weiterleitungsregelsatz zu und konfigurieren Sie eine Regel für das Unternehmenssuffix, die erreichbare lokale DNS-Server als Ziele verwendet. Diese Abfragepfade ergänzen einander. Ein gängiges Muster verwendet einen eingehenden Endpunkt im Hub für Abfragen von lokal nach Azure sowie einen ausgehenden Endpunkt mit Regelsatz für Abfragen von Azure nach lokal.

### Resilienz und Betrieb

DNS ist häufig eine Abhängigkeit für den Anwendungsstart, die Diensterkennung und die Identität. Stellen Sie den Resolver mit der erforderlichen Endpunktkapazität und einer resilienten Konnektivität bereit. Wenn mehrere Rechenzentren vorhanden sind, legen Sie DNS-Server als Ziele fest, die über die geplante Netzwerktopologie erreichbar sind. Vermeiden Sie eine einzelne Abhängigkeit von einer Resolveradresse, die nur über eine ausgefallene Verbindung oder einen einzelnen Firewallpfad erreichbar ist.

Betriebliche Prüfungen sollten unterschiedliche Fehlertypen auseinanderhalten. Kann der Client die IP-Adresse des Endpunkts nicht erreichen, prüfen Sie Routing und Firewallrichtlinien. Erreicht er den Endpunkt, erhält aber eine nicht aufgelöste Antwort, prüfen Sie die Zonenverknüpfung, den Eintrag, das Regel-Suffix und das DNS-Ziel. Fällt nur ein Spoke aus, vergleichen Sie dessen Regelsatzzuordnung und Routenpfad mit einem funktionierenden Spoke. Verwenden Sie `nslookup` oder `dig` auf repräsentativen Clients und prüfen Sie die in der Ausgabe angezeigte Serveradresse.

Azure DNS Private Resolver ist ein verwalteter Dienst, doch seine Abhängigkeiten liegen weiterhin in der Verantwortung des Netzwerkteams: Endpunkt-Subnetze, VNet-Verknüpfungen, Routenverteilung, Peerings, Konnektivität zu DNS-Zielen und der Zustand der Zielserver. Die Überwachung sollte sowohl Abfrageergebnisse als auch den Status des zugrunde liegenden Netzwerkpfads umfassen.

### Weiterleitungsansätze vergleichen

| Muster | Abfragerichtung | Konfigurationspunkt | Typische Verwendung |
| --- | --- | --- | --- |
| Eingehender Endpunkt | Lokal zu Azure DNS | Lokaler bedingter Weiterleiter verwendet die eingehende IP-Adresse als Ziel | Azure Private DNS-Zonen von Clients in Zweigstellen oder Rechenzentren auflösen |
| Ausgehender Endpunkt und Regelsatz | Azure zu lokalem DNS | Domänenregel des Regelsatzes verwendet Unternehmens-DNS-Server als Ziele; VNet-Verknüpfungen verbinden den Regelsatz | Verzeichnis- oder Rechenzentrumsnamen aus Azure-Workloads auflösen |
| DNS-Weiterleitungs-VM | Abhängig von der VM-Konfiguration | Betriebssystem und DNS-Software | Vorhandenes benutzerdefiniertes Resolverdesign oder Funktionen, die der verwaltete Dienst nicht erfüllt |

## So funktioniert es in der Praxis

Der Hersteller stellt einen DNS Private Resolver im Hub-VNet bereit. Nach Prüfung der aktuellen Mindestanforderungen reserviert er ein delegiertes eingehendes Subnetz und ein separates delegiertes ausgehendes Subnetz. Über ExpressRoute verfügt der Hub bereits über Routen zu zwei DNS-Servern in den Rechenzentren. Die Netzwerksicherheitsrichtlinie lässt DNS-Datenverkehr vom ausgehenden Endpunkt zu diesen Zielservern und von den Rechenzentren zum eingehenden Endpunkt zu.

Das Team erstellt einen ausgehenden Endpunkt und anschließend einen Weiterleitungsregelsatz, der diesem zugeordnet ist. Es fügt eine Regel für `corp.example` hinzu, die beide Adressen der DNS-Server in den Rechenzentren als Ziele verwendet. Der Regelsatz wird mit dem VNet des Anwendungs-Spokes verknüpft. Diese VNet-Verknüpfung ist entscheidend: Peering allein würde die DNS-Weiterleitungsregeln nicht auf die Azure-DNS-Clients des Spokes anwenden.

Ein repräsentativer Azure-CLI-Ablauf verwendet ressourcenspezifische Befehle. Die genaue Parameterliste kann sich mit der Weiterentwicklung der CLI ändern. Daher prüfen Betreiber zuerst `az dns-resolver --help` für die installierte Version und verwenden die dokumentierten Erstellungsbefehle. Eine vereinfachte Form zum Erstellen eines Regelsatzes ist:

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

Anschließend erstellt das Team eine Weiterleitungsregel für das Unternehmenssuffix, verknüpft den Regelsatz mit dem VNet des Spokes und prüft die Bereitstellungszustände jeder Ressource. Da dieser Dienst mehrere verknüpfte Ressourcen umfasst, beweist eine erfolgreiche Resolverbereitstellung allein nicht, dass der gesamte Abfragepfad funktioniert.

Für den Rückweg konfiguriert der lokale DNS-Administrator einen bedingten Weiterleiter für das Suffix der privaten Azure-Zone, der auf die IP-Adresse des eingehenden Endpunkts verweist. Die Azure Private DNS-Zone wird gemäß dem Resolverdesign mit dem Resolver-VNet verknüpft. Der Administrator testet einen privaten Eintrag von einem lokalen Client aus. Der Azure-Anwendungsentwickler testet separat einen Unternehmenseintrag von einer VM im verknüpften Spoke aus. Beide Tests überprüfen die zurückgegebene Adresse und den antwortenden Server.

Während eines kontrollierten Änderungsfensters vergleicht das Team die Ergebnisse einer bekanntermaßen funktionierenden Abfrage mit denen eines bewusst nicht vorhandenen Namens. Die erwartete negative Antwort hilft dabei, einen Weiterleitungsfehler von einem fehlenden Eintrag zu unterscheiden. Das Team dokumentiert Latenz, Zielserver und VNet. Wenn der sekundäre DNS-Server im Rechenzentrum für einen geplanten Test nicht verfügbar ist, bestätigt das Team, dass der Resolver das andere erreichbare Ziel verwenden kann und die Namensabfragen der Anwendung weiterhin funktionieren.

:::predict Regionale DNS-Weiterleitungs-VMs verursachen zeitweise Auflösungsfehler. Azure-Workloads und zwei Rechenzentren benötigen private Namen in beide Richtungen. Welches verwaltete Konzept sollte das Netzteam prüfen?

Prüfen Sie Azure DNS Private Resolver im Hub mit getrennt delegierten eingehenden und ausgehenden Subnetzen, einem ausgehenden Endpunkt und einem Weiterleitungsregelsatz für `corp.example`, der auf beide DNS-Server der Rechenzentren verweist. Verknüpfen Sie den Regelsatz mit dem Anwendungs-Spoke und bestätigen Sie, dass Routen und DNS-Sicherheitsregeln die vorgesehenen Datenflüsse zulassen. Peering allein wendet den Weiterleitungsregelsatz nicht auf den Spoke an.
:::

:::warning Häufige Fehlerquellen
- Einen eingehenden Endpunkt für die Weiterleitung von Azure zu lokalen DNS-Servern verwenden. Azure-Clients benötigen einen ausgehenden Endpunkt und einen Weiterleitungsregelsatz.
- Eine ausgehende Regel erstellen, ohne den Regelsatz mit dem Client-VNet zu verknüpfen. Eine Peeringverbindung ist keine Regelsatzzuordnung.
- Ein Unternehmenssuffix an einen eingehenden Azure-Endpunkt weiterleiten, obwohl die autoritativen Einträge nur lokal vorhanden sind. Wählen Sie Zielserver, die die Zone hosten.
- Annehmen, dass der eingehende Endpunkt alle Private DNS-Einträge erstellt oder verfügbar macht. Zonenverknüpfungen und Einträge müssen weiterhin korrekt sein.
- Routen oder Firewallregeln zu DNS-Zielservern vergessen. Die Resolverkonfiguration stellt keine Netzwerkkonnektivität bereit.
- Nur vom Hub aus testen. Überprüfen Sie die Auflösung in jedem VNet und für jede Clientgruppe, die den Regelsatz verwendet.
:::

:::exam-lens Prüfungsschwerpunkte
- Eingehende oder ausgehende Endpunkte entsprechend der Abfragerichtung auswählen.
- Die Beziehung zwischen Endpunkt, Weiterleitungsregelsatz, Regel, VNet-Zuordnung und DNS-Ziel nachvollziehen.
- Regelsatzzuordnung von VNet-Peering und Verknüpfung privater Zonen unterscheiden.
- Auflösungsfehler von Erreichbarkeitsfehlern anhand von Client, Endpunkt, Route, Regelsatz und Zielserver diagnostizieren.
- Beide Abfragepfade entwerfen, von Azure zu lokalen Netzwerken und von lokalen Netzwerken zu Azure, wenn bidirektionale Auflösung erforderlich ist.
:::

## Zusammenfassung

- Für hybrides DNS muss jede Abfragerichtung separat geplant werden.
- Eingehende Endpunkte nehmen Abfragen externer Clients zur Azure-DNS-Auflösung entgegen.
- Ausgehende Endpunkte und Weiterleitungsregeln senden ausgewählte Azure-Abfragen an externe DNS-Server.
- Ein Weiterleitungsregelsatz muss mit jedem VNet verknüpft sein, das sein Verhalten benötigt.
- Für private Azure-Namen sind Verknüpfungen privater DNS-Zonen und Einträge weiterhin erforderlich.
- Resolverendpunkte sind auf erreichbare Netzwerke, DNS-Zielserver und zugelassenen DNS-Datenverkehr angewiesen.
