---
id: cissp-l-4.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-4.3
lang: de
title: Sichere Kommunikationskanäle implementieren
summary: Absicherung von Sprache, Video und Zusammenarbeit, Fernzugriff mit VPN, ZTNA und Bastions, Datenkommunikation mit TLS und IPsec, Drittanbieteranbindung
  sowie virtualisierte und Cloud-Netzwerke.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc4303.html
  title: RFC 4303, IP Encapsulating Security Payload (IETF)
  checked: 2026-12-12
  expect:
  - inner IP header
- url: https://www.rfc-editor.org/rfc/rfc4302.html
  title: RFC 4302, IP Authentication Header (IETF)
  checked: 2026-12-12
  expect:
  - origin authentication
- url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
  title: SP 800-52 Rev. 2, Guidelines for TLS Implementations (NIST)
  checked: 2026-11-25
  expect:
  - transport layer security
- url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
  title: SP 800-77 Rev. 1, Guide to IPsec VPNs (NIST)
  checked: 2026-11-25
  expect:
  - ipsec
- url: https://csrc.nist.gov/pubs/sp/800/46/r2/final
  title: SP 800-46 Rev. 2, Enterprise Telework, Remote Access and BYOD Security (NIST)
  checked: 2026-11-25
  expect:
  - telework
- url: https://csrc.nist.gov/pubs/sp/800/58/final
  title: SP 800-58, Security Considerations for Voice Over IP Systems (NIST)
  checked: 2026-11-25
  expect:
  - voice over ip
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
Ein Logistikunternehmen überprüft nach einem Beinahe-Vorfall seine Kommunikationskanäle. Ein Wartungsdienstleister erreicht die Förderbandsteuerungen im Lager über ein dauerhaftes Site-to-Site-VPN, das ihm Zugriff auf das gesamte interne Netzwerk gewährt. Mitarbeitende im Homeoffice nutzen eine alte SSL-VPN-Appliance mit einer bekannten Schwachstelle. Vorstandssitzungen laufen über einen Videodienst, den niemand aus der Sicherheit geprüft hat, und der VoIP-Verkehr des Callcenters teilt sich ein flaches Netz mit Benutzer-PCs. Der CISO bittet den Sicherheitsarchitekten um ein einheitliches Entwurfsdokument für jeden Kanal: wer ihn nutzt, was er schützt und welche Kontrollen er benötigt.
:::

## Was Sie wissen müssen

### Kanäle werden je nach Verwendungszweck entworfen

Es gibt keinen universellen „sicheren Kanal“. Jeder Einsatzzweck hat eigene Benutzer, Daten, Risiken und Leistungsanforderungen. Die Entwurfsfragen sind immer dieselben: Wer verbindet sich, womit, mit welchen Daten, von welchen Geräten, und wie wird der Kanal authentifiziert, verschlüsselt, begrenzt und überwacht?

### Sprache, Video und Zusammenarbeit

Voice over IP nutzt ein **Signalisierungsprotokoll**, meist SIP, zum Aufbau von Gesprächen und ein **Medienprotokoll**, RTP, für Audio und Video. NIST SP 800-58 behandelt VoIP-Risiken. Kontrollen:

- Signalisierung (SIP über TLS) und Medien (SRTP) verschlüsseln;
- Telefone und Sprachserver in ein separates Sprach-VLAN mit Quality of Service legen;
- Call-Server und Gateways härten und vor **Toll Fraud** schützen, bei dem Angreifer das System für teure Anrufe missbrauchen;
- Notrufe auch bei Ausfällen funktionsfähig halten.

Videokonferenz- und Kollaborationsplattformen benötigen Meeting-Kontrollen (Zugangscodes, Warteräume, Moderatorrechte), zum Inhalt passende Verschlüsselung, Ende-zu-Ende-Verschlüsselung für sensible Sitzungen wo verfügbar, Einstellungen für Aufbewahrung und Aufzeichnung, Regeln für externe Freigaben sowie eine Prüfung, wo Daten gespeichert werden.

### Fernzugriff

| Methode | Was sie bereitstellt | Wichtigste Kontrollen |
|---|---|---|
| IPsec-Remote-Access-VPN | Zugriff auf Netzwerkebene von einem Client | MFA, Gerätezertifikate, Posture-Prüfungen, Split-Tunnel-Richtlinie |
| TLS-basiertes VPN | Netzwerk- oder Anwendungszugriff über Browser oder Client | Gepatchte Appliance, MFA, Posture-Prüfungen |
| Zero Trust Network Access (ZTNA) | Zugriff auf bestimmte Anwendungen, nicht das Netzwerk | Identitäts- und Geräteprüfung je Anfrage, Least Privilege |
| Remote Desktop Gateway | Remote-Desktop-Sitzungen über ein Gateway | MFA, kein direkter Internetzugang zu Remote Desktop |
| Bastion- oder Jump-Host | Administrativer Zugriff auf sensible Systeme | MFA, Sitzungsaufzeichnung, Just-in-Time-Zugriff |

