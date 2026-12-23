---
exam: lfcs
lang: de
id: lfcs-l-024
title: Git sicher verwenden, um Systemänderungen zu überprüfen und zu bewahren
summary: Repository-Status prüfen, ausgewählte Pfade zur Staging-Area hinzufügen und eine versionierte Datei wiederherstellen,
  ohne andere Arbeiten zu verwerfen.
---

:::brief Eine freigegebene Dienständerung stagen
Ein Linux-Administrator verwaltet ein kleines Repository mit Dienstkonfigurationen und Hilfsskripten. Eine Änderungsanforderung aktualisiert eine systemd-Unit, während eine separate, noch nicht übernommene Bearbeitung einen Bereitstellungshinweis anpasst. Vor dem Commit muss der Administrator ermitteln, was geändert wurde, nur die genehmigte Unit zur Staging-Area hinzufügen und einen Fehler beheben, ohne die andere Bearbeitung zu löschen.
:::

## Arbeitsbaum, Index und Repository-Verlauf

### Der Repository-Status hat drei wichtige Bereiche

Git verfolgt einen festgeschriebenen Snapshot in `HEAD`, einen vorgeschlagenen nächsten Snapshot im Index und die Dateien im Arbeitsverzeichnis. `git status` vergleicht diese Bereiche und meldet nicht verfolgte Dateien. Ein Pfad kann zur Staging-Area hinzugefügt werden, während spätere Änderungen nicht bereitgestellt bleiben. Dieser Unterschied ist auf einem Server wichtig, weil ein pauschaler Staging-Befehl lokale Hinweise, generierte Ausgaben oder Zugangsdaten einbeziehen kann, die nie Teil der Änderungsanforderung waren.

Führen Sie vor und nach dem Hinzufügen zur Staging-Area den Statusbefehl aus. In der Kurzausgabe beschreiben die beiden Statusspalten für verfolgte Pfade den Index und das Arbeitsverzeichnis. `??` kennzeichnet einen nicht verfolgten Pfad. Die Porcelain-Ausgabe ist für eine stabile Auswertung durch Skripte gedacht; die standardmäßige ausführliche Ausgabe richtet sich an Menschen und kann sich ändern. Für routinemäßige Verwaltungsaufgaben lässt sich die menschenlesbare Statusausgabe leichter prüfen. Verwenden Sie Porcelain, wenn ein Skript das Ergebnis verarbeiten muss.

### Den tatsächlichen Patch prüfen

Verwenden Sie `git diff`, um nicht bereitgestellte Änderungen zu prüfen, und `git diff --cached`, um bereitgestellte Änderungen zu prüfen. `git diff -- path` beschränkt die Prüfung auf eine benannte Datei. Ein sauberer Status belegt nicht, dass eine Änderung korrekt ist. Lesen Sie den Patch und vergleichen Sie ihn mit dem Ticket. Prüfen Sie bei Konfigurationen Pfade, erwartete Eigentümer, Syntax und ob Geheimnisse oder maschinenspezifische Werte hinzugefügt wurden.

Verwenden Sie `git add path`, um eine gezielte Datei zur Staging-Area hinzuzufügen. `git add -p` kann ausgewählte Hunks zur Staging-Area hinzufügen, wenn eine Datei sowohl genehmigte als auch nicht dazugehörige Änderungen enthält. Prüfen Sie nach dem Hinzufügen den zwischengespeicherten Diff. Ein Commit zeichnet den aktuellen Index auf, nicht jedes geänderte Byte im Arbeitsverzeichnis. Daher ist es wichtig, den bereitgestellten Snapshot zu prüfen. Ein Repository sollte nicht als Sicherung des aktiven Systemzustands betrachtet werden, sofern die Betriebs- und Wiederherstellungsverfahren dies nicht gewährleisten.

### Wiederherstellungsoptionen haben unterschiedliche Auswirkungen

`git restore path` stellt einen verfolgten Pfad im Arbeitsverzeichnis standardmäßig anhand des Index wieder her. Wenn die Datei nicht bereitgestellte Änderungen enthält, werden diese Änderungen für diesen Pfad verworfen. `git restore --staged path` entfernt einen Pfad aus dem Index, lässt die Datei im Arbeitsverzeichnis aber bestehen. `git restore --source=HEAD --staged --worktree path` ersetzt sowohl den bereitgestellten als auch den Inhalt im Arbeitsverzeichnis durch die festgeschriebene Version. Diese Befehle haben unterschiedliche Auswirkungen. Prüfen Sie daher Status und Diffs, bevor Sie sie verwenden.

