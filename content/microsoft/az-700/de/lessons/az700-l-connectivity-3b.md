---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: de
title: ExpressRoute-Peerings, Gateways und Routingvorgänge
summary: Konfigurieren Sie die Peerings des Leitungswegs und die Gatewayverbindung. Analysieren Sie anschließend Routen, Verschlüsselung und Fehlererkennung.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
Ein Fertigungsunternehmen verfügt über einen aktiven ExpressRoute-Leitungsweg, aber sein neues Azure-VNet kann das Werksnetz nicht erreichen. Der Leitungsweg wird als bereitgestellt angezeigt, während der Anbieter meldet, dass das private Peering aktiv ist. Der Engineer muss den Pfad schichtweise prüfen, die VNet-Gatewayverbindung bestätigen und die Routenankündigung korrigieren, ohne das Routing zu nicht betroffenen öffentlichen Microsoft-Diensten zu ändern.
:::

## Was Sie wissen müssen

### Peerings sind getrennte Routingdomänen

Ein ExpressRoute-Leitungsweg kann Azure Private Peering, Microsoft Peering oder beides aktivieren. Private Peering überträgt Routen für private Azure-Virtual Networks, die über ein ExpressRoute-Gateway verbunden sind. Microsoft Peering ist für unterstützte öffentliche Microsoft-Dienste vorgesehen. Für jedes Peering gibt es redundante BGP-Sitzungen. Eine funktionsfähige Leitungswegressource beweist allein weder, dass das richtige Peering konfiguriert ist, noch, dass Routen ausgetauscht werden.

Behandeln Sie Peerings als getrennte Designbereiche. Planen Sie für Private Peering die Kunden- und Azure-seitigen Subnetze, die für die Peeringkonfiguration erforderlich sind, sowie ASN-Werte, VLAN-Informationen des Anbieters und BGP-Adressen. Prüfen Sie für Microsoft Peering die unterstützten Dienste, Anforderungen an öffentliche Präfixe und Routenfilter anhand der aktuellen Microsoft-Anleitungen. Vermeiden Sie es, eine breite Menge interner Routen für das Peering zu öffentlichen Microsoft-Diensten anzukündigen.

### Ein Gateway verbindet ein VNet mit Private Peering

Das VNet benötigt ein virtuelles ExpressRoute-Netzwerkgateway und ein Verbindungsobjekt, das dieses Gateway mit dem Leitungsweg verknüpft. Leitungsweg und VNet können sich in unterschiedlichen Abonnements befinden, wenn die erforderlichen Berechtigungen und Konfigurationen vorliegen. Der Konnektivitätsanbieter muss den Leitungsweg aktiviert haben, und Private Peering muss konfiguriert sein, bevor die Verbindung verwendet werden kann.

Die Gatewayauswahl hängt von Kapazität und Funktionen ab. Prüfen Sie die aktuellen SKU-Anleitungen für Gateways zu Durchsatz, Skalierung und FastPath-Berechtigung. Ein größerer Leitungsweg ermöglicht einem kleinen Gateway nicht automatisch, dieselbe Datenrate zu verarbeiten. Die durchgängige Obergrenze hängt vom Leitungsweg, Gateway, Anbieter, Kunden-Edge und den Workloadmustern ab. Orientieren Sie sich an Messwerten und veröffentlichten SKU-Anleitungen, statt die Bandbreite des Leitungswegs mit dem Anwendungsdurchsatz gleichzusetzen.

### Routenankündigungen bestimmen die Erreichbarkeit

BGP tauscht Präfixe dynamisch aus. Die Kunden-Edge kündigt lokale Routen an Microsoft an, und Azure kündigt berechtigte VNet-Präfixe in Richtung Kunde an. Eine Route kann fehlen, weil das Netzwerk nicht angekündigt wurde, das VNet nicht verbunden ist, sich Adressbereiche überschneiden oder ein zwischengeschalteter Routenfilter die Route verworfen hat. Eine Route kann auch vorhanden sein, aber einer spezifischeren oder bevorzugten Route unterliegen.

Planen Sie angekündigte Präfixe, bevor Sie die Verbindung erstellen. Begrenzen Sie die Routensammlung auf das, was für den Geschäftszweck erforderlich ist. Prüfen Sie, sofern verfügbar, die effektiven Routen und die gelernten Routen auf beiden Seiten. Wenn eine Route fehlt, vergleichen Sie das erwartete Präfix mit der tatsächlichen BGP-Tabelle und dem Status der Azure-Verbindung. Ändern Sie nicht zuerst die Gateway-SKU, wenn die Route nie angekündigt wurde.

### Verschlüsselung und BFD sind zusätzliche Kontrollen

