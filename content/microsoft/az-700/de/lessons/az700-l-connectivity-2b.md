---
id: az700-l-connectivity-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: de
title: Punkt-zu-Standort-Authentifizierung und Clients konfigurieren
summary: Punkt-zu-Standort-Identitätsmethoden und Clientprofile konfigurieren und anschließend Authentifizierungs-, Routing-, DNS- und plattformspezifische
  Fehler diagnostizieren.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Configure RADIUS authentication Configure authentication by using Microsoft Entra ID
  - Implement a VPN client configuration file
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - Install the client certificate on each connecting client computer
  - A P2S connection is established by starting it from the client computer
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-entra-gateway
  title: Configure Microsoft Entra authentication for P2S VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - using the new Microsoft-registered Azure VPN Client App ID
  - Configure P2S VPN gateway for Microsoft Entra ID authentication
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Team für Gesundheitsanalysen erweitert den Remotezugriff von einem kleinen Windows-Pilot auf Windows- und macOS-Geräte. Die Sicherheitsarchitektur sieht eine Anmeldung über Microsoft Entra vor, während eine Gruppe von Auftragnehmern weiterhin einen RADIUS-Dienst zur Authentifizierung nutzt. Das aktuelle Gatewayprofil wurde erstellt, bevor der neue Clientadresspool und die DNS-Einstellungen genehmigt wurden. Sie müssen den Authentifizierungspfad konfigurieren, ein korrektes Clientpaket bereitstellen und Benutzerberichte untersuchen, ohne die Zugriffskontrollen zu schwächen.
:::

## Was Sie wissen müssen

### Für die Microsoft Entra ID-Authentifizierung gelten bestimmte Voraussetzungen

Die Microsoft Entra ID-Authentifizierung für Azure VPN Gateway wird nur mit dokumentierten Kombinationen aus Gatewaykonfiguration, Tunneltyp und VPN-Client unterstützt. Prüfen Sie die aktuelle Microsoft Learn-Anleitung auf Anforderungen an Mandant, Gateway und Client. Der Administrator konfiguriert die entsprechenden Mandanten- und Zielgruppenwerte, aktiviert den unterstützten P2S-Tunnel und lädt ein Profil herunter, das für diese Konfiguration vorgesehen ist. Ein allgemeines OpenVPN-Profil enthält möglicherweise nicht die für die Anmeldung erforderlichen Entra-spezifischen Einstellungen.

Die Identitätskonfiguration sollte dem Prinzip der geringsten Berechtigungen folgen. Weisen Sie nur Gruppen Zugriff zu, die eine Remoteverbindung benötigen, und überprüfen Sie die Mitgliedschaft regelmäßig. Die Authentifizierung bestätigt die Identität des Benutzers. Sie gewährt nicht automatisch Zugriff auf jede Anwendung oder jedes Subnetz. Beschränken Sie mit Netzwerksteuerungen und Anwendungsautorisierung, auf welche Ressourcen ein authentifizierter Client zugreifen kann. Stellen Sie dem Betriebsteam Anmeldefehler und VPN-Verbindungsereignisse zur Verfügung und vermeiden Sie zugleich die Erfassung unnötiger personenbezogener Daten.

Auf eine erfolgreiche Browseranmeldung kann trotzdem ein Fehler beim Clienttunnel folgen. Prüfen Sie, ob die installierte Version von Azure VPN Client das generierte Profil unterstützt und ob das Profil korrekt importiert wurde. Überprüfen Sie die Mandantenauswahl, die Berechtigung des Kontos und alle dokumentierten Schritte zur Clientregistrierung. Vergleichen Sie die Konfiguration eines betroffenen Benutzers mit der eines verwalteten Geräts, das bekanntermaßen funktioniert. Kopieren Sie jedoch keine Authentifizierungstoken oder benutzerspezifischen Geheimnisse zwischen Endgeräten.

### RADIUS delegiert die Entscheidung

