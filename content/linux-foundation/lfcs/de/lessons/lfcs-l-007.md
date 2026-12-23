---
exam: lfcs
lang: de
id: lfcs-l-007
title: Container mit kontrolliertem Zugriff auf Hostdaten ausführen
summary: Einen Engine-Arbeitsablauf auswählen, einen Container konfigurieren und persistente Daten mit geeigneten Zugriffskontrollen
  bereitstellen.
---

:::brief Daten für einen rootless-Statusdienst erhalten
Ein kleiner Hostinganbieter muss ein neues Status-Dashboard auf einem Linux-Server ausführen, auf dem bereits Kundendienste laufen. Das Dashboard muss nach Wartungsarbeiten neu starten und seine Datenbank behalten, wenn der Container ersetzt wird. Das Änderungs-Ticket verlangt außerdem, dass der Dienst ohne weitreichende Host-Berechtigungen ausgeführt wird, und sieht einen Rollback-Pfad vor.
:::

## Container-Speicher, Berechtigungen und Lebenszyklus

### Container-Engine und Image

Eine Container-Engine verwaltet Images, Container, Netzwerke und Speicher. Ein Image ist ein paketiertes Dateisystem mit Metadaten, das zum Erstellen von Containern verwendet wird. Ein Container ist ein laufender Prozess mit einer Dateisystemansicht und Isolationseinstellungen. Er nutzt gemeinsam den Kernel des Hosts und ist daher keine virtuelle Maschine mit einem separaten Kernel. Dieser Unterschied ist wichtig, wenn Host-Kernel-Funktionen ausgewählt und die Auswirkungen eines kompromittierten Prozesses bewertet werden.

Podman ermöglicht eine Containerverwaltung ohne Daemon und unterstützt den rootless Betrieb. Ein rootless Aufruf wird unter einem regulären Hostkonto ausgeführt und verwendet, sofern konfiguriert, einen User-Namespace. Container-Root wird innerhalb dieses Namespace abgebildet und darf nicht mit uneingeschränktem Host-Root verwechselt werden. Der rootless Betrieb reduziert die Berechtigungen des Engine-Prozesses, macht aber einen unsicheren Bind-Mount oder ein offengelegtes Geheimnis nicht harmlos. Docker Engine ist eine weitere verbreitete Engine und verwendet normalerweise einen Daemon. Das LFCS-Lernziel verlangt, dass Sie eine Engine konfigurieren und Container verwalten. Seien Sie daher darauf vorbereitet, installierte Werkzeuge, Images, laufende Container, Protokolle und das Neustartverhalten zu prüfen, statt einen bestimmten Paketnamen der Distribution vorauszusetzen.

Eine Registry-Referenz sollte die vorgesehene Image-Quelle und Version angeben. Ein veränderlicher Tag wie `latest` kann später auf andere Inhalte verweisen. Wählen Sie für einen reproduzierbaren Dienst gemäß lokalen Richtlinien eine geprüfte Version oder einen Digest aus und halten Sie fest, woher sie stammt. Beim Abrufen eines Images werden dessen Ebenen bezogen, bevor der Prozess gestartet wird. Speichern Sie Registry-Anmeldedaten nicht direkt im Shell-Verlauf oder in Service-Unit-Dateien. Verwenden Sie den unterstützten Anmeldemechanismus der Engine und schützen Sie deren Anmeldedatenspeicher.

### Lebenszyklus und Persistenz

Ein Container kann erstellt, gestartet, angehalten, untersucht und entfernt werden. Beim Entfernen eines Containers wird dessen beschreibbare Containerebene gelöscht. Daten, die einen Austausch überstehen müssen, gehören in ein benanntes Volume oder einen gezielt eingerichteten Host-Bind-Mount. Benannte Volumes werden von der Engine verwaltet und sind für Anwendungsdaten oft einfacher. Bind-Mounts stellen dem Betreiber einen bestimmten Host-Pfad bereit und sind nützlich, wenn eine hostseitige Sicherung oder Prüfung erforderlich ist. Prüfen Sie in beiden Fällen vor dem Start der Arbeitslast Eigentümer, Berechtigungen, verfügbaren Speicherplatz und SELinux-Kennzeichnung.