Eine nicht verfolgte Datei ist keine verfolgte Version, die `git restore` aus dem Index wiederherstellen kann. Bewahren Sie sie an einem anderen Ort auf oder fügen Sie sie bewusst hinzu. Prüfen Sie vor dem Entfernen generierter Dateien oder dem Zurücksetzen eines Repositorys, ob lokale Daten einzigartig sind. Git kann Repository-Inhalte leistungsfähig wiederherstellen, aber nicht festgeschriebene Arbeit rekonstruieren, nachdem sie verworfen wurde.

Verwenden Sie Verlaufsbefehle, um den festgeschriebenen Ausgangsstand zu verstehen. `git log --oneline -- path` beschränkt den Verlauf auf Commits, die einen Pfad geändert haben, während `git show COMMIT:path` diesen Pfad so anzeigt, wie er in einem Commit aufgezeichnet wurde. Dies sind Prüfwerkzeuge und kein Ersatz für die Kontrolle des aktuellen Index. Eine Datei kann gleichzeitig eine ältere festgeschriebene Version, einen bereitgestellten Vorschlag und eine neuere Bearbeitung im Arbeitsverzeichnis haben. Legen Sie vor einer Schlussfolgerung fest, welche Version Sie vergleichen.

Trennen Sie bei Hostkonfigurationen außerdem Repository-Änderungen vom bereitgestellten Zustand. Ein sauberes Arbeitsverzeichnis bedeutet, dass im Repository keine lokalen Änderungen gemeldet werden. Es beweist nicht, dass der laufende Dienst die festgeschriebene Datei geladen hat oder dass keine manuelle Änderung unter `/etc` vorgenommen wurde. Vergleichen Sie den erwarteten Bereitstellungspfad und die Repository-Kopie gemäß dem genehmigten Verfahren der Organisation. Verwenden Sie Versionsverwaltung, um vorgeschlagenen Text zu prüfen, und anschließend dienstspezifische Validierungen und Laufzeitprüfungen, um das Verhalten zu bestätigen.

### Gängige Prüf- und Wiederherstellungsbefehle vergleichen

| Befehl | Welche Frage er beantwortet oder was er ändert | Betrieblicher Hinweis |
|---|---|---|
| `git status --short` | Welche Pfade sich zwischen Index und Arbeitsverzeichnis unterscheiden | Beide Statusspalten lesen |
| `git diff` | Was geändert, aber nicht bereitgestellt wurde | Zeigt nicht den bereitgestellten Snapshot |
| `git diff --cached` | Was der nächste Commit enthalten würde | Vor dem Commit prüfen |
| `git restore --staged FILE` | Entfernt einen Pfad aus dem Index | Änderungen im Arbeitsverzeichnis bleiben erhalten |
| `git restore FILE` | Ersetzt die Arbeitskopie anhand des Index | Kann nicht bereitgestellte Änderungen verwerfen |

## Dienständerung vor dem Commit prüfen

Beginnen Sie im Stammverzeichnis des Repositorys und erfassen Sie den aktuellen Status:

```sh
git status --short
git diff -- systemd/report.service
git diff -- deployment-notes.md
```

Angenommen, der Unit-Patch entspricht dem genehmigten Ticket, aber die Notizdatei enthält eine separate lokale Korrektur. Fügen Sie nur die Unit zur Staging-Area hinzu und prüfen Sie das bereitgestellte Ergebnis:

```sh
git add systemd/report.service
git diff --cached -- systemd/report.service
git status --short
```

Die Notizen bleiben außerhalb des Index. Falls die Unit versehentlich zur Staging-Area hinzugefügt wurde, ihre Bearbeitung im Arbeitsverzeichnis aber erhalten bleiben soll, nehmen Sie sie aus der Staging-Area:

```sh
git restore --staged systemd/report.service
```

Wenn die Bearbeitung der Unit im Arbeitsverzeichnis selbst falsch ist und dem Index entsprechen soll, prüfen Sie sie zuerst und stellen Sie anschließend nur diesen Pfad wieder her. Dadurch werden die nicht bereitgestellten Änderungen verworfen. Wenn eine gewünschte Version bereitgestellt wurde, bevor spätere Änderungen vorgenommen wurden, stellt das Wiederherstellen des Arbeitsverzeichnisses anhand des Index diese bereitgestellte Version wieder her und lässt den Index unverändert. Bestätigen Sie dies anschließend mit `git diff` und `git status`.

Vermeiden Sie bei einem Repository für Dienstkonfigurationen ein blindes `git add -A` auf einem Server, dessen Arbeitsverzeichnis Protokolle, Sicherungsdateien oder Umgebungsdateien mit Geheimnissen enthält. Prüfen Sie Ignore-Regeln, aber betrachten Sie eine Ignore-Regel nicht als Sicherheitsmaßnahme. Prüfen Sie die Dateinamensliste und den Patch, bevor Sie einen Commit erstellen. Wenn das Repository gemeinsam genutzt wird, prüfen Sie vor dem Push Branch und Remote. Ziel ist hier die grundlegende Arbeit mit Git und die Änderungskontrolle, kein Ersatz für die Konfigurationsverwaltungsrichtlinien des Betriebssystems.

