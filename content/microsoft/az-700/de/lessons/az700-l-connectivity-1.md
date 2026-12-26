---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: de
title: Azure-Site-to-Site-VPN-Gateways entwerfen
summary: Ein Site-to-Site-VPN-Modell, eine Gateway-Konfiguration und ein Verfügbarkeitsdesign auswählen und anschließend Routen und Tunnelpfad
  beheben.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
Ein regionaler Ersatzteilhändler verlagert seine Bestands- und Dispositionssysteme nach Azure. Sein Rechenzentrum verfügt über zwei Internetverbindungen und ein Paar Edge-Firewalls. Die Azure-Anwendung muss auch während geplanter Wartungsarbeiten an einem der Edge-Geräte erreichbar bleiben. Bei einer Designprüfung zeigt sich, dass die vorgeschlagene einzelne VPN-Gatewayverbindung einen verborgenen Single Point of Failure schaffen würde. Sie müssen die Gateway-Architektur wählen, eine geeignete SKU auswählen und die Azure-Seite einer Site-to-Site-Verbindung (S2S) einrichten, ohne Gateway-Redundanz mit vollständiger Anwendungsverfügbarkeit gleichzusetzen.
:::

## Was Sie wissen müssen

### Verbindung nachvollziehen, bevor Sie Ressourcen auswählen

Ein S2S-VPN verwendet einen IPsec-Tunnel über das öffentliche Internet zwischen einem Azure-Virtual-Network-Gateway und einem VPN-Gerät am Kundenstandort. Das Azure-Gateway wird in einem dedizierten `GatewaySubnet` bereitgestellt. Das Kundengerät wird in Azure durch ein lokales Netzwerkgateway repräsentiert. Das lokale Netzwerkgateway ist ein Konfigurationsobjekt. Es speichert die öffentliche IP-Adresse des Remote-VPN-Geräts und die privaten Adresspräfixe, die hinter diesem Gerät erreichbar sind. Es ist keine virtuelle Appliance und erstellt den Tunnel nicht selbst.

Das Azure-Virtual-Network-Gateway ist der verwaltete VPN-Endpunkt. Es gehört zu einem virtuellen Netzwerk und ist dem Gateway-Subnetz dieses Netzwerks zugeordnet. Das VPN-Gerät muss über einen von Azure erreichbaren öffentlichen Endpunkt und eine kompatible IPsec/IKE-Konfiguration verfügen. Beide Seiten benötigen übereinstimmende Vorschläge, einen gemeinsamen Schlüssel oder anderes konfiguriertes Authentifizierungsmaterial sowie konsistente Traffic-Selektoren oder ein konsistentes Verhalten beim Routenaustausch. Ein Tunnel kann als verbunden angezeigt werden, während der Anwendungsdatenverkehr weiterhin fehlschlägt, weil die angekündigten Präfixe, effektiven Routen, Sicherheitsregeln oder die Host-Firewall falsch konfiguriert sind.

Betrachten Sie den Pfad als Abfolge: Anwendungs-Subnetz, effektive Route, Azure-VPN-Gateway, verschlüsselter Internetpfad, Kundengateway, Remote-Route und Ziel. Testen Sie jede Grenze. So vermeiden Sie einen häufigen Supportfehler: kryptografische Einstellungen wiederholt zu ändern, obwohl die tatsächliche Ursache ein überlappendes Präfix oder eine fehlende Rückroute ist.

### Ausfallsicherheit einer Gatewayinstanz von Ausfallsicherheit des Standorts unterscheiden

Eine VPN-Gateway-SKU bestimmt Funktionen und Skalierungsmerkmale. Wählen Sie sie anhand des erforderlichen Durchsatzes, der Anzahl der Tunnel, der Featureunterstützung und des Verfügbarkeitsdesigns aus, wie in der aktuellen Azure-Dokumentation beschrieben. Wählen Sie nicht allein nach dem Namen aus. SKU-Familien und Funktionen ändern sich. Einige Gatewayfunktionen erfordern eine bestimmte Generation oder ein bestimmtes Bereitstellungsmodell. Prüfen Sie vor der Bereitstellung in der Produktion die aktuelle Featuretabelle und verifizieren Sie, dass die vorgesehene SKU sowohl den erforderlichen VPN-Typ als auch den Redundanzmodus unterstützt.

