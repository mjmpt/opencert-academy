---
exam: lfcs
lang: de
id: lfcs-l-010
title: Systemzeit synchronisieren und Quelle überprüfen
summary: Den zugelassenen Zeitdienst des Hosts konfigurieren, nicht synchronisierte Quellen diagnostizieren und die Uhrzeitsynchronisierung
  von der Anzeige der Zeitzone unterscheiden.
---

:::brief Abweichende Audit-Zeitstempel
Ein regionales Logistikunternehmen meldet, dass die Audit-Zeitstempel eines Linux-Dateiservers um mehrere Minuten von einer vertrauenswürdigen Quelle abweichen. Das System verwendet chrony, aber möglicherweise hat eine kürzlich vorgenommene Firewall-Änderung dessen Zeitquellen blockiert. Sie müssen die Synchronisierung prüfen, den Zugriff auf eine zugelassene Quelle wiederherstellen und einen störenden Zeitsprung vermeiden, während aktive Aufträge ausgeführt werden.
:::

## Systemzeit, Zeitquellen und Synchronisierung

### Uhr, Zeitzone und Synchronisierung sind unterschiedliche Dinge

Die Systemuhr zeigt die aktuelle Uhrzeit des Hosts an. Die koordinierte Weltzeit (UTC) ist die gemeinsame Referenz für Zeitstempel an verschiedenen Orten. Eine Zeitzone steuert, wie die Ortszeit angezeigt und interpretiert wird. Ihre Änderung korrigiert keine Uhr, die abweicht. Protokolle und Anwendungen können je nach Konfiguration die Ortszeit oder UTC anzeigen. Vergleichen Sie daher zunächst normalisierte Zeitstempel und bestätigen Sie die Zeitzone des Hosts, bevor Sie einen Synchronisierungsfehler feststellen.

Das Network Time Protocol (NTP) ermöglicht einem Host, die Uhrzeit anhand konfigurierter Quellen zu ermitteln und seine Uhr anzupassen. Ein Daemon wie chronyd oder systemd-timesyncd führt die laufende Synchronisierung durch. `timedatectl` kann den Status der Zeitzone und der Zeitsynchronisierung anzeigen und auf Systemen mit systemd-timesyncd den Dienststatus darstellen. Der Befehl bedeutet nicht, dass jeder Linux-Rechner timesyncd verwendet. Prüfen Sie, welcher Dienst installiert und aktiv ist, bevor Sie etwas aktivieren oder konfigurieren.

Verwenden Sie einen Zeitdaemon als aktiven Dienst zur Steuerung der Systemuhr, sofern die Distribution keine ausdrücklich koordinierte Konfiguration dokumentiert. Zwei voneinander unabhängige Daemons können versuchen, dieselbe Uhr anzupassen. Das macht den Status unklar und Korrekturen unzuverlässig. Prüfen Sie je nach Distribution `systemctl status chronyd`, `systemctl status chrony` und `systemctl status systemd-timesyncd`. Dienstnamen unterscheiden sich. Paketnamen und Unit-Namen sind nicht überall identisch.

### Quellen und Status

Ein konfigurierter Server ist nicht zwangsläufig eine nutzbare Quelle. Der Host benötigt eine funktionierende Namensauflösung oder eine konfigurierte IP-Adresse, Netzwerkverbindung und durch Firewalls zugelassenen Datenverkehr. Prüfen Sie die Quellenliste und anschließend den Synchronisierungsstatus. Für chrony beschreibt `chronyc sources -v` die Quellen und deren Auswahlstatus. `*` kennzeichnet die aktuell beste Quelle; `+` kennzeichnet eine mit ihr kombinierte Quelle. `?` bedeutet üblicherweise, dass die Quelle derzeit nicht ausgewählt werden kann, häufig wegen unzureichender Messwerte oder Erreichbarkeit. Lesen Sie die vollständige Ausgabe, statt sich auf ein einzelnes Zeichen zu verlassen.

