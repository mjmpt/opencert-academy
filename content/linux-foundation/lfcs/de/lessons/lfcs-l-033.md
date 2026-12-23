---
exam: lfcs
lang: de
id: lfcs-l-033
title: Präzisen Dateizugriff mit POSIX-ACLs gewähren
summary: Mit Zugriffs- und Standard-ACLs bestimmten Benutzern und Gruppen gezielten Dateizugriff gewähren und anschließend
  die wirksamen Berechtigungen und die Vererbung überprüfen.
---

:::brief Lesezugriff auf ein Eingangsverzeichnis
Ein kleiner Anbieter medizinischer Dokumentation speichert gescannte Aufnahmeformulare in `/srv/intake`. Eigentümer des Verzeichnisses ist das Dienstkonto. Zwei wechselnde Auditoren benötigen Lesezugriff, und das Aufnahmeteam muss weiterhin Dateien erstellen können. Bei der Prüfung wurde festgestellt, dass Administratoren die Gruppenmodusbits geändert hatten, um einer Person Zugriff zu gewähren. Dadurch erhielten versehentlich alle Mitglieder einer weit gefassten Gruppe Zugriff. Der Änderungsauftrag verlangt individuellen Zugriff für Benutzer und Gruppen, ohne den Eigentümer zu ändern oder den Zugriff für andere Benutzer auszuweiten.
:::

## Access-ACL, Default-ACL und effektive Maske

### Zugriffs-ACLs ergänzen benannte Zugriffsberechtigte

Herkömmliche Unix-Modusbits beschreiben die Berechtigungen für den Eigentümer, die Eigentümergruppe und alle anderen. Eine POSIX-Zugriffskontrollliste kann Einträge für benannte Benutzer und Gruppen ergänzen. Jeder Eintrag gewährt Lese-, Schreib- und Ausführungsberechtigungen für eine Datei oder ein Verzeichnis. Sie ersetzt das gewöhnliche Eigentümermodell nicht, sondern ergänzt es um präzisere Entscheidungen.

Eine ACL wird anhand der Prozessberechtigungsnachweise geprüft, einschließlich der effektiven Benutzer-ID, der effektiven Gruppen-ID und der zusätzlichen Gruppen. Ein Eintrag für einen benannten Benutzer kann auf den effektiven Benutzer zutreffen. Ein Gruppeneintrag kann auf jede zutreffende Gruppe passen. Wenn kein bestimmter Eintrag Zugriff gewährt, kann der Eintrag für die Eigentümergruppe oder für andere gelten. Ein passender Eintrag, dem eine angeforderte Berechtigung fehlt, bedeutet nicht, dass der Kernel zu einem allgemeineren Eintrag übergeht und den Zugriff gewährt. Administratoren sollten den zutreffenden Eintrag und dessen wirksame Berechtigungen prüfen und anschließend mit dem vorgesehenen Konto testen.

Die ACL-Maske lässt sich leicht falsch verstehen. Sie begrenzt die wirksamen Berechtigungen benannter Benutzer, benannter Gruppen und des Eintrags für die Eigentümergruppe. Sie begrenzt weder den Eintrag für den Dateieigentümer noch den Eintrag für andere. Beispielsweise gewährt `user:auditor:rwx` in Verbindung mit `mask::r--` dem Auditor wirksamen Lesezugriff, aber keinen Schreib- oder Ausführungszugriff. `getfacl` zeigt einen Kommentar zu `effective:` an, wenn die gespeicherten Berechtigungen des Eintrags durch die Maske eingeschränkt werden. Der Eintrag kann großzügig wirken, obwohl die tatsächlichen Rechte enger gefasst sind.

### Zugriff und Standard sind unterschiedlich

Eine Zugriffs-ACL gilt für das aktuelle Objekt. Ein Verzeichnis kann außerdem eine Standard-ACL haben. Diese Standard-ACL ist eine Vorlage, die beim Erstellen von Objekten unterhalb des Verzeichnisses verwendet wird. Sie ändert bestehende Dateien nicht rückwirkend. Beim Erstellen eines untergeordneten Objekts wird die vererbte ACL durch den vom erstellenden Programm angeforderten Modus eingeschränkt. Eine Standard-ACL garantiert daher nicht, dass jede zukünftige Datei ausführbar oder beschreibbar ist, wenn das erstellende Programm restriktivere Modusbits anfordert.