Wenn der Patch unerwartet leer ist, prüfen Sie, ob die Datei ignoriert, bereits bereitgestellt oder außerhalb des Repositorys ist. Wenn der Status eine Umbenennung meldet, prüfen Sie sowohl den bisherigen als auch den neuen Pfad. Wenn er einen nicht zusammengeführten Pfad meldet, versuchen Sie nicht, den Konflikt durch einen Commit zu umgehen: Prüfen Sie die konkurrierenden Versionen und lösen Sie den Konflikt gezielt auf. Fügen Sie den aufgelösten Pfad anschließend zur Staging-Area hinzu und prüfen Sie das bereitgestellte Ergebnis, damit der Index die Konfliktlösung aufzeichnet.

Das Git-Handbuch zu status unterscheidet bei normalen Pfaden zwei Statusspalten. In der simulierten Ausgabe steht `M  systemd/report.service` für eine Änderung im Index. ` M deployment-notes.md` steht für eine Änderung im Arbeitsbaum. Verwende `git status --porcelain=v1`, wenn eine Automatisierung ein stabiles Format benötigt. Prüfe danach mit einem auf den Pfad begrenzten Cached-Diff den vorgesehenen Commit-Inhalt.

```oca-lab
{
  "id": "lfcs-024-config-repo",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Status von Index und Arbeitsbaum lesen",
  "prompt": "Schreibgeschützte Terminalsimulation mit je einer geänderten Datei in beiden Statusspalten.",
  "promptText": "[learner@config-repo ~]$",
  "hostTitle": "learner@config-repo:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation mit je einer geänderten Datei in beiden Statusspalten.",
  "tasks": [
    {
      "id": "porcelain-status",
      "prompt": "Stabilen Porcelain-Status in Version 1 ausgeben.",
      "hint": "git status --porcelain=v1 verwenden.",
      "accept": [
        "^git\\s+status\\s+\\-\\-porcelain=v1$"
      ]
    }
  ],
  "commands": {
    "git status --porcelain=v1": " M deployment-notes.md\nM  systemd/report.service"
  }
}
```

## Git-Befehle, die Änderungen verwerfen

- **Bereitgestellte und nicht bereitgestellte Änderungen verwechseln.** Vergleichen Sie `git diff` mit `git diff --cached`.
- **Alle Pfade ohne Prüfung zur Staging-Area hinzufügen.** Fügen Sie nur die für das Ticket erforderlichen Pfade oder Hunks hinzu.
- **`git restore` verwenden, ohne die Quelle zu prüfen.** Standardmäßig wird anhand des Index wiederhergestellt, der eine andere Version als `HEAD` enthalten kann.
- **Erwarten, dass Restore nicht verfolgte Daten wiederherstellt.** Bewahren Sie nicht verfolgte Dateien vor dem Aufräumen auf oder fügen Sie sie bewusst hinzu.
- **Annehmen, ein erfolgreicher Commit bestätige das Verhalten des Dienstes.** Prüfen Sie Konfiguration und Dienstzustand separat.
- **Ein Repository als einzige Sicherung betrachten.** Verwenden Sie für Systemdaten ein genehmigtes Sicherungs- und Wiederherstellungsverfahren.

:::exam-lens Operation für Arbeitsbaum oder Index auswählen
- Kurze Statusausgabe lesen und den Zustand des Index vom Zustand des Arbeitsverzeichnisses unterscheiden.
- Nicht bereitgestellte und bereitgestellte Patches mit dem jeweils passenden Diff-Befehl prüfen.
- Eine ausgewählte Datei zur Staging-Area hinzufügen und den resultierenden Index überprüfen.
- Je nachdem, welche Kopie erhalten bleiben muss, entscheiden, ob ein Pfad aus der Staging-Area genommen oder wiederhergestellt werden soll.
:::

## Vorgemerkten Patch überprüfen

- Git trennt festgeschriebene Inhalte, den Index und Dateien im Arbeitsverzeichnis.
- `git status` und die beiden Formen von `git diff` beantworten unterschiedliche Fragen.
- Fügen Sie nur die beabsichtigte Änderung zur Staging-Area hinzu und prüfen Sie anschließend den zwischengespeicherten Patch.
- `git restore` kann Änderungen verwerfen. Ermitteln Sie daher zuerst Quelle und Ziel.
- Nicht verfolgte Dateien müssen separat bewahrt oder bewusst versioniert werden.
