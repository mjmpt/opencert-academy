---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: de
title: ExpressRoute-Schaltungsmodelle, Dimensionierung und Ausfallsicherheit
summary: Ordnen Sie eine Anforderung an private Konnektivität einem ExpressRoute-Modell, einer Schaltungsstufe und einem ausfallsicheren Entwurf
  zu.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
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
Ein regionales Krankenhaus verlagert seine Patientenplanungssysteme nach Azure. Das Netzwerteam benötigt eine vorhersehbare private Verbindung von zwei Rechenzentren, Zugriff auf Azure in einer anderen geopolitischen Region für die Wiederherstellung sowie einen Entwurf, der einen Ausfall des Anbieters oder des Peering-Standorts übersteht. Das Beschaffungsteam hat Angebote für ExpressRoute Local, Standard, Premium und ExpressRoute Direct erhalten, doch diese Bezeichnungen beschreiben unterschiedliche Entscheidungen.
:::

## Was Sie wissen müssen

### Konnektivitätsmodelle beschreiben die Anbieterübergabe

Ein ExpressRoute-Schaltkreis ist eine logische Layer-3-Verbindung zwischen einem Kundennetzwerk und Microsoft über einen Konnektivitätsanbieter oder ein unterstütztes Direktmodell. Der Schaltkreis ist kein physisches Kabel, das Azure in Ihrem Rechenzentrum installiert. Sie wählen ein Konnektivitätsmodell danach aus, wo der Kundenrand das Microsoft-Netzwerk erreicht und welche Partei die Cross-Connect-Verbindung bereitstellt.

Zu den gängigen Anbietervereinbarungen gehören ein Any-to-any-IP-VPN, Punkt-zu-Punkt-Ethernet und eine virtuelle Querverbindung über einen Austausch an einem Colocation-Standort. In jedem Fall muss der Anbieter den angeforderten ExpressRoute-Standort und die Schaltkreisbandbreite unterstützen. Der Anbieter stellt seine Seite bereit, während Azure die Schaltkreisressource und ihren Dienstschlüssel verfügbar macht. Ein Dienstschlüssel identifiziert den Schaltkreis für die Bereitstellung. Er ist kein Kennwort und sollte nicht als Sicherheitsanmeldeinformation behandelt werden.

ExpressRoute Direct ist ein anderes Übergabemodell. Der Kunde verbindet sich an einem unterstützten Peering-Standort über dedizierte Ports mit Microsoft. Direct kann eine größere Gesamtkapazität unterstützen und gibt dem Kunden mehr Kontrolle über die Erstellung von Schaltkreisen auf dem Port. Zugleich überträgt es mehr Betriebsverantwortung auf den Kunden, darunter die physische Konnektivität, die Portauslastung und die Planung der Redundanz. Ein Direct-Port ersetzt nicht die Prüfung der regionalen Verfügbarkeit oder der genauen Bandbreitenoptionen in der aktuellen Dokumentation.

### Schaltungsebene und Schaltkreisbandbreite getrennt betrachten

Die Schaltkreisbandbreite ist die konfigurierte Kapazität, die von den aktivierten Peerings dieses Schaltkreises gemeinsam genutzt wird. Das bedeutet nicht, dass jedes Peering unabhängig die volle Kapazität erhält. Der Anwendungsdurchsatz kann aufgrund von Protokollaufwand, Gateway-Kapazität, lokalen Beschränkungen, Begrenzungen durch den Anbieter oder einem ausgelasteten gemeinsam genutzten Schaltkreis niedriger sein.

Die SKU-Stufe steuert die geografische Reichweite und damit verbundene Funktionen. Local ist für Verbindungen zu einer Azure-Region vorgesehen, die dem nahegelegenen ExpressRoute-Standort zugeordnet ist. Standard ermöglicht Verbindungen innerhalb der geopolitischen Region, die dem Peering-Standort zugeordnet ist. Premium erweitert die Reichweite über geopolitische Grenzen hinweg und unterstützt ein höheres Routenlimit. Diese Optionen erstellen keinen zusätzlichen physischen Schaltkreis. Wenn ein Entwurf eine regionsübergreifende Reichweite benötigt, wählen Sie die passende Stufe aus und überprüfen Sie vor der Implementierung die Zielregion und die Dienstunterstützung.

