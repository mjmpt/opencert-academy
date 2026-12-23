---
exam: lfcs
lang: de
id: lfcs-l-012
title: OpenSSH-Zugriff mit geprüfter Client- und Serverrichtlinie konfigurieren
summary: SSH-Client- und Daemon-Einstellungen gezielt anwenden, ihr tatsächliches Verhalten überprüfen und den Zugriff während
  einer Serveränderung schützen.
---

:::brief SSH-Richtlinienänderung mit überprüftem Rückweg
Ein Team für Gesundheitssoftware stellt den Administratorzugriff auf Konten mit benannten Benutzern und öffentlichen Schlüsseln um. Ein Änderungsantrag verlangt außerdem, dass sich ein Dienstkonto über einen Bastion-Host an einem nicht standardmäßigen Port verbindet. Der Linux-Administrator muss beide Seiten der Verbindung konfigurieren, die tatsächlich wirksamen Einstellungen überprüfen und vermeiden, dass die einzige aktive Wartungssitzung gesperrt wird.
:::

## Client- und Serverrichtlinien, Identitäten und Regelgeltung

### Client- und Serverrichtlinien sind getrennt

Das OpenSSH-Clientprogramm `ssh` liest die Clientkonfiguration. Die Clientdatei ist üblicherweise `~/.ssh/config` für einen Benutzer oder `/etc/ssh/ssh_config` für systemweite Vorgaben. Der Daemon `sshd` liest die Serverkonfiguration, üblicherweise `/etc/ssh/sshd_config`. Clientdirektiven steuern, wie eine Verbindung aufgebaut wird. Serverdirektiven steuern, welche Verbindungen und Authentifizierungsmethoden der Daemon akzeptiert.

Die Clientkonfiguration wird aus Befehlszeilenoptionen, der Datei des Benutzers und anschließend der systemweiten Datei gelesen. Bei den meisten Direktiven wird der zuerst gefundene Wert verwendet. Platzieren Sie hostspezifische Abschnitte vor allgemeinen Vorgaben, damit ein allgemeiner Wert nicht zuerst wirksam wird. Das Muster `Host` wählt Ziele anhand des Namens aus, der an `ssh` übergeben wird; es ändert weder DNS noch die Serveridentität. Ein eigener Alias hilft dabei, Port, Benutzer und Identitätsauswahl zusammenzufassen:

```sshconfig
Host inventory-bastion
    HostName bastion.example.net
    User ops
    Port 2222
    IdentityFile ~/.ssh/ops_ed25519
    IdentitiesOnly yes
```

`IdentitiesOnly yes` weist den Client an, konfigurierte Identitätsdateien zu verwenden, statt jeden Schlüssel eines Agenten anzubieten. So lassen sich verwirrende Authentifizierungsversuche vermeiden, wenn ein Benutzer viele Schlüssel geladen hat. Dadurch wird kein öffentlicher Schlüssel auf dem Server installiert, und es ist nicht gewährleistet, dass der passende private Schlüssel verwendbar ist.

### Schlüssel authentifizieren Benutzer, Hostschlüssel bestätigen die Serveridentität

Ein SSH-Clientschlüsselpaar besteht aus einem privaten Schlüssel, den der Benutzer aufbewahrt, und einem öffentlichen Schlüssel, der für ein autorisiertes Konto auf dem Server installiert wird. Schützen Sie den privaten Schlüssel mit geeigneten lokalen Berechtigungen und, sofern betrieblich angemessen, mit einer Passphrase. Der Hostschlüssel des Servers erfüllt einen anderen Zweck: Er ermöglicht Clients zu erkennen, ob sich die Serveridentität geändert hat. Eine Hostschlüsselwarnung muss über einen vertrauenswürdigen Kanal geprüft werden, etwa anhand eines dokumentierten Eintrags zu Neuaufbau oder Rotation. Das blinde Löschen des Known-Hosts-Eintrags entfernt das Warnsignal, ohne zu bestätigen, dass der neue Schlüssel zum vorgesehenen Server gehört.

