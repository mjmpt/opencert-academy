---
id: aplus-l-2-1.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.6]
lang: de
title: "Windows-Client-Netzwerke: Domänen, Freigaben, Netzlaufwerke, VPN und Proxy"
summary: "So binden Sie einen Windows-PC in eine Domäne oder Arbeitsgruppe ein, geben Ordner und Drucker frei, verbinden Netzlaufwerke, konfigurieren statische IP und DNS, richten VPN und Proxy ein und wählen das passende Netzwerkprofil sowie Firewalleinstellungen."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/identity/ad-ds/get-started/virtual-dc/active-directory-domain-services-overview
    title: "Active Directory Domain Services overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["active directory"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/file-server/file-server-smb-overview
    title: "SMB overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smb"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/network-security/windows-firewall/
    title: "Windows Firewall overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Zahnarztpraxis eröffnet einen neuen Standort mit acht PCs. Jeder PC muss der Unternehmensdomäne beitreten, das freigegebene Laufwerk „Patients“ als P: einbinden, die statischen DNS-Server des Standorts verwenden und beim Arbeiten im Homeoffice eine VPN-Verbindung zur Zentrale aufbauen können. Ein PC am Empfang muss außerdem einen Etikettendrucker für zwei weitere PCs freigeben. Beim ersten Test findet ein PC die Domäne nicht und ein anderer meldet „Auf \\fs01\patients konnte nicht zugegriffen werden“. Diese Lektion behandelt die clientseitigen Netzwerkeinstellungen hinter diesen Aufgaben.
:::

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

### Berechtigungen gezielt nachweisen

Wenn Zugriff verweigert wird, erfassen Sie den angemeldeten Benutzer, den vollständigen UNC-Pfad und die genaue Meldung. Prüfen Sie zuerst, ob der gewünschte Pfad erreichbar ist und ob der Benutzer tatsächlich mit der erwarteten Identität arbeitet. Ein erreichbarer SMB-Port grenzt die Untersuchung ein, ersetzt aber keine Prüfung der Berechtigungen. Vergleichen Sie die Mitgliedschaft der vorgesehenen Gruppe mit Freigabe- und NTFS-Rechten und verwenden Sie bei Bedarf die Anzeige „Effektiver Zugriff“.

Ändern Sie die Rechte nicht pauschal für alle Mitarbeitenden. Gewähren Sie der passenden Gruppe nur den Zugriff, den der Arbeitsablauf benötigt, und prüfen Sie anschließend mit dem betroffenen Konto. Eine zusätzliche Anmeldung kann nötig sein, bevor eine neue Gruppenmitgliedschaft in der Sitzung wirksam wird. Notieren Sie die Änderung und den Test, damit eine spätere Prüfung die beabsichtigte Freigabe von einer zufälligen Berechtigung unterscheiden kann.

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

