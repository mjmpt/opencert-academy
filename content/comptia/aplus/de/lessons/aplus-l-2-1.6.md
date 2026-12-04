---
id: aplus-l-2-1.6
exam: aplus
lang: de
title: "Windows-Client-Netzwerke: Domänen, Freigaben, Netzlaufwerke, VPN und Proxy"
summary: "So binden Sie einen Windows-PC in eine Domäne oder Arbeitsgruppe ein, geben Ordner und Drucker frei, verbinden Netzlaufwerke, konfigurieren statische IP und DNS, richten VPN und Proxy ein und wählen das passende Netzwerkprofil sowie Firewalleinstellungen."
---

## Szenario

Eine Zahnarztpraxis eröffnet einen neuen Standort mit acht PCs. Jeder PC muss der Unternehmensdomäne beitreten, das freigegebene Laufwerk „Patients“ als P: einbinden, die statischen DNS-Server des Standorts verwenden und beim Arbeiten im Homeoffice eine VPN-Verbindung zur Zentrale aufbauen können. Ein PC am Empfang muss außerdem einen Etikettendrucker für zwei weitere PCs freigeben. Beim ersten Test findet ein PC die Domäne nicht und ein anderer meldet „Auf \\fs01\patients konnte nicht zugegriffen werden“. Diese Lektion behandelt die clientseitigen Netzwerkeinstellungen hinter diesen Aufgaben.

## Was Sie wissen müssen

### Arbeitsgruppen und Domänen

- Eine **Arbeitsgruppe** (Workgroup) ist eine Peer-to-Peer-Gruppe von PCs mit jeweils eigenen lokalen Benutzerkonten. Für sehr kleine Büros ausreichend, im größeren Umfang aber schwer zu verwalten.
- Eine **Domäne** nutzt ein zentrales Verzeichnis wie **Active Directory Domain Services**, um Benutzende, Computer und Richtlinien zu verwalten. Benutzende melden sich an jedem eingebundenen PC mit Domänenkonten an, und Gruppenrichtlinien verteilen Einstellungen zentral. Der Beitritt erfordert Windows Pro oder höher, einen DNS-Server, der die Domänencontroller auflösen kann, sowie ein Konto mit der Berechtigung, Computer in die Domäne aufzunehmen.
- Cloud-verwaltete Geräte können stattdessen mit **Microsoft Entra ID** verbunden und per MDM verwaltet werden.

### Freigegebene Ressourcen

- **Dateifreigaben** nutzen SMB. Geben Sie einen Ordner über **Eigenschaften > Freigabe > Erweiterte Freigabe** frei, legen Sie Freigabeberechtigungen fest und setzen Sie die NTFS-Berechtigungen auf der Registerkarte Sicherheit. Der effektive Zugriff entspricht der strengeren der beiden Berechtigungen.
- **Administrative Freigaben** wie `C$` und `ADMIN$` existieren standardmäßig für Administratorinnen und Administratoren.
- **Druckerfreigabe**: Geben Sie den Drucker in den Druckereigenschaften frei, damit andere sich mit `\\pcname\printer` verbinden können.
- **Netzlaufwerke** weisen einer Freigabe einen Laufwerksbuchstaben zu: `net use P: \\fs01\patients /persistent:yes`, **Netzlaufwerk verbinden** im Datei-Explorer oder Laufwerkszuordnungen per Gruppenrichtlinie.

### IP-Einstellungen

Clients nutzen normalerweise DHCP. Für Server, Drucker oder Sonderfälle richten Sie eine statische IP unter **Einstellungen > Netzwerk und Internet > Ethernet > IP-Zuweisung > Bearbeiten** oder in den Adaptereigenschaften von `ncpa.cpl` ein: IP-Adresse, Subnetzmaske (Präfixlänge), Standardgateway und DNS-Server. In Domänen müssen Clients interne DNS-Server nutzen, die die Domäne kennen, und keinen öffentlichen DNS-Dienst.

