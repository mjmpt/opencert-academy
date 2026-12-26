---
id: cissp-l-5.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.3
lang: de
title: Föderierte Identitäten mit einem Drittanbieterdienst
summary: Wie Föderation zwischen einem Identity Provider und einer Relying Party funktioniert, wie sich SAML, OAuth 2.0 und OpenID Connect unterscheiden,
  On-Premises-, Cloud- und Hybrid-Bereitstellung, Provisionierung mit SCIM sowie die zu steuernden Risiken.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/c/4/final
  title: SP 800-63C-4, Federation and Assertions (NIST)
  checked: 2026-11-25
  expect:
  - federation
- url: https://csrc.nist.gov/glossary/term/security_assertion_markup_language
  title: Security Assertion Markup Language (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - assertion
- url: https://datatracker.ietf.org/doc/html/rfc6749
  title: RFC 6749, The OAuth 2.0 Authorization Framework (IETF)
  checked: 2026-11-25
  expect:
  - oauth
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
Ein Fertigungsunternehmen verlagert sein HR-System zu einem SaaS-Anbieter. Der Anbieter stellt standardmäßig lokale Benutzernamen und Passwörter bereit. Der Personalleitung gefällt die Idee, weil es „ab dem ersten Tag funktioniert“. Dem CISO nicht: 4.000 Mitarbeitende würden ein weiteres Passwort erhalten, der SaaS-Dienst würde keine MFA des Unternehmens-Identity-Providers nutzen, und wenn jemand das Unternehmen verlässt, bliebe das HR-SaaS-Konto aktiv, bis jemand daran denkt, es zu löschen. Das Entscheidungspapier muss Föderation erläutern, das passende Protokoll auswählen und beschreiben, wie Konten automatisch erstellt und entfernt werden.
:::

## Was Sie wissen müssen

### Was Föderation ist

**Föderierte Identität** ist eine Vertrauensbeziehung zwischen Organisationen oder Systemen. Eine Seite, der **Identity Provider (IdP)**, authentifiziert den Benutzer. Die andere Seite, der **Service Provider (SP)** oder die **Relying Party (RP)**, akzeptiert eine Aussage des IdP, eine sogenannte **Assertion** oder ein Token, statt den Benutzer selbst zu authentifizieren. NIST SP 800-63C-4 beschreibt Föderation und Assertions einschließlich der **Federation Assurance Levels (FAL)**, die mit stärkerem Schutz der Assertion steigen.

Vorteile: ein einziger Satz Zugangsdaten, die MFA des IdP gilt überall, und das Deaktivieren des Kontos beim IdP blockiert neue Anmeldungen bei jedem föderierten Dienst. Kosten: Abhängigkeit vom IdP und sorgfältige Konfiguration der Vertrauensstellung.

### Die Vertrauensbeziehung

Bevor sich ein Benutzer anmeldet, tauschen IdP und SP **Metadaten** aus: Entitätskennungen, Endpunkte und Signaturzertifikate. Der SP akzeptiert nur Assertions, die mit dem Schlüssel des IdP signiert sind. Wenn ein Zertifikat abläuft oder rotiert wird, müssen beide Seiten es aktualisieren, sonst schlagen Anmeldungen fehl.

### SAML 2.0

Die **Security Assertion Markup Language** verwendet XML-Assertions, die vom IdP signiert werden. Im üblichen Browser-Ablauf ruft der Benutzer den SP auf, wird zum IdP umgeleitet, meldet sich an und kehrt mit einer signierten Assertion zurück, die der SP validiert. SAML ist bei Unternehmens-Webanwendungen und SaaS-Diensten weit verbreitet. Es ist ein ausgereifter Standard, eignet sich aber weniger für mobile Apps und APIs.

### OAuth 2.0

**OAuth 2.0** (RFC 6749) ist ein **Autorisierungs**-Framework. Es ermöglicht einer Client-Anwendung, ein **Access Token** zu erhalten, um im Namen eines Resource Owners eine API aufzurufen, ohne dessen Passwort zu bekommen. Die Rollen sind Resource Owner, Client, Authorization Server und Resource Server. **Scopes** begrenzen, was ein Token erlaubt. OAuth allein teilt dem Client nicht mit, wer der Benutzer ist; es ohne eine Identitätsschicht als Anmeldemechanismus zu nutzen, führt zu Sicherheitsfehlern.

### OpenID Connect

**OpenID Connect (OIDC)** ergänzt OAuth 2.0 um eine Identitätsschicht. Der Authorization Server gibt als OpenID Provider ein **ID Token** aus, das angibt, wer der Benutzer ist und wie er sich authentifiziert hat. OIDC ist für moderne Web-, Mobil- und Cloud-Anwendungen verbreitet.

| Protokoll | Hauptzweck | Token-Format | Typischer Einsatz |
|---|---|---|---|
| SAML 2.0 | Authentifizierung und Attributaustausch (SSO) | Signierte XML-Assertion | Unternehmens-Web-SSO zu SaaS |
| OAuth 2.0 | Delegierte Autorisierung für APIs | Access Token (Format durch das Framework nicht festgelegt) | Apps, die APIs für einen Benutzer aufrufen |
| OpenID Connect | Authentifizierung auf Basis von OAuth 2.0 | ID Token (JWT) plus Access Token | Moderne Web- und Mobil-Anmeldung |

### Bereitstellungsmodelle

- **On-Premises**: Der IdP läuft im Rechenzentrum der Organisation, oft an das interne Verzeichnis angebunden, und föderiert nach außen zu Cloud-Diensten.
- **Cloud**: Der IdP ist ein Cloud-Identitätsdienst; Verzeichnis und Föderation werden als Dienst betrieben.
- **Hybrid**: Das interne Verzeichnis synchronisiert sich mit einem Cloud-IdP, oder beide laufen während einer Migration parallel. Hybrid ist häufig anzutreffen und erfordert eine sorgfältige Kontrolle der Synchronisationsverbindung, da sie zwei Vertrauensdomänen verbindet.

### Provisionierung mit SCIM

Föderation übernimmt die Anmeldung, doch viele SaaS-Anwendungen benötigen weiterhin einen Kontodatensatz. **SCIM** (System for Cross-domain Identity Management) automatisiert die Erstellung, Aktualisierung und Deaktivierung von Konten vom IdP zum SaaS-Dienst. **Just-in-time-Provisionierung** legt das Konto bei der ersten Anmeldung anhand von Assertion-Attributen an, kann es später aber meist nicht wieder löschen. SCIM schließt diese Lücke.

### Risiken

- Ein kompromittierter IdP öffnet jeden angebundenen Dienst; schützen Sie ihn mit phishing-resistenter MFA für Admins, Überwachung und strengem Change Control.
- Gestohlene Token oder Sitzungs-Cookies können wiederverwendet werden; setzen Sie kurze Token-Laufzeiten ein und binden Sie Token, wo unterstützt.
- Eine fehlkonfigurierte Vertrauensstellung, etwa das Akzeptieren unsignierter Assertions oder einer falschen Audience, erlaubt Angreifern das Fälschen von Anmeldungen.
- Consent Phishing in OAuth: Benutzer gewähren einer bösartigen App weitreichende Scopes; schränken Sie ein, welche Apps Benutzer genehmigen dürfen.

### Auswahl zwischen SAML und OIDC

Unterstützt ein Anbieter beides, richtet sich die Wahl meist nach dem Anwendungstyp. Browserbasierte Unternehmensanwendungen funktionieren mit beiden gut, und SAML ist bei älteren SaaS-Produkten oft der Standard. Mobile Apps, Single-Page Applications und Dienste, die auch APIs aufrufen, passen besser zu OIDC, weil derselbe Authorization Server ID-Token für die Anmeldung und Access-Token für API-Aufrufe ausgibt. Unabhängig vom Protokoll sind die Sicherheitsprüfungen dieselben: signierte Token, korrekte Audience, kurze Laufzeiten und ein geschützter Identity Provider.

## So funktioniert es in der Praxis

### Die Entscheidung für das HR-SaaS

```text
Protokoll:      SAML 2.0 (Anbieter unterstützt es; OIDC in diesem Produkt nicht verfügbar)
IdP:            unternehmensweiter Cloud-IdP mit phishing-resistenter MFA
Attribute:      Mitarbeitenden-ID, E-Mail, Abteilung (nicht mehr als das SaaS benötigt)
Provisionierung: SCIM vom IdP; lokale Passwörter im HR-SaaS deaktiviert
Austritte:      Konto beim IdP deaktiviert -> SCIM deaktiviert SaaS-Konto innerhalb von Minuten
Notfall:        ein lokaler Break-Glass-Admin im SaaS, Passwort im Tresor, Alarmierung bei Nutzung
Überprüfung:    Ablaufdatum des Signaturzertifikats überwacht; jährliche Prüfung der Trust-Einstellungen
```

### Eine Anmeldung Schritt für Schritt

1. Ein Mitarbeitender öffnet die URL des HR-SaaS.
2. Das SaaS leitet den Browser mit einer SAML-Anfrage zum Unternehmens-IdP um.
3. Der IdP authentifiziert den Mitarbeitenden mit MFA und wendet Regeln für bedingten Zugriff an.
4. Der IdP sendet eine signierte Assertion für die Audience des HR-SaaS zurück.
5. Das SaaS prüft Signatur, Audience und Gültigkeitszeitraum und startet dann eine Sitzung.

:::predict Ein SaaS-Anbieter ändert nach einer Produktaktualisierung seine SAML-Anbindung. Bei der ersten Testanmeldung wird eine signierte Assertion für eine andere Anwendungszielgruppe vorgelegt. Darf der Dienst diese Assertion annehmen?
Nein. Der Dienst muss sie zurückweisen, weil die Zielgruppe nicht diese SaaS-Anwendung bezeichnet, auch wenn die Assertion eine gültige Signatur hat. Die für die Anwendung verantwortliche Person sollte die Einführung anhalten, die konfigurierten Entitätskennungen mit den dokumentierten Integrationswerten des Anbieters vergleichen und mit einem Konto ohne Verwaltungsrechte testen. Prüfen Sie vor der Freigabe für die Belegschaft die Signaturprüfung, den Aussteller, die Zielgruppe, das Ziel, die Zeitstempel und die vorgesehene Kennung des Subjekts. Bestätigen Sie, dass die Assertion nur benötigte Attribute enthält. Ein Test, der lediglich eine Einstiegsseite erreicht, reicht nicht aus, wenn dabei Identität und Zugriffsergebnis ungeprüft bleiben. Halten Sie die vorherige Konfiguration für einen kontrollierten Rückweg bereit und dokumentieren Sie, wer die Änderung genehmigt hat. Prüfen Sie nach der Einführung fehlgeschlagene Anmeldungen und unerwartete Kontoerstellungen. Bei einer Föderation übernimmt der Identitätsanbieter die Authentifizierung. Die vertrauende Anwendung muss die Assertion dennoch korrekt prüfen und ihre eigenen Berechtigungsregeln anwenden.
:::

```oca-lab
{
  "id": "cissp-5-3-fed-branch-v1",
  "type": "branch",
  "title": "Eine Föderationsänderung prüfen",
  "start": "audience",
  "nodes": {
    "audience": {
      "prompt": "Nach einer Aktualisierung nennt eine signierte SAML-Assertion eine andere SaaS-Zielgruppe. Was sollte die für die Anwendung verantwortliche Person tun?",
      "choices": [
        {
          "label": "Assertion zurückweisen und die konfigurierte Zielgruppe vor der Einführung überprüfen.",
          "verdict": "best",
          "outcome": "Die Anmeldung mit abweichender Zielgruppe wird bis zur Prüfung blockiert.",
          "explain": "Eine gültige Signatur macht eine für einen anderen Dienst bestimmte Assertion nicht zulässig.",
          "next": "attributes"
        },
        {
          "label": "Annehmen, weil die Signatur gültig ist.",
          "verdict": "avoid",
          "outcome": "Der Dienst könnte eine für eine andere Zielgruppe bestimmte Assertion annehmen.",
          "explain": "Signatur- und Zielgruppenprüfung erfüllen unterschiedliche Aufgaben."
        }
      ]
    },
    "attributes": {
      "prompt": "Die Zielgruppe ist korrigiert. Die Assertion enthält außerdem Felder für Lohnabrechnung und Wohnanschrift, die das SaaS nicht verwendet. Was ist der nächste Prüfschritt?",
      "choices": [
        {
          "label": "Nicht benötigte Attribute entfernen und die Anmeldung mit einem Konto mit geringen Rechten testen.",
          "verdict": "best",
          "outcome": "Die Anbindung übermittelt weniger Daten und bestätigt das vorgesehene Zugriffsergebnis.",
          "explain": "Ein kontrollierter Test prüft sowohl die Identitätszuordnung als auch die Datenminimierung."
        },
        {
          "label": "Zusätzliche Felder für mögliche künftige Funktionen beibehalten.",
          "verdict": "avoid",
          "outcome": "Nicht benötigte personenbezogene Daten überschreiten weiterhin die Vertrauensgrenze.",
          "explain": "Die Attribute müssen auf den dokumentierten Bedarf der Anwendung begrenzt sein."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **OAuth allein als Authentifizierung verwenden.** OAuth dient der Autorisierung; nutzen Sie OIDC für die Anmeldung.
- **Anmeldung föderieren, aber Deprovisionierung weglassen.** Ohne SCIM oder einen anderen Prozess bleiben Konten im SaaS bestehen.
- **Lokale Passwörter nach der Föderation aktiviert lassen.** Benutzer und Angreifer umgehen damit den IdP.
- **Zu viele Attribute senden.** Teilen Sie nur das, was der Dienst benötigt.
- **Zertifikatsrotation vergessen.** Abgelaufene Signaturzertifikate blockieren die Anmeldung für alle.
- **Den IdP unzureichend schützen.** Er wird zum Schlüssel für jeden verbundenen Dienst.
:::

:::exam-lens Prüfungsschwerpunkt
- Die Rollen von Identity Provider und Relying Party in der Föderation erklären.
- SAML, OAuth 2.0 und OpenID Connect vergleichen und ein Protokoll für ein Szenario auswählen.
- On-Premises-, Cloud- und Hybrid-Föderationsmodelle beschreiben.
- Erläutern, wie SCIM-Provisionierung die föderierte Anmeldung ergänzt.
- Risiken der Föderation und ihre Kontrollen benennen.
:::

## Zusammenfassung

- Föderation ermöglicht es einer Relying Party, der signierten Assertion eines Identity Providers zu vertrauen.
- SAML ist XML-basiertes Unternehmens-SSO; OAuth 2.0 delegiert Autorisierung; OIDC ergänzt Authentifizierung.
- Föderation kann On-Premises, in der Cloud oder hybrid betrieben werden; Hybrid verbindet zwei Vertrauensdomänen.
- SCIM automatisiert die Erstellung und Entfernung von Konten im Dienst.
- Deaktivieren Sie lokale Passwörter und halten Sie ein überwachtes Break-Glass-Konto vor.
- Schützen Sie den IdP und seine Signaturschlüssel als kritische Assets.
