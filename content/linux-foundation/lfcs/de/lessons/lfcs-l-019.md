---
exam: lfcs
lang: de
id: lfcs-l-019
title: Dateisysteme bei einer Speicheränderung erstellen und überprüfen
summary: Ein Zielgerät identifizieren, ein geeignetes Dateisystem erstellen, es sicher einhängen und Dateisystemfehler untersuchen,
  ohne nicht betroffene Daten zu gefährden.
---

:::brief Neuer Datenträger für Versandmanifeste
Ein regionaler Lebensmittelhändler fügt ein dediziertes Volume für gescannte Lieferscheine hinzu. Im Änderungsauftrag ist eine neue virtuelle Festplatte angegeben, doch der Host verfügt auch über eine Datenbankfestplatte mit ähnlicher Kapazität. Sie müssen das richtige Gerät identifizieren, ein Dateisystem erstellen, es am Anwendungspfad einhängen und nachweisen, dass es nach einem Neustart wieder verfügbar ist.
:::

## Geräteidentität, Format und Mount-Einstellungen

### Ein Dateisystem ist eine Struktur auf einem Gerät

Ein Blockgerät stellt adressierbaren Speicherplatz bereit. Ein Dateisystem organisiert diesen Speicherplatz in Verzeichnisse, Dateimetadaten, Zuordnungsstrukturen und Daten. Beim Erstellen eines Dateisystems werden diese Strukturen auf das ausgewählte Ziel geschrieben. Das ist keine harmlose Änderung einer Bezeichnung. Wenn ein Dateisystem-Erstellungsprogramm auf der falschen Partition ausgeführt wird, können vorhandene Daten unzugänglich werden. Bestätigen Sie vor dem Schreiben die Geräteidentität und alle vorhandenen Signaturen.

Verwenden Sie `lsblk`, um Gerätebeziehungen, Größen, Dateisystemtypen, Bezeichnungen und Einhängepunkte zu untersuchen. `blkid` kann erkannte Signaturen und UUID-Werte melden. Vergleichen Sie diese Beobachtungen mit dem Änderungsauftrag und dem Inventar des Speichercontrollers oder der Virtualisierungsumgebung. Gerätenamen wie `/dev/vdb` können sich abhängig von Neustarts oder der Reihenfolge des Anschließens ändern. Eine stabile Kennung wie eine Dateisystem-UUID ist nach dem Erstellen in der Regel eine bessere Referenz zum Einhängen.

Der allgemeine Befehl `mkfs` dient als Schnittstelle für Dateisystem-spezifische Erstellungsprogramme. Das Linux-Handbuch empfiehlt das spezifische Dienstprogramm `mkfs.<type>`. Zu den gängigen Optionen gehören `mkfs.ext4` und `mkfs.xfs`, doch das passende Format hängt vom Systemstandard, den Wiederherstellungswerkzeugen und den Anforderungen der Anwendung ab. Wählen Sie ein Format nicht allein deshalb, weil es Ihnen vertraut ist. Prüfen Sie, ob Kernel und Benutzerprogramme auf dem Host das gewählte Format unterstützen.

### Durch das Einhängen wird das Dateisystem im Verzeichnisbaum verfügbar

Linux stellt ein Dateisystem bereit, indem es an ein Verzeichnis, den Einhängepunkt, angebunden wird. Das Verzeichnis muss vorhanden sein. Beim Einhängen über einem Verzeichnis, das bereits Dateien enthält, werden diese Dateien ausgeblendet, bis das Dateisystem ausgehängt wird. Untersuchen Sie daher den Zielpfad, bevor Sie Speicher anbinden. Ein erfolgreiches Einhängen beweist nicht, dass die Anwendung über die erforderlichen Eigentumsverhältnisse, Berechtigungen, Kapazität oder Schreibzugriffe verfügt.

