---
exam: lfcs
lang: de
id: lfcs-l-004
title: Geplante wiederholte Befehlsausführung
summary: Wählen Sie cron oder systemd-Timer anhand der Laufzeitanforderungen des Auftrags, des Verhaltens bei verpassten Ausführungen,
  der Umgebung und der Protokollierungsanforderungen aus.
---

:::brief Ein wöchentlicher Export mit verpasstem Termin
Ein Unternehmen für medizinische Abrechnungen erhält jede Nacht einen Export von einem Partner. Der Auftrag muss als eingeschränktes Dienstkonto ausgeführt werden, Protokolle für das Bereitschaftsteam schreiben und nach einem Neustart während Wartungsarbeiten wieder anlaufen. Der vorherige Administrator hat einen Befehl in die Crontab von root eingetragen, doch er schlug unbemerkt fehl, weil er von einer Variablen der interaktiven Shell und einem relativen Pfad abhängig war.
:::

## Zeitpläne mit Cron und systemd-Timern

### Einen Scheduler für den Auftrag auswählen

Linux-Systeme verwenden üblicherweise cron oder systemd-Timer-Units zur geplanten Befehlsausführung. Cron ist ein kompakter Mechanismus aus Zeitplan und Befehl. Eine Crontab-Zeile enthält Kalenderfelder gefolgt von einem Befehl, und die Crontab eines Benutzers führt Befehle unter der Identität dieses Benutzers aus. Cron eignet sich gut für einfache periodische Aufträge, wenn der Befehl Sperren, Protokollierung, Umgebung und Fehlermeldungen selbst handhabt.

Ein systemd-Timer aktiviert eine Service-Unit. Der Dienst beschreibt, wie der Auftrag ausgeführt wird, während der Timer festlegt, wann er ausgeführt wird. Durch diese Trennung werden Benutzer, Arbeitsverzeichnis, Umgebung, Ressourcenbeschränkungen und Ausgabeverarbeitung des Befehls in einer Dienstdefinition explizit festgelegt. systemd-Timer können Kalenderereignisse wie einen wöchentlichen Wartungslauf oder monotone Ereignisse wie eine Verzögerung nach dem Systemstart ausdrücken. Ein Timer kann vorzuziehen sein, wenn der Auftrag von der Überwachung durch systemd und Journal-Einträgen profitieren oder ein Nachholverhalten nach einer Inaktivität des Timers benötigen soll.

Keiner der Scheduler garantiert, dass die Aufgabe korrekt ausgeführt wird. Der Befehl sollte einen aussagekräftigen Exit-Status zurückgeben, unsichere Überschneidungen vermeiden und unvollständige Ausführungen handhaben. Verwenden Sie für einen Übertragungsauftrag eine Sperre oder eine andere Strategie zur Nebenläufigkeitssteuerung, damit sich ein langsamer Lauf nicht mit dem nächsten geplanten Lauf überschneidet. Gestalten Sie den Vorgang so, dass eine Wiederholung nach einer Unterbrechung sicher ist.

### Cron-Felder und Ausführungskontext verstehen

Eine standardmäßige Cron-Befehlszeile enthält fünf Zeitfelder: Minute, Stunde, Tag des Monats, Monat und Wochentag, gefolgt vom Befehl. Systemweite Crontab-Dateien können ein Benutzernamefeld enthalten. Die Crontab eines Benutzers enthält dieses Feld nicht, da der Eigentümer der Crontab die Identität vorgibt. Wenn sowohl das Feld für den Tag des Monats als auch das für den Wochentag eingeschränkt ist, führt cron den Befehl aus, sobald eines der beiden Felder übereinstimmt. Dadurch kann ein wesentlich breiterer Zeitplan entstehen, als vom Administrator beabsichtigt.

Cron ist keine interaktive Login-Shell. Die dokumentierte Umgebung umfasst `SHELL`, `HOME` und `LOGNAME`, wobei `SHELL` laut Linux-Manpage standardmäßig auf `/bin/sh` gesetzt ist. Ein Cron-Auftrag übernimmt möglicherweise nicht das interaktive `PATH` des Benutzers, dessen Shell-Startdateien, Locale oder Anmeldedaten der Anwendung. Verwenden Sie absolute Befehlspfade, legen Sie nur die für den Auftrag erforderlichen Umgebungswerte fest und vermeiden Sie Abhängigkeiten von Aliasen oder Shell-Funktionen. Leiten Sie die Ausgabe um oder richten Sie Benachrichtigungen ein, damit Fehler sichtbar werden. Ein Befehl, der eine Fehlermeldung auf einem unbeaufsichtigten Terminal ausgibt, erzeugt keinen nützlichen Alarm.

