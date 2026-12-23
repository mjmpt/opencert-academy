---
exam: lfcs
lang: de
id: lfcs-l-021
title: Swap sicher erstellen und aktivieren
summary: Bereiten Sie eine Swap-Datei vor, aktivieren Sie sie und machen Sie die Konfiguration dauerhaft.
---

:::brief Begrenzte Swap-Kapazität für den Buchhaltungs-Host
Ein kleiner Buchhaltungsserver meldet während seines Monatsabschluss-Exports Speicherdruck. Das Team hat eine dedizierte 2-GiB-Swap-Datei auf dem Root-Dateisystem als temporäre Kapazität genehmigt, bis eine RAM-Aufrüstung geplant werden kann. Sie müssen die Datei initialisieren, sie ohne Neustart aktivieren und sicherstellen, dass beim nächsten Systemstart dieselbe Datei verwendet wird.
:::

## Swap-Bereiche, Aktivierung und Prioritäten

### Zweck und Grenzen von Swap

Linux-Swap stellt einen datenträgergestützten Bereich für Speicherseiten bereit, die der Kernel aus dem physischen Speicher verschieben kann. Swap kann einem System helfen, vorübergehenden Speicherdruck abzufangen, doch Datenträger sind wesentlich langsamer als RAM. Swap behebt kein Speicherleck und lässt einen zu klein dimensionierten Host nicht wie einen größeren arbeiten. Überwachen Sie nach der Aktivierung die Speicher- und Swap-Aktivität und beheben Sie dann die Ursache für anhaltenden Speicherdruck.

Bei der Kapazitätsplanung sollten die erwartete Arbeitslast und die Folgen einer Speichererschöpfung berücksichtigt werden. Swap kann kurze Spitzen abfedern, garantiert jedoch nicht, dass der Kernel bei starkem Speicherdruck jeden Prozess erhalten kann. Prüfen Sie neben den Speicherkurven auch die Kernel- und Dienstprotokolle. Eine steigende Swap-in- und Swap-out-Rate kann darauf hindeuten, dass der Host thrashte und der Speicherverkehr mit der Ein- und Ausgabe von Anwendungen konkurriert. Planen Sie zusätzlichen Speicher ein oder reduzieren Sie die Arbeitslast, statt eine größere Swap-Zuweisung als dauerhafte Abhilfe zu betrachten.

Swap kann über ein Blockgerät oder eine Datei bereitgestellt werden. Eine Partition wird als dediziertes Gerät verwaltet. Eine Datei lässt sich möglicherweise einfacher bereitstellen, sofern Dateisystem und Kernel sie unterstützen. Die genaue Unterstützung und die betrieblichen Einschränkungen können je nach Dateisystem und Distribution variieren. Das folgende Verfahren verwendet eine Datei auf einem herkömmlichen lokalen Dateisystem und überprüft das Ergebnis, bevor die Systemstartkonfiguration geändert wird.

### Initialisierung und Aktivierung sind getrennte Schritte

`mkswap` schreibt Metadaten für den Swap-Bereich. Der Bereich wird dadurch nicht aktiviert. `swapon` aktiviert eine vorbereitete Datei oder ein vorbereitetes Gerät für das Paging. `swapon --show` zeigt aktive Bereiche an, während `/proc/swaps` eine weitere Ansicht bereitstellt. `swapoff` deaktiviert einen Bereich. Wenn sich darin verwendete Seiten befinden, kann zum Deaktivieren Speicher erforderlich sein, in den diese Seiten verschoben werden. Prüfen Sie den verfügbaren Speicher, bevor Sie versuchen, einen Bereich auf einem ausgelasteten Server zu entfernen.

Prüfen Sie vor der Bereitstellung den freien Speicherplatz des Dateisystems und den Systemänderungsdatensatz. Verwenden Sie einen eindeutig benannten Pfad, damit die Datei nicht mit Anwendungsdaten verwechselt werden kann. Eine Datei, die mit einer weit gefassten Umask erstellt wird, kann kurzzeitig für andere Benutzer lesbar sein. Erstellen Sie sie daher von Anfang an mit restriktivem Eigentümer und Modus. Falls ein Befehl mittendrin fehlschlägt, prüfen Sie Dateigröße und Metadaten, bevor Sie es erneut versuchen. Die vorgesehene Größe, der tatsächlich belegte Speicherplatz und die verfügbare Dateisystemkapazität sollten zueinander passen.

