---
id: cissp-l-8.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.5
lang: de
title: Richtlinien und Standards für sicheres Programmieren definieren und anwenden
summary: Häufige Quellcode-Schwächen, Praktiken für sicheres Programmieren wie Eingabevalidierung, Ausgabekodierung und parametrisierte Abfragen,
  sicheres API-Design sowie Software-Defined Security, umgesetzt in Standards, denen Entwickler folgen und die Tools prüfen können.
origin: ai-draft
sources:
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-25
  expect:
  - web application security risks
- url: https://owasp.org/API-Security/
  title: OWASP API Security Project (OWASP)
  checked: 2026-11-25
  expect:
  - api security
- url: https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html
  title: Input Validation Cheat Sheet (OWASP)
  checked: 2026-11-25
  expect:
  - input validation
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
Die drei Entwicklungsteams eines Einzelhandelsunternehmens schreiben Code jeweils auf ihre eigene Weise. Eine Sicherheitsprüfung ihrer Anwendungen findet SQL-Befehle aus String-Verkettung im Code des einen Teams, ungefilterte Benutzereingaben direkt in Webseiten bei einem anderen und eine API, die die Bestellung jedes beliebigen Kunden zurückgibt, wenn man die Bestellnummer in der URL ändert. Die Entwicklungsleitung bittet den Sicherheitsarchitekten, einen gemeinsamen Standard für sicheres Programmieren für alle Teams zu verfassen, kurz genug zum Lesen, spezifisch genug für automatisierte Prüfungen und untermauert mit Beispielen. Diese Lektion behandelt die häufigen Schwächen, die Praktiken zu ihrer Vermeidung und wie daraus ein Standard entsteht.
:::

## Was Sie wissen müssen

### Warum ein Standard

Entwickler machen überall dieselben Fehler, weil dieselben Muster leicht falsch umgesetzt werden. Ein **Standard für sicheres Programmieren** legt Regeln für die verwendeten Sprachen und Frameworks fest, bietet sichere Muster und Beispiele und wird durch Code Reviews und automatisierte Tools durchgesetzt. Die OWASP Top 10 sind ein Sensibilisierungsdokument über die kritischsten Sicherheitsrisiken bei Webanwendungen und ein häufiger Ausgangspunkt, jedoch für sich allein kein vollständiger Standard.

### Häufige Quellcode-Schwächen

| Schwäche | Was schiefgeht | Prävention |
|---|---|---|
| Injection (SQL, Command, LDAP) | Nicht vertrauenswürdige Eingaben werden als Code interpretiert | Parametrisierte Abfragen, sichere APIs, Eingabevalidierung |
| Cross-Site Scripting (XSS) | Nicht vertrauenswürdige Eingaben werden im Browser als Skript ausgeführt | Kontextbezogene Ausgabekodierung, Templates mit standardmäßigem Escaping, Content Security Policy |
| Fehlerhafte Zugriffskontrolle | Benutzer handeln außerhalb ihrer Berechtigungen, etwa durch Lesen fremder Datensätze | Serverseitige Autorisierungsprüfungen bei jeder Anfrage, Deny by Default |
| Kryptografische Fehler | Schwache oder fehlende Verschlüsselung, schlechtes Schlüsselmanagement | Zugelassene Algorithmen und Bibliotheken, TLS, Schlüsselmanagement |
| Unsicheres Design | Fehlende Sicherheitskontrollen im Design | Threat Modeling, Prinzipien für sicheres Design |
| Sicherheitsfehlkonfiguration | Standardwerte, ausführliche Fehlermeldungen, offene Speicher | Gehärtete Konfigurationen, automatisierte Prüfungen |
| Verwundbare Komponenten | Veraltete Bibliotheken mit bekannten Fehlern | SCA, Update-Richtlinie |
| Authentifizierungsfehler | Schwache Passwörter, fehlerhafte Sitzungsverwaltung | Bewährte Frameworks, MFA, sicheres Sitzungsmanagement |
| Integritätsfehler | Nicht vertrauenswürdige Updates oder Deserialisierung | Signierte Artefakte, sichere Deserialisierung |
| Server-Side Request Forgery | Server ruft vom Angreifer gewählte URLs ab | Allow-Listen für ausgehende Anfragen, Netzwerkkontrollen |

Weitere klassische Schwächen sind **Pufferüberläufe (Buffer Overflows)** in nicht speichersicheren Sprachen, **Race Conditions** (Time-of-Check zu Time-of-Use), **hartcodierte Zugangsdaten**, **unsachgemäße Fehlerbehandlung**, die Details preisgibt, und im Code belassene **Backdoors**.

### Eingabevalidierung