Unterscheiden Sie bei der Verfügbarkeit zwischen Aktiv-Standby und Aktiv-Aktiv. Bei Aktiv-Standby betreibt Azure eine primäre und eine Standbyinstanz. Bei einem geplanten oder ungeplanten Failover wechselt die Instanz, die den Datenverkehr verarbeitet. Bei Aktiv-Aktiv können beide Gatewayinstanzen Tunnel aufbauen. Das Kundengerät muss einen Tunnel zu jeder Azure-Instanz aufbauen. Wenn das Design durchgängige Verfügbarkeit verspricht, sollte es auch redundante Kundengeräte oder Schnittstellen umfassen. Zwei Azure-Instanzen, die mit einer stromlosen Kunden-Firewall verbunden sind, schützen das Remote-Ende nicht.

Eine zonenredundante Gatewaybereitstellung schützt, sofern unterstützt, vor dem Ausfall einer Verfügbarkeitszone. Das ist eine andere Designachse als der Einsatz zweier Kundengeräte am Edge. In einem ausfallsicheren Design wird festgehalten, welcher Fehler toleriert werden soll: die Wartung einer Instanz, der Ausfall einer Azure-Zone, der Ausfall eines Kundengeräts oder der Verlust einer Internetverbindung. Anschließend wird jeder Fehler einem getesteten alternativen Pfad zugeordnet. Versprechen Sie kein unterbrechungsfreies Failover, ohne die Routenkonvergenz und das Wiederholungsverhalten der Anwendung zu prüfen.

### Richtlinienbasiert oder routenbasiert gezielt auswählen

Ein routenbasiertes VPN verwendet IP-Weiterleitung und Routen, um festzulegen, welcher Datenverkehr in den Tunnel gelangt. Es ist das allgemeine Modell für Azure-VPN-Gateways und unterstützt eine Vielzahl von Topologien und Funktionen, darunter dynamisches Routing und mehrere Verbindungen, sofern die ausgewählte Konfiguration dies zulässt. Ein richtlinienbasiertes VPN verwendet Traffic-Selektoren, teilweise auch Verschlüsselungsdomänen genannt, um die lokalen und entfernten Adressbereiche festzulegen, die durch den Tunnel geschützt werden. Es eignet sich für manche älteren Geräte und eingeschränkte Interoperabilitätsfälle, bietet aber weniger Funktionen.

Wenn eine Partner-Firewall routenbasierte VPNs unterstützt, verwenden Sie ein routenbasiertes VPN, sofern keine dokumentierte Anforderung etwas anderes vorschreibt. Wenn der Partner richtlinienbasierte Selektoren verlangt, prüfen Sie vor der Festlegung die von Azure unterstützte richtlinienbasierte Konfiguration und ihre Einschränkungen. Leiten Sie nicht ab, dass sich das Wort „Richtlinie“ auf eine Azure-Firewallrichtlinie bezieht. Das sind voneinander unabhängige Konzepte: Das eine beschreibt die IPsec-Verkehrsauswahl, das andere regelt Firewallregeln.

### Voraussetzungen für Adressierung und Routing

Das Azure-VNet, der Remote-Standort und jedes Transitnetzwerk müssen für gewöhnliches Routing nicht überlappende Adressräume haben. Die Adresspräfixe des lokalen Netzwerkgateways beschreiben die Netzwerke auf der anderen Seite des Tunnels. Ein Präfixfehler kann dazu führen, dass Azure Datenverkehr in den Tunnel sendet, während das Remote-Gerät die Antworten an einen anderen Ort leitet. Führen Sie eine geprüfte zentrale Quelle für Remote-Präfixe und öffentliche Endpunkte und aktualisieren Sie diese im Rahmen des Änderungsmanagements, wenn sich das Standortnetzwerk ändert.

Eine routenbasierte Verbindung kann Border Gateway Protocol (BGP) verwenden, wenn sowohl die Azure-Gatewaykonfiguration als auch das Kundengerät BGP unterstützen. BGP tauscht Routen aus und kann den manuellen Pflegeaufwand für Präfixe verringern. Es behebt jedoch weder eine fehlerhafte Adressplanung noch macht es die Prüfung von Ankündigungen, Peerstatus und Routenauswahl überflüssig. Ohne BGP müssen Sie die Präfixe des lokalen Netzwerkgateways korrekt konfigurieren und bei Änderungen der Remote-Netzwerke pflegen.

## So funktioniert es in der Praxis

