---
exam: lfcs
lang: de
id: lfcs-l-003
title: Pakete und Repositories durch kontrollierte Änderungen verwalten
summary: Paketmetadaten aktualisieren, verfügbare Kandidaten prüfen und geprüfte Paketänderungen anwenden, ohne Abhängigkeits-
  oder Repository-Kontrollen zu umgehen.
---

:::brief Pakete in zwei Distributionsfamilien aktualisieren
Ein regionales Logistikunternehmen betreibt Ubuntu-Webknoten und Fedora-Buildserver. Ein Sicherheitsticket fordert eine gepatchte Bibliothek, während ein Anwendungsverantwortlicher darum bittet, einen Datenbankclient bis zu einem Wartungsfenster am Wochenende auf der getesteten Version zu belassen. Der Administrator muss die richtige Paketquelle ermitteln, die vorgeschlagene Transaktion prüfen und nachvollziehbar festhalten, was geändert wurde.
:::

## Paketauswahl, Repositories und Holds

### Paketdatenbank, Indizes und Repositories

Ein Paketmanager ist die Schnittstelle, über die Pakete aus konfigurierten Softwarequellen ausgewählt und installiert werden. Ein Repository stellt Paketmetadaten und Paketdateien bereit. Die lokale Paketdatenbank erfasst den Status installierter Pakete. Auf Debian- und Ubuntu-Systemen verwendet APT Repository-Metadaten, um verfügbare Kandidaten und Abhängigkeiten zu ermitteln, während `dpkg` mit Debian-Paketarchiven und der installierten Paketdatenbank arbeitet. Auf Fedora und anderen RPM-Distributionen löst DNF Pakete und Abhängigkeiten mithilfe aktivierter Repositories auf. Paketformate und Befehlsnamen unterscheiden sich, aber die betrieblichen Fragen sind dieselben: Was ist installiert, welcher Kandidat ist verfügbar, aus welcher Quelle stammt er und was ändert die Transaktion außerdem?

`apt update` lädt Repository-Indexinformationen herunter. Es installiert keine verfügbaren Aktualisierungen. `apt upgrade` verwendet den aktualisierten Index und aktualisiert installierte Pakete, sofern die Transaktion ohne das Entfernen von Paketen durchgeführt werden kann. `apt full-upgrade` kann umfassendere Abhängigkeitsänderungen vornehmen, einschließlich erforderlicher Entfernungen. DNF aktualisiert Metadaten bei Bedarf häufig im Rahmen seiner Operation, und `dnf upgrade` berechnet Paketaktualisierungen und wendet sie an. Lesen Sie vor dem Bestätigen eines interaktiven Vorgangs immer die Transaktionsübersicht. Dass ein Befehl eine Kandidatenversion ausgibt, beweist nicht, dass das Paket für die Rolle des Hosts freigegeben ist.

### Paketwerkzeuge auswählen

Verwenden Sie für gewöhnliche Installationen und Aktualisierungen das Repository-fähige Werkzeug der Distribution. APT und DNF beziehen Pakete aus Repositories und lösen Abhängigkeiten auf. `dpkg -i file.deb` ist hilfreich, wenn ein bereitgestelltes lokales Archiv installiert werden soll, lädt jedoch keine fehlenden Abhängigkeiten herunter. Wenn dadurch Pakete unkonfiguriert bleiben, verwenden Sie APT, um den Paketstatus aufzulösen, nachdem Sie die Herkunft des Archivs bestätigt haben. Entfernen oder ersetzen Sie Pakete nicht von Hand, um einen Abhängigkeitsfehler zu umgehen. Die Transaktionsansicht des Paketmanagers ist Teil der Sicherheitsprüfung und kein Hindernis, das umgangen werden sollte.

Paketnamen und Versionen sind distributionsspezifisch. Ein Paket, das in einer Version verfügbar ist, kann in einer anderen fehlen, umbenannt worden sein oder mit anderen Abhängigkeiten erstellt worden sein. Prüfen Sie Betriebssystemversion und Architektur, bevor Sie Befehle zwischen Hosts übernehmen. `apt-cache policy package` oder `apt show package` können dabei helfen, verfügbare Kandidaten und Metadaten von Debian-basierten Systemen zu prüfen. DNF kann mit `repoquery` verfügbare Paketinformationen anzeigen. Die installierte Version kann sich außerdem vom neuesten Kandidaten unterscheiden, etwa aufgrund von Repository-Prioritäten, Versionssperren, Holds oder Versionsrichtlinien.

