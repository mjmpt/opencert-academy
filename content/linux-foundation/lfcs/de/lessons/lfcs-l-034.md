---
exam: lfcs
lang: de
id: lfcs-l-034
title: LDAP-Benutzer und -Gruppen über SSSD auflösen
summary: Eine SSSD-LDAP-Identitätsdomäne konfigurieren, sie mit Linux-Namensdienstabfragen verbinden und die Auflösung von
  Benutzern und Gruppen sicher beheben.
---

:::brief Verzeichnisidentitäten fehlen auf einem Build-Host
Ein regionales Ingenieurunternehmen hat sechs Linux-Buildserver hinzugefügt und möchte, dass Mitarbeitende zentral verwaltete LDAP-Konten verwenden. Der Helpdesk kann einen Verzeichnisbenutzernamen auf einem Host auflösen, auf den anderen jedoch nicht. Ein Administrator schlägt vor, `/etc/passwd`-Einträge zwischen Systemen zu kopieren. Dadurch würden voneinander abweichende lokale Identitäten entstehen und die zuverlässige Entfernung von Konten erschwert. Der Änderungsauftrag besteht darin, einen unterstützten Client-Identitätsdienst zu konfigurieren, Benutzer- und Gruppenabfragen zu überprüfen und den Verzeichnisverkehr zu schützen.
:::

## NSS, LDAP, SSSD und Authentifizierung

### Identitätsabfragen sind von der Authentifizierung getrennt

Linux-Programme fragen Kontoinformationen über den Name Service Switch (NSS) ab. Das System konsultiert konfigurierte Quellen, um Fragen wie die numerische UID eines Benutzernamens, die primäre GID, das Home-Verzeichnis und ergänzende Gruppen zu beantworten. LDAP speichert Verzeichnisobjekte und Attribute. SSSD stellt einen lokalen Dienst bereit, der Identitätsdaten von LDAP und anderen Identitätsanbietern abrufen und zwischenspeichern kann. Anwendungen fragen die Systemschnittstellen ab, statt jeweils eine eigene LDAP-Suchlogik zu implementieren.

Identitätsabfragen und Authentifizierung hängen zusammen, sind aber getrennte Vorgänge. NSS kann die UID und Gruppen eines Benutzers zurückgeben, während PAM und ein Authentifizierungsanbieter Anmeldeprüfungen durchführen. Ein erfolgreiches Ergebnis von `getent passwd` beweist, dass ein Identitätsdatensatz aufgelöst wurde. Es beweist nicht, dass sich das Konto anmelden darf, das Passwort gültig ist oder das Home-Verzeichnis existiert. Ein Benutzer kann sich auch authentifizieren und trotzdem von einem Zugriffsanbieter oder einer Dienstrichtlinie abgewiesen werden.

SSSD stellt jede Identitätsquelle als Domäne in `/etc/sssd/sssd.conf` dar. Der Abschnitt `[sssd]` benennt aktivierte Domänen und Dienste. Ein Abschnitt `[domain/name]` konfiguriert die Identitäts- und Authentifizierungsanbieter dieser Domäne, LDAP-URI, Suchbasis, Schemaverhalten und TLS-Einstellungen. Der LDAP-Anbieter ist eine mögliche Konfiguration. In Umgebungen mit Active Directory wird häufig der AD-Anbieter von SSSD verwendet, der AD-spezifisches Verhalten behandelt. Wählen Sie einen Anbieter nicht allein aufgrund der Tatsache aus, dass das Verzeichnis LDAP verwendet.

### Stabile numerische Identitäten sind wichtig