`chronyc tracking` meldet Informationen zur Systemnachführung, etwa die Referenzkennung, das Stratum, den letzten Offset und den Schaltsekundenstatus. „Nicht synchronisiert“ ist ein eindeutiges Zeichen dafür, dass der Daemon die Synchronisierung noch nicht hergestellt hat. `chronyc sourcestats` liefert Statistiken zu den Quellenmessungen. Diese Werkzeuge beantworten unterschiedliche Fragen: `sources` hilft dabei, festzustellen, welche Peers auswählbar sind, während `tracking` meldet, wie sich die lokale Uhr zur ausgewählten Referenz verhält.

Nutzer von systemd-timesyncd können `timedatectl timesync-status` und `timedatectl show-timesync` für menschenlesbare beziehungsweise maschinenlesbare Statusangaben ausführen. Diese Befehle gelten für systemd-timesyncd. Wenn chrony aktiv ist, verwenden Sie stattdessen die chrony-Werkzeuge für dessen Details. Eine leere timesyncd-Ausgabe ist kein Beweis dafür, dass der Host keinen Zeitdienst hat.

### Nachführen und sofortiges Verstellen

Eine Uhr kann allmählich korrigiert werden, indem sie beschleunigt oder verlangsamt wird. Dies wird Nachführen genannt. So werden sprunghafte Änderungen vermieden, bei großem Offset kann es jedoch einige Zeit dauern. Bei einer sofortigen Korrektur wird die Uhr vor- oder zurückgestellt. Ein solcher Sprung kann geplante Aufträge, die Protokollreihenfolge, Datenbanken, verteilte Systeme und Authentifizierungsprüfungen beeinflussen. Chrony verwendet normalerweise eine allmähliche Korrektur. Mit dem Befehl `makestep` kann ein Sprung erzwungen werden, doch die chrony-Referenz warnt, dass Sprünge manche Software erheblich beeinträchtigen können.

Wählen Sie das Korrekturverhalten anhand der Auswirkungen auf Dienste und der Richtlinien. Ein frisch installierter Host mit großem anfänglichem Offset kann so konfiguriert werden, dass die Uhr während eines kontrollierten Startfensters sofort verstellt wird. Bei einem stark ausgelasteten Produktionshost sollte nicht ohne weitere Prüfung ein Zeitsprung vorgenommen werden, nur weil die Uhr falsch geht. Bestätigen Sie zuerst die maßgeblichen Zeitquellen und bewerten Sie die Auswirkungen auf Anwendungen. Verwenden Sie `date -s` nicht als Ersatz für die Konfiguration eines Synchronisierungsdienstes: Eine manuelle Änderung hält die Uhr danach nicht genau.

### Verwaltungstools vergleichen

| Werkzeug oder Aktion | Welche Frage es beantwortet | Betriebliche Einschränkung |
| --- | --- | --- |
| `timedatectl status` | Zeitzone, Ortszeit und allgemeiner Synchronisierungsstatus | Liefert nicht die vollständigen Details zur Quellenauswahl von chrony |
| `chronyc sources -v` | Welche chrony-Quellen erreichbar und ausgewählt sind | Erfordert chronyd und dessen Steuerungsschnittstelle |
| `chronyc tracking` | Wie sich die lokale Uhr zu ihrer ausgewählten Referenz verhält | Erklärt allein nicht, warum eine einzelne Quelle nicht erreichbar ist |
| `timedatectl timesync-status` | Detaillierter Status von systemd-timesyncd | Gilt für systemd-timesyncd, nicht für chrony |
| Manuelles Einstellen der Uhr | Sofortige einmalige Korrektur | Bietet keine laufende Synchronisierung und kann Arbeitslasten stören |

### Zuständigkeit für die Konfiguration