Bei RADIUS sendet Azure VPN Gateway Authentifizierungsanforderungen an den konfigurierten RADIUS-Server. Das Gateway benötigt Netzwerkzugriff auf den Server und eine passende Konfiguration, einschließlich des gemeinsamen Geheimnisses. Der RADIUS-Dienst muss den Benutzer erkennen, der die Verbindung herstellt, und eine Zulassung oder Ablehnung zurückgeben. Prüfen Sie Serverprotokolle und Gatewaydiagnosen gemeinsam, um die Fehlerursache einzugrenzen. Ein Timeout deutet auf ein Erreichbarkeits-, Firewall- oder Dienstverfügbarkeitsproblem hin. Eine ausdrückliche Ablehnung weist eher auf eine Benutzerrichtlinie oder Anmeldeinformationen hin.

Planen Sie die Verfügbarkeit von RADIUS. Verwenden Sie, sofern zutreffend, die unterstützte Konfiguration mit primärem und sekundärem Server, überprüfen Sie Routen und Sicherheitsregeln vom Gatewaysubnetz aus und testen Sie das Failover. Rotieren Sie das gemeinsame Geheimnis sicher auf beiden Seiten. Fügen Sie es weder einem in die Quellcodeverwaltung übernommenen Skript hinzu noch fügen Sie es in ein Ticket ein. Wenn die Organisation den RADIUS-Pfad nicht zuverlässig betreiben kann, sollten Sie eine Authentifizierungsmethode bevorzugen, die dieselben Anforderungen mit weniger Abhängigkeiten erfüllt.

### Zertifikatsauthentifizierung und Clientanforderungen

Die Zertifikatsauthentifizierung setzt eine gültige Zertifikatskette vom Clientzertifikat bis zur für das VPN-Gateway konfigurierten vertrauenswürdigen Stammzertifizierungsstelle voraus. Stellen Sie sicher, dass das Zertifikat noch gültig ist, für den erforderlichen Authentifizierungszweck vorgesehen und mit seinem privaten Schlüssel auf dem Gerät installiert ist, das die Verbindung herstellt. Ein Zertifikat, das nur im Benutzerspeicher installiert ist, ist möglicherweise für einen Client nicht sichtbar, der ein Computerkontozertifikat erwartet, oder umgekehrt. Befolgen Sie das plattformspezifische Importverfahren.

Widerruf und Erneuerung müssen geplant werden. Ein verlorener Laptop sollte nicht allein deshalb weiterhin Zugriff haben, weil eine Profildatei aus einem Portal entfernt wurde. Verwenden Sie den Zertifikatslebenszyklusprozess der Organisation, und überprüfen Sie, wie die ausgewählte Azure-Konfiguration mit widerrufenen oder abgelaufenen Zertifikaten umgeht. Wenn mehrere vertrauenswürdige Stammzertifizierungsstellen konfiguriert sind, verfolgen Sie, welche Clientgruppen von welcher Stelle abhängen, damit deren Außerbetriebnahme Benutzer nicht unerwartet trennt.

### Clientprofil konfigurieren und verteilen

Das Profilpaket ist Teil der Produktionskonfiguration. Es gibt das Gateway und das Verbindungsverhalten an und kann protokollspezifische Einstellungen enthalten. Erstellen Sie nach relevanten Gatewayänderungen ein neues Profil und verteilen Sie es über verwaltete Endgeräte. Benutzer sollten keine beliebigen Profile von einem Netzlaufwerk oder einem Link abrufen, der ohne Prüfung ersetzt werden kann.

Betriebssysteme unterscheiden sich hinsichtlich unterstützter Protokolle, Zertifikatspeicher und Schritten zum Profilimport. Halten Sie für jede Plattform separate, getestete Anleitungen bereit. Verwenden Sie für OpenVPN die Clientanwendung, die Microsoft für den ausgewählten Authentifizierungsmodus dokumentiert. Überprüfen Sie für IKEv2 oder SSTP die Plattformunterstützung und die erforderliche Konfiguration des integrierten Clients. Halten Sie Clientversionen gemäß den Endgeräterichtlinien aktuell und testen Sie Upgrades in einem Pilotring.

Wenn vollständiges Tunneling erforderlich ist, leiten Sie den Internetdatenverkehr der Clients über Azure und berücksichtigen Sie Firewallüberprüfung, ausgehende Konnektivität und Kapazität. Bei Split Tunneling leiten Sie nur genehmigte private Präfixe über das VPN und dokumentieren, dass gewöhnlicher Internetdatenverkehr lokal ins Internet gelangt. Das DNS-Verhalten muss zur Routingentscheidung passen. Ein Resolver, der über den aktiven Tunnel nicht erreichbar ist, kann keine privaten Namen auflösen. Testen Sie sowohl einen privaten als auch einen externen Namen, um den vorgesehenen Pfad zu bestätigen.