NIST SP 800-46 behandelt Telearbeit und Fernzugriff, einschließlich des Risikos unverwalteter Privatgeräte. Der Trend geht weg vom vollständigen Netzwerkzugriff und hin zum **anwendungsbezogenen Zugriff** mit laufender Prüfung von Identität und Gerätezustand.

### Datenkommunikation

**TLS** schützt Daten während der Übertragung für Web, E-Mail, APIs und viele weitere Protokolle. NIST SP 800-52 Rev. 2 leitet die Konfiguration an: mindestens TLS 1.2 verwenden, TLS 1.3 unterstützen, zugelassene Cipher Suites mit Forward Secrecy nutzen und Zertifikate sorgfältig verwalten.

**IPsec**, beschrieben in NIST SP 800-77, schützt IP-Verkehr zwischen Hosts und Netzen:

| Element | Funktion |
|---|---|
| Authentication Header (AH) | Integrität und Herkunftsauthentifizierung; keine Vertraulichkeit |
| Encapsulating Security Payload (ESP) | Kann je nach Verfahren Daten verschlüsseln und authentifizieren |
| Transport-Modus | Schützt die Nutzdaten; eingesetzt Host zu Host |
| Tunnel-Modus | Kapselt das gesamte Paket; eingesetzt Gateway zu Gateway und für VPNs |
| IKE | Handelt Schlüssel und Security Associations aus |

**SSH** sichert administrative Sitzungen und Dateiübertragungen (SFTP). Sichere Dateiübertragungsdienste ersetzen FTP und E-Mail-Anhänge für den Austausch großer Datenmengen.

### Anbindung von Drittanbietern

Dienstleister, Partner und Lieferanten benötigen häufig Zugang. Kontrollen:

- ein Vertrag und ein Interconnection Security Agreement, das festlegt, was verbunden ist, wer verantwortlich ist und wie Vorfälle gemeldet werden;
- Zugriff beschränkt auf die konkret benötigten Systeme und Ports über eine eigene Zone;
- starke Authentifizierung für jede einzelne Person, keine geteilten Lieferantenkonten;
- zeitlich begrenzter Zugriff, aktiviert für das Wartungsfenster und danach deaktiviert;
- Protokollierung, Sitzungsaufzeichnung für administrativen Zugriff und regelmäßige Überprüfung.

### Virtualisierte und Cloud-Netzwerke

Virtuelle Switches, Overlay-Netzwerke wie VXLAN, Software-Defined Networks und Cloud-Virtual-Private-Clouds transportieren Datenverkehr, der niemals eine physische Firewall berührt. Es gelten dieselben Prinzipien: Segmentierung mit Sicherheitsgruppen und Netzwerkrichtlinien, Verschlüsselung für Verkehr zwischen Standorten und Clouds, Flow-Logs für Sichtbarkeit sowie Änderungskontrolle für als Code definierte Netzwerkkonfigurationen.

## So funktioniert es in der Praxis

### Das Kanal-Entwurfsdokument

```text
Kanal: Wartung von Förderbandsteuerungen durch Dienstleister
  Vorher: dauerhaftes Site-to-Site-VPN, voller interner Zugriff
  Nachher: Techniker des Dienstleisters nutzen ZTNA oder einen Bastion-Host in der OT-DMZ,
           individuelle Konten mit MFA, Zugriff pro genehmigtem Ticket für 8 Stunden aktiviert,
           Sitzungen aufgezeichnet, nur Management-Ports der Steuerungen erlaubt

Kanal: Fernzugriff für Mitarbeitende
  Vorher: alte SSL-VPN-Appliance mit bekannter Schwachstelle
  Nachher: Appliance sofort gepatched; Migration auf ZTNA für Geschäftsanwendungen binnen 6 Monaten;
           Gerätezertifikat + MFA; Posture-Prüfung auf Festplattenverschlüsselung und EDR

Kanal: Videokonferenzen des Vorstands
  Nachher: freigegebene Plattform, SSO + MFA, Warteraum, Ende-zu-Ende-Verschlüsselung für
           Vorstandssitzungen, Aufzeichnung standardmäßig aus, Aufbewahrung gemäß Rechtsvorgabe

Kanal: Callcenter-VoIP
  Nachher: Sprach-VLAN mit QoS, SIP über TLS und SRTP, Call-Server gehärtet,
           Alarme bei ungewöhnlichem internationalem Anrufvolumen (Toll Fraud)
```

