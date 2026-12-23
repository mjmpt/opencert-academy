---
exam: lfcs
lang: de
id: lfcs-l-026
title: Leistung und Dienstsymptome unter Linux diagnostizieren
summary: Eine nachvollziehbare Beweiskette mit Statistiken zu Auslastung, Prozessen, Speicher, Paging, CPU und Geräten erstellen.
---

:::brief Terminservice wird in der Schicht langsam
Eine regionale Klinik meldet, dass ihr Terminservice jeden Morgen langsam reagiert. Der Dienst bleibt aktiv, und ein Neustart hilft nur kurzzeitig. Der Administrator muss feststellen, ob CPU-Scheduling, Speicherdruck, blockierte E/A oder ein einzelner Prozess verantwortlich ist, bevor er den Dienst oder die Hostkonfiguration ändert.
:::

## Indikatoren für Prozesse, CPU, Speicher und Datenträger

Leistungsbefehle beantworten unterschiedliche Fragen und beobachten unterschiedliche Zeiträume. `uptime` und `top` zeigen Load Averages, aber ein Load Average ist kein CPU-Auslastungsprozentsatz. Unter Linux tragen ausführbare Aufgaben und Aufgaben im nicht unterbrechbaren Ruhezustand zur Last bei. Vergleichen Sie die Last mit der Anzahl verfügbarer CPU-Kerne und prüfen Sie CPU- und Prozesszustände, bevor Sie auf eine Überlastung der Prozessoren schließen. Eine hohe Last bei erheblicher CPU-Leerlaufzeit kann auf viele auf E/A wartende Aufgaben hinweisen.

`top` zeigt eine sich ändernde Zusammenfassung und Prozessliste. Die CPU-Felder unterscheiden Benutzerarbeit, Kernelarbeit, Leerlaufzeit, E/A-Wartezeit und, sofern verfügbar, Steal Time virtueller Maschinen. Der Prozessbereich kann einen CPU-intensiven Prozess oder Aufgaben in Zuständen wie laufend, wartend, nicht unterbrechbar wartend, angehalten oder Zombie identifizieren. Speicherfelder müssen sorgfältig interpretiert werden: Die virtuelle Größe ist nicht dasselbe wie der residente physische Speicher. `RES` beschreibt den residenten Speicher, während `VIRT` den Adressraum umfasst, der reserviert oder zugeordnet sein kann. Der Speicherdruck des Systems sollte anhand des verfügbaren Speichers und der Paging-Aktivität beurteilt werden, nicht indem allein wenig freier Speicher als Notfall gewertet wird.

`vmstat` erfasst Prozesswarteschlangen, Speicher, Paging, Block-E/A und CPU-Aktivität. Im ersten Bericht beziehen sich die Raten auf die Zeit seit dem Booten. Spätere Raten decken das Intervall zwischen den Stichproben ab. Ein Befehl wie `vmstat 2 6` liefert sechs Berichte im Abstand von zwei Sekunden. Verwenden Sie die wiederholten Zeilen zur Beurteilung des aktuellen Verhaltens, statt einen langfristigen Durchschnitt mit einem aktuellen Vorfall zu verwechseln. Anhaltende Werte ungleich null für Swap-In und Swap-Out können eine Diagnose von Speicherdruck stützen, aber Swapping kann bei manchen Workloads normal sein. Setzen Sie es in Beziehung zu Latenz und verfügbarem Speicher.

`iostat` meldet CPU- und Geräte-E/A-Statistiken. Verwenden Sie `iostat -xz 2 5` für erweiterte Gerätestatistiken in wiederholten Intervallen, sofern die installierte sysstat-Version diese Flags unterstützt. Der erste Bericht deckt im Allgemeinen den Zeitraum seit dem Systemstart ab; spätere Berichte decken jeweils ein Intervall ab. Geräteauslastung und latenzbezogene Felder helfen dabei, einen stark ausgelasteten oder langsamen Speicherpfad zu erkennen. Ein hoher Auslastungswert allein beweist nicht, dass eine bestimmte Anwendung blockiert ist, und virtualisierter Speicher kann Metriken mit anderer Bedeutung bereitstellen. Setzen Sie die Werte in Beziehung zum Prozessverhalten und zu den Anfragezeiten des Dienstes.

