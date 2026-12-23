---
exam: lfcs
lang: de
id: lfcs-l-020
title: Remote-Speicherpfade auswählen und Fehler beheben
summary: Binde entfernte Dateidienste für gemeinsam genutzte Dateien ein und behandle Netzwerkblockgeräte als remote angesprochene
  Datenträger mit lokalen Dateisystemaufgaben.
---

:::brief Remote-Speicher für eine Render-Farm
Ein Designstudio verschiebt seine gemeinsam genutzten Render-Assets von einem lokalen Datenträger auf einen Storage-Server. Ein zweites Ticket fordert einen Remote-Block-Export zur Unterstützung eines Testgeräts. Der Operations-Techniker muss das passende Zugriffsmodell auswählen, zuverlässige Einbindungen konfigurieren und Netzwerkfehler von Dateisystemfehlern unterscheiden.
:::

## Dateifreigaben, Blockgeräte und Mount-Richtlinien

### Entfernter Dateidienst und entferntes Blockgerät sind unterschiedliche Ebenen

NFS stellt entfernte Dateien und Verzeichnisse über ein eingebundenes Dateisystem bereit. Clients verwenden Pfade, Dateioperationen, Berechtigungen und serverseitige Exporte. Es eignet sich, wenn mehrere Hosts Zugriff auf einen gemeinsam genutzten Verzeichnisbaum benötigen und der Server für die Bereitstellung dieses Dateisystems verantwortlich ist. Anwendungen arbeiten mit normalen Dateien, anstatt ein entferntes Datenträgergerät zu verwalten.

Ein Network Block Device (NBD) stellt dem Client einen Remote-Export als Blockgerät zur Verfügung. Der Client kann dann ein Dateisystem auf diesem Gerät anlegen und lokal einbinden. Die Kernel-Dokumentation beschreibt dies als Verwendung eines Remote-Servers als Blockgerät. Dadurch liegt die Verantwortung für das Dateisystem beim Client, einschließlich Formatierung, Einbindung und Überprüfungen. Ein Dateisystem wird dadurch nicht automatisch für gleichzeitige Einbindungen durch unabhängige Clients sicher. Ein gewöhnliches lokales Dateisystem sollte nicht auf mehreren Hosts mit Lese- und Schreibzugriff eingebunden werden, es sei denn, ein clusterfähiges Design sorgt ausdrücklich für Koordination.

Die Wahl richtet sich danach, wem das Dateisystem gehört und wie die Freigabe erfolgen soll. Verwenden Sie ein Dateiübertragungsprotokoll, wenn der Server den Verzeichnisbaum verwaltet und Clients gemeinsam genutzte Dateien benötigen. Verwenden Sie ein Blockprotokoll, wenn ein Client eine Blockgeräte-Abstraktion benötigt und die Anwendung oder ein übergeordnetes Storage-Design deren Nutzung steuert. Eine Remote-Blockverbindung hängt weiterhin von der Verfügbarkeit des Netzwerks und des Servers ab; die Latenz beeinflusst das Ein-/Ausgabeverhalten.

### NFS-Einbindungskonfiguration und Berechtigungen

Bei einer NFS-Einbindung werden ein Server-Export und ein lokaler Einbindungspunkt angegeben, zum Beispiel `server:/exports/render` unter `/srv/render`. Der Client benötigt Netzwerkerreichbarkeit, Namensauflösung und einen freigegebenen Export. Der Zugriff kann fehlschlagen, wenn Serverrichtlinien, Benutzer- oder Gruppen-IDs oder Verzeichnisberechtigungen nicht übereinstimmen.

NFS-Optionen beeinflussen das Verhalten bei Unterbrechungen. Eine Hard-Einbindung wiederholt Operationen, wenn der Server nicht verfügbar ist, während eine Soft-Einbindung Anwendungen nach Erreichen der Wiederholungsgrenzen Fehler zurückgeben kann. Diese Entscheidungen können die Datenintegrität und die Fehlerbehandlung der Anwendungen beeinflussen. Wählen Sie das Wiederholungsverhalten nicht unbedacht aus und übernehmen Sie keine Optionen, ohne deren dokumentierte Bedeutung zu verstehen. NFS-Versionen und Sicherheitsmechanismen unterscheiden sich ebenfalls je nach Umgebung. Verwenden Sie die vom Storage-Team genehmigte Version und Authentifizierungsrichtlinie.

