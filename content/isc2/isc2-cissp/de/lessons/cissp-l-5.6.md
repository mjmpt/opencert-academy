---
id: cissp-l-5.6
exam: isc2-cissp
lang: de
title: "Authentifizierungssysteme implementieren"
summary: "Wie Kerberos, RADIUS, TACACS+, LDAP und die Web-Föderationsprotokolle Benutzer und Geräte authentifizieren, was jedes System schützt, welche Schwächen sie haben und wo jedes im Unternehmen eingesetzt wird."
---

## Szenario

Das Identitätsteam einer Universität kartiert seine Authentifizierungssysteme vor einer Sicherheitsprüfung. Studierende und Mitarbeitende melden sich an Windows-Labor-PCs und Dateiservern an. Tausende Laptops und Smartphones verbinden sich jeden Morgen mit dem Campus-WLAN. Netzwerktechniker melden sich an 600 Switches und Routern an. Und alle nutzen Dutzende Cloud-Anwendungen. Der Prüfer fragt, warum vier verschiedene Protokolle im Einsatz sind und ob jedes sicher konfiguriert ist. Die Leitung für Identity Management muss erklären, welches System welche Aufgabe übernimmt, wie es funktioniert und wo seine Schwachstellen liegen.

## Was Sie wissen müssen

### Kerberos

**Kerberos** (Version 5, RFC 4120) bietet Authentifizierung innerhalb einer vertrauenswürdigen Netzwerkdomäne, etwa einer Windows-Active-Directory-Domäne. Es nutzt symmetrische Kryptografie und Tickets, sodass Passwörter nicht über das Netzwerk gesendet werden.

Komponenten:

- **Key Distribution Center (KDC)**, das den **Authentication Service (AS)** und den **Ticket-Granting Service (TGS)** enthält.
- **Principals**: Benutzer und Dienste, jeweils mit einem geheimen Schlüssel, der mit dem KDC geteilt wird.
- **Tickets**: das **Ticket-Granting Ticket (TGT)** und **Service-Tickets**.

Der Ablauf:

1. Der Benutzer authentifiziert sich beim AS und erhält ein **TGT**, verschlüsselt mit einem Schlüssel, den nur das KDC kennt, sowie einen Sitzungsschlüssel.
2. Benötigt der Benutzer einen Dienst, legt der Client dem TGS das TGT vor und erhält ein **Service-Ticket** für diesen Dienst.
3. Der Client legt dem Dienst das Service-Ticket vor, der es mit seinem eigenen Schlüssel entschlüsseln und der Identität des Benutzers vertrauen kann.

Stärken: Single Sign-on innerhalb der Domäne, gegenseitige Authentifizierung, keine Passwörter im Netzwerk. Schwächen: Das KDC ist ein Single Point of Failure und ein Hauptziel; Tickets tragen Zeitstempel, daher müssen Uhren synchronisiert sein (Implementierungen erlauben nur einen geringen Zeitversatz); gestohlene Tickets und schwache Servicekonto-Passwörter ermöglichen Angriffe wie Pass-the-Ticket und das Offline-Knacken von Service-Tickets.

### RADIUS

**RADIUS** (RFC 2865) bietet zentrale Authentifizierung, Autorisierung und Accounting für den Netzwerkzugriff: WLAN mit 802.1X, VPNs und Switch-Port-Authentifizierung. Ein Netzwerkgerät agiert als RADIUS-Client und sendet die Anfrage des Benutzers an den RADIUS-Server.

Wichtige Eigenschaften: Es nutzt UDP; es kombiniert Authentifizierung und Autorisierung in einem Austausch; und es schützt innerhalb der Nachricht nur das Benutzerpasswort mit einem Shared Secret, während andere Attribute im Klartext übertragen werden. Bei 802.1X liefert die innere EAP-Methode (zum Beispiel EAP-TLS mit Zertifikaten) die starke Authentifizierung, und RADIUS transportiert sie.

### TACACS+

**TACACS+** wird hauptsächlich für die **Geräteadministration** genutzt: Techniker, die sich an Netzwerkgeräten anmelden. Es nutzt TCP, verschlüsselt die gesamte Nutzlast und trennt Authentifizierung, Autorisierung und Accounting. Diese Trennung ermöglicht **Befehlsautorisierung pro Kommando**, sodass ein Techniker etwa Show-Befehle ausführen darf, aber keine Konfigurationsbefehle, sowie ein detailliertes Befehls-Accounting für Audits.

| Merkmal | RADIUS | TACACS+ |
|---|---|---|
| Transport | UDP | TCP |
| Verschlüsselung | Nur Passwortattribut | Gesamte Nutzlast |
| AAA-Funktionen | Authentifizierung und Autorisierung kombiniert | Getrennt |
| Befehlsautorisierung | Eingeschränkt | Pro Befehl |
| Typischer Einsatz | Netzwerkzugriff: WLAN, VPN, 802.1X | Geräteadministration |

**Diameter** ist ein neueres AAA-Protokoll, das vor allem in Mobilfunknetzen eingesetzt wird und die Einschränkungen von RADIUS beheben soll.

### LDAP

Das **Lightweight Directory Access Protocol** fragt Verzeichnisse mit Benutzern, Gruppen und Geräten ab und aktualisiert sie. Anwendungen authentifizieren Benutzer häufig per LDAP-Bind. Einfaches LDAP sendet Zugangsdaten im Klartext; nutzen Sie daher **LDAPS** oder LDAP mit StartTLS, setzen Sie dedizierte Bind-Konten mit minimalen Rechten ein und schützen Sie Anwendungen vor LDAP-Injection.