Eine Datei kann nur eine Zugriffs-ACL haben. Ein Verzeichnis kann beide ACL-Arten haben. Die Ausgabe von `getfacl` kennzeichnet Standardeinträge mit `default:`. Verwenden Sie `setfacl -d`, um nur die Vererbungsrichtlinie für zukünftige Objekte zu ändern. Um aktuelle Objekte rekursiv zu aktualisieren, verwenden Sie nach Prüfung des Verzeichnisbaums einen gezielten rekursiven Befehl. Verwechseln Sie diese Vorgänge nicht: Eine Standardregel für morgen behebt kein Berechtigungsproblem bei den Dateien von gestern.

### Maske und Modusanzeige

Wenn eine ACL Einträge für benannte Benutzer oder Gruppen enthält, ist eine Maske erforderlich. `setfacl` berechnet sie normalerweise als Vereinigungsmenge der Berechtigungen in den betroffenen Einträgen neu. Dadurch können Berechtigungen wiederhergestellt werden, die ein Administrator bewusst eingeschränkt hatte. Prüfen Sie deshalb das Ergebnis nach der Bearbeitung. Die bei einer einfachen `ls -l`-Auflistung angezeigte Gruppenberechtigung entspricht der ACL-Maske, wenn eine erweiterte ACL vorhanden ist. Sie muss nicht mit der wirksamen Berechtigung der Eigentümergruppe übereinstimmen. Das `+` hinter dem Modus zeigt an, dass eine erweiterte ACL vorhanden ist. Es beweist nicht, dass ein bestimmter Benutzer auf die Datei zugreifen kann.

| Anforderung | ACL-Vorgang | Was geändert wird |
|---|---|---|
| Einem vorhandenen Benutzer Lesezugriff auf eine Datei gewähren | Zugriffs-ACL-Eintrag, etwa `u:auditor:r` | Die Zugriffs-ACL der aktuellen Datei |
| Einem Team Lese- und Ausführungszugriff auf ein Verzeichnis gewähren | Zugriffs-ACL-Eintrag für eine benannte Gruppe | Die ACL des aktuellen Verzeichnisses |
| Richtlinie für neu erstellte untergeordnete Objekte festlegen | Standardeintrag, etwa `d:g:reviewers:rx` | Die Vererbungsvorlage des Verzeichnisses |
| Einen Eintrag für einen benannten Benutzer entfernen | `setfacl -x u:auditor` | Nur diesen Eintrag für das ausgewählte Objekt |
| Erweiterte Einträge entfernen | `setfacl -b` | Alle erweiterten Zugriffseinträge; Basiseinträge bleiben erhalten |

### Verzeichnispfad durchlaufen können

Die Leseberechtigung für ein Verzeichnis ermöglicht das Auflisten seiner Namen. Die Ausführungsberechtigung ermöglicht das Suchen oder Durchlaufen des Verzeichnisses, wenn der Aufrufer einen Namen kennt. Ein Benutzer, der eine Datei lesen kann, aber eines ihrer übergeordneten Verzeichnisse nicht durchlaufen darf, kann über den Pfad trotzdem nicht auf die Datei zugreifen. Umgekehrt bedeutet Ausführungszugriff auf ein Verzeichnis nicht, dass dessen Inhalte gelesen werden dürfen. Prüfen Sie bei einem gemeinsam genutzten Verzeichnisbaum jedes übergeordnete Verzeichnis und die Zielobjekte. ACLs umgehen weder Einhängeoptionen noch obligatorische Zugriffskontrollen oder Prüfungen auf Anwendungsebene.

## Erteilte Rechte einer einzelnen Datei prüfen