### Fehler anhand von Belegen diagnostizieren

Erfassen Sie die Identitätskategorie des Benutzers, Betriebssystem und Version des Clients, Profilversion, Verbindungszeitpunkt, zugewiesene Client-IP-Adresse, Authentifizierungsmethode und relevanten Fehlertext. Fordern Sie Benutzer nicht auf, private Schlüssel, Kennwörter oder Tokeninhalte zu senden. Vergleichen Sie das Ereignis mit den Gatewaydiagnosen und bei RADIUS mit dem zugehörigen Anforderungsdatensatz des Servers.

Untersuchen Sie einen Authentifizierungsfehler auf der Identitäts-, Zertifikats- oder RADIUS-Ebene. Bei einem Fehler bei der Tunnelaushandlung müssen Sie Protokollunterstützung, Profilkonfiguration und Gatewayeinstellungen überprüfen. Kann ein verbundener Client ein Subnetz nicht erreichen, müssen Routen, NSG, Firewall und Rückweg untersucht werden. Bei einem Fehler beim Auflösen privater Namen müssen Sie DNS-Server und Suffixe überprüfen. Diese Reihenfolge verhindert, dass Sie ein funktionierendes Clientprofil ersetzen, um eine nicht damit zusammenhängende Anwendungsregel zu beheben.

## So funktioniert es in der Praxis

Das Team teilt die Benutzer in zwei Gruppen auf. Mitarbeiter verwenden die Microsoft Entra-Authentifizierung mit der unterstützten OpenVPN-Clientkonfiguration. Auftragnehmer verwenden weiterhin RADIUS, solange ihr Vertrag aktiv ist. Das Team bestätigt, dass die Gateway-SKU und die P2S-Einstellungen die erforderlichen Konfigurationen unterstützen, und dokumentiert anschließend, welches Profilpaket zu welcher Gruppe gehört. Es überprüft, dass der Adresspool eindeutig ist und dass Remotepräfixe und DNS-Resolveradressen von den Clients erreichbar sind.

Der Betreiber konfiguriert die P2S-Authentifizierungseinstellungen im Blatt des Gateways für virtuelle Netzwerke, speichert die Konfiguration und ruft das passende Clientpaket ab. Der genaue Wortlaut der Benutzeroberfläche und die Anordnung der Downloads können sich durch Produktupdates ändern. Daher verweist das Änderungsverfahren auf die aktuellen Microsoft-Artikel zur Entra-P2S-Konfiguration und Clientkonfiguration. Das Paket wird gescannt, versioniert und über die Endgeräteverwaltung einer kleinen Pilotgruppe zugewiesen.

Der Pilotlauf erfasst einen minimalen Diagnosedatensatz:

```text
Benutzergruppe: Beschäftigte
Client: Azure VPN Client, verwaltetes Windows-Gerät
Profilversion: p2s-2026-12-12.2
Authentifizierung: Microsoft Entra ID
Zugewiesene Clientadresse: 172.30.240.18
Tunnel: verbunden
Private DNS-Abfrage: erfolgreich
TCP-Test der Anwendung: erfolgreich
```

Beim Auftragnehmertest überprüft der Betriebsingenieur, ob das Gateway den RADIUS-Server erreichen kann und ob der Server die Anforderung protokolliert. Das Testkonto ist ausschließlich für die Auftragnehmergruppe autorisiert. Im Rahmen einer kontrollierten Wartungsaufgabe rotiert das Team ein gemeinsames Testgeheimnis und bestätigt vor Abschluss der Änderung, dass beide Endpunkte den neuen Wert akzeptieren.

Die Supportanleitung ordnet Fehler nach der beobachtbaren Phase. Kann sich der Benutzer nicht anmelden, überprüfen Sie die Gruppenzuweisung und die dokumentierte Einrichtung von Mandant und Client. Funktioniert die Anmeldung, aber es wird kein Tunnel aufgebaut, vergleichen Sie Protokoll, Clientversion und Profil. Wird der Tunnel aufgebaut, aber private Ressourcen sind nicht erreichbar, untersuchen Sie Routen und Sicherheitskontrollen. Schlagen private Namensauflösungen fehl, testen Sie die konfigurierte DNS-Serveradresse und prüfen Sie, ob deren Route durch das VPN führt. Schlägt nur eine Plattform fehl, vergleichen Sie deren unterstützte Protokolle und Zertifikatspeicher mit den offiziellen Anforderungen.