NFS verwaltet den Status geöffneter Dateien und Sperren zwischen Clients und Servern. Eine Netzwerkunterbrechung kann sich daher auf laufende Operationen und deren Wiederherstellung auswirken. Die Kernel-Client-Dokumentation beschreibt die Statusverwaltung und Wiederherstellungsfunktionen. Unterscheiden Sie bei der Störungsbehebung eine nicht reagierende Einbindung von einer Meldung über eine lokale Dateisystembeschädigung. Prüfen Sie zunächst DNS, Routing, Firewall-Erreichbarkeit, Serverzustand und Einbindungsstatus, bevor Sie Reparaturwerkzeuge für lokale Blockgeräte aufrufen.

### NBD hat Auswirkungen auf lokale Blockgeräte

Ein NBD-Clientgerät, häufig mit dem Namen `/dev/nbd0`, leitet Lese- und Schreibvorgänge an einen Remote-Export weiter. Das Kernel-Modul auf der Clientseite unterstützt das Gerät, während der Server im Userspace arbeitet. Überprüfen Sie das Gerät vor der Verwendung wie einen lokalen Datenträger. Eine Formatierung löscht die exportierten Daten.

Der Client muss sich mit dem richtigen Server-Export verbinden, die erwartete Größe und vorhandene Signaturen überprüfen und ein genehmigtes Dateisystem oder einen übergeordneten Volume-Manager verwenden. Eine Unterbrechung kann Ein-/Ausgabevorgänge unterbrechen. Je nach Fehler und Verhalten des Clients können Anwendungen blockieren, Schreibvorgänge fehlschlagen oder Gerätefehler melden. Trennen Sie ein NBD-Gerät nicht, solange es eingebunden ist oder verwendet wird. Hängen Sie abhängige Dateisysteme aus und beenden Sie die Clientverbindung gemäß der Dokumentation der installierten NBD-Werkzeuge.

NBD ist kein Ersatz für NFS, wenn mehrere Clients ein Verzeichnis gemeinsam nutzen müssen. NBD stellt einen Bytebereich als Blockgerät bereit, aber kein koordiniertes gemeinsam genutztes Dateisystem. Umgekehrt stellt NFS kein rohes Blockgerät für Partitionierung oder die lokale Erstellung eines Dateisystems bereit. Diese Abgrenzung verhindert versehentliche Dateisystembeschädigungen und unklare Zuständigkeiten.

### Dauerhafte Einbindungen erfordern die Beachtung von Abhängigkeiten

`/etc/fstab` kann sowohl lokale als auch entfernte Einbindungen beschreiben. Für entfernte Einbindungen kann eine Netzwerk-Online-Reihenfolge erforderlich sein oder eine Option, die den Systemstart fortsetzen lässt, wenn ein Server nicht verfügbar ist. Die genauen Optionen hängen vom Init-System und der Distribution ab. Prüfen Sie die Dokumentation der installierten Version von `mount` und von systemd für den jeweiligen Host, anstatt anzunehmen, dass alle Systeme Optionen gleich interpretieren.

Eine dauerhafte Einbindung sollte einen stabilen Servernamen oder eine stabile Adresse sowie den genehmigten Exportpfad verwenden. Bei NFS besteht die Quelle aus einem Server und einem exportierten Pfad, nicht aus einer lokalen Dateisystem-UUID. Bei einem NBD-Dateisystem ist die Einbindungsquelle das verbundene Blockgerät oder eine stabile Dateisystemkennung auf diesem Gerät. Ein separater Mechanismus muss sicherstellen, dass die NBD-Verbindung zuerst hergestellt wird. Ein Einbindungseintrag allein stellt keine Blockverbindung her.

## Render-Freigabe mit Dienstkonto prüfen

