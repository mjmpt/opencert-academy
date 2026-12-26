---
id: az700-l-core-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: de
title: Subnetze mit Delegierung und öffentliche IP-Ressourcen planen
summary: Subnetzgrenzen an die Anforderungen von Azure-Diensten anpassen, gemeinsam genutzte und dedizierte Dienstsubnetze unterscheiden und öffentliche
  IP-Präfixe sowie benutzerdefinierte Adresspräfixe planen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/subnet-delegation-overview
  title: Subnet delegation overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - enables you to designate a specific subnet
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-address-prefix
  title: Public IP address prefixes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - is a reserved range of public IP addresses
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
Ein Gesundheitsdienstleister vereinheitlicht die Subnetzplanung für eine neue Azure-Region. Das Plattformteam möchte einen delegierten Anwendungsdienst, Private Endpoints, Azure Firewall und ein Application Gateway in einem großen Subnetz platzieren, um die Adressverwaltung zu vereinfachen. Der Sicherheitsarchitekt lehnt den Vorschlag ab, da sich Dienstverantwortlichkeiten und Richtlinienanforderungen unterscheiden. Er bittet um einen überarbeiteten Plan, der außerdem stabile ausgehende Zulassungslisten unterstützt.
:::

## Was Sie wissen müssen

### Umfang des Studienleitfadens zur IP-Adressierung

Der AZ-700-Studienleitfaden vom 27. Juli 2026 umfasst Netzwerksegmentierung und Adressräume, die Erstellung von VNets, die Subnetzplanung für Gateways, Private Endpoints, Service Endpoints, Firewalls, Application Gateway, in VNets integrierte Plattformdienste und Azure Bastion. Außerdem nennt er die Subnetzdelegierung, gemeinsam genutzte oder dedizierte Subnetze, öffentliche IP-Präfixe, benutzerdefinierte IP-Adresspräfixe, die Erstellung öffentlicher IP-Adressen und deren Zuordnung zu Ressourcen. Diese Entscheidungen hängen zusammen, unterliegen jedoch jeweils eigenen Einschränkungen. Ein Subnetz ist nicht allein deshalb austauschbar, weil sein CIDR-Bereich groß genug ist.

Erstellen Sie einen Adressplan, in dem Zweck, Eigentümer, Präfix, Netzwerksicherheitsgruppe, Routingtabelle, Delegierung und gemeinsame oder dedizierte Nutzung jedes Subnetzes dokumentiert sind. Eine kurze Designaufzeichnung verhindert, dass ein späteres Team Adressen belegt, die ein verwalteter Dienst benötigt. Sie erleichtert außerdem die Überprüfung, wenn sich der Dienstumfang ändert.

### Delegierte Subnetze

Die Subnetzdelegierung erteilt einem benannten Azure-Dienst die Berechtigung, dienstspezifische Ressourcen in einem Subnetz zu erstellen. Sie ist eine ausdrückliche Zuordnung zwischen einem Subnetz und einem Delegierungsnamespace des Dienstes. Durch die Delegierung kann ein Plattformdienst die benötigte Netzwerkkonfiguration anwenden. Außerdem kann sie einschränken, welche anderen Ressourcen dort platziert werden dürfen. Die genau unterstützten Dienstvorgänge und Einschränkungen hängen vom jeweiligen Dienst ab. Prüfen Sie die aktuelle Netzwerkdokumentation des Dienstes, bevor Sie ein Präfix auswählen oder weitere Ressourcen hinzufügen.

Eine Delegierung ist nicht dasselbe wie ein Service Endpoint. Ein Service Endpoint erweitert die Identität eines Subnetzes über das Azure-Backbone auf einen unterstützten Azure-Dienst und ermöglicht Netzwerkregeln, den Zugriff dieses Dienstes auf ausgewählte VNets zu beschränken. Die Delegierung reserviert eine Subnetzbeziehung für einen Dienst, der im VNet bereitgestellt wird. Ein Private Endpoint erstellt in Ihrem VNet eine private NIC für eine bestimmte Dienstinstanz. Diese Mechanismen lösen unterschiedliche Probleme bei der Netzwerkplatzierung und Zugriffskontrolle.

Einige integrierte Dienste benötigen ein dediziertes delegiertes Subnetz. Andere unterstützen gemeinsam genutzte Subnetze oder stellen bestimmte Bedingungen für deren gemeinsame Nutzung. Leiten Sie die Eignung zur gemeinsamen Nutzung niemals daraus ab, dass grundsätzlich mehrere Ressourcen in einem Subnetz platziert werden können. Lesen Sie die dienstspezifischen Anforderungen und prüfen Sie, ob Netzwerkrichtlinien, Routingtabellen, NSGs oder Delegierungseinstellungen mit den vorgesehenen gemeinsam genutzten Ressourcen kompatibel sind.