### Repository-Vertrauen und Konfiguration

Die Repository-Konfiguration legt fest, woher Software und Metadaten stammen. Ubuntu speichert Repository-Definitionen unter `/etc/apt/sources.list.d`; neuere Versionen verwenden deb822-Dateien wie `ubuntu.sources`, während ältere Versionen möglicherweise `/etc/apt/sources.list` verwenden. RPM-Repositories werden über Repository-Konfigurationsdateien und aktivierte Repository-Kennungen beschrieben. Die genauen Speicherorte und Hilfsbefehle unterscheiden sich je nach Distribution und DNF-Generation. Verwenden Sie deshalb die Dokumentation der installierten Version.

Ein Repository bildet eine Grenze in der Softwarelieferkette. Prüfen Sie vor der Aktivierung einer Hersteller- oder Community-Quelle deren Betreiber, unterstützte Distributionsversion, Signaturkonfiguration und Aktualisierungsprozess. Durch das Hinzufügen einer Quelle kann sich ändern, welche Paketversion ausgewählt wird; außerdem können Pakete eingeführt werden, die Distributionspakete ersetzen. Dokumentieren Sie Repository-ID oder URI, Schlüssel- oder Signatur-Vertrauenseinstellungen, Betreiber, Zweck und geplanten Entfernungsweg. Laden Sie keinen beliebigen Signaturschlüssel herunter und stufen Sie ihn nicht allein deshalb als vertrauenswürdig ein, weil ein Einrichtungsskript Erfolg meldet. Deaktivieren Sie die Signaturprüfung nicht, um einen Repository-Fehler zu umgehen.

### Holds, Ausschlüsse und Lebenszyklus

Ein Paket-Hold ist eine bewusste Ausnahme von der normalen Auswahl bei Aktualisierungen. Auf Debian- und Ubuntu-Systemen verhindert `apt-mark hold name`, dass das betreffende Paket über APT automatisch installiert, aktualisiert oder entfernt wird, bis der Hold aufgehoben wird. Dokumentieren Sie Grund, Verantwortlichen und Prüftermin, da ein Hold Sicherheitskorrekturen blockieren kann. Eine alte Version wird dadurch nicht sicher. Heben Sie den Hold auf, sobald der Anwendungstest oder das Kompatibilitätsproblem gelöst ist.

Auf RPM-Systemen können Administratoren je nach Distribution und installierten Plugins Versionssperren oder Repository-Richtlinien verwenden. Gehen Sie nicht davon aus, dass `apt-mark` dort verfügbar ist. Wenn ein Paket auf einer bestimmten Version bleiben muss, ermitteln Sie den für dieses System unterstützten Mechanismus, dokumentieren Sie die Ausnahme und prüfen Sie, wie sie sich auf Aktualisierungen abhängiger Pakete auswirkt. Ein weit gefasster Ausschluss kann dazu führen, dass eine ganze Gruppe zusammengehöriger Sicherheitskorrekturen nicht eingespielt wird. Beschränken Sie Ausnahmen daher auf den nötigen Umfang.

### Installieren, aktualisieren, entfernen und bereinigen

Bei einer Installation wird das ausgewählte Paket samt erforderlichen Abhängigkeiten hinzugefügt. Eine Aktualisierung ersetzt installierte Paketversionen durch zulässige Kandidaten. Beim Entfernen werden üblicherweise paketverwaltete Programmdateien gelöscht, während Konfigurationsdateien erhalten bleiben können. Die Bereinigung auf Debian-basierten Systemen fordert zusätzlich das Entfernen der Paketkonfigurationsdateien an. Diese Vorgänge können Dienstneustarts oder Maintainer-Skripte auslösen. Prüfen Sie die vorgeschlagene Paketliste und klären Sie die Auswirkungen auf Dienste, bevor Sie Änderungen auf einem Produktionshost bestätigen.

Ein Wartungsfenster für Patches sollte einen Wiederherstellungsweg vorsehen. Bestätigen Sie gegebenenfalls Sicherungen oder Snapshots, Konsolenzugriff, Anwendungsgesundheitsprüfungen und einen eventuell erforderlichen Neustart. Bewahren Sie Paketprotokolle und den Verweis auf das Ticket auf. Eine erfolgreiche Pakettransaktion bestätigt nur, dass die Arbeit des Paketmanagers abgeschlossen wurde. Sie beweist weder, dass die Anwendung fehlerfrei läuft, noch, dass ein Neustart unnötig ist.