Ändert sich der Gatewayadresspool oder der DNS-Server, erstellt der Administrator eine neue Profilversion, testet sie auf jeder Clientplattform und stellt sie im Pilotring bereit. Der breite Rollout erfolgt erst, wenn Anmeldung, Tunnelaufbau, privates DNS und Anwendungszugriff funktionieren. Das vorherige Paket bleibt während des genehmigten Übergangszeitraums für ein Rollback verfügbar. Danach wird es zurückgezogen, damit neue Geräte keine veralteten Einstellungen importieren.

### Authentifizierungsmodelle vergleichen

| Methode | Identitätsnachweis | Wichtigste betriebliche Abhängigkeit | Typischer Diagnosebeleg |
| --- | --- | --- | --- |
| Microsoft Entra ID | Benutzeranmeldung mit unterstützter Clientkonfiguration | Mandant, Gruppenzuweisung und kompatibler VPN-Client | Anmeldeprotokoll und Clientprofilversion |
| RADIUS | Authentifizierungsentscheidung des zentralen RADIUS-Dienstes | Erreichbarkeit des Gateways und Zustand des RADIUS-Dienstes | Gatewayereignis und zugehöriger RADIUS-Protokolleintrag |
| Zertifikat | Clientzertifikat mit Zertifikatskette bis zur konfigurierten vertrauenswürdigen Stammzertifizierungsstelle | Ausstellung, Schutz des privaten Schlüssels, Erneuerung und Widerruf | Zertifikatskette, Gültigkeit und Clientzertifikatspeicher |