### Netzwerkprofile

Windows weist jedem Netzwerk ein Profil zu:

- **Öffentlich**: für nicht vertrauenswürdige Netzwerke; Netzwerkerkennung und Freigaben sind aus, strengere Firewallregeln gelten.
- **Privat**: für vertrauenswürdige Heim- oder Büronetzwerke; Erkennung kann aktiviert sein.
- **Domäne**: wird automatisch erkannt, sobald ein Domänencontroller erreichbar ist.

Ein fälschlich auf Öffentlich eingestelltes Profil blockiert Datei- und Druckerfreigaben im Büronetzwerk.

### VPN, Proxy und getaktete Verbindungen

- **VPN**: Fügen Sie eine Verbindung unter **Einstellungen > Netzwerk und Internet > VPN** (integrierter Client) hinzu oder installieren Sie den Client des Herstellers. Zu den Einstellungen zählen Serveradresse, Typ (IKEv2, SSTP, L2TP/IPsec oder herstellerspezifisch) und Authentifizierung (Zertifikat, Benutzername und Passwort, MFA).
- **Proxy**: wird unter **Einstellungen > Netzwerk und Internet > Proxy** eingerichtet, entweder automatisch (Skript oder Erkennung) oder manuell (Adresse und Port inklusive Ausnahmen).
- **Getaktete Verbindung**: begrenzt die Hintergrunddatennutzung über Mobilfunk- oder Hotspot-Verbindungen.

### Firewall

Die Windows Defender Firewall verfügt über getrennte Einstellungen pro Profil. Lassen Sie eine App unter **Windows-Sicherheit > Firewall & Netzwerkschutz > Zugriff von App durch Firewall zulassen** zu oder erstellen Sie detaillierte Regeln in der **Windows Defender Firewall mit erweiterter Sicherheit** (`wf.msc`).

### NTFS- und Freigabeberechtigungen im Zusammenspiel

Freigabeberechtigungen greifen nur, wenn auf den Ordner über das Netzwerk zugegriffen wird; NTFS-Berechtigungen gelten sowohl lokal als auch über das Netzwerk. Freigabeberechtigungen sind einfach aufgebaut: Lesen, Ändern und Vollzugriff. NTFS-Berechtigungen sind feiner abgestuft: Lesen, Lesen, Ausführen, Ordnerinhalt anzeigen, Schreiben, Ändern und Vollzugriff sowie spezielle Berechtigungen. Ein gängiges, gut verwaltbares Konzept gibt der Freigabe „Vollzugriff“ oder „Ändern“ für authentifizierte Benutzende und steuert den eigentlichen Zugriff über NTFS-Gruppen, sodass die Berechtigungsverwaltung an einer einzigen Stelle erfolgt. Berechtigungen werden standardmäßig von übergeordneten Ordnern vererbt; das Unterbrechen der Vererbung in vielen Unterordnern erschwert die Prüfung erheblich. Weisen Sie Berechtigungen Gruppen und nicht einzelnen Personen zu, damit eine neue Kraft lediglich eine Gruppenmitgliedschaft benötigt. Meldet eine Person „Zugriff verweigert“, prüfen Sie den effektiven Zugriff auf der Registerkarte **Sicherheit > Erweitert > Effektiver Zugriff**, die das Gesamtergebnis aller Gruppen anzeigt.

## So funktioniert es in der Praxis

**PC findet die Domäne nicht.**

```text
C:\> ipconfig /all
   DNS Servers . . . . . . . . . . . : 8.8.8.8
C:\> nslookup dental.local
*** can't find dental.local: Non-existent domain
```

Öffentliches DNS kann die interne Domäne nicht auflösen. Setzen Sie DNS auf die DNS-Server des Standorts (oder korrigieren Sie die DHCP-Option) und führen Sie dann den Beitritt durch:

```text
PS> Set-DnsClientServerAddress -InterfaceAlias "Ethernet" -ServerAddresses 10.30.0.10,10.30.0.11
PS> Add-Computer -DomainName dental.local -Credential dental\it.join -Restart
```

**„Auf \\fs01\patients konnte nicht zugegriffen werden“.**

```text
C:\> ping fs01           -> replies
PS> Test-NetConnection fs01 -Port 445   -> TcpTestSucceeded : True
C:\> net use P: \\fs01\patients
System error 5 has occurred. Access is denied.
```

Der Netzwerkpfad funktioniert, der Zugriff wird aber verweigert. Die betroffene Person ist nicht Mitglied der Gruppe „Patients-RW“. Fügen Sie sie hinzu, melden Sie sich ab und wieder an, um die Gruppenmitgliedschaft zu aktualisieren, und verbinden Sie das Netzlaufwerk erneut.

**Freigabe des Etikettendruckers am Empfang.** Druckereigenschaften > Freigabe > Freigeben als „Labels“. Stellen Sie das Netzwerkprofil auf Privat oder Domäne, bestätigen Sie, dass „Datei- und Druckerfreigabe“ in der Firewall zugelassen ist, und verbinden Sie sich von den anderen PCs aus mit `\\reception01\Labels`. Eine bessere langfristige Lösung besteht darin, den Drucker direkt ins Netzwerk zu hängen oder an einen Printserver anzuschließen, damit er nicht von einem einzelnen PC abhängt.

### Netzwerkprofil prüfen

```text
PS> Get-NetConnectionProfile
Name             : dental.local
NetworkCategory  : DomainAuthenticated
```

Zeigt es im Büronetzwerk Öffentlich an, kann der PC keinen Domänencontroller erreichen oder das Netzwerk wurde falsch eingestuft. Beheben Sie zuerst DNS und Konnektivität; bei Nicht-Domänennetzwerken ändern Sie das Profil in den Einstellungen.

Halten Sie für jeden PC Beitrittsdatum, IP-Einstellungen und verbundene Netzlaufwerke in der Standortdokumentation fest.

## Häufige Fehler

- **Öffentliches DNS auf Domänen-Clients.** Domänenbeitritt und Anmeldung schlagen fehl; verwenden Sie internes DNS.
- **Öffentliches Netzwerkprofil im Büro.** Freigaben und Netzwerkerkennung funktionieren nicht mehr.
- **Abweichende Freigabe- und NTFS-Berechtigungen.** Benutzende erhalten weniger Zugriffsrechte als erwartet.
- **Laufwerke mit gespeicherten Anmeldedaten eines anderen Kontos verbinden.** Bereinigen Sie Verbindungen mit `net use * /delete` und verbinden Sie erneut.
- **Drucker von einem Benutzer-PC aus freigeben.** Der Drucker geht offline, sobald dieser PC in den Energiesparmodus wechselt.

## Prüfungsschwerpunkt

- Nehmen Sie einen PC in eine Domäne oder Arbeitsgruppe auf und kennen Sie die Voraussetzungen.
- Geben Sie Dateien und Drucker frei und verbinden Sie Netzlaufwerke.
- Konfigurieren Sie IP-Adressierung, DNS, Standardgateways, Netzwerkprofile, Proxy, VPN und getaktete Verbindungen.
- Lassen Sie Anwendungen durch die Windows-Firewall zu.

## Zusammenfassung

- Domänen zentralisieren Konten und Richtlinien; Arbeitsgruppen nicht.
- Domänen-Clients müssen internes DNS verwenden.
- Der effektive Freigabezugriff ergibt sich aus der strengeren der Freigabe- und NTFS-Berechtigungen.
- Das Netzwerkprofil (Öffentlich, Privat, Domäne) bestimmt Firewall- und Freigabeverhalten.
- Richten Sie VPN und Proxy in den Einstellungen oder über Hersteller-Clients ein.
