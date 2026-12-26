---
id: cissp-l-5.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.2
lang: de
title: Eine Identifikations- und Authentifizierungsstrategie entwerfen
summary: Gruppen und Rollen, Authentifizierungsfaktoren und biometrische Fehler, MFA, NIST-Assurance-Levels, Sitzungsverwaltung, Registrierung
  und Proofing, Credential-Management, SSO, JIT-Zugriff sowie Identitäten für Geräte und Dienste.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/4/final
  title: SP 800-63-4, Digital Identity Guidelines (NIST)
  checked: 2026-11-25
  expect:
  - digital identity
- url: https://csrc.nist.gov/pubs/sp/800/63/b/4/final
  title: SP 800-63B-4, Authentication and Authenticator Management (NIST)
  checked: 2026-11-25
  expect:
  - authenticator
- url: https://csrc.nist.gov/glossary/term/biometrics
  title: Biometrics (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - biometric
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
Eine Privatbank setzt sich für das nächste Jahr drei Ziele. Kunden sollen sich ohne Passwörter anmelden können. Mitarbeitende sollen eine einzige Anmeldung für alle internen Anwendungen nutzen, mit strengeren Prüfungen bei Zahlungsfreigaben. Und die 300 Servicekonten für Batch-Jobs, von denen viele Passwörter in Skripten speichern, dürfen keine gemeinsamen statischen Geheimnisse mehr verwenden. Der CISO bittet die Identitätsarchitektin um eine einheitliche Strategie für Personen, Geräte und Dienste. Die Architektin beginnt mit den NIST Digital Identity Guidelines und baut die Strategie rund um Assurance-Levels, die Wahl geeigneter Authentifikatoren und das Lebenszyklusmanagement auf.
:::

## Was Sie wissen müssen

### Identifikation versus Authentifizierung

**Identifikation** ist die Behauptung einer Identität: ein Benutzername, eine E-Mail-Adresse, eine Kundennummer. **Authentifizierung** beweist diese Behauptung. Eine Strategie muss beides festlegen: wie Identitäten angelegt und benannt werden und wie sie bei jeder Anmeldung nachgewiesen werden.

### Registrierung, Proofing und Einrichtung

Bevor ein Berechtigungsnachweis ausgestellt wird, muss die Organisation wissen, an wen sie ihn ausgibt. **Identity Proofing** erhebt und prüft Nachweise, etwa durch Kontrolle amtlicher Ausweisdokumente, Datenbankabgleiche oder persönliche Verifizierung. NIST SP 800-63-4 beschreibt **Identity Assurance Levels (IAL)**: Höhere Stufen erfordern stärkere Nachweise und eine gründlichere Verifizierung. Eine Bank, die online Konten eröffnet, benötigt ein starkes Proofing; eine Newsletter-Anmeldung benötigt keines.

### Authentifizierungsfaktoren

| Faktor | Beispiele | Hinweise |
|---|---|---|
| Wissen (Something you know) | Passwort, Passphrase, PIN | Phishing-anfällig und erratbar; NIST bevorzugt Länge und Prüfungen auf kompromittierte Passwörter statt Komplexitätsregeln und erzwungener Rotation |
| Besitz (Something you have) | Authenticator-App, Hardware-Sicherheitsschlüssel, Smartcard, Passkey auf einem Gerät | Stärke variiert; Einmalcodes können per Phishing abgegriffen werden, kryptografische Authentifikatoren widerstehen Phishing |
| Inhärenz (Something you are) | Fingerabdruck, Gesicht, Iris, Stimme | Aktiviert meist einen lokalen Authenticator; lässt sich bei Kompromittierung nicht ändern |

Zusätzlicher Kontext wie Standort, Gerätezustand oder Verhalten wird häufig als Risikosignal genutzt, nicht aber als eigenständiger Faktor. **Multi-Faktor-Authentifizierung (MFA)** kombiniert unterschiedliche Faktortypen. Zwei Passwörter sind keine MFA.

### Biometrische Genauigkeit

Biometrische Systeme machen zwei Arten von Fehlern:

- **False Rejection Rate (FRR)**, Fehler 1. Art: Ein berechtigter Benutzer wird abgewiesen. Das stört die Benutzer.
- **False Acceptance Rate (FAR)**, Fehler 2. Art: Ein Angreifer wird akzeptiert. Aus Sicherheitssicht ist das der gravierendere Fehler.
- **Crossover Error Rate (CER)** oder Equal Error Rate: Die Einstellung, bei der FRR und FAR gleich groß sind. Eine niedrigere CER bedeutet ein genaueres System und dient dem Produktvergleich.

Wird die Empfindlichkeit erhöht, sinkt die FAR, aber die FRR steigt. Hochsicherheitsbereiche nehmen mehr falsche Abweisungen in Kauf, um falsche Akzeptanzen sehr niedrig zu halten.

### Authentication Assurance

NIST SP 800-63B-4 definiert **Authentication Assurance Levels (AAL)**. Höhere Stufen verlangen MFA und auf der höchsten Stufe hardwaregestützte, phishing-resistente Authentifikatoren. **Phishing-Resistenz** ist heute entscheidend: FIDO2-Sicherheitsschlüssel und Passkeys sowie PIV- oder Smartcard-Zertifikate binden die Anmeldung an die echte Website, sodass eine gefälschte Seite sie nicht wiederverwenden kann.

### Sitzungsverwaltung

Authentifizierung ist kein einmaliges Ereignis. Sitzungen benötigen Inaktivitäts- und absolute Timeouts, den Schutz von Sitzungstoken (sichere Cookies, wo möglich Bindung an das Gerät), eine erneute Authentifizierung bei sensiblen Aktionen wie einer Zahlungsfreigabe sowie eine zuverlässige Abmeldung, die Token auf dem Server invalidiert.

### Gruppen, Rollen und Skalierung

Berechtigungen an Einzelpersonen zu vergeben, skaliert nicht. **Gruppen** und **Rollen** ermöglichen es Administratoren, Zugriff einmalig für eine Arbeitsfunktion zu gewähren. Die Identitätsstrategie definiert, wer für jede Rolle verantwortlich ist, wie Personen Rollen zugewiesen werden und wie oft die Mitgliedschaft überprüft wird.

### Credential-Management

- Benutzerpasswörter auf Serverseite ausschließlich als gesalzene, langsame Hashes speichern.
- Enterprise-Passwort-Tresore für gemeinsam genutzte administrative Zugangsdaten einsetzen, inklusive Checkout und Rotation.
- Hartcodierte Geheimnisse aus Code und Skripten entfernen; Secret Manager verwenden.
- Für Dienste und Workloads **Managed Identities**, Zertifikate oder **Workload Identity Federation** bevorzugen, die kurzlebige Zugangsdaten statt statischer Schlüssel ausgeben.

### SSO, Federation und Just-in-time-Zugriff

**Single Sign-on** ermöglicht es Benutzern, sich einmal bei einem Identity Provider zu authentifizieren und viele Anwendungen zu erreichen. Es reduziert Passwort-Wildwuchs und macht MFA sowie den Austrittsprozess konsistent, konzentriert aber das Risiko auf den Identity Provider, der den stärksten Schutz benötigt. **Federation** erweitert SSO über Organisationsgrenzen hinweg. **Just-in-time-Zugriff (JIT)** gewährt höhere Rechte nur bei Bedarf und entzieht sie danach automatisch wieder, was das Zeitfenster für Missbrauch verkleinert.

## So funktioniert es in der Praxis

### Die Strategie der Bank auf einer Seite

```text
Kunden
  Proofing: Online-Prüfung des Ausweisdokuments + Abgleich mit Bankdatensatz (höheres IAL für neue Konten)
  Anmeldung: Passkeys auf dem Smartphone des Kunden; Fallback über App-basierte Freigabe
  Zahlungen: erneute Authentifizierung mit dem Passkey bei neuen Zahlungsempfängern

Mitarbeitende
  Proofing: HR-Onboarding mit persönlicher Ausweisprüfung
  Anmeldung: SSO mit phishing-resistenter MFA (Sicherheitsschlüssel oder Plattform-Passkeys)
  Zahlungen: Step-up-Re-Authentifizierung für Freigaben; 15-Minuten-Inaktivitäts-Timeout
  Admins:   getrennte Admin-Identitäten, JIT-Rechteerweiterung über PAM, Sitzungsaufzeichnung

Dienste und Geräte
  Batch-Jobs: Managed Identities oder Zertifikate; keine Passwörter in Skripten
  Geräte:     Zertifikate aus der PKI der Bank, geprüft beim Netzwerkzugriff
  Geheimnisse: zentraler Secret Manager, automatische Rotation, protokollierter Zugriff
```

### Vergleich von Authentifikatoren für Mitarbeitende

| Authenticator | Phishing-resistent | Aufwand für Benutzer | Hinweise |
|---|---|---|---|
| Nur Passwort | Nein | Gering | Für Mitarbeitende nicht akzeptabel |
| SMS-Code | Nein | Mittel | Anfällig für SIM-Swapping und Phishing |
| Code aus Authenticator-App | Nein | Mittel | Besser als SMS; weiterhin anfällig für Phishing |
| Push mit Nummernvergleich | Teilweise | Gering | Verringert Push-Fatigue-Angriffe |
| FIDO2-Schlüssel oder Passkey | Ja | Gering | Bevorzugt für Mitarbeitende und Admins |

:::predict Eine Lohnbuchhalterin erhält eine unerwartete Genehmigungsaufforderung, obwohl sie gerade keinen Vorgang ausführt. Danach meldet eine Führungskraft dieselbe Aufforderung auf einem zweiten Gerät. Was sollte das Identitätsteam empfehlen?
Weisen Sie die Buchhalterin an, die Anfrage abzulehnen und über den genehmigten Meldeweg zu melden. Die Führungskraft sollte ebenso vorgehen. Das Identitätsteam sollte die Anmelde- und Genehmigungsprotokolle prüfen, bevor es Zugangsdaten zurücksetzt oder Berechtigungen ändert. Wiederholte Aufforderungen belegen einen von den Nutzenden nicht ausgelösten Authentifizierungsvorgang. Sie sind kein Grund, aus Bequemlichkeit eine Anfrage zu genehmigen. Zeigen die Protokolle eine erfolgreiche Anmeldung, widerrufen Sie die betreffenden Sitzungen und untersuchen Sie das Konto nach dem Vorfallsverfahren. Prüfen Sie, ob das Konto privilegierte Rechte oder Zahlungsfreigaben hat, denn die Auswirkung hängt sowohl von der Berechtigung als auch von der Authentifizierung ab. Bevorzugen Sie für Mitarbeitende und Administrierende phishingresistente Authentifikatoren wie Sicherheitsschlüssel oder Passkeys. Prüfen Sie Wiederherstellungswege ebenso streng, denn eine schwache Ausweichmethode kann eine starke Hauptmethode unterlaufen. Erklären Sie außerdem, wie Nutzende solche Aufforderungen melden, und stellen Sie sicher, dass der Helpdesk sie nie nach Einmalcodes fragt. Dokumentieren Sie das Ergebnis und passen Sie die Alarmbearbeitung so an, dass wiederholte, nicht angeforderte Aufforderungen zeitnah eine Fachkraft erreichen.
:::

:::warning Häufige Fehler
- **Zwei Wissensfaktoren als MFA bezeichnen.** Ein Passwort und eine Sicherheitsfrage gehören zum selben Faktortyp.
- **Häufige Passwortwechsel erzwingen.** Die NIST-Empfehlung bevorzugt lange Passphrasen, Prüfungen auf Datenlecks und eine Änderung bei Hinweisen auf eine Kompromittierung.
- **SSO als Schwäche behandeln statt den IdP zu schützen.** SSO ist stark, wenn der Identity Provider über phishing-resistente MFA und Überwachung verfügt.
- **Nicht-menschliche Identitäten ignorieren.** Servicekonten und API-Schlüssel übersteigen oft die Zahl menschlicher Konten und tragen hohe Berechtigungen.
- **Proofing überspringen.** Ein starker Authenticator, der an die falsche Person ausgegeben wird, schützt nichts.
- **Biometrie in Hochsicherheitsbereichen auf Komfort einstellen.** Optimieren Sie auf eine niedrige FAR, wenn das Asset es erfordert.
:::

:::exam-lens Prüfungsschwerpunkt
- Identifikation, Authentifizierung und Identity Proofing unterscheiden.
- Authentifikatoren nach Faktortyp klassifizieren und ihre Phishing-Resistenz bewerten.
- FRR, FAR und CER interpretieren und eine biometrische Einstellung auswählen.
- Sitzungsverwaltung und Step-up-Authentifizierung entwerfen.
- Credential-Management für Personen, Geräte und Dienste empfehlen, einschließlich SSO und JIT-Zugriff.
:::

## Zusammenfassung

- Identifikation beansprucht eine Identität, Authentifizierung beweist sie, und Proofing findet vor der Ausgabe von Berechtigungsnachweisen statt.
- MFA kombiniert verschiedene Faktortypen; phishing-resistente Authentifikatoren sind die stärkste Wahl.
- Die FAR (Fehler 2. Art) ist der sicherheitskritische biometrische Fehler; eine niedrigere CER steht für das bessere System.
- Sitzungen brauchen Timeouts, Token-Schutz und Step-up-Prüfungen für sensible Aktionen.
- Dienste und Geräte benötigen verwaltete, kurzlebige Berechtigungsnachweise statt statischer Geheimnisse.
- SSO und JIT-Zugriff verringern das Risiko, wenn der Identity Provider gut geschützt ist.
