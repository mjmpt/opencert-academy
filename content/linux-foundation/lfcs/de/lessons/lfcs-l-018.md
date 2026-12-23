---
exam: lfcs
lang: de
id: lfcs-l-018
title: Linux-virtuelle Dateisysteme und Einhängungen untersuchen und verwalten
summary: Verwenden Sie die VFS-Ansicht von Dateien und Einhängungen, um Überlagerungen durch Einhängungen zu diagnostizieren,
  Pseudo-Dateisysteme zu untersuchen und eine genehmigte Einhängung dauerhaft einzurichten.
---

:::brief Dateien scheinen unter einem Mount zu verschwinden
Ein Softwareteam meldet, dass nach einem Wartungsfenster Dateien unter `/srv/releases` verschwunden sind. Das Verzeichnis ist vorhanden und die Berechtigungen scheinen korrekt zu sein, aber die erwarteten Daten sind nicht sichtbar. Die Systemadministration vermutet, dass ein Dateisystem über dem Verzeichnis eingehängt wurde oder dass die vorgesehene Einhängung einen Neustart nicht überstanden hat.
:::

## VFS, Mount-Namespaces und Mount-Tabellen

### Die Sicht des virtuellen Dateisystems

Linux stellt Dateien über eine einheitliche Pfadnamenschnittstelle bereit. Das virtuelle Dateisystem (VFS) verbindet Systemaufrufe wie Öffnen, Lesen und Ändern von Attributen mit dem Dateisystem, das das Objekt implementiert. Ein Pfad wie `/srv/releases/build-42.tar` wird über Verzeichniseinträge und eingehängte Dateisysteme aufgelöst. Welches Objekt sichtbar ist, hängt vom aktiven Einhängungsbaum ab und nicht nur von den im Root-Dateisystem gespeicherten Dateien.

Eine Einhängung bindet ein Dateisystem in ein Verzeichnis ein, das Einhängepunkt genannt wird. Nach dem Einhängen führt der Pfadverlauf unterhalb dieses Verzeichnisses zum eingehängten Dateisystem. Dateien, die im zugrunde liegenden Verzeichnis vorhanden waren, werden ausgeblendet, solange die Einhängung aktiv ist, aber durch den Einhängevorgang nicht entfernt. Das erklärt einen häufigen Vorfall: Das erwartete Verzeichnis scheint leer zu sein, weil ein anderes Dateisystem darüber eingehängt ist. Beim Aushängen werden die zugrunde liegenden Inhalte wieder sichtbar. Bestätigen Sie daher vor dem Aushängen in einer Produktionsumgebung Quelle und Einhängungsstatus.

Linux stellt außerdem virtuelle oder Pseudo-Dateisysteme bereit, die Ansichten des Kernels oder von Prozessen liefern, statt gewöhnlicher dauerhaft gespeicherter Dateien. `/proc` stellt über procfs Prozess- und Kernelinformationen bereit. `/sys` macht Informationen über Geräte und Kernelobjekte über sysfs zugänglich. `/dev` enthält Gerätedateien und verwandte, zur Laufzeit verwaltete Einträge. `tmpfs` speichert Dateien im virtuellen Speicher und kann bei hoher Systemauslastung durch Arbeitsspeicher-Auslagerung auf Swap zurückgreifen. Es ist kein dauerhaftes, datenträgergestütztes Archiv. Diese Pfade sind Betriebsschnittstellen, und Schreibzugriffe auf einige Einträge können das Verhalten des laufenden Systems ändern.

### Einhängetabellen und Namespaces

`/etc/fstab` beschreibt Dateisysteme und Einhängungseinstellungen, die für den Systemstart oder die Administration vorgesehen sind. Es handelt sich um eine Konfiguration und nicht um einen Nachweis, dass ein Dateisystem aktuell eingehängt ist. Die aktuelle Einhängetabelle des Kernels erfasst aktive Einhängungen. `findmnt` kann konfigurierte Einträge oder den aktuellen Einhängungsbaum untersuchen, einschließlich der über `/proc/self/mountinfo` bereitgestellten Informationen. Verwenden Sie `findmnt --target PATH`, um das Dateisystem zu ermitteln, das einen Pfad überlagert, und `findmnt --fstab`, um die Konfiguration getrennt zu untersuchen.

