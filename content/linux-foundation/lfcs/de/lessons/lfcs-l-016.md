---
exam: lfcs
lang: de
id: lfcs-l-016
title: Einen Reverse-Proxy und Load Balancer vor Services platzieren
summary: Clientanfragen über einen Proxy leiten, auf Backends verteilen und Zustand sowie Anfrageverarbeitung überprüfen.
---

:::brief Shop hinter einem redundanten Zugang betreiben
Ein kleiner Onlinehändler hat zwei Anwendungsserver hinter einem öffentlichen Linux-Gateway. Während des Mittagsgeschäfts benötigen die Betreiber einen einzigen Client-Endpunkt, eine Möglichkeit, HTTP-Anfragen zu verteilen, und eine Möglichkeit, eine ausgefallene Anwendungsinstanz außer Betrieb zu nehmen. Der Administrator muss die Weiterleitung von Anfragen konfigurieren, ohne Backend-Ports direkt offenzulegen, und einen Reverse-Proxy von einem Router auf Netzwerkebene unterscheiden.
:::

## Reverse Proxy, Lastverteilung und Upstream-Zustand

### Der Proxy ist der Anwendungsendpunkt des Clients

Ein Reverse-Proxy nimmt eine Anfrage stellvertretend für eine Upstream-Anwendung entgegen. Der Client verbindet sich mit dem Proxy, und der Proxy baut eine separate Verbindung zu einem Backend auf. Das Backend kann in einem privaten Adressbereich verbleiben, dessen Firewall-Regeln nur Datenverkehr vom Proxy zulassen. So entsteht ein zentraler Kontrollpunkt für TLS-Terminierung, Zugriffsprotokollierung, Anfrageweiterleitung und Backend-Auswahl. Dadurch wird der Proxy allein nicht hochverfügbar. Fällt der einzelne Proxy-Host aus, verlieren Clients weiterhin den Zugangspunkt, sofern keine separate Verfügbarkeitslösung eingerichtet ist.

Der Proxy muss die Informationen erhalten, die die Anwendung benötigt. Bei HTTP-Anwendungen gehören dazu häufig der ursprüngliche Host und die Clientadresse. Proxy-Header sind Eingaben von einem Client, sofern der Proxy sie nicht ersetzt oder validiert. Das Backend sollte Weiterleitungsheader nur von bekannten Proxy-Adressen akzeptieren. Andernfalls kann ein Client eine falsche Quelladresse oder ein falsches Schema angeben. Richten Sie eine klare Vertrauensgrenze zwischen Proxy und Anwendung ein, statt einen Headernamen als Echtheitsnachweis zu behandeln.

### Load Balancing wählt zwischen Upstreams aus

Ein Load Balancer verteilt Anfragen oder Verbindungen auf mehrere Backends. Das HTTP-Upstream-Modul von nginx unterstützt standardmäßig Round-Robin sowie die Auswahl des Servers mit den wenigsten Verbindungen und IP-Hash-Verhalten. Round-Robin ist einfach, wenn Backends eine ähnliche Kapazität haben und Anfragen ähnlich lange dauern. Die Auswahl des Servers mit den wenigsten Verbindungen kann helfen, wenn Anfragen unterschiedlich lange offen bleiben. IP-Hash kann eine gewisse Client-Affinität bieten, ersetzt aber keine gemeinsam genutzten Sitzungen oder die Zustandsverwaltung auf Anwendungsebene.

Load Balancing verbessert den Service nur, wenn die Anwendung sicher auf mehreren Instanzen laufen kann. Eine lokale Sitzungsdatei auf einem Backend kann dazu führen, dass eine spätere Anfrage fehlschlägt, wenn sie einen anderen Server erreicht. Gemeinsamer Sitzungsspeicher, ein zustandsloses Anwendungsdesign oder ein gezieltes Affinitätsschema können Abhilfe schaffen. Auch Änderungen am Datenbankschema und Hintergrundjobs müssen koordiniert werden. Der Proxy kann nicht sicherstellen, dass inkompatible Anwendungsversionen gemeinsam ausgeführt werden können.