Der Anbieter hat eine eigene Gruppe `intake-reviewers`. Auditoren müssen vorhandene Aufnahmedokumente prüfen können, und neue Dokumente in diesem Verzeichnis sollen Lesezugriff für die Gruppe erben. Das Dienstkonto bleibt Eigentümer. Prüfen Sie zunächst die aktuelle Richtlinie und stellen Sie sicher, dass die Gruppe vorhanden ist:

```sh
getent group intake-reviewers
namei -l /srv/intake
getfacl -p /srv/intake
```

Falls die Gruppe fehlt, halten Sie an und klären Sie die Verzeichnisgruppenmitgliedschaft mit der zuständigen Stelle für Identitäten. Erstellen Sie keine lokale Gruppe mit derselben Schreibweise wie eine Verzeichnisgruppe, ohne die Namensdienstauflösung zu prüfen. Fügen Sie dann dem aktuellen Verzeichnis Lese- und Suchberechtigungen für die Gruppe hinzu und legen Sie den Standardgruppeneintrag für zukünftige untergeordnete Objekte fest:

```sh
setfacl -m g:intake-reviewers:rx /srv/intake
setfacl -m d:g:intake-reviewers:rx /srv/intake
getfacl -p /srv/intake
```

Der erste Befehl ermöglicht Gruppenmitgliedern, das Verzeichnis aufzulisten und zu durchlaufen. Er gewährt keinen Zugriff auf bestehende Dateien darin. Der zweite Befehl legt die Standard-ACL-Vorlage fest. Die vererbten Dateiberechtigungen bleiben durch den vom Ersteller der jeweiligen Datei angeforderten Modus eingeschränkt. Falls bestehende Dokumente Zugriff benötigen, erfassen Sie den tatsächlichen Verzeichnisbaum, prüfen Sie symbolische Links und Einhängegrenzen und wenden Sie eine gezielte rekursive ACL auf die vorgesehenen Dateien und Verzeichnisse an. Eine pauschale rekursive Schreibberechtigung würde über den Auftrag hinausgehen.

Für einen einzelnen benannten Auditor, der Lesezugriff auf eine einzelne Datei benötigt, fügen Sie einen separaten Benutzereintrag hinzu und überprüfen Sie die wirksamen Berechtigungen:

```sh
setfacl -m u:lee:r-- /srv/intake/2026-12-13/form-0042.pdf
getfacl -p /srv/intake/2026-12-13/form-0042.pdf
sudo -u lee test -r /srv/intake/2026-12-13/form-0042.pdf
```

Der Befehl `test` prüft für den Zielbenutzer die Zugriffsentscheidung des Kernels auf diesen Pfad. Er ersetzt keinen Anwendungstest, erkennt aber häufige Fehler bei übergeordneten Verzeichnissen und ACLs. Halten Sie den genauen Pfad und das getestete Konto im Änderungsprotokoll fest. Wenn die ACL-Ausgabe `user:lee:r--` anzeigt, der Kommentar zu den wirksamen Berechtigungen aber keinen Lesezugriff ausweist, prüfen Sie die Maske. Aktualisieren Sie sie erst, nachdem Sie bestätigt haben, dass die anderen benannten Einträge die daraus entstehenden Berechtigungen erhalten sollen.

Um Lees Berechtigung später zu entfernen, löschen Sie nur diesen Eintrag. Vermeiden Sie `-b`, wenn das Verzeichnis andere beabsichtigte benannte Einträge enthält:

```sh
setfacl -x u:lee /srv/intake/2026-12-13/form-0042.pdf
getfacl -p /srv/intake/2026-12-13/form-0042.pdf
```

Um eine Standardrichtlinie zu ändern, entfernen Sie den einzelnen Standardgruppeneintrag mit `setfacl -x d:g:intake-reviewers /srv/intake`. Verwenden Sie `setfacl -k` nur, wenn die gesamte Standard-ACL des Verzeichnisses entfernt werden soll. Nehmen Sie die kleinste Änderung vor, die dem genehmigten Auftrag entspricht.

