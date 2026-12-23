---
exam: lfcs
lang: de
id: lfcs-l-001
title: Kernelparameter für die passende Geltungsdauer anwenden
summary: Wähle Methoden zur Laufzeit, zur dauerhaften Konfiguration und für den Bootzeitpunkt für Kernel-Einstellungen aus
  und überprüfe anschließend den wirksamen Wert.
---

:::brief IPv4-Weiterleitung nach Neustart
Ein Hostinganbieter erhält nach einer Dienstmigration ein Änderungs-Ticket, da IPv4-Weiterleitung auf einem Linux-Gateway benötigt wird. Der Administrator im Bereitschaftsdienst aktiviert die Weiterleitung testweise, doch nach einem Neustart ist der Wert wieder null. Die Änderung muss Neustarts überstehen, leicht zu überprüfen sein und darf keine anderen Netzwerkeinstellungen verändern.
:::

## Kernelparameter und ihre Geltungsdauer

### Laufzeitsteuerung und dauerhafte Konfiguration

Linux stellt viele einstellbare Kernelwerte über den virtuellen Baum `/proc/sys` bereit. Das Dienstprogramm `sysctl` liest und schreibt diese Steuerwerte mit Namen in Punktnotation wie `net.ipv4.ip_forward`. Diese Einstellungen wirken sich auf den laufenden Kernel aus. Ein erfolgreicher Schreibvorgang zur Laufzeit erstellt nicht automatisch eine dauerhafte Konfigurationsdatei. Dieser Unterschied erklärt, warum ein während der Störungsbehebung geänderter Wert nach einem Neustart verschwinden kann.

Verwende `sysctl -n name`, um einen Wert ohne die Bezeichnung `name =` zu lesen. Verwende `sysctl name`, wenn die Bezeichnung dem Operator hilft, den zurückgegebenen Wert zu bestätigen. `sysctl -w name=value` wendet eine Änderung zur Laufzeit an. Die beschreibbaren Werte des Dienstprogramms hängen vom laufenden Kernel und seinen aktivierten Funktionen ab. Es kann nicht davon ausgegangen werden, dass ein in `/proc/sys` fehlender Parameter auf jedem Host vorhanden ist.

Für dauerhafte Einstellungen auf einem System mit systemd legst du lokale Zuweisungen in einer Datei `.conf` unter `/etc/sysctl.d/` ab. Der systemd-sysctl-Dienst liest diese Dateien früh während des Bootvorgangs ein. Das Format `sysctl.d` verwendet Schlüssel in Punktnotation oder durch Schrägstriche getrennt. Namen in Punktnotation sind von `sysctl`-Befehlen vertraut und verringern Übertragungsfehler, wenn derselbe Schlüssel in einem Störungs-Ticket und einer Konfigurationsdatei vorkommt.

### Vorrang und Aktivierung

Die Konfigurationspriorität ist wichtig, wenn ein Herstellerpaket oder eine ältere lokale Datei denselben Schlüssel setzt. Die Verzeichnisse werden in einer festgelegten Prioritätsreihenfolge berücksichtigt, und die Dateien werden lexikografisch sortiert. Ein späterer Dateiname kann eine frühere Zuweisung überschreiben. Eine gleichnamige lokale Datei in `/etc` überschreibt die Datei mit diesem Namen und niedrigerer Priorität. Suche vor einer Wertänderung in der aktiven Konfiguration und ermittle die wirksame Zuweisung. Andernfalls kann eine korrekte Änderung später in der Ladefolge unbemerkt überschrieben werden.

Das Bearbeiten einer Datei ändert den laufenden Kernel nicht. Wende eine einzelne Datei mit `sysctl -p /etc/sysctl.d/60-gateway.conf` an oder verwende, sofern unterstützt, den systemd-sysctl-Dienst, um die konfigurierten Werte neu zu laden. Bestätige den Wert nach der Anwendung und wiederhole die Prüfung nach einem kontrollierten Neustart, wenn die dauerhafte Speicherung zu den Abnahmekriterien der Änderung gehört. Setze einen erfolgreichen Dienststatus nicht mit dem Nachweis gleich, dass jeder gewünschte Schlüssel den erwarteten Wert hat.

### Kernel-Befehlszeile im Vergleich zu sysctl

Bootparameter werden dem Kernel vom Bootloader übergeben. Sie werden ausgewertet, bevor der normale Init-Prozess startet. Für einige Kerneloptionen gibt es keine entsprechende sysctl-Schnittstelle zur Laufzeit, und Modulparameter müssen möglicherweise angegeben werden, bevor ein Modul geladen wird. Die Kernel-Dokumentation beschreibt außerdem die Form `sysctl.*` für die Kernel-Befehlszeile, mit der ausgewählte sysctl-Werte gesetzt werden, bevor init geladen wird. Das ist ein Mechanismus für den Bootzeitpunkt und getrennt von einer dauerhaften Zuweisung mit `sysctl.d`.