### Grenzen dedizierter Subnetze

Ein dediziertes Subnetz trennt Ressourcen, deren Dienstregeln oder Änderungsverantwortlichkeiten voneinander abweichen. Azure Firewall verwendet ein speziell benanntes Subnetz, AzureFirewallSubnet, und eine Application Gateway-Bereitstellung benötigt ein Subnetz für ihre Instanzen. Azure Bastion verwendet AzureBastionSubnet. Diese dienstspezifischen Subnetznamen und Mindestgrößen müssen der aktuellen Dienstokumentation entnommen werden. Sie sind nicht bloß Bezeichnungen für einen beliebigen verfügbaren Bereich.

Ein Gateway-Subnetz unterscheidet sich ebenfalls von einem Workload-Subnetz. Ein virtuelles Netzwerkgateway wird im Subnetz mit dem Namen GatewaySubnet bereitgestellt. Platzieren Sie dort keine unabhängigen Workloads. Halten Sie Kapazität für die Skalierung und SKU-Änderungen des Gateways vor und beachten Sie die aktuellen Anforderungen an Netzwerksicherheitsgruppen und Routingtabellen. Private Endpoints haben eigene Netzwerkschnittstellenadressen. Berücksichtigen Sie daher bei der Dimensionierung ihres Subnetzes die Anzahl der Endpoints und das erwartete Wachstum. Die Netzwerkrichtlinien für Private Endpoints lassen sich auf Subnetzebene konfigurieren, wodurch sich die Anwendung von NSGs und Routingtabellen ändert.

Gemeinsam genutzte Subnetze verringern die Anzahl der Präfixe und können geeignet sein, wenn Azure-Dienste die gemeinsame Nutzung ausdrücklich unterstützen und ein einheitliches Sicherheitsmodell gilt. Dedizierte Subnetze vereinfachen Delegierung, Routenkontrolle, Problembehebung und die Trennung von Änderungsbefugnissen. Sie belegen jedoch ebenfalls Adressraum und können zu einer übermäßigen Anzahl sehr kleiner Bereiche führen. Entscheiden Sie anhand dokumentierter Dienstbeschränkungen und tatsächlicher Richtliniengrenzen statt nach einer pauschalen Regel.

### Öffentliche IP-Präfixe

Ein Public IP Prefix ist ein reservierter zusammenhängender Bereich öffentlicher Adressen in einer Azure-Region. Über das Präfix können statische öffentliche IP-Ressourcen des Typs Standard aus einem bekannten Block zugewiesen werden. Die aus dem Präfix erstellten Ressourcen können unterstützten Azure-Ressourcen im selben Abonnement und derselben Region zugewiesen werden. Wird eine einzelne öffentliche IP-Adresse aus dem Präfix gelöscht, kehrt sie zur späteren Wiederverwendung in den reservierten Bereich zurück. Das Präfix bleibt reserviert, bis die Präfixressource gelöscht wird.

Präfixgrößen werden als CIDR-Längen angegeben. In der Microsoft-Dokumentation sind IPv4-Größen von /28 (16 Adressen), /29 (8), /30 (4) und /31 (2) sowie die entsprechenden IPv6-Größen aufgeführt. Wählen Sie den kleinsten Bereich, der die bekannte Anzahl an Endpoints sowie das kurzfristig geplante Wachstum abdeckt. Die gesamte Präfixgröße wird auf das Kontingent für öffentliche IP-Adressen der Region angerechnet, auch bevor einzelne Adressen erstellt werden. Die Präfixgröße lässt sich nach der Erstellung nicht ändern. Eine Änderung der benötigten Anzahl kann daher ein weiteres Präfix und einen Übergangsplan erfordern.

Ein Präfix ist hilfreich, wenn mehrere öffentliche Endpoints aus einem bekannten Bereich stammen müssen, etwa mehrere Adressen virtueller Computer, die ein Partner auf seine Zulassungsliste setzen muss. Es weist nicht automatisch jedem Dienst öffentliche IP-Adressen zu. Erstellen Sie einzelne öffentliche IP-Ressourcen aus dem Präfix und ordnen Sie sie kompatiblen Ressourcen zu. Prüfen Sie vor der Implementierung SKU, Region, Verhalten der Verfügbarkeitszonen, Ressourcentyp und Kontingent.