:::predict Windows- und macOS-Nutzende benötigen Entra-Authentifizierung, während Auftragnehmende weiterhin RADIUS verwenden. Das erzeugte Clientprofil stammt von vor einer genehmigten Änderung an Pool und DNS. Was sollte zuerst korrigiert werden?
Prüfen Sie die Authentifizierungsvoraussetzungen des Gateways und die Unterstützung der Clientplattformen. Erzeugen Sie das Profil mit dem genehmigten Pool und den DNS-Einstellungen neu und verteilen Sie das passende Paket an jede Nutzergruppe. Testen Sie den RADIUS-Pfad für Auftragnehmende weiterhin separat und behalten Sie dessen vorgesehenen Zugriffsbereich bei.
:::
```oca-lab
{
  "id": "az700-connectivity-2b-client-auth-profile",
  "type": "branch",
  "title": "Das passende P2S-Profil für jede Nutzergruppe veröffentlichen",
  "start": "profile",
  "nodes": {
    "profile": {
      "prompt": "Ein Pilot für Windows und macOS benötigt Entra-Authentifizierung, aber das aktuelle Paket stammt von vor einer genehmigten Änderung an Adresspool und DNS. Was sollte das Team zuerst tun?",
      "choices": [
        {
          "label": "Bearbeiten Sie das alte Paket auf jedem Laptop und lassen Sie das Gatewayprofil unverändert.",
          "verdict": "avoid",
          "outcome": "Clientkonfigurationen können vom Gateway und voneinander abweichen.",
          "explain": "Das Profil muss den genehmigten Gatewayeinstellungen entsprechen. Ein einheitlich erzeugtes Paket sorgt dafür, dass Routen und DNS-Konfiguration im Pilotbetrieb übereinstimmen."
        },
        {
          "label": "Prüfen Sie die Voraussetzungen für Gateway und Clients. Erzeugen und testen Sie dann ein neues Entra-Profil mit dem genehmigten Pool und den DNS-Werten.",
          "verdict": "best",
          "outcome": "Das Paket entspricht der aktuellen genehmigten Konfiguration und den geprüften Clientplattformen.",
          "explain": "Ein veraltetes Clientpaket kann überholte Pool- oder DNS-Einstellungen enthalten. Prüfen Sie die Plattformunterstützung und veröffentlichen Sie ein neues Profil, bevor Sie es verteilen.",
          "next": "contractor"
        }
      ]
    },
    "contractor": {
      "prompt": "Auftragnehmende verwenden weiterhin RADIUS. Wie sollte ihr Zugriffsweg während der Entra-Einführung behandelt werden?",
      "choices": [
        {
          "label": "Behalten Sie RADIUS als separat dokumentierten und getesteten Authentifizierungspfad mit dem vorgesehenen Nutzer- und Netzwerkbereich bei.",
          "verdict": "best",
          "outcome": "Die Umstellung der Belegschaft kann fortgesetzt werden, ohne den Zugriff der Auftragnehmenden unbemerkt auszuweiten oder zu unterbrechen.",
          "explain": "Das Szenario erfordert zwei Authentifizierungsgruppen. Prüfen Sie jeden Pfad und legen Sie seinen Zugriffsbereich ausdrücklich fest, statt anzunehmen, dass ein Profil für beide Gruppen passt."
        },
        {
          "label": "Stellen Sie Auftragnehmende auf das Entra-Profil um, ohne ihre Identitätsbereitschaft oder Clientkompatibilität zu prüfen.",
          "verdict": "avoid",
          "outcome": "Auftragnehmende könnten den Zugriff verlieren oder ein Profil erhalten, dessen Authentifizierungsanforderungen sie nicht erfüllen können.",
          "explain": "Authentifizierungsmethode, Bereitschaft der Nutzenden und Clientunterstützung müssen für jede Gruppe vor einer Profiländerung geprüft werden."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Ein Profil für den falschen Authentifizierungsmodus verwenden.** Erstellen und verteilen Sie das Paket, das zum konfigurierten Tunnel und zur Identitätsmethode gehört.
- **Annehmen, dass die Identitätsanmeldung umfassenden Netzwerkzugriff gewährt.** Wenden Sie nach der Authentifizierung Netzwerk- und Anwendungsautorisierung an.
- **Die RADIUS-Erreichbarkeit ignorieren.** Eine korrekte Benutzerrichtlinie hilft nicht, wenn das Gateway den Server nicht kontaktieren kann.
- **Private Zertifikatsschlüssel weitergeben.** Stellen Sie geeignete Anmeldeinformationen für Geräte aus und schützen Sie deren Lebenszyklus.
- **Nur ein Betriebssystem testen.** Überprüfen Sie tatsächliche Clientversionen, Profilimporte und Zertifikatspeicher auf jeder unterstützten Plattform.
- **Verbindungsstatus mit erfolgreichem DNS oder Anwendungszugriff verwechseln.** Testen Sie Resolver, privaten Namen, Route und Anwendungsport als separate Schritte.
:::

:::exam-lens Prüfungsfokus
- Konfigurieren Sie Entra ID, RADIUS oder Zertifikatsauthentifizierung nur mit kompatiblen Anforderungen an Tunnel und Client.
- Bestimmen Sie die Rolle von Mandanteneinstellungen, Benutzerzuweisung, RADIUS-Erreichbarkeit und vertrauenswürdigen Stammzertifizierungsstellen.
- Wählen und verteilen Sie das richtige Clientkonfigurationspaket.
- Beheben Sie Anmelde-, Tunnelaufbau-, Routing-, DNS- und Anwendungszugriffsprobleme als getrennte Phasen.
- Berücksichtigen Sie, dass Anforderungen an Clientbetriebssystem und Clientsoftware die Architektur beeinflussen.
:::

## Zusammenfassung

- Die Wahl der Authentifizierungsmethode führt zu unterschiedlichen Abhängigkeiten bei Identität und Verfügbarkeit.
- Entra ID P2S setzt die dokumentierte Kombination aus Gateway- und Clientkonfiguration voraus.
- RADIUS ist abhängig von der Servererreichbarkeit, übereinstimmenden Einstellungen und einem verfügbaren Dienst.
- Zertifikatszugriff erfordert vertrauenswürdige Stammzertifizierungsstellen, geschützte private Schlüssel und Lebenszyklusverwaltung.
- Clientprofile müssen zum konfigurierten Tunnel passen und auf jeder unterstützten Plattform getestet werden.
- Die Fehlerbehebung sollte bei der Authentifizierung beginnen und dann Tunnel, Route, DNS und Anwendung prüfen.