Der Initialisierungsschritt zerstört den Inhalt der Zieldatei. Prüfen Sie vor der Ausführung Pfad, Größe, Eigentümer und Berechtigungen. Richten Sie `mkswap` nicht auf ein Dateisystem mit Daten, die erhalten bleiben müssen. Bei einer Partition müssen Sie deren Identität zusätzlich mit Werkzeugen wie `lsblk` und `blkid` überprüfen. Ein falscher Gerätepfad kann wichtige Metadaten zerstören.

### Dauerhafte Konfiguration und Identität

Ein Eintrag in `/etc/fstab` gibt den Systemstartwerkzeugen an, welche Swap-Bereiche aktiviert werden sollen. Verwenden Sie nach Möglichkeit eine stabile Kennung. Gerätenamen wie `/dev/sdb2` können sich mit der Reihenfolge der Hardwareerkennung ändern. Eine Swap-Datei kann stattdessen über ihren absoluten Pfad angegeben werden. In den fstab-Feldern ist das Einhängeziel `none` und der Typ `swap`; die übrigen Felder entsprechen dem Standardformat.

Führen Sie für jeden Swap-Bereich genau einen maßgeblichen fstab-Eintrag. Doppelte Einträge können die erwartete Funktionsweise bei der Fehlersuche verschleiern, selbst wenn bereits aktive Geräte stillschweigend übersprungen werden. Bei einem kontrollierten Test können Sie die konfigurierte Quelle mit dem in `swapon --show` angezeigten Gerät vergleichen. Bezeichnungen und UUIDs lassen sich auch mit `blkid` prüfen. Bewahren Sie nach der Änderung die Befehlsausgabe im Wartungsprotokoll auf, damit der nächste Bediener weiß, welcher Bereich aktiviert wurde.

`swapon -a` aktiviert geeignete Swap-Einträge aus fstab. Einträge, die mit `noauto` gekennzeichnet sind, werden von dieser Sammelaktivierung ausgeschlossen. Laden Sie auf einem systemd-Host nach der Bearbeitung von fstab den Manager neu, damit die generierten Units die Änderung übernehmen. Eine erfolgreiche Bearbeitung allein beweist nicht, dass der konfigurierte Swap aktiv ist. Überprüfen Sie sowohl den laufenden Zustand als auch den dauerhaften Eintrag.

### Prioritäten und mehrere Bereiche

Linux kann mehrere Swap-Bereiche verwenden. Die Option `pri=` in fstab oder ein Prioritätsargument für `swapon` legt die relative Bevorzugung fest. Höhere Zahlenwerte haben Vorrang vor niedrigeren. Wenn keine Priorität konfiguriert ist, weist der Kernel negative Prioritäten zu. Fügen Sie keine Prioritätsregel ohne Grund hinzu. Stellen Sie zuerst fest, ob mehrere Bereiche erforderlich sind, und berücksichtigen Sie deren zugrunde liegende Geräte und Fehlerdomänen.

| Auswahl | Betrieblicher Einsatz | Wichtigster Aspekt |
|---|---|---|
| Swap-Datei | Kapazität ohne Neupartitionierung hinzufügen | Dateisystemunterstützung prüfen und Datei schützen |
| Swap-Partition | Dedizierter Blockbereich | Geräteidentität vor der Initialisierung überprüfen |
| Temporäre Aktivierung | Sofortiger Test oder Reaktion auf einen Vorfall | Nach einem Neustart verloren, sofern nicht dauerhaft konfiguriert |
| fstab-Eintrag | Erneute Aktivierung beim Systemstart | Syntax überprüfen und mit `swapon -a` testen |

## Backing-Datei und aktiven Swap prüfen

Der Administrator prüft zuerst, ob auf dem vorgesehenen Dateisystem ausreichend Speicherplatz vorhanden und der Pfad noch nicht belegt ist. Die folgenden Befehle verwenden einen dedizierten Pfad und eine Größe von 2 GiB. Sie erfordern Root-Berechtigungen. Die Methode `fallocate` wird auf geeigneten Dateisystemen häufig unterstützt. Prüfen Sie vor der Verwendung dennoch die Anforderungen des lokalen Dateisystems.

```sh
install -o root -g root -m 0600 /dev/null /var/swap-accounting
fallocate -l 2G /var/swap-accounting
chmod 0600 /var/swap-accounting
mkswap /var/swap-accounting
swapon /var/swap-accounting
swapon --show
```