Linux-Dateibesitz speichert numerische Benutzer- und Gruppen-IDs, keine Benutzernamen. Wenn ein Verzeichnisbenutzer auf einem Host der UID 12040 und auf einem anderen der UID 23040 zugeordnet ist, kann es so aussehen, als gehörten Dateien dem falschen Besitzer, obwohl beide Namen korrekt aussehen. Die Identitätsquelle muss konsistente UID- und GID-Werte bereitstellen, oder der gewählte SSSD-Anbieter muss eine konsistente Zuordnung anwenden. Prüfen Sie Verzeichnisschema und Zuordnungsrichtlinie, bevor Sie Dienste auf einer Serverflotte aktivieren. Eine spätere Änderung einer bestehenden Zuordnung kann dazu führen, dass vorhandene Dateien einem anderen Konto zugeordnet erscheinen.

Gruppenmitgliedschaften können verschachtelt oder umfangreich sein. SSSD kann Identitäts- und Gruppendaten zwischenspeichern, sodass eine Änderung im Verzeichnis möglicherweise nicht sofort auf einem Client sichtbar ist. Verwenden Sie für die installierte Distribution das unterstützte Verfahren zum Ungültigmachen oder Ablaufenlassen des Caches und überprüfen Sie die Abfragen erneut. Bearbeiten Sie `/etc/passwd` oder `/etc/group` nicht, um ein ungelöstes Verzeichnisproblem zu kaschieren. Ein lokales und ein entferntes Konto mit demselben Namen können zu verwirrenden Besitz- und Zugriffsentscheidungen führen.

### Sicherer Transport und Konfigurationsverwaltung

Bei der Verwendung von TLS muss ein Client das Zertifikat des LDAP-Servers validieren. Konfigurieren Sie das richtige CA-Vertrauen und verlangen Sie eine Zertifikatsprüfung. StartTLS rüstet eine LDAP-Verbindung auf TLS um, während LDAPS von Anfang an TLS verwendet. Wählen Sie den vom Dienst unterstützten Modus und konfigurieren Sie ihn einheitlich. Aktivieren Sie nicht beide Modi für einen Endpunkt, sofern dafür kein ausdrücklich dokumentiertes Design vorliegt. Schützen Sie Bind-Zugangsdaten als Geheimnisse und beschränken Sie den Zugriff auf die SSSD-Konfigurationsdatei. Eine Konfiguration, die Abfragen über einen ungeschützten Kanal ermöglicht, kann Zugangsdaten oder Identitätsdaten offenlegen.

Verwenden Sie das von der Distribution unterstützte Authentifizierungskonfigurationswerkzeug, um SSSD mit NSS und PAM zu verbinden. Für aktuelle RHEL-Versionen dokumentiert Red Hat `authselect` zum Auswählen von Authentifizierungsprofilen. Direktes Überschreiben generierter PAM-Dateien kann bei Paketaktualisierungen verloren gehen oder mit dem ausgewählten Profil in Konflikt geraten. Überprüfen Sie die Änderung mit einer zweiten Sitzung oder über den Konsolenzugriff, bevor Sie die aktuelle Administratorsitzung schließen.

| Ebene | Zuständigkeit | Sinnvolle Prüfung |
|---|---|---|
| LDAP-Verzeichnis | Speichert Konto- und Gruppenattribute | Den vorgesehenen Eintrag und die numerischen IDs mit der Verzeichnisadministration überprüfen |
| SSSD-Domäne | Verbindet sich mit dem konfigurierten Identitätsanbieter und speichert Daten zwischen | SSSD-Dienststatus und Domänenprotokolle prüfen |
| NSS | Beantwortet lokale Benutzer- und Gruppenabfragen | `getent passwd user` und `getent group group` |
| PAM und Zugriffsrichtlinie | Bestimmt Authentifizierung und Anmeldeberechtigung | Eine kontrollierte Anmeldung testen und die Richtlinienkonfiguration prüfen |
| Dateisystem | Wendet Besitz- und Berechtigungsprüfungen auf numerische IDs an | `stat`, Gruppen und Zugriff auf einem Testpfad prüfen |

## Identitätsauflösung auf dem neuen Host prüfen

