---
exam: lfcs
lang: de
id: lfcs-l-005
title: Einen Linux-Host wiederherstellen, ohne den Schaden zu vergrößern
summary: Start-, Kernel-, Hardware- und Dateisystemfehler beurteilen, Beweise sichern und einen sicheren Wiederherstellungsweg
  wählen.
---

:::brief Bootfehler mit Datenträger-Zeitüberschreitungen
Ein regionaler Lebensmittelhändler meldet, dass sein Inventarserver über Nacht zweimal neu gestartet wurde und nun während des Starts hängen bleibt. Der Speichercontroller hat Zeitüberschreitungen protokolliert, während die Konsole eine Anforderung zur Dateisystemprüfung und einen früheren Kernel-Oops anzeigt. Der diensthabende Administrator muss den Betrieb wiederherstellen, Beweise sichern und Schreibvorgänge auf einer möglicherweise ausfallenden Festplatte vermeiden.
:::

## Belege zu Bootvorgang, Dateisystem und Kernel

### Den Fehler einordnen, bevor Sie eine Reparatur wählen

Ein Symptom ist keine Diagnose. Unterscheiden Sie zwischen einem Hardwarefehler, einem Kernel-Fehler, einem Konfigurationsproblem des Betriebssystems und einer Inkonsistenz des Dateisystems. Ein Problem kann ein anderes verursachen: Ein ausfallender Speicherpfad kann E/A-Fehler hervorrufen, die Schreibvorgänge unterbrechen und Metadaten des Dateisystems inkonsistent zurücklassen. Ein Kernel-Oops ist ein schwerwiegender, behebbarer Fehler. Ein Kernel-Panic hält das System an. Der Linux-Kernel-Leitfaden zur Fehlerberichterstattung unterscheidet diese Zustände ausdrücklich und empfiehlt, die Meldungen im jeweiligen Umfeld zu erfassen. Bezeichnen Sie nicht jeden Startfehler als Dateisystemproblem, nur weil das System sein normales Ziel nicht erreicht.

Beginnen Sie mit den Informationen, die das System noch liefern kann. Notieren Sie Uhrzeit, Host, kürzlich vorgenommene Änderungen, den genauen Konsolentext und ob der Rechner neu gestartet wurde oder eingefroren ist. Wenn das System läuft, untersuchen Sie das Journal des aktuellen Starts und den Kernel-Ringpuffer. Nach einem Neustart sind Protokolle früherer Starts möglicherweise nur verfügbar, wenn persistente Journal-Speicherung konfiguriert war. Ein entfernter Protokollierungsdienst, eine Hypervisor-Konsole, ein BMC-Ereignisprotokoll oder ein Protokoll des Speichercontrollers kann Beweise enthalten, die auf der lokalen Festplatte nicht mehr verfügbar sind. Bewahren Sie Zeitstempel auf und löschen Sie während der Untersuchung keine Protokolle.

### Den Datenpfad schützen

Wenn die Hardware Lesefehler meldet, können wiederholte Versuche die Verfügbarkeit verschlechtern und den Ausfall eines Geräts beschleunigen. Prüfen Sie den Speicherpfad und den Gerätezustand mit den unterstützten Verwaltungswerkzeugen der Plattform. Vergewissern Sie sich, dass der Kernel die erwarteten Blockgeräte erkennt und sich die Gerätenamen nicht geändert haben. Eine Rettungsumgebung kann dabei helfen, Dateisysteme zu untersuchen, ohne sie für den normalen Betrieb einzuhängen. Wenn das Gerät physisch ausfällt oder die Daten unersetzlich sind, hat ein genehmigtes Image- oder Backup-Wiederherstellungsverfahren Vorrang vor Reparaturversuchen. Ein Reparaturprogramm ändert Metadaten. Fehlende Anwendungsdaten kann es nicht rekonstruieren.

