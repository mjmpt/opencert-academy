---
exam: lfcs
lang: de
id: lfcs-l-030
title: Lokale Konten mit kontrolliertem Gruppenzugriff erstellen und ändern
summary: Lokale Kontoänderungen anwenden und dabei Erwartungen an primäre und ergänzende Gruppen sowie Dateieigentümerschaft
  berücksichtigen.
---

:::brief Ein Konto mit zwei freigegebenen Rollen
Ein kleines Forschungslabor nimmt eine Analystin oder einen Analysten auf, die oder der eine persönliche Anmeldung und Lesezugriff auf ein gemeinsam genutztes Geräteprotokoll benötigt. Die Person soll ein eigenes Home-Verzeichnis besitzen, die standardmäßige interaktive Shell verwenden und der vorhandenen Gruppe `lab-readers` beitreten, ohne die für das Home-Verzeichnis verwendete primäre Gruppe zu ändern. Sie erstellen das Konto, gewähren die ergänzende Gruppenmitgliedschaft und überprüfen die resultierende Identität, bevor sich die Person anmeldet.
:::

## UIDs, Primärgruppen und Zusatzgruppen

### Lokale Kontodatensätze und numerische Identität

Linux-Prozesse verwenden numerische Benutzer-IDs (UIDs) und Gruppen-IDs (GIDs) für Zugriffskontrollen. Namen machen diese Identitäten für Administratoren lesbar, doch der Kernel wertet letztlich numerische Eigentümerschaft und Gruppenmitgliedschaft aus. Die Datei `/etc/passwd` enthält für jedes lokale Konto einen Datensatz mit Feldern für Anmeldenamen, Passwortmarkierung, UID, primäre GID, Kommentar, Home-Verzeichnis und Anmelde-Shell. Auf Systemen mit Shadow-Passwörtern enthält das Passwortfeld üblicherweise `x`; Passwort-Hashes werden separat in `/etc/shadow` mit strengeren Zugriffskontrollen gespeichert.

Bearbeiten Sie diese Dateien nicht direkt für routinemäßige Verwaltungsaufgaben. Kontowerkzeuge aktualisieren zusammengehörige Datensätze und wenden Systemvorgaben an. Manuelle Änderungen können doppelte IDs, fehlerhafte Felder, inkonsistente Gruppenmitgliedschaften oder Abweichungen zwischen Passwort- und Shadow-Datensätzen verursachen. In Umgebungen mit LDAP, NIS oder einem anderen Identitätsdienst sind lokale Befehle möglicherweise nicht die maßgebliche Stelle zum Erstellen des Kontos. Prüfen Sie vor der Änderung, woher das Konto stammt.

### Primäre und ergänzende Gruppen

Jeder Prozess hat eine primäre GID und kann ergänzende Gruppen-IDs haben. Die primäre Gruppe eines Benutzers ist in der Passwd-Datenbank eingetragen. Ergänzende Mitgliedschaften sind üblicherweise in `/etc/group` aufgeführt und werden einer neuen Anmeldesitzung zugewiesen. Dateiberechtigungen können Zugriff für die primäre oder eine ergänzende Gruppe gewähren. Eine Änderung einer Gruppenzugehörigkeit kann daher den Zugriff auf gemeinsam genutzte Verzeichnisse und Dateien ändern.

Die Option `useradd -g` wählt eine vorhandene primäre Gruppe aus. Die Option `-G` gibt beim Erstellen ergänzende Gruppen an. `usermod -aG` fügt eine Gruppenmitgliedschaft hinzu. Das Append-Flag ist wichtig: `usermod -G` ersetzt ohne `-a` die aktuelle Liste ergänzender Gruppen des Benutzers durch die angegebenen Gruppen. Prüfen Sie vor der Verwendung die aktuellen Mitgliedschaften und bestätigen Sie die beabsichtigte resultierende Liste. Änderungen an Gruppenmitgliedschaften wirken sich in der Regel auf neue Anmeldesitzungen aus. Ein bereits laufender Prozess behält die Anmeldedaten, die er beim Start erhalten hat.