Auf Unix-Systemen erstellt `ssh-keygen -t ed25519 -C "ops workstation"` mit einem aktuellen OpenSSH-Schlüsseltyp ein Schlüsselpaar. Der öffentliche Schlüssel kann über einen genehmigten Prozess installiert und anschließend mit `ssh -o BatchMode=yes inventory-bastion true` getestet werden. Eine erfolgreiche Schlüsselauthentifizierung umgeht keine Kontobeschränkungen des Servers, Firewallregeln oder PAM-Richtlinien. Testen Sie das tatsächliche benannte Konto und das vorgesehene Quellnetzwerk.

### Serverdirektiven haben Reihenfolge und Geltungsbereich

Die Daemon-Konfiguration besteht aus Schlüsselwort- und Argumentpaaren. Bei vielen Direktiven gilt der zuerst gefundene Wert. `Include` kann zusätzliche Dateien einlesen. `Match`-Abschnitte können unterstützte Einstellungen anhand von Kriterien wie Benutzer, Gruppe, Adresse oder lokalem Port anwenden. Administratoren sollten vor Änderungen die Include-Struktur des Pakets prüfen, da Distributionen häufig Drop-in-Verzeichnisse verwenden und eine spätere Einstellung einen früheren Wert möglicherweise nicht wie erwartet überschreibt.

Serverkontrollen sollten dem Zugriffskonzept entsprechen. `AllowGroups ssh-admins` kann Anmeldungen auf eine genehmigte Gruppe beschränken. `PasswordAuthentication no` deaktiviert die Passwortauthentifizierung für SSH, sobald der schlüsselbasierte Zugriff bereit und getestet ist. `PermitRootLogin no` verhindert die direkte Root-Anmeldung. Dies sind Beispiele und keine universellen Vorgaben für jede Distribution oder jedes Wiederherstellungskonzept. Bestätigen Sie einen alternativen Administrationspfad und den Richtlinienverantwortlichen, bevor Sie eine Methode deaktivieren.

| Bedarf | Clientseitige Kontrolle | Serverseitige Kontrolle | Überprüfung |
|---|---|---|---|
| Zielport auswählen | `Port` in einem `Host`-Abschnitt oder `-p` | `Port` sowie Listener- und Firewallkonfiguration | `ssh -v` und `ss -ltn` auf dem Server |
| Kontoschlüssel auswählen | `User`, `IdentityFile`, `IdentitiesOnly` | `PubkeyAuthentication`, Speicherort der autorisierten Schlüssel | Als benannter Benutzer mit ausführlicher Clientausgabe testen |
| Anmeldeberechtigte einschränken | Der Client kann keine serverseitige Autorisierung durchsetzen | `AllowUsers` oder `AllowGroups` | Erlaubte und abgewiesene Konten über den genehmigten Zugriff testen |
| Einstellungen auf eine Teilmenge anwenden | `Host`-Muster | `Match`-Kriterien | Wirksame Konfiguration für passende Eingaben prüfen |

### Syntax und wirksame Konfiguration überprüfen

Verwenden Sie die auf dem Host installierte OpenSSH-Version und dessen Dienstverwaltung. `sshd -t` prüft die Syntax der Serverkonfiguration und die Plausibilität der Schlüssel, ohne einen zweiten Daemon zu starten. Bei Implementierungen, die dies unterstützen, gibt `sshd -T` die wirksamen Einstellungen aus; Optionen wie `-C user=...,addr=...,host=...` können bedingte Konfiguration anhand eines Verbindungskontexts auswerten. Prüfen Sie die lokale Handbuchseite, da Optionen und Vorgaben je nach Version variieren können. Für den Client gibt `ssh -G inventory-bastion` die ausgewertete Konfiguration aus, während `ssh -v` Details zur Verbindung und zur Authentifizierungsaushandlung anzeigt.

Eine Syntaxprüfung ist notwendig, beweist aber nicht, dass eine Firewall den Port freigibt, der Dienst an der vorgesehenen Adresse lauscht oder der Schlüssel des Benutzers autorisiert ist. Bestätigen Sie den tatsächlichen Namen der Daemon-Unit und das Neuladeverhalten der Distribution. Lassen Sie eine bestehende Sitzung geöffnet, während Sie eine zweite Sitzung aus dem tatsächlichen Administrationsnetzwerk testen. Schlägt der Test fehl, stellen Sie die vorherige Datei wieder her oder verwenden Sie den dokumentierten Wiederherstellungspfad über die Konsole.