Einhängungs-Namespaces können Prozessen unterschiedliche Einhängungsbäume zuweisen. Ein Container oder Dienst kann daher eine andere Einhängungsanordnung sehen als die Shell der Administration. Wenn die Ansicht des Hosts die Meldung einer Anwendung nicht erklärt, untersuchen Sie den Prozesskontext oder Namespace, statt von einer einzigen globalen Ansicht auszugehen. Das VFS löst die Pfade jedes Prozesses in dessen Einhängungs-Namespace auf.

Bind-Einhängungen binden einen vorhandenen Verzeichnisbaum an einem anderen Ort ein. Sie erstellen keine zweite Datenkopie. Eine Bind-Einhängung kann dieselben Inhalte an zwei Orten sichtbar machen. Ihre Einhängungsoptionen und Sichtbarkeit sollten im Kontext des Dienstes geprüft werden. Rekursive Bind-Vorgänge können Untereinhängungen einschließen. Prüfen Sie daher genau, ob auch untergeordnete Einhängungen sichtbar sein sollen.

| Mechanismus | Was er bereitstellt | Dauerhaftigkeit und typische Verwendung |
|---|---|---|
| Einhängung eines Datenträgerdateisystems | Dateien auf einem Blockgerät oder einer Remote-Quelle | Dauerhaft, wenn konfiguriert und verfügbar |
| procfs unter `/proc` | Prozess- und ausgewählte Kernelschnittstellen | Laufzeitansicht des Kernels, normalerweise beim Systemstart eingehängt |
| sysfs unter `/sys` | Gerätemodell und Objektmodell des Kernels | Laufzeitansicht des Kernels, normalerweise beim Systemstart eingehängt |
| tmpfs | Im virtuellen Speicher gehaltene Dateien, mit möglicher Swap-Nutzung | Temporäre Laufzeitdaten, kein Sicherungsziel |
| Bind-Einhängung | Vorhandener Verzeichnisbaum unter einem anderen Pfad | Verwendet dieselben zugrunde liegenden Dateien |

### Sichere dauerhafte Einrichtung

Eine dauerhaft eingerichtete Einhängung erfordert normalerweise eine gültige Quelle, einen Dateisystemtyp, ein Zielverzeichnis und Optionen in `/etc/fstab` oder einem gleichwertigen Systemkonfigurationsmechanismus. Bevorzugen Sie eine UUID oder Bezeichnung des Dateisystems, wenn eine stabile Gerätenamensgebung wichtig ist. Bestätigen Sie den Bezeichner mit Werkzeugen wie `blkid` und `lsblk -f`. Gehen Sie nicht davon aus, dass die Reihenfolge von `/dev/sdX` dauerhaft unverändert bleibt. Optionen wirken sich auf Verfügbarkeit und Sicherheit aus. Eine Einhängung kann beispielsweise schreibgeschützt sein oder die Ausführung, Gerätedateien oder das Set-user-ID-Verhalten einschränken. Wählen Sie Optionen passend zur Arbeitslast und zur Unterstützung durch das Dateisystem.

Ein fehlerhafter Einhängungseintrag für den Systemstart kann ihn je nach Systemkonfiguration verzögern oder stören. Überprüfen Sie Änderungen vor einem Neustart. `findmnt --verify --verbose` prüft die Syntax und Quellen von fstab, während ein kontrollierter Einhängeversuch betriebliche Fehler aufdecken kann. Sorgen Sie bei Remote-Systemen für einen Wiederherstellungsweg und stimmen Sie Änderungen ab, die kritische Dienstverzeichnisse betreffen könnten.

## Wirksames Dateisystem mit fstab vergleichen

Beginnen Sie bei den fehlenden Release-Dateien mit einer schreibgeschützten Untersuchung. Prüfen Sie die aktive Einhängung über dem Pfad, den konfigurierten Eintrag und die übergeordnete Verzeichniskette:

```sh
findmnt --target /srv/releases
findmnt --fstab --target /srv/releases
findmnt --target /srv
lsblk -f
```