Der restriktive Modus verhindert, dass gewöhnliche Benutzer die zugrunde liegende Datei lesen oder ändern können. Die Ausgabe sollte den vorgesehenen Pfad und einen Swap-Typ erkennen lassen. Prüfen Sie `free -h` oder als zweite betriebliche Ansicht den Überwachungsagenten des Systems. Falls die Datei bereits aktiv war oder die Initialisierung fehlschlägt, halten Sie an und untersuchen Sie die Ursache, statt Befehle auf einem unsicheren Ziel zu wiederholen.

Um die Konfiguration dauerhaft zu machen, fügen Sie nach der Prüfung auf einen bereits vorhandenen Eintrag einen Datensatz zu `/etc/fstab` hinzu:

```fstab
/var/swap-accounting none swap defaults 0 0
```

Laden Sie auf systemd-Systemen die generierte Konfiguration neu und testen Sie den Eintrag:

```sh
systemctl daemon-reload
swapon -a
swapon --show
```

Falls die Aktivierung einen Fehler meldet, prüfen Sie den genauen Pfad und die fstab-Felder und sehen Sie anschließend im Systemjournal nach. Starten Sie das System nicht neu, nur um einen ungeprüften Eintrag zu testen. Ein kontrolliertes Wartungsfenster kann das Verhalten beim Systemstart überprüfen, nachdem der Eintrag zur Laufzeit funktioniert.

Um die temporäre Kapazität später zu entfernen, ermitteln Sie zuerst, ob der Swap-Bereich verwendet wird. Deaktivieren Sie ihn, entfernen Sie den fstab-Eintrag, laden Sie die systemd-Konfiguration neu und löschen Sie die zugrunde liegende Datei erst, nachdem Sie bestätigt haben, dass der Eintrag entfernt wurde. Diese Reihenfolge verhindert einen späteren Systemstartfehler durch einen veralteten Verweis.

Laut util-linux-Handbuch zu `swapon` werden Swap-Dateien mit Löchern zurückgewiesen. Einige Dateisysteme behandeln vorab zugewiesene Bereiche als Löcher. Verwende auf Copy-on-Write-Speicher das dateisystemspezifische Swapfile-Verfahren oder ein freigegebenes Swap-Gerät. Bestimme vor der Wahl der Methode den Dateisystemtyp. Restriktive Dateirechte behandeln einen separaten Schutzaspekt. Gib bei der Änderungsdokumentation die Berichtsspalten ausdrücklich an.

```console
$ swapon --show=NAME,TYPE,SIZE,USED,PRIO
```

## Dateilayout und Speicherdruck

- **`mkswap` mit der Aktivierung gleichsetzen.** Der Befehl bereitet nur die Metadaten vor. Führen Sie `swapon` aus und überprüfen Sie den aktiven Zustand.
- **Auf das falsche Ziel schreiben.** Prüfen Sie vor der Initialisierung die genaue Datei oder das genaue Blockgerät.
- **Zu großzügige Dateizugriffsrechte verwenden.** Legen Sie vor der Aktivierung Root als Eigentümer und restriktive Berechtigungen fest.
- **Sich nur auf die Laufzeitaktivierung verlassen.** Fügen Sie den dauerhaften fstab-Eintrag hinzu und testen Sie ihn, wenn die Aktivierung Neustarts überstehen muss.
- **Annehmen, dass mehr Swap anhaltenden Speicherdruck behebt.** Prüfen Sie auch den Speicherverbrauch der Arbeitslast und die Speicherlatenz.
- **Aktiven Swap unbedacht entfernen.** Prüfen Sie die aktuelle Nutzung und den verfügbaren RAM, bevor Sie `swapoff` ausführen.

:::exam-lens Swap initialisieren, aktivieren und dauerhaft einrichten
- Unterscheiden Sie die Initialisierung eines Swap-Bereichs von seiner Laufzeitaktivierung.
- Konfigurieren Sie einen dauerhaften Swap-Eintrag mit den richtigen fstab-Feldern.
- Überprüfen Sie nach einer Konfigurationsänderung den aktiven Swap mit Systemwerkzeugen.
- Bewerten Sie das Risiko, bevor Sie einen Bereich deaktivieren, der aktive Seiten enthalten könnte.
:::

## Aktiven Swap-Eintrag überprüfen

- Swap kann über eine Datei oder ein Blockgerät bereitgestellt werden.
- `mkswap` bereitet einen Bereich vor, `swapon` aktiviert ihn.
- `/etc/fstab` kann Swap beim Systemstart verfügbar machen.
- Stabile Pfade, Berechtigungen und Überprüfungen verringern betriebliche Fehler.
- Anhaltende Swap-Nutzung erfordert eine Diagnose der Arbeitslast und nicht nur zusätzliche Kapazität.