Eine einfache nginx-Konfiguration definiert einen benannten Upstream und leitet einen Standortpfad dorthin weiter. Wenn keine alternative Methode konfiguriert ist, verteilt nginx Anfragen per Round-Robin. Das Proxy-Modul leitet Anfragen an einen anderen Server weiter, während die Upstream-Konfiguration die Backend-Gruppe bestimmt. Halten Sie Weiterleitungsregeln eng gefasst, damit ein Standortpfad nicht versehentlich einen Administrationspfad offenlegt oder statische Ressourcen an den falschen Service sendet.

### Ein offener Port allein bedeutet nicht, dass der Dienst gesund ist

Integritätsprüfungen helfen einem Load Balancer zu entscheiden, ob ein Backend Datenverkehr erhalten soll. Eine TCP-Prüfung stellt eine Verbindung her und bestätigt, dass ein Port Verbindungen annimmt. Sie bestätigt nicht, dass die Anwendung eine gültige Anfrage verarbeiten oder ihre Datenbank erreichen kann. Eine HTTP-Prüfung kann einen Antwortstatus oder Inhalt auswerten, aber ihr Endpunkt muss die Bereitschaft zutreffend abbilden. Ein oberflächlicher Integritätsendpunkt kann Erfolg melden, obwohl eine kritische Abhängigkeit nicht verfügbar ist. Ein aufwendiger Endpunkt kann unnötige Last auf dem Backend verursachen.

Aktive Prüfungen testen Server regelmäßig; passive Prüfungen beobachten Fehler im echten Datenverkehr. Wenn Fehler- und Erfolgsschwellen konfiguriert sind, kann ein Backend nach einer Prüfungsfolge aus dem Verkehr genommen und später wieder zugelassen werden. Passen Sie die Prüfungen an Antwortzeit und Fehlerverhalten des Service an. Zu empfindliche Schwellen können zu ständigem Wechsel führen, während langsame Prüfungen einen defekten Server im Pool belassen können. Prüfen Sie die genauen Funktionen und Standardwerte der gewählten Proxy-Version, bevor Sie sich darauf verlassen.

| Entwurfsentscheidung | Nützlich, wenn | Einzuplanende Einschränkung |
|---|---|---|
| Reverse-Proxy | Backend-Adressen verborgen und HTTP-Verarbeitung zentralisiert werden sollen | Der Proxy wird zu einem kritischen Zugangspunkt |
| Round-Robin | Backends ähnlich leistungsfähig sind und Anfragen ungefähr gleich viel Aufwand verursachen | Berücksichtigt die aktuelle aktive Auslastung nicht |
| Wenigste Verbindungen | Anfragen unterschiedlich lange dauern | Die Anzahl der Verbindungen entspricht nicht unbedingt der CPU- oder Anwendungslast |
| IP-Hash | Ein Service einfache Client-Affinität benötigt | Wechselnde Clientadressen und ungleichmäßige Verteilung können Probleme verursachen |
| TCP-Integritätsprüfung | Bestätigt werden soll, dass ein Backend-Port Verbindungen annimmt | Die Anwendung kann trotzdem außerstande sein, Anfragen korrekt zu verarbeiten |
| HTTP-Integritätsprüfung | Ein Anwendungsendpunkt validiert werden soll | Endpunkt und Schwellenwerte müssen die tatsächliche Bereitschaft abbilden |

## nginx-Konfiguration und Backend-Pfad prüfen

Die Services des Händlers lauschen auf `10.20.4.21:8080` und `10.20.4.22:8080`. Der Proxy hat eine öffentliche Schnittstelle und eine private Schnittstelle im Backend-Subnetz. Die Firewall lässt Clientdatenverkehr zum Proxy zu und erlaubt Backend-Datenverkehr ausschließlich vom Proxy-Host. In diesem Beispiel enthält die Proxy-Konfiguration eine Upstream-Gruppe und einen Weiterleitungsstandort.