## Wirksame Serverrichtlinie vor dem Reload prüfen

Das Team hat Port 2222 auf einem Bastion-Host und schlüsselbasierten Zugriff ausschließlich für die Gruppe `ssh-admins` genehmigt. Prüfen Sie zuerst die Gruppenmitgliedschaft und den aktuellen Zugriff über die Konsole oder einen zweiten Administrator. Sichern Sie die Daemon-Datei entsprechend dem Änderungsverfahren des Hosts. Prüfen Sie vorhandene Direktiven `Include` und Drop-ins, bevor Sie die Richtlinie ergänzen. Auf einem Host, dessen Konfiguration in `/etc/ssh/sshd_config` verwaltet wird, könnte eine gezielte Grundkonfiguration so aussehen:

```text
Port 2222
PermitRootLogin no
PubkeyAuthentication yes
PasswordAuthentication no
AllowGroups ssh-admins
```

Übernehmen Sie dies nicht ungeprüft in eine von der Distribution verwaltete Datei. Bestätigen Sie, dass keine frühere Direktive widerspricht und die Gruppe `ssh-admins` die vorgesehenen Benutzer enthält. Prüfen Sie die Konfiguration, bevor Sie sie anwenden:

```sh
sudo sshd -t
sudo sshd -T | grep -E '^(port|permitrootlogin|pubkeyauthentication|passwordauthentication|allowgroups) '
sudo ss -ltnp
```

Die Ausgabe sollte die vorgesehenen wirksamen Werte anzeigen, und der Listener sollte an der vom Netzwerkdesign erwarteten Adresse gebunden sein. Wenn der Dienst derzeit nur an einem anderen Port lauscht, stellen Sie vor dem Neuladen sicher, dass eine koordinierte Regel für die Firewall und vorgelagerte Sicherheitskontrollen besteht. Ein Daemon, dessen Syntax gültig ist, der aber nicht erreichbar ist, verursacht weiterhin einen Ausfall.

Öffnen Sie auf dem genehmigten Administratorarbeitsplatz ein zweites Terminal und testen Sie den Alias. Lassen Sie die bestehende Sitzung geöffnet, bis sich die neue Sitzung authentifiziert hat und das erwartete Konto erreicht:

```sh
ssh -vv inventory-bastion
```

Die ausführliche Ausgabe hilft dabei, Namensauflösung, TCP-Verbindung, Hostschlüsselprüfung, Schlüsselangebot und Kontoautorisierung voneinander zu unterscheiden. Sie kann Benutzernamen und Hostdetails enthalten. Schwärzen Sie diese Angaben, bevor Sie die Ausgabe an ein allgemein sichtbares Ticket anhängen. Meldet die Hostschlüsselprüfung einen geänderten Schlüssel, halten Sie an und vergleichen Sie den Fingerabdruck mit dem genehmigten Eintrag zum Neuaufbau. Deaktivieren Sie die Hostschlüsselprüfung nicht, damit der Test erfolgreich ist.

Wenn der Client anscheinend einen unerwarteten Schlüssel anbietet, geben Sie die ausgewerteten Optionen aus und grenzen Sie den Hostabschnitt ein:

```sh
ssh -G inventory-bastion | grep -E '^(hostname|user|port|identityfile|identitiesonly) '
ssh -o IdentitiesOnly=yes -i ~/.ssh/ops_ed25519 -p 2222 ops@bastion.example.net
```

Sobald der neue Zugriffspfad funktioniert, laden Sie den richtigen Dienst mit der Dienstverwaltung der Distribution neu und prüfen Sie Status und Protokolle. Wenn unterstützt, ist ein Neuladen bei einer Konfigurationsänderung in der Regel vorzuziehen. Bestätigen Sie jedoch das Verhalten der Unit lokal. Bewahren Sie eine Sicherungskopie für den Rollback auf und protokollieren Sie das getestete Quellnetzwerk, Konto, den Port und die Uhrzeit. Führen Sie anschließend nach dem Neuladen eine neue Anmeldung durch. Eine Verbindung, die bereits vor einer Richtlinienänderung geöffnet war, beweist nicht, dass neue Anmeldungen funktionieren.