Prüfen Sie bei einem gemeinsam genutzten Render-Verzeichnis die Namensauflösung und Erreichbarkeit. Bestätigen Sie den Export mit dem Storage-Verantwortlichen, erstellen Sie einen Einbindungspunkt und führen Sie eine temporäre Einbindung durch:

```text
getent hosts storage01.example.net
sudo install -d -o root -g root -m 0755 /srv/render
sudo mount -t nfs -o nfsvers=4.2 storage01.example.net:/exports/render /srv/render
findmnt -t nfs,nfs4
df -hT /srv/render
```

Die angezeigte Version dient als Beispiel. Prüfen Sie, ob Server und Client sie unterstützen. Testen Sie den Zugriff als Dienstkonto und nicht nur als root. Wenn der Zugriff fehlschlägt, vergleichen Sie numerische Benutzer- und Gruppenkennungen sowie die Exportberechtigungen. Wenn die Einbindung hängt, prüfen Sie DNS, Routen, Firewall-Richtlinien, den Serverzustand und Kernel-Meldungen.

Nachdem die temporäre Einbindung funktioniert, dokumentieren Sie sie in `/etc/fstab` gemäß der genehmigten Optionsrichtlinie:

```text
storage01.example.net:/exports/render  /srv/render  nfs  nfsvers=4.2,_netdev  0  0
```

Die Markierung `_netdev` kennzeichnet in systemd-verwalteten Umgebungen eine Netzwerkabhängigkeit. Prüfen Sie die Dokumentation des Hosts zum Startverhalten. Testen Sie mit `mount -a` und bestätigen Sie Quelle und Ziel mit `findmnt`, bevor Sie neu starten.

Stellen Sie für ein NBD-gestütztes Testgerät die Verbindung mit dem installierten Client und den dokumentierten Exportparametern her. Überprüfen Sie das Gerät, bevor Sie etwas erstellen oder einbinden:

```text
lsblk -o NAME,SIZE,TYPE,FSTYPE,UUID,MOUNTPOINTS
sudo blkid /dev/nbd0
```

Wenn der Export ein Dateisystem enthält, überprüfen Sie dessen Identität mit dem Storage-Verantwortlichen. Wenn bestätigt wurde, dass er leer und entbehrlich ist, erstellen Sie das angegebene Dateisystem und binden Sie es ein. Beenden Sie vor dem Trennen das Testgerät, hängen Sie das Dateisystem aus, vergewissern Sie sich, dass kein Prozess das Gerät verwendet, und befolgen Sie die Anweisungen für den NBD-Client. Nehmen Sie nicht an, dass die Verbindung beim Systemstart automatisch wiederhergestellt wird.

Wenn eine entfernte Einbindung nicht verfügbar ist, ermitteln Sie mit `findmnt` und `mount` ihren Zustand. Prüfen Sie die Client-Protokolle auf Transportfehler und testen Sie anschließend Namensauflösung und Erreichbarkeit. Führen Sie `fsck` nicht für einen NFS-Pfad aus: Er ist kein lokales Blockgerät. Stellen Sie bei NBD fest, ob das Gerät verbunden ist und ob Ein-/Ausgabevorgänge fehlschlagen. Befolgen Sie vor einer Reparatur das Wiederherstellungsverfahren des Storage-Anbieters, da der Export möglicherweise anderswo verwendet wird oder die einzige Datenkopie enthält.

### Vergleich

| Eigenschaft | Entferntes NFS-Dateisystem | Entferntes NBD-Blockgerät |
|---|---|---|
| Sicht des Clients | Dateien und Verzeichnisse | Ein Blockgerät |
| Verantwortlicher für das Dateisystem | In der Regel der Server-Export | Client oder übergeordnetes Storage-Design |
| Typischer Zugriff | Gemeinsam genutzte Dateien über eine Einbindung | Block-Ein-/Ausgabe, danach lokale Partition oder Dateisystemnutzung |
| Verhalten bei mehreren Clients | Für Netzwerkdateizugriff unter Berücksichtigung der Serverrichtlinien ausgelegt | Für gemeinsam genutzte Dateisysteme mit Schreibzugriff ist ausdrückliche Koordination erforderlich |
| Hinweise auf Fehler | Probleme mit Namen, Netzwerk, Export, Identität oder Server | Probleme mit Verbindung, Gerät, Block-Ein-/Ausgabe oder Dateisystem |
| Zuständigkeit für Reparaturen | Storage-Administrator des Servers verwaltet das zugrunde liegende Dateisystem | Vor gerätebezogenen Prüfungen oder Reparaturen abstimmen |

