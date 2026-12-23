---
exam: lfcs
lang: de
id: lfcs-l-025
title: Einen systemd-Dienst erstellen und Fehler beheben
summary: Eine Service-Unit erstellen und aktivieren sowie Startfehler anhand des systemd-Status und der Journal-Ausgabe nachverfolgen.
---

:::brief Inventar-Empfänger als Dienst verwalten
Ein regionaler Lebensmittelhändler betreibt auf einem Linux-Server einen kleinen Wareneingangsdienst. Der Dienst funktioniert, wenn ein Mitarbeiter ihn über eine Shell startet, kehrt nach einem Neustart jedoch nicht zurück, und seine Fehlerausgabe verschwindet, sobald die Sitzung geschlossen wird. Das Betriebsteam benötigt laut Ticket einen verwalteten Dienst mit einem klaren Startergebnis und aussagekräftigen Fehlerdaten.
:::

## Diensttyp, Start und Installation

Eine Service-Unit beschreibt, wie systemd einen Prozess startet und überwacht. Die Unit-Datei nennt die ausführbare Datei, bei Bedarf deren Arbeitsverzeichnis und Identität, Abhängigkeiten sowie das Verhalten nach dem Beenden. Für ein herkömmliches, dauerhaft laufendes Programm, das im Vordergrund bleibt, ist `Type=exec` nützlich, da systemd einen Startfehler meldet, wenn bereits die Ausführung der Binärdatei fehlschlägt. `Type=simple` geht davon aus, dass der Prozess unmittelbar nach dem Start ausgeführt wird, bevor systemd bestätigt hat, dass der Aufruf von `execve()` erfolgreich war. Verwenden Sie einen Typ, der die Bereitschaft berücksichtigt, nur wenn das Programm das Benachrichtigungsprotokoll implementiert. Ein Daemon, der sich selbst in den Hintergrund verschiebt, benötigt möglicherweise `Type=forking`, doch ein Vordergrundmodus lässt sich im Allgemeinen einfacher überwachen.

System-Unit-Dateien befinden sich üblicherweise in `/etc/systemd/system`, während vom Hersteller bereitgestellte Units je nach Distribution gewöhnlich unter `/usr/lib/systemd/system` oder `/lib/systemd/system` liegen. Lokale Änderungen durch Administratoren gehören nach `/etc/systemd/system`. Eine Unit enthält Abschnitte wie `[Unit]`, `[Service]` und `[Install]`. `Description=` benennt die Unit. `ExecStart=` gibt den Befehl an. `WorkingDirectory=` legt das Arbeitsverzeichnis fest. `User=` und `Group=` bestimmen das Konto für den Prozess. `Restart=on-failure` kann sich von einem unsauberen Beenden erholen, doch bei wiederholten Fehlern gilt eine Begrenzung der Startrate. Eine Neustartrichtlinie behebt weder eine fehlerhafte Konfiguration noch fehlende Dateien.

Systemd interpretiert `ExecStart=` nicht als Befehlszeile einer Shell. Es zerlegt die Argumente und führt das Programm direkt aus. Shell-Operatoren wie `>`, `&&`, Pipes und Variablenexpansion funktionieren daher nicht so, wie eine Shell sie verarbeiten würde. Wenn tatsächlich Shell-Verhalten erforderlich ist, rufen Sie ausdrücklich eine Shell mit einer passenden Befehlszeichenfolge auf und berücksichtigen Sie dabei Risiken durch Anführungszeichen und Einschleusung. Bevorzugen Sie eine dedizierte ausführbare Datei mit Argumenten.

Dass eine Unit-Datei vorhanden ist, bedeutet nicht, dass systemd sie geladen hat. Führen Sie nach dem Hinzufügen oder Ändern einer Unit `systemctl daemon-reload` aus. Dadurch wird der Manager angewiesen, die Unit-Definitionen erneut einzulesen. Der Dienst wird dadurch nicht gestartet. `systemctl start` startet ihn jetzt. `systemctl enable` richtet die Aktivierung über die Installationsverknüpfungen der Unit beim Systemstart ein. Aktivierung und aktueller Laufzeitzustand sind voneinander unabhängig: Eine Unit kann aktiviert, aber gestoppt sein oder laufen, aber nicht aktiviert sein.

| Aktion | Zweck | Typischer Befehl |
|---|---|---|
| Unit-Definitionen neu laden | systemd geänderte Dateien erneut einlesen lassen | `systemctl daemon-reload` |
| Jetzt starten | Sofortige Aktivierung anfordern | `systemctl start inventory-receiver.service` |
| Beim Systemstart aktivieren | Die Unit mit ihrem Installationsziel verknüpfen | `systemctl enable inventory-receiver.service` |
| Zustand prüfen | Geladenen Zustand und aktuellen Status anzeigen | `systemctl status inventory-receiver.service` |
| Unit-Protokolle lesen | Dienstmeldungen untersuchen | `journalctl -u inventory-receiver.service` |