Dateisystemwerkzeuge unterscheiden sich je nach Dateisystem und Distribution. Ermitteln Sie das Dateisystem mit Werkzeugen wie `lsblk -f` und `blkid` und verwenden Sie anschließend dessen dokumentiertes Prüfprogramm, während das Dateisystem nicht eingehängt ist. Führen Sie keine allgemeine Prüfung auf einem eingehängten Root-Dateisystem aus. Manche Dateisysteme spielen beim Einhängen das Journal erneut ab und verwenden andere Reparaturverfahren. Befolgen Sie die Dokumentation des jeweiligen Dateisystems. Auch ein fehlerfreies Prüfergebnis beweist nicht, dass die zugrunde liegende Festplatte oder der Controller intakt ist.

### Wiederherstellungsumgebungen und Startdiagnose

Eine Wiederherstellungs- oder Rettungsumgebung startet ein separates Userspace-System, damit ein Administrator das installierte Betriebssystem untersuchen kann, ohne sich auf dessen normalen Startvorgang zu verlassen. Sie kann das Root-Dateisystem unter einem temporären Einhängepunkt bereitstellen. Überprüfen Sie das Ziel sorgfältig, bevor Sie Dateien bearbeiten oder einen Reparaturbefehl ausführen. In einer Notfall-Shell können Gerätenamen, Netzwerkzugriff und verfügbare Werkzeuge von denen des installierten Systems abweichen.

Wenn das System eine initramfs-Eingabeaufforderung erreicht, untersuchen Sie die Meldungen, die dazu geführt haben. Häufige Ursachen sind ein nicht auffindbares Root-Gerät, ein nicht einhängbares Dateisystem, ein nicht geladenes benötigtes Modul oder ein ungültiger Bootparameter. Vergleichen Sie die konfigurierte Root-Kennung mit stabilen Kennungen wie Dateisystem-UUIDs. Prüfen Sie, ob der erwartete Speichertreiber vorhanden ist. Wenn ein kürzliches Kernel-Update als Ursache vermutet wird, kann die Auswahl eines zuvor installierten Kernels im Bootmenü den Zugriff wiederherstellen, während der neue Kernel untersucht wird. Das ist ein Diagnose- und Wiederherstellungsschritt, kein Beweis dafür, dass der ältere Kernel dauerhaft die Lösung ist.

### Kernel-Fehler und Panic-Verhalten

Die Kernel-Dokumentation beschreibt Panic-Steuerungen unter `/proc/sys/kernel`. Ein positiver Wert von `panic` legt die Verzögerung bis zum automatischen Neustart fest, null wartet unbegrenzt, und ein negativer Wert fordert einen sofortigen Neustart an. `panic_on_oops` legt fest, ob ein Oops oder BUG sofort einen Panic auslöst. Diese Steuerungen beeinflussen die Fehlerbehandlung. Eine Änderung daran behebt nicht die Ursache. In Produktionsumgebungen muss die Neustartrichtlinie zur Absturzaufzeichnung, Verfügbarkeit und Watchdog-Konfiguration passen. Ein Host, der neu startet, bevor ein Absturzabbild erfasst wurde, kann Beweise verlieren. Ein Host, der unbegrenzt wartet, muss möglicherweise von einem Bediener wiederhergestellt werden.

Bevor Sie Panic-Einstellungen ändern, müssen Sie wissen, wie der Host ein Abbild erfasst und den Betrieb wieder aufnimmt. Notieren Sie den aktuellen Wert und jede Änderung. Eine persistente sysctl-Konfiguration ist von einem vorübergehenden Schreibvorgang nach `/proc/sys` getrennt. Eine Taint-Kennzeichnung kann helfen, die bei einem Kernelproblem vorliegenden Bedingungen zu erklären. Werten Sie sie jedoch zusammen mit dem Startprotokoll und dem Verlauf der Plattform aus.

## Journal des installierten Systems aus der Rettungsumgebung lesen

Der Server des Händlers ist über seine Verwaltungskonsole noch erreichbar, aber die Anwendung ist ausgefallen. Der Administrator notiert zuerst den angezeigten Fehler und prüft die externe Speicherwarnung. Die Konsole meldet eine E/A-Zeitüberschreitung auf der virtuellen Festplatte, die das Root-Dateisystem enthält. Diese Erkenntnis ändert den Plan: Erzwingen Sie nicht wiederholt normale Starts und führen Sie keine Reparaturwerkzeuge auf einem eingehängten Volume aus.

