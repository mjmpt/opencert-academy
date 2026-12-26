---
id: az700-l-delivery-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: de
title: Verwenden Sie Traffic Manager und Gateway Load Balancer für unterschiedliche Bereitstellungspfade
summary: Wählen Sie die DNS-Endpunktauswahl für globale Anwendungen und die transparente Verkettung von Appliances für Inline-Inspektionen, und
  planen Sie das Verhalten bei Integritätsprüfungen und Failover.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/traffic-manager/traffic-manager-routing-methods
  title: Traffic Manager routing methods (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Each Traffic Manager profile applies one routing method
  - determines which endpoint to return in the DNS response
  - Priority routing when you want to use
  - Weighted traffic-routing method allows you to distribute traffic evenly
- url: https://learn.microsoft.com/en-us/azure/load-balancer/gateway-overview
  title: Gateway Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - designed for high performance and high availability scenarios
  - high availability scenarios with third-party Network Virtual Appliances
  - provides the bump-in-the-wire technology you need to
  - maintains flow stickiness to a specific instance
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
Ein Medienunternehmen betreibt zwei regionale Webplattformen und möchte eine kontrollierte Migration aus seinem Rechenzentrum zu Azure durchführen. Unabhängig davon muss das Sicherheitsteam den Datenverkehr zu einer öffentlichen Anwendung über eine Firewall-Appliance eines Drittanbieters prüfen, ohne die Anwendungsrouten zu ändern. Diese Anforderungen klingen nach Lastenausgleich, benötigen jedoch zwei verschiedene Mechanismen: die Auswahl von DNS-Antworten und die transparente Verkettung von Netzwerk-Appliances.
:::

## Was Sie wissen müssen

### Traffic Manager gibt DNS-Antworten zurück

Azure Traffic Manager ist ein DNS-basierter Dienst zur Verteilung des Datenverkehrs. Ein Client löst den Namen eines Profils auf, und die DNS-Antwort gibt einen Endpunkt an. Traffic Manager befindet sich nicht im Paketpfad und vermittelt die anschließende HTTP- oder TCP-Sitzung nicht als Proxy. Sobald der Client die Endpunktadresse hat, stellt er direkt eine Verbindung zu diesem Dienst her. Diese Unterscheidung ist für private Endpunkte, TLS, Caching und Failover-Erwartungen wichtig. Eine DNS-Entscheidung kann eine neue Verbindung beeinflussen, aber eine bestehende TCP-Sitzung nicht in eine andere Region verschieben.

Ein Profil verwendet jeweils eine Routingmethode. Bei Priority wird der gesunde Endpunkt mit der höchsten Priorität zurückgegeben. Das eignet sich für ein Active-Passive-Failover. Bei der gewichteten Auswahl werden Endpunkte entsprechend den konfigurierten Gewichtungen zurückgegeben. Sie unterstützt schrittweise Rollouts oder eine Verlagerung des Datenverkehrs. Performance wählt einen Endpunkt anhand des Standorts der DNS-Abfrage und der konfigurierten Azure-Regionen aus. Geographic ordnet Abfragestandorte Endpunkten zu, um Lokalisierungs- oder Anforderungen an den Datenstandort zu erfüllen. Multivalue gibt mehrere gesunde IP-Endpunkte zurück, während Subnet Quell-IP-Bereiche ausgewählten Endpunkten zuordnet. Verschachtelte Profile können Routingmethoden kombinieren, wenn eine einzelne Methode nicht ausreicht.

DNS-Caching beeinflusst die beobachtete Verteilung. Rekursive Resolver und Clientgeräte speichern Antworten entsprechend dem DNS-TTL-Verhalten zwischen. Ein gewichtetes Profil bedeutet nicht, dass jede HTTP-Anforderung unabhängig ausgewählt wird. Eine kleine Population hinter einem rekursiven Resolver kann daher eine Verteilung beobachten, die von den konfigurierten Gewichtungen abweicht. Planen Sie Messungen anhand von DNS-Antworten und dem tatsächlichen Clientverhalten, und versprechen Sie keinen präzisen prozentualen Anteil an Anforderungen, wenn Caches und langlebige Verbindungen die Ergebnisse beeinflussen.

Die Endpunktüberwachung prüft ein konfiguriertes Protokoll und einen Port sowie bei HTTP oder HTTPS einen Pfad. Ein beeinträchtigter Endpunkt wird aus den Antworten ausgeschlossen, und entsprechend der Routingmethode des Profils wird eine verfügbare Alternative zurückgegeben. Bei der HTTPS-Überwachung wird geprüft, ob ein Zertifikat vorhanden ist. Die Vertrauenskette oder der Hostname werden dabei nicht validiert. Eine erfolgreiche Integritätsprüfung beweist nicht, dass der vollständige Benutzerworkflow funktioniert. Wählen Sie einen leichtgewichtigen Endpunkt, der die Dienstbereitschaft abbildet, und stellen Sie sicher, dass Firewallregeln die Überwachungsquelle zulassen.

### Gateway Load Balancer verkettet Appliances

Gateway Load Balancer integriert unterstützte Network Virtual Appliances von Drittanbietern in einen Datenverkehrspfad. Typische Aufgaben sind Firewallinspektion, Intrusion Prevention, Paketanalyse oder Traffic Mirroring. Die Consumerressource verweist auf ein Frontend von Gateway Load Balancer. Diese Verkettung leitet den Datenverkehr durch die Appliance-Ebene, ohne dass Anwendungsteams eine benutzerdefinierte Route für Gateway Load Balancer selbst hinzufügen müssen.

Der Dienst gewährleistet die Flusssymmetrie, indem ein Datenfluss einer bestimmten Appliance-Instanz zugeordnet bleibt. Das ist wichtig, weil viele zustandsbehaftete Firewalls erwarten, dass beide Richtungen einer Kommunikation über dieselbe Instanz laufen. Gateway Load Balancer verwendet VXLAN-Kapselung zwischen dem Dienst und dem Appliance-Pool. Die NVA muss für die Tunnelschnittstellen und das unterstützte Datenverkehrsverhalten ausgelegt sein. Die Verkettung ist nicht einfach eine weitere Frontendregel für den Lastenausgleich und prüft nicht selbst den Anwendungsinhalt. Die ausgewählte NVA stellt die Inspektionsfunktion bereit.

Gateway Load Balancer unterscheidet sich von einem regionalen oder regionsübergreifenden Load Balancer. Seine Aufgabe ist das Einfügen von Diensten für NVAs. Er unterscheidet sich auch von Application Gateway, einem HTTP-fähigen Reverseproxy, der nach Host oder Pfad routen kann. Wählen Sie Gateway Load Balancer nicht aus, um eine Webauslastung auf Regionen zu verteilen, und wählen Sie Traffic Manager nicht aus, um jedes Paket durch eine transparente Inline-Appliance zu leiten.

### Dienste vergleichen

| Anforderung | Dienst | Entscheidungspunkt |
| --- | --- | --- |
| Einen regionalen Endpunkt für einen DNS-Client auswählen | Traffic Manager | Routingmethode und Endpunktintegrität |
| TCP- oder UDP-Datenflüsse auf regionale Back-Ends verteilen | Load Balancer | Frontend, Regel, Pool und Probe |
| Eine unterstützte NVA eines Drittanbieters inline einfügen | Gateway Load Balancer | Verkettung durch den Consumer und Tunnelunterstützung der Appliance |
| HTTPS anhand des Hostnamens oder URL-Pfads routen | Application Gateway | Listener und Anforderungsroutingregel |
| Bei einem regionalen Ausfall neue Benutzer umleiten | Traffic Manager oder regionsübergreifender LB | DNS-Auswahl oder globales Layer-4-Frontend |

## So funktioniert es in der Praxis

Das Unternehmen hat `east.contoso.example` und `west.contoso.example` als öffentliche Webendpunkte. Während der Migration sollen 10 Prozent der DNS-Antworten Benutzer zum Azure-Endpunkt leiten. Die übrigen Antworten sollen auf das vorhandene Rechenzentrum verweisen. Der Betreiber erstellt ein gewichtetes Profil, aktiviert beide Endpunkte und überprüft sie. Anschließend weist er Gewichtungen zu, die der beabsichtigten Antwortverteilung entsprechen, und legt Integritätsprüfungen für einen stabilen Bereitschaftspfad fest. Danach vergleicht das Team tatsächliche DNS-Antworten von mehreren rekursiven Resolvern, bevor es den Azure-Anteil erhöht.

Für geplante Wartungsarbeiten kann das Team stattdessen ein Priority-Profil verwenden. Der Produktionsendpunkt erhält die höchste Priorität, das Backup die nächsthöhere. Die Endpunktüberwachung wird aktiviert, damit ein beeinträchtigter primärer Endpunkt bei neuen DNS-Abfragen nicht zurückgegeben wird. Der Änderungsplan berücksichtigt zwischengespeicherte Antworten: Benutzer können weiterhin eine zuvor zurückgegebene Verbindung zu einem Endpunkt herstellen, bis ihr Resolver den Eintrag aktualisiert. Eine Verringerung der TTL kann zukünftige Übergänge erleichtern. Die Änderung muss jedoch früh genug erfolgen, damit vorhandene zwischengespeicherte Werte ablaufen können.

Das Sicherheitsteam stellt eine NVA-VM-Skalierungsgruppe und einen Gateway Load Balancer bereit. Das Frontend der öffentlichen Anwendung wird so konfiguriert, dass es mit dem Frontend des Gateway Load Balancer verkettet wird. Das Appliance-Team überprüft, ob seine Instanzen den erforderlichen gekapselten Datenverkehr verarbeiten, die erwarteten Quellinformationen beibehalten und beide Richtungen über dieselbe Appliance-Instanz leiten. Bei einem kontrollierten Test wird ein bekannter Datenfluss gesendet, die Inspektion in der Appliance-Telemetrie bestätigt und überprüft, ob die Anwendungsantwort über den symmetrischen Pfad zurückkommt.

Bei der operativen Übergabe wird festgelegt, wer für die einzelnen Integritätssignale verantwortlich ist. Der Anwendungsverantwortliche pflegt den Bereitschaftsendpunkt. Das Netzwerkteam verwaltet die DNS-Profilkonfiguration und die Endpunktüberwachung. Das Sicherheitsteam verwaltet die Appliance-Kapazität, Signaturaktualisierungen sowie Fail-open- oder Fail-closed-Richtlinienentscheidungen im Produkt des Anbieters. Durch diese Zuständigkeitsgrenzen wird verhindert, dass eine DNS-Integritätsprüfung fälschlich als Nachweis für eine gesunde Inline-Firewall gilt.

:::predict Ein gewichtetes Traffic Manager-Profil soll einen kleinen Anteil der DNS-Antworten an einen neuen Azure-Endpunkt senden. Ein Testbüro erreicht jedoch weiterhin das alte Rechenzentrum. Der Endpunkt ist gesund. Was sollte der Betreiber vor einer Gewichtsänderung prüfen?
Prüfen Sie die DNS-Antworten über mehrere rekursive Resolver sowie TTL und Cachezustand bei den Büroclients. Traffic Manager liefert Endpunktinformationen per DNS zurück. Es leitet nicht jede Anfrage weiter und verteilt bestehende Sitzungen nicht um. Ein Resolver, der viele Clients bedient, kann eine frühere Antwort behalten. Daher garantieren ein gesunder Endpunkt und konfigurierte Gewichte nicht, dass jede Anfrage oder jedes Büro sofort den erwarteten Anteil erhält. Bestätigen Sie Profilmethode, Endpunktstatus und Überwachungskonfiguration und vergleichen Sie dann frische DNS-Antworten mit tatsächlichen Clientverbindungen. Berücksichtigen Sie bei regionalen Wartungsarbeiten zwischengespeicherte Antworten und bestehende Verbindungen im Änderungszeitraum. Ändern Sie Gewichte erst, wenn das Team geklärt hat, ob die Abweichung durch DNS-Caching, den Standort des Resolvers oder die Endpunktauswahl entsteht.
:::
```oca-lab
{
  "id": "az700-delivery1b-dns-routing-v1",
  "type": "branch",
  "title": "DNS-Verkehrsauswahl prüfen",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "Ein gewichtetes Traffic Manager-Profil ist gesund, doch mehrere Büroclients erreichen weiterhin den alten Endpunkt. Was sollte der Betreiber zuerst vergleichen?",
      "choices": [
        {
          "label": "DNS-Antworten und TTL-Verhalten bei den Büro-Resolvern vergleichen.",
          "verdict": "best",
          "outcome": "Das Team kann zwischengespeicherte oder ungleich verteilte Resolver-Antworten erkennen.",
          "explain": "Traffic Manager liefert DNS-Antworten zurück, und das Resolver-Caching prägt die beobachtete Verteilung.",
          "next": "failover"
        },
        {
          "label": "Die Backendregel des Load Balancer ändern, damit jede Anfrage Azure erreicht.",
          "verdict": "avoid",
          "outcome": "Eine Einstellung des Paketpfads wird geändert, ohne die DNS-Auswahl zu berücksichtigen.",
          "explain": "Traffic Manager leitet die anschließende Verbindung nicht weiter."
        }
      ]
    },
    "failover": {
      "prompt": "Der primäre Endpunkt wird nun als beeinträchtigt gemeldet. Was sollte die für die Änderung verantwortliche Person den Nutzenden zur Failover-Dauer mitteilen?",
      "choices": [
        {
          "label": "Neue DNS-Antworten können den gesunden Alternativendpunkt bevorzugen, während zwischengespeicherte Antworten und bestehende Sitzungen bestehen bleiben können.",
          "verdict": "best",
          "outcome": "Der Wartungsplan berücksichtigt Resolver-Caches und aktive Verbindungen.",
          "explain": "Die DNS-Auswahl wirkt sich auf spätere Auflösungen und Verbindungen aus, nicht auf eine bestehende Sitzung."
        },
        {
          "label": "Jede aktive TCP-Sitzung wird sofort auf die Sicherung verschoben.",
          "verdict": "avoid",
          "outcome": "Der Plan verspricht eine Paketverschiebung, die DNS nicht ausführt.",
          "explain": "Traffic Manager liegt nicht im Paketpfad."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- Traffic Manager als Reverseproxy behandeln. Der Dienst gibt DNS-Antworten zurück. Clients verbinden sich direkt mit den Endpunkten.
- Erwarten, dass gewichtetes Routing jede Anforderung steuert. DNS-Caching und persistente Sitzungen beeinflussen die beobachteten Anteile.
- HTTPS-Überwachung als Zertifikatsvalidierung verwenden. Microsoft dokumentiert, dass die Probe das Vorhandensein eines Zertifikats prüft, nicht dessen Gültigkeit.
- Annehmen, dass DNS-Failover aktive Verbindungen verschiebt. Es beeinflusst die Endpunktauswahl für spätere DNS-Abfragen und Verbindungen.
- Gateway Load Balancer zur allgemeinen regionalen Verteilung statt zum transparenten Einfügen einer NVA auswählen.
- Eine Richtung an einer zustandsbehafteten Appliance vorbeileiten. Überprüfen Sie die symmetrische Flussverarbeitung und die Applianceintegrität, bevor Sie die Verkettung in Produktion einsetzen.
:::

:::exam-lens Prüfungsschwerpunkte
- DNS-basierte Endpunktauswahl von Paketvermittlung und Layer-4-Verteilung unterscheiden.
- Priority, weighted, performance, geographic, multivalue und subnet dem jeweiligen Bedarf zuordnen.
- Bei der Beschreibung des Failovers die Endpunktüberwachung und das DNS-Caching berücksichtigen.
- Gateway Load Balancer als transparenten Einfügedienst für NVAs von Drittanbietern erkennen.
- Bei einem Gateway-Load-Balancer-Entwurf die Überlegungen zu Appliance-Symmetrie und VXLAN-Tunnel berücksichtigen.
:::

## Zusammenfassung

- Traffic Manager entscheidet, welcher Endpunkt in DNS-Antworten erscheint.
- Ein Profil hat eine Routingmethode. Verschachtelte Profile ermöglichen zusammengesetztes Verhalten.
- Integritätsüberwachung und DNS-Caching beeinflussen Failover-Zeitpunkt und beobachtete Verteilung.
- Gateway Load Balancer verkettet unterstützte Appliances im Datenverkehrspfad.
- Zustandsbehaftete Inspektion erfordert symmetrische Datenflüsse und eine tunnelgerechte Appliance-Konfiguration.
- Wählen Sie den Dienst anhand des Entscheidungspunkts aus: DNS, Layer 4, HTTP oder Inline-Appliance-Pfad.
