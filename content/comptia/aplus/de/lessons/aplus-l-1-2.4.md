---
id: aplus-l-1-2.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.4]
lang: de
title: "Dienste auf vernetzten Hosts: Server, Appliances sowie Legacy- und eingebettete Systeme"
summary: "Was gängige Netzwerkserver leisten (DNS, DHCP, Datei, Druck, E-Mail, Web, AAA, Syslog, Proxy), was Internet-Appliances wie Load Balancer und UTM-Geräte ergänzen und wie Sie mit Legacy-, eingebetteten und IoT-Systemen umgehen."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131 Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1034
    title: "RFC 1034 Domain Names: Concepts and Facilities"
    checked: 2026-11-24
    expect: ["domain"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424 The Syslog Protocol"
    checked: 2026-11-24
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc2865
    title: "RFC 2865 Remote Authentication Dial In User Service (RADIUS)"
    checked: 2026-11-24
    expect: ["radius"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine neue IT-Koordinatorin an einer Schule übernimmt einen kleinen Serverraum und eine Tabelle mit Einträgen wie „DC01, FS01, PRN01, ein Linux-Rechner namens ‚logs‘, ein Proxy, ein Load Balancer für die Website und ein alter PC, der die Schulklingel steuert“. Die Schulleitung möchte wissen, was jedes System tut, welche davon kritisch sind und ob der Klingel-PC mit Windows 7 ein Problem darstellt. Wenn Sie wissen, was jeder Dienst leistet, können Sie ihn sauber dokumentieren, schützen und entstören.
:::

## Was Sie wissen müssen

### Zentrale Netzwerkdienste

- **DNS-Server**: löst Namen in IP-Adressen auf. Internes DNS läuft häufig auf Domaincontrollern, damit Clients Verzeichnisdienste finden.
- **DHCP-Server**: vergibt IP-Adresse, Subnetzmaske, Standardgateway und DNS-Server aus einem **Adressbereich (Scope)**. Er arbeitet mit **Leases**, die Clients erneuern. **Reservierungen** weisen einem Gerät jedes Mal dieselbe Adresse zu.
- **Dateiserver**: stellt freigegebene Ordner mit Berechtigungen bereit, häufig über SMB. **Network-Attached-Storage-Appliances (NAS)** erfüllen dieselbe Aufgabe.
- **Druckserver**: gibt Drucker frei, hält Treiber vor und verwaltet Druckwarteschlangen.
- **Mailserver**: sendet und empfängt E-Mails (SMTP) und speichert Postfächer (IMAP oder herstellerspezifische Protokolle). Viele Organisationen nutzen inzwischen Cloud-Mail.
- **Webserver**: stellt Websites und Webanwendungen über HTTP und HTTPS bereit.
- **Verzeichnisserver**: verwaltet Benutzer, Gruppen und Computer, etwa Active-Directory-Domaincontroller, die per LDAP und Kerberos abgefragt werden.
- **AAA-Server**: **Authentifizierung, Autorisierung und Accounting** für den Netzwerkzugriff, typischerweise **RADIUS** oder **TACACS+**, genutzt für WLAN (WPA2/WPA3-Enterprise), VPNs und Anmeldungen an Netzwerkgeräten.
- **Syslog-Server**: sammelt Protokolle von Netzwerkgeräten und Servern an einem zentralen Ort. Diese Logs speisen ein **SIEM** zur Korrelation und Alarmierung.
- **Datenbankserver**: speichert Daten für Anwendungen.
- **Zeitserver (NTP)**: hält Systemuhren synchron, was für Kerberos-Anmeldungen und die Log-Korrelation entscheidend ist.

### Internet-Appliances

- **Spam-Gateway**: filtert E-Mails, bevor sie die Postfächer erreichen.
- **Unified Threat Management (UTM)**: ein Einzelgerät, das Firewall, IPS, Virenschutz, Webfilter und VPN vereint. Gut für kleine Standorte, allerdings mit Leistungsgrenzen, wenn alle Funktionen aktiv sind.
- **Load Balancer**: verteilt Anfragen auf mehrere Server, prüft deren Zustand und nimmt ausgefallene Server heraus. Verbessert Verfügbarkeit und Kapazität.
- **Proxyserver**: stellt Webanfragen stellvertretend für Clients. Eingesetzt für Inhaltsfilterung, Caching und Protokollierung. Ein **transparenter Proxy** erfordert keine Client-Einstellungen.

### Legacy- und eingebettete Systeme

**Legacy-Systeme** nutzen alte Betriebssysteme oder Software ohne Sicherheitsupdates, häufig weil eine Fachanwendung oder eine Maschine davon abhängt. **Eingebettete Systeme (Embedded Systems)** sind in Geräte integrierte Computer: Klingelanlagen, Gebäudeautomation, Medizingeräte, Drucker. **Supervisory Control and Data Acquisition (SCADA)** und industrielle Steuerungssysteme betreiben Fabriken und Versorgungsbetriebe. Zu den **IoT-Geräten** zählen Kameras, Smart-TVs, Thermostate und Sensoren.

Diese Geräte lassen sich schwer patchen und haben oft schwache Standardeinstellungen. Schützen Sie sie durch:

- **Netzwerksegmentierung**: Platzierung in einem eigenen VLAN mit Firewall-Regeln, die nur das Nötigste erlauben.
- **Keine direkte Erreichbarkeit aus dem Internet.**
- **Ändern von Standardpasswörtern** und Deaktivieren nicht benötigter Dienste.
- **Inventarisierung und Dokumentation**, einschließlich des Hersteller-Supportstatus.
- Einen **Ersatzplan** gemeinsam mit dem Fachbereich.

### Vergleich

| Dienst | Protokoll / Port | Was bei einem Ausfall nicht mehr funktioniert |
|---|---|---|
| DNS | UDP/TCP 53 | Namen werden nicht aufgelöst; „Das Internet ist weg“ |
| DHCP | UDP 67/68 | Neue Geräte erhalten APIPA-Adressen (169.254.x.x) |
| Datei (SMB) | TCP 445 | Freigegebene Laufwerke verschwinden |
| AAA (RADIUS) | UDP 1812/1813 | Enterprise-WLAN- und VPN-Anmeldungen schlagen fehl |
| Syslog | UDP 514 (oder TCP) | Logs treffen nicht mehr ein; Vorfälle bleiben unbemerkt |
| NTP | UDP 123 | Zeitabweichungen; Kerberos-Anmeldefehler |

### Wo Dienste heute laufen

Viele dieser Dienste laufen nicht mehr auf einem Server im Technikschrank. DNS-Filterung, E-Mail, Dateifreigaben und sogar DHCP für Außenstellen kommen heute oft aus der Cloud oder direkt von der Firewall. Das verändert die Fehlersuche: Ist ein Cloud-Maildienst ausgefallen, gibt es vor Ort nichts neu zu starten, und der richtige Schritt besteht darin, die Statusseite des Anbieters zu prüfen und die Benutzer zu informieren. Es verändert auch die Dokumentation. Das Dienstverzeichnis sollte festhalten, wo jeder Dienst läuft (lokaler Server, Appliance oder Cloud), wer ihn betreut, wie der Hersteller erreichbar ist und wovon er abhängt. Eine kurze Abhängigkeitsnotiz wie „WLAN-Anmeldung hängt von RADIUS auf DC01 ab, und DC01 muss über VLAN 99 erreichbar sein“ spart bei einem Ausfall Zeit. Wenn Sie einen Kerndienst verlagern, etwa DHCP von einem Server auf die Firewall umziehen, aktualisieren Sie das Inventar, den Netzwerkplan und die DHCP-Reservierungen in derselben Änderung und testen Sie von einem Client aus, bevor Sie das Ticket schließen.

## So funktioniert es in der Praxis

Dokumentieren Sie die Systeme der Schule in einer einfachen Tabelle und prüfen Sie dann jeden Dienst von einem Client aus:

```text
C:\> ipconfig /all
   DHCP Server . . . . . . . . . . . : 10.10.0.10
   DNS Servers . . . . . . . . . . . : 10.10.0.10
                                       10.10.0.11
   Lease Obtained. . . . . . . . . . : Monday 08:01
C:\> nslookup fs01
Server:  dc01.school.local
Address: 10.10.0.10
Name:    fs01.school.local
Address: 10.10.0.20
```

Für den Klingel-PC mit Windows 7: Klären Sie mit dem Hersteller, ob eine unterstützte Version existiert; verschieben Sie ihn in der Zwischenzeit in ein isoliertes VLAN, entfernen Sie den Internetzugang, deaktivieren Sie unnötige Dienste und legen Sie ein Offline-Backup seiner Konfiguration an. Halten Sie das Risiko und den Plan im Ticket sowie im Risikoregister fest.

Pflegen Sie dieses Inventar im zentralen Dokumentationssystem statt in der Tabelle einer einzelnen Person und überprüfen Sie es mindestens einmal jährlich oder nach jeder größeren Änderung im Serverraum.

### Den Vorfall am Morgen rekonstruieren

Um 08:05 Uhr meldet eine Lehrkraft, dass sich der Klassenordner nicht öffnen lässt. Ein Kollege schlägt vor, DC01 neu zu starten, weil dessen Adresse zweimal in der Ausgabe steht. Trennen Sie zunächst die Beobachtungen. Der Client erhielt um 08:01 Uhr eine Lease. Die Namensabfrage lieferte die Adresse von FS01. Keiner der beiden Vorgänge prüft den Zugriff auf den Klassenordner. Erfassen Sie Zeitpunkt und Ausgangsrechner der Namensabfrage.

:::predict Eine andere Lehrkraft öffnet denselben Ordner am Nachbartisch. Welcher Vergleich hilft vor einem Neustart eines gemeinsam genutzten Dienstes?
Bitten Sie die betroffene Lehrkraft, sich an einem funktionierenden Rechner selbst anzumelden und denselben Ordner zu öffnen. Die Zugangsdaten gibt sie selbst ein. Folgt der Fehler dem Konto, klären Sie die Berechtigungen mit dem Ordnerverantwortlichen. Bleibt der Fehler am ersten Rechner, vergleichen Sie den gespeicherten Pfad und die aktuellen Netzwerkeinstellungen beider Geräte.
:::

Ergänzen Sie im Inventar die betroffene Gruppe, den Dienstverantwortlichen und das Testergebnis. So kann die nächste Schicht eine einzelne Zugriffsanfrage von einem größeren Ausfall des Dateidienstes unterscheiden.

:::warning Häufige Fehler
- **DHCP versehentlich auf zwei Geräten im selben Subnetz betreiben.** Clients erhalten falsche Gateways; ein im Büro eingesteckter Heimrouter ist eine häufige Ursache.
- **Zeitsynchronisation ignorieren.** Zeitabweichungen stören Kerberos und machen Logs unbrauchbar.
- **IoT-Geräte im Hauptnetz belassen.** Eine einzige kompromittierte Kamera kann alles im Netz erreichen.
- **Einen Load Balancer als Backup betrachten.** Er verteilt Last; er schützt keine Daten.
- **Protokollierung vergessen.** Ohne Syslog-Server werden Geräteprotokolle überschrieben und gehen verloren.
:::

:::exam-lens Prüfungsschwerpunkt
- Beschreiben Sie die Aufgaben von DNS-, DHCP-, Datei-, Druck-, Mail-, Web-, Verzeichnis-, AAA-, Syslog- und Datenbankservern.
- Erklären Sie UTM, Spam-Gateways, Load Balancer und Proxyserver.
- Identifizieren Sie Legacy-, eingebettete, SCADA- und IoT-Systeme und wie Sie deren Risiko verringern.
- Erkennen Sie typische Symptome, wenn ein Kerndienst ausfällt.
:::

## Zusammenfassung

- DNS und DHCP sind die Dienste, von denen alles andere abhängt.
- AAA-Server wie RADIUS steuern den Zugriff auf WLAN, VPNs und Geräte.
- Syslog bündelt Protokolle zentral; NTP sorgt dafür, dass Zeitstempel aussagekräftig bleiben.
- Load Balancer und Proxys stehen vor Servern beziehungsweise Clients.
- Isolieren Sie Legacy-, eingebettete und IoT-Systeme und planen Sie deren Ablösung.
