---
exam: lfcs
lang: de
id: lfcs-l-017
title: Ein LVM-Datenvolume sicher erstellen und erweitern
summary: Verfolge eine Festplatte durch die PV-, VG- und LV-Ebenen und erweitere anschließend ein eingehängtes Dateisystem,
  nachdem du Kapazität und Geräteidentität bestätigt hast.
---

:::brief Archiv-Volume erweitern
Ein kleines Hosting-Unternehmen erhält eine Warnung, dass `/srv/archive` zu 92 Prozent belegt ist. Es handelt sich um ein LVM-logisches Volume auf einer virtuellen Festplatte, und das Storage-Team hat der VM eine zweite Festplatte hinzugefügt. Das Änderungs-Ticket fordert dich auf, die Kapazität zu erhöhen, ohne das vorhandene Dateisystem zu beeinträchtigen oder die falsche Festplatte auszuwählen.
:::

## LVM-Geräte, Extents und Dateisysteme

### Die LVM-Ebenen

LVM fügt eine flexible Zuweisungsebene zwischen Blockgeräten und Dateisystemen ein. Ein physisches Volume (PV) ist eine für LVM initialisierte Festplatte oder Partition. Eine Volume Group (VG) fasst ein oder mehrere PVs zu einem Pool physischer Extents zusammen. Ein logisches Volume (LV) reserviert Extents aus diesem Pool und stellt dem Betriebssystem ein Blockgerät bereit. Auf dem LV wird ein Dateisystem erstellt, das anschließend in einem Verzeichnis eingehängt wird. Der Pfad von einem Verzeichnis zurück zur Hardware durchläuft daher mehrere Ebenen, die unabhängig voneinander untersucht werden können.

Diese Trennung hilft Administratoren, Kapazität zuzuweisen, ohne dass jedes Dateisystem eine ganze Festplatte belegen muss. Sie sorgt nicht automatisch für Redundanz der Daten. Eine VG, die sich über zwei Festplatten erstreckt, kann Extents auf beiden Festplatten ablegen. Ein Ausfall eines Mitglieds kann betroffene LVs unzugänglich machen, sofern kein geeignetes Ausfallsicherheitskonzept vorhanden ist. Behandle Redundanz, Sicherung und Kapazität als separate Anforderungen.

Der Befehl `pvcreate` schreibt LVM-Kennungsinformationen und Metadaten auf sein Ziel. Dieser Vorgang verändert das Gerät. Stelle vor seiner Verwendung das genaue Gerät fest, indem du stabile Kennungen, Größe, Einhängestatus und vorhandene Signaturen prüfst. Schließe niemals allein daraus, dass `/dev/sdb` die neue Festplatte ist, weil sie zuletzt angezeigt wurde. Gerätenamen können sich bei Neustarts oder beim Hinzufügen von Geräten ändern. Ein Runbook für den Produktivbetrieb sollte einen stabilen Pfad unter `/dev/disk/by-id/` festhalten, sofern die Plattform einen solchen bereitstellt.

### Extents und Kapazität

LVM weist Speicher in physischen Extents zu. Die VG meldet die Gesamtkapazität und den freien Speicherplatz, während jedes LV seine zugewiesene Größe angibt. Ein LV kann nicht über die in seiner VG verfügbaren freien Extents hinaus erweitert werden. Das Hinzufügen eines PV zu einer VG vergrößert den Pool, erweitert jedoch nicht automatisch ein LV oder Dateisystem. Dies sind separate Änderungen und sollten getrennt überprüft werden.

Ein LV kann um eine festgelegte Größe oder um einen Prozentsatz des freien Speicherplatzes erweitert werden. Festgelegte Größen lassen sich in einem Ticket leichter prüfen, weil die Anforderung einen konkreten Betrag nennt. Freie Extents in der VG für späteres Wachstum oder Snapshots verfügbar zu lassen, kann sinnvoll sein. Den gesamten verbleibenden Speicherplatz zuzuweisen kann eine dringende Anforderung erfüllen, nimmt aber diese Flexibilität. Wähle den Umfang anhand des Änderungsdatensatzes und nicht danach, dass Speicherplatz verfügbar ist.

Das Vergrößern eines Dateisystems ist vom Vergrößern eines LV zu unterscheiden. Einige Dateisysteme können im eingehängten Zustand vergrößert werden; dabei gelten dateisystemspezifische Werkzeuge und Einschränkungen. Eine Erweiterung des Blockgeräts allein garantiert nicht, dass das Dateisystem die zusätzliche Kapazität nutzt. Ermittle das Dateisystem mit `findmnt` oder `lsblk -f`, lies die Dokumentation zu den entsprechenden Werkzeugen und überprüfe nach der Änderung beide Ebenen. Führe keinen Befehl zum Erstellen eines Dateisystems aus, wenn das Ziel eine Erweiterung ist. Das Formatieren eines vorhandenen LV kann dessen Inhalte zerstören.

### Prüfung vor Änderungen