Auch die Container-Netzwerkkonfiguration ist eine bewusste betriebliche Entscheidung. Durch die Veröffentlichung eines Ports wird ein Container-Port über einen Host-Port zugänglich gemacht. Ein Prozess, der nur innerhalb des Containers lauscht, ist nicht automatisch über jede Host-Schnittstelle erreichbar. Prüfen Sie die vorgesehene Bind-Adresse und die Firewall-Richtlinien. Vermeiden Sie den Host-Netzwerkmodus, sofern die Arbeitslast keinen dokumentierten Bedarf dafür hat, denn dadurch entfällt eine nützliche Netzwerkgrenze und es kann zu Portkonflikten kommen.

### Geringstmögliche Berechtigungen und Dienstverwaltung

Führen Sie eine Anwendung als den vorgesehenen Nicht-Root-Benutzer aus, sofern das Image dies unterstützt. Vermeiden Sie `--privileged`; dadurch wird weitreichender Zugriff gewährt und die Isolation geschwächt. Fügen Sie nur eine Fähigkeit hinzu, die die Arbeitslast nachweislich benötigt. Beschränken Sie beschreibbare Host-Pfade und vermeiden Sie das Einbinden sensibler Speicherorte wie des Host-Wurzeldateisystems. Ressourcenbeschränkungen können die CPU- oder Speichernutzung begrenzen. Die Unterstützung kann jedoch von der cgroup-Konfiguration des Hosts und dem rootless Modus abhängen. Eine Container-Neustartrichtlinie und ein Dienstmanager für den Systemstart lösen unterschiedliche Probleme des Lebenszyklus: Die Engine-Richtlinie steuert einen Container nach Aktionen der Engine, während systemd eine Host-Service-Unit ordnen und überwachen kann. Verwenden Sie den für die Distribution und Engine-Version dokumentierten Mechanismus.

| Speicheroption | Geeignete Verwendung | Betriebliche Prüfung |
|---|---|---|
| Benanntes Volume | Anwendungsstatus, der von der Engine verwaltet wird | Volume-Namen, Sicherung, Eigentümer und Kennzeichnung prüfen |
| Bind-Mount | Ein bestimmtes Host-Verzeichnis muss freigegeben werden | Pfad, Schreibzugriff, Kennzeichnung und Sicherungsumfang bestätigen |
| Beschreibbare Containerebene | Wegwerfbarer Cache oder temporäre Laufzeitdateien | Damit rechnen, dass die Daten beim Entfernen des Containers verloren gehen |

## Status-Container starten und prüfen

Der Hostinganbieter erstellt zunächst ein dediziertes Dienstkonto und bestätigt, dass rootless Podman auf dem Host funktioniert. Ein rootless Dienst benötigt auf der jeweiligen Distribution möglicherweise untergeordnete UID- und GID-Zuordnungen. Der Betreiber prüft diese Voraussetzungen vor dem Wartungsfenster, statt sie erst bei der Behebung eines Ausfalls festzustellen.

```sh
podman login registry.example.net
podman pull registry.example.net/ops/status-ui:2.4
podman image ls
podman volume create status-data
podman volume inspect status-data
```

Die Registry und der Image-Name oben dienen der Veranschaulichung. Verwenden Sie in der Produktion die freigegebene Registry-Referenz. Die Volume-Prüfung bestätigt, dass der benannte Speicher vorhanden ist, und zeigt dessen von der Engine verwaltete Details. Der Betreiber hält die Image-Kennung und den Volume-Namen im Ticket fest. Geheimnisse werden über einen freigegebenen Geheimnisverwaltungsmechanismus bereitgestellt und nicht in diesen Beispielbefehl eingebettet.