ExpressRoute Direct ist nicht einfach eine höhere Stufe. Direct beschreibt das Modell der physischen Verbindung. Local, Standard und Premium beschreiben die Reichweite des Schaltkreises. Wählen Sie Direct nicht allein deshalb aus, weil eine Workload eine Verbindung über geografische Grenzen hinweg benötigt, und gehen Sie nicht davon aus, dass Premium physische Vielfalt bereitstellt.

### Integrierte Redundanz von Standortausfallsicherheit unterscheiden

Ein ExpressRoute-Schaltkreis verfügt an seinem Peering-Standort über redundante Verbindungen zu Microsoft-Edge-Routern. Das schützt vor dem Ausfall eines einzelnen Microsoft-Edge-Geräts. Es schützt nicht vor einem Anbieterausfall, dem Ausfall des Kundenrouters, einem Gebäudeproblem oder dem Verlust des Peering-Standorts. Ein einzelner Schaltkreis ist daher kein gleichwertiger Ersatz für einen durchgängigen Notfallwiederherstellungsentwurf.

Bei Workloads mit hohen Anforderungen an die Verfügbarkeit sollten Sie einen zweiten Schaltkreis an einem anderen ExpressRoute-Standort, einen anderen Anbieterpfad, vielfältige Kundennetzwerk-Randgeräte sowie unabhängige Stromversorgungs- oder Gebäudepfade prüfen. Microsoft empfiehlt zwei Schaltkreise an zwei Peering-Standorten für maximale Ausfallsicherheit. Ein separater VPN-Pfad kann ebenfalls als Sicherungsroute dienen, doch seine Kapazität und sein Routingverhalten müssen im Wiederherstellungsplan berücksichtigt werden. Ein redundanter Schaltkreis, der dieselbe Leitungstrasse oder denselben Aggregationspunkt des Anbieters nutzt, bietet möglicherweise nicht die beabsichtigte physische Unabhängigkeit.

### Global Reach, FastPath und Direct lösen unterschiedliche Probleme

Global Reach verbindet Kundenstandorte über ExpressRoute-Schaltkreise, sodass Datenverkehr zwischen lokalen Standorten über das Microsoft-Netzwerk fließen kann. Das bedeutet nicht, dass jedes virtuelle Azure-Netzwerk automatisch verbunden ist, und die Funktion erhöht nicht selbst die Schaltkreisbandbreite.

FastPath ist eine Option für bestimmte ExpressRoute-Gateway-Verbindungen. Damit kann geeigneter Datenverkehr virtuelle Netzwerkressourcen erreichen, ohne den Datenpfad des virtuellen Netzwerkgateways zu durchlaufen. Prüfen Sie unterstützte Gateway-SKUs, die Schaltkreiskonfiguration und Funktionsbeschränkungen, bevor Sie sich darauf verlassen. FastPath macht weder eine Gateway-Verbindung überflüssig noch eignet sich jede Route dafür.

ExpressRoute Direct stellt einem Kunden dedizierte Ports zu Microsoft bereit. Es ist nicht die Funktion, die zwei lokale Netzwerke miteinander verbindet. Für diesen Anwendungsfall ist Global Reach vorgesehen. Für die Reichweite über geografische Grenzen hinweg sollten Sie Premium prüfen, während redundante Schaltkreise an getrennten Standorten die Standortausfallsicherheit verbessern.

| Anforderung | Zu prüfende Designentscheidung | Was dadurch nicht garantiert wird |
| --- | --- | --- |
| Nahegelegene Azure-Region und lokales Datenübertragungsmodell | Local-Schaltkreisstufe an einem unterstützten Standort | Ausfallsicherheit bei Standortausfall |
| Reichweite über Regionen innerhalb eines geopolitischen Gebiets | Standard-Stufe | Reichweite über geopolitische Grenzen hinweg |
| Reichweite über geopolitische Grenzen hinweg | Premium-Stufe und Anforderungen an das Routenlimit | Zusätzliche Vielfalt physischer Pfade |
| Zwei Kundenstandorte über Microsoft verbinden | Global Reach auf geeigneten Schaltkreisen | Azure-VNet-Konnektivität allein |
| Geeigneten Gateway-Datenpfad umgehen | FastPath-Unterstützung und Voraussetzungen | Allgemeine Konnektivität ohne Gateway |
| Dedizierte Übergabe über einen Port mit hoher Kapazität | ExpressRoute Direct | Automatische Notfallwiederherstellung |
| Verlust des Peering-Standorts überstehen | Unabhängige Schaltkreise an verschiedenen Standorten | Unabhängigkeit, falls die Anbieterpfade zusammenlaufen |