```oca-lab
{
  "id": "aplus-l-2-1-6-network-triage",
  "type": "branch",
  "title": "Netzwerkverbindungen anhand von Belegen eingrenzen",
  "prompt": "Untersuchen Sie zwei Tickets nacheinander und wählen Sie jeweils den nächsten Schritt, der zu den Belegen passt.",
  "start": "domain",
  "nodes": {
    "domain": {
      "prompt": "Ein PC kann der Domäne nicht beitreten. `ipconfig /all` zeigt `8.8.8.8` als DNS-Server, und `nslookup dental.local` meldet `Non-existent domain`. Was prüfen Sie zuerst?",
      "choices": [
        {
          "label": "DHCP-Optionen oder Adaptereinstellungen prüfen, den genehmigten internen DNS-Server der Niederlassung setzen und die Namensauflösung erneut testen.",
          "next": "share",
          "verdict": "best",
          "outcome": "Den DNS-Pfad für die Domäne korrigieren",
          "explain": "Ein öffentlicher DNS-Server kann Namen im Internet auflösen, kennt aber möglicherweise die interne Domäne nicht. Prüfen Sie den internen DNS-Zugriff, bevor Sie den Domänenbeitritt versuchen."
        },
        {
          "label": "Den Domänenbeitritt wiederholt versuchen und in der Firewall alle eingehenden Verbindungen zulassen.",
          "verdict": "avoid",
          "outcome": "Breite Änderungen ohne Ursachentrennung",
          "explain": "Die Belege zeigen eine fehlgeschlagene Namensauflösung. Das Zulassen aller eingehenden Verbindungen ist unnötig und erweitert den Zugriff gefährlich. Korrigieren Sie zuerst den internen DNS-Pfad."
        }
      ]
    },
    "share": {
      "prompt": "`fs01` wird aufgelöst, und `Test-NetConnection fs01 -Port 445` meldet `TcpTestSucceeded : True`. `net use P: \\\\fs01\\patients` gibt jedoch `System error 5: Access is denied` zurück. Was prüfen Sie als Nächstes?",
      "choices": [
        {
          "label": "Genehmigtes Benutzerkonto und Gruppenmitgliedschaft prüfen sowie den effektiven Zugriff aus Freigabe- und NTFS-Berechtigungen ermitteln.",
          "verdict": "best",
          "outcome": "Berechtigungen statt Erreichbarkeit untersuchen",
          "explain": "Namensauflösung und Erreichbarkeit des SMB-Ports sind bestätigt. Die Ablehnung spricht für die Prüfung von Konto oder Berechtigungen. Ändern Sie nur die Freigabe, die für die Aufgabe erforderlich ist, und testen Sie mit demselben Konto erneut."
        },
        {
          "label": "Die Firewall deaktivieren, damit Freigaben aus allen Subnetzen erreichbar sind.",
          "verdict": "avoid",
          "outcome": "Sicherheitskontrollen ohne Beleg ausschalten",
          "explain": "Der SMB-Port ist erreichbar. Das Deaktivieren der Firewall ist daher nicht belegt und zu weitreichend. Prüfen Sie Freigabe- und NTFS-Berechtigungen."
        }
      ]
    }
  },
  "trademark": "Illustrative Netzwerk-Fehlerdiagnose. Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist nicht mit Microsoft verbunden und wird von Microsoft nicht unterstützt."
}
```

:::warning Häufige Fehler
- **Öffentliches DNS auf Domänen-Clients.** Domänenbeitritt und Anmeldung schlagen fehl; verwenden Sie internes DNS.
- **Öffentliches Netzwerkprofil im Büro.** Freigaben und Netzwerkerkennung funktionieren nicht mehr.
- **Abweichende Freigabe- und NTFS-Berechtigungen.** Benutzende erhalten weniger Zugriffsrechte als erwartet.
- **Laufwerke mit gespeicherten Anmeldedaten eines anderen Kontos verbinden.** Bereinigen Sie Verbindungen mit `net use * /delete` und verbinden Sie erneut.
- **Drucker von einem Benutzer-PC aus freigeben.** Der Drucker geht offline, sobald dieser PC in den Energiesparmodus wechselt.
:::

:::predict Der PC löst `fs01` auf und `Test-NetConnection fs01 -Port 445` meldet `TcpTestSucceeded : True`. Beim Verbinden von `\\fs01\patients` erscheint `Systemfehler 5: Zugriff verweigert`. Sollten Sie DNS ändern oder Port 445 in der Firewall öffnen?
Nein. Die Namensauflösung funktioniert und der SMB-Port ist erreichbar. Prüfen Sie das genehmigte Konto der Person, ihre Gruppenmitgliedschaft sowie Freigabe- und NTFS-Berechtigungen. Korrigieren Sie nur die Berechtigung, die den vorgesehenen Zugriff blockiert, und testen Sie die Freigabe erneut mit diesem Konto. Die Belege rechtfertigen keine umfassendere Firewalländerung.
:::

:::exam-lens Prüfungsschwerpunkt
- Nehmen Sie einen PC in eine Domäne oder Arbeitsgruppe auf und kennen Sie die Voraussetzungen.
- Geben Sie Dateien und Drucker frei und verbinden Sie Netzlaufwerke.
- Konfigurieren Sie IP-Adressierung, DNS, Standardgateways, Netzwerkprofile, Proxy, VPN und getaktete Verbindungen.
- Lassen Sie Anwendungen durch die Windows-Firewall zu.
:::

## Zusammenfassung

- Domänen zentralisieren Konten und Richtlinien; Arbeitsgruppen nicht.
- Domänen-Clients müssen internes DNS verwenden.
- Der effektive Freigabezugriff ergibt sich aus der strengeren der Freigabe- und NTFS-Berechtigungen.
- Das Netzwerkprofil (Öffentlich, Privat, Domäne) bestimmt Firewall- und Freigabeverhalten.
- Richten Sie VPN und Proxy in den Einstellungen oder über Hersteller-Clients ein.