Die Prozessprüfung kann die Ursache eingrenzen. `ps -eo pid,ppid,stat,%cpu,%mem,comm --sort=-%cpu` erstellt eine Prozessmomentaufnahme, sortiert nach CPU-Nutzung. Dies ist eine Momentaufnahme, während `top` dynamisch ist. `systemctl status` bestätigt die Sicht des Dienstmanagers und den Hauptprozess. Das Dienstjournal kann wiederkehrende Zeitüberschreitungen oder Anwendungsfehler aufdecken. Eine aktive Unit kann dennoch langsame oder falsche Antworten liefern; der Dienststatus ist kein Leistungstest.

| Symptom | Hilfreiches erstes Werkzeug | Was damit festgestellt werden kann | Weiteres Vorgehen |
|---|---|---|---|
| Ein Prozess scheint CPU-intensiv zu sein | `top` oder sortiertes `ps` | CPU-Anteil und Zustand des Prozesses | Wiederholte Stichproben und Dienstprotokolle vergleichen |
| Die Last steigt, während die CPU im Leerlauf ist | `vmstat`, `top` | Ausführbare und blockierte Warteschlangen, E/A-Wartezeit | `iostat` und den Kontext blockierter Aufgaben prüfen |
| Der Speicher scheint knapp zu sein | `top`, `vmstat` | Verfügbarer Speicher und Paging-Trend | Swap-Aktivität mit der Latenz in Beziehung setzen |
| Anfragen pausieren während Speicheraktivität | `iostat` | Geräteaktivität und Intervalltrends | Gerätebefunde mit Anwendungszeiten abgleichen |
| Der Dienst meldet aktiv, aber Benutzer sehen Fehler | `systemctl`, `journalctl` | Managerstatus und aktuelle Anwendungsausgaben | Dienstendpunkt und Abhängigkeiten testen |

## Messung und Vergleich im Störungsfenster

Die Klinik meldet um 09:00 Uhr eine Verlangsamung. Erfassen Sie zunächst einen Ausgangswert und wiederholen Sie die Messungen während des Zeitraums mit Symptomen. Installieren Sie keine Werkzeuge und ändern Sie keine Prozesslimits, bevor Sie festgestellt haben, was auf dem Host geschieht. Wenn `sysstat` bereits installiert ist, erfassen Sie Stichproben in kurzen Intervallen:

```sh
uptime
top -b -n 3 -d 2
vmstat 2 6
iostat -xz 2 5
ps -eo pid,ppid,stat,%cpu,%mem,comm --sort=-%cpu | head
systemctl status appointments.service
journalctl -u appointments.service --since "09:00" --no-pager
```

Die Raten in der ersten `vmstat`-Zeile fassen den Zeitraum seit dem Systemstart zusammen. Bewerten Sie die Raten der folgenden fünf Intervalle für die Verlangsamung. Angenommen, die späteren Zeilen zeigen eine anhaltende Anzahl blockierter Prozesse und CPU-Leerlaufzeit, während die Geräteberichte ein Volume zeigen, das ständig ausgelastet ist. Diese Kombination weist auf einen E/A-Pfad hin, der untersucht werden sollte. Sie beweist noch nicht, dass der Terminprozess die Ursache ist. Prüfen Sie, ob sich der Dienstprozess im nicht unterbrechbaren Ruhezustand befindet, untersuchen Sie den betreffenden Mount und den Zustand des Speichers mit den zugelassenen Werkzeugen der Plattform und gleichen Sie das Gerät mit den Anwendungsprotokollen ab.

Wenn stattdessen ein Prozess über mehrere Stichproben hinweg nahezu die gesamte verfügbare CPU verbraucht, notieren Sie seine PID, seinen Befehl und seinen Elternprozess. Bestätigen Sie mit `systemctl status` und Prozessdetails, dass er zum erwarteten Dienst gehört. Untersuchen Sie die Anwendungsprotokolle auf eine Anfrageschleife oder wiederholte Arbeit. Beenden Sie einen Prozess nicht allein deshalb, weil er an erster Stelle steht: Ein kurzer, legitimer Stapelverarbeitungslauf kann eine Stichprobe vorübergehend dominieren. Wenn es sicher ist und das Vorfallverfahren es erlaubt, sichern Sie Belege, bevor Sie Korrekturmaßnahmen ergreifen.

Wenn Speicherdruck vermutet wird, vergleichen Sie `MemAvailable` im Zeitverlauf mit den Raten für Swap-In und Swap-Out. Verwenden Sie die Spalte `free` nicht als einziges Signal. Linux nutzt ansonsten ungenutzten RAM als Cache, und ein Teil dieses Caches kann zurückgewonnen werden. Ein großer residenter Speicherbedarf kann bei einer cacheintensiven Anwendung erwartbar sein. Stellen Sie fest, ob Paging mit für Benutzer sichtbaren Verzögerungen zusammenfällt und ob ein oder mehrere Prozesse für den residenten Speicherbedarf verantwortlich sind.