Starten Sie den Dienst nur mit dem erforderlichen Port und Daten-Mount. Es wird angenommen, dass die Anwendung innerhalb des Containers auf Port 8080 lauscht. Der Host veröffentlicht ihn unter 127.0.0.1:8080, damit ein lokaler Reverse-Proxy ihn erreichen kann, ohne den Port auf jeder Schnittstelle bereitzustellen.

```sh
podman run -d --name status-ui \
  --publish 127.0.0.1:8080:8080 \
  --volume status-data:/var/lib/status:Z \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=32m \
  registry.example.net/ops/status-ui:2.4
```

Die Option `:Z` fordert auf Systemen mit SELinux-bewusstem Container-Speicher eine private SELinux-Kennzeichnung für den eingebundenen Inhalt an. Sie ist keine allgemeine Berechtigungslösung für jedes gemeinsam genutzte Verzeichnis. Wenn mehrere Container einen Pfad gemeinsam nutzen müssen, prüfen Sie die Option der Engine für gemeinsam genutzte Kennzeichnungen und verifizieren Sie deren Auswirkungen. Das schreibgeschützte Wurzeldateisystem hilft, Schreibzugriffe auf Image-Pfade zu verhindern; die Anwendung benötigt weiterhin ausdrücklich bereitgestellte beschreibbare Speicherorte. Prüfen Sie die Image-Dokumentation, bevor Sie diese Einschränkungen verwenden, da manche Anwendungen zusätzliche beschreibbare Pfade benötigen.

Prüfen Sie nach dem Start den Status und das Dienstverhalten, statt einen Exit-Status von null als Gesundheitsnachweis zu behandeln.

```sh
podman ps --filter name=status-ui
podman logs --tail 50 status-ui
podman inspect status-ui
curl --fail http://127.0.0.1:8080/health
```

Wenn der Health-Endpunkt fehlschlägt, vergleichen Sie Protokolle, Port-Zuordnung, Volume-Berechtigungen und Anwendungskonfiguration. Wechseln Sie nicht sofort in den privilegierten Modus. Schreibt die Anwendung in das falsche Verzeichnis, korrigieren Sie ihre Konfiguration oder das Mount-Ziel. Ist die Kennzeichnung falsch, korrigieren Sie den Kennzeichnungsansatz und prüfen Sie Audit-Meldungen. Wird ein Port bereits verwendet, ermitteln Sie den Listener und passen Sie die freigegebene Zuordnung an, statt einen nicht zugehörigen Dienst anzuhalten.

Für eine Aktualisierung rufen Sie das vorgesehene Image ab und prüfen es. Erstellen Sie anschließend den Container mit demselben Volume neu. Bewahren Sie die Kennung des vorherigen Images und den Änderungsnachweis auf, bis der Dienst abgenommen wurde. Für einen Rollback erstellen Sie den Container mit dem vorherigen freigegebenen Image neu und behalten das Datenbank-Volume bei. Sichern Sie das Volume vor einer Datenbankmigration mit einem getesteten Verfahren, denn die Beibehaltung des Volumes schützt es nicht vor Änderungen am Anwendungsschema oder Beschädigungen.

Die Referenz zu Podman 5.4.2 zeigt eine Go-Vorlage für `ImageName`. Wende das Feld auf den Statusdienst an und vergleiche die ausgegebene Referenz mit der vorgesehenen Quelle. Ein veränderliches Tag identifiziert auch bei Übereinstimmung keinen exakten Image-Inhalt. Dokumentiere für eine präzise Rückkehr die genehmigte Image-ID oder den Digest separat. Wenn Volume und Container gleich heißen, verwende einen Inspect-Befehl mit ausdrücklichem Objekttyp. Die Ausgabe unten ist für die beispielhafte Registry und den Dienstnamen simuliert.

```console
$ podman container inspect --format '{{.ImageName}}' status-ui
registry.example.net/ops/status-ui:2.4
```