Für das Erstellen von Gruppen und Benutzern gelten konfigurierbare Vorgaben. Auf vielen Systemen erstellt `useradd` standardmäßig eine Benutzergruppe mit demselben Namen, doch `/etc/login.defs` und Befehlsoptionen können dieses Verhalten ändern. Wird mit `-g` eine primäre Gruppe angegeben, muss diese bereits vorhanden sein. Verlassen Sie sich nicht auf eine Distributionsvorgabe, wenn ein Ticket eine bestimmte primäre Gruppe verlangt. Geben Sie sie ausdrücklich an und überprüfen Sie das Ergebnis.

### Home-Verzeichnisse und Eigentümerschaft

Der für ein Konto gespeicherte Pfad des Home-Verzeichnisses bedeutet nicht immer, dass das Verzeichnis erstellt wurde. `useradd -m` fordert die Erstellung an und kopiert Anfangsdateien aus einem Skeleton-Verzeichnis. Die systemweite Einstellung `CREATE_HOME` kann Vorgaben beeinflussen, und für Systemkonten gelten andere Regeln zur Erstellung des Home-Verzeichnisses. Legen Sie beim Onboarding menschlicher Benutzer die gewünschte Einstellung ausdrücklich fest und prüfen Sie anschließend das Verzeichnis, den Eigentümer, die Gruppe und die Berechtigungen.

Wird die primäre Gruppe eines Benutzers später geändert, kann dies unter den dokumentierten Bedingungen die Gruppeneigentümerschaft von Dateien im Home-Verzeichnis aktualisieren. Die Gruppeneigentümerschaft von Dateien an anderen Orten wird dadurch nicht automatisch korrigiert. Ergänzende Mitgliedschaften ändern ebenfalls keine Dateieigentümerschaft. Ein Benutzer, der zu `lab-readers` hinzugefügt wurde, kann nur auf eine Datei zugreifen, wenn die Verzeichniszugriffsrechte, der Dateimodus oder die ACL sowie alle weiteren Zugriffskontrollen dies erlauben. Die Kontomitgliedschaft ist ein Teil der Zugriffskontrolle und ersetzt nicht die Prüfung der Ressourcenberechtigungen.

Numerische IDs sind bei gemeinsam genutztem Speicher und Sicherungen wichtig. Ordnen zwei Systeme dieselbe UID verschiedenen Personen zu, kann ein Netzwerkdateisystem irreführende Namen anzeigen oder den Zugriff anhand des numerischen Eigentümers gewähren. Vergeben Sie eine UID nicht von Hand, es sei denn, die Organisation verwaltet einen abgestimmten Nummernbereich. Der Standardzuweiser verwendet Systemkonfigurationen wie UID_MIN und vorhandene Konten. Das ist für gewöhnliches lokales Onboarding sicherer.

| Kontoeigenschaft | Übliche Verwaltung | Betriebliche Auswirkung |
|---|---|---|
| UID | Zugewiesen durch `useradd`, optional ausdrücklich mit `-u` | Numerischer Eigentümer, der bei Dateizugriffskontrollen verwendet wird |
| Primäre Gruppe | `-g` beim Erstellen oder später `usermod -g` | Standard-Gruppenidentität für neue Prozesse und Dateien |
| Ergänzende Gruppen | `-G` beim Erstellen, `usermod -aG` zum Hinzufügen | Zusätzlicher gruppenbasierter Zugriff in neuen Sitzungen |
| Home-Verzeichnis | `-m` erstellt es während `useradd` | Pfad, Anfangsdateien, Eigentümer und Berechtigungen müssen überprüft werden |
| Anmelde-Shell | `-s` wählt das Programm aus, das bei der interaktiven Anmeldung gestartet wird | Bestimmt die übliche Befehlsumgebung des Benutzers |

## Neues Konto anlegen und prüfen

Das Ticket bestätigt, dass `lab-readers` eine lokale Gruppe ist, und verlangt das Konto `rchen`. Prüfen Sie zuerst, ob der Anmeldename oder die Gruppe bereits vorhanden ist. `getent` fragt die konfigurierte Name-Service-Ansicht ab. Das ist nützlich, wenn lokale Dateien nicht die einzige Quelle sind. Prüfen Sie jedes vorhandene Konto, bevor Sie versuchen, es zu erstellen.