```nginx
http {
    upstream shop_app {
        server 10.20.4.21:8080;
        server 10.20.4.22:8080;
    }

    server {
        listen 80;
        server_name shop.example.test;

        location / {
            proxy_pass http://shop_app;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
        }
    }
}
```

Der Beispielhostname ist für Dokumentationszwecke reserviert. Ersetzen Sie ihn nur in der autorisierten Umgebung durch den tatsächlichen Namen des Service.

Führen Sie vor dem Neuladen den Konfigurationstestbefehl des Proxy aus, prüfen Sie die Serviceprotokolle und bewahren Sie die zuvor bekannte funktionierende Konfiguration auf. Senden Sie eine Anfrage über den öffentlichen Namen und prüfen Sie die Antwort sowie das Zugriffsprotokoll. Testen Sie anschließend jedes Backend über den kontrollierten Pfad des Proxy. Eine direkte Backend-Anfrage durch einen Administrator kann helfen, die Anwendung einzugrenzen, beweist aber nicht, dass Proxy-Route, Header, TLS oder Client-DNS korrekt sind.

Verwenden Sie für die Verfügbarkeit den dokumentierten Integritätsprüfungsmechanismus des Proxy und einen Bereitschaftsendpunkt, für den das Anwendungsteam verantwortlich ist. Eine Prüfung sollte beispielsweise fehlschlagen, wenn die Anwendung den wesentlichen Vorgang nicht ausführen kann, den der Endpunkt abbildet. Setzen Sie ICMP-Erreichbarkeit nicht mit HTTP-Bereitschaft gleich. Beobachten Sie nach Aktivierung der Prüfungen den Backend-Status und testen Sie während einer Laborübung oder eines genehmigten Zeitfensters mit einem absichtlich gestoppten Backend. Bestätigen Sie, dass sich bestehende Anfragen erwartungsgemäß verhalten und neue Anfragen weiterhin über den verbleibenden Server laufen.

Behandeln Sie den Proxy-Host als Sicherheitsgrenze. Beschränken Sie den administrativen Zugriff, halten Sie Backend-Listener von öffentlichen Schnittstellen fern und protokollieren Sie genügend Kontext, um eine Clientanfrage mit einer Upstream-Antwort abzugleichen. Vermeiden Sie es, Anmeldedaten oder vertrauliche Anfrageinhalte zu protokollieren. Überwachen Sie Verbindungsfehler, Antwortcodes, Backend-Latenz und Ressourcennutzung. Wenn CPU, Verbindungen, Dateideskriptoren oder Bandbreite des Proxy ausgelastet sind, behebt das Hinzufügen von Anwendungsservern den Engpass nicht.

### Eine fehlgeschlagene Anfrage systematisch zurückverfolgen

Wenn ein Benutzer eine Zeitüberschreitung meldet, testen Sie jeden Abschnitt der Reihe nach. Lösen Sie den Servicenamen aus einem Clientnetzwerk auf und bestätigen Sie, dass er die vorgesehene Proxy-Adresse zurückgibt. Testen Sie den Proxy-Listener von diesem Client aus. Prüfen Sie auf dem Proxy-Host den Service-Status und die offenen Sockets und sehen Sie dann die Zugriffs- und Fehlerprotokolle zum Zeitpunkt der Anfrage durch. Status- und Upstream-Zeitfelder können je nach Protokollformat die Fehlerquelle auf den Proxy oder das Backend eingrenzen.

Prüfen Sie anschließend den privaten Pfad vom Proxy zu jedem Backend. Bestätigen Sie Route, Firewall-Entscheidung, Listener-Adresse und Anwendungsantwort. Ein Service, der nur an `127.0.0.1` gebunden ist, kann keine Verbindung von einem separaten Proxy-Host annehmen. Testen Sie den genauen Backend-Port vom Proxy aus.

