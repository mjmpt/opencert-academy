---
exam: lfcs
lang: de
id: lfcs-l-022
title: Netzwerkdateisysteme bei Bedarf einhängen
summary: Konfigurieren Sie einen systemd-Automount-Punkt und überprüfen Sie das Verhalten des zugehörigen Mounts.
---

:::brief Bootvorgang vom Remote-Speicher entkoppeln
Ein Designstudio verwahrt archivierte Projektdateien auf einem NFS-Server, der während Wartungsarbeiten gelegentlich offline ist. Die Arbeitsstationen sollen das Archiv erst dann einhängen, wenn ein Benutzer dessen Verzeichnis öffnet, statt bei jedem Systemstart zu warten, während der Server nicht verfügbar ist. Sie konfigurieren einen systemd-Automount-Punkt und stellen sicher, dass der erste Zugriff den zugehörigen Mount auslöst.
:::

## Automount-Auslöser, eigentlicher Mount und Abhängigkeiten

### Verhalten von Automounts

Eine systemd-Automount-Unit überwacht einen Pfad und startet beim Zugriff auf diesen Pfad eine passende Mount-Unit. Automount-Punkt und Mount sind separate Units. Die Unit `.automount` wird zuerst aktiv; bei einem Zugriff auf das Verzeichnis veranlasst systemd den Start der zugehörigen Unit `.mount`. Dadurch kann der Kontakt zum Netzwerk aufgeschoben werden, bis die Daten benötigt werden, und der Systemstart ist weniger von einem optionalen Remote-Dateisystem abhängig.

Das Mount-Verzeichnis selbst muss mit passenden Berechtigungen für die Benutzer vorhanden sein, die das Archiv benötigen. Bevor das Remote-Dateisystem eingehängt ist, dient das lokale Verzeichnis nur als Platzhalter. Dateien, die bei nicht vorhandenem Remote-Mount dort geschrieben werden, können lokalen Festplattenspeicher belegen und später unter dem eingehängten Dateisystem verborgen sein. Beschränken Sie den Schreibzugriff, wenn versehentliche lokale Schreibvorgänge kostspielig wären, und nehmen Sie Prüfungen des Mount-Status in die Betriebsabläufe auf.

Der Unit-Name wird aus dem Mount-Pfad abgeleitet. Für `/srv/archive` lauten die zugehörigen Namen `srv-archive.automount` und `srv-archive.mount`. Ein Tippfehler oder ein nicht übereinstimmender Pfad verhindert die vorgesehene Zuordnung. Mount- und Automount-Units sind Units des System-Managers, die administrative Kontrolle erfordern. Sie sollten nicht verschachtelt werden, da ein innerer Automount den übergeordneten Mount aktiv halten und damit das erwartete Leerlaufverhalten verhindern kann.

### Eine Konfigurationsquelle auswählen

Für einfache Mounts ist `/etc/fstab` eine vertraute zentrale Konfigurationsdatei. systemd liest fstab-Einträge und erstellt dynamisch Mount-Units; eine `x-systemd.automount`-Option fordert das bedarfsabhängige Verhalten an. Laden Sie nach der Bearbeitung von fstab auf einem systemd-Host den Manager neu und überprüfen Sie die generierten Units. Vermeiden Sie es, denselben Pfad sowohl in fstab als auch in nativen Unit-Dateien zu definieren, sofern Ihnen die Rangfolge nicht bekannt ist. Wenn beide einen Automount-Punkt definieren, hat eine native Unit Vorrang.

Wählen Sie für jeden Mount ein einziges Konfigurationsmodell. Ist fstab die maßgebliche Konfigurationsquelle, nehmen Sie Änderungen dort vor und prüfen Sie die von systemd generierten Units, statt generierte Dateien zu bearbeiten. Generierte Units sind Laufzeitdarstellungen und keine dauerhafte Konfiguration. Legen Sie native Dateien im Systemkonfigurationsverzeichnis ab, laden Sie den Manager nach Änderungen neu und überprüfen Sie beide Units mit `systemctl cat` und `systemctl status`. So lässt sich leichter feststellen, welche Einstellung das Ziel tatsächlich steuert.