Verwende `pvs`, `vgs` und `lvs`, um die LVM-Ebenen zu untersuchen. Die Ausgabeformate können so gewählt werden, dass Namen, Größen und freie Kapazität angezeigt werden. `lsblk` zeigt einen Gerätebaum, während `findmnt` einen eingehängten Pfad seiner Quelle zuordnet. Vergleiche die Ausgaben, statt dich auf einen einzigen Befehl zu verlassen. Ein Gerät kann ein Dateisystem enthalten oder verwendet werden, auch wenn eine schnelle Auflistung ungewohnt aussieht.

LVM-Metadatensicherungen sind keine Datensicherungen. Verwende weiterhin den üblichen Sicherungs- und Wiederherstellungsprozess des Systems für Dateisysteminhalte. Stelle vor einer riskanten Speicheränderung sicher, dass Zielgerät, aktuelle Einhängung, Anwendungszugehörigkeit und Wiederherstellungsfenster bekannt sind. Eine erfolgreiche Beendigung eines Befehls beweist weder, dass die Anwendung den Speicherplatz nutzen kann, noch, dass das richtige Volume geändert wurde.

| Ebene | Beispiel für eine Prüfung | Änderung, die sich darauf auswirkt |
|---|---|---|
| Blockgerät | `lsblk`, stabile Geräteverknüpfungen | Eine Festplatte hinzufügen oder partitionieren |
| PV | `pvs`, `pvdisplay` | `pvcreate`, `pvresize` |
| VG | `vgs`, `vgdisplay` | `vgcreate`, `vgextend` |
| LV | `lvs`, `lvdisplay` | `lvcreate`, `lvextend` |
| Dateisystem und Einhängung | `findmnt`, `df -hT` | Dateisystemspezifischer Vergrößerungsvorgang |

## Eingehängtes Archiv schrittweise vergrößern

Angenommen, das Storage-Team bestätigt, dass `/dev/disk/by-id/virtio-data-02` eine neue, leere Festplatte mit 80 GiB ist. Das aktuelle Dateisystem `/srv/archive` ist XFS auf `/dev/vg_archive/lv_archive`. Die folgende Übersicht sieht bewusst vor jeder destruktiven Grenze eine Pause vor. Befehle, die eine Festplatte initialisieren oder ändern, erfordern Root-Berechtigungen und dürfen erst ausgeführt werden, nachdem die Geräteidentität bestätigt wurde.

Untersuche zunächst die Gerätetopologie, Signaturen, aktuellen Einhängungen und die freie Kapazität der VG:

```sh
lsblk -o NAME,SIZE,TYPE,FSTYPE,MOUNTPOINTS,UUID
findmnt --target /srv/archive
pvs -o pv_name,vg_name,pv_size,pv_free
vgs -o vg_name,vg_size,vg_free
lvs -o lv_name,vg_name,lv_size,devices
```

Vergleiche die stabile ID, die gemeldete Größe und das Fehlen eines vorhandenen Dateisystems oder einer Einhängung mit dem genehmigten Ticket. Weicht ein Ergebnis ab, halte an. Erzwinge `pvcreate` nicht über eine vorhandene Kennzeichnung hinweg, nur damit der Befehl fortgesetzt wird. Sobald bestätigt und genehmigt ist, dass das Gerät leer ist, initialisiere es und füge es der vorgesehenen Gruppe hinzu:

```sh
pvcreate /dev/disk/by-id/virtio-data-02
vgextend vg_archive /dev/disk/by-id/virtio-data-02
vgs vg_archive
```

Der abschließende Bericht sollte die zusätzliche freie Kapazität anzeigen. Sie gehört noch nicht zum Archiv-LV. Angenommen, das Ticket genehmigt eine Erhöhung um 60 GiB und sieht vor, den Rest verfügbar zu halten. Erweitere das LV um diesen festen Betrag und vergrößere anschließend das Dateisystem mit der unterstützten Online-Methode des Dateisystems. Bei XFS richtet sich der Vergrößerungsvorgang an das eingehängte Verzeichnis:

```sh
lvextend -L +60G /dev/vg_archive/lv_archive
xfs_growfs /srv/archive
```

Dieses Beispiel setzt voraus, dass die XFS-Werkzeuge installiert und das eingehängte Dateisystem intakt sind. Es ist kein allgemeingültiges Verfahren für Dateisysteme. Verwende bei einem anderen Dateisystem das dokumentierte Vergrößerungsverfahren und das dafür erforderliche Ziel, das ein Gerät statt eines Einhängepunkts sein kann. Übernimm den XFS-Befehl nicht, ohne den tatsächlichen Dateisystemtyp zu prüfen.

Überprüfe den Endzustand auf beiden Ebenen:

```sh
lvs -o lv_name,vg_name,lv_size,devices vg_archive
findmnt --target /srv/archive
 df -hT /srv/archive
```