In der Wiederherstellungs-Shell erfasst der Bediener die Geräte und Dateisystemtypen:

```sh
lsblk -o NAME,TYPE,SIZE,FSTYPE,UUID,MOUNTPOINTS
blkid
journalctl --list-boots
```

Vergleichen Sie die Ausgabe mit dem erwarteten Layout. Wenn die Root-UUID vorhanden ist, das Gerät aber Fehler meldet, prüfen Sie den Zustand der virtuellen Festplatte und des Datastores und bestätigen Sie anschließend das Backup. Stabilisieren oder klonen Sie das Volume vor der Reparatur. Gehen Sie nicht davon aus, dass `/dev/vda` im Rettungsmodus das vorgesehene Root-Gerät ist.

Sobald der Speicherpfad stabil ist, hängt der Administrator das installierte Root-Dateisystem schreibgeschützt ein, um Protokolle und Konfiguration zu untersuchen. Das genaue Gerät und die dateisystemspezifischen Optionen hängen von der verifizierten Bestandsaufnahme ab. Der Administrator prüft, sofern verfügbar, das Journal des vorherigen Starts, die Kernel-Meldungen und die Bootloader-Einträge. Die Beweise weisen auf ein neues Kernelpaket hin, auf das Speicherzeitüberschreitungen folgten. Der Host kann für eine kontrollierte Wiederherstellung des Betriebs einen zuvor installierten Kernel starten, während der Eigentümer den neuen Kernel auf einem Klon außerhalb der Produktionsumgebung testet.

Wenn nach Behebung des Speicherproblems weiterhin eine Dateisysteminkonsistenz besteht, planen Sie eine Ausfallzeit, hängen Sie das betroffene Dateisystem aus, überprüfen Sie ein aktuelles Backup oder Image und führen Sie das dateisystemspezifische Prüfprogramm im dokumentierten Reparaturmodus aus. Prüfen Sie die vorgeschlagenen Änderungen, wenn das Werkzeug einen Modus ohne Änderungen unterstützt. Erfassen Sie die Ausgabe. Hängen Sie das Dateisystem nach der Reparatur ein und überprüfen Sie wichtige Verzeichnisse, Eigentümerschaft, Anwendungsdaten und den Dienststart. Prüfen Sie anschließend erneut die Hardware- und Kernel-Protokolle. Die Reparatur ist erst abgeschlossen, wenn die ursprüngliche Ursache behoben ist und die Überwachung keine Auffälligkeiten mehr zeigt.

Bewahren Sie bei einer Kernel-Panic-Untersuchung nach Möglichkeit Konsolenausgabe und entfernte Protokolle auf, bevor Sie neu starten. Prüfen Sie die aktuelle Panic-Richtlinie, statt sie reflexartig zu ändern:

```sh
sysctl kernel.panic kernel.panic_on_oops
cat /proc/sys/kernel/tainted
```

Die Werte helfen, das Verhalten zu erklären, bestimmen aber nicht selbstständig, welche Komponente ausgefallen ist. Vergleichen Sie die Zeitstempel mit Paketverlauf, Hardwareereignissen und Änderungen der Arbeitslast. Dokumentieren Sie jede Einstellungsänderung und den Rücksetzplan. Überprüfen Sie die Wiederherstellung während eines geplanten Zeitfensters, niemals durch einen Absturz der Produktionsumgebung.

| Beleg | Wahrscheinlicher Untersuchungsbereich | Sicherer nächster Schritt |
|---|---|---|
| Wiederholte E/A-Fehler eines Geräts | Festplatte, Controller, Datastore oder Transportweg | Gerät stabilisieren oder ein Image erstellen, bevor Sie das Dateisystem reparieren |
| Root-UUID in der Rettungsumgebung nicht vorhanden | Geräteerkennung, Treiber, Anbindung oder Kennung | Gerätebestand und Speicherpfad prüfen |
| Oops, danach läuft das System weiter | Kernel- oder Modulfehler | Protokolle sichern, Änderungen abgleichen und den Dienstzustand beurteilen |
| Panic und automatischer Neustart | Kernel-Fehlerrichtlinie und Absturzerfassung | Protokolle und Panic-Einstellungen prüfen, Umgang mit dem Speicherabbild verifizieren |
| Dateisystemprüfprogramm meldet Metadatenschäden | Dateisystemzustand, möglicherweise als Folge eines Hardwarefehlers | Offline nach Backup und Prüfung des Speicherzustands reparieren |

