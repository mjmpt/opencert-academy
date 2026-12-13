---
id: az700-l-delivery-2
exam: az-700
lang: de
title: Application Gateway-Listener, -Pools, -Probes und Routingregeln erstellen
summary: Clientseitige Listener über einfache oder pfadbasierte Regeln mit HTTP-Einstellungen
  und gesunden Backend-Pools verbinden und dabei Skalierung und Probe-Design sorgfältig
  planen.
---

## Szenario

Ein regionales Versicherungsportal verlagert seine Kundenseite und die Claims-API hinter ein Application Gateway. Der öffentliche Hostname soll die Website bereitstellen, `/claims/*` soll einen separaten API-Pool erreichen und fehlerhafte Instanzen dürfen keine neuen Anforderungen mehr erhalten. Bei einer Kapazitätsprüfung wird außerdem gefragt, ob die Größe manuell mit einer festen Instanzzahl festgelegt werden soll oder ob das Gateway bei Änderungen des Claims-Volumens automatisch skalieren soll.

## Was Sie wissen müssen

### Application Gateway ist ein HTTP-fähiger Einstiegspunkt

Application Gateway arbeitet für HTTP- und HTTPS-Datenverkehr auf der Anwendungsebene. Es nimmt eine Clientverbindung an einer Frontend-IP-Adresse und einem Listener an, wertet die Anforderungsroutingregel aus und leitet die Anforderung mithilfe der Backend-Einstellungen an einen Backend-Pool weiter. Es kann einen Pool allein anhand des Listeners auswählen oder beim pfadbasierten Routing anhand des URL-Pfads der Anforderung. Anders als Azure Load Balancer versteht das Gateway HTTP-Host- und Pfadinformationen. Es ist regional, daher benötigt eine globale Architektur mit mehreren Regionen eine zusätzliche globale Routingebene.

Der Anforderungspfad lässt sich so beschreiben: Client, Frontend-IP-Adresse, Listener, Routingregel, Backend-Pool, Backend-Einstellung und Backendserver. Integritätsprobes bestimmen, welche Server infrage kommen. Eine Abweichung an irgendeiner Stelle kann als allgemeiner Gateway-Fehler erscheinen. Beispielsweise akzeptiert ein Listener möglicherweise den erwarteten Hostnamen, während die Backend-Einstellung einen anderen Hostheader sendet. Dadurch kann die Anwendung die Anforderung ablehnen. Diagnostizieren Sie jeden Abschnitt, statt den Backend-Pool blind zu ändern.

### Listener und Regeln

Ein Listener bindet die Frontend-IP-Adresse, den Port und das Protokoll sowie bei hostbasierten Listenern einen Hostnamen. Ein einfacher Listener akzeptiert Datenverkehr, ohne einen bestimmten Hostnamen abzugleichen. Ein Multi-Site-Listener unterstützt hostbasierte Websites auf gemeinsam genutzten Frontend-Adressen und Ports. HTTPS-Listener binden außerdem ein Zertifikat für die TLS-Terminierung ein. Stellen Sie sicher, dass DNS den vorgesehenen Hostnamen zur Gateway-Frontend-Adresse auflöst und dass die Zertifikatsnamen den von Clients übermittelten Hostnamen abdecken.

Eine einfache Routingregel sendet alle Anforderungen, die ihrem Listener zugeordnet sind, an einen Backend-Pool. Eine pfadbasierte Regel ordnet URL-Pfadmuster verschiedenen Pools zu, beispielsweise `/claims/*` einer API und `/` einer Webebene. Beim Pfadabgleich wird der URL-Pfad und nicht die Abfrageparameter verwendet. Regelpriorität und Listenerabgleich sollten so geplant werden, dass ein allgemeiner Listener oder Pfad keinen Datenverkehr erfasst, der für eine spezifischere Route vorgesehen ist. Umleitungen und Umschreibungen sind separate Aktionen mit jeweils eigener Konfiguration.

### Backend-Pools, Einstellungen und Probes

Backend-Pools geben Ziele wie virtuelle Computer, Skalierungsgruppen oder unterstützte Dienstendpunkte an. Backend-Einstellungen beschreiben, wie Application Gateway eine Verbindung zu diesen Zielen herstellt. Dazu gehören Protokoll, Port, Verhalten der cookiebasierten Affinität, Verbindungsabbau, Anforderungszeitlimit und Verhalten des Hostnamens. Ein Backend kann auf Transportebene gesund sein, während die Anwendung einen Fehler zurückgibt. Verwenden Sie daher eine benutzerdefinierte Probe, wenn die Standardprüfung die Betriebsbereitschaft nicht abbildet.