### Benutzerdefinierte IP-Adresspräfixe

Ein Custom IP Prefix, allgemein als Bring Your Own IP (BYOIP) bezeichnet, ermöglicht es einer Organisation, einen eigenen öffentlichen IPv4- oder IPv6-Adressbereich in Azure einzubringen. Dies unterscheidet sich von einem Azure-eigenen Public IP Prefix. BYOIP erfordert Validierungs- und Bereitstellungsschritte. Microsoft muss die Kontrolle über den Adressbereich bestätigen, bevor er von Azure aus angekündigt werden kann. Die Bereitstellung erfolgt nicht sofort. Sie gehört daher in einen Migrationsplan mit einem Umschaltfenster und einem Rücksetzverfahren.

Ein benutzerdefiniertes Präfix kann die Adressreputation, bestehende Zulassungslisten von Kunden oder einen anbieterunabhängigen Bereich erhalten, wenn Workloads nach Azure verschoben werden. Seine Verwendung bedeutet nicht, dass jeder Azure-Dienst eine Adresse aus diesem Bereich akzeptiert. Bestätigen Sie das Bereitstellungsmodell und die unterstützten Ressourcentypen. Planen Sie den Ursprungs- und Ankündigungsstatus und verschieben Sie keine Adresse, bevor die externe Routing- und DNS-Planung bereit ist.

### Subnetz- und öffentliche Adressoptionen vergleichen

| Choice | Main purpose | Design check |
| --- | --- | --- |
| Delegated subnet | Host a supported Azure platform service under its delegation | Service namespace, prefix minimum, sharing and policy limits |
| Dedicated service subnet | Isolate a gateway, firewall, Bastion, or application gateway | Required subnet name, size, route and NSG constraints |
| Shared subnet | Place compatible services under one policy boundary | Explicit support for sharing and clear ownership |
| Azure Public IP Prefix | Reserve a contiguous Azure-owned public range | Quota charged for the entire range and immutable prefix size |
| Custom IP Prefix | Advertise an organization's own public range from Azure | Ownership validation, provisioning state, and service compatibility |

## So funktioniert es in der Praxis

Das Plattformteam erhält ein genehmigtes /20 für das regionale VNet. Es reserviert separate Präfixe für das Gateway, die Firewall, das Application Gateway, Azure Bastion und Private Endpoints. Der Dienstverantwortliche bestätigt die aktuellen Größen und Namen anhand der Microsoft-Dokumentation des jeweiligen Dienstes. Ein verwalteter Anwendungsdienst erhält erst dann ein delegiertes Subnetz, wenn sein Anbieternamespace und die Regeln für die gemeinsame Nutzung bestätigt wurden. Im Subnetzdatensatz ist festgehalten, welches Team seine NSG und Routingtabelle ändern darf.

Das Team für ausgehenden Netzwerkverkehr hat drei virtuelle Computer, die stabile öffentliche Adressen für die Zulassungsliste eines Partners benötigen. Später rechnet es mit zwei weiteren. Nach Prüfung des regionalen Kontingents und der Unterstützung von Präfixadressen durch den ausgewählten Ressourcentyp entscheidet sich das Team für ein /29-Public-IP-Präfix mit acht Adressen. Anschließend erstellt es statische öffentliche IP-Ressourcen aus dem Präfix und ordnet sie den vorgesehenen NICs zu. Der gesamte Bereich mit acht Adressen wird auf das Kontingent angerechnet, auch wenn heute erst drei einzelne öffentliche IP-Adressen vorhanden sind.

Ein Beispiel für die Erstellung eines Präfixes mit Azure CLI:

```bash
az network public-ip prefix create \
  --resource-group rg-network-prod \
  --name pip-prefix-partner-egress \
  --location eastus \
  --length 29 \
  --sku Standard \
  --version IPv4
```

Der Befehl erstellt das Präfix, nicht die einzelnen öffentlichen IP-Ressourcen der virtuellen Computer. Der Operator prüft den zurückgegebenen Bereitstellungsstatus des Befehls und erstellt anschließend die erforderlichen statischen öffentlichen IP-Ressourcen aus dem Präfix. Dafür verwendet er die dokumentierten `public-ip create`-Parameter, die von der installierten Azure-CLI-Version unterstützt werden. Erst nach einer Sicherheitsprüfung ordnet der Operator jede Adresse der vorgesehenen VM-NIC zu. Ein Präfix ist für sich genommen kein Egress-NAT-Design. Für einen Dienst, der verwaltetes ausgehendes SNAT benötigt, ist eine Instanzadresse möglicherweise nicht die beste Wahl.