`mount` kann den Dateisystemtyp anhand einer erkannten Signatur ermitteln, oder ein Administrator kann den Typ mit `-t` angeben. Ein Einhängebefehl über die Kommandozeile gilt bis zum Aushängen oder Neustart. Eine dauerhafte Konfiguration wird üblicherweise in `/etc/fstab` gespeichert. Ein Eintrag legt Quelle, Ziel, Typ, Optionen sowie die Felder für Dump und Prüfung fest. Verwenden Sie, sofern geeignet, eine UUID oder Bezeichnung und überprüfen Sie den Eintrag mit `mount -a` in einem sicheren Wartungsfenster. Dieser Befehl versucht, zutreffende Einträge einzuhängen. Prüfen Sie daher die Ausgabe und vermeiden Sie Tests, wenn nicht betroffene Einhängungen sich in einem instabilen Zustand befinden.

Einhängeoptionen steuern Verhaltensweisen wie den schreibgeschützten Zugriff. Ein schreibgeschütztes Einhängen kann bei der ersten Untersuchung Beweise bewahren, behebt aber keine Beschädigungen. Optionen unterscheiden sich je nach Dateisystem und Umgebung. Übernehmen Sie keine Einhängezeile von einem anderen Server, ohne Quelle und beabsichtigte Sicherheitseigenschaften zu prüfen.

### Prüfungen und Reparaturen hängen von Dateisystemtyp und Zustand ab

`fsck` ist eine Schnittstelle, die ein Dateisystem-spezifisches Prüfprogramm aufruft. Sein Verhalten und seine Reparaturoptionen hängen daher von der jeweiligen Dateisystemimplementierung ab. Eine Prüfung kann inkonsistente Metadaten erkennen, und eine Reparatur kann diese ändern. Bestätigen Sie vor einer Reparatur den Dateisystemtyp und das Gerät, sichern Sie verfügbare Backups oder Snapshots und planen Sie bei Bedarf ein Wartungsfenster.

Führen Sie kein Reparaturprüfprogramm für ein schreibend eingehängtes Dateisystem aus, es sei denn, die Dokumentation dieses Dateisystems unterstützt den Vorgang ausdrücklich. Bei ext-Dateisystemen lautet das Prüfprogramm `e2fsck`. Das Prüfen eines aktiv eingehängten Dateisystems kann unzuverlässige Ergebnisse liefern oder Schäden verursachen. XFS folgt einem anderen Wartungsmodell: Die normale Wiederherstellung erfolgt beim Einhängen, während `xfs_repair` für Offline-Reparaturen verwendet wird. Der allgemeine Befehl `fsck` sorgt nicht dafür, dass sich alle Dateisystemtypen gleich verhalten.

Ein Fehler beim Einhängen kann verschiedene Ursachen haben. Das Gerät ist möglicherweise nicht vorhanden, der Dateisystemtyp ist möglicherweise falsch, der Superblock könnte beschädigt sein, der Einhängepunkt könnte fehlen oder eine Zeile in der dauerhaften Konfiguration könnte einen Fehler enthalten. Lesen Sie `dmesg` oder das Systemjournal, um Kernel- und Einhängefehler zu untersuchen. Vergleichen Sie die Ausgaben von `lsblk -f`, `blkid` und `findmnt`, bevor Sie eine Reparatur versuchen. Wenn ein Gerät unerwartet leer ist, halten Sie an, bevor Sie es formatieren. Überprüfen Sie zuerst Anschluss und Identität.

### Kapazität und Integrität sind getrennte Prüfungen

`df -h` meldet den verfügbaren Speicherplatz der eingehängten Dateisysteme. `df -i` meldet die Inode-Auslastung. Ein Dateisystem kann freie Datenblöcke, aber keine freien Inodes für neue Dateien haben. `du` schätzt den Speicherverbrauch von Verzeichnissen, doch die Ergebnisse können von `df` abweichen. Gründe dafür sind Sparse-Dateien, gelöschte Dateien, die noch geöffnet sind, Berechtigungen und die Abrechnung des Dateisystems. Wählen Sie die Diagnose passend zum Symptom, bevor Sie den Speicher ändern.