### Verhalten von systemd-Timern verstehen

Eine Timer-Unit hat üblicherweise denselben Basisnamen wie der Dienst, den sie aktiviert. `OnCalendar=` legt die Zeitplanung nach der Uhrzeit fest; monotone Direktiven wie `OnBootSec=` oder `OnUnitActiveSec=` drücken Intervalle relativ zu Systemereignissen aus. Der Timer kann mehrere Aktivierungsausdrücke enthalten. Ein systemd-Timer bedeutet nicht, dass jeder Aufgabenaufruf separat in eine Warteschlange gestellt wird. Wenn eine geplante Aktivierung eintritt, während ein Timer inaktiv ist, und für einen Kalender-Timer `Persistent=true` konfiguriert ist, erfasst systemd den Zeitpunkt des letzten Auslösens und aktiviert den Dienst, sobald der Timer wieder aktiv ist, sofern ein Ereignis verpasst wurde. Dadurch erfolgt ein Nachhollauf, nicht die Wiederholung aller verpassten Ausführungen.

Die Timer-Genauigkeit ist ein Zeitfenster für die Planung, keine Zusage, exakt zu einem bestimmten Zeitpunkt ausgeführt zu werden. `AccuracySec=` bestimmt, wie weit das Ereignis innerhalb des konfigurierten Zeitfensters verschoben werden darf. Der dokumentierte Standardwert beträgt eine Minute. Bei routinemäßigen Wartungsarbeiten kann systemd dadurch Aufwachvorgänge zusammenfassen. Wenn ein genauer Zeitpunkt wichtig ist, testen Sie das tatsächliche Verhalten von Dienst und Timer und wählen Sie eine geeignete Genauigkeit. Kalenderausdrücke hängen außerdem von einer korrekten Echtzeituhr ab. Systeme mit nicht synchronisierten Uhren können Kalenderereignisse zu unbeabsichtigten Zeitpunkten auswerten.

### Zeitplanung, Ausführung und Nachweis getrennt betrachten

Ein Scheduler entscheidet, wann ein Auftrag aktiviert wird. Der Befehl oder die Dienst-Unit legt fest, was tatsächlich ausgeführt wird. Die Überwachung legt fest, wie ein Operator erfährt, ob der Auftrag erfolgreich war oder fehlgeschlagen ist. Machen Sie diese Zuständigkeiten sichtbar. Legen Sie bei einem systemd-Dienst ein dediziertes Konto mit den mindestens erforderlichen Berechtigungen, einen absoluten Pfad zur ausführbaren Datei und explizite Pfade für Ein- und Ausgaben fest. Verwenden Sie bei cron nach Möglichkeit die Crontab eines Dienstkontos, statt einem allgemeinen Auftrag uneingeschränkten Root-Zugriff zu gewähren.

Der Auftrag sollte Startzeit, Abschlussstatus und genügend Kontext protokollieren, um das Ergebnis zu diagnostizieren, ohne Anmeldedaten oder vertrauliche Datensätze offenzulegen. Begrenzen Sie die Protokolle mithilfe der üblichen Protokollverwaltung des Systems. Legen Sie Zeitüberschreitungen fest oder verwenden Sie eine Überwachung, wenn ein hängender Prozess spätere Aufträge blockieren könnte. Führen Sie den Befehl vor Aktivierung eines produktiven Zeitplans manuell als Zielidentität mit derselben Umgebung und demselben Arbeitsverzeichnis aus. Überprüfen Sie anschließend die nächste geplante Aktivierung und einen absichtlich herbeigeführten Fehlerfall.

