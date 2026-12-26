---
id: ccsp-l-4.7
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-4.7
lang: de
title: 'Identity und Access Management für Cloud-Anwendungen: Föderation, SSO und MFA'
summary: 'Wie Sie IAM für Cloud-Anwendungen gestalten: Identity Provider und Föderation mit SAML und OpenID Connect, Single Sign-On, Multi-Faktor-Authentifizierung
  einschließlich phishing-resistenter Verfahren sowie Cloud Access Security Broker.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/4/final
  title: NIST SP 800-63-4, Digital Identity Guidelines
  checked: 2026-11-24
  expect:
  - digital identity
- url: https://www.rfc-editor.org/rfc/rfc6749
  title: RFC 6749, OAuth 2.0
  checked: 2026-11-24
  expect:
  - oauth
- url: https://www.rfc-editor.org/rfc/rfc7519
  title: RFC 7519, JSON Web Token
  checked: 2026-11-24
  expect:
  - json web token
- url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
  title: Multi-factor authentication (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - authentication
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
Eine Universität nutzt 60 SaaS-Anwendungen, drei Cloud-Anbieter und ein eigenes Studierendenportal. Studierende und Beschäftigte haben für viele Dienste separate Passwörter, Alumni-Konten werden nie entfernt, Forschende teilen sich Konten auf Labor-Cloud-Subscriptions, und eine Phishing-Kampagne hat im letzten Semester trotz SMS-Codes 40 Postfächer von Beschäftigten kompromittiert. Der neue Identity-Architekt soll ein IAM entwerfen, das eine Identität pro Person, starke Authentifizierung und Transparenz über die SaaS-Nutzung bietet.
:::

## Was Sie wissen müssen

### Identity Provider und Föderation

Ein **Identity Provider (IdP)** authentifiziert Benutzer und stellt Assertions oder Tokens für **Service Provider (SPs)** oder **Relying Parties** aus. **Föderation** ermöglicht es, dass die Identitäten einer Organisation von den Diensten einer anderen Organisation als vertrauenswürdig akzeptiert werden, sodass Benutzer keine getrennten Konten benötigen. Gängige Protokolle:

| Protokoll | Zweck | Typischer Einsatz |
|---|---|---|
| SAML 2.0 | XML-basierte Assertions für Web-SSO | Enterprise-SaaS |
| OpenID Connect (OIDC) | Identitätsschicht auf OAuth 2.0, JSON-Tokens (JWT) | Moderne Web- und Mobile-Apps |
| OAuth 2.0 | Delegierte Autorisierung (Access Tokens für APIs) | API-Zugriff, App-Berechtigungen |
| SCIM | Provisionierung und Deprovisionierung von Benutzern und Gruppen | Automatisches Anlegen und Entfernen von SaaS-Konten |
| WS-Federation | Älteres Föderationsprotokoll | Ältere Microsoft-basierte Apps |

**JSON Web Tokens (RFC 7519)** tragen Claims, die vom Aussteller signiert werden; Relying Parties müssen Signatur, Aussteller, Zielgruppe und Ablaufzeit prüfen.

### Single Sign-On

**SSO** ermöglicht es Benutzern, sich einmal beim IdP zu authentifizieren und auf viele Anwendungen zuzugreifen. Vorteile: weniger Passwörter, zentrale Richtlinien (MFA, Conditional Access), zentrale Deprovisionierung und bessere Protokolle. Risiken: Der IdP wird zu einem hochwertigen Angriffsziel und einem Single Point of Failure, sodass er starken Schutz, Überwachung und Hochverfügbarkeit benötigt.

### Multi-Faktor-Authentifizierung

MFA kombiniert Faktoren: Wissen (Passwort, PIN), Besitz (Telefon, Sicherheitsschlüssel, Smartcard), Inhärenz (Biometrie). Die Stärke variiert:

- **SMS- und Sprachcodes**: besser als Passwörter allein, aber anfällig für SIM-Swapping und Phishing.
- **Authenticator-App-Codes und Push**: stärker, doch Push kann durch Fatigue-Angriffe missbraucht werden; Zahlenabgleich hilft.
- **Phishing-resistente MFA**: FIDO2 / WebAuthn-Sicherheitsschlüssel und Plattform-Authentikatoren (Passkeys) sowie Smartcards (PIV). Sie binden die Authentifizierung an die legitime Website, sodass abgephishte Zugangsdaten anderswo nicht funktionieren.

NIST SP 800-63 definiert Authenticator Assurance Levels; höhere Stufen erfordern phishing-resistente Authentikatoren.

### Cloud Access Security Broker

Ein **CASB** sitzt zwischen Benutzern und Cloud-Diensten (über Proxies oder API-Verbindungen), um Transparenz über die SaaS-Nutzung (einschließlich nicht freigegebener „Shadow IT“) zu schaffen, Richtlinien durchzusetzen (Uploads sensibler Daten blockieren, nicht verwaltete Geräte einschränken), Bedrohungen zu erkennen (ungewöhnliche Downloads, kompromittierte Konten) und SaaS-Konfigurationen zu prüfen.

### Identitätslebenszyklus

**Joiner-, Mover- und Leaver-Prozesse**, gesteuert durch autoritative Quellen (Personalwesen, Studierendenverwaltung) mit automatischer Provisionierung (SCIM), stellen sicher, dass Personen am ersten Tag die passenden Zugriffsrechte erhalten und diese beim Ausscheiden oder Rollenwechsel zeitnah verlieren. Regelmäßige **Zugriffsüberprüfungen** fangen auf, was die Automatisierung übersieht.

### Föderation mit Partnern und externen Benutzern

Viele Cloud-Anwendungen bedienen Personen außerhalb der Organisation: Partner, Auftragnehmer, Kunden, Alumni. Optionen sind Business-to-Business-Föderation (Vertrauen in den IdP des Partners), Gastkonten im eigenen Verzeichnis sowie Customer-Identity-Plattformen (CIAM) für große Endkundengruppen. Legen Sie jeweils fest, wer für die Identität bürgt, welche MFA erforderlich ist, wie lange der Zugriff gilt und wie er endet. Partnerföderation ist komfortabel, bedeutet aber, dass Sie sich auf die Joiner- und Leaver-Prozesse des Partners verlassen; Verträge sollten eine zeitnahe Entziehung des Zugriffs vorschreiben, und Zugriffsüberprüfungen sollten externe Benutzer einschließen. Customer-Identity-Plattformen bieten Funktionen wie Selbstregistrierung, Social Sign-in, Einwilligungsverwaltung und Bot-Schutz.

### Sitzungsverwaltung

Authentifizierung ist nur der Beginn einer Sitzung. Legen Sie sinnvolle Sitzungslaufzeiten fest, verlangen Sie für sensible Aktionen (Änderung von Zahlungsdaten, Datenexport) eine erneute Authentifizierung, widerrufen Sie Sitzungen bei erkanntem Risiko oder Passwort-Zurücksetzung und schützen Sie Tokens vor Diebstahl (kurzlebige Zugriffstoken, sichere Speicherung, Gerätebindung, wo unterstützt).

## So funktioniert es in der Praxis

Das Konzept des Architekten:

1. **Ein IdP** für Beschäftigte, Studierende und Alumni, mit getrennten Gruppen und Richtlinien; autoritative Datenströme aus dem HR-System und dem Studierendensystem.
2. **Föderation**: Alle SaaS-Anwendungen werden über SAML oder OIDC angebunden; SCIM-Provisionierung, wo unterstützt; lokale Passwörter in föderierten Apps werden deaktiviert.
3. **MFA**: Phishing-resistente Passkeys oder Sicherheitsschlüssel für Beschäftigte und Administratoren vorgeschrieben; Authenticator-App mit Zahlenabgleich für Studierende; SMS entfernt, außer als Wiederherstellungsoption mit zusätzlichen Prüfungen.
4. **Conditional Access**: Administratoren nur von verwalteten Geräten; riskante Anmeldungen (unmögliche Reisen, Anonymisierungsnetzwerke) erfordern erneute Authentifizierung oder werden blockiert.
5. **Lebenszyklus**: Ausscheidende werden innerhalb einer Stunde nach der Statusänderung im HR-System deaktiviert; Alumni-Konten werden auf Alumni-Dienste beschränkt und nach 12 Monaten Inaktivität entfernt.
6. **CASB**: Erkennung nicht freigegebener SaaS-Dienste über Proxy-Protokolle; API-Verbindungen zu den wichtigsten Kollaborationssuiten, um Massendownloads und externe Freigaben von Forschungsdaten zu erkennen.
7. **Forschungs-Cloud-Subscriptions**: Geteilte Konten werden durch individuelle föderierte Identitäten mit Rollen je Projekt ersetzt.

Checkliste für die Token-Validierung der API des Studierendenportals:

```
JWT-Zugriffstoken validieren:
- Signatur mit veröffentlichten Schlüsseln des IdP (JWKS), nur Algorithmus RS256 oder ES256
- iss = https://login.university.example
- aud = api://student-portal
- exp und nbf innerhalb der zulässigen Zeitabweichung (2 Minuten)
- scope enthält "grades.read" für GET /grades
```

Bei der nächsten Phishing-Kampagne erbeuten Angreifer zwar Zugangsdaten einiger Benutzer, doch die Passkey-Pflicht verhindert die Anmeldung.

### Schutz des Identity Providers

Da der IdP den Zugriff auf alles steuert, schützen Sie ihn wie kritische Infrastruktur: wenige Administratoren mit phishing-resistenter MFA und Just-in-Time-Rechteerhöhung, Überwachung von Konfigurationsänderungen (neue Föderationsvertrauensstellungen, Änderungen an MFA-Richtlinien), offline aufbewahrte Break-Glass-Konten sowie ein getesteter Plan für IdP-Ausfälle.

:::predict Bei einer Sicherheitsprüfung fallen eine neue Verbundvertrauensstellung und eine geänderte MFA-Richtlinie im Identitätsanbieter auf, aber es gibt keinen zugehörigen Änderungsdatensatz. Wie sollte das Reaktionsteam vorgehen?
Behandeln Sie die Ereignisse als Konfigurationsänderungen mit hoher Priorität und gleichen Sie sie mit einem genehmigten Änderungsdatensatz und den ausführenden Administratoren ab. Lässt sich die Genehmigung nicht zeitnah feststellen, folgen Sie dem Vorfallverfahren, um die betroffene Vertrauensstellung oder Richtlinie sicher einzudämmen. Bewahren Sie Protokolle auf und vermeiden Sie ungeprüfte Änderungen, durch die legitime Benutzer ausgesperrt werden könnten. Prüfen Sie Anmelde- und Administrationsaktivitäten im betreffenden Zeitraum, ermitteln Sie, welche Anwendungen auf der Vertrauensstellung beruhten, und klären Sie, ob Sitzungen widerrufen werden müssen. Der Identitätsanbieter ist ein zentraler Kontrollpunkt für viele Dienste. Daher sind seine eigene Überwachung, ein geschützter Notfallzugang und ein Ausfallplan wichtig. Dokumentieren Sie Entscheidung, Nachweise und verantwortliche Person. Testen Sie anschließend die Weiterleitung von Warnmeldungen, damit künftige Änderungen die Reaktionskräfte rechtzeitig erreichen.
:::

:::warning Häufige Fehler
- **Lokale Konten neben SSO.** Sie umgehen MFA und Deprovisionierung. Deaktivieren Sie sie in föderierten Apps.
- **SMS als Haupt-MFA für Beschäftigte.** Es ist phishbar und anfällig für SIM-Swapping. Wechseln Sie zu phishing-resistenten Verfahren.
- **Tokens akzeptieren, ohne Audience und Issuer zu prüfen.** Tokens für andere Apps werden angenommen. Validieren Sie alle Claims.
- **Keine automatisierte Deprovisionierung.** Ausscheidende behalten Zugriff. Steuern Sie den Lebenszyklus aus autoritativen Quellen mit SCIM.
- **Geteilte Konten.** Keine Nachvollziehbarkeit. Nutzen Sie individuelle Identitäten mit Rollen.
- **Shadow IT ignorieren.** Daten fließen in unbekannte SaaS-Dienste. Nutzen Sie CASB-Erkennung und -Richtlinien.

- **Lange Sitzungen ohne erneute Authentifizierung.** Ein gestohlenes Sitzungstoken funktioniert tagelang. Begrenzen Sie Sitzungslaufzeiten und verlangen Sie für sensible Aktionen eine erneute Authentifizierung.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären Sie Identity Provider, Föderation und Protokolle (SAML, OIDC, OAuth 2.0, SCIM).
- Entwerfen Sie SSO und schützen Sie den IdP.
- Wählen Sie MFA-Verfahren aus und erkennen Sie phishing-resistente Optionen.
- Nutzen Sie CASBs für Sichtbarkeit und Steuerung von SaaS sowie die Verwaltung des Identitätslebenszyklus.
:::

## Zusammenfassung

- Föderation schafft eine Identität pro Person über Cloud-Dienste hinweg.
- SSO zentralisiert Richtlinien und Deprovisionierung, bündelt aber Risiko im IdP.
- Phishing-resistente MFA stoppt den Großteil des Credential-Phishings.
- CASBs machen SaaS-Nutzung sichtbar und steuerbar.
- Automatisieren Sie Joiner-, Mover- und Leaver-Prozesse und überprüfen Sie Zugriffe regelmäßig.