Wenn ein Backend ausfällt, während das andere funktioniert, vergleichen Sie Anwendungsversionen, Konfiguration, Zertifikate und den Zugriff auf Abhängigkeiten. Fallen beide aus, liegt möglicherweise ein gemeinsames Problem vor, etwa ein Proxy-Konfigurationsfehler, eine DNS-Auflösung auf dem Proxy oder ein gemeinsamer Datenbankausfall. Bewahren Sie Zeitstempel und Anfragekennungen auf, damit das Anwendungsteam die Protokolle abgleichen kann. Wiederholen Sie zustandsändernde Anfragen nicht wiederholt, denn eine Client-Zeitüberschreitung beweist nicht, dass das Backend den Vorgang nicht abgeschlossen hat.

Das nginx-Upstream-Modul dokumentiert die passive Behandlung fehlgeschlagener Kommunikation mit `max_fails` und `fail_timeout`. Bei zwei Upstream-Servern setzt `max_fails=3 fail_timeout=30s` die Schwelle auf drei Fehler in 30 Sekunden. Nach Erreichen der Schwelle gilt der Server 30 Sekunden als nicht verfügbar. Die Next-Upstream-Einstellungen legen fest, welche Fehler gezählt werden. Der obige Block zeigt den `http`-Teil einer größeren nginx-Konfiguration und muss in diesen Kontext integriert werden. Verwende für `nginx -t` die vollständige Konfiguration und prüfe die Bereitschaft mit einem dokumentierten Anwendungsendpunkt zusätzlich zum passiven Status.

```console
$ sudo nginx -t
```

## Fehlerhafte Zustandsnachweise und Proxy-Grenzen

- **Weiterleitung an eine öffentliche Backend-Adresse.** Verwenden Sie einen kontrollierten privaten Pfad und Firewall-Regeln, die den Backend-Zugriff beschränken.
- **Annahme, der Proxy validiere jeden Weiterleitungsheader.** Ersetzen Sie Client-Metadaten oder vertrauen Sie ihnen nur an einer festgelegten Proxy-Grenze.
- **IP-Hash als dauerhaften Sitzungsspeicher verwenden.** Die Affinität über Clientadressen kann sich ändern; entwerfen Sie den Anwendungszustand ausdrücklich.
- **Nur prüfen, ob sich ein TCP-Port öffnen lässt.** Ergänzen Sie eine Bereitschaftsprüfung auf Anwendungsebene, wenn der Servicezustand von mehr als einem Listener abhängt.
- **Integritätsprüfungen zu aggressiv einstellen.** Stimmen Sie Intervalle und Schwellenwerte auf normale Latenz und Wiederherstellungsverhalten ab.
- **Ungeprüfte Konfiguration neu laden.** Führen Sie vor der Aktivierung die Syntaxprüfung aus und bewahren Sie einen Rücksetzungsweg auf.

:::exam-lens Proxy-Routing und Backend-Bereitschaft unterscheiden
- Eine Clientanfrage über einen Reverse-Proxy zu einem von mehreren Backend-Servern zurückverfolgen.
- Round-Robin, Auswahl der wenigsten Verbindungen und IP-Hash anhand der Anforderungen der Arbeitslast vergleichen.
- Erklären, was eine TCP- oder HTTP-Integritätsprüfung bestätigt und was sie nicht bestätigen kann.
- Proxy, Firewall, Backend-Listener, Header und Anwendung als getrennte Ebenen diagnostizieren.
:::

## Proxy- und Dienstprüfungen dokumentieren

- Ein Reverse-Proxy nimmt Anfragen für Backend-Services entgegen und leitet sie weiter.
- Ein Load Balancer wählt anhand einer konfigurierten Methode zwischen Upstream-Servern aus.
- Integritätsprüfungen bestimmen, ob ein Backend weiterhin Datenverkehr erhalten darf.
- Proxy-Header erfordern eine klare Vertrauensgrenze zwischen Clients, Proxy und Anwendung.
- Validieren Sie die Konfiguration und testen Sie den clientseitigen Pfad, bevor Sie eine Änderung abschließen.