Ein Journal hilft einem Dateisystem, nach einem unsauberen Herunterfahren die strukturelle Konsistenz wiederherzustellen, indem es Metadatenaktualisierungen protokolliert. Es ist kein Backup und garantiert nicht, dass aktuelle Anwendungsdaten intakt sind. Die Konsistenz auf Anwendungsebene hängt weiterhin von der Anwendung und ihrem Schreibverhalten ab. Ein Dateisystem, das nach einer Wiederherstellung eingehängt werden kann, erfordert möglicherweise trotzdem Prüfungen der Datenbank oder Anwendung.

## Dateisystem für Versandmanifeste einrichten und prüfen

Der Administrator vergleicht zunächst den Auftrag mit dem aktuellen Blockgeräteinventar. Nehmen wir an, das freigegebene Gerät ist `/dev/vdb`, hat keine Partitionen und verfügt über eine dem Auftrag entsprechende Kapazität. Diese Befehle dienen der schreibgeschützten Untersuchung:

```text
lsblk -o NAME,SIZE,TYPE,FSTYPE,LABEL,UUID,MOUNTPOINTS
sudo blkid /dev/vdb
```

Wenn das Gerät eine unerwartete Dateisystemsignatur oder einen Einhängepunkt aufweist, halten Sie an und klären Sie die Abweichung mit dem Speicherverantwortlichen. Wenn es sich um das freigegebene, leere Gerät handelt, erstellen Sie den Einhängepunkt und anschließend das ausgewählte Dateisystem. Dieses Beispiel verwendet ext4, da der Servicestandard dies vorgibt:

```text
sudo install -d -o root -g root -m 0755 /srv/manifests
sudo mkfs.ext4 -L manifests /dev/vdb
sudo blkid /dev/vdb
sudo mount -t ext4 /dev/vdb /srv/manifests
findmnt /srv/manifests
df -hT /srv/manifests
```

Die von `blkid` zurückgegebene Bezeichnung und UUID identifizieren das neue Dateisystem. Notieren Sie vor dem Bearbeiten von `/etc/fstab` die tatsächliche UUID, anstatt sie zu erraten. Ein dauerhafter Eintrag könnte so aussehen:

```text
UUID=the-observed-uuid  /srv/manifests  ext4  defaults  0  2
```

Ersetzen Sie den Platzhalter durch den ermittelten Wert. Hängen Sie nach dem Speichern des Eintrags das Dateisystem aus und testen Sie die Konfiguration während des Änderungsfensters:

```text
sudo umount /srv/manifests
sudo mount -a
findmnt /srv/manifests
```

Wenn `mount -a` einen Fehler meldet, korrigieren Sie den Eintrag vor dem Neustart. Gehen Sie nicht davon aus, dass ein Tippfehler harmlos ist. Überprüfen Sie anschließend, ob das Dienstkonto der Anwendung im vorgesehenen Verzeichnis eine Testdatei erstellen kann. Entfernen Sie diese Testdatei und vergewissern Sie sich, dass die Anwendung für Schreibzugriffe an diesem Speicherort konfiguriert ist. Das Erstellen eines Dateisystems allein legt keine Eigentumsrichtlinie für die Anwendung fest.

Wenn beim späteren Systemstart ein Dateisystemproblem gemeldet wird, halten Sie Gerätenamen, UUID, Kernelmeldungen und Auswirkungen auf den Dienst fest. Prüfen Sie, ob das Dateisystem eingehängt ist und ob das System es schreibgeschützt geschaltet hat. Planen Sie bei einem vermuteten ext4-Problem eine Offline-Prüfung und wählen Sie Reparaturoptionen anhand der Dateisystem-spezifischen Dokumentation. Lassen Sie das Gerät während einer herkömmlichen Reparatur ausgehängt. Prüfen Sie anschließend das Ergebnis des Prüfprogramms, hängen Sie das Dateisystem ein und überprüfen Sie sowohl Kapazität als auch Anwendungsdaten.

### Vergleich