## Receiver-Unit prüfen und starten

Der Wareneingangsdienst ist unter `/opt/inventory/bin/receiver` installiert, liest Dateien aus `/var/lib/inventory/incoming` und läuft unter einem dedizierten Konto `inventory`. Der Paketadministrator hat dieses Konto bereits erstellt und ihm Zugriff auf das Datenverzeichnis gewährt. Eine lokale Unit kann wie folgt erstellt werden:

```ini
[Unit]
Description=Inventory file receiver
After=network.target

[Service]
Type=exec
User=inventory
Group=inventory
WorkingDirectory=/var/lib/inventory
ExecStart=/opt/inventory/bin/receiver --watch /var/lib/inventory/incoming
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

`After=network.target` legt die Reihenfolge relativ zu diesem Ziel fest. Die Reihenfolge allein bezieht keine andere Unit in die Transaktion ein und weist nicht nach, dass ein entfernter Netzwerkdienst erreichbar ist. Wenn ein Programm einen bestimmten Dienst benötigt, geben Sie die Abhängigkeit an, die der tatsächlichen Anforderung entspricht, und implementieren Sie Wiederholungsversuche in der Anwendung, um vorübergehende Fehler entfernter Dienste abzufangen.

Prüfen Sie nach dem Erstellen der Datei die Schreibweise, Pfade, Kontoberechtigungen und Ausführungsberechtigungen. Weisen Sie systemd dann an, seine Unit-Definitionen neu zu laden und den Dienst zu aktivieren und zu starten:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now inventory-receiver.service
sudo systemctl status inventory-receiver.service
sudo journalctl -u inventory-receiver.service -b --no-pager
```

Die Option `--now` kombiniert die Aktivierung mit einer Startanforderung. `status` zeigt eine kompakte Übersicht mit Angaben dazu, ob die Unit geladen, aktiviert oder aktiv ist, sowie zu ihrem Hauptprozess und einem kurzen Protokollauszug. `journalctl -u` beschränkt die Protokollabfrage auf die Unit. `-b` begrenzt sie auf den aktuellen Systemstart. Das ist hilfreich, um einen Fehler beim Systemstart nachzuverfolgen. Ein Dienst kann `active (running)` melden, obwohl die Anwendung weiterhin Funktionsprüfungen nicht besteht. Überprüfen Sie daher den geöffneten Socket oder führen Sie gegebenenfalls eine Testtransaktion aus.

Starten Sie bei einem Fehler den Dienst nicht wiederholt neu, bevor Sie Belege gesammelt haben. Lesen Sie `systemctl status` und anschließend das Journal der Unit. Meldungen wie „Datei oder Verzeichnis nicht gefunden“ weisen häufig auf eine falsche ausführbare Datei oder ein falsches Arbeitsverzeichnis hin. „Zugriff verweigert“ kann auf Dateiberechtigungen, Kontozugriff oder eine Sicherheitsrichtlinie hinweisen. Verfolgen Sie einen Prozessfehlercode anhand der eigenen Protokolle und Argumente der Anwendung. Führen Sie `systemctl cat inventory-receiver.service` aus, um die von systemd zusammengestellte Unit einschließlich zusätzlicher Überschreibungsdateien anzuzeigen. Führen Sie nach dem Korrigieren einer Unit-Datei `daemon-reload` aus, bevor Sie erneut starten. Die Bearbeitung der Unit ändert keinen bereits laufenden Prozess. Führen Sie nach Prüfung der betrieblichen Auswirkungen ausdrücklich einen Neustart aus.

Wenn ein Dienst nach wiederholten Fehlern sein Startlimit erreicht hat, löscht `systemctl reset-failed inventory-receiver.service` den gespeicherten Fehlerzustand und den Zähler für die Startrate. Die Ursache wird dadurch nicht behoben. Korrigieren Sie zuerst den Binärdateipfad, die Konfiguration, Berechtigungen oder Abhängigkeit und setzen Sie anschließend den Zustand zurück und starten Sie den Dienst. Verwenden Sie `systemctl disable`, um die Aktivierung beim Systemstart zu entfernen. Das Deaktivieren stoppt einen aktuell laufenden Dienst nicht, sofern es nicht mit `--now` kombiniert wird.

