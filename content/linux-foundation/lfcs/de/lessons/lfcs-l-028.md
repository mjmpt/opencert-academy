---
exam: lfcs
lang: de
id: lfcs-l-028
title: Den durch Dateisystem verursachten Speicherplatzmangel finden und beheben
summary: Blockerschöpfung von Inode-Erschöpfung unterscheiden, große Speicherverbraucher sicher lokalisieren und eine nachhaltige
  Bereinigungs- oder Kapazitätsmaßnahme auswählen.
---

:::brief Protokollschreibvorgänge scheitern bei vollem Dateisystem
Ein Überwachungsserver lehnt neue Protokolldateien ab und meldet, dass auf seinem Root-Dateisystem kein Speicherplatz verfügbar ist. Das Dashboard zeigt mehrere große Verzeichnisse, aber ein Administrator weiß nicht, ob der Fehler durch Datenblöcke, erschöpfte Inodes, gelöschte Dateien, die noch geöffnet sind, oder einen vollen separaten Einhängepunkt verursacht wird. Das Änderungs-Ticket verlangt eine sichere Diagnose und einen Bereinigungsplan, der Prüfungsnachweise bewahrt.
:::

## Blockbelegung, Inodes und Verzeichnisgrößen

### Beginnen Sie mit dem Dateisystem, das den fehlerhaften Pfad enthält

Die Diagnose von Speicherplatzmangel beginnt mit dem Pfad, bei dem der Fehler aufgetreten ist. `df` meldet die Belegung eingehängter Dateisysteme. Wenn Sie ein Verzeichnis wie `/var/log` übergeben, wird das Dateisystem abgefragt, das diesen Pfad enthält. Dieses kann sich von dem Dateisystem unterscheiden, das `/` enthält. Auf einem Rechner kann insgesamt freier Speicherplatz vorhanden sein, während ein kleines, dediziertes Dateisystem voll ist. Notieren Sie vor der Suche nach großen Dateien den Einhängepunkt, den verfügbaren Speicherplatz und den Prozentwert für den fehlerhaften Pfad.

Für Administratoren ist eine menschenlesbare Ausgabe praktisch, für Vergleiche und Automatisierung eignen sich einheitliche Einheiten besser. GNU `df -h` verwendet lesbare Einheiten. `df -P` fordert ein portables zeilenorientiertes Format an, das sich in Skripten leichter auswerten lässt. `df -i` meldet die Inode-Belegung statt der Datenblöcke. Inodes repräsentieren Dateisystemobjekte. Ein Dateisystem kann noch über freie Datenblöcke verfügen und trotzdem beim Erstellen von Dateien scheitern, wenn keine freien Inodes mehr vorhanden sind. Das geschieht oft, weil eine Arbeitslast viele winzige Dateien erstellt hat.

`df` beschreibt die Belegungsabrechnung des Dateisystems, aber nicht, welches Verzeichnis den Speicherplatz belegt. `du` schätzt den von Dateien und Verzeichnissen belegten Speicherplatz, die der Befehl durchsuchen kann. Die Ergebnisse können von `df` abweichen, weil Zugriffsrechte, Dateisystemgrenzen, Hardlinks, zugewiesene Blöcke, Sparse-Dateien und geöffnete, aber gelöschte Dateien eine Rolle spielen. Verwenden Sie die beiden Befehle für unterschiedliche Fragen: `df` identifiziert das eingeschränkte Dateisystem, und `du` hilft, sichtbare Verzeichnisse mit hohem Speicherverbrauch zu finden.

### Blöcke, Inodes und zugewiesener Speicherplatz

Eine reguläre Datei hat eine logische Länge, aber das Dateisystem weist Speicher in Blöcken zu. Sparse-Dateien können eine große scheinbare Größe haben und dennoch weniger zugewiesene Blöcke belegen. Umgekehrt bedeuten Dateisystemmetadaten und Belegungsaufwand, dass Verzeichnissummen nicht immer dem vom Dateisystem gemeldeten belegten Speicherplatz entsprechen. `du` meldet standardmäßig die Gerätenutzung; `du --apparent-size` fordert stattdessen die logische Größe an. Wählen Sie die Messgröße, die zur Frage im Störungsfall passt.