### Routing und Diensterreichweite planen

ExpressRoute verwendet Border Gateway Protocol, um Routen dynamisch auszutauschen. Der Pfad für privates Peering wird für Azure-VNet-Adressräume verwendet. Microsoft-Peering ist für unterstützte öffentliche Microsoft-Dienste vorgesehen und erfordert eine eigene Routing- und Adressplanung. Aktivieren Sie nur die Peerings, die zur Anforderung passen. Durch die Aktivierung von Microsoft-Peering wird keine private VNet-Route über dieses Peering verfügbar.

Anbieter, Schaltkreisstufe und Peering-Standort schränken ein, wohin Datenverkehr fließen kann. Die Architektur sollte Quellpräfixe, Zielpräfixe, Routenankündigungen und erwartete Failover-Pfade aufführen. Bestätigen Sie, dass sich Adressräume nicht mit verbundenen Netzwerken überschneiden. BGP kann überlappende Präfixe nicht eindeutig und sicher machen. Dokumentieren Sie für einen Wiederherstellungsentwurf, welche Route beim Ausfall eines Schaltkreises zurückgezogen wird und welcher alternative Pfad übernehmen soll.

## So funktioniert es in der Praxis

Das Krankenhaus verfügt über ein primäres Rechenzentrum in der Nähe eines unterstützten ExpressRoute-Standorts und ein Wiederherstellungsrechenzentrum in einer anderen Metropolregion. Azure-Workloads werden in zwei Regionen ausgeführt. Die Überprüfung beginnt mit den Anforderungen, nicht mit einer Vermutung zur SKU.

1. Führen Sie die Azure-Regionen und Microsoft-Dienste auf, die jeder Standort erreichen muss. Kennzeichnen Sie, ob der Datenverkehr eine geopolitische Grenze überschreiten muss.
2. Fragen Sie die Anbieter, welche Peering-Standorte und physischen Routen sie von jedem Standort aus bereitstellen können. Fordern Sie Nachweise für die Pfadvielfalt an, nicht nur zwei BGP-Sitzungen.
3. Schätzen Sie den Spitzenverkehr in beide Richtungen. Berücksichtigen Sie Replikationsspitzen, Sicherungen, Failover-Last und Wachstum. Vergleichen Sie die Schätzung mit der Schaltkreiskapazität und dem Gateway-Durchsatz.
4. Wählen Sie Local, Standard oder Premium entsprechend der erforderlichen geografischen Reichweite aus. Ziehen Sie Direct nur in Betracht, wenn Übergabe- und Betriebsmodell dedizierte Ports erfordern.
5. Platzieren Sie für den Pfad mit hoher Kritikalität zwei Schaltkreise an getrennten Peering-Standorten. Verwenden Sie, soweit möglich, unterschiedliche Anbieter- und Kundenrandpfade.
6. Legen Sie privates Peering, BGP-Ankündigungen, Authentifizierung und Routenfilter mit beiden Netzwerkteams fest. Bestätigen Sie, dass jede Seite nur die vorgesehenen Präfixe ankündigt.
7. Testen Sie den Rückzug einer Schaltkreisroute während eines geplanten Änderungsfensters. Dokumentieren Sie die Konvergenz, die Auswirkungen auf Anwendungen und die Route, über die der Datenverkehr nach dem Failover läuft.

Ein kurzer Designnachweis könnte so aussehen:

```text
Primär: ER-Leitung an Standort A, Premium, privates Peering
Wiederherstellung: ER-Leitung an Standort B, Premium, privates Peering
Anbieterpfade: physisch getrennt, vom Anbieter bestätigt
Azure-Regionen: West Europe und East US
On-Premises-Präfixe: 10.40.0.0/16, 10.52.0.0/16
Failover-Test: BGP-Sitzung des primären Kunden zurückziehen, Wiederherstellungsroute beobachten
```

Die Präfixliste dient nur der Veranschaulichung. Ersetzen Sie sie durch nicht überlappende Präfixe, die vom IP-Plan des Unternehmens genehmigt wurden. Der Entwurf ist unvollständig, bis die Verantwortlichen die Routenankündigung, Schaltkreiskapazität, Gateway-Auswahl, Zuständigkeiten des Anbieters und Abnahmekriterien für das Failover abgestimmt haben.