| Anforderung | Cron | systemd-Timer und -Dienst |
|---|---|---|
| Einfacher wiederkehrender Shell-Befehl | Fünf Kalenderfelder plus Befehl | Kalender-Timer aktiviert einen Dienst |
| Explizite Dienstidentität und Sandbox-Einstellungen | Üblicherweise im Befehl oder bei der Kontoeinrichtung verwaltet | In der Dienst-Unit definiert |
| Nachholen nach Inaktivität des Timers | Verhalten hängt von der cron-Implementierung und der Betriebszeit des Hosts ab | `Persistent=true` unterstützt eine Nachholaktivierung für Kalender-Timer |
| Ausführungsstatus prüfen | Cron-Protokolle und befehlsspezifische Ausgabe | `systemctl`, Dienststatus und Journal |
| Intervall nach Aktivierung oder Systemstart | Üblicherweise mit Kalenderfeldern dargestellt | Monotone Timer-Direktiven wie `OnBootSec=` |

## Nächsten Exporttermin prüfen

Erstellen Sie für einen wöchentlichen Partnerexport zunächst ein Skript, das absolute Pfade verwendet, die Eingabe überprüft, in eine temporäre Ausgabe schreibt und die fertige Datei atomar umbenennt. Führen Sie das Skript vor der Zeitplanung als vorgesehenes Konto aus. Wenn Sie cron verwenden, bearbeiten Sie die Crontab dieses Kontos, statt eine undokumentierte Zeile in den Zeitplan von root einzufügen:

```cron
SHELL=/bin/sh
PATH=/usr/sbin:/usr/bin:/sbin:/bin
MAILTO=ops@example.invalid
15 2 * * 1 /usr/local/sbin/partner-export >> /var/log/partner-export.log 2>&1
```

Dies wird jeden Montag um 02:15 Uhr gemäß der Zeitauslegung von cron ausgeführt. Bestätigen Sie die lokale Zeitzone, die Dateieigentümerschaft und die Richtlinie zur Protokollrotation. Für die Produktionsumgebung muss eine E-Mail-Adresse konfiguriert sein; die Beispieldomain ist reserviert und stellt keine E-Mails zu. Testen Sie, sofern der installierte Befehl `crontab` dies unterstützt, die Dateisyntax vor der Installation. Eine Syntaxprüfung kann nicht belegen, dass der Befehl Leseberechtigung für die Eingabe hat oder den Partner erreichen kann.

Machen Sie bei einem bereits von systemd verwalteten Dienst die Ausführungsdetails explizit. Der folgende Dienst und Timer führen den Export jeden Montag um 02:15 Uhr aus und aktivieren den Dienst nachträglich, falls der Kalender-Timer während eines geplanten Ereignisses inaktiv war:

```ini
# /etc/systemd/system/partner-export.service
[Unit]
Description=Export partner billing records

[Service]
Type=oneshot
User=partner-export
Group=partner-export
ExecStart=/usr/local/sbin/partner-export
```

```ini
# /etc/systemd/system/partner-export.timer
[Unit]
Description=Run partner billing export every Monday

[Timer]
OnCalendar=Mon *-*-* 02:15:00
Persistent=true
AccuracySec=1min

[Install]
WantedBy=timers.target
```

Laden Sie nach dem Ablegen der Unit-Dateien die Unit-Definitionen von systemd neu, aktivieren und starten Sie den Timer und prüfen Sie anschließend seinen Status und die nächste Aktivierung. Ein Dienst vom Typ `Type=oneshot` eignet sich für einen Befehl, der startet, seine Arbeit ausführt und beendet wird. Ergänzen Sie Diensthärtung erst, nachdem Sie geprüft haben, auf welche Ressourcen das Skript zugreifen muss. Eine restriktive Einstellung, die den Zugriff auf das Eingabeverzeichnis verhindert, kann aus einem geplanten Auftrag einen wiederkehrenden Fehler machen.

```console
$ sudo systemctl daemon-reload
$ sudo systemctl enable --now partner-export.timer
$ systemctl list-timers partner-export.timer
$ sudo systemctl start partner-export.service
$ systemctl status partner-export.service
$ journalctl -u partner-export.service --since today
```

Der manuelle Dienststart prüft die Ausführung, aber nicht den Kalenderausdruck. Mithilfe der Timer-Auflistung lässt sich der nächste Auslöser prüfen. Sehen Sie sich nach dem tatsächlichen geplanten Lauf das Journal an und überprüfen Sie den entstandenen Export mit der Anwendung, die ihn verarbeitet. Wenn ein verpasstes Zeitfenster keinen verspäteten Export auslösen soll, lassen Sie das Nachholverhalten weg und dokumentieren Sie diese Entscheidung. Wenn jedes Intervall wichtig ist, speichern Sie den Arbeitsstatus in der Anwendung, statt anzunehmen, dass ein Scheduler jedes verstrichene Zeitintervall erneut ausführt.

