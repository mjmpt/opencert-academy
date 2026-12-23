---
exam: lfcs
lang: de
id: lfcs-l-023
title: Blockgeräteaktivität auslesen, bevor der Speicher geändert wird
summary: Verwenden Sie gerätebezogene Zähler mit Intervall, um anhaltenden Speicherdruck von einer irreführenden Momentaufnahme
  zu unterscheiden.
---

:::brief Backups bremsen einen Speicher-Host
Ein regionaler Gehaltsabrechnungsdienst meldet langsame Exporte während des morgendlichen Abschlusses. Die virtuelle Maschine hat zwei Blockgeräte, eines für das Betriebssystem und eines für Datenbankdateien. Der diensthabende Administrator muss feststellen, welches Gerät ausgelastet ist und ob der Druck anhält, bevor er eine Speicheränderung anfordert.
:::

## Blockzähler, Latenz und Intervallmessung

### Raten beobachten, nicht nur Summen

Linux stellt Blockgerätezähler über `/proc/diskstats` und `/sys/block/<device>/stat` bereit. Dabei handelt es sich um kumulative Zähler. Eine hohe Zahl allein sagt nicht aus, ob eine Festplatte gerade langsam ist. Eine Festplatte, die seit Monaten eine ausgelastete Datenbank bedient, hat naturgemäß höhere Summen als eine neu hinzugefügte Festplatte. Vergleichen Sie zwei Momentaufnahmen mit bekanntem Zeitabstand oder verwenden Sie ein Werkzeug wie `iostat`, das Intervallwerte berechnet.

Der erste Bericht von `iostat` kann Durchschnittswerte enthalten, die seit dem Systemstart aufgelaufen sind. Nachfolgende Berichte zeigen die Aktivität während des angeforderten Intervalls. Bestimmen Sie bei einem laufenden Vorfall das Intervall im Befehl und stellen Sie keine Diagnose allein anhand eines Durchschnittswerts seit dem Systemstart. Wählen Sie ein ausreichend langes Stichprobenfenster, das das Symptom erfasst, aber kurz genug ist, um es mit dem Exportauftrag und anderer Überwachung in Beziehung zu setzen.

### Zusammengehörige Messwerte gemeinsam interpretieren

`iostat -xz` meldet die Gerätenutzung und erweiterte Messwerte. `r/s` und `w/s` zeigen die abgeschlossenen Lese- und Schreibvorgänge pro Sekunde. `rkB/s` und `wkB/s` zeigen den Durchsatz. `await` ist die durchschnittliche Zeit in Millisekunden für E/A-Anforderungen, einschließlich Wartezeit in der Warteschlange und Bedienzeit. `aqu-sz` gibt die durchschnittliche Länge der Warteschlange an. `%util` ist der Prozentsatz der verstrichenen Zeit, in der E/A-Anforderungen an das Gerät ausgegeben wurden.

Keine einzelne Spalte beweist, dass eine Festplatte den Engpass darstellt. Ein hoher Durchsatz kann bei einer sequenziellen Sicherung normal sein. Ein hoher Wert für `await` bei geringer Auslastung kann auf ein anderes Problem hinweisen, etwa einen Speicherpfad oder ein virtualisiertes Backend. Auf Geräten, die Anforderungen parallel verarbeiten, bedeutet `%util` nahe 100 Prozent nicht, dass das Gerät einen universellen maximalen Durchsatz erreicht hat. Vergleichen Sie dasselbe Gerät über einen längeren Zeitraum, prüfen Sie die Latenz der Anwendung und berücksichtigen Sie den Aufbau der Speicherplattform.

Die Zähler des Kernels erfassen Aktivitäten auf einer Blockschicht. Anforderungen können zusammengeführt werden, und eine Anforderung kann device mapper, eine virtuelle Festplatte und ein physisches Gerät durchlaufen. Die Zähler einer Partition und die Zähler ihrer übergeordneten Festplatte beschreiben zusammenhängende Ansichten der Arbeit. Addieren Sie sie nicht, als wäre dadurch unabhängig voneinander Kapazität verbraucht worden. Wählen Sie die Geräteschicht aus, die der untersuchten Fragestellung entspricht.

Normalisieren Sie beim Vergleich von Systemen das Erfassungsfenster und die Gerätefunktion. Ein ausgelastetes Datenbankvolume sollte nicht mit einer inaktiven Systemstartfestplatte verglichen werden, als hätten beide dasselbe erwartete Profil. Halten Sie fest, ob die Stichprobe eine Sicherung, einen Scrub, einen Snapshot-Vorgang oder planmäßige Wartungsarbeiten umfasst. Bei einem netzwerkgestützten Volume zeigen die Hostzähler die Blockanforderungen des Gasts und machen mögliche Backend-Konflikte möglicherweise nicht sichtbar. Prüfen Sie diese Schicht anhand der Volume-Telemetrie des Anbieters.