### Schaltkreisinventar mit Azure CLI prüfen

Verwenden Sie den schreibgeschützten CLI-Listenvorgang, um die geplanten Schaltkreise mit dem Inventar des Abonnements zu vergleichen. Der Befehl erstellt oder ändert keine Ressourcen.

```bash
az network express-route list --resource-group rg-network --output table
```

Ersetzen Sie die Ressourcengruppe durch die genehmigte Umgebung. Vergleichen Sie Schaltkreisnamen, Standorte, Stufen und Anbieterstatus mit dem Designnachweis. Diese Prüfung ist ein Bestandteil der Überprüfung, aber kein Beleg dafür, dass die Anbieterpfade physisch vielfältig sind.

:::predict Das Krankenhaus benötigt private Verbindungen von zwei Rechenzentren, Zugriff auf Azure in einer anderen geopolitischen Region und Schutz vor einem Ausfall des Anbieters oder Peering-Standorts. Welche Entscheidungen zu ExpressRoute müssen getrennt betrachtet werden?
Wählen Sie Tarifstufe und Bandbreite passend zu Reichweite und Kapazität des Dienstes. Prüfen Sie ExpressRoute Direct nur dann, wenn das Modell mit dedizierten Ports geeignet ist, und entwerfen Sie getrennte Ausfallsicherheit für Leitungen und Standorte entsprechend den genannten Fehlerfällen. Bestätigen Sie die Anforderungen an regionsübergreifende Erreichbarkeit und testen Sie das Routing. Die Redundanz einer einzelnen Leitung schützt nicht vor jedem Ausfall eines Anbieterstandorts.
:::

:::warning Häufige Fehler
- Die beiden Microsoft-Edge-Verbindungen in einem Schaltkreis als Schutz vor einem Ausfall des Anbieters oder Standorts behandeln. Wenn die Anforderung solche Ausfälle umfasst, verwenden Sie getrennte Standorte und vielfältige Pfade.
- Premium mit ExpressRoute Direct verwechseln. Premium ist eine Reichweitenstufe, Direct ein Modell für physische Konnektivität.
- Annehmen, dass jedem Peering die Schaltkreisbandbreite unabhängig zur Verfügung steht. Sie wird gemeinsam genutzt, und weitere Faktoren begrenzen den durchgängigen Durchsatz.
- Eine Stufe allein anhand eines Regionsnamens auswählen. Prüfen Sie in der aktuellen Dokumentation den Peering-Standort, die zugeordneten Azure-Regionen und die geografischen Grenzen.
- Global Reach aktivieren, wenn eigentlich VNet-Zugriff benötigt wird. Global Reach verbindet Kundenstandorte. Für den VNet-Zugriff werden Schaltkreis-Peering und eine Gateway-Verbindung verwendet.
- Einen Schaltkreis als ausfallsicher bezeichnen, weil er über redundante BGP-Sitzungen verfügt. Überprüfen Sie die Unabhängigkeit der Anbieter-, Kundenrand- und Standortpfade.
:::

:::exam-lens Prüfungsschwerpunkte
- Zwischen Anbieterkonnektivitätsmodellen und ExpressRoute Direct entsprechend der Übergabeanforderung wählen.
- Die Reichweite von Local, Standard und Premium unterscheiden.
- Global Reach und FastPath ihren vorgesehenen Anwendungsfällen zuordnen.
- Ausfallsicherheit über getrennte Schaltkreise und Peering-Standorte hinweg entwerfen.
- Gemeinsam genutzte Schaltkreisbandbreite, BGP-Routing und Präfixplanung berücksichtigen.
:::

## Zusammenfassung

- ExpressRoute ist eine private Layer-3-Verbindung, die über einen Anbieter oder eine Direct-Übergabe bereitgestellt wird.
- Die Schaltkreisstufe legt die Reichweite fest. Die Schaltkreisbandbreite bestimmt die gemeinsam genutzte Kapazität.
- Die integrierte Redundanz der Edge-Verbindungen deckt nicht alle Fehlerdomänen ab.
- Getrennte Standorte und unabhängige Pfade sind entscheidend für maximale Ausfallsicherheit.
- Global Reach, FastPath und Direct erfüllen unterschiedliche Architekturaufgaben.
- Dokumentieren Sie angekündigte Präfixe und testen Sie das Failover unter kontrollierten Bedingungen.