Das OWASP Input Validation Cheat Sheet empfiehlt, Eingaben so früh wie möglich auf der Serverseite mithilfe von **Allow-Listen** zu validieren, die festlegen, was zulässig ist (Typ, Länge, Format, Wertebereich), statt bekannte schädliche Muster blockieren zu wollen. Validierung mindert das Risiko, ersetzt aber nicht Ausgabekodierung und parametrisierte Abfragen; sie ist eine Schicht von mehreren.

### Ausgabekodierung

Daten, die in HTML, JavaScript, URLs oder andere Kontexte geschrieben werden, müssen für genau diesen Kontext kodiert werden, damit der Browser sie als Daten und nicht als Code behandelt. Moderne Frameworks erledigen vieles davon standardmäßig; der Standard sollte das Umgehen ohne Review verbieten.

### Sicheres API-Design

APIs legen Anwendungslogik direkt offen. Das OWASP API Security Project hebt Risiken wie **Broken Object Level Authorization** (Zugriff auf Objekte durch Ändern einer ID, wie im Szenario), fehlerhafte Authentifizierung, übermäßige Datenoffenlegung, fehlendes Rate Limiting und unzureichendes Inventar von API-Versionen hervor. Kontrollen:

- jede Anfrage für jedes Objekt serverseitig autorisieren;
- mit Standardprotokollen (OAuth 2.0 und OpenID Connect) authentifizieren;
- nur die benötigten Felder zurückgeben;
- Rate Limits und Quoten anwenden;
- Eingaben gegen ein Schema validieren;
- ein Inventar aller API-Versionen führen und alte Versionen abschalten.

### Praktiken für sicheres Programmieren

Über konkrete Schwächen hinaus gelten allgemeine Praktiken: minimale Rechte (Least Privilege) für Code und Dienstkonten, Fail Securely (Fehler verweigern den Zugriff), Verzicht auf Security by Obscurity, Einsatz bewährter Bibliotheken statt eigener Kryptografie, Speicherung von Geheimnissen in Secret Managern, Protokollierung von Sicherheitsereignissen ohne sensible Daten sowie einfacher und geprüfter Code.

### Software-Defined Security

**Software-Defined Security** bedeutet, dass Sicherheitskontrollen in Code und Konfiguration definiert und durchgesetzt werden: Policy as Code, Infrastructure as Code mit Sicherheitsprüfungen, automatisierte Leitplanken in Pipelines und in Templates definierte Sicherheitsgruppen. Der Programmierstandard gilt auch für diesen Code: Er wird wie Anwendungscode geprüft, getestet und versioniert.

### Den Standard wirksam machen

- Halten Sie ihn kurz und spezifisch für den Stack; verlinken Sie auf ausführliche Leitfäden.
- Geben Sie Beispiele nach dem Muster "So machen, nicht so".
- Setzen Sie Regeln mit Lintern und SAST-Regeln in IDE und Pipeline durch.
- Schulen Sie Entwickler und nutzen Sie Security Champions.
- Überprüfen und aktualisieren Sie ihn, wenn sich Frameworks und Bedrohungen ändern.

## So funktioniert es in der Praxis

### Auszüge aus dem Standard des Einzelhandelsunternehmens

```text
Regel DB-1:  Jeder Datenbankzugriff nutzt parametrisierte Abfragen oder die sicheren APIs des ORM.
             String-Verkettung mit Benutzereingaben in Abfragen lässt den Build fehlschlagen (SAST-Regel).

  Nicht erlaubt: query("SELECT * FROM orders WHERE id = " + orderId)
  Erforderlich:  query("SELECT * FROM orders WHERE id = ?", [orderId])

Regel WEB-2: Nutzen Sie die Auto-Escaping-Templates des Frameworks. Rohe HTML-Ausgabe erfordert
             einen Sicherheits-Review-Kommentar und eine Freigabe.

Regel API-1: Jeder Endpunkt, der eine Objekt-ID annimmt, prüft, ob der Aufrufer auf
             dieses Objekt zugreifen darf. Tests müssen einen benutzerübergreifenden Zugriffstest enthalten.

Regel IN-1:  Validieren Sie alle Eingaben serverseitig gegen eine Allow-Liste (Typ, Länge,
             Format, Bereich). Clientseitige Prüfungen dienen nur der Benutzerfreundlichkeit.

Regel SEC-3: Keine Secrets im Code oder in Konfigurationsdateien. Nutzen Sie den Secret Manager.
             Secrets-Scanning blockiert Commits.

Regel IAC-1: Infrastruktur-Templates müssen vor dem Merge Policy-Prüfungen bestehen (kein öffentlicher
             Speicher, Verschlüsselung aktiv, keine offenen Admin-Ports).
```

### Behebung der drei Befunde