### Überprüfung eines TLS-Endpunkts

Das Team scannt seine öffentlichen Endpunkte und behebt alle, die TLS 1.0 oder 1.1, schwache Chiffren oder ablaufende Zertifikate anbieten, und nimmt den Zertifikatsablauf ins Monitoring auf. Interne Dienste werden ebenfalls geprüft, weil Angreifer, die ins Innere gelangen, auf Verwaltungsschnittstellen und internen APIs häufig alte Protokolle finden, die niemand gescannt hat. Jede Feststellung erhält im Sanierungstracker einen Verantwortlichen und ein Datum, und der Scan wird jedes Quartal wiederholt, damit neue Dienste nicht auf schwache Einstellungen zurückfallen.

:::predict Ein Wartungsticket eines Anbieters beantragt für ein vierstündiges Zeitfenster Zugriff auf eine Förderbandsteuerung. Das aktuelle VPN gewährt dem Anbieter jedoch auch eine Route zu Bürosystemen. Welchen Zugangsweg sollte die verantwortliche Architekturperson genehmigen?
Genehmigen Sie einen zeitlich begrenzten Anwendungszugang über ein Bastion-System oder ein ZTNA-Gateway in der OT-DMZ. Erfassen Sie jede technische Person des Anbieters namentlich, verlangen Sie MFA, erlauben Sie ausschließlich den Verwaltungsdienst der Steuerung und zeichnen Sie die administrative Sitzung auf. Im Ticket müssen die verantwortliche Person für das System, das Wartungsfenster, die erlaubte Aufgabe und die Kontaktperson stehen, die den Zugriff beenden kann. Nach Ablauf des Zeitfensters muss das Gateway die Freigabe automatisch entfernen. Eine dauerhafte, weitreichende VPN-Route lässt sich mit einer einzelnen Wartungsaufgabe nicht begründen. Unterstützt die Steuerung keinen Anwendungsproxy, behalten Sie das VPN bei, ordnen Sie es jedoch einer eigenen Zone zu und filtern Sie Ziel und Ports. Prüfen Sie Route und Protokolle nach Abschluss der Arbeit. Dieser Entwurf setzt das Prinzip der geringsten Rechte an der Verbindungsgrenze um und belegt, dass der Zugriff der genehmigten Arbeit entsprach.
:::

:::warning Häufige Fehler
- **Dienstleistern dauerhaften, netzwerkweiten VPN-Zugang geben.** Begrenzen Sie sie auf bestimmte Systeme und Zeitfenster.
- **Verschlüsselung durch AH erwarten.** AH prüft Integrität und Herkunft. Für Vertraulichkeit braucht ESP eine Verschlüsselung.
- **Remote Desktop direkt im Internet freigeben.** Nutzen Sie ein Gateway mit MFA.
- **VPN-Appliances ungepatcht lassen.** Sie stehen im Internet und sind häufige Angriffsziele.
- **Kollaborationseinstellungen ignorieren.** Standardwerte für Aufzeichnung, Aufbewahrung und externe Freigabe geben Daten preis.
- **Virtuelle Netzwerke vergessen.** Auch Verkehr zwischen virtuellen Maschinen benötigt Segmentierung und Protokollierung.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie Kontrollen für VoIP-, Video- und Kollaborationskanäle.
- Vergleichen Sie Fernzugriffsmethoden: VPN, ZTNA, Remote Desktop Gateways und Bastions.
- Kennen Sie IPsec-Komponenten und -Modi sowie Prinzipien der TLS-Konfiguration.
- Entwerfen Sie Least-Privilege-, zeitlich begrenzten und protokollierten Zugriff für Dritte.
- Wenden Sie Segmentierung und Verschlüsselung auf virtualisierte und Cloud-Netzwerke an.
:::

## Zusammenfassung

- Entwerfen Sie jeden Kanal passend zu Benutzern, Daten und Risiken.
- Schützen Sie VoIP-Signalisierung mit SIP über TLS und Medien mit SRTP; segmentieren Sie Sprachverkehr.
- Bevorzugen Sie anwendungsbezogenen Zugriff (ZTNA) und Bastions mit MFA gegenüber Vollnetz-VPNs.
- ESP mit Verschlüsselung schützt die Vertraulichkeit. AH verschlüsselt nicht. Der Tunnelmodus kapselt das gesamte ursprüngliche IP-Paket.
- Dritte erhalten individuellen, zeitlich begrenzten, protokollierten Zugriff nach Least Privilege.
- Virtuelle und Cloud-Netzwerke benötigen dieselbe Segmentierung und Überwachung wie physische Netze.