### Zähler haben Grenzen

E/A-Felder des Kernels sind im Allgemeinen kumulativ und werden beim Systemstart, beim erneuten Einbinden eines Geräts, bei einer Neuinitialisierung oder bei einem Zählerüberlauf zurückgesetzt. Ein Feld, die aktuell laufenden E/A-Vorgänge, ist eine Messgröße und keine kumulative Summe. Ein Überwachungsskript, das Momentaufnahmen voneinander abzieht, sollte einen Zählerreset oder Geräteaustausch erkennen. Ein negativer Differenzwert bedeutet keine negative Arbeitslast; verwerfen Sie diese Stichprobe und legen Sie eine neue Ausgangsbasis fest.

Die Kernel-Dokumentation erläutert die Felder und weist darauf hin, dass Zähler ohne Sperren aktualisiert werden, weshalb geringfügige Abweichungen bei der Erfassung auftreten können. Eine exakte Übereinstimmung zwischen Partitionen und der gesamten Festplatte ist keine sinnvolle Anforderung bei einem Vorfall. Verwenden Sie stattdessen Trends und bestätigende Anwendungssignale.

### Beobachtungsmethoden vergleichen

| Methode | Beste Verwendung | Einschränkung |
|---|---|---|
| `iostat -xz 2 6` | Für Menschen lesbare Intervallansicht über mehrere Geräte hinweg | Die Ausgabe muss im Kontext der Arbeitslast und der Plattform betrachtet werden |
| `/proc/diskstats` | Momentaufnahmen vieler Geräte über eine Kernel-Schnittstelle | Die Felder sind niedrigschwellig und müssen sorgfältig ausgewertet werden |
| `/sys/block/DEVICE/stat` | Überwachung einer kleinen, bekannten Gruppe von Geräten | Das Auslesen vieler Dateien verursacht gerätebezogenen Mehraufwand |
| Latenzmetriken der Anwendung | Bestätigung der Auswirkungen für Benutzer | Identifizieren für sich genommen nicht das Blockgerät |

## I/O-Daten während des Backups sammeln

Ordnen Sie zuerst die eingehängten Dateisysteme den Blockgeräten zu. Wenn der Datenbankpfad ein logisches Volume ist, untersuchen Sie den Gerätestapel, bevor Sie die zu überwachende Schicht auswählen. Erfassen Sie dann während des Meldezeitraums eine Stichprobe mit Intervall:

```sh
lsblk -o NAME,TYPE,FSTYPE,MOUNTPOINTS
iostat -xz 2 6
```

Der Befehl gibt zunächst einen Bericht und danach alle zwei Sekunden einen weiteren aus, insgesamt sechs Berichte. Notieren Sie den Gerätenamen, das Zeitfenster sowie Start- und Abschlusszeit des Exports. Falls `iostat` nicht verfügbar ist, installieren Sie das `sysstat`-Paket der Distribution über den genehmigten Paketprozess, statt eine Binärdatei aus einer nicht verifizierten Quelle herunterzuladen.

Nehmen wir an, das Datenbankvolume ist `vdb` zugeordnet. Während vier aufeinanderfolgender Intervalle zeigt `vdb` einen hohen Schreibdurchsatz, einen höheren Wert für `await` und eine wachsende Warteschlange, während der Gehaltsabrechnungsexport läuft. Die Festplatte des Betriebssystems bleibt größtenteils inaktiv. Die Antwortzeit der Anwendung steigt im selben Zeitfenster und sinkt nach Abschluss des Exports. Diese Belege sprechen für einen Zusammenhang mit der Speicherarbeitslast. Sie beweisen für sich genommen weder einen Festplattendefekt noch rechtfertigen sie eine Änderung der Größe. Prüfen Sie das Schreibverhalten der Datenbank, den verfügbaren Dateisystemspeicherplatz, die Metriken des Hypervisors oder Cloud-Volumes sowie die dokumentierten Grenzen des Speicherdienstes, bevor Sie eine Änderung vorschlagen.