Wenn `findmnt --target /srv/releases` eine unerwartete Quelle nennt, dokumentieren Sie sie und vergleichen Sie sie mit dem Änderungsauftrag. Hängen Sie sie nicht sofort aus: Die unerwartete Einhängung kann aktuelle Produktionsdateien enthalten. Wenn der Befehl stattdessen das Root-Dateisystem meldet, ist das vorgesehene Dateisystem möglicherweise nicht eingehängt. Prüfen Sie den fstab-Eintrag, die UUID der Quelle, den Dateisystemtyp, das Kernelprotokoll und die Dienstabhängigkeiten.

Nehmen wir an, das vorgesehene Dateisystem ist ein ext4-Volume mit der UUID `7c91...` und soll unter `/srv/releases` eingehängt werden. Stellen Sie sicher, dass die UUID dem erwarteten Gerät zugeordnet wird und der Einhängepunkt vorhanden ist. Eine beispielhafte fstab-Zeile könnte so aussehen:

```fstab
UUID=7c91...  /srv/releases  ext4  defaults  0  2
```

Verwenden Sie die vollständige UUID des Systems. Die Durchlauf-Felder und Optionen des Beispiels müssen für die Distribution und die Wiederherstellungsrichtlinie des Dateisystems geprüft werden. Fügen Sie das abgekürzte Beispiel nicht als wörtlichen Konfigurationswert ein. Prüfen Sie nach einer genehmigten Änderung die Tabelle und versuchen Sie, das Ziel während eines geeigneten Änderungsfensters einzuhängen:

```sh
findmnt --verify --verbose
mount /srv/releases
findmnt --target /srv/releases
```

Wenn der Einhängebefehl meldet, dass das Ziel belegt oder bereits eingehängt ist, prüfen Sie den aktuellen Einhängungsbaum, statt einen Vorgang zu erzwingen. Meldet er eine fehlende Quelle, lösen Sie die UUID auf und vergleichen Sie sie mit der Geräteübersicht. Prüfen Sie nach dem Einhängen, ob die erwarteten Dateien sichtbar sind und Eigentümerschaft und Berechtigungen des Dienstes weiterhin stimmen. Führen Sie eine Zustandsprüfung des Dienstes aus und halten Sie eine Möglichkeit bereit, die vorherige fstab-Datei wiederherzustellen, falls die Überprüfung fehlschlägt.

Geben Sie bei einem absichtlich temporären Dateisystem Zweck und Lebenszyklus klar an. Eine tmpfs-Einhängung kann flüchtige Cache- oder Laufzeitdaten aufnehmen, ihre Inhalte sind jedoch nach dem Aushängen oder einem Neustart keine dauerhafte Kopie. Bei der Kapazitätsplanung sollten die Speicherauslastung und das Schreibmuster des Dienstes berücksichtigt werden. Ebenso kann eine Bind-Einhängung einem Dienst einen eigenen Pfad zu gemeinsam genutzten Inhalten bereitstellen, aber Änderungen über einen der beiden Pfade wirken sich auf dieselben zugrunde liegenden Dateien aus. Diese Möglichkeiten dürfen nicht mit unabhängigen Sicherungen oder Kopien verwechselt werden.

Eine saubere Diagnose trennt drei Fragen: Was ist konfiguriert, was ist jetzt eingehängt und was kann der Prozess sehen? `findmnt --fstab` behandelt die Konfiguration. Die aktuelle Einhängeausgabe beschreibt den aktiven Baum für den aufrufenden Prozess. Bei einem Dienst, der in einem anderen Einhängungs-Namespace läuft, kann eine Untersuchung des Prozesskontexts erforderlich sein. Wenn Sie diese drei Beobachtungen dokumentieren, lässt sich der Vorfall nachvollziehen und es wird unwahrscheinlicher, dass eine Notlösung zu unerklärtem Verhalten beim Systemstart wird.

