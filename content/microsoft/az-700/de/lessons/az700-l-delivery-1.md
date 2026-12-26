---
id: az700-l-delivery-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: de
title: Azure Load Balancer für regionalen Datenverkehr auswählen und konfigurieren
summary: Load Balancer-Scope und SKU auf eine Workload abstimmen und Frontend, Backend, Probe, Lastverteilung und ausgehendes Verhalten gezielt
  festlegen.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
  title: What is Azure Load Balancer? (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - distribute Layer 4 TCP or UDP traffic
  - single point of contact for clients
  - flows are distributed according to configured
  - backend pool instances can be Azure virtual machines
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
  title: Health probes in Azure Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - detects the health status of your application instances
  - sends a request to the instances to check
  - health probes support multiple protocols
  - the interval value determines how frequently the health probe checks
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
Eine regionale Ticketing-Plattform betreibt ihre API auf einer Virtual Machine Scale Set. Bei einer Bereitstellung muss der Dienst erreichbar bleiben, während Instanzen ersetzt werden. Außerdem benötigt das Betriebsteam eine stabile ausgehende Adresse für die Zulassungsliste eines Zahlungspartners. Der Netzwerkingenieur muss den passenden Lastverteilungs-Scope auswählen und Integritätsprüfung, eingehende Verteilung und ausgehende Übersetzung als getrennte Entscheidungen festlegen.
:::

## Was Sie wissen müssen

### Die Dienstgrenze

Azure Load Balancer verteilt TCP- oder UDP-Flows auf Layer 4. Der Dienst untersucht keine HTTP-Pfade, beendet keine TLS-Verbindungen und trifft keine Entscheidungen anhand eines Hostnamens. Ein Client erreicht eine Frontend-IP-Adresse und einen Port. Eine Lastverteilungsregel ordnet dieses Frontend-Tupel einem Backendpool und einem Backendport zu. Der Dienst verwendet eine Integritätsprüfung, um festzulegen, welche Poolmitglieder neue Flows erhalten sollen. Das Verhalten bestehender Flows und die Verbindungspersistenz sind von der Verwaltung von Anwendungssitzungen getrennt. Ein Entwurf, der Pfadrouting oder Cookie-Affinität benötigt, gehört daher auf einen Anwendungsproxy wie Application Gateway.

Der Datenpfad besteht aus vier Elementen: Frontend-IP-Konfiguration, Backendpool, Integritätsprüfung und Regel. Eine Regel ohne fehlerfreies Backend kann keinen Datenverkehr bedienen. Ein Backendpool ohne Regel erhält über dieses Frontend keine Client-Flows. Halten Sie Listenerport und Backendport in Änderungsprotokollen ausdrücklich fest. Ein Frontend auf TCP 443 kann einem anderen Backendport zugeordnet werden, wenn der Dienst tatsächlich dort lauscht. TLS wird dabei jedoch nicht selbst entschlüsselt oder erneut verschlüsselt.

### Entscheidungen zu Scope und SKU

Verwenden Sie einen regionalen Load Balancer, wenn sich die Backendinstanzen in einer Azure-Region befinden und Sie eine virtuelle IP-Adresse auf Layer 4 für diese Region benötigen. Ein regionsübergreifender Load Balancer stellt ein globales Frontend bereit, das den Datenverkehr auf regionale Load Balancer verteilt. Er ersetzt nicht die regionale Datenebene: Jede teilnehmende Region benötigt weiterhin eine geeignete regionale Bereitstellung und fehlerfreie Kapazität. Die regionsübergreifende Verteilung eignet sich für regionale Ausfallsicherheit oder globalen Eingangsdatenverkehr auf Layer 4. Sie ersetzt keine DNS-basierte Endpunktauswahl, wenn Clients je nach geografischer oder leistungsbezogener Richtlinie unterschiedliche Endpunkte auflösen müssen.

Öffentlich und intern beschreiben die Erreichbarkeit des Frontends. Ein öffentliches Frontend nimmt Datenverkehr aus öffentlichen Netzwerken an, vorbehaltlich der übrigen Kontrollen des Entwurfs. Ein internes Frontend verwendet eine private Adresse in einem virtuellen Netzwerk und bedient Aufrufer mit privater Konnektivität. Intern bedeutet nicht, dass keine Routing- oder Zugriffskontrollen erforderlich sind. Subnetz, Peerings, Routen und Netzwerksicherheitsregeln bestimmen weiterhin, ob ein Aufrufer das Frontend erreichen kann.

Die Standard-SKU ist die passende Voreinstellung für neue Entwürfe. Sie unterstützt den modernen Funktionsumfang und ein standardmäßig sicheres Verhalten. Öffentliche IP-Adressen und Load Balancer der Basic-SKU wurden 2025 eingestellt. Eine neue Bereitstellung sollte daher nicht auf Basic ausgelegt werden. Die SKU-Auswahl beeinflusst außerdem unterstützte Funktionen, Backendtypen, Zonenverhalten und Konfigurationskompatibilität. Prüfen Sie vor Änderungen an einem Produktionsfrontend die aktuellen regionalen und dienstspezifischen Einschränkungen, da eine SKU-Migration einen Austausch statt einer direkten Umstellung erfordern kann.

### Regeln, Integritätsprüfungen und Flow-Verhalten

Eine Lastverteilungsregel definiert Frontendprotokoll und -port, Backendport, Backendpool, Integritätsprüfung und Verteilungsverhalten. Die Verteilungseinstellung bestimmt, wie neue Flows zugewiesen werden. Ein Fünf-Tupel-Hash verwendet Quell-IP, Quellport, Ziel-IP, Zielport und Protokoll. Ein Affinitätsmodus auf Basis der Quell-IP verwendet weniger Felder und kann einen Client dauerhaft an ein Backend leiten. Wenn viele Clients dieselbe Quelladresse verwenden, kann die Verteilung jedoch ungleichmäßig sein. Keiner der beiden Modi garantiert den Sitzungszustand auf Anwendungsebene. Speichern Sie den Sitzungszustand in einem gemeinsam genutzten Dienst oder verwenden Sie eine Funktion der Anwendungsschicht, wenn die Anwendung dies erfordert.

Die Integritätsprüfung ist ein Verfügbarkeitssignal und kein vollständiger synthetischer Test. TCP prüft, ob eine Verbindung hergestellt werden kann. HTTP- oder HTTPS-Probes rufen einen Pfad ab und werten die Antwort aus. Die Anwendung sollte einen Pfad bereitstellen, der die Bereitschaft für diesen Datenverkehr widerspiegelt. Prüft eine Probe lediglich, ob ein Prozess TCP-Verbindungen annimmt, kann sie eine Instanz als fehlerfrei einstufen, obwohl ihre Abhängigkeiten nicht verfügbar sind. Umgekehrt kann eine zu strenge Prüfung von Abhängigkeiten während eines gemeinsamen nachgelagerten Ausfalls alle Backends aus dem Pool entfernen. Wählen Sie Protokoll, Port, Pfad, Intervall und Schwellenwert für den Fehlerstatus passend zum Wiederherstellungsverhalten des Dienstes.

Eingehende NAT-Regeln unterscheiden sich von Lastverteilungsregeln. Eine NAT-Regel ordnet einen bestimmten Frontendport einer bestimmten Backendinstanz und einem Backendport zu. Sie eignet sich für direkte Verwaltungs- oder Fehlerbehebungspfade. Der Verwaltungszugriff sollte jedoch normalerweise über einen kontrollierten Dienst wie Bastion erfolgen. NAT-Regeln verteilen Anforderungen nicht auf einen Pool. Vermeiden Sie widersprüchliche Regeln mit demselben Frontendprotokoll und -port.

Ausgehende Konnektivität ist ebenfalls eine separate Entwurfsentscheidung. Explizite Regeln für ausgehenden Datenverkehr legen fest, wie Backendinstanzen ein öffentliches Frontend für SNAT verwenden. Dadurch werden ausgehende Quelladresse und verfügbare Portkapazität besser vorhersehbar als bei implizitem Verhalten. Schätzen Sie die Zahl gleichzeitiger ausgehender Verbindungen und den SNAT-Portbedarf. Benötigt die Workload eine ausgehende Konnektivität mit hoher Skalierung und vorhersehbarem Verhalten, vergleichen Sie NAT Gateway mit Regeln für ausgehenden Load Balancer-Datenverkehr, statt anzunehmen, dass eine eingehende Regel auch den ausgehenden Datenverkehr ermöglicht.

### Entscheidungen vergleichen

| Anforderung | Load Balancer-Auswahl | Warum sie passt |
| --- | --- | --- |
| Private Clients benötigen einen regionalen TCP-Endpunkt | Internes regionales Frontend | Das Frontend ist über privates Routing erreichbar |
| Internetclients benötigen einen regionalen TCP-Endpunkt | Öffentliches regionales Frontend | Das Frontend ist öffentlich adressierbar |
| Ein Layer-4-Einstiegspunkt soll mehrere Regionen abdecken | Regionsübergreifender Load Balancer | Regionale Load Balancer bleiben die regionalen Backends |
| Clientanforderungen benötigen URL- oder Hostrouting | Application Gateway | Load Balancer untersucht keine HTTP-Anwendungsdaten |
| Ein Backend benötigt eine feste eingehende Portzuordnung | Eingehende NAT-Regel | NAT ordnet einen Frontendport einer bestimmten Instanz zu |
| Backends benötigen stabiles, explizites SNAT-Verhalten | Explizite Regel für ausgehenden Datenverkehr oder NAT Gateway | Der ausgehende Datenverkehr wird getrennt von der eingehenden Verteilung konfiguriert |

## So funktioniert es in der Praxis

Die Ticketing-Plattform betreibt zwei API-Instanzen in einer Scale Set in East US. Die API lauscht auf TCP 8443, während Clients eine Verbindung zu TCP 443 herstellen. Ein Bereitschaftsendpunkt gibt erst dann HTTP 200 zurück, wenn der Prozess seine Konfiguration geladen hat und Anforderungen bedienen kann. Für Kundenverkehr wird ein öffentliches Frontend der Standard-SKU benötigt. Außerdem verlangt der Zahlungspartner eine bekannte ausgehende Quelladresse.

Der Betreiber erstellt zuerst einen Backendpool aus der Scale Set und dann die Integritätsprüfung am tatsächlichen Listenerport der API und für den Bereitschaftspfad. Eine Regel verbindet Frontend-TCP 443 mit Backend-TCP 8443. Diese explizite Zuordnung ist hilfreich: Sie verhindert, dass Prüfer annehmen, die VM lausche auf 443. Im Portal entspricht die Reihenfolge Load balancers, die ausgewählte Ressource, Backend pools, Health probes und Load balancing rules. Das Frontend wird unter Frontend IP configuration erstellt. Namen sollten Umgebung und Zweck erkennen lassen, etwa `fe-public-prod` und `probe-api-ready`.

Eine beispielhafte Azure CLI-Konfiguration für die Regel lautet:

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

Der Befehl setzt voraus, dass Load Balancer, Frontend, Pool und Probe bereits vorhanden sind. Vor der Anwendung prüft der Ingenieur, ob das Frontend die Standard-SKU verwendet, der Pool die vorgesehene Scale Set enthält und der Load Balancer den Probe-Pfad erreichen kann. Die Netzwerksicherheitsregeln des Backendsubnetzes müssen Probe- und Anwendungsdatenverkehr zulassen. Eine Regel kann syntaktisch gültig sein und trotzdem keine fehlerfreien Mitglieder haben, wenn die Probe blockiert wird oder die Anwendung einen unerwarteten Status zurückgibt.

Für den ausgehenden Datenverkehr zum Partner dokumentiert der Ingenieur, ob dieselbe öffentliche Adresse für SNAT geeignet ist und ob die Portkapazität dem Verbindungsbedarf entspricht. Bei Verwendung einer Regel für ausgehenden Datenverkehr muss ihr Backendpool der vorgesehene Pool sein und die öffentliche Frontendadresse der genehmigten Partneradresse entsprechen. Wird stattdessen NAT Gateway ausgewählt, erfolgt die Zuordnung auf Subnetzebene. Die Adresskapazität und Auswirkungen auf das Routing werden dabei überprüft. Der Partner sollte die Adresse auf die Zulassungsliste setzen, die tatsächlich für den ausgehenden Pfad verwendet wird, und nicht einfach die eingehende Kunden-Frontendadresse annehmen.

Der Rollout erfolgt stufenweise. Zuerst wird der Integritätsendpunkt bereitgestellt und seine Antwort aus einem zugelassenen Netzwerk geprüft. Anschließend wird ein Backend hinzugefügt und der Status der Probe kontrolliert. Danach wird die Regel hinzugefügt und sowohl der öffentliche Listener als auch der ausgehende Datenverkehr zum Partner getestet. Zum Schluss wird der Pool skaliert und Integrität sowie Verbindungsverteilung werden beobachtet. Beim Rollback wird die neue Regel entfernt oder deaktiviert, bevor das vorhandene Frontend geändert wird. Löschen Sie keine gemeinsam genutzte öffentliche IP-Adresse, die noch von einem anderen Dienst verwendet wird.

:::predict Die Ticket-API nimmt Kundenverkehr über TCP 443 am Frontend an, lauscht am Backend auf TCP 8443 und meldet alle Poolmitglieder als fehlerhaft, seit ein neuer Probe hinzugefügt wurde. Welche Prüfungen grenzen die wahrscheinliche Ursache am besten ein, bevor die Load-Balancing-Regel geändert wird?
Prüfen Sie zuerst Protokoll, Backend-Port, Bereitschaftspfad, erwartete Antwort und Netzwerksicherheitsregeln des Load-Balancer-Subnetzes für den Probe. Die Zuordnung vom Frontend- zum Backend-Port kann korrekt sein, während ein Probe am falschen Port oder Pfad jede Instanz als nicht verfügbar markiert. Bestätigen Sie, dass die Anwendung am konfigurierten Pfad ihre dokumentierte gesunde Antwort liefert und der Backend-Pool die vorgesehenen Skalierungsgruppen enthält. Prüfen Sie danach den Probe-Status und die Zuordnung zur Regel. Leiten Sie die Backend-Bereitschaft nicht aus dem VM-Energiezustand ab und ändern Sie ausgehendes SNAT nicht, um ein eingehendes Gesundheitsergebnis zu beheben. Sobald ein Mitglied als gesund gilt, testen Sie den Kundenlistener und den ausgehenden Partnerverkehr getrennt, denn eingehende Verteilung und ausgehende Quellübersetzung haben unterschiedliche Konfigurationen.
:::

:::warning Häufige Fehler
- Load Balancer für URL-Routing auswählen. Er sieht Transport-Tupel. Verwenden Sie einen HTTP-fähigen Dienst, wenn das Routing vom Host oder Pfad abhängt.
- Eine Probe als vollständige Benutzertransaktion behandeln. Sie sollte die Bereitschaft des Backends anzeigen, ohne bei einem Ausfall einer externen Abhängigkeit jede Instanz aus dem Pool zu entfernen.
- Annehmen, dass eine eingehende Regel den Instanzen ausgehenden Zugriff ermöglicht. Konfigurieren und prüfen Sie SNAT separat.
- Quell-IP-Affinität als Ersatz für gemeinsam genutzten Sitzungszustand verwenden. NAT, Proxys oder Carrier-Netze können viele Benutzer hinter einer Adresse bündeln.
- Ein regionsübergreifendes Frontend auswählen, ohne dahinter regionale Load Balancer und fehlerfreie regionale Kapazität bereitzustellen.
- Einen Produktionsfrontendport in einer eingehenden NAT-Regel wiederverwenden. Prüfen Sie vor der Bereitstellung die Eindeutigkeit von Protokoll und Port.
:::

:::exam-lens Prüfungsschwerpunkte
- TCP- oder UDP-Verteilung auf Layer 4 dem passenden Load Balancer-Scope zuordnen.
- Öffentliche und interne Frontends sowie regionale und regionsübergreifende Entwürfe unterscheiden.
- Die Aufgaben von Backendpool, Regel, Frontend und Integritätsprüfung erkennen.
- Anforderungen an Lastverteilung, eingehendes NAT und ausgehendes SNAT voneinander trennen.
- Erkennen, wann HTTP-fähiges Routing Application Gateway erfordert.
:::

## Zusammenfassung

- Load Balancer verteilt TCP- und UDP-Flows auf Layer 4.
- Frontend, Backendpool, Probe und Regel müssen bei Ports und Protokollen zusammenpassen.
- Die Auswahl zwischen öffentlich, intern, regional und regionsübergreifend richtet sich nach unterschiedlichen Anforderungen an Erreichbarkeit und Ausfallsicherheit.
- Probes bestimmen, welche Backends eingesetzt werden können. Sie sollten eine sinnvolle Bereitschaft messen, ohne sich zu stark an Abhängigkeiten auszurichten.
- Eingehendes NAT ordnet einen Port einer einzelnen Instanz zu. Ausgehendes SNAT benötigt einen eigenen Entwurf.
- Standard ist die aktuelle Wahl für neue Load Balancer-Bereitstellungen.