Der Ersatzteilhändler verfügt über das Azure-VNet `vnet-hub` mit dem Adressbereich `10.80.0.0/16`. Das Rechenzentrum verwendet `10.20.0.0/16`, und die Edge-Firewall hat die öffentliche Adresse `198.51.100.24`. IPAM bestätigt, dass es keine Überschneidungen mit anderen verbundenen Netzwerken gibt. Das Netzwerteam hat ein routenbasiertes Design und eine Gateway-SKU ausgewählt, deren aktuelle Featuretabelle die Anforderungen an Durchsatz und Aktiv-Aktiv erfüllt. Die folgenden Azure CLI-Befehle veranschaulichen die Ressourcenfolge auf der Azure-Seite. Ersetzen Sie die Beispielwerte durch genehmigte Bereitstellungsparameter und prüfen Sie vor ihrer Verwendung in einem Wartungsfenster die aktuelle CLI-Referenz.

Erstellen Sie zuerst das dedizierte Gateway-Subnetz. Für die Gatewayressource ist ein Subnetz mit dem reservierten Namen erforderlich:

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

Erstellen Sie eine öffentliche IP-Ressource und das Virtual-Network-Gateway. Im Beispiel wird VpnGw2AZ verwendet, das Microsoft in der aktuellen CLI-Anleitung für routenbasierte Gateways dokumentiert. Prüfen Sie vor der Bereitstellung die regionale Verfügbarkeit und Kapazität anhand der aktuellen SKU-Tabelle.

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

Erstellen Sie das lokale Netzwerkgateway mit dem öffentlichen Remote-Endpunkt und den dahinterliegenden Präfixen. Das Adresspräfix bezeichnet hier das Remote-Rechenzentrumsnetzwerk, nicht die öffentliche Adresse der Firewall:

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

Erstellen Sie dann die Verbindung und übergeben Sie einen geschützten gemeinsamen Schlüssel über die genehmigte Methode zur Geheimnisverwaltung. Speichern Sie keinen Produktionsschlüssel im Shell-Verlauf oder in einer eingecheckten Datei. Bei einer sicheren betrieblichen Bereitstellung sollten Sie den Geheimnisspeicher der Organisation oder einen sicheren interaktiven Ablauf verwenden. Die folgende Befehlsform verwendet eine Variable, deren Wert zur Eingabezeit abgefragt wird, statt ein Beispielgeheimnis einzubetten:

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

Planen Sie für Aktiv-Aktiv die beiden öffentlichen Azure-Endpunkte und richten Sie gemäß den Azure-Konfigurationshinweisen des Geräteherstellers von jedem Endpunkt aus einen Tunnel zum Kundengerät ein. Konfigurieren Sie beide Seiten mit übereinstimmenden IPsec/IKE-Parametern. Überprüfen Sie den Tunnelstatus und den Datenverkehr in beide Richtungen. Prüfen Sie auf einer Azure-VM die effektive Route zu einem Ziel im Rechenzentrum und testen Sie anschließend den Anwendungsport. Kontrollieren Sie auf dem Kundengerät die entsprechende Route, die Zähler der Sicherheitsrichtlinien und den Rückweg. Notieren Sie, welcher Tunnel jeden Test übertragen hat.

### Bereitstellungsoptionen vergleichen

| Option | Geeignet, wenn | Betriebliche Prüfung |
| --- | --- | --- |
| Routenbasiertes VPN | Das Gerät ein modernes, geroutetes IPsec-Design unterstützt oder dynamisches Routing erforderlich ist | SKU, BGP-Unterstützung und Routenankündigungen bestätigen |
| Richtlinienbasiertes VPN | Eine Interoperabilitätsanforderung von bestimmten Traffic-Selektoren abhängt | Azure-Einschränkungen und die exakte Symmetrie der Selektoren überprüfen |
| Aktiv-Standby | Eine einfachere Konfiguration auf Kundenseite akzeptabel ist und das Failover getestet wird | Verhalten der Standbyinstanz und Toleranz der Anwendung für Wiederholungsversuche bestätigen |
| Aktiv-Aktiv | Beide Azure-Instanzen gleichzeitig Tunnel übertragen sollen | Beide Azure-Endpunkte und redundante Kundenpfade konfigurieren |
| Statische Präfixe | Sich Remote-Bereiche selten ändern und über das Änderungsmanagement gepflegt werden | Präfixe des lokalen Netzwerkgateways nach jeder genehmigten Änderung aktualisieren |
| BGP | Routenaustausch unterstützt wird und den manuellen Pflegeaufwand für Routen verringert | Peerstatus, angekündigte Routen und ausgewählte Pfade überprüfen |