ExpressRoute bietet private Konnektivität, aber privater Transport bedeutet für sich genommen nicht, dass der Datenverkehr Ende zu Ende verschlüsselt ist. Wenn Richtlinien eine Verschlüsselung verlangen, entwerfen Sie ein Overlay wie IPsec über die private Verbindung und bestätigen Sie die unterstützten Konfigurationen für beide Endpunkte. Das Overlay beansprucht Ressourcen und kann die effektive MTU verändern. Testen Sie deshalb große Pakete und das Anwendungsverhalten. Bezeichnen Sie den Leitungsweg nicht allein deshalb als verschlüsselt, weil er das öffentliche Internet umgeht.

Bidirectional Forwarding Detection (BFD) hilft dabei, Fehler im Weiterleitungspfad zwischen unterstützten Peers schneller zu erkennen, als es durch das Abwarten der gewöhnlichen BGP-Haltezeitgeber möglich wäre. BFD muss entlang des gesamten relevanten Pfads unterstützt und konfiguriert sein. BFD behebt keinen ausgefallenen Leitungsweg, und ein Erkennungsprotokoll garantiert keine Wiederherstellung der Anwendung. Routenkonvergenz, alternative Kapazität und Wiederholungsverhalten der Workload müssen weiterhin getestet werden.

### Prüfen Sie die Verbindung der Reihe nach

Gehen Sie die Prüfung schichtweise durch: Bereitstellung des Provider-Leitungswegs, Azure-Leitungswegstatus, Status des vorgesehenen Peerings, Zustand der BGP-Sitzung, Routenaustausch, Gatewaybereitstellung, Status der VNet-Verbindung, effektive Routen und schließlich Sicherheitskontrollen und Listening-Verhalten der Anwendung. Diese Reihenfolge trennt ein Problem der Steuerungsebene von Problemen der Datenebene oder Anwendung.

| Symptom | Zuerst zu prüfende Nachweise | Wahrscheinliche Schicht |
| --- | --- | --- |
| Leitungsweg ist nicht bereitgestellt | Bereitstellungsstatus des Anbieters und Zuordnung des Dienstschlüssels | Übergabe durch den Anbieter |
| Peering ist ausgefallen | VLAN, ASN, BGP-Adressen und Sitzungsstatus | Peeringkonfiguration |
| BGP ist aktiv, aber Subnetz ist nicht erreichbar | Angekündigte Präfixe und effektive Routen | Routing |
| Leitungsweg und Routen scheinen fehlerfrei, VNet ist getrennt | Bereitstellungsstatus von Gateway und Verbindung | Azure-Gatewayverbindung |
| Kleine Datenmengen funktionieren, große Übertragungen bleiben hängen | MTU, Fragmentierung und Overlay-Verhalten | Paketweiterleitung |
| Failover dauert länger als vorgesehen | BFD-Unterstützung, Routenkonvergenz und alternativer Pfad | Resilienzabläufe |

## So funktioniert es in der Praxis

Während des Werkausfalls notiert der Engineer das betroffene VNet-Präfix und ein erreichbares lokales Ziel. Er prüft die Leitungswegressource und bestätigt, dass der Anbieter die Bereitstellung abgeschlossen hat. Anschließend untersucht er Private Peering und stellt fest, dass beide BGP-Sitzungen eingerichtet sind. Die Tabelle der angekündigten Präfixe auf dem Kundenrouter muss die Werksbereiche enthalten, und die Azure-Seite muss die vorgesehenen Routen lernen.

Danach prüft der Engineer, ob das VNet über ein ExpressRoute-Gateway verfügt und ob dessen Verbindung auf den richtigen Leitungsweg verweist. Er bestätigt, dass sich der VNet-Adressbereich nicht mit den Werkspräfixen überschneidet. Auf einem Test-VM zeigen die effektiven Routen, ob das erwartete lokale Präfix über das virtuelle Netzwerkgateway führt. Netzwerksicherheitsregeln und Hostfirewall-Einstellungen werden erst geprüft, wenn die Route bestätigt ist.

Der Änderungsantrag sollte die erwartete Route vor und nach der Korrektur angeben:

```text
Ziel: 10.80.0.0/16
Erwarteter nächster Hop in Azure: Gateway des virtuellen Netzwerks
Erwartete Ankündigung: Kunden-Edge zum privaten Peering
Prüfung: über BGP gelernte Route, effektive VM-Route, TCP-Prüfung der Anwendung
Rollback: vorherigen genehmigten Präfixfilter wiederherstellen und BGP-Tabelle erneut prüfen
```

Die Präfixe oben sind Beispiele. Sie müssen dem zugewiesenen Adressplan der Organisation entsprechen. Wenn Verschlüsselung erforderlich ist, dokumentiert das Netzwerkteam die Tunnelendpunkte, Algorithmen, Schlüsselrotation und MTU-Tests separat anhand des unterstützten Microsoft-Designs. Der Betreiber testet BFD und Leitungsweg-Failover in einem geplanten Wartungsfenster. Dabei misst er den Routenverlust und die Wiederherstellung der Anwendung, statt anzunehmen, dass eine grüne BGP-Anzeige den Erfolg belegt.

### Private Peering mit Azure CLI untersuchen