| Aufgabe | Geeignetes Werkzeug oder Nachweis | Betrieblicher Aspekt |
|---|---|---|
| Gerät und Signaturen identifizieren | `lsblk`, `blkid` | Namen und Signaturen können von den Angaben im Auftrag abweichen |
| Ein Dateisystem erstellen | `mkfs.<type>` | Zerstört vorherige Dateisysteminhalte |
| Dateisystem jetzt anbinden | `mount`, dann `findmnt` | Inhalte des Zielverzeichnisses werden beim Einhängen ausgeblendet |
| Einhängen beim Systemstart konfigurieren | `/etc/fstab`, mit `mount -a` überprüft | Fehlerhafte Einträge können den Systemstart beeinträchtigen oder dazu führen, dass Speicher nicht verfügbar ist |
| Speicherplatz prüfen | `df -h`, `df -i` | Blöcke und Inodes sind unterschiedliche Ressourcen |
| Dateisystemkonsistenz prüfen | Dateisystem-spezifisches Prüfprogramm | Einhängezustand und Dateisystemtyp bestimmen das sichere Verfahren |

Das e2fsprogs-Handbuch dokumentiert mit `e2fsck -n` eine schreibgeschützte Prüfung von ext-Dateisystemen. Prüfe ein ausgehängtes ext4-Volume oder eine Offline-Kopie. Bei eingehängtem Dateisystem können die Ergebnisse ungültig sein, selbst wenn das Gerät schreibgeschützt geöffnet wurde. Gib den geprüften Volume-Pfad an und erfasse Rückgabestatus und gemeldete Zustände, bevor du über eine Reparatur entscheidest.

```console
$ sudo e2fsck -n /dev/vdb
```

## Risiken beim Formatieren und Reparieren

- **Nur anhand der Kapazität formatieren.** Festplatten ähnlicher Größe können zu unterschiedlichen Anwendungen gehören. Vergleichen Sie Seriennummer, Anschluss, UUID und Auftragsdaten, bevor Sie schreiben.
- **In der dauerhaften Konfiguration einen wechselnden Gerätepfad verwenden.** Bevorzugen Sie eine überprüfte UUID oder Bezeichnung und bestätigen Sie, dass sie das vorgesehene Dateisystem kennzeichnet.
- **Über einem bereits gefüllten Verzeichnis einhängen.** Untersuchen Sie das Verzeichnis zuerst, da seine vorhandenen Inhalte bis zum Aushängen ausgeblendet werden.
- **Reparaturen durchführen, während das Dateisystem verwendet wird.** Sorgen Sie für Offline-Zugriff, wenn das Prüfprogramm des Dateisystems diesen erfordert, und sichern Sie nach Möglichkeit einen Wiederherstellungspunkt.
- **Ein Journal als Backup der Anwendung betrachten.** Überprüfen Sie Anwendungsdaten und verwenden Sie eine separate Backupstrategie.
- **Nur freie Blöcke prüfen.** Prüfen Sie auch die Inode-Auslastung, wenn das Erstellen von Dateien trotz scheinbar verfügbarer Kapazität fehlschlägt.

:::exam-lens Erstellen, einhängen und prüfen
- Ein Blockgerät vor dem Erstellen eines Dateisystems auswählen und überprüfen.
- Dateisystemerstellung, Einhängen, dauerhafte Konfiguration und Konsistenzprüfung unterscheiden.
- Fehlgeschlagene Einhängeversuche anhand von Gerät, Signatur, Einhängepunkt und Kernelmeldungen diagnostizieren.
- Je nach gemeldetem Kapazitätssymptom die Block- oder Inode-Auslastung prüfen.
:::

## Dateisystemidentität dokumentieren

- `mkfs.<type>` erstellt Dateisystemstrukturen und kann Daten auf dem gewählten Ziel überschreiben.
- Überprüfen Sie vor dem Formatieren die Geräteidentität und Signaturen.
- Stellen Sie ein Dateisystem über einen Einhängepunkt bereit und überprüfen Sie dauerhafte `/etc/fstab`-Einträge vor dem Neustart.
- Verwenden Sie ein für Dateisystem und Einhängezustand geeignetes Prüf- und Reparaturverfahren.
- Journaling unterstützt die Dateisystemwiederherstellung, ersetzt aber weder Anwendungsprüfungen noch Backups.