Die Standardprobe verwendet den Port und das voreingestellte Verhalten, die den Backend-Einstellungen zugeordnet sind. Mit einer benutzerdefinierten Probe können Sie Protokoll, Pfad, Host, Intervall, Zeitlimit, Schwellenwert für den Fehlerstatus und den akzeptierten Statusbereich festlegen. Der Pfad sollte eine Antwort zurückgeben, die bedeutet, dass der Server für die weitergeleitete Workload bereit ist. Wenn die Anwendung mehrere Websites hostet, sollte der Probe-Host so festgelegt werden, dass die vorgesehene Website antwortet. Application Gateway sendet keinen Datenverkehr mehr an einen Server, den es als fehlerhaft einstuft, und nimmt den Datenverkehr wieder auf, sobald die Probes den Server erneut als gesund erkennen.

### Kapazitätsoptionen

Bei manueller Kapazität wird eine Instanzanzahl festgelegt. Das ermöglicht einen festen, geplanten Ressourcenbedarf, aber das Team muss den Spitzenbedarf einschätzen und skalieren, bevor der Datenverkehr zunimmt. Autoskalierung passt die Instanzkapazität innerhalb der konfigurierten Mindest- und Höchstwerte an. Dadurch muss nicht jeder Verkehrsspitzenwert vorhergesagt werden, aber das Subnetz benötigt weiterhin genügend Adresskapazität und die Skalierung benötigt Zeit. Zonenunterstützung, regionale Verfügbarkeit, Gateway-SKU und Kapazitätseinstellungen müssen gemeinsam geprüft werden. Autoskalierung ersetzt weder die Kapazitätsplanung noch die Skalierung des Backends.

| Designoption | Geeignet, wenn | Betriebliche Herausforderung |
| --- | --- | --- |
| Einfacher Listener und einfache Regel | Eine Website und ein Backend-Verhalten vorhanden sind | Alle Anforderungen verwenden den zugeordneten Pool und dessen Einstellungen |
| Multi-Site-Listener | Mehrere Hostnamen ein Frontend gemeinsam nutzen | Hostabgleich und Zertifikatsnamen müssen übereinstimmen |
| Pfadbasiertes Routing | Ein Hostname mehrere Anwendungsebenen bereitstellt | Muster dürfen sich nicht unerwartet überschneiden |
| Standardprobe | Das Backend die erwartete Standardantwort verwendet | Bildet möglicherweise die Betriebsbereitschaft der Anwendung nicht ab |
| Benutzerdefinierte Probe | Host, Pfad oder Antwortverhalten gesteuert werden müssen | Netzwerkregeln müssen Probe-Datenverkehr zulassen |
| Manuelle Kapazität | Der Bedarf stabil und bewusst festgelegt ist | Betreiber sind für Skalierungsänderungen und Reserven zuständig |
| Autoskalierung | Der Bedarf schwankt und eine begrenzte Elastizität erforderlich ist | Subnetzressourcen und Skalierungsgrenzen begrenzen das Wachstum weiterhin |

## So funktioniert es in der Praxis

Das Portal verwendet `portal.fabrikam.example` für die Kundenseite und `api.fabrikam.example` für Claims. Beide werden zu einem öffentlichen Frontend aufgelöst, aber das Team wählt hostbasierte Listener, da sich Zertifikate und Anforderungsverhalten unterscheiden. Der Portal-Listener leitet `/claims/*` an `pool-claims` weiter. Andere Portalpfade gehen an `pool-web`. Der API-Hostname verwendet einen separaten Listener und eine einfache Regel zu `pool-claims`.

Der Claims-Dienst lauscht auf HTTPS 443 und benötigt den ursprünglichen Hostnamen. Die Backend-Einstellung verwendet HTTPS und konfiguriert das korrekte Hostverhalten. Das Team installiert die vom Backend erwartete Zertifikatskette und überprüft, ob das Gateway die Poolziele auflösen kann. Eine benutzerdefinierte Probe fordert `/ready` mit dem Claims-Hostnamen an. Sie akzeptiert nur den dokumentierten Bereich gesunder Antworten für den Dienst, und die Regeln des Backend-Subnetzes erlauben Datenverkehr aus dem Application-Gateway-Subnetz.

Das Konfigurationsmodell sieht folgendermaßen aus:

```text
frontend:      public IP, TCP 443
listener:      HTTPS, host api.fabrikam.example, certificate api-cert
rule:          basic, listener api-listener
backend pool:  pool-claims, claims service instances
backend:       HTTPS 443, host api.fabrikam.example
probe:         HTTPS /ready, host api.fabrikam.example
```

Dies ist ein Prüfdiagramm und kein bereitstellbares CLI-Transkript. Bevor die Livekonfiguration des Gateways geändert wird, bestätigt der Techniker im Portal oder in der Bereitstellungsvorlage den Listener-Hostnamen, den Frontend-Port, die Zertifikatbindung, das Backend-Protokoll, den Probe-Host und die Poolmitgliedschaft. Anschließend testet er von einem externen Client aus und prüft den Backend-Integritätsstatus in der Überwachungsansicht des Gateways. Ein Fehler beim TLS-Handshake deutet auf die Zertifikat- oder Protokollkonfiguration des Listeners hin. Wenn der Listener gesund ist, aber alle Backends als fehlerhaft angezeigt werden, kommen Probe-Pfad, Host, Port, Zertifikat, Namensauflösung oder Netzwerkzugriff infrage.

Für die Webebene ist der Bedarf an Wochentagen vorhersehbar, während der Claims-Datenverkehr nach größeren Wetterereignissen stark ansteigt. Das Team entscheidet sich für Autoskalierung innerhalb eines überprüften Mindest- und Höchstwerts, statt eine feste Anzahl anhand des Durchschnitts festzulegen. Es reserviert im Subnetz genügend Kapazität für den maximalen Ressourcenbedarf des Gateways und überprüft, ob das Backend mit einer kompatiblen Rate skalieren kann. Ein Lasttest validiert die vollständige Route und erfasst Latenz, Anzahl gesunder Backends und Skalierungsverhalten.

Für die Bereitstellung fügt das Team parallel zur vorhandenen Route einen neuen Listener und eine neue Regel hinzu. Nachdem der neue Hostname die Zertifikats- und Integritätsprüfungen bestanden hat, wird DNS während des genehmigten Zeitfensters geändert. Beim Rollback wird DNS auf den vorhandenen Endpunkt zurückgesetzt. Die neue Regel wird erst nach Prüfung der Verbindungen und Protokolle entfernt. Änderungen an Backend-Einstellungen, die von alten und neuen Regeln gemeinsam genutzt werden, werden während der Umstellung vermieden, da sie beide Pfade beeinflussen könnten.

## Häufige Fehler

- Load Balancer verwenden, obwohl die Anforderung von HTTP-Host oder URL-Pfad abhängt.
- Einen Listener erstellen, ohne zu prüfen, ob DNS und Zertifikat-Hostname übereinstimmen.
- Annehmen, ein Mitglied des Backend-Pools sei gesund, weil sein virtueller Computer läuft.
- Die Stammseite prüfen, obwohl das Backend einen Hostheader oder einen Bereitschaftspfad benötigt.
- Zulassen, dass ein allgemeines Pfadmuster eine spezifischere Anwendungsroute überlagert.
- Autoskalierung aktivieren, ohne über genügend Subnetzadressen oder Backend-Kapazität zu verfügen.

## Prüfungsschwerpunkte

- Den Zusammenhang zwischen Frontend, Listener, Routingregel, Backend-Einstellungen, Pool und Probe nachvollziehen.
- Zwischen einfachen und Multi-Site-Listenern sowie zwischen einfachem und pfadbasiertem Routing wählen.
- Fehlerhafte Backends durch Prüfen von Probe-Protokoll, Host, Port, Pfad und Netzwerkzugriff diagnostizieren.
- Manuelle Instanzanzahl und Autoskalierung unter Berücksichtigung von Kapazitäts- und Subnetzbeschränkungen vergleichen.
- Die regionalen Aufgaben von Application Gateway von der globalen Auswahl des Datenverkehrs unterscheiden.

## Zusammenfassung

- Application Gateway leitet HTTP- und HTTPS-Anforderungen mithilfe von Listenern und Routingregeln weiter.
- Ein Listener gleicht Frontend-Datenverkehr ab, während eine Regel das Backend-Verhalten auswählt.
- Pfadbasierte Regeln wählen Pools anhand des URL-Pfads und nicht der Abfragezeichenfolge aus.
- Backend-Einstellungen und Probes müssen dem tatsächlichen Antwortverhalten der Anwendung entsprechen.
- Sowohl manuelle Kapazität als auch Autoskalierung erfordern Reserven und Subnetzplanung.
- Beheben Sie Fehler in der Anforderungskette, indem Sie jeweils eine Komponente prüfen.