Die SQL-Verkettung wird durch parametrisierte Abfragen ersetzt und durch eine neue SAST-Regel blockiert. Das XSS wird durch den Wechsel zu Auto-Escaping-Templates behoben. Die API-Lücke wird durch eine Autorisierungsprüfung auf Objektebene geschlossen, und ein benutzerübergreifender Test wird in die Testsuite aufgenommen, damit der Fehler nicht zurückkehrt.

:::predict Die statische Analyse der Einzelhandels-API ist erfolgreich. Für den neuen Endpunkt zur Auftragserstellung gibt es jedoch keinen Test, der zeigt, dass eine Kundin oder ein Kunde nicht den Auftrag einer anderen Person abrufen kann. Wie lautet das richtige Prüfergebnis?
Die Autorisierungsanforderung ist noch nicht überprüft. Ergänzen und führen Sie einen Test für kundenübergreifenden Zugriff auf den Endpunkt aus, bestätigen Sie, dass der Server unbefugte Zugriffe verweigert, und dokumentieren Sie das Ergebnis für die Veröffentlichung. Ein sauberer statischer Scan belegt keine Autorisierung auf Objektebene.
:::

Eine Programmierregel sollte den unsicheren Zustand, das erforderliche sichere Vorgehen und die Prüfmöglichkeit beschreiben. Eine Regel zu Kundendatensätzen kann zum Beispiel eine Autorisierungsprüfung an der Dienstgrenze und einen Test mit dem Konto einer zweiten Person verlangen. Eine Regel zum Datenbankzugriff kann die genehmigte Abfrageschnittstelle benennen und unsichere Verkettung in der automatisierten Analyse verhindern. Teams sollten angeben, wann eine Ausnahme zulässig ist, wer sie genehmigt und welche ersetzende Kontrolle gilt. Andernfalls könnten Entwickelnde unter Termindruck informelle Umgehungen schaffen. Schulungen sollten Beispiele aus dem Framework des Teams verwenden, damit die sichere Vorgehensweise im Arbeitsalltag praktikabel ist. Automatisierte Prüfungen erkennen wiederkehrende Muster. Prüfungen durch Personen bleiben für Entwurf und Geschäftslogik wichtig. Ein erfolgreiches Werkzeugergebnis beweist nicht, dass die richtige Person auf einen bestimmten Datensatz zugreifen darf. Für den Standard braucht es außerdem eine verantwortliche Person, die Framework-Änderungen, wiederkehrende Fehler und die Wirksamkeit der Werkzeuge überprüft. So bleiben Regeln aktuell und eine Checkliste ersetzt nicht das fachliche Urteil.

:::warning Häufige Fehler
- **Sich allein auf Eingabefilterung verlassen.** Nutzen Sie zusätzlich parametrisierte Abfragen und Ausgabekodierung.
- **Blocklisten für schädliche Zeichen.** Angreifer finden Umgehungen; nutzen Sie Allow-Listen.
- **Autorisierung nur in der Benutzeroberfläche.** APIs müssen jede Anfrage serverseitig prüfen.
- **Eigene Kryptografie schreiben.** Nutzen Sie geprüfte Bibliotheken und Standardalgorithmen.
- **Standards, die niemand prüfen kann.** Machen Sie Regeln durch Tools und Reviews testbar.
- **Infrastruktur- und Policy-Code vergessen.** Software-Defined Security erfordert dieselbe Disziplin.
:::

:::exam-lens Prüfungsschwerpunkt
- Häufige Quellcode-Schwächen und ihre Prävention identifizieren.
- Eingabevalidierung mit Allow-Listen, Ausgabekodierung und parametrisierte Abfragen erklären.
- Sicheres API-Design beschreiben, insbesondere Autorisierung auf Objektebene.
- Software-Defined Security und Policy as Code erklären.
- Beschreiben, wie ein Standard für sicheres Programmieren erstellt, durchgesetzt und gepflegt wird.
:::

## Zusammenfassung

- Ein Standard für sicheres Programmieren liefert klare, prüfbare Regeln für den eingesetzten Stack.
- Injection, XSS, fehlerhafte Zugriffskontrolle und verwundbare Komponenten sind führende Schwächen.
- Validieren Sie Eingaben mit Allow-Listen, kodieren Sie Ausgaben kontextgerecht und nutzen Sie parametrisierte Abfragen.
- APIs benötigen serverseitige Autorisierung für jedes Objekt, Standardauthentifizierung und Rate Limits.
- Software-Defined Security behandelt Richtlinien und Infrastruktur als geprüften, getesteten Code.
- Setzen Sie den Standard durch Schulungen, Reviews, Linter und Pipeline-Prüfungen durch.