| Bedarf | Vorgehen unter Debian oder Ubuntu | Vorgehen unter Fedora oder RPM | Vor dem Handeln prüfen |
|---|---|---|---|
| Repository-Informationen aktualisieren | `apt update` | DNF aktualisiert Metadaten nach Bedarf; konfigurierte Repositories prüfen | Repository-Fehler und passende Version |
| Ein Paket aus einem Repository installieren | `apt install name` | `dnf install name` | Herkunft des Kandidaten und Abhängigkeiten |
| Ein lokales Archiv installieren | Für Abhängigkeiten APT bevorzugen; `dpkg -i` löst sie allein nicht auf | Den lokalen RPM-Workflow der Distribution mit DNF verwenden | Herkunft und Transaktion überprüfen |
| Ein Paket vorübergehend zurückhalten | `apt-mark hold name` | Die von der Distribution unterstützte Versionssperre oder Richtlinie verwenden | Verantwortlicher und Prüftermin der Ausnahme |
| Software entfernen | `apt remove name` oder `apt purge name` | `dnf remove name` | Abhängige Pakete, Konfiguration und Auswirkungen auf Dienste |

## Transaktionen unter Ubuntu und Fedora prüfen

Für den Ubuntu-Webknoten nennt das Ticket `libssl3` als zu aktualisierendes Paket. Bestätigen Sie zuerst die Version des Hosts und den Paketstatus, aktualisieren Sie dann die Metadaten und prüfen Sie verfügbare Aktualisierungen. Eine schreibgeschützte Abfrage hilft, die ausgewählte Version vor der Änderung nachzuvollziehen:

```console
$ . /etc/os-release
$ printf '%s %s\n' "$ID" "$VERSION_ID"
$ dpkg-query -W -f='${Package} ${Version}\n' libssl3
$ sudo apt update
$ apt-cache policy libssl3
$ apt list --upgradable
```

Wenn der Kandidat aus einem erwarteten Ubuntu-Archiv stammt und das Wartungsfenster die Transaktion freigibt, simulieren oder prüfen Sie den Paketvorgang, bevor Sie ihn bestätigen. `apt` zeigt eine Übersicht der zu installierenden, zu aktualisierenden und zu entfernenden Pakete. Halten Sie an, wenn unerwartete Entfernungen angezeigt werden oder die Repository-Aktualisierung Signatur- oder Versionsfehler meldet. Reagieren Sie darauf nicht, indem Sie einen ungeprüften Spiegelserver hinzufügen. Installieren Sie nach der Freigabe das Paket oder wenden Sie die geplanten Aktualisierungen an. Prüfen Sie anschließend den Zustand des Dienstes und die Paketprotokolle.

Die Ausnahme für den Datenbankclient ist ein separater Vorgang. Wenn das Team bestätigt hat, dass sich ein bestimmtes Paket vor dem Test nicht ändern darf, richten Sie einen gezielten Hold ein und dokumentieren Sie ihn:

```console
$ sudo apt-mark hold postgresql-client
$ apt-mark showhold
$ sudo apt-mark unhold postgresql-client
```

Der letzte Befehl gehört nach den Kompatibilitätstest und die Freigabe der Änderung, nicht in denselben ersten Patch-Schritt. Prüfen Sie Holds bei der regelmäßigen Patch-Berichterstattung. Der Hold sollte nicht unbemerkt dauerhaft bestehen bleiben. Ist das Paket zurückgehalten, sollte der Patch-Bericht es von Paketen unterscheiden, für die keine Aktualisierung verfügbar ist.

Prüfen Sie auf einem Fedora-Buildserver aktivierte Repositories und Paketkandidaten mit DNF statt mit APT-Befehlen:

```console
$ cat /etc/fedora-release
$ sudo dnf repolist
$ dnf repoquery --available --info openssl
$ sudo dnf upgrade --refresh openssl
```

Prüfen Sie die vorgeschlagene Transaktion, insbesondere Paketersetzungen, Entfernungen und Repository-Herkunft. Wenn die DNF-Generation des Hosts eine bestimmte Option nicht unterstützt, konsultieren Sie das installierte Handbuch, statt eine Syntax aus einer anderen Version vorauszusetzen. Prüfen Sie nach der Transaktion die Paketversion und führen Sie den Build- oder Diensttest aus, der den Patch erforderlich gemacht hat. Dokumentieren Sie im Änderungsticket den Befehl, die Repositories, das Transaktionsergebnis sowie alle Anforderungen an Neustarts von Diensten oder des Hosts.