Verwenden Sie zugelassene Quellen der Organisation, etwa interne NTP-Server, wenn die Richtlinien dies verlangen. Die chrony-Konfiguration verwendet üblicherweise die Direktiven `server` oder `pool` in ihrer Konfigurationsdatei. Speicherorte der Dateien und Einbindungsmechanismen unterscheiden sich je nach Distribution. Bewahren Sie bestehende Konfigurationen des Anbieters oder Standorts auf, sofern Sie deren Zweck nicht kennen. Laden Sie nach einer Änderung der Quellen den richtigen Daemon gemäß den örtlichen Dienstrichtlinien neu oder starten Sie ihn neu. Prüfen Sie anschließend neue Messwerte und die Synchronisierung. Ein erfolgreicher Dienststart beweist nur, dass der Prozess ausgeführt wurde, nicht, dass er eine Quelle ausgewählt hat.

Die Zeitsynchronisierung hängt auch von den Netzwerkrichtlinien ab. Eine Quelle kann aufgelöst, aber nicht erreichbar sein, oder Pakete können das System verlassen, ohne dass Antworten eintreffen. Prüfen Sie in dieser Reihenfolge den Resolverstatus, die Routenauswahl, die Host-Firewall, die Netzwerk-Firewall und die Dienstprotokolle. Öffnen Sie die Firewall nicht pauschal. Lassen Sie nur den zugelassenen Zeitverkehr und den vom Netzwerkteam festgelegten Quellbereich zu.

## Synchronisierung mit chrony messen

Ein Wartungsticket weist `ntp01.office.example` und `ntp02.office.example` als zugelassene Quellen aus. Der Host verwendet chrony. Beginnen Sie mit dem aktuellen Status und dem Dienststatus:

```text
timedatectl status
systemctl status chronyd
chronyc sources -v
chronyc tracking
```

Wenn `chronyc` den Daemon nicht kontaktieren kann, prüfen Sie, ob chronyd läuft und ob der lokale Steuerungssocket für den ausführenden Benutzer verfügbar ist. Wenn für Quellen keine aktuellen Messwerte angezeigt werden, prüfen Sie die Namensauflösung und das Routing zu den zugelassenen Namen. Ein fehlgeschlagener einmaliger Ping beweist keinen NTP-Fehler, da ICMP blockiert sein kann. Verwenden Sie die von der Organisation zugelassenen Netzwerkdiagnosewerkzeuge und prüfen Sie die chronyd-Protokolle.

Überprüfen Sie die aktive Konfiguration, bevor Sie sie bearbeiten. Auf einer Distribution, deren Konfiguration `/etc/chrony.conf` verwendet, kann eine gezielte Quellkonfiguration folgendermaßen aussehen:

```text
server ntp01.office.example iburst
server ntp02.office.example iburst
```

Der Speicherort der Datei und die Frage, ob diese Zeilen in eine Drop-in-Datei gehören, müssen auf dem Host bestätigt werden. Duplizieren Sie keine Quelleinträge, die bereits über ein eingebundenes Verzeichnis übernommen werden. Wenden Sie die Änderung mit der für die Distribution dokumentierten Dienstaktion an und überprüfen Sie anschließend:

```text
sudo systemctl restart chronyd
chronyc sources -v
chronyc tracking
```

Achten Sie auf eine auswählbare Quelle und einen synchronisierten Nachführungsstatus. Warten Sie bei Bedarf, bis Messwerte vorliegen. Bleibt die Quelle nicht verfügbar, prüfen Sie erneut die Hinweise zu DNS, Routing und Firewall, statt den Daemon wiederholt neu zu starten. Bleibt der Uhr-Offset groß, stimmen Sie ein Korrekturfenster ab. Führen Sie `chronyc makestep` nicht auf einem Produktionsserver aus, ohne die Auswirkungen zu verstehen und den Zeitsprung zu genehmigen.

Prüfen Sie bei einem System mit systemd-timesyncd stattdessen `timedatectl timesync-status` und die Dienstprotokolle. Konfigurieren Sie die zugelassenen Server über den aktiven Konfigurationsmechanismus von systemd-networkd oder timesyncd, der für dieses System dokumentiert ist. Überprüfen Sie anschließend den gemeldeten Server und den Synchronisierungsstatus. Konfigurieren Sie nicht gleichzeitig timesyncd und chrony, nur um eine zweite Statusanzeige zu erhalten.