```oca-lab
{
  "id": "lfcs-007-status",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Image-Quelle des Containers prüfen",
  "prompt": "Schreibgeschützte Terminalsimulation für Podman 5.4.2.",
  "promptText": "[learner@status ~]$",
  "hostTitle": "learner@status:~",
  "envBadge": "Simulation",
  "welcome": "Schreibgeschützte Terminalsimulation für Podman 5.4.2.",
  "tasks": [
    {
      "id": "inspect-image",
      "prompt": "status-ui inspizieren und nur den Image-Namen ausgeben.",
      "hint": "podman container inspect mit --format und dem oben gezeigten Feld ImageName verwenden.",
      "accept": [
        "^podman\\s+container\\s+inspect\\s+--format\\s+(?:'\\{\\{\\.ImageName\\}\\}'|\\\"\\{\\{\\.ImageName\\}\\}\\\")\\s+status-ui$"
      ]
    }
  ],
  "commands": {
    "podman container inspect --format {{.ImageName}} status-ui": "registry.example.net/ops/status-ui:2.4"
  }
}
```

## Host-Pfade, Labels und Port-Bindung

- **Persistente Daten ausschließlich in die Containerebene schreiben.** Beim Entfernen oder Neuerstellen des Containers wird diese Ebene verworfen. Binden Sie für den Status ein benanntes Volume oder ein gezielt eingerichtetes Host-Verzeichnis ein.
- **Gewohnheitsmäßig einen Port auf allen Schnittstellen veröffentlichen.** Binden Sie ihn an die erforderliche Adresse und prüfen Sie die Firewall-Richtlinien. Ein lokaler Reverse-Proxy benötigt oft nur Zugriff über Loopback.
- **`--privileged` verwenden, um ein Dateiberechtigungsproblem zu lösen.** Prüfen Sie zuerst UID-Zuordnung, Pfadberechtigungen und SELinux-Kennzeichnungen. Weitreichende Berechtigungsänderungen vergrößern die Folgen einer Containerkompromittierung.
- **Eine rootless Engine als vollständige Sicherheitsgrenze betrachten.** Prüfen Sie Host-Pfade, Geheimnisse, Fähigkeiten, Netzwerkzugriff und die gemeinsame Nutzung des Kernels, auch wenn der Prozess als nicht privilegierter Benutzer läuft.
- **Annehmen, dass sich Image-Tags nie ändern.** Halten Sie die ausgewählte Version oder den Digest fest und prüfen Sie die Herkunft des Images vor einer Aktualisierung erneut.
- **Einen alten Container löschen, bevor seine Konfiguration dokumentiert ist.** Prüfen Sie die Einstellungen und bewahren Sie das Image sowie die Startkonfiguration auf, die für die Wiederherstellung benötigt werden.

:::exam-lens Image, Container und dauerhafte Daten
- Ein Image von einem Container unterscheiden und ermitteln, welche Daten nach dem Entfernen eines Containers erhalten bleiben.
- Zwischen benannten Volumes und Bind-Mounts anhand der Anforderungen an Eigentümerschaft und Hostverwaltung wählen.
- Containerstatus, Protokolle, Ports und Konfiguration prüfen, um die Ursache eines Startfehlers zu finden.
- Die Angriffsfläche durch geringstmögliche Berechtigungen sowie eine Begrenzung veröffentlichter Ports und Host-Mounts reduzieren.
- Eine Aktualisierung und einen Rollback beschreiben, bei denen die Anwendungsdaten erhalten bleiben und das Image gewechselt wird.
:::

## Statusdienst und Speicher prüfen

- Container isolieren Prozesse und Dateisysteme, verwenden aber gemeinsam den Host-Kernel.
- Ein benanntes Volume oder ein Bind-Mount erhält Daten über die beschreibbare Containerebene hinaus.
- Rootless Betrieb und geringstmögliche Berechtigungen reduzieren Risiken, ersetzen aber keine Prüfung der Konfiguration.
- Veröffentlichen Sie nur den erforderlichen Host-Port und beschränken Sie beschreibbare Host-Pfade.
- Prüfen Sie nach jeder Änderung am Lebenszyklus Protokolle, Inspektionsausgabe, Zustand und persistenten Speicher.
