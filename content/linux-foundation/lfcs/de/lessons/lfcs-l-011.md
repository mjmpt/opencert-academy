---
exam: lfcs
lang: de
id: lfcs-l-011
title: Netzwerkstatus von der Schnittstelle bis zum Nachbarn verfolgen
summary: Mit Live-Ereignisüberwachung sowie gezielten Prüfungen von Schnittstelle, Route und Nachbar intermittierende Linux-Netzwerkausfälle
  eingrenzen.
---

## Szenario

Ein regionales Lager meldet, dass ein Linux-Bestandsserver zeitweise für jeweils einige Sekunden den Zugriff auf ein Subnetz verliert. Die Verbindung bleibt aktiv, und ein manueller erneuter Versuch ist oft erfolgreich. Die Bereitschaftsadministration muss den sich ändernden Netzwerkstatus des Kernels erfassen und feststellen, ob die Ursache bei der Schnittstelle, der Nachbarauflösung oder der Routenauswahl liegt.

## Was Sie wissen müssen

### Erstellen Sie ein mehrschichtiges Bild, bevor Sie etwas ändern

Die Netzwerkfehlerbehebung ist zuverlässiger, wenn jede Beobachtung eine Frage beantwortet. Beginnen Sie mit dem Verbindungs- und Adressstatus, prüfen Sie dann die Route, die der Kernel verwenden würde, und anschließend die Nachbarauflösung auf dem direkt verbundenen Link. Testen Sie zuletzt den Remotedienst und prüfen Sie Paket- oder Socket-Daten, falls die vorherigen Schichten korrekt erscheinen. Ein erfolgreicher Ping an ein Gateway beweist nicht, dass ein Anwendungsport erreichbar ist. Eine fehlgeschlagene Namensauflösung beweist nicht, dass der IP-Pfad unterbrochen ist.

Der Befehl `ip` stellt Netzwerkobjekte des Kernels bereit. `ip -details link show dev ens192` meldet Link-Flags und Gerätedetails. `ip address show dev ens192` zeigt zugewiesene Adressen und deren Gültigkeitsbereich. `ip route get 192.0.2.44` fragt den Kernel nach der Route zu einem Ziel und gibt dabei auch das ausgewählte Ausgabegerät und die Quelladresse an. Das ist hilfreicher, als eine Routingtabelle zu lesen, ohne Richtlinienregeln oder das konkrete Ziel zu berücksichtigen.

### Beobachten Sie Änderungen in Echtzeit

`ip monitor` lauscht auf Netlink-Ereignisse für Routen. Es kann Änderungen an Links, Adressen, Routen, Nachbarn und anderen Objekten melden. Das ist bei intermittierenden Problemen hilfreich, die verschwinden, bevor eine einmalige Abfrage mit `ip addr` oder `ip route` ausgeführt werden kann. Verwenden Sie eine gezielte Objektliste oder einen Gerätefilter, um irrelevante Ereignisse zu begrenzen. `ip -ts monitor link address route neigh dev ens192` ergänzt kompakte Zeitstempel und beschränkt die Ausgabe auf relevante Statusinformationen einer Schnittstelle.

Die Überwachung meldet Änderungen. Sie ist keine kontinuierliche Zustandsprüfung und erklärt nicht, warum eine andere Komponente den Status geändert hat. Ergänzen Sie sie durch Protokolle des Netzwerkmanagers oder des Dienstes, der für die Konfiguration zuständig ist. Starten Sie die Erfassung, bevor Sie das Symptom reproduzieren. Notieren Sie Uhrzeit, Ziel, Schnittstelle und die Aktion der Arbeitslast. Zeigt der Ereignisstrom zum Fehlerzeitpunkt eine gelöschte Route, untersuchen Sie die Konfigurationszuständigkeit und die Protokolle, statt die Route wiederholt von Hand hinzuzufügen.

### Interpretieren Sie den Nachbarstatus sorgfältig

Bei IPv4 wird die Nachbartabelle üblicherweise ARP-Tabelle genannt. Sie ordnet Protokolladressen Link-Layer-Adressen von Hosts zu, die denselben Link verwenden. IPv6 nutzt Neighbor Discovery für die entsprechende Auflösung im lokalen Link. `ip neigh show dev ens192` listet Einträge für eine Schnittstelle auf. Status wie `REACHABLE`, `STALE`, `INCOMPLETE` und `FAILED` beschreiben die Auflösung und Erreichbarkeitsprüfung, nicht den Zustand der Anwendung von Ende zu Ende.