Das util-linux-Handbuch erklärt den Unterschied zwischen `findmnt --target` und `findmnt --mountpoint`. Der erste Befehl kann im Pfad nach oben suchen und das enthaltende Dateisystem melden. Der zweite sucht den exakten Mountpoint. Liegt `/srv/releases` derzeit im Root-Dateisystem und hat keinen eigenen Mount, bleibt die exakte Suche leer. So lässt sich ein fehlender Release-Mount trotz eines intakten übergeordneten Dateisystems erkennen.

```console
$ findmnt --mountpoint /srv/releases --output TARGET,SOURCE,FSTYPE,OPTIONS
```

```oca-lab
{
  "id": "lfcs-018-release-mount",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Exakten Release-Mountpoint prüfen",
  "prompt": "Schreibgeschützte Terminalsimulation nach Einhängen des vorgesehenen Datendateisystems.",
  "promptText": "[learner@release-mount ~]$",
  "hostTitle": "learner@release-mount:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation nach Einhängen des vorgesehenen Datendateisystems.",
  "tasks": [
    {
      "id": "mountpoint",
      "prompt": "Exakten Mountpoint mit Ziel, Quelle, Typ und Optionen anzeigen.",
      "hint": "Das obige findmnt-Beispiel verwenden.",
      "accept": [
        "^findmnt\\s+\\-\\-mountpoint\\s+/srv/releases\\s+\\-\\-output\\s+TARGET,SOURCE,FSTYPE,OPTIONS$"
      ]
    }
  ],
  "commands": {
    "findmnt --mountpoint /srv/releases --output TARGET,SOURCE,FSTYPE,OPTIONS": "TARGET        SOURCE    FSTYPE OPTIONS\n/srv/releases /dev/vdb1 ext4   rw,relatime"
  }
}
```

## Verdeckte Dateien und Namespace-Annahmen

- **Anzunehmen, ein leerer Einhängepunkt bedeute, dass Daten gelöscht wurden.** Ein eingehängtes Dateisystem kann die Inhalte des zugrunde liegenden Verzeichnisses ausblenden.
- **`/etc/fstab` als Liste der aktiven Einhängungen zu behandeln.** Vergleichen Sie konfigurierte Einträge mit dem aktuellen Einhängungsstatus.
- **Instabile Gerätenamen in einer dauerhaften Konfiguration zu verwenden.** Lösen Sie UUIDs oder Bezeichnungen nach Möglichkeit auf und überprüfen Sie sie.
- **Anzunehmen, jeder Prozess sehe den Einhängungsbaum des Hosts.** Berücksichtigen Sie bei Containern und isolierten Diensten die Einhängungs-Namespaces.
- **Wiederherstellungsdaten in tmpfs zu speichern.** Es ist temporärer Laufzeitspeicher und kein dauerhafter Archivspeicher.
- **Während eines Vorfalls eine unbekannte Quelle auszuhängen.** Ermitteln Sie Eigentümer und Arbeitslast, bevor Sie den Einhängungsbaum ändern.

:::exam-lens Pfadsuche und exakter Mountpoint
- Dauerhafte Dateisysteme von procfs, sysfs, tmpfs und Bind-Einhängungen unterscheiden.
- Konfigurierte Einhängungen mithilfe geeigneter Prüfwerkzeuge mit aktiven Einhängungen vergleichen.
- Erklären, warum das Einhängen über einem Verzeichnis vorhandene zugrunde liegende Dateien ausblendet.
- Die Sichtbarkeit von Pfaden unter Berücksichtigung von Einhängungs-Namespaces diagnostizieren.
:::

## Aktive Quelle und Mountpoint erfassen

- Das VFS stellt Anwendungen eine einheitliche Pfadschnittstelle über verschiedene Dateisystemimplementierungen hinweg bereit.
- Eine Einhängung ändert, welches Dateisystem ein Prozess unterhalb eines Einhängepunkts sieht.
- procfs und sysfs stellen Laufzeitansichten des Kernels bereit; tmpfs ist temporärer Speicher.
- Mit `findmnt` lassen sich aktive Einhängungen und die fstab-Konfiguration unabhängig voneinander untersuchen.
- Überprüfen Sie Änderungen an dauerhaft eingerichteten Einhängungen und kontrollieren Sie die resultierende Pfadansicht, bevor Sie einen Dienst wieder freigeben.