Verwende einen Kernel-Befehlszeilenparameter, wenn die Einstellung die frühe Kernelinitialisierung beeinflussen muss oder die Dokumentation diese Schnittstelle vorgibt. Verwende eine sysctl-Datei für einen unterstützten Steuerwert `/proc/sys`, der beim Booten konsistent angewendet werden soll. Die beiden Mechanismen sind nicht austauschbar. Eine nicht unterstützte Schreibweise in der Befehlszeile kann ignoriert oder weitergereicht werden, während eine sysctl-Datei bei der Bootverarbeitung einen fehlenden Schlüssel melden kann.

### Sichere Änderungsplanung

Kernel-Einstellungen können sich auf jeden Prozess und jede Netzwerkschnittstelle eines Hosts auswirken. Halte den alten Wert, den angeforderten Wert, den Grund, den Geltungsbereich und die Rücksetzmethodik fest. Validiere die Syntax auf einem repräsentativen System oder während eines Wartungsfensters. Verwende für einen Test zuerst eine Änderung zur Laufzeit, wenn sich die Einstellung während des Betriebs sicher ändern lässt. Ist das Verhalten falsch, stelle den dokumentierten Wert wieder her, bevor du die dauerhafte Änderung vornimmst. Manche Einstellungen sind unumkehrbar oder haben erhebliche Nebenwirkungen. Lies daher immer die spezifische Dokumentation des Parameters, bevor du ihn änderst.

| Methode | Geeignet für | Geltungsdauer und Überprüfung |
|---|---|---|
| `sysctl -w` | Vorübergehender Test oder sofortige Änderung bei einer Störung | Nur im laufenden Kernel; lies den Schlüssel erneut aus |
| `/etc/sysctl.d/*.conf` | Unterstützter Wert, der beim Booten angewendet werden muss | Dauerhafte Konfiguration; neu laden und überprüfen, dann nach dem Neustart erneut überprüfen |
| Kernel-Befehlszeile des Bootloaders | Option für den frühen Bootvorgang oder dokumentierter Kernelparameter | Wirkt beim nächsten Neustart; prüfe `/proc/cmdline` und das resultierende Verhalten |

## Weiterleitung am Gateway anwenden

Das Ticket für das Gateway fordert IPv4-Weiterleitung an und nennt das Wartungsfenster. Halte zunächst den aktuellen Zustand fest und suche nach widersprüchlichen Zuweisungen:

```text
$ sysctl net.ipv4.ip_forward
net.ipv4.ip_forward = 0
$ grep -R --line-number 'net\.ipv4\.ip_forward' /etc/sysctl.conf /etc/sysctl.d /run/sysctl.d /usr/lib/sysctl.d 2>/dev/null
```

Die Ausgabe von `grep` dient als Hilfsmittel bei der Untersuchung. Sie belegt nicht, welche Zuweisung Vorrang hat, solange Dateinamen und Verzeichnispriorität nicht berücksichtigt wurden. Setzt eine frühere lokale Datei den Schlüssel, aktualisiert der Administrator die vorhandene Richtliniendatei, wenn das der Konvention des Teams entspricht. Andernfalls erstellt er eine Datei mit einem aussagekräftigen Namen, dessen Sortierreihenfolge die gewünschte Überschreibung festlegt. Für eine lokal verwaltete Gateway-Richtlinie schreibt der Administrator:

```text
# /etc/sysctl.d/60-gateway.conf
net.ipv4.ip_forward = 1
```

Wende die Einstellung vor einem Neustart an und prüfe sie:

```text
$ sudo sysctl -p /etc/sysctl.d/60-gateway.conf
net.ipv4.ip_forward = 1
$ sysctl -n net.ipv4.ip_forward
1
```

Die Befehlsausgabe bestätigt den aktuellen Wert. Sie belegt nicht, dass der Host Datenverkehr weiterleiten kann. Der Operator prüft zusätzlich die Schnittstellenadressen des Gateways, Routen, Firewall-Richtlinien und einen zulässigen Ende-zu-Ende-Test. Das sind getrennte Steuerungen. Eine aktivierte Weiterleitung ohne passende Filterrichtlinie könnte Datenverkehrswege freigeben, die das Ticket nicht genehmigt hat.

Schlägt der Test fehl, setze den dokumentierten Laufzeitwert zurück und korrigiere oder entferne die dauerhafte Zuweisung gemäß dem Änderungsmanagement. Benötigt ein Team vorübergehend einen einmaligen Test, ist eine reine Laufzeitänderung weniger dauerhaft und kann leichter vergessen werden. Eine dauerhafte Datei sollte nicht allein aus Bequemlichkeit verwendet werden. Ihr Geltungsbereich und ihre erwartete Geltungsdauer gehören ins Ticket.

Bei einer reinen Bootoption prüfst du die konfigurierte Befehlszeile des Bootloaders und verwendest das vom Betriebssystem unterstützte Verfahren zur Bootkonfiguration. Prüfe nach dem Neustart `/proc/cmdline`, um zu bestätigen, was übergeben wurde. Kernelparameter haben dokumentierte Namen und gültige Werte. Übernimm keine Option aus einer anderen Kernelversion, ohne zu prüfen, ob der aktuelle Kernel sie erkennt. Die Kernel-Dokumentation weist darauf hin, dass die Auswertung der Befehlszeile bei `--` endet; Argumente nach diesem Trennzeichen werden an init übergeben und nicht als Kerneloptionen behandelt.