Die Erschöpfung von Inodes unterscheidet sich von der Erschöpfung von Bytes. Millionen kleiner Cache-Einträge können Inodes verbrauchen, obwohl sie nur einen bescheidenen Anteil der Kapazität belegen. Prüfen Sie `df -i` für den betreffenden Einhängepunkt. Ermitteln Sie anschließend mit einer begrenzten Suche und unter Berücksichtigung der Zugriffsrechte, in welchen Verzeichnissen besonders viele Dateien liegen. Löschen Sie Dateien nicht allein deshalb, weil der Inode-Prozentwert hoch ist. Ermitteln Sie, welcher Anwendung sie gehören und ob sie sicher neu erstellt oder entfernt werden können.

Eine gelöschte Datei kann weiterhin Blöcke belegen, solange ein Prozess ihren Dateideskriptor geöffnet hält. Sie erscheint dann nicht mehr bei einer gewöhnlichen Verzeichnissuche. Daher wird sie möglicherweise von `du` nicht erfasst, obwohl `df` weiterhin einen hohen Wert meldet. Ermitteln Sie mit genehmigten Host-Werkzeugen, welcher Prozess den gelöschten Dateideskriptor geöffnet hält. Klären Sie anschließend, ob ein kontrollierter Neustart des Dienstes oder ein anwendungsspezifisches erneutes Öffnen sicher ist. Weitere Dateien zu löschen gibt diese Blöcke erst frei, wenn der Deskriptor geschlossen wird.

### Untersuchen Sie den Vorfall, ohne ihn zu verschlimmern

Umfangreiche rekursive Suchläufe können die E/A-Last auf einem bereits belasteten Rechner erhöhen. Beginnen Sie mit einigen relevanten Pfaden und beschränken Sie die Suche auf das betreffende Dateisystem. `du -x` bleibt auf einem Dateisystem. `du --max-depth=1` liefert eine Zusammenfassung auf Verzeichnisebene, die die Suche eingrenzt, ohne für jede Datei eine Zeile auszugeben. Führen Sie Lesezugriffe mit erhöhten Rechten nur bei Bedarf aus und schützen Sie Ausgaben, die vertrauliche Pfadnamen enthalten können.

Ermitteln Sie vor dem Löschen von Dateien deren Eigentümer, Aufbewahrungsanforderungen und ob ein Prozess gerade in die Datei schreibt. Für Protokolle können Aufbewahrungs- oder Richtlinien zur Sicherung von Nachweisen gelten. Verwenden Sie bevorzugt die vom jeweiligen Anwendungsbetreiber unterstützte Rotation, Bereinigung, Cache-Leerung oder Aufbewahrungsfunktion. Das Löschen eines Pfadnamens gibt den Speicherplatz nicht zwingend sofort frei, wenn ein Prozess die Datei noch geöffnet hält. Das Kürzen eines aktiven Protokolls mit einer beliebigen Methode kann außerdem Schreibvorgänge stören oder Nachweise vernichten.

Vergleichen Sie die aktuelle Belegung mit dem üblichen Wachstum und kürzlich vorgenommenen Bereitstellungen. Eine plötzliche Änderung kann auf eine Schleife, übermäßige Debug-Protokollierung, einen fehlgeschlagenen Rotationsauftrag oder einen Stapellauf hindeuten, der unerwartet viele Dateien erzeugt hat. Das Freigeben von Speicherplatz kann den Dienst wiederherstellen, doch eine nachhaltige Maßnahme behebt die Ursache und richtet Überwachung oder Kapazitätskontrollen ein.

## Knappes Dateisystem ermitteln

Der Überwachungsserver meldet Schreibfehler unter `/var/log/collector`. Prüfen Sie zuerst das Dateisystem, das den genauen Pfad enthält, und anschließend die verfügbaren Inodes:

```sh
df -h /var/log/collector
df -i /var/log/collector
findmnt -T /var/log/collector
```

Der Befehl `findmnt` hilft dabei, den Pfad seinem Einhängepunkt zuzuordnen. Ist die Blockbelegung hoch, fassen Sie die obersten Verzeichnisse auf diesem Dateisystem zusammen, ohne andere Dateisysteme zu durchsuchen:

```sh
sudo du -x -h --max-depth=1 /var
sudo du -x -h --max-depth=1 /var/log
```

Wenn die Inode-Belegung die Einschränkung darstellt, untersuchen Sie wahrscheinliche Verzeichnisse anhand der Dateianzahl, statt davon auszugehen, dass die größte Byte-Summe die Ursache ist. Berücksichtigen Sie Zugriffsfehler und vermeiden Sie unbeabsichtigte Suchen in Netzwerk- oder Pseudo-Dateisystemen. Dokumentieren Sie im Ticket den Befehl, den Zeitpunkt, den Einhängepunkt und das Ergebnis. Wiederholen Sie die Messung nach jeder Bereinigung, um festzustellen, ob sich das vorgesehene Dateisystem erholt hat.

Angenommen, `/var/log/collector/archive` macht den Großteil der sichtbaren Belegung aus. Prüfen Sie die Rotationsrichtlinie des Dienstes, das Alter der Dateien und die Aufbewahrungsanforderungen. Falls alte Archive zur Entfernung freigegeben sind, verwenden Sie den dokumentierten Bereinigungsweg des Dienstverantwortlichen. Wachsen aktuelle Protokolle schnell, korrigieren Sie zuerst die Protokollierungsstufe oder Rotationskonfiguration. Entfernen Sie keine beliebigen Dateien aus `/var/lib`, da Datenbank- und Paketmanagerzustände auch dann kritisch sein können, wenn sie viel Speicherplatz belegen.

Wenn `df` einen wesentlich höheren Speicherverbrauch als die sichtbaren `du`-Summen meldet, untersuchen Sie gelöschte, aber geöffnete Dateien. Verwenden Sie die Prozessinspektionswerkzeuge der Plattform, um geöffnete Dateideskriptoren zu finden, die als gelöscht markiert sind. Bestätigen Sie Prozess und Datei und verwenden Sie dann das von der Anwendung unterstützte Signal zum erneuten Öffnen oder einen genehmigten Neustart. Prüfen Sie `df` erneut, nachdem der Deskriptor geschlossen wurde. Diese Abweichung kann auch durch Zugriffsrechte entstehen, die `du` am Lesen von Verzeichnissen hindern. Unterscheiden Sie deshalb zwischen einer Messlücke und einer gelöschten Datei.

Wählen Sie anhand der Belege eine Maßnahme aus:

| Beobachtung | Wahrscheinliche Ursache | Sichere nächste Prüfung |
|---|---|---|
| `df`-Blöcke voll und `du` findet ein großes Verzeichnis | Sichtbarer Datenverbraucher | Eigentümer, Aufbewahrung und Rotationsrichtlinie bestätigen |
| `df -i` voll, während noch Blockspeicherplatz verfügbar ist | Zu viele Dateien | Verzeichnis mit vielen kleinen Einträgen finden |
| `df` deutlich höher als sichtbare `du` | Geöffnete, gelöschte Dateien oder unlesbare Pfade | Geöffnete Deskriptoren und Suchberechtigungen prüfen |
| Root-Einhängepunkt in Ordnung, aber ein Anwendungseinhängepunkt voll | Separates Dateisystem | Untersuchung auf diesen Einhängepunkt und diese Arbeitslast beschränken |
| Scheinbare Größe weicht von der zugewiesenen Belegung ab | Sparse-Dateien oder Belegungseffekte | Standardmäßiges `du` mit `--apparent-size` vergleichen |

Wenn genehmigte Dateien gelöscht werden, bevorzugen Sie einen genau eingegrenzten Pfad und eine geprüfte Alters- oder Aufbewahrungsregel. Vermeiden Sie weit gefasste Muster, die aus dem falschen Arbeitsverzeichnis ausgewertet werden. Halten Sie fest, was entfernt wurde und auf wessen Grundlage. Kann eine sichere Bereinigung den erforderlichen Spielraum nicht wiederherstellen, eskalieren Sie den Kapazitätsbedarf an den Speicherverantwortlichen und beheben Sie die Wachstumsrate der Arbeitslast. Eine Erweiterung des Dateisystems ohne Behebung eines außer Kontrolle geratenen Schreibprozesses kann den nächsten Ausfall verzögern, statt ihn zu verhindern.