```sh
getent passwd rchen
getent group lab-readers
```

Falls die Gruppe fehlt und der Dienstverantwortliche eine lokale Gruppe genehmigt, erstellen Sie sie gemäß der üblichen GID-Zuweisungsrichtlinie des Standorts. Übernehmen Sie keine numerische GID von einem nicht zugehörigen Host, ohne den zentralen Identitätsplan zu prüfen.

```sh
sudo groupadd lab-readers
```

Erstellen Sie das Benutzerkonto mit einem Home-Verzeichnis, einer ausdrücklich festgelegten primären Gruppe, einer ausdrücklich festgelegten ergänzenden Gruppe und der interaktiven Shell des Standorts. Der folgende Befehl setzt voraus, dass `/bin/bash` die genehmigte Shell auf diesem Host ist.

```sh
sudo useradd -m -g users -G lab-readers -s /bin/bash rchen
```

Wenn über das Kontowerkzeug kein Passwort angegeben wird, wird das Standardkonto ohne verwendbares Passwort erstellt. Legen Sie die anfänglichen Zugangsdaten über das genehmigte Verfahren der Organisation fest, beispielsweise über einen sicheren interaktiven Passwortablauf oder einen Identitätsanbieter. Vermeiden Sie Klartext- oder verschlüsselte Passwortwerte in der Befehlszeile, wo sie in Prozesslisten oder im Shell-Verlauf offengelegt werden könnten.

Überprüfen Sie den Datenbankeintrag und die aufgelösten Gruppenmitgliedschaften. `id` zeigt die numerische UID, die primäre GID und die für den Benutzer bekannten ergänzenden Gruppenidentitäten an. `getent` zeigt die Name-Service-Ansicht des Systems. Prüfen Sie das Home-Verzeichnis separat, denn ein Passwd-Eintrag allein belegt weder, dass es existiert, noch dass es die passenden Eigentumsverhältnisse hat.

```sh
getent passwd rchen
id rchen
getent group lab-readers
stat -c '%U %G %a %n' /home/rchen
```

Angenommen, ein Folge-Ticket verlangt, `lab-audit` hinzuzufügen und `lab-readers` beizubehalten. Bestätigen Sie, dass beide Gruppen vorhanden sind, und verwenden Sie dann die Append-Semantik:

```sh
sudo usermod -aG lab-audit rchen
id rchen
```

Der Benutzer muss eine neue Anmeldesitzung starten, damit die aktualisierte Liste ergänzender Gruppen neuen Prozessen zugewiesen wird. Prüfen Sie diese Änderung nicht ausschließlich in einer bereits geöffneten Shell. Läuft ein Dienst unter diesem Konto, planen Sie einen kontrollierten Neustart oder verwenden Sie das unterstützte Verfahren des Dienstes zur Aktualisierung der Anmeldedaten. Prüfen Sie gemeinsam genutzte Dateien und Verzeichnisse, einschließlich der Ausführungsberechtigung auf jedem übergeordneten Verzeichnis. Eine Gruppe kann in `id` aufgeführt sein, während der Zugriff weiterhin fehlschlägt, weil dem Zielpfad die erforderlichen Gruppenberechtigungen fehlen.

Klären Sie beim Offboarding vor dem Entfernen eines Kontos, ob Dateien aufbewahrt, übertragen oder archiviert werden müssen. Durch das Löschen eines Benutzers werden nicht automatisch alle Dateien auf allen eingehängten Dateisystemen gefunden und bereinigt. Suchen und dokumentieren Sie Eigentumsverhältnisse gemäß der Aufbewahrungsrichtlinie. Erzwingen Sie die Löschung nicht allein deshalb, weil für das Konto laufende Prozesse existieren. Ermitteln Sie die Workloads und beenden Sie sie über ihre üblichen Steuerungsmechanismen.

GNU coreutils dokumentiert einen Unterschied bei `id`. Mit einem Benutzernamen fragt es das genannte Konto ab. Ohne Namen gibt es die Zugangsdaten des laufenden Prozesses aus. Prüfe nach Ergänzung der Gruppenmitgliedschaft zuerst das Konto anhand seines Namens. Führe `id` danach in einer neuen Sitzung aus, um die Prozessgruppen zu prüfen. Eine ältere Shell kann noch die früheren Zugangsdaten besitzen.