Angenommen, der LDAP-Server ist `ldap-id.example.net`, die Verzeichnisbasis ist `dc=example,dc=net` und das CA-Zertifikat ist unter `/etc/openldap/cacerts/company-ca.pem` installiert. Dies sind Beispielnamen. Verwenden Sie Werte, die vom Verzeichnisteam bestätigt wurden. Eine minimale SSSD-LDAP-Domäne kann wie folgt aussehen. Die genauen Paket- und Profilbefehle unterscheiden sich je nach Distribution. Folgen Sie daher dem aktuellen Integrationsleitfaden:

```ini
[sssd]
services = nss, pam
domains = corp.example.net

[domain/corp.example.net]
id_provider = ldap
auth_provider = ldap
ldap_uri = ldap://ldap-id.example.net
ldap_search_base = dc=example,dc=net
ldap_id_use_start_tls = true
ldap_tls_reqcert = demand
ldap_tls_cacert = /etc/openldap/cacerts/company-ca.pem
```

Das Beispiel verwendet StartTLS und verlangt ein vertrauenswürdiges Serverzertifikat. Wenn der Server für Suchvorgänge ein Dienst-Bind-Konto benötigt, konfigurieren Sie es mit dem geschützten Geheimnisverwaltungsmechanismus der Distribution. Geben Sie kein echtes Passwort in ein Ticket, ein Quellcode-Repository oder den Shell-Verlauf ein. Prüfen Sie vor dem Start von SSSD Eigentümer und Berechtigungsmodus der Konfiguration gemäß den dokumentierten Anforderungen der Distribution.

Wählen Sie auf einem RHEL-9-Host das unterstützte SSSD-Profil mit `authselect` gemäß den Anweisungen des RHEL-Leitfadens aus und starten Sie SSSD anschließend mit dem Systemdienstmanager neu. Prüfen Sie vor dem Neustart die Syntax und behalten Sie den Konsolenzugriff bei. Überprüfen Sie Dienst- und Domänenstatus und fragen Sie dann NSS ab:

```sh
systemctl status sssd
sssctl domain-status corp.example.net
getent passwd builduser
getent group linux-builders
id builduser
```

Ein aufgelöster Passwd-Datensatz sollte eine stabile numerische UID, primäre GID, einen Home-Pfad und eine Shell anzeigen. Die Ausgabe von `id` sollte die erwarteten ergänzenden Gruppen enthalten. Vergleichen Sie die Ergebnisse auf einem bekanntermaßen funktionierenden Host und dem neuen Host. Wenn `getent` nichts zurückgibt, ermitteln Sie, ob DNS, Routing, Zertifikatsvertrauen, Bind-Berechtigungen, Suchbasis, Filter, Schemazuordnungen oder die Aktivierung der SSSD-Domäne die fehlerhafte Ebene ist. Ein erfolgreicher Ping bestätigt nur einen IP-Pfad. Er sagt nichts über die TLS-Aushandlung oder LDAP-Suchberechtigungen aus.

Wenn ein Benutzer aufgelöst wird, sich aber nicht authentifizieren kann, setzen Sie die Fehlerbehebung auf den Authentifizierungs- und Autorisierungsebenen fort. Prüfen Sie, ob das Konto im maßgeblichen Verzeichnis gesperrt oder abgelaufen ist, ob der konfigurierte Authentifizierungsanbieter erreichbar ist und ob ein Zugriffsanbieter oder eine PAM-Regel die Anmeldung verweigert. Beheben Sie eine Zugriffsverweigerung nicht durch einen lokalen Passworteintrag mit demselben Benutzernamen. Dadurch wird der eigentliche Richtlinienfehler verschleiert und möglicherweise ein unbeabsichtigter lokaler Kontopfad geschaffen.

