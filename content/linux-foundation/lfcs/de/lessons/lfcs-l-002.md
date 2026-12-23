---
exam: lfcs
lang: de
id: lfcs-l-002
title: Prozesse diagnostizieren und systemd-Dienste verwalten
summary: Einen Dienst vom Zustand der Unit bis zu seinem Prozess, seinen Protokollen, seinem Ressourcenverbrauch und einer
  kontrollierten Wiederherstellung verfolgen.
---

:::brief Ausgefallener Payroll-Dienst und verbliebener Hilfsprozess
Eine regionale Lohnabrechnungsanwendung nimmt kurz nach einer geplanten Konfigurationsaktualisierung keine Verbindungen mehr an. Die Service-Unit meldet einen Fehler, während ein Hilfsprozess weiterhin sichtbar ist und CPU verbraucht. Der Administrator muss feststellen, ob die Unit nicht gestartet werden konnte, ob ihr Hauptprozess beendet wurde und ob ein sicherer Neustart nützliche Diagnoseinformationen bewahrt.
:::

## Unit-Status und Prozessdaten

### Ein Dienst ist mehr als ein Prozess

Ein Dienstmanager verfolgt Units und deren gewünschten Zustand. Ein Prozess ist eine laufende Ausführungsinstanz mit einer PID, einer Eltern-Kind-Beziehung, Anmeldedaten, geöffneten Dateien und Ressourcenverbrauch. Eine Service-Unit kann einen Prozess oder eine Gruppe verwandter Prozesse verwalten. Daher beweist ein Prozess in der Ausgabe von `ps` nicht, dass der Dienst fehlerfrei ist, und ein fehlgeschlagener Dienststatus garantiert nicht, dass alle Nachkommen bereits beendet wurden.

`systemctl status` bietet eine kompakte Übersicht über den Zustand einer Unit, aktuelle Protokollmeldungen und häufig auch die Haupt-PID. `systemctl show` kann maschinenlesbare Eigenschaften wie `ActiveState`, `SubState`, `MainPID` und `Result` anzeigen. Verwenden Sie `systemctl cat`, um die Unit und ihre Ergänzungsdateien zu prüfen. Diese Befehle beantworten unterschiedliche Fragen: status fasst zusammen, show zeigt Eigenschaften und cat legt die Konfigurationsquellen offen.

### Prozessinspektion und Signale

Verwenden Sie `ps`, um eine Prozessaufnahme zu erstellen. Berücksichtigen Sie bei einer Dienstuntersuchung PID, PPID, Benutzer, Zustand, Laufzeit, CPU, Arbeitsspeicher und Befehl. `pgrep -a` kann eine Suche nach Prozessnamen eingrenzen, während `pstree -ap`, falls installiert, Eltern-Kind-Beziehungen aufzeigen kann. Prozessnamen können mehrdeutig sein. Vergleichen Sie deshalb vor dem Senden eines Signals an eine PID den Pfad der ausführbaren Datei, die cgroup der Unit, den Benutzer und die Befehlsargumente.

Signale fordern ein bestimmtes Prozessverhalten an. `SIGTERM` fordert einen Prozess zum Beenden auf und gibt ihm Gelegenheit zum Aufräumen. `SIGKILL` kann weder abgefangen noch ignoriert werden und beendet einen Prozess sofort. Bevorzugen Sie die Stopp- oder Neustartaktion des Dienstmanagers, denn er kennt die Prozessgruppe der Unit und deren konfigurierten Lebenszyklus. Ein direktes `kill` ist angemessen, wenn Eigentümer und Ziel feststehen und der Manager die Situation nicht sicher handhaben kann. Verwenden Sie `kill -9` nicht als erste Maßnahme. Dadurch können unvollständige Schreibvorgänge oder externe Arbeiten in einem ungewissen Zustand zurückbleiben.

### Unit-Zustand und Diensttypen

