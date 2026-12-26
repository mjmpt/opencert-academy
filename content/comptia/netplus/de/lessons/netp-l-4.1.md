---
id: netp-l-4.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.1]
lang: de
title: "Grundlegende Netzwerksicherheitskonzepte: CIA, Authentifizierung, Verschlüsselung und Segmentierung"
summary: "Die Sicherheitsprinzipien hinter dem Netzwerkdesign: Vertraulichkeit, Integrität und Verfügbarkeit, Authentifizierung, Autorisierung und Accounting, MFA, Verschlüsselung bei Übertragung und Speicherung, PKI, Least Privilege, Defense in Depth, Segmentierung, Zero Trust und Compliance."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense in depth (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["defense"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
    title: "Multi-factor authentication (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["authentication"]
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446, The Transport Layer Security (TLS) Protocol Version 1.3"
    checked: 2026-11-24
    expect: ["transport layer security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Gemeinsames Admin-Passwort verhindert die Nachverfolgung einer Konfig-Löschung
Eine Steuerkanzlei mit 60 Mitarbeitern betreibt ein flaches Netzwerk: Jeder PC, Drucker, Server und das WLAN teilen sich ein Subnetz, alle nutzen dasselbe WLAN-Passwort, Admin-Konten werden geteilt, und der Dateiserver mit Mandantendaten ist aus dem Gäste-WLAN erreichbar. Der Sicherheitsfragebogen eines Mandanten fragt nach, wie die Kanzlei Vertraulichkeit und Integrität schützt, wer auf Mandantendateien zugreifen darf, wie Zugriffe protokolliert werden und ob Daten verschlüsselt sind. Die Büroleitung bittet den IT-Dienstleister um eine verständliche Erklärung und einen Maßnahmenplan.
:::

## CIA-Triade, Zero Trust, MFA, Segmentierung und Verschlüsselung anwenden

### Die CIA-Triade

- **Confidentiality (Vertraulichkeit)**: Nur autorisierte Personen können Daten lesen. Werkzeuge: Verschlüsselung, Zugriffskontrolle, Segmentierung.
- **Integrity (Integrität)**: Daten werden nicht unbemerkt verändert. Werkzeuge: Hashing, digitale Signaturen, Änderungskontrolle.
- **Availability (Verfügbarkeit)**: Systeme und Daten stehen bei Bedarf bereit. Werkzeuge: Redundanz, Backups, DDoS-Schutz, Patching.

Sicherheitsentscheidungen wägen diese Ziele oft gegeneinander ab; strengere Kontrollen können beispielsweise den Zugriff verlangsamen.

### AAA

- **Authentication (Authentifizierung)**: Nachweis der Identität (Passwort, Zertifikat, Token, Biometrie).
- **Authorization (Autorisierung)**: Was Sie nach der Authentifizierung tun dürfen (Rollen, Gruppen, Berechtigungen).
- **Accounting (Protokollierung)**: Aufzeichnung der Aktivitäten (Logs, Sitzungsprotokolle).

Netzwerkgeräte nutzen zentrale AAA-Server: **RADIUS** (UDP 1812/1813, üblich für Netzwerkzugang und VPN) und **TACACS+** (TCP 49, trennt Authentifizierung, Autorisierung und Accounting, üblich für die Geräteverwaltung). **LDAP** (389, LDAPS 636) fragt Verzeichnisse wie Active Directory ab. **Kerberos** stellt Tickets für Single Sign-on in Windows-Domänen aus. **SAML** und **OpenID Connect** föderieren Identitäten für Cloud-Anwendungen.

### Multi-Faktor-Authentifizierung

MFA kombiniert Faktoren aus verschiedenen Kategorien: etwas, das Sie **wissen** (Passwort), etwas, das Sie **besitzen** (Telefon, Token, Smartcard), und etwas, das Sie **sind** (Fingerabdruck). Zwei Passwörter sind keine MFA. MFA wehrt die meisten Angriffe mit gestohlenen Passwörtern ab.

### Verschlüsselung

- **Bei der Übertragung (in transit)**: TLS (HTTPS, LDAPS, SMTPS), IPsec-VPNs, SSH, WPA3 im WLAN.
- **Im Ruhezustand (at rest)**: Festplatten- und Datenbankverschlüsselung, verschlüsselte Backups.
- **Symmetrische** Verschlüsselung (AES) nutzt einen gemeinsamen Schlüssel und ist schnell; **asymmetrische** Verschlüsselung (RSA, ECC) nutzt ein Paar aus öffentlichem und privatem Schlüssel für Schlüsselaustausch und Signaturen.
- **PKI (Public Key Infrastructure)**: Zertifizierungsstellen (CAs) stellen **Zertifikate** aus, die einen öffentlichen Schlüssel an einen Namen binden. Browser und Geräte vertrauen Zertifikaten, die von vertrauenswürdigen CAs signiert wurden. Zertifikate laufen ab und können widerrufen werden.

### Designprinzipien

- **Least Privilege**: Geben Sie Benutzern und Systemen nur die Zugriffsrechte, die sie benötigen.
- **Defense in Depth**: Mehrere Schutzschichten (Firewall, Segmentierung, Endpunktschutz, MFA, Monitoring), sodass ein einzelner Ausfall nicht alles offenlegt.
- **Segmentierung**: Teilen Sie das Netzwerk in Zonen (VLANs, Subnetze, Firewalls) mit Regeln dazwischen auf; ein kompromittierter PC erreicht dann nicht alles.
- **Zero Trust**: Vertrauen Sie niemals allein aufgrund des Netzwerkstandorts; prüfen Sie Benutzer, Gerät und Kontext bei jeder Zugriffsanfrage (NIST SP 800-207).
- **Separation of Duties (Funktionstrennung)** und **Need to Know (Kenntnis nur bei Bedarf)** für sensible Aufgaben.

### Physische und weitere Kontrollen

Schlösser und Ausweise, Kameras sowie sichere Entsorgung schützen Hardware. **Deception-Technologien** wie **Honeypots** locken Angreifer an und alarmieren Verteidiger.

### Compliance

Gesetze und Standards legen Anforderungen an die Netzwerksicherheit fest: **PCI DSS** für Kartendaten, **DSGVO (GDPR)** und vergleichbare Datenschutzgesetze für personenbezogene Daten sowie Branchenvorgaben für das Gesundheits- oder Finanzwesen. Sie verlangen häufig Segmentierung, Verschlüsselung, Protokollierung, Zugriffsüberprüfungen und Vorgaben zum Speicherort von Daten.

### Authentifizierungsmethoden im Vergleich

| Methode | Funktionsweise | Typischer Einsatz |
|---|---|---|
| Passwort | Gemeinsames Geheimnis | Überall, allein die schwächste Methode |
| Einmalcode (TOTP, SMS) | Code aus einer App oder Nachricht | Zweiter Faktor; App-Codes sind sicherer als SMS |
| Push-Benachrichtigung | Bestätigung auf einem registrierten Telefon | Zweiter Faktor; Zahlenabgleich gegen MFA-Fatigue-Angriffe nutzen |
| Hardware-Schlüssel oder Smartcard | Privater Schlüssel auf einem Gerät (FIDO2, PIV) | Stärkster verbreiteter Faktor, resistent gegen Phishing |
| Zertifikat | Vom Server geprüftes Geräte- oder Benutzerzertifikat | 802.1X EAP-TLS, VPNs |
| Biometrie | Fingerabdruck oder Gesicht, gibt meist einen lokal gespeicherten Schlüssel frei | Laptops und Smartphones |

**Single Sign-on (SSO)** ermöglicht es Benutzern, sich einmal anzumelden und viele Anwendungen über einen Identity Provider zu erreichen. So entsteht ein zentraler Punkt, an dem MFA durchgesetzt und der Zugriff beim Ausscheiden einer Person sofort entzogen werden kann.

### Risikobegriffe

Eine **Schwachstelle (Vulnerability)** ist ein Fehler oder eine Lücke; eine **Bedrohung (Threat)** ist etwas, das sie ausnutzen könnte; ein **Exploit** ist die Methode; **Risiko** kombiniert Eintrittswahrscheinlichkeit und Auswirkung. Sicherheitskontrollen senken das Risiko, beseitigen es aber selten vollständig, weshalb Überwachung und Reaktion unverzichtbar bleiben.

## Least Privilege und Nichtabstreitbarkeit im Team durchsetzen

Der Maßnahmenplan des Dienstleisters für die Kanzlei:

| Bereich | Änderung |
|---|---|
| Segmentierung | VLANs für Mitarbeiter-PCs, Server, Drucker, Gäste und Verwaltung; Firewall-Regeln dazwischen; Gäste erhalten nur Internetzugang |
| Authentifizierung | Persönliche Konten, MFA für E-Mail, VPN und Fernzugriff; WPA3-Enterprise für das Mitarbeiter-WLAN mit RADIUS |
| Autorisierung | Mandantenordner nach Teamgruppen; Administratoren erhalten separate Admin-Konten ausschließlich für Verwaltungsaufgaben |
| Accounting | Zentrale Protokollierung von Dateizugriffen, Anmeldungen und Firewall-Ereignissen mit 12 Monaten Aufbewahrung |
| Verschlüsselung | HTTPS überall, BitLocker auf Laptops, verschlüsselte Backups, VPN für mobile Mitarbeiter |
| Verfügbarkeit | Zwei Internetleitungen, USV, nächtliche Backups mit einer Off-Site-Kopie |

Beispielhafter Firewall-Regelsatz zwischen den Zonen (vereinfacht):

```
Allow  STAFF   -> SERVERS   TCP 445, 443      (Dateifreigaben, Webanwendungen)
Allow  STAFF   -> PRINTERS  TCP 9100, 631
Allow  MGMT    -> ALL       TCP 22, 443       (nur Administratoren)
Allow  GUEST   -> INTERNET  any
Deny   GUEST   -> any internal
Deny   any     -> any       (log)
```

Die Antworten für das Audit werden konkret: Segmentierung und Zugriffsgruppen schützen die Vertraulichkeit, Protokollierung und Änderungskontrolle schützen die Integrität, und Redundanz sowie Backups sichern die Verfügbarkeit.

Ersetzen Sie lokale Gemeinschaftskonten durch persönliche TACACS+- oder RADIUS-Logins mit MFA.

Prüfe für das Audit zunächst einige Zugriffsrechte, bevor du das ganze Büro umstellst. Benenne zuerst die Ressource und halte dann fest, welche Rolle sie aus welchem Grund benötigt. Mitarbeitende brauchen die Kundenfreigaben und genehmigte Webanwendungen. Drucker benötigen Druckverkehr aus dem Mitarbeiter- und Managementnetz, aber keine Verbindung zum Dateiserver. Gäste benötigen DNS und Internetzugang, jedoch keine Route in interne Subnetze. Netzwerkadministratoren benötigen Managementzugriff von einer kontrollierten Admin-Workstation mit individuellen Konten und MFA. Ein protokollierter Deny-Eintrag für einen Zugriff aus dem Gästenetz auf den Server ist ein nützlicher Nachweis. Eine erfolgreiche Verbindung würde zeigen, dass die Grenze noch falsch konfiguriert ist. Dokumentiere Testgerät, Quell- und Zielzone, Regelergebnis, Zeitstempel und Change-Ticket. So wird die Erreichbarkeit mit genehmigten Testkonten geprüft, ohne unbekannte Systeme zu sondieren oder Produktionsdaten zu ändern.

Wenn ein Auftragnehmer ausscheidet, sollte der Identity Provider das individuelle Konto deaktivieren, unterstützte aktive Sitzungen widerrufen und die Gruppenmitgliedschaften entfernen. Das Netzwerkteam prüft zusätzlich lokale Switch-Konten und VPN-Zugänge, da diese nicht automatisch der Cloud-Identität folgen müssen. Teste mit einem genehmigten Konto, das nun abgewiesen werden muss, und bestätige den Deny-Eintrag im zentralen Log. Bewahre Freigabe, Testergebnis und Logereignis gemeinsam auf. So lässt sich die Prüfung wiederholen und eine gesperrte Anfrage von einer fehlenden Route oder einem fehlgeschlagenen Login unterscheiden.

:::predict Welches Sicherheitskonzept prüft jede Anfrage unabhängig davon, ob sie aus dem LAN oder WAN stammt?
Zero Trust beseitigt implizites Standortvertrauen und prüft Identität, Gerätestatus und Autorisierung bei jeder Verbindung.
:::

:::warning Standardpasswörter auf Switches, APs oder Kameras nie belassen
- **Flache Netzwerke.** Ein infizierter PC erreicht jeden Server. Segmentieren und filtern Sie das Netz.
- **Gemeinsame Admin-Konten.** Keine Nachvollziehbarkeit und Passwörter verbreiten sich. Nutzen Sie persönliche und getrennte Admin-Konten.
- **Zwei Passwörter als MFA bezeichnen.** Beide gehören zur Kategorie „etwas, das Sie wissen“. Fügen Sie einen zweiten Faktortyp hinzu.
- **Abgelaufene Zertifikate.** Dienste fallen aus und Benutzer gewöhnen sich daran, Warnungen wegzuklicken. Überwachen Sie Ablaufdaten.
- **Verschlüsselung nur bei der Übertragung.** Ein gestohlener Laptop legt alles offen. Verschlüsseln Sie auch im Ruhezustand.
- **Zero Trust als reines Produkt betrachten.** Es ist ein Architekturansatz: Prüfung von Identität, Gerätezustand und Kontext bei jedem Zugriff.
:::

:::exam-lens Sicherheitsgrundlagen mit konkreten Netzwerkarchitekturen verbinden
- CIA-Triade und AAA auf Szenarien anwenden sowie RADIUS, TACACS+, LDAP, Kerberos und SAML kennen.
- MFA-Faktortypen identifizieren.
- Verschlüsselung bei der Übertragung und im Ruhezustand, symmetrisch versus asymmetrisch, PKI und Zertifikate erklären.
- Least Privilege, Defense in Depth, Segmentierung und Zero Trust anwenden.
- Compliance-Treiber wie PCI DSS und DSGVO (GDPR) erkennen.

Wichtige Punkte:

- Vertraulichkeit, Integrität und Verfügbarkeit sind die Schutzziele; AAA steuert und protokolliert den Zugriff.
- MFA nutzt unterschiedliche Faktortypen und verhindert die meisten Angriffe mit gestohlenen Passwörtern.
- Verschlüsseln Sie bei der Übertragung und im Ruhezustand; PKI macht öffentliche Schlüssel vertrauenswürdig.
- Least Privilege, Defense in Depth, Segmentierung und Zero Trust prägen sichere Netzwerkdesigns.
- Compliance-Vorgaben übersetzen diese Prinzipien häufig in verbindliche Anforderungen.
:::