Wenn sich Verzeichnisdaten geändert haben, der Client aber weiterhin eine alte Gruppenliste anzeigt, bestätigen Sie zuerst den Verzeichniseintrag und den Status der Clientdomäne. Verwenden Sie anschließend den für das System unterstützten SSSD-Cache-Verwaltungsvorgang oder warten Sie, bis die konfigurierte Cache-Richtlinie aktualisiert wird. Führen Sie `id` und `getent` erneut aus. Notieren Sie Host, Benutzer, Zeitstempel sowie Ergebnis vorher und nachher, damit das Verzeichnisteam die Clientbeobachtungen mit seinen eigenen Protokollen vergleichen kann. Führen Sie bei einer Einführung auf mehreren Hosts zuerst einen Pilotversuch mit einem Host und einem Testkonto durch, bevor Sie das Profil auf Produktionssystemen auswählen.

Die SSSD-Dokumentation verwendet eine gezielte passwd-Abfrage, um die Client-Auflösung zu prüfen. Bei mehreren Identitätsquellen kann glibc mit `getent -s sss` nur den NSS-Dienst von SSSD auswählen. Vergleiche das Ergebnis mit `getent passwd builduser`, um einen lokalen Namenskonflikt oder ein Problem der Quellenreihenfolge einzugrenzen. Ein Ergebnis aus SSSD kann aus dem Cache stammen. Prüfe den Domänenzustand und teste nach Kontrolle von UID und Gruppen die Anmeldung über den vorgesehenen PAM-Dienst.

```console
$ getent -s sss passwd builduser
```

## Veralteter Cache und widersprüchliche Identitätsquellen

- **Identitätsabfragen als Beweis für Anmeldezugriff behandeln.** Prüfen Sie NSS-Auflösung und Authentifizierungsrichtlinie getrennt.
- **Entfernte Benutzer in lokale Kontodateien kopieren.** Behalten Sie eine maßgebliche Identitätsquelle bei und lösen Sie Namenskonflikte über die Kontoverwaltung.
- **Uneinheitliche numerische IDs verwenden.** Prüfen Sie die Stabilität von UID und GID, bevor Benutzer Dateien auf mehreren Hosts erstellen.
- **TLS-Zertifikatsprüfungen deaktivieren, damit eine Verbindung funktioniert.** Installieren Sie die richtige CA und verlangen Sie eine Servervalidierung.
- **Generierte PAM-Konfiguration manuell bearbeiten.** Verwenden Sie den von der Distribution unterstützten Workflow zur Profilverwaltung.
- **Annehmen, dass Verzeichnisänderungen sofort sichtbar sind.** Prüfen Sie das Cache-Verhalten und überprüfen Sie aktualisierte Gruppendaten mit `id`.

:::exam-lens Identität, Authentifizierung und Autorisierung nachverfolgen
- SSSD als Systemdienst erkennen, der Linux-Identitätsabfragen mit entfernten Anbietern verbindet.
- Die Zuständigkeiten von Identitäts-, Authentifizierungs- und Zugriffsanbietern unterscheiden.
- LDAP-URI, Suchbasis und TLS-Vertrauen in der passenden SSSD-Domäne konfigurieren.
- Benutzer und Gruppen mit NSS-Werkzeugen wie `getent` und `id` überprüfen.
- Zuordnungs- und Cache-Probleme diagnostizieren, ohne widersprüchliche lokale Konten anzulegen.
:::

## Domäne und numerische Identität erfassen

- NSS-Anwendungen erhalten Konto- und Gruppendatensätze über konfigurierte Namensdienste.
- SSSD verbindet einen Linux-Host mit entfernten Identitätsanbietern und kann deren Daten zwischenspeichern.
- Eine LDAP-Abfrage beweist für sich genommen nicht, dass sich ein Benutzer authentifizieren oder anmelden kann.
- Eine stabile UID- und GID-Zuordnung ist entscheidend für einheitlichen Dateibesitz auf mehreren Hosts.
- Verwenden Sie validiertes TLS, geschützte Konfiguration, unterstützte PAM-Integration und Prüfungen auf jeder Ebene.