Dokumentieren Sie abschließend die Quelle und den beobachteten Status im Ticket. Vergleichen Sie einen UTC-Zeitstempel des Hosts mit einer unabhängigen, vertrauenswürdigen Referenz. Behandeln Sie Änderungen der Zeitzone getrennt: Wenn die Uhr synchronisiert ist, Nutzer aber eine unerwartete Ortszeit sehen, korrigieren Sie die Zeitzonenrichtlinie, statt die Synchronisierungsquellen zu ändern.

Die Befehlsreferenz von chrony 4.6 dokumentiert `waitsync` zur Prüfung der Synchronisierung gegen Grenzwerte. Das Beispiel prüft bis zu 30-mal in Abständen von zwei Sekunden. Es erlaubt höchstens 50 Millisekunden verbleibende Zeitkorrektur und lässt die Grenze für die Frequenzunsicherheit mit Null ungesetzt. Ein Fehlerstatus zeigt einer Automatisierung, dass die Synchronisierungsanforderung nicht erfüllt wurde. Prüfe mit `chronyc sources -v`, ob die gewählte Quelle zugelassen ist. Der Grenzwert für die Zeitkorrektur muss zum Abnahmekriterium des Dienstes passen.

```console
$ chronyc waitsync 30 0.05 0 2
```

## Zeitsprünge und falsch eingeordnete Zeitquellen

- **Zeitzone ändern, um eine Abweichung zu korrigieren.** Die Zeitzone verändert die Anzeige der Ortszeit, synchronisiert aber nicht die Systemuhr.
- **Annehmen, ein aktiver Daemon sei synchronisiert.** Bestätigen Sie eine ausgewählte Quelle und den Nachführungsstatus.
- **timesyncd-Befehle zur Diagnose von chrony verwenden.** Stimmen Sie die Diagnosewerkzeuge auf den laufenden Daemon ab.
- **Eine Produktionsuhr ohne Prüfung der Auswirkungen sofort verstellen.** Ein Sprung kann Ereignisse umordnen und laufende Anwendungen beeinflussen.
- **Öffentliche Quellen entgegen den Standortrichtlinien hinzufügen.** Verwenden Sie die zugelassene Liste interner Quellen.
- **Wiederholt neu starten, ohne den Netzwerkpfad zu prüfen.** Klären Sie nacheinander DNS, Routing, Firewall und Dienststatus.

:::exam-lens Nachweise zur Zeitkorrektur auswerten
- Ermitteln, welcher Zeitsynchronisierungsdienst die Uhr steuert.
- Quellenauswahl und Synchronisierungsstatus mit den Werkzeugen des Daemons ablesen.
- Zeitabweichungen von Fehlern bei der Anzeige der Zeitzone unterscheiden.
- Das Risiko für den Betrieb berücksichtigen und zwischen allmählicher Korrektur und kontrolliertem Zeitsprung wählen.
- Nach Konfigurationsänderungen die Erreichbarkeit der Quelle und die Synchronisierung überprüfen.
:::

## Synchronisierung nach der Änderung festhalten

- Eine Zeitzone ändert die Darstellung, während die NTP-Synchronisierung die Uhr steuert.
- Den aktiven Daemon ermitteln, bevor Sie die Zeitkonfiguration ändern.
- Statusangaben zu chrony-Quellen und Nachführung beantworten unterschiedliche Diagnosefragen.
- Statusbefehle von systemd-timesyncd melden nicht den vollständigen Zustand von chrony.
- Die Synchronisierung nach einer dauerhaften Änderung der Quellkonfiguration überprüfen.
- Sofortige Zeitsprünge als Änderungen mit möglichen Auswirkungen auf den Betrieb behandeln.