```oca-lab
{
  "id": "lfcs-030-account-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Beide Zusatzgruppen prüfen",
  "prompt": "Schreibgeschützte Terminalsimulation nach Ergänzung der zweiten Gruppe.",
  "promptText": "[learner@account-check ~]$",
  "hostTitle": "learner@account-check:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation nach Ergänzung der zweiten Gruppe.",
  "tasks": [
    {
      "id": "lookup-groups",
      "prompt": "UID, Primärgruppe und Zusatzgruppen des Kontos rchen anzeigen.",
      "hint": "id mit dem Benutzernamen ausführen.",
      "accept": [
        "^id\\s+rchen$"
      ]
    }
  ],
  "commands": {
    "id rchen": "uid=1204(rchen) gid=100(users) groups=100(users),1301(lab-readers),1302(lab-audit)"
  }
}
```

## Ersetzte Gruppen und alte Sitzungen

- **Ergänzende Gruppen versehentlich ersetzen.** `usermod -G` legt die vollständige Liste fest. Verwenden Sie `-aG`, wenn eine Gruppe hinzugefügt und die bestehende Mitgliedschaft beibehalten werden soll.
- **Annehmen, dass der Home-Pfad existiert.** Im Kontodatensatz kann ein Home-Verzeichnis eingetragen sein, das nicht erstellt wurde. Verwenden Sie `-m`, wenn die Erstellung erforderlich ist, und prüfen Sie das Verzeichnis anschließend.
- **Primäre und ergänzende Gruppen verwechseln.** Die primäre GID eines Benutzers wirkt sich auf den Kontodatensatz und die standardmäßige Prozessidentität aus. Für gemeinsamen Zugriff werden häufig ergänzende Gruppen verwendet.
- **Erwarten, dass eine laufende Shell neue Mitgliedschaften übernimmt.** Bestehende Prozesse behalten ihre aktuellen Anmeldedaten. Starten Sie eine neue Sitzung und prüfen Sie mit `id`.
- **Annehmen, dass Gruppenmitgliedschaft allein Zugriff gewährt.** Prüfen Sie den Verzeichniszugriff und die Dateimodi oder ACLs entlang des gesamten Pfads.
- **Das Konto löschen, bevor die Dateien geprüft wurden.** Dateien außerhalb des Home-Verzeichnisses können weiterhin der UID gehören. Wenden Sie zuerst die Verfahren zur Aufbewahrung und Übertragung der Eigentümerschaft an.

:::exam-lens Identitätsdatensatz und aktive Prozessrechte
- Lesen Sie die Kontofelder in Passwd und unterscheiden Sie UID, primäre GID, Home-Verzeichnis und Shell.
- Wählen Sie Optionen für die Erstellung des Home-Verzeichnisses sowie für primäre Gruppe und ergänzende Mitgliedschaften aus.
- Behalten Sie bestehende ergänzende Gruppen bei, wenn eine neue Mitgliedschaft hinzugefügt wird.
- Überprüfen Sie ein Konto über die Name-Service-Abfrage und Werkzeuge für numerische Identitäten.
- Erklären Sie, warum eine Gruppenänderung eine neue Anmeldesitzung erfordern kann und warum sie die Dateieigentümerschaft nicht ändert.
:::

## Tatsächlichen Kontozugriff überprüfen

- Linux-Zugriffskontrollen verwenden numerische UIDs und GIDs, während Kontodatenbanken diese IDs Namen zuordnen.
- Eine primäre Gruppe und ergänzende Gruppen erfüllen unterschiedliche Zwecke und werden mit unterschiedlicher Absicht geändert.
- Verwenden Sie Kontowerkzeuge statt Passwd- und Gruppendatensätze manuell zu bearbeiten.
- Überprüfen Sie nach einer Änderung Kontofelder, Mitgliedschaften, Eigentümerschaft des Home-Verzeichnisses und tatsächliche Berechtigungen des Zielobjekts.
- Prüfen Sie vor dem Entfernen eines lokalen Kontos die Aufbewahrung von Dateien und laufende Prozesse.