Für einen skriptgesteuerten Trend lesen Sie den sysfs-Zähler eines bekannten Geräts zweimal aus und speichern Sie die Zeitstempel. Weisen Sie einem einzelnen Feldindex keine feste Bedeutung zu, ohne die Version der Kernel-Schnittstelle und die Felddefinition zu dokumentieren. Bevorzugen Sie einen etablierten Collector, wenn bereits einer eingesetzt wird. Wenn Sie einen Collector schreiben, berechnen Sie Differenzen nur dann, wenn die Geräteidentität stabil ist und alle kumulativen Zähler nicht zurückgesetzt wurden. Bewahren Sie Rohmessungen auf, damit spätere Prüfer die Ratenberechnung nachvollziehen können.

Geben Sie bei der Prüfung einer Änderung die Beobachtung präzise wieder: „Zwischen 09:14 und 09:20 UTC stiegen die Datenbankschreibvorgänge zusammen mit der Wartezeit der Anforderungen auf dem Datenvolume, während die Systemfestplatte inaktiv blieb.“ Fügen Sie den Befehl, das Intervall, die Gerätezuordnung und die Anwendungsmetrik hinzu. Das ist aussagekräftiger als „Die Festplatte ist langsam“, weil die Belege und ihre Grenzen genannt werden. Einer Kapazitätsänderung sollte eine gesonderte Prüfung der Arbeitslast, Redundanz, Kosten und Rollback-Bedingungen vorausgehen.

Halten Sie die Beobachtung während der Diagnose schreibgeschützt. Vermeiden Sie synthetische Schreibbenchmarks auf einem Produktionsdateisystem, um eine Beschwerde nachzustellen. Ein Benchmark kann zusätzliche Last erzeugen, Caches verändern und die gemessene Arbeitslast beeinträchtigen. Verwenden Sie zuerst vorhandene Zähler und Anwendungs-Traces. Wenn ein kontrollierter Benchmark erforderlich ist, planen Sie ihn für ein Wartungsfenster, vereinbaren Sie ein sicheres Testziel und holen Sie die Genehmigung des Dienstverantwortlichen ein.

Das sysstat-Handbuch zu `iostat` dokumentiert `-y`, um bei mehreren Intervallberichten den ersten Bericht mit Werten seit dem Booten auszulassen. Nutze dies für ein kurzes aktuelles Zeitfenster und speichere Messzeit sowie Geräteidentität mit dem Bericht. Ein Anstieg von `await` kann Warte- und Bearbeitungszeit einschließen. Vergleiche ihn mit den Zeitmessungen der Anwendung aus demselben Fenster und verwende eine ruhige Phase als Referenz.

```console
$ iostat -yxz 2 6
```

## Durchschnittswerte, Auslastung und Geräteschichten

- **Kumulative Summen als aktuelle Raten lesen.** Vergleichen Sie zeitlich getrennte Stichproben oder verwenden Sie eine Intervallausgabe.
- **Nur den ersten Bericht von `iostat` verwenden.** Betrachten Sie ihn als Ansicht seit dem Systemstart und prüfen Sie spätere Intervalle.
- **`%util` als universelles Sättigungsmaß bezeichnen.** Interpretieren Sie den Wert zusammen mit Warteschlange, Latenz, Durchsatz und Geräteparallelität.
- **Partitions- und Gesamtgerätezähler addieren.** Sie können sich überschneidende E/A auf unterschiedlichen Schichten beschreiben.
- **Resets nach erneutem Einbinden eines Geräts ignorieren.** Erkennen Sie einen niedrigeren Zählerstand und legen Sie eine neue Ausgangsbasis fest.
- **Allein aus einem Zusammenhang auf einen Hardwarefehler schließen.** Bestätigen Sie den Speicherpfad und die Anwendungsbelege vor einer Eskalation.

:::exam-lens Bedeutung der Messgrößen erklären
- Kernel-Blockstatistiken finden und ein intervallorientiertes Berichtswerkzeug identifizieren.
- Vorgänge, Durchsatz, Warteschlange, Wartezeit und Auslastung als zusammenhängende Signale vergleichen.
- Erklären, warum kumulative Zähler eine mit Zeitstempel versehene Ausgangsbasis benötigen.
- Die Geräteschicht auswählen, die dem untersuchten Speicherpfad entspricht.
:::

## Datenträgermessungen mit Anfragen abgleichen

- Kernel-Blockstatistiken sind über `/proc/diskstats` und sysfs verfügbar.
- Intervallmessungen zeigen das aktuelle Verhalten deutlicher als Gesamtwerte über die gesamte Laufzeit.
- `await`, Warteschlangentiefe, Durchsatz und Auslastung müssen im Kontext der Arbeitslast betrachtet werden.
- Zähler von Partitionen und übergeordneten Geräten können sich überschneiden.
- Eine sorgfältige Vorfalldokumentation verknüpft Gerätemessungen mit den Auswirkungen auf die Anwendung und dem Zeitpunkt.