Prüfe den Zeitplan mit der Kalenderanalyse aus systemd 257, ohne eine Woche zu warten oder den Auftrag zu starten. Die ausdrückliche Angabe von UTC und ein fester Bezugspunkt machen den nächsten Termin im Beispiel eindeutig. Das Beispiel zeigt zwei Zeilen der Ausgabe. Die obige Timer-Datei nutzt Ortszeit, weil der Ausdruck keine Zeitzone angibt. Ist die Partnerfrist in UTC vereinbart, hänge auch im `OnCalendar=`-Ausdruck des Timers UTC an und überprüfe die geladene Konfiguration separat.

```console
$ systemd-analyze calendar --base-time='2026-12-23 00:00:00 UTC' 'Mon *-*-* 02:15:00 UTC'
Normalized form: Mon *-*-* 02:15:00 UTC
    Next elapse: Mon 2026-12-28 02:15:00 UTC
```

## Fehler bei Zeitplanung und Ausführung

- **Annehmen, dass cron die interaktive Umgebung hat.** Möglicherweise verwendet cron ein eingeschränktes `PATH` und `/bin/sh`. Verwenden Sie absolute Pfade und legen Sie erforderliche Werte explizit fest.
- **Tagesfelder falsch auslegen.** Eingeschränkte Felder für den Tag des Monats und den Wochentag können mit ODER-Verhalten übereinstimmen. Prüfen Sie die tatsächliche Ausführungshäufigkeit.
- **Den Benutzernamen in eine Benutzer-Crontab eintragen.** Das Benutzernamefeld ist für systemweite Crontab-Formate vorgesehen. Die eigene Crontab eines Benutzers wird bereits unter dessen Identität ausgeführt.
- **Exakte Timer-Präzision erwarten.** `AccuracySec=` erlaubt ein Zeitfenster für die Planung. Versprechen Sie bei einem allgemeinen Timer keine sekundengenaue Ausführung.
- **`Persistent=true` als Wiederholung jedes verpassten Laufs behandeln.** Es löst nach einem verpassten Kalenderereignis eine Aktivierung aus, erzeugt aber keinen Rückstand aus allen verpassten Ereignissen.
- **Die Fehlerbenachrichtigung nicht testen.** Führen Sie den Auftrag unter dem Zielkonto aus und überprüfen Sie Protokolle, Alarme, Berechtigungen und Ausgabeprüfung.

:::exam-lens Cron-Umgebung und Timer-Aktivierung
- Einen angeforderten Zeitplan in die korrekten Cron-Felder oder einen systemd-Kalenderausdruck übertragen.
- Eine Benutzer-Crontab von einer systemweiten Crontab unterscheiden, die ein Benutzernamefeld enthält.
- Erklären, warum Cron-Befehle eine explizite Umgebung und absolute Pfade benötigen.
- systemd-Timer auswählen, wenn die Ausführung als Dienst dargestellt und überwacht werden soll.
- Das Nachholverhalten und die Genauigkeitsgrenzen von Kalender-Timern beschreiben.
:::

## Zeitpunkt des Exports dokumentieren

- Cron und systemd-Timer planen Befehle, doch der Auftrag muss weiterhin Fehler, Überschneidungen und unvollständige Ausführungen handhaben.
- Cron führt Befehle mit einer festgelegten Ausführungsidentität und einer eingeschränkten Umgebung aus. Legen Sie Pfade und erforderliche Variablen daher explizit fest.
- Ein systemd-Timer aktiviert einen Dienst, dessen Identität und Ausführungseinstellungen separat überprüft werden können.
- `Persistent=true` kann nach einer Inaktivitätsphase einen Nachhollauf auslösen, während `AccuracySec=` zeitliche Abweichungen zulässt.
- Überprüfen Sie den Befehl als Zielbenutzer, prüfen Sie die Scheduler-Protokolle und verifizieren Sie das erzeugte Ergebnis.