Prüfe, ob das LV um den genehmigten Betrag gewachsen ist, die Einhängung weiterhin auf das vorgesehene LV verweist und das Dateisystem die erwartete nutzbare Kapazität meldet. Die gemeldete Dateisystemgröße ist wegen der Zuweisungseinheiten und Dateisystemmetadaten kleiner als die Rohgröße der Festplatte. Halte die Befehlsausgabe und alle Warnungen im Ticket fest. Bitte den Anwendungsverantwortlichen, normale Schreibvorgänge und den Zustand des Dienstes zu bestätigen.

Wenn die LV-Erweiterung erfolgreich ist, aber die Vergrößerung des Dateisystems fehlschlägt, wiederhole frühere Schritte nicht unüberlegt. Die zusätzliche LV-Kapazität bleibt zugewiesen und kann untersucht werden. Prüfe den Dateisystemtyp, den Einhängestatus, die Verfügbarkeit der Werkzeuge und Kernelmeldungen. Schlägt der PV-Vorgang fehl, untersuche das Gerät und die LVM-Berichte, bevor du erzwungene Optionen ausprobierst. Bestehen Zweifel, ob die falsche Festplatte ausgewählt wurde, stoppe alle Änderungen und gleiche die stabilen IDs mit dem Virtualisierungsinventar ab.

Das LVM-Handbuch zu `lvs` dokumentiert Berichtsfelder und die Spalte `devices`. In der simulierten Bestandsliste erstreckt sich ein Logical Volume über `/dev/vdb` und `/dev/vdc`. Mehrere Zeilen zum gleichen LV können unterschiedliche Segmente zeigen. Fordere mit `--segments` die Spalte `seg_size` an. Erfasse beim Vergleich von Blockzuweisung und eingehängtem Dateisystem die Gesamtgröße des LV nur einmal.

```oca-lab
{
  "id": "lfcs-017-archive",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Physische Zuordnung des Archiv-LV anzeigen",
  "prompt": "Schreibgeschützte Terminalsimulation. Zahlen in Klammern sind physische Extent-Offsets.",
  "promptText": "[learner@archive ~]$",
  "hostTitle": "learner@archive:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation. Zahlen in Klammern sind physische Extent-Offsets.",
  "tasks": [
    {
      "id": "segments",
      "prompt": "Segmentgrößen und Geräte von vg_archive/lv_archive anzeigen.",
      "hint": "lvs --segments mit -o lv_name,seg_size,devices ausführen.",
      "accept": [
        "^lvs\\s+\\-\\-segments\\s+\\-o\\s+lv_name,seg_size,devices\\s+vg_archive/lv_archive$"
      ]
    }
  ],
  "commands": {
    "lvs --segments -o lv_name,seg_size,devices vg_archive/lv_archive": "  LV         SSize   Devices\n  lv_archive 100.00g /dev/vdb(0)\n  lv_archive  60.00g /dev/vdc(0)"
  }
}
```

## Falsche Geräte und unvollständiges Wachstum

- **Die erste unbekannte Festplatte initialisieren.** Gleiche stabile ID, Kapazität, Signaturen und Einhängungen ab, bevor du `pvcreate` ausführst.
- **Annehmen, dass die VG das LV vergrößert.** `vgextend` fügt dem Pool Kapazität hinzu. `lvextend` weist sie einem logischen Volume zu.
- **Annehmen, dass das Dateisystem automatisch wächst.** Bestätige den Dateisystemtyp und führe das unterstützte Vergrößerungsverfahren aus.
- **Gewohnheitsmäßig alle freien Extents verbrauchen.** Richte die Erhöhung nach der Genehmigung aus und bewahre bei entsprechender Anforderung Reserven.
- **Eine VG als Redundanzmechanismus behandeln.** Das Zusammenfassen von Festplatten schützt Daten für sich genommen nicht vor dem Ausfall eines Mitglieds.
- **Erzwungene Optionen verwenden, um eine unerwartete Warnung zu unterdrücken.** Stelle fest, warum das Gerät als initialisiert oder belegt erscheint, bevor du fortfährst.

:::exam-lens Speicherplatz auf PV-, VG-, LV- und Dateisystemebene
- Verfolge ein eingehängtes Verzeichnis über Dateisystem, LV, VG und PV bis zum Blockgerät.
- Ermittle, ob Kapazität in der VG frei ist oder zunächst über ein weiteres PV hinzugefügt werden muss.
- Unterscheide das Erweitern eines LV vom Vergrößern des darauf befindlichen Dateisystems.
- Prüfe das Zielgerät, bevor Befehle LVM-Metadaten darauf schreiben.
:::

## Kapazität und Mount prüfen

- PVs liefern Extents an VGs, und LVs weisen Extents für Dateisysteme oder andere Blocknutzer zu.
- Ein hinzugefügtes PV erhöht die Kapazität der VG, erweitert aber kein vorhandenes LV.
- Das Vergrößern eines LV und das Vergrößern eines Dateisystems sind getrennte Vorgänge mit dateisystemspezifischen Verfahren.
- Bestätige Identität und vorhandene Nutzung, bevor du ein Gerät initialisierst.
- Überprüfe nach einer Speicheränderung Kapazität und Quelle der Einhängung und halte das Ergebnis fest.