Bei einem vom Hersteller bereitgestellten `.deb` dürfen Sie `dpkg -i` nicht mit `apt install` gleichsetzen. Bestätigen Sie die Herstellersignatur oder Prüfsumme über den offiziellen Vertriebskanal des Herstellers. Installieren Sie das Paket nur, wenn es für die Betriebssystemversion freigegeben ist, und verwenden Sie anschließend APT, um den Abhängigkeitsstatus aufzulösen. Wenn sich Abhängigkeiten nicht über vertrauenswürdige Repositories erfüllen lassen, halten Sie an und klären Sie die Repository-Kompatibilität, statt beliebige Versionen zu mischen.

Das Ubuntu-Beispiel gilt für Ubuntu 22.04 LTS (Jammy). Das Ubuntu-Archiv führt dort `libssl3`. Ermittle bei einem anderen Binärpaketnamen zuerst den installierten Namen und den Kandidaten der betreffenden Version. Laut APT-Handbuch begrenzt `--only-upgrade` bei `install` den Auftrag auf Aktualisierungen installierter Pakete. Führe vor der eigentlichen Transaktion einen Test mit `--simulate` durch. Prüfe den Paketplan mit derselben Konfiguration und denselben Rechten wie beim geplanten Eingriff. Die Simulation deaktiviert die Sperre. Der Systemzustand kann sich daher bis zur späteren Ausführung ändern.

```console
$ sudo apt-get --simulate install --only-upgrade libssl3
```

## Risiken bei Paketänderungen

- **Indexaktualisierung mit Upgrade verwechseln.** `apt update` aktualisiert Metadaten. Die verfügbaren Versionen werden dadurch nicht installiert. Führen Sie anschließend den geprüften Aktualisierungsvorgang aus.
- **`dpkg` als vollständigen Abhängigkeitsauflöser verwenden.** Es verarbeitet Paketarchive, lädt fehlende Abhängigkeiten jedoch nicht herunter und installiert sie auch nicht. Verwenden Sie APT für die Auflösung über Repositories.
- **Ein Repository aktivieren, nur weil ein Paket fehlt.** Prüfen Sie Betreiber, Versionskompatibilität und Signaturkonfiguration der Quelle, bevor Sie sie aktivieren.
- **Holds ohne Überprüfung bestehen lassen.** Ein Hold kann Sicherheitskorrekturen verzögern. Dokumentieren Sie einen Verantwortlichen und einen Prüftermin und heben Sie den Hold auf, wenn sein Grund entfällt.
- **Während eines eng begrenzten Patch-Fensters umfassende Aktualisierungen ausführen.** Prüfen Sie den vorgeschlagenen Paketsatz und die Entfernungen. Beschränken Sie die Transaktion nach Möglichkeit auf den freigegebenen Umfang.
- **Eine erfolgreiche Installation als Dienstvalidierung behandeln.** Prüfen Sie nach Paketänderungen den Zustand der Anwendung, Dienstneustarts, Protokolle und erforderliche Neustarts des Hosts.

:::exam-lens Verhalten der Paketmanager
- Unterscheiden Sie die Aktualisierung des Paketindex von Paketinstallation und Paketaktualisierung.
- Wählen Sie APT oder DNF passend zur Distribution und kennen Sie die begrenztere Rolle von `dpkg`.
- Prüfen Sie die Repository-Konfiguration und die Herkunft des Kandidaten, bevor Sie einer Paketquelle vertrauen.
- Erklären Sie die betriebliche Auswirkung eines Paket-Holds und warum er überprüft werden muss.
- Prüfen Sie Abhängigkeitsänderungen, Entfernungen und Auswirkungen auf Dienste, bevor Sie eine Transaktion bestätigen.
:::

## Nachweise zur Paketänderung

- Repository-Metadaten liefern Informationen zu Paketkandidaten, während installierte Paketdatenbanken den aktuellen Status erfassen.
- APT und DNF lösen Repository-Pakete und Abhängigkeiten auf; `dpkg` lädt fehlende Abhängigkeiten nicht herunter.
- Die Repository-Konfiguration ist eine Vertrauensentscheidung, die beeinflusst, welche Software ausgewählt werden kann.
- Holds sind vorübergehende Kontrollen, für die ein Verantwortlicher, ein Grund und ein Prüftermin erforderlich sind.
- Lesen Sie Transaktionsübersichten, prüfen Sie Dienste und dokumentieren Sie Ergebnisse nach Paketänderungen.