Die Dokumentation von systemd 257 beschreibt `systemd-analyze verify` zur Prüfung von Unit-Dateien vor der Installation. Der Befehl kann unbekannte Direktiven, fehlende erforderliche Units und fehlende oder nicht ausführbare Programme melden. Führe ihn auf einem repräsentativen Test-Host mit dem vorgesehenen Receiver-Programm und seinen Unit-Abhängigkeiten aus. Teste danach den Dienst unter seinem konfigurierten Konto. Die Prüfung der Datei belegt weder Zugriff auf das Eingangsverzeichnis noch die Verarbeitung einer Beispieldatei. Vergleiche den simulierten Vorabfehler mit dem Pfad in `ExecStart=`.

```oca-lab
{
  "id": "lfcs-025-inventory",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Fehlendes ExecStart-Programm finden",
  "prompt": "Terminalsimulation einer Testkonfiguration mit fehlendem Programm. Es wird keine Unit installiert oder gestartet.",
  "promptText": "[learner@inventory ~]$",
  "hostTitle": "learner@inventory:~",
  "envBadge": "Simulation",
  "welcome": "Terminalsimulation einer Testkonfiguration mit fehlendem Programm. Es wird keine Unit installiert oder gestartet.",
  "tasks": [
    {
      "id": "verify-unit",
      "prompt": "Vorabprüfung auf der lokalen Kopie ausführen.",
      "hint": "systemd-analyze verify ./inventory-receiver.service verwenden.",
      "accept": [
        "^systemd\\-analyze\\s+verify\\s+\\./inventory\\-receiver\\.service$"
      ]
    }
  ],
  "scripts": {
    "systemd-analyze": {
      "stderr": "inventory-receiver.service: Command /opt/inventory/bin/receiver is not executable: No such file or directory"
    }
  }
}
```

## Ausführungssyntax und Neustartgrenzen

- **`daemon-reload` vergessen.** Der Manager verwendet möglicherweise weiterhin seine zuvor geladene Definition. Laden Sie die Definition nach jeder Änderung an der Unit-Datei neu.
- **Aktivieren und Starten verwechseln.** Die Aktivierung betrifft den künftigen Start beim Systemstart. Starten fordert die sofortige Aktivierung an. Verwenden Sie `enable --now`, wenn beides gewünscht ist.
- **Shell-Syntax in `ExecStart` verwenden.** Umleitungen und Pipes werden nicht automatisch von einer Shell ausgewertet. Verwenden Sie eine ausführbare Datei direkt oder rufen Sie ausdrücklich eine sorgfältig zitierte Shell auf.
- **`Type=forking` für einen Vordergrundprozess verwenden.** Systemd wartet möglicherweise auf einen Fork oder eine PID-Datei, die nie erscheint. Stimmen Sie `Type=` auf das Startverhalten des Programms ab.
- **Automatische Neustarts hinzufügen, ohne die Protokolle zu prüfen.** Neustartschleifen können den ersten aussagekräftigen Fehler verschleiern und Startratenbegrenzungen auslösen. Untersuchen Sie den ersten Fehler, bevor Sie es erneut versuchen.
- **`After=` als Abhängigkeit behandeln.** Die Reihenfolge steuert den Ablauf nur, wenn beide Units Teil der Transaktion sind. Fügen Sie die Abhängigkeit separat hinzu, falls erforderlich.

:::exam-lens Unit laden und Anwendung auf Bereitschaft prüfen
- Unterscheiden Sie zwischen der Installation einer Unit, dem Neuladen des Managers, dem sofortigen Start und der Aktivierung beim Systemstart.
- Wählen Sie den Diensttyp danach aus, ob die Anwendung im Vordergrund bleibt, einen Fork ausführt oder ihre Bereitschaft meldet.
- Verwenden Sie Status und auf die Unit gefilterte Journal-Ausgaben, um Startfehler einzugrenzen.
- Beachten Sie, dass eine Neustartrichtlinie bei der Wiederherstellung nach einem Fehler hilft, aber keine fehlerhafte ausführbare Datei, Berechtigungen oder Konfiguration korrigiert.
:::

## Nachweise aus Unit und Anwendung

- Eine systemd-Service-Unit legt fest, wie ein Prozess gestartet wird und wie der Manager ihn überwacht.
- `daemon-reload` liest geänderte Definitionen ein; `start` und `enable` haben unterschiedliche Auswirkungen.
- Vordergrundprogramme lassen sich einfacher überwachen als Daemons, die sich selbst in den Hintergrund verschieben.
- `systemctl status` und `journalctl -u` liefern die ersten Belege zur Fehlerbehebung.
- Beheben Sie die Fehlerursache, bevor Sie ein Startlimit zurücksetzen oder die automatische Wiederherstellung aktivieren.