### Web- und Cloud-Authentifizierung

Für Web- und Cloud-Anwendungen bieten **SAML 2.0** und **OpenID Connect** föderiertes Single Sign-on über einen Identity Provider, während **OAuth 2.0** delegierte API-Autorisierung übernimmt. Damit lässt sich das Unternehmensverzeichnis ohne neue Passwörter mit SaaS-Diensten verbinden.

### Single Sign-on über Systeme hinweg

Single Sign-on bedeutet, dass eine einzige Authentifizierung Zugriff auf viele Systeme verschafft. Kerberos liefert dies innerhalb der Domäne; SAML und OIDC übernehmen es für Web und Cloud. Das gemeinsame Risiko ist die Konzentration: Der KDC und der Identity Provider müssen die am besten geschützten Systeme der Organisation sein.

### Härtung der Authentifizierungssysteme selbst

Authentifizierungsserver sind hochwertige Ziele. Domänencontroller und KDCs gehören in eine eigene geschützte Sicherheitsstufe und dürfen nur von Privileged Access Workstations aus verwaltet werden. RADIUS- und TACACS+-Server benötigen Redundanz, denn wenn sie ausfallen, kann sich niemand mit dem WLAN verbinden oder an Netzwerkgeräten anmelden; lokale Ausweichkonten müssen existieren, aber im Tresor verschlossen bleiben. Alle diese Systeme sollten ihre Protokolle an das SIEM senden, wo Häufungen fehlgeschlagener Anmeldungen, ungewöhnliche Ticket-Anfragen und Änderungen an den Systemen selbst Alarme auslösen.

## So funktioniert es in der Praxis

### Die Übersicht der Universität

```text
Aufgabe                              System        Konfigurationsprüfungen
Anmeldung an Labor-PC & Dateiserver  Kerberos (AD) Zeitsynchronisation per NTP; starke
                                                   Servicekonto-Passwörter oder verwaltete Konten;
                                                   Überwachung ungewöhnlicher Ticket-Anfragen
Campus-WLAN                          RADIUS +      EAP-TLS mit Gerätezertifikaten für Mitarbeitende;
                                     802.1X        Serverzertifikatsprüfung auf Clients erzwungen;
                                                   eindeutige Shared Secrets pro Access Controller
Admin-Anmeldung an Netzwerkgeräten   TACACS+       Autorisierung pro Befehl: Helpdesk nur lesend,
                                                   Techniker voll; Befehls-Accounting ans SIEM;
                                                   lokales Ausweichkonto im Tresor
Verzeichnisabfragen durch Apps       LDAPS         Bind-Konto mit minimalen Rechten; keine
                                                   anonymen Binds
Cloud-Anwendungen                    SAML / OIDC   SSO über den Cloud-IdP mit MFA;
                                                   SCIM-Provisionierung
```

### Eine WLAN-Anmeldung von Ende zu Ende

1. Ein Laptop einer Mitarbeiterin verbindet sich mit der Campus-SSID.
2. Der Access Point (Authenticator) fordert eine 802.1X-Authentifizierung an.
3. Der Laptop legt sein Zertifikat über EAP-TLS vor, das innerhalb von RADIUS an den Server transportiert wird.
4. Der RADIUS-Server prüft das Zertifikat und gibt ein Accept mit einer VLAN-Zuweisung zurück.
5. Accounting protokolliert Start und Ende der Sitzung für das Audit.

## Häufige Fehler

- **Zeitsynchronisation bei Kerberos ignorieren.** Abweichende Uhren führen zu Authentifizierungsfehlern.
- **Schwache Servicekonto-Passwörter in einer Kerberos-Domäne.** Service-Tickets lassen sich offline knacken.
- **Annehmen, RADIUS verschlüssele alles.** Nur das Passwortattribut ist geschützt; setzen Sie auf EAP-Methoden und sicheren Transport.
- **RADIUS für Geräteadministration nutzen, wenn Befehlssteuerung nötig ist.** Hier passt TACACS+ besser.
- **Unverschlüsselte LDAP-Binds.** Zugangsdaten laufen im Klartext; nutzen Sie LDAPS oder StartTLS.
- **Serverzertifikate auf WLAN-Clients nicht prüfen.** Benutzer verbinden sich sonst mit gefälschten Access Points.

## Prüfungsschwerpunkt

- Kerberos-Komponenten, den Ticket-Ablauf und die wichtigsten Schwachstellen beschreiben.
- RADIUS und TACACS+ anhand von Transport, Verschlüsselung und AAA-Trennung vergleichen.
- Ein Authentifizierungssystem für Netzwerkzugriff, Geräteadministration, Verzeichnisabfragen und Cloud-SSO auswählen.
- Erklären, wie SSO das Risiko auf dem KDC oder Identity Provider konzentriert.

## Zusammenfassung

- Kerberos nutzt ein KDC mit AS und TGS zur Ausgabe von TGTs und Service-Tickets; Uhren müssen synchronisiert sein.
- RADIUS nutzt UDP, kombiniert Authentifizierung und Autorisierung und schützt nur das Passwort.
- TACACS+ nutzt TCP, verschlüsselt die gesamte Nutzlast und trennt AAA für eine Steuerung pro Befehl.
- LDAP benötigt LDAPS oder StartTLS sowie Bind-Konten mit minimalen Rechten.
- SAML und OIDC föderieren Web-Anmeldungen; OAuth 2.0 autorisiert API-Zugriffe.
- Schützen Sie KDC und Identity Provider als die kritischsten Identitätssysteme.