Verwenden Sie für Automatisierung ein separates Konto und einen eigenen Schlüssel. Kopieren Sie niemals den privaten Schlüssel eines menschlichen Administrators auf einen Dienst. Testen Sie erzwungene Befehle oder Weiterleitungsbeschränkungen vor der Bereitstellung und entfernen Sie das Konto nach der Stilllegung über das reguläre Zugriffsverzeichnis.

Das OpenSSH-Handbuch unterscheidet `-t` und `-T`. Mit `-t` werden Syntax und Hostschlüssel geprüft. Der erweiterte Testmodus `-T` zeigt zusätzlich die wirksame Konfiguration. Gib mit `-C` die vorgesehene Benutzeridentität und Quelladresse an, damit die passende Regel im Test greift. Vergleiche das für die Änderung zugelassene Konto mit den Verbindungsparametern der tatsächlichen Sitzung. Prüfe alle von der Richtlinie betroffenen Authentifizierungsmethoden. Keyboard-interactive und Passwort sind unterschiedliche Optionen. Auch nach erfolgreichem Konfigurationstest ist ein zweiter Anmeldeversuch im Wartungsfenster erforderlich.

## Risiken bei SSH-Regeln und Sitzungen

- **Nur den Client bearbeiten, obwohl der Server die Anfrage ablehnt.** Clientvorgaben gewähren keine serverseitige Autorisierung.
- **Nur den Server bearbeiten, obwohl der Client die falsche Identität oder den falschen Port verwendet.** Prüfen Sie die ausgewertete Clientkonfiguration mit `ssh -G`.
- **Annehmen, dass immer die letzte Direktive gilt.** OpenSSH verwendet häufig den zuerst gefundenen Wert. Prüfen Sie Includes und Reihenfolge.
- **Passwortzugriff deaktivieren, bevor der Schlüsselzugriff nachgewiesen ist.** Testen Sie über den vorgesehenen Pfad eine zweite Sitzung, bevor Sie den Wiederherstellungszugriff schließen.
- **Eine Hostschlüsselwarnung ignorieren.** Prüfen Sie den Ersatzfingerabdruck anhand eines unabhängigen, vertrauenswürdigen Eintrags.
- **Sich allein auf die Syntaxprüfung verlassen.** Prüfen Sie Listener, Firewallpfad, Kontoautorisierung und eine neue Anmeldung.

:::exam-lens Auswahl der OpenSSH-Konfiguration
- Clientkonfiguration von der Server-Daemon-Konfiguration unterscheiden.
- Ziel, Port, Benutzer und Identitätsauswahl in einem Client-Hostabschnitt konfigurieren.
- Serverauthentifizierung und Kontobeschränkungen unter Berücksichtigung der Reihenfolge von Direktiven und des Geltungsbereichs von `Match` anwenden.
- Syntax und wirksame Einstellungen vor dem Neuladen prüfen und anschließend eine neue Verbindung testen.
:::

## Zugelassene Anmeldung prüfen

- `ssh`-Clienteinstellungen und `sshd`-Servereinstellungen lösen unterschiedliche Teile eines Zugriffsproblems.
- Die Reihenfolge der Clientkonfiguration und der Serverdirektiven kann den wirksamen Wert beeinflussen.
- Öffentliche Schlüssel authentifizieren Benutzer, während Hostschlüssel Clients bei der Überprüfung der Serveridentität helfen.
- `ssh -G`, `ssh -v`, `sshd -t` und die Ausgabe der wirksamen Daemon-Konfiguration beantworten unterschiedliche Fragen zur Überprüfung.
- Bewahren Sie einen funktionierenden Wiederherstellungspfad und prüfen Sie eine neue Anmeldung, bevor Sie das Änderungsfenster beenden.