Das Handbuch der ACL-Werkzeuge dokumentiert `getfacl -e`. Es zeigt einen Kommentar zu effektiven Rechten auch bei Übereinstimmung mit dem ACL-Eintrag an. In der simulierten Audit-Ausgabe lauten der benannte Benutzereintrag für Lee und seine effektiven Rechte jeweils `r--`. Die restriktive Maske begrenzt auch den Eintrag für die besitzende Gruppe. Beim eigentlichen Zugriffstest muss Lee die übergeordneten Verzeichnisse durchlaufen können.

```oca-lab
{
  "id": "lfcs-033-intake",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Effektive Rechte des Eingangsformulars lesen",
  "prompt": "Schreibgeschützte Terminalsimulation einer Datei-ACL.",
  "promptText": "[learner@intake ~]$",
  "hostTitle": "learner@intake:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation einer Datei-ACL.",
  "tasks": [
    {
      "id": "effective-rights",
      "prompt": "Alle effektiven ACL-Rechte mit absolutem Pfad anzeigen.",
      "hint": "getfacl mit -p und -e in dieser Reihenfolge verwenden.",
      "accept": [
        "^getfacl\\s+\\-p\\s+\\-e\\s+/srv/intake/2026\\-12\\-13/form\\-0042\\.pdf$"
      ]
    }
  ],
  "commands": {
    "getfacl -p -e /srv/intake/2026-12-13/form-0042.pdf": "# file: /srv/intake/2026-12-13/form-0042.pdf\n# owner: root\n# group: records\nuser::rw-\nuser:lee:r--\t#effective:r--\ngroup::rw-\t#effective:r--\nmask::r--\nother::---"
  }
}
```

## Masken, Verzeichnisdurchlauf und Vererbung

- **`ls -l` als vollständige Richtlinie betrachten.** Verwenden Sie `getfacl`, um benannte Einträge, Masken und Standardeinträge anzuzeigen.
- **Annehmen, dass die Maske nur beschreibenden Charakter hat.** Prüfen Sie die Berechtigungen von `effective:`, da die Maske mehrere ACL-Eintragstypen begrenzt.
- **Nur eine Standard-ACL festlegen.** Bestehende Dateien behalten ihre aktuellen ACLs. Behandeln Sie aktuelle Objekte separat.
- **Lesezugriff gewähren, ohne die Verzeichnissuche zu erlauben.** Prüfen Sie die Ausführungsberechtigung für jede Komponente des übergeordneten Pfads.
- **`setfacl -b` für einen einzelnen ausscheidenden Benutzer verwenden.** Entfernen Sie nur den benannten Eintrag, damit unabhängige Berechtigungen erhalten bleiben.
- **Annehmen, dass die Vererbung die Erstellermodi ignoriert.** Prüfen Sie die resultierende ACL für Dateien, die vom tatsächlichen Dienstprozess erstellt wurden.

:::exam-lens Effektive Rechte lesen
- Eine Zugriffs-ACL von einer Standard-ACL eines Verzeichnisses unterscheiden.
- Erklären, wie die ACL-Maske die wirksamen Berechtigungen benannter Benutzer und Gruppen verändert.
- Für eine gezielte Änderung `getfacl`, `setfacl -m`, `setfacl -x` und Vorgänge für Standard-ACLs auswählen.
- Diagnostizieren, warum ein Benutzer einen ACL-Eintrag für eine Datei lesen kann, die Datei aber über ihre übergeordneten Verzeichnisse nicht erreichen kann.
:::

## Erlaubten Zugriff als Zielbenutzer prüfen

- Zugriffs-ACLs ergänzen das Modell aus Eigentümer, Gruppe und anderen um Berechtigungen für benannte Benutzer und Gruppen.
- Die ACL-Maske kann die wirksamen Rechte reduzieren, selbst wenn ein Eintrag weitergehende Berechtigungen speichert.
- Standard-ACLs gelten für neu erstellte untergeordnete Objekte. Für bestehende Objekte müssen deren Zugriffs-ACLs separat geändert werden.
- Verzeichnissuche, Identitätsauflösung und andere Zugriffskontrollen beeinflussen weiterhin das endgültige Ergebnis.
- Prüfen Sie jede ACL vor und nach einer Änderung und testen Sie anschließend mit dem vorgesehenen Konto.