:::predict Der vorgeschlagene S2S-Entwurf des Dienstleisters verwendet eine VPN-Gatewayverbindung, und jede der beiden Edge-Firewalls kann gewartet werden. Welcher Gateway- und Verbindungsentwurf sollte überprüft werden?
Wählen Sie ein zonenredundantes VPN-Gateway im Aktiv-Aktiv-Modus, in dem beide lokalen Edge-Geräte als unterstützte Verbindungen eingebunden sind. Prüfen Sie anschließend Routen und Failover über beide Pfade. Die Ausfallsicherheit der Gatewayinstanzen allein belegt nicht die Verfügbarkeit der Anwendung. Testen Sie daher den vollständigen Dienst während eines kontrollierten Wartungsfensters für ein Edge-Gerät.
:::

:::warning Häufige Fehler
- **Ein lokales Netzwerkgateway mit dem Remote-Gerät gleichsetzen.** Es enthält Azure-Metadaten zum Remote-Endpunkt und zu den Präfixen. Das physische oder virtuelle VPN-Gerät benötigt weiterhin eine eigene Konfiguration.
- **Eine Gateway-SKU aus einem veralteten Diagramm auswählen.** Prüfen Sie die aktuelle Regions- und Funktionsmatrix erneut. Validieren Sie Durchsatz, Tunnelanzahl, BGP und Redundanzanforderungen gemeinsam.
- **Einen einzelnen Tunnel als hochverfügbar bezeichnen.** Ermitteln Sie die Fehlerdomänen auf der Azure-Seite und auf Kundenseite. Testen Sie den alternativen Pfad während eines kontrollierten Wartungsfensters.
- **Richtlinienbasierte Selektoren verwenden, obwohl routenbasierte Funktionen erforderlich sind.** Bestätigen Sie die Anforderungen des Partners und die Einschränkungen von Azure, bevor Sie einen Modus auswählen.
- **Veraltete Remote-Präfixe im lokalen Netzwerkgateway belassen.** Ein aufgebauter Tunnel garantiert kein korrektes Routing. Vergleichen Sie die Azure-Routentabellen mit den Remote-Routentabellen nach jeder Netzwerkänderung.
- **IKE-Einstellungen ändern, bevor Sie die Erreichbarkeit prüfen.** Verifizieren Sie die Erreichbarkeit des öffentlichen Endpunkts, die Verarbeitung von UDP/IPsec, Adressüberschneidungen und Routen, bevor Sie Vorschläge anpassen.
:::

:::exam-lens Prüfungsschwerpunkte
- Ordnen Sie das Virtual-Network-Gateway der Azure-Seite und das lokale Netzwerkgateway der Beschreibung des Remote-Endpunkts zu.
- Vergleichen Sie richtlinienbasierte Selektoren mit routenbasierter Weiterleitung und erkennen Sie die jeweiligen Funktionskompromisse.
- Wählen Sie eine aktuell unterstützte VPN-Gateway-SKU erst aus, nachdem Sie erforderliche Funktionen und Skalierung abgeglichen haben.
- Unterscheiden Sie Aktiv-Aktiv, Aktiv-Standby und Zonenresilienz, einschließlich der Anforderungen an den Kundennetzwerkrand.
- Beheben Sie Tunnel, Routenaustausch, effektive Route, Sicherheitsrichtlinie und Rückweg durch separate Prüfungen.
- Berücksichtigen Sie Azure Extended Network im Umfang des S2S-Prüfungsziels und wissen Sie, wann ein dokumentiertes Erweiterungsszenario zutrifft.
:::

## Zusammenfassung

- Ein Azure-S2S-VPN verbindet ein verwaltetes Virtual-Network-Gateway über IPsec mit einem VPN-Gerät beim Kunden.
- Das lokale Netzwerkgateway speichert die öffentliche Remote-Adresse und die erreichbaren privaten Präfixe.
- Gateway-SKU, Tunnelmodus, Routingmethode und Verfügbarkeitsdesign müssen gemeinsam ausgewählt werden.
- Das routenbasierte VPN ist das allgemeine Modell. Das richtlinienbasierte VPN dient enger gefassten Interoperabilitätsanforderungen.
- Bei Aktiv-Aktiv sind übereinstimmende Tunnel zu beiden Azure-Instanzen und ein geeignetes Kundengerät erforderlich.
- Ein verbundener Tunnel kann trotzdem keinen Anwendungsdatenverkehr übertragen, wenn Routen, Präfixe oder Rückwege falsch sind.