Für BYOIP setzt das Team den vorhandenen Adressbereich nicht direkt als privaten Adressraum eines VNets ein. Es bestätigt, dass es Eigentümer des öffentlichen Präfixes ist, und befolgt den Onboardingprozess für Custom IP Prefix. Das Team wartet, bis Validierung und Bereitstellung abgeschlossen sind, bevor es den Bereich aus Azure heraus ankündigt. Erst danach stellt es kompatible öffentliche IP-Ressourcen bereit und plant Änderungen an externem DNS und Firewalls. So wird vermieden, dass eine Adresse bei einem Anbieter zurückgezogen wird, bevor sie beim anderen erreichbar ist.

:::predict Für das regionale VNet ist ein `/20` genehmigt. Drei VMs benötigen einen stabilen, vom Partner zugelassenen Ausgang und zwei weitere sind geplant. Was sollte die verantwortliche Person vor der Auswahl des Public IP Prefix prüfen?

Bestätigen Sie, dass ein Public IP Prefix `/29` acht Adressen bereitstellt. Prüfen Sie das regionale Kontingent und ob der gewählte Ressourcentyp abgeleitete Präfixadressen unterstützt. Reservieren Sie anschließend die separaten delegierten Dienstsubnetze für ihre dokumentierten Zwecke. Halten Sie fest, welches Team Änderungen an Subnetzrichtlinien verantwortet, und ordnen Sie nur die genehmigten ausgehenden Ressourcen zu.
:::

:::warning Häufige Fallstricke
- Delegierung, Service Endpoints und Private Endpoints als Synonyme behandeln. Ordnen Sie jede Anforderung dem passenden Netzwerkmechanismus zu.
- Unabhängige Ressourcen in einem Subnetz platzieren, das für einen benannten Azure-Dienst reserviert ist. Bestätigen Sie vor der Bereitstellung, ob der Dienst ein dediziertes Subnetz verlangt.
- Annehmen, dass alle Dienste die gemeinsame Nutzung eines Subnetzes zulassen. Prüfen Sie die genauen Anforderungen des Dienstes und die vorgesehene Richtliniengrenze.
- Ein Public IP Prefix nur für die Adressen von heute dimensionieren. Die Präfixgröße ist festgelegt, und die gesamte Größe wird auf das Kontingent angerechnet.
- Annehmen, dass ein Public IP Prefix einzelne öffentliche IP-Ressourcen erstellt. Erstellen undzuordnen Sie die einzelnen Adressen separat.
- BYOIP als sofortige Adressmigration behandeln. Schließen Sie die Eigentumsprüfung und Azure-Bereitstellung ab, bevor Sie externe Ankündigungen ändern.
:::

:::exam-lens Prüfungsschwerpunkte
- Die Anforderungen eines Diensts an Subnetz, Delegierung und dedizierte oder gemeinsam genutzte Nutzung dem Szenario zuordnen.
- Eine Subnetzdelegierung von einem Service Endpoint und einem Private Endpoint unterscheiden.
- Erkennen, wann ein zusammenhängender, bekannter öffentlicher Adressbereich nützlich ist, und das Kontingent anhand der Präfixgröße berücksichtigen.
- Azure-eigenes Public IP Prefix und Custom IP Prefix anhand der Eigentümerschaft des öffentlichen Bereichs auswählen.
- Erkennen, dass einzelne öffentliche IP-Ressourcen nach der Erstellung des Präfixes unterstützten Ressourcen zugeordnet werden müssen.
:::

## Zusammenfassung

- Das Ziel vom Juli 2026 umfasst die dienstspezifische Subnetzplanung und den Lebenszyklus öffentlicher IP-Ressourcen.
- Die Delegierung ist eine dienstspezifische Subnetzbeziehung mit vom Anbieter festgelegten Einschränkungen.
- Dedizierte Subnetze können Richtlinien vereinfachen und Dienstanforderungen erfüllen. Eine gemeinsame Nutzung ist an Bedingungen geknüpft.
- Ein Azure Public IP Prefix reserviert einen festen Bereich, dessen gesamte Größe auf das Kontingent angerechnet wird.
- Ein Custom IP Prefix bringt nach Validierung und Bereitstellung einen eigenen öffentlichen Adressbereich in Azure ein.
- Präfixerstellung, Erstellung einzelner öffentlicher IP-Adressen und Zuordnung zu Ressourcen sind getrennte Schritte.