Der Abschlussvermerk nennt den wirksamen Wert, die Quelldatei oder Bootoption, die ihn festlegt, die durchgeführte Überprüfung und alle abgeschlossenen Netzwerkprüfungen. Ein hilfreicher Vermerk nennt außerdem die Datei für das Zurücksetzen oder den vorherigen Wert. Das beschleunigt die nächste Störungsbehebung, weil Administratoren Konfigurationsabweichungen von einer fehlgeschlagenen Anwendung der Änderung unterscheiden können.

Die Linux-Kernel-Dokumentation beschreibt einen besonderen Nebeneffekt von Änderungen an `net.ipv4.ip_forward`. Der Wechsel setzt IPv4-Parameter auf die Standardwerte für Hosts oder Router zurück. Halte auf dem Test-Gateway die relevanten IPv4-Werte sowie die Weiterleitungs- und Firewallregeln fest. Prüfe nach dem Laden der Datei die vom Gateway benötigten Einstellungen, etwa den Reverse Path Filter. Teste danach einen erlaubten Transitfluss. Auch das Zurücksetzen des Weiterleitungswerts kann erneut Standardwerte laden. Wende die dokumentierten lokalen Einstellungen in der auf dem Test-Host geprüften Reihenfolge an. Die Werte im Gateway-Beispiel und in der Terminalübung sind simuliert.

```oca-lab
{
  "id": "lfcs-001-gateway",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Aktuellen Weiterleitungswert lesen",
  "prompt": "Schreibgeschützte Terminalsimulation. Die Ausgabe zeigt den Zustand nach dem Laden der lokalen Einstellungen.",
  "promptText": "[learner@gateway ~]$",
  "hostTitle": "learner@gateway:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation. Die Ausgabe zeigt den Zustand nach dem Laden der lokalen Einstellungen.",
  "tasks": [
    {
      "id": "read-live",
      "prompt": "Nur den aktuellen IPv4-Weiterleitungswert ausgeben.",
      "hint": "sysctl -n net.ipv4.ip_forward verwenden.",
      "accept": [
        "^sysctl\\s+\\-n\\s+net\\.ipv4\\.ip_forward$"
      ]
    }
  ],
  "commands": {
    "sysctl -n net.ipv4.ip_forward": "1"
  }
}
```

## Risiken der Weiterleitungsregeln

- **Einen Laufzeitwert ändern und annehmen, dass er dauerhaft erhalten bleibt.** Lege unterstützte, langfristige Einstellungen in der passenden Konfigurationsdatei ab und überprüfe sie nach einem Neustart.
- **Eine Datei bearbeiten, ohne sie anzuwenden.** Lade die Einstellung mit dem dokumentierten Werkzeug neu und lies dann den aktiven Wert aus.
- **Die Reihenfolge ignorieren.** Suche nach doppelten Zuweisungen und mache dich mit der Verzeichnis- und Dateinamenpriorität vertraut, bevor du eine weitere Datei hinzufügst.
- **Einen sysctl-Wert für einen Bootparameter halten.** Prüfe die spezifische Kernel-Dokumentation und verwende die für diesen Steuerwert dokumentierte Schnittstelle.
- **Weiterleitung aktivieren, ohne die Paketfilterrichtlinie zu prüfen.** Bestätige Routing- und Firewall-Änderungen gemeinsam im genehmigten Geltungsbereich.
- **Annehmen, ein erfolgreicher Schreibvorgang beweise den fehlerfreien Dienstbetrieb.** Überprüfe das gewünschte Verhalten unabhängig vom Kernelwert.

:::exam-lens Laufzeit, dauerhafte Einstellung oder Bootvorgang
- Unterscheide sofortige Änderungen zur Laufzeit von dauerhaften Einstellungen, die beim Booten geladen werden.
- Wähle eine Kernel-Befehlszeilenoption, wenn sie für die frühe Initialisierung erforderlich ist.
- Lies und setze einen Kernelparameter mit `sysctl` und überprüfe den resultierenden Wert.
- Erkenne, dass die Konfigurationspriorität dazu führen kann, dass eine Zuweisung eine andere überschreibt.
:::

## Nachweise für die Gateway-Änderung

- `sysctl` stellt unterstützte Steuerwerte zur Laufzeit unter `/proc/sys` bereit.
- Eine Änderung zur Laufzeit erstellt nicht automatisch eine dauerhafte Konfiguration.
- Lokale dauerhafte Einstellungen gehören auf systemd-Systemen üblicherweise in `/etc/sysctl.d/*.conf`.
- Dateireihenfolge und Verzeichnispriorität können den wirksamen Wert bestimmen.
- Kernel-Befehlszeilenparameter dienen Anforderungen beim Booten und haben eigene Auswertungsregeln.
- Überprüfe sowohl den Parameterwert als auch das von der Änderung geforderte Betriebsverhalten.