Native Unit-Dateien sind nützlich, wenn für den Mount explizite Abhängigkeiten oder Einstellungen benötigt werden, die sich in der Unit-Syntax klarer darstellen lassen. Eine Datei `.automount` benennt den von ihr gesteuerten Pfad, während eine zugehörige Datei `.mount` Quelle, Ziel und Dateisystemoptionen definiert. Der Wert `Where=` und der Unit-Dateiname müssen übereinstimmen. Bei Netzwerk-Mounts fügt systemd der Mount-Unit netzwerkbezogene Ordnungsabhängigkeiten hinzu. Vermeiden Sie es, `After=network-online.target` auf die Automount-Unit zu übertragen; laut systemd-Dokumentation kann dies einen Ordnungszyklus erzeugen.

### Fehler- und Zugriffsplanung

Ein Automount ändert den Zeitpunkt des Mount-Versuchs, nicht den Zustand des Remote-Servers. Der erste Prozess, der auf den Pfad zugreift, muss möglicherweise warten, während das Netzwerkdateisystem eingehängt wird. Anwendungen, die das Verzeichnis überprüfen, können diesen Versuch auch dann auslösen, wenn kein Benutzer es ausdrücklich öffnet. Sorgen Sie dafür, dass kritische lokale Dienste optionale Remote-Inhalte nicht als zwingend erforderlich behandeln, und dokumentieren Sie, was Benutzer sehen, wenn der Server nicht verfügbar ist.

Berücksichtigen Sie, wie Clients auf den Remote-Baum zugreifen. Eine Shell, ein Datei-Indexer, ein Backup-Agent oder eine Desktop-Vorschau kann den Pfad wiederholt aufrufen und Mount-Versuche auslösen. Wenn der Server während eines Wartungsfensters absichtlich offline ist, informieren Sie über die erwartete Verzögerung und vermeiden Sie automatisierte Aufträge, die das Archiv durchsuchen. Bei der Fehlerbehebung sollten DNS, Netzwerkerreichbarkeit, Exportberechtigungen und lokale Unit-Konfiguration getrennt betrachtet werden; Erfolg auf einer Ebene belegt keinen Erfolg auf den anderen.

Ein Leerlauf-Timeout kann systemd veranlassen, ein ungenutztes Dateisystem auszuhängen. Bei Automount-Units ist es standardmäßig deaktiviert. Legen Sie einen Timeout nur fest, wenn Arbeitslast der Anwendung und Verhalten bei geöffneten Dateien bekannt sind. Das Aushängen kann fehlschlagen, solange Dateien in Benutzung sind. Für Daten, die beim Systemstart verfügbar sein müssen, ist ein Automount kein Ersatz für eine explizite Verfügbarkeitsabhängigkeit und eine Zustandsprüfung.

| Methode | Aktivierungszeitpunkt | Geeignete Situation |
|---|---|---|
| Gewöhnlicher Mount beim Systemstart | Während der Startreihenfolge | Erforderliche lokale oder entfernte Daten |
| systemd-Automount | Beim ersten Zugriff auf den Pfad | Optionale oder selten verwendete Daten |
| Manueller Befehl `mount` | Administrator führt den Befehl aus | Kurze Diagnose oder vorübergehende Nutzung |

## Auslöser und resultierenden NFS-Mount prüfen

Bei einem einfachen NFS-Archiv kann ein fstab-Eintrag systemd anweisen, eine Automount-Unit zu erstellen. Prüfen Sie NFS-Clientwerkzeuge, Server-Export, Zugriffsrichtlinie und Netzwerkroute unabhängig voneinander. Das Beispiel verwendet eine Dokumentationsadresse und ein dediziertes Mount-Verzeichnis; ersetzen Sie diese durch für die Umgebung freigegebene Werte.

```sh
mkdir -p /srv/archive
```

Fügen Sie eine einzelne Zeile zu `/etc/fstab` hinzu:

```fstab
192.0.2.40:/exports/archive /srv/archive nfs defaults,_netdev,x-systemd.automount 0 0
```

Laden Sie den Manager neu und starten Sie die generierte Automount-Unit. Der escaped Unit-Name für `/srv/archive` lautet `srv-archive`:

```sh
systemctl daemon-reload
systemctl start srv-archive.automount
systemctl status srv-archive.automount
```

Der Automount sollte aktiv sein, bevor auf das Verzeichnis zugegriffen wird. Prüfen Sie den Status der zugehörigen Mount-Unit und lösen Sie dann durch Auflisten des Pfads einen Mount aus:

```sh
systemctl status srv-archive.mount
ls -la /srv/archive
systemctl status srv-archive.mount
findmnt /srv/archive
```

Die erste Statusprüfung kann den Mount als inaktiv anzeigen, weil noch kein Zugriff ihn ausgelöst hat. Der Vorgang `ls` greift auf den Pfad zu; der spätere Status und die Ausgabe von `findmnt` zeigen, ob der Mount erfolgreich war. Schlägt er fehl, überprüfen Sie `journalctl -u srv-archive.mount` und testen Sie Namensauflösung, Routing, Berechtigungen des Server-Exports und Clientunterstützung. Ein erreichbarer Host beweist nicht, dass der angeforderte Export verfügbar ist.

Stellen Sie bei einem Entwurf mit nativen Units sicher, dass die Dateien `.automount` und `.mount` dasselbe `Where=/srv/archive`-Ziel und dieselben escaped Namen verwenden. Aktivieren oder starten Sie die Automount-Unit und nicht die Mount-Unit, wenn eine verzögerte Aktivierung beabsichtigt ist. Prüfen Sie `systemd-escape --path --suffix=automount /srv/archive`, wenn Sie unbekannte Namen ableiten.

Das Handbuch zu systemd 257 verlangt, Mount- und Automount-Units nach ihrem Pfad zu benennen. Bestimme mit `systemd-escape --path --suffix=automount` den Namen, wenn der Pfad Zeichen enthält, deren Maskierung leicht zu übersehen ist. Für `/srv/archive` ergibt sich `srv-archive.automount`. Bestimme den Namen der zugehörigen Mount-Unit mit `--suffix=mount`. Prüfe beide Zustände vor dem Zugriff auf das Verzeichnis, weil bereits der Zugriff den NFS-Mount auslösen kann.

```console
$ systemd-escape --path --suffix=automount /srv/archive
srv-archive.automount
```

## Vorzeitiger Zugriff und Abhängigkeitsschleifen

- **Nur die Mount-Unit starten.** Dadurch wird sofort eingehängt; starten Sie für zugriffsgesteuertes Verhalten die Automount-Unit.
- **Unit-Name und Pfad stimmen nicht überein.** Leiten Sie Namen aus dem absoluten Mount-Punkt ab und bestätigen Sie `Where=`.
- **Netzwerkreihenfolge auf die Automount-Unit setzen.** Die Mount-Unit behandelt Netzwerkabhängigkeiten; eine falsch platzierte Reihenfolge kann einen Zyklus bilden.
- **Annehmen, der Pfad sei eingehängt, weil er existiert.** Ein Verzeichnis kann bereits vor dem Mounten des Remote-Dateisystems existieren; verwenden Sie `findmnt` und prüfen Sie den Unit-Status.
- **Unerwartete Mounts durch Hintergrundprüfungen zulassen.** Ermitteln Sie Dienste, die den Pfad überprüfen, und berücksichtigen Sie deren Wartezeiten.
- **Automount für zwingend erforderliche Daten beim Systemstart verwenden.** Für erforderliche Dienste sind eine explizite Behandlung der Verfügbarkeit und Zustandsprüfungen nötig.

:::exam-lens Automount vom Daten-Mount unterscheiden
- Erklären, wie eine Automount-Unit bei Zugriff ihre zugehörige Mount-Unit aktiviert.
- Einen Mount-Pfad den escaped Unit-Namen `.automount` und `.mount` zuordnen.
- Anhand der Dienstanforderungen zwischen Mount beim Systemstart und bedarfsabhängigem Mount wählen.
- Die Aktivierung anhand des Unit-Status, der Protokolle und der Werkzeuge für die Mount-Tabelle diagnostizieren.
:::

## Zustand vor und nach dem Zugriff erfassen

- systemd-Automount-Units verzögern einen Mount bis zum Zugriff auf den Pfad.
- Zu jedem Automount gehört eine passende Mount-Unit für denselben Pfad.
- fstab kann das Automount-Verhalten von systemd anfordern, während native Units eine explizite Struktur bieten.
- Beim ersten Zugriff kann es zu Wartezeiten aufgrund der Netzwerk- und Serververfügbarkeit kommen.
- Überprüfen Sie den tatsächlichen Mount-Status, statt sich auf das Vorhandensein des Verzeichnisses zu verlassen.