Halten Sie den Vorfall reproduzierbar fest: Erfassen Sie den Zeitpunkt, die genauen Befehle und Intervalle, die Anzahl der CPU-Kerne des Hosts, den Dienstnamen und eine kleine Auswahl repräsentativer Ausgaben. Die Leistung ist zeitabhängig, daher ist eine einzelne Momentaufnahme nach Ende des Problems ein schwacher Beleg. Wiederholen Sie dieselbe Messung während einer ruhigen Zeit zum Vergleich. Nehmen Sie anschließend über den Änderungsprozess eine gezielte Änderung vor und messen Sie erneut. So lässt sich eine tatsächliche Verbesserung von einer zufälligen Änderung der Workload unterscheiden.

Das procps-ng-Handbuch zu `vmstat` beschreibt `-y` zum Auslassen des ersten Berichts. Standardmäßig enthält der erste Bericht für als Raten ausgegebene Zähler Durchschnittswerte seit dem Booten. Prozess- und Speicherfelder sind auch in der ersten Zeile Momentaufnahmen. Mit `-t` lassen sich spätere Proben über Zeitstempel mit dem Anfragenprotokoll abgleichen. Vergleiche gleich lange Intervalle, bevor du Änderungen bei Paging oder CPU-Wartezeit einordnest.

```console
$ vmstat -yt 2 6
```

## Fehlschlüsse aus einer einzelnen Messung

- **Load Average als CPU-Prozentsatz interpretieren.** Die Last umfasst Aufgaben, die im nicht unterbrechbaren Ruhezustand warten. Vergleichen Sie sie mit dem CPU-Zustand und den blockierten Aufgaben.
- **Anfangsraten von `vmstat` als aktuell behandeln.** Verwenden Sie die folgenden Ratenmessungen für das Störungsfenster.
- **`VIRT` mit physischem RAM gleichsetzen.** Prüfen Sie die Werte für residenten und verfügbaren Speicher und bestätigen Sie Speicherdruck anhand der Paging-Trends.
- **Eine Festplatte anhand eines einzelnen `iostat`-Berichts diagnostizieren.** Der erste Bericht deckt einen längeren Zeitraum ab. Verwenden Sie Intervallberichte und setzen Sie sie mit dem betroffenen Dienst in Beziehung.
- **Einen aktiven, aber langsamen Dienst zuerst neu starten.** Ein Neustart vernichtet nützliche Prozessbelege und kann ein Speicher- oder Abhängigkeitsproblem verbergen. Erfassen Sie vor der Behebung Messwerte.
- **Annehmen, dass der höchstplatzierte Prozess schuld ist.** Eine Momentaufnahme kann einen kurzen Stapelverarbeitungslauf erfassen. Vergleichen Sie mehrere Intervalle und bestätigen Sie Prozesszugehörigkeit und Verhalten.

:::exam-lens Momentaufnahme und Intervallstatistik unterscheiden
- Ordnen Sie jedes Werkzeug den Belegen zu, die es meldet: Prozessmomentaufnahme, Live-Ansicht, Intervalle der virtuellen Speicherverwaltung oder Geräte-E/A.
- Lesen Sie wiederholte Stichproben und unterscheiden Sie Werte seit dem Systemstart von Werten des aktuellen Intervalls.
- Setzen Sie Last, CPU-Zustand, Speicherdruck und Speicheraktivität zueinander in Beziehung, statt aus einer einzelnen Metrik auf die Ursache zu schließen.
- Verwenden Sie Status und Protokolle von systemd, um einen Dienst zu untersuchen, ohne den aktiven Zustand mit gesunder Leistung zu verwechseln.
:::

## Vor und nach der Änderung messen

- Stellen Sie fest, wann das Symptom auftritt, und erfassen Sie während dieses Zeitraums wiederholbare Stichproben.
- Load Average, CPU-Auslastung, freier Speicher und Geräteauslastung beschreiben unterschiedliche Zustände.
- Die ersten Berichte von `vmstat` und `iostat` können den Verlauf seit dem Systemstart abdecken; spätere Berichte verwenden das angeforderte Intervall.
- `top` und `ps` helfen dabei, Belege auf Prozessebene zu erkennen, erfordern jedoch wiederholte Beobachtung.
- Setzen Sie Hostmetriken mit Dienstprotokollen und Anfrageverhalten in Beziehung, bevor Sie eine Änderung vornehmen.