Das Linux-NFS-Handbuch beschreibt Wiederholungen mit `hard` und das begrenzte Fehlerverhalten von `soft`. Hard-Mounts sind die Voreinstellung. Soft-Timeouts können bei manchen Workloads zu Datenbeschädigung führen. Verwende sie daher nicht nur zur Verkürzung der Bootzeit. Plane Aktivierungszeitpunkt und Verhalten bei abgebrochenen Anfragen getrennt. Prüfe bei der Render-Freigabe den geladenen Mount mit vorgesehenen Optionen und teste als Anwendungskonto eine kleine erlaubte Operation.

```console
$ findmnt --mountpoint /srv/render --output SOURCE,FSTYPE,OPTIONS
```

## Einhängen und Verhalten bei Serverausfall

- **Ein Blockgerät verwenden, obwohl Benutzer gemeinsam genutzte Dateien benötigen.** Bevorzugen Sie einen Dateidienst wie NFS, wenn der Server den gemeinsam genutzten Verzeichnisbaum verwalten soll.
- **Ein NBD-Dateisystem von mehreren gewöhnlichen Clients mit Lese- und Schreibzugriff einbinden.** Verwenden Sie ein clusterfähiges Dateisystem oder ein Design mit einem einzelnen Schreibzugriff und ausdrücklicher Absicherung.
- **Einen Remote-Block-Export formatieren, damit er nutzbar erscheint.** Prüfen Sie Signaturen und lassen Sie ausdrücklich bestätigen, dass der Export leer und diesem Client zugewiesen ist.
- **Einen Ausfall einer entfernten Einbindung als lokale Beschädigung behandeln.** Diagnostizieren Sie zuerst DNS, Routing, Firewall, Serverzustand und Verbindungsstatus.
- **Annehmen, dass der Eintrag `/etc/fstab` eine NBD-Verbindung herstellt.** Konfigurieren Sie die Verbindung separat und legen Sie ihre Reihenfolge gegenüber der Einbindung des Dateisystems auf dem Gerät fest.
- **Tests mit dem Dienstkonto überspringen.** Der Zugriff als root beweist nicht, dass die Anwendungsidentität über die erwarteten Berechtigungen verfügt.

:::exam-lens Remote-Datei- oder Blockspeicher auswählen
- Unterscheiden Sie ein Netzwerkdateisystem von entferntem Block-Storage anhand dessen, was der Client sieht.
- Konfigurieren und überprüfen Sie eine entfernte Einbindung mit dem richtigen Server-Export und lokalen Einbindungspunkt.
- Diagnostizieren Sie Fehler beim Fernzugriff auf der Ebene von Namen, Netzwerk, Export, Berechtigungen und Storage.
- Vermeiden Sie unsichere gleichzeitige Nutzung oder Reparaturen an einem entfernten Blockgerät.
:::

## Zugriff und Wiederherstellung dokumentieren

- NFS stellt einen vom Server verwalteten Dateibaum über eine Client-Einbindung bereit.
- NBD stellt einen Remote-Bytebereich als Blockgerät für den Client bereit, der für das Dateisystem lokal verantwortlich ist.
- Bestätigen Sie Export, Identität, Version, Konnektivität und Startabhängigkeiten vor einer dauerhaften Konfiguration.
- Ein Einbindungseintrag stellt weder eine NBD-Verbindung her noch koordiniert er mehrere Schreibzugriffe auf ein Dateisystem.
- Diagnostizieren Sie Transport- und Serverbedingungen, bevor Sie eine Reparatur des Dateisystems in Betracht ziehen.