Die systemd-Einstellung `Type=` für einen Dienst gibt dem Manager an, wann der definierte Startmeilenstein erreicht ist. Bei `Type=exec` gilt der Start als erfolgreich, sobald die Dienstprogrammdatei ausgeführt wurde. Bei `Type=notify` signalisiert das Programm seine Bereitschaft. Bei `Type=forking` erzeugt der anfängliche Prozess einen Kindprozess und wird beendet; eine PID-Datei kann dabei helfen, den weiterlaufenden Hauptprozess zu bestimmen. Ein Dienst mit dem falschen Typ kann zu früh als bereit erscheinen oder seinen Prozess unzuverlässig verfolgen.

`ActiveState=active` bedeutet, dass die Unit gemäß ihrem Modell aktiv ist. Damit ist der Zustand der Anwendung nicht bestätigt. Ein Daemon kann aktiv sein, obwohl er an der falschen Adresse lauscht oder Fehler zurückgibt. Umgekehrt kann eine oneshot-Unit ihre Aufgabe abschließen und absichtlich inaktiv werden. Prüfen Sie Typ und erwartetes Verhalten der Unit, bevor Sie einen Zustand als Ausfall interpretieren.

| Beobachtung | Aussage | Nächste sinnvolle Prüfung |
|---|---|---|
| Unit ist fehlgeschlagen | Der Manager hat einen Fehlerzustand aufgezeichnet | `systemctl status`, Journal, `Result` und Exitstatus |
| Haupt-PID ist null | Derzeit läuft kein verfolgter Hauptprozess | Unit-Typ, aktuelle Protokolle, Neustartrichtlinie und Prozessliste |
| Prozess bleibt nach dem Stoppen bestehen | Ein Kindprozess oder ein unabhängiger Prozess könnte noch laufen | cgroup, PPID, Befehl und Unit-Konfiguration prüfen |
| Unit ist aktiv, aber Clients schlagen fehl | Der Manager betrachtet den Dienst als aktiv | Listener, Anwendungsprotokoll, Abhängigkeit und Integritätsendpunkt prüfen |

### Protokolle und Wiederherstellungssteuerung

`journalctl -u name.service` filtert Journaleinträge nach einer Unit. Ergänzen Sie `-b` für den aktuellen Systemstart oder `--since` für eine Zeitgrenze. Stimmen Sie die Zeitstempel mit dem Änderungsprotokoll und den Neustartereignissen des Dienstes ab. `systemctl reset-failed` setzt den Fehlerzähler und die Zustandsmarkierung zurück; die Ursache wird dadurch nicht behoben. Auch ein Neustart des Dienstes korrigiert keine fehlerhafte Konfiguration, solange diese nicht zuerst berichtigt wird.

Sichern Sie vor einem Neustart eine aussagekräftige Statusaufnahme und den relevanten Journalzeitraum. Stellen Sie fest, ob der Dienst zustandsbehaftet ist und ob ein Neustart laufende Arbeit unterbricht. Prüfen Sie `Restart=`, Startbegrenzungen, Abhängigkeiten und kürzlich vorgenommene Konfigurationsänderungen. Wenn sich die Programmdatei sofort beendet, können wiederholte Neustarts Störungen erzeugen und die erste hilfreiche Fehlermeldung verdecken. Beheben Sie die Ursache, starten Sie den Dienst dann einmal neu und prüfen Sie sowohl den Managerzustand als auch das Anwendungsverhalten.

## Fehler des Payroll-Dienstes im Journal verfolgen

Im Ticket zur Lohnabrechnung wird `payroll-api.service` genannt und ein Fehler um 14:05 UTC gemeldet. Zuerst erfasst der Administrator den Unit-Zustand und aktuelle Meldungen:

```text
$ systemctl status payroll-api.service
$ systemctl show payroll-api.service -p ActiveState -p SubState -p MainPID -p Result
$ journalctl -u payroll-api.service --since '2026-12-13 13:55:00 UTC' --no-pager
```

Die Statusausgabe zeigt einen fehlgeschlagenen Start und einen Exitstatus. Das Journal enthält beim ersten Neustart den Konfigurationsanalysefehler der Anwendung. Der Betreiber liest die wirksame Unit und ihre Ergänzungsdateien, bevor er etwas ändert:

```text
$ systemctl cat payroll-api.service
$ systemctl show payroll-api.service -p Type -p Restart -p FragmentPath
```

Anschließend wird die Prozessliste auf einen verbliebenen Hilfsprozess geprüft. Ein portabler, gezielter Befehl lautet:

```text
$ ps -eo pid,ppid,user,stat,etime,%cpu,%mem,args --sort=-%cpu | head
```

Angenommen, PID 2480 gehört zu einem Hilfsprozess, der vom Dienst gestartet wurde, dessen Elternprozess aber beendet ist. Der Administrator beendet nicht sofort jeden Prozess mit einem ähnlichen Namen. Er vergleicht PID, PPID, den vollständigen Befehl, den Benutzer und die cgroup des Dienstes. Gehört der Hilfsprozess zur Unit und reagiert nicht mehr, wird zunächst der Dienst über den Manager gestoppt und beobachtet, ob er beendet wird:

```text
$ sudo systemctl stop payroll-api.service
$ systemctl status payroll-api.service
```

Bleibt der Prozess bestehen, wird bestätigt, dass die PID weiterhin auf dieselbe ausführbare Datei verweist, bevor ein Beendigungssignal gesendet wird. PIDs können erneut vergeben werden. Wenn das Aufräumen durch die Anwendung wichtig ist, ist eine geordnete Beendigung vorzuziehen. Eine Eskalation erfolgt erst, wenn die konfigurierte Stoppfrist und die Betriebsrichtlinien dies erlauben. Vor einer erzwungenen Beendigung wird der Grund dokumentiert.

Der Konfigurationsfehler wird behoben und mit dem sicheren Validierungsbefehl der Anwendung geprüft. Anschließend startet der Administrator den Dienst und prüft seinen Zustand, seine Protokolle sowie den Listener oder Integritätsendpunkt. Dass `systemctl start` erfolgreich zurückkehrt, zeigt, dass der Manager den Startvorgang angenommen hat. Es beweist nicht, dass Lohnabrechnungsanfragen nun erfolgreich verarbeitet werden. Ein kleiner synthetischer Testaufruf oder die dokumentierte Integritätsprüfung der Anwendung liefert diesen Nachweis.

Im abschließenden Ticket werden die erste Fehlermeldung, die Konfigurationskorrektur, die Prozessbereinigung, der Neustartzeitpunkt und das Ergebnis der Integritätsprüfung festgehalten. Diese Reihenfolge ist wichtig. Startet ein Betreiber zuerst neu und sammelt erst danach Belege, können vorübergehende Protokolle überschrieben werden oder der Fehlerzustand verschwinden. Eine knappe Beweisdokumentation hilft dabei, eine erfolgreiche Wiederherstellung von einem vorübergehend grünen Zustand mit anschließendem Absturz zu unterscheiden.

Das Handbuch zu systemd 257 unterscheidet die Unit-Dateien von der im Manager geladenen Unit-Konfiguration. Nach Änderung einer Unit-Definition oder eines Drop-ins lädt `systemctl daemon-reload` die Definitionen neu und baut die Abhängigkeiten erneut auf. Änderungen an der Anwendungskonfiguration folgen dem Reload- oder Neustartverfahren der Anwendung. Vergleiche beim Payroll-Ticket `systemctl cat` mit `systemctl show`, um festzustellen, ob der Manager die Dateien bereits gelesen hat. Blockiert das Startlimit einen Neustart, nutze `systemctl reset-failed` erst nach Sicherung der ursprünglichen Fehlermeldung und Behebung der Ursache. Der Befehl setzt die Begrenzungs- und Neustartzähler der Unit zurück.