Bestätigen Sie nach der Wiederherstellung, dass die Anwendung ihre erwarteten Dateien erstellen kann, prüfen Sie die Dienstprotokolle auf weitere Fehler und richten Sie einen Alarm ein, bevor das Dateisystem denselben Schwellenwert erreicht. Waren Prüfungsdaten betroffen, dokumentieren Sie deren Behandlung und die Grundlage für ihre Aufbewahrung. Ein aussagekräftiger Bericht hält fest, ob Blöcke oder Inodes erschöpft waren, welcher Pfad oder Prozess den Engpass verursacht hat, wie der Dienst wiederhergestellt wurde und welche Kontrolle ein erneutes Auftreten verhindert.

Das GNU-coreutils-Handbuch zu `df` beschreibt feste Ausgabespalten zum Vergleich von Momentaufnahmen. Prüfe den tatsächlichen Anwendungspfad, weil ein ähnlicher Pfad auf einem anderen Mount liegen kann. Die folgenden Felder zeigen Blockbelegung und verfügbare Inodes gemeinsam an. Eine fast volle Inode-Tabelle kann die Erstellung neuer Dateien verhindern, obwohl noch Datenblöcke verfügbar sind. Speichere vor und nach einer genehmigten Bereinigung dieselben Spalten.

```console
$ df --output=source,pcent,iavail,itotal,target /var/log/collector
```

## Offene gelöschte Dateien und irreführende Summen

- **`du /` ausführen, bevor das betroffene Dateisystem ermittelt wurde.** Prüfen Sie mit `df` zuerst den fehlerhaften Pfad und suchen Sie anschließend innerhalb dieses Dateisystems.
- **Annehmen, dass freie Blöcke das Erstellen von Dateien ermöglichen.** Prüfen Sie mit `df -i` die verfügbaren Inodes, wenn viele kleine Dateien infrage kommen.
- **Das größte Verzeichnis löschen, ohne seinen Eigentümer zu prüfen.** Bestätigen Sie Aufbewahrung, Anwendungszustand und eine genehmigte Bereinigungsmethode.
- **Erwarten, dass `du` alle von `df` gezählten Blöcke anzeigt.** Untersuchen Sie geöffnete, gelöschte Dateien, unlesbare Verzeichnisse und Dateisystemgrenzen.
- **Bei einer Suche andere Dateisysteme einbeziehen.** Verwenden Sie bei der Eingrenzung eines Vorfalls eine Option für Dateisystemgrenzen wie `du -x`.
- **Eine einmalige Bereinigung als vollständige Lösung betrachten.** Beheben Sie Wachstum, Rotation oder Kapazitätsplanung und überprüfen Sie, ob sich der Dienst erholt.

:::exam-lens Passende Messung auswählen
- Verwenden Sie `df` für den fehlerhaften Pfad, um dessen Dateisystem und verfügbare Kapazität zu ermitteln.
- Unterscheiden Sie zwischen Blockerschöpfung und Inode-Erschöpfung.
- Verwenden Sie eingegrenzte Ergebnisse von `du`, um sichtbare Verbraucher zu finden, ohne sie mit Dateisystemsummen zu verwechseln.
- Erklären Sie, warum von einem Prozess offen gehaltene, gelöschte Dateien weiterhin Speicherplatz belegen können.
- Wählen Sie Bereinigungsmaßnahmen, die den Dienstzustand und erforderliche Datensätze bewahren.
:::

## Wieder nutzbare Kapazität prüfen

- `df` meldet die Dateisystembelegung, während `du` den sichtbaren Speicherverbrauch von Verzeichnissen schätzt.
- Eine erschöpfte Inode-Tabelle kann das Erstellen von Dateien verhindern, obwohl noch Blöcke verfügbar sind.
- Einhängepunktgrenzen, Zugriffsrechte, Sparse-Dateien und geöffnete, gelöschte Dateien können zu abweichenden Summen führen.
- Untersuchen Sie Pfad, Eigentümer und Aufbewahrungsrichtlinie, bevor Sie Daten entfernen.
- Überprüfen Sie die Wiederherstellung und kontrollieren Sie die Arbeitslast, die das Wachstum verursacht hat.