Ein Eintrag mit dem Status `INCOMPLETE` bedeutet, dass die Auflösung noch nicht abgeschlossen ist. `FAILED` zeigt an, dass die Nachbarprüfung ihre Sendeversuche ohne Erfolg ausgeschöpft hat. Ein Eintrag mit dem Status `STALE` bleibt eine verwendbare, aber als verdächtig eingestufte zwischengespeicherte Zuordnung, bis Datenverkehr eine Prüfung auslöst. Leeren Sie die gesamte Nachbartabelle nicht als ersten Diagnoseschritt. Durch das Leeren gehen nützliche Daten verloren, und es kann eine Vielzahl neuer Adressauflösungen ausgelöst werden. Erfassen Sie zuerst den aktuellen Eintrag, die unabhängig bekannte MAC-Adresse des Ziels sowie etwaige Ereignisse am Switch oder Hypervisor.

### Trennen Sie Pfadauswahl und Paketzustellung

Die Routenabfrage gibt an, wohin der Kernel ein Paket senden will. `ip route get 192.0.2.44` kann eine unerwartete Quelladresse, Schnittstelle oder einen unerwarteten nächsten Hop aufzeigen. Die Routingtabelle selbst lässt sich mit `ip route show` und für IPv6 mit `ip -6 route show` prüfen. Eine korrekte Route ist notwendig, bestätigt aber nicht, dass Frames einen Switch, eine Firewall, einen Tunnel oder den Remotehost durchlaufen.

Verweist eine Route auf ein Gateway im lokalen Ethernet, prüfen Sie den Nachbareintrag dieses Gateways. Verweist sie durch einen Tunnel, untersuchen Sie das Tunnelgerät und den Status seines Peers mit den Werkzeugen der jeweiligen Implementierung. Ein Ziel außerhalb des lokalen Subnetzes hat üblicherweise einen Nachbareintrag für den Router des nächsten Hops, nicht für den endgültigen Remotehost. Diese Unterscheidung verhindert eine häufige Fehldiagnose: die MAC-Adresse des Remoteservers in einem gerouteten Netzwerk zu suchen.

| Beobachtung | Was dadurch festgestellt wird | Nächste sinnvolle Prüfung |
|---|---|---|
| Der Link meldet `UP` und `LOWER_UP` | Die Schnittstelle und die darunterliegende Schicht melden ein Trägersignal | Adressstatus, Zähler und Ereignisse am Switch-Port |
| Die Routenabfrage wählt ein unerwartetes Gerät aus | Die Pfadauswahl des Kernels weicht vom vorgesehenen Pfad ab | Richtlinienregeln, Routenmetriken und Manager-Konfiguration |
| Der Nachbareintrag hat den Status `FAILED` | Die Auflösung im lokalen Link hat den Nachbarn nicht bestätigt | VLAN, Peer-Adresse, doppelte Adresse und L2-Pfad |
| Route und Nachbar sehen plausibel aus, TCP schlägt fehl | Lokale Pfadauswahl und Auflösung des nächsten Hops erscheinen plausibel | Firewall-Zähler, Paketerfassung, Listener und Rückroute |

## So funktioniert es in der Praxis

Angenommen, der Bestandsserver verwendet `ens192`, hat die Adresse `198.51.100.18/24` und erreicht eine API unter `192.0.2.44` über das Gateway `198.51.100.1`. Laut Meldung treten die Ausfälle während einer nächtlichen Synchronisierung auf. Erfassen Sie den Status, bevor Sie die Synchronisierung starten:

```sh
ip -ts monitor link address route neigh dev ens192
```

Speichern Sie in einem zweiten Terminal eine Baseline im Ticket:

```sh
ip -details link show dev ens192
ip address show dev ens192
ip route get 192.0.2.44
ip neigh show dev ens192
```

Angenommen, die Routenabfrage meldet `via 198.51.100.1 dev ens192 src 198.51.100.18`, aber der Nachbareintrag für `198.51.100.1` wechselt während des Vorfalls von `STALE` zu `FAILED`. Das deutet auf ein Problem bei der Auflösung des lokalen nächsten Hops hin. Daraus allein geht nicht hervor, ob die Ursache eine VLAN-Änderung am Switch, ein Ausfall des Gateways oder eine Filterregel auf dem Host ist. Vergleichen Sie die Zeitstempel mit der Switch-Telemetrie und dem Status des Gateways. Fügen Sie keinen permanenten Nachbareintrag als Behelfslösung hinzu, sofern dies nicht ausdrücklich vom Netzwerkdesign verlangt wird.

Bleibt der Nachbar erreichbar, während die Routenabfrage eine andere Schnittstelle als erwartet auswählt, prüfen Sie die Routenrichtlinien:

```sh
ip rule show
ip route show table all
ip -6 route show
```

Diese Befehle dienen der Beobachtung. Verwaltet ein Konfigurationsmanager die Routen, korrigieren Sie die Quellkonfiguration über den üblichen Änderungsprozess. Ein temporäres `ip route add` kann den Dienst wiederherstellen, aber beim Neustart verloren gehen oder mit diesem Manager in Konflikt geraten. Dokumentieren Sie eine temporäre Route getrennt von der dauerhaften Korrektur.

Verwenden Sie für einen dienstspezifischen Test das tatsächliche Protokoll und den tatsächlichen Port. `getent ahosts api.example.test` testet die Namensauflösung über den konfigurierten Namensdienst des Systems. `curl --connect-timeout 3 https://api.example.test/health` testet gemeinsam die Namensauflösung, den TCP-Verbindungsaufbau, TLS und den HTTP-Endpunkt. Ein Fehlschlag muss dennoch diesen Schichten zugeordnet werden. `ss -tn state established` zeigt etablierte TCP-Sockets an. Es zeigt keine Pakete, die verworfen wurden, bevor ein Socket vorhanden ist. Ist eine Paketerfassung genehmigt, kann eine kurze Erfassung mit Filtern für Gateway und Dienstport zeigen, ob Anfragen gesendet werden und Antworten zurückkommen. Schützen Sie Erfassungen, da Nutzdaten vertrauliche Informationen enthalten können.

Halten Sie die Belege eng begrenzt und zeitlich eingeordnet. Erfassen Sie Zähler vor und nach der Synchronisierung mit `ip -s link show dev ens192`; die Zählernamen und ihre Aussagekraft hängen vom Treiber ab. Vergleichen Sie Änderungen, statt einen hohen Gesamtzähler als Beweis für den aktuellen Vorfall zu behandeln. Bewahren Sie die Befehlsausgabe, UTC-Zeitstempel und das genaue Ziel auf. Reproduzieren Sie den Fehler einmal, wenn dies sicher ist, und beenden Sie dann die Überwachung, damit kein unbegrenztes Terminalprotokoll entsteht.

## Häufige Fehler

- **`UP` als Beweis für eine funktionierende Verbindung behandeln.** Der Trägersignalstatus sagt wenig über Routing, Namensauflösung, Filterung oder die Remoteanwendung aus.
- **Nur den endgültigen Host mit ping testen.** ICMP kann gefiltert werden, und eine erfolgreiche Antwort testet weder den Anwendungsport noch das Anwendungsprotokoll.
- **Nachbarn leeren, bevor sie aufgezeichnet wurden.** Erfassen Sie zuerst Status und Zeitstempel, da beim Leeren Belege verloren gehen und sich das Netzwerkverhalten ändert.
- **Die Routingtabelle ohne Ziel lesen.** Verwenden Sie `ip route get` mit der tatsächlichen Adresse, um die ausgewählte Quelle und das Gerät zu sehen.
- **Annehmen, dass der Remotehost einen lokalen MAC-Eintrag hat.** Bei einem gerouteten Pfad wird der nächste Hop im lokalen Segment aufgelöst.
- **Eine manuelle Routenänderung vornehmen, obwohl ein Manager die Konfiguration verwaltet.** Korrigieren Sie die dauerhafte Quelle und dokumentieren Sie temporäre Wiederherstellungsmaßnahmen.

## Prüfungsschwerpunkte

- Verwenden Sie Beobachtungen mit `ip`, um Probleme mit Schnittstelle, Adresse, Route und Nachbar voneinander abzugrenzen.
- Überwachen Sie relevante Kernel-Ereignisse während eines intermittierenden Ausfalls und vergleichen Sie die Zeitstempel.
- Erklären Sie, was Nachbarstatus anzeigen und was sie nicht beweisen.
- Wählen Sie einen Test auf Protokollebene, der zum gemeldeten Dienst passt.

## Zusammenfassung

- Beginnen Sie mit der schreibgeschützten Statuserfassung auf den Ebenen Schnittstelle, Adresse, Route und Nachbar.
- `ip monitor` erfasst Statusänderungen, die bei einer einmaligen Abfrage übersehen werden können.
- Ein fehlgeschlagener Nachbareintrag weist auf die Auflösung im lokalen Link hin, aber nicht automatisch auf eine bestimmte Ursache.
- `ip route get` ermittelt den vom Kernel ausgewählten Pfad für ein bestimmtes Ziel.
- Vergleichen Sie den Kernelstatus mit Manager-Protokollen, Netzwerk-Telemetrie und dienstspezifischen Tests, bevor Sie die Konfiguration ändern.