Wählen Sie das richtige Abonnement aus und fragen Sie den Peeringstatus ab, ohne die Konfiguration zu ändern:

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

Verwenden Sie den zurückgegebenen Status und die Präfixdetails zusammen mit BGP-Nachweisen von beiden Netzwerk-Edges. Die Abfrage kann nicht belegen, dass der Anwendungsdatenverkehr über einen gültigen Rückweg verfügt.

### Praxisbeispiel: Die fehlerhafte Route im privaten Peering-Pfad belassen

Der Bericht des Anbieters bestätigt die Leitung und das private Peering, aber das VNet benötigt weiterhin eine eigene Gatewayverbindung und einen korrekten Routenaustausch. Beginnen Sie mit dem Verbindungsstatus des VNets, der Gatewaybereitstellung und der effektiven Route zum Präfix des Werks. Vergleichen Sie das vom Rechenzentrum angekündigte Präfix mit dem von Azure gelernten Präfix und prüfen Sie dann die Rückwegankündigung für den VNet-Bereich. Eine Route kann fehlen, unerwartet spezifischer sein oder an einer Grenze gefiltert werden. Halten Sie vor einer Konfigurationsänderung die genauen Quell- und Zielpräfixe sowie den nächsten Hop fest. Beziehen Sie Microsoft Public Peering nicht in diese Diagnose ein, da der betroffene Pfad privat ist. Eine Änderung daran behebt weder ein fehlendes VNet-Gateway noch eine fehlende private Route und könnte andere Dienste stören. Prüfen Sie nach einer gezielten Korrektur beide Richtungen von repräsentativen Endpunkten aus und bestätigen Sie, dass das Routing zu nicht betroffenen öffentlichen Diensten unverändert ist. Das Ticket sollte die gelernten Routen und das Testergebnis dokumentieren, damit künftige VNet-Anbindungen dieselben Prüfungen verwenden können.

:::predict ExpressRoute ist bereitgestellt und das private Peering ist aktiv, aber ein neues VNet kann das Werk nicht erreichen. Routen zu nicht betroffenen Microsoft-Diensten müssen unverändert bleiben. Was sollte die Fachkraft nachverfolgen?
Prüfen Sie die ExpressRoute-Gatewayverbindung des VNets, das Gateway-Subnetz und die Routenankündigungen des privaten Peerings. Untersuchen Sie anschließend die effektiven Routen in beide Richtungen. Korrigieren Sie nur den fehlenden Pfad des privaten Präfixes und testen Sie das Ziel im Werk erneut. Ändern Sie Microsoft Peering nicht, wenn das Erreichbarkeitsproblem den privaten Pfad betrifft.
:::

:::warning Häufige Fehler
- Private Peering und Microsoft Peering als austauschbar behandeln. Prüfen Sie, welche Datenverkehrsklasse die Anforderung nennt.
- Annehmen, dass ein aktiver Leitungsweg bedeutet, dass ein VNet verbunden ist. Prüfen Sie das Gateway und das Verbindungsobjekt.
- Falsche oder überlappende Präfixe ankündigen. Vergleichen Sie BGP-Tabellen und effektive Routen mit IPAM.
- Ein Gateway ausschließlich anhand der Leitungswegbandbreite auswählen. Bewerten Sie Gatewaykapazität und FastPath-Voraussetzungen separat.
- Behaupten, ExpressRoute verschlüssele Nutzdaten standardmäßig. Ergänzen und validieren Sie ein Verschlüsselungsdesign, wenn die Richtlinie es verlangt.
- BFD allein als Resilienzlösung betrachten. BFD erkennt Fehler. Alternatives Routing und die Wiederherstellung der Anwendung bleiben erforderlich.
:::

:::exam-lens Prüfungsschwerpunkte
- Private Peering, Microsoft Peering oder beides anhand der Workloadanforderung auswählen.
- Ein VNet über ein ExpressRoute-Gateway und eine Verbindung anbinden.
- Routenankündigungen empfehlen und fehlende Pfade diagnostizieren.
- Erkennen, wann Verschlüsselung oder BFD erforderlich ist und welchen Beitrag die jeweilige Funktion leistet.
- Fehler beim Anbieter, Leitungsweg, Peering, Gateway, Routing und bei Sicherheitskontrollen voneinander unterscheiden.
:::

## Zusammenfassung

- Peerings sind getrennte BGP-Routingdomänen mit jeweils eigener Konfiguration.
- Der private Zugriff auf ein VNet erfordert Private Peering und eine Gatewayverbindung.
- Routen müssen entlang des gesamten Pfads angekündigt, gelernt und ausgewählt werden.
- Wenn Verschlüsselung vorgeschrieben ist, ist dafür ein explizites, unterstütztes Design erforderlich.
- BFD kann die Fehlererkennung verbessern, aber keinen alternativen Pfad bereitstellen.
- Prüfen Sie die Verbindung der Reihe nach, vom Providerstatus bis zum Anwendungsverhalten.