Die Rettungsumgebung besitzt ein eigenes Journal. Nach Stabilisierung des Datenträgers und Einhängen des installierten Systems unter `/mnt/recovered` kann systemd 257 das dauerhafte Journal dieses Systems mit `--root=` lesen. Liste zuerst die verfügbaren Bootvorgänge auf und wähle daraus die gewünschte Boot-ID. Im Journal eines anderen Rechners wählt `-b -1` den Bootvorgang vor dem zuletzt erfassten. Damit kann der gesuchte Fehler übergangen werden. Wurde der Bootvorgang nie dauerhaft ins Journal geschrieben, nutze zuvor erfasste Konsolenausgaben oder externe Protokolle. Das Beispiel liest nur die Bootliste der eingehängten Kopie. Einhängen und dateisystemspezifische Vorkehrungen gehören in den Wiederherstellungsplan.

```console
$ sudo journalctl --root=/mnt/recovered --list-boots
```

## Risiken für Daten und Diagnosebelege

- **Reparatur auf einem eingehängten Dateisystem ausführen.** Prüfen Sie den Einhängezustand und verwenden Sie das unterstützte Offline-Verfahren des Dateisystems.
- **Eine Dateisystemwarnung als eigentliche Ursache behandeln.** Prüfen Sie zuerst Gerät, Controller und Speicherdienst auf zugrunde liegende Fehler.
- **Wiederholt neu starten, um zu sehen, ob das Problem verschwindet.** Jeder Versuch kann Zeitstempel verwischen oder weitere Schreibvorgänge auslösen. Sichern Sie die Beweise und verwenden Sie einen kontrollierten Wiederherstellungsplan.
- **Annehmen, dass der Gerätename stabil ist.** Gleichen Sie UUIDs, erwartete Größen und das dokumentierte Systemlayout ab, bevor Sie etwas einhängen oder reparieren.
- **Das Panic-Verhalten ändern, ohne die Absturzerfassung zu prüfen.** Eine kürzere Neustartverzögerung kann nützliche Beweise verwerfen, während unbegrenztes Warten einen Ausfall verlängern kann.
- **Einen erfolgreichen Start als abgeschlossene Reparatur betrachten.** Überprüfen Sie nach Wiederaufnahme des Betriebs Daten, Protokolle, Hardwarezustand und erneutes Auftreten.

:::exam-lens Reihenfolge der Wiederherstellung und Datenschutz
- Einen Oops von einem Panic unterscheiden und benennen, welche Beweise jeweils zurückbleiben.
- Eine Wiederherstellungsumgebung auswählen, wenn das installierte Betriebssystem sich nicht sicher selbst reparieren kann.
- Geräteidentität und Einhängezustand vor der Dateisystemwartung prüfen.
- Ein Dateisystemsymptom von einer Ursache in der Hardware oder im Speicherpfad unterscheiden.
- Erklären, wie Panic-Einstellungen das Neustartverhalten beeinflussen, ohne sie mit einer Reparatur zu verwechseln.
:::

## Bootstörung abschließen

- Ordnen Sie den Fehler ein und sichern Sie Protokolle, bevor Sie Änderungen am Host vornehmen.
- Schützen Sie ein ausfallendes Speichergerät, bevor Sie eine Dateisystemreparatur versuchen.
- Verwenden Sie verifizierte Kennungen und führen Sie keine Reparaturwerkzeuge auf eingehängten Dateisystemen aus.
- Behandeln Sie einen früheren Kernel als kontrollierte Wiederherstellungsoption, während Sie eine Regression untersuchen.
- Prüfen Sie Panic- und Absturzerfassungsverhalten als Teil des Wiederherstellungskonzepts.