```oca-lab
{
  "id": "lfcs-002-payroll",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Gestoppten systemd-Dienst prüfen",
  "prompt": "Schreibgeschützte Terminalsimulation. Der fehlgeschlagene Start hinterließ ein Fehlerergebnis und keine bekannte Haupt-PID.",
  "promptText": "[learner@payroll ~]$",
  "hostTitle": "learner@payroll:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation. Der fehlgeschlagene Start hinterließ ein Fehlerergebnis und keine bekannte Haupt-PID.",
  "tasks": [
    {
      "id": "show",
      "prompt": "Die Eigenschaften ActiveState, SubState, MainPID und Result anzeigen.",
      "hint": "systemctl show verwenden und den Eigenschaften in der angegebenen Reihenfolge jeweils -p voranstellen.",
      "accept": [
        "^systemctl\\s+show\\s+payroll\\-api\\.service\\s+\\-p\\s+ActiveState\\s+\\-p\\s+SubState\\s+\\-p\\s+MainPID\\s+\\-p\\s+Result$"
      ]
    },
    {
      "id": "journal",
      "prompt": "Journalmeldungen zu payroll-api.service aus dem aktuellen Bootvorgang ohne Pager lesen.",
      "hint": "journalctl -u payroll-api.service -b --no-pager verwenden.",
      "accept": [
        "^journalctl\\s+\\-u\\s+payroll\\-api\\.service\\s+\\-b\\s+\\-\\-no\\-pager$"
      ]
    }
  ],
  "commands": {
    "systemctl show payroll-api.service -p ActiveState -p SubState -p MainPID -p Result": "MainPID=0\nResult=exit-code\nActiveState=failed\nSubState=failed",
    "journalctl -u payroll-api.service -b --no-pager": "Dec 23 14:05:07 payroll payroll-api[2481]: config: missing backend_url\nDec 23 14:05:07 payroll systemd[1]: payroll-api.service: Failed with result 'exit-code'."
  }
}
```

## Signale und Eskalation beim Dienst

- **Einen Prozessnamen mit einer eindeutigen Identität gleichsetzen.** Prüfen Sie vor jeder Maßnahme PID, ausführbare Datei, Benutzer, Elternprozess und Zugehörigkeit zur Unit.
- **Zuerst `SIGKILL` verwenden.** Versuchen Sie den Stoppvorgang des Managers oder eine geordnete Beendigung, damit die Anwendung aufräumen kann.
- **Aktiv mit fehlerfrei gleichsetzen.** Prüfen Sie, ob der Listener oder die Anwendungsantwort den Erwartungen des Dienstverantwortlichen entspricht.
- **Das Löschen des Fehlerzustands als Reparatur betrachten.** `reset-failed` löscht lediglich Verwaltungsdaten des Managers; diagnostizieren Sie den ursprünglichen Fehler.
- **`Type=` ignorieren.** Lesen Sie den Unit-Typ, bevor Sie entscheiden, ob ein kurzlebiger oder abgezweigter Prozess ungewöhnlich ist.
- **Vor dem Sichern der Belege neu starten.** Erfassen Sie Status und den relevanten Journalzeitraum, bevor Sie den Dienstzustand ändern.

:::exam-lens Prozesssteuerung und Bereitschaft
- Aktiven Zustand, Haupt-PID, Ergebnis, Unit-Definition und Protokolle eines Dienstes prüfen.
- Prozesshierarchie und Ressourcenverbrauch mit einem fehlgeschlagenen oder beeinträchtigten Dienst in Beziehung setzen.
- Eine zum Ziel und zur Wiederherstellungsphase passende Manageraktion oder ein geeignetes Signal auswählen.
- Das Vorhandensein eines Prozesses von der Dienstbereitschaft und dem Zustand der Anwendung unterscheiden.
:::

## Wiederherstellung des Payroll-Dienstes belegen

- Eine systemd-Unit verfolgt den Lebenszykluszustand; `ps` prüft Prozessaufnahmen.
- Unit-Zustand, Haupt-PID, Prozessbaum und Protokolle sollten gemeinsam ausgewertet werden.
- `Type=` steuert, wie der Manager den Abschluss des Starts bewertet.
- Bevorzugen Sie Aktionen des Dienstmanagers für die von ihm verwalteten Dienste und verwenden Sie erzwungene Signale nur in begründeten Fällen.
- Sichern Sie Diagnoseinformationen, bevor Sie den Dienst neu starten oder den Fehlerzustand löschen.
- Bestätigen Sie die Wiederherstellung nach einer Erfolgsmeldung des Managers mit einer Prüfung auf Anwendungsebene.
