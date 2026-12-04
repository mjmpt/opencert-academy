---
id: ccsp-l-2.3
exam: isc2-ccsp
lang: de
title: "Datensicherheitstechnologien: Verschlüsselung, Schlüsselverwaltung und Hashing"
summary: "Wie Sie Verschlüsselung und Schlüsselverwaltung auf Cloud-Daten at rest, in transit und in use anwenden, Schlüsselbesitzmodelle auswählen, Hashing für Integrität und Nichtabstreitbarkeit nutzen sowie Schlüssel, Secrets und Zertifikate verwalten."
---

## Szenario

Ein Zahlungsabwickler verlagert sein Transaktionsarchiv (acht Jahre an Datensätzen) und seine Live-API in eine Public Cloud. Regulierungsbehörden verlangen starke Verschlüsselung, der Risikoausschuss des Unternehmens möchte die Zusicherung, dass Anbieterpersonal keine Daten lesen kann, Prüfer benötigen den Nachweis, dass archivierte Datensätze nicht verändert wurden, und Entwickler fügen weiterhin Datenbankpasswörter in Chat-Kanäle ein. Der Cloud-Sicherheitsarchitekt muss das Konzept für Verschlüsselung, Schlüssel, Hashing und Secrets entwerfen.

## Was Sie wissen müssen

### Verschlüsselung at rest, in transit und in use

- **At rest**: Speicher, Datenbanken und Backups werden verschlüsselt, typischerweise mit AES-256. Die meisten Anbieter verschlüsseln standardmäßig mit Anbieterschlüsseln; Kunden erhöhen die Kontrolle durch kundenseitig verwaltete Schlüssel.
- **In transit**: TLS (1.2 oder 1.3) für alle Verbindungen, einschließlich zwischen Diensten innerhalb der Cloud; IPsec oder private Verbindungen für die Standortanbindung; Mutual TLS, wenn sich beide Seiten authentifizieren müssen.
- **In use**: **Confidential Computing** nutzt hardwarebasierte Trusted Execution Environments, um Daten während der Verarbeitung im Arbeitsspeicher verschlüsselt zu halten und so das erforderliche Vertrauen in Administratoren und den Hypervisor des Anbieters zu verringern.

### Schlüsselbesitzmodelle

| Modell | Wer hält die Schlüssel | Kontrolle | Abwägung |
|---|---|---|---|
| Anbieterverwaltet | Anbieter | Geringste Kundenkontrolle | Am einfachsten |
| Kundenseitig verwaltet im Anbieter-KMS | Anbieterinfrastruktur, Kunde steuert Richtlinien | Rotation, Widerruf, Audit | Anbieter betreibt weiterhin das KMS |
| Kundenseitig bereitgestellt / Bring Your Own Key (BYOK) | Kunde erzeugt und importiert Schlüssel | Kontrolle über Schlüsselherkunft | Schlüssel verbleiben nach dem Import im Anbieter-KMS |
| Hold Your Own Key / External Key Management (HYOK) | Eigenes HSM oder eigener Schlüsseldienst des Kunden außerhalb des Anbieters | Stärkste Trennung | Verfügbarkeit hängt vom externen System ab; zusätzliche Latenz |

**HSMs**, die nach **FIPS 140** (aktuell FIPS 140-3) validiert sind, schützen Schlüssel in Hardware. Envelope Encryption ist das übliche Muster: Daten werden mit Datenschlüsseln verschlüsselt, Datenschlüssel wiederum mit einem Key Encryption Key im KMS oder HSM.

### Schlüssellebenszyklus

NIST SP 800-57 beschreibt den Schlüssellebenszyklus: mit zugelassenen Verfahren erzeugen, sicher verteilen, geschützt speichern, nur für den vorgesehenen Zweck verwenden, planmäßig rotieren (Cryptoperiod), bei Kompromittierung widerrufen, bei Bedarf für die Entschlüsselung alter Daten archivieren und sicher vernichten. Wenden Sie **Funktionstrennung** (Schlüsselverwalter sind keine Datenadministratoren) und **Vier-Augen-Prinzip** (Dual Control) für kritische Vorgänge wie die Schlüsselvernichtung an.

### Hashing

Ein **kryptografischer Hash** (SHA-256, SHA-3) erzeugt einen Prüfwert fester Länge; jede Änderung der Daten verändert den Prüfwert. Anwendungsfälle:

- **Integrität**: Hashes archivierter Datensätze speichern und später überprüfen.
- **Nichtabstreitbarkeit**: Hashing mit **digitalen Signaturen** kombinieren (der private Schlüssel des Absenders signiert den Hash), sodass der Unterzeichner den Datensatz nicht glaubwürdig abstreiten kann. Einfache Hashes allein bieten keine Nichtabstreitbarkeit, da jeder sie berechnen kann.
- **Passwortspeicherung** verwendet dedizierte langsame Algorithmen (bcrypt, scrypt, Argon2, PBKDF2) mit Salts, keine schnellen Hashes.

### Verwaltung von Schlüsseln, Secrets und Zertifikaten

- **Secrets Manager** speichern Passwörter, API-Tokens und Verbindungszeichenfolgen mit Zugriffskontrolle, Versionierung, Audit-Protokollierung und Rotation.
- **Zertifikatsverwaltung**: Ausstellung und Erneuerung automatisieren, Ablaufdaten nachverfolgen, private Schlüssel schützen und nach Möglichkeit kurze Laufzeiten verwenden.
- **Keine Secrets in Code, Images, Tickets oder Chats.** Scannen Sie Repositories auf offengelegte Secrets und rotieren Sie jeden Fund.

### Auswahl eines Schlüsselmodells nach Risiko

Gehen Sie von der Bedrohung aus, der Sie begegnen möchten. Geht es um verlorene Datenträger oder die Hardware-Entsorgung beim Anbieter, reicht eine anbieterverwaltete Verschlüsselung aus. Müssen Sie Prüfern nachweisen, wer Schlüssel verwenden darf, diese nach eigenem Zeitplan rotieren und Zugriffe schnell widerrufen können, nutzen Sie kundenseitig verwaltete Schlüssel im KMS des Anbieters mit HSM-Absicherung. Besteht die Sorge vor erzwungenem Zugriff oder Insider-Zugriff beim Anbieter oder verlangt eine Regulierungsbehörde Schlüssel außerhalb des Anbieters, verwenden Sie External Key Management und akzeptieren dabei, dass Ihr Schlüsseldienst kritisch für die Verfügbarkeit wird. Setzen Sie das stärkste Modell nur dort ein, wo Datenklassifizierung und Bedrohungslage es rechtfertigen, da jede höhere Stufe Kosten und Betriebsrisiko steigert. Dokumentieren Sie die Entscheidung je Datenkategorie.

## So funktioniert es in der Praxis

Das Konzept des Architekten für den Zahlungsabwickler:

1. **Live-API-Daten**: Datenbank mit kundenseitig verwalteten Schlüsseln im Anbieter-KMS verschlüsselt, HSM-gestützt; extern TLS 1.2+, zwischen internen Diensten Mutual TLS.
2. **Tokenisierung von Kartendaten** (siehe Lektion zur Verschleierung), damit Kartennummern nur selten im Klartext vorliegen.
3. **Archiv**: Speicherung der Datensätze im Objektspeicher mit Object Lock; jeder Tages-Batch wird mit SHA-256 gehasht, der Batch-Hash mit einem Signierschlüssel in einem HSM signiert, und Signatur sowie Hash werden in einem separaten Konto abgelegt.
4. **Schutz vor Anbieterzugriff**: Der sensibelste Datensatz nutzt einen externen Schlüsselmanager (HYOK), sodass Anbieterpersonal ohne den Schlüsseldienst des Unternehmens nicht entschlüsseln kann; der Risikoausschuss akzeptiert die zusätzliche Latenz ausschließlich für diesen Datensatz.
5. **Secrets**: Datenbankzugangsdaten im Secrets Manager mit automatischer Rotation alle 30 Tage; Repository-Scans blockieren Commits mit Secrets; ein Chat-Bot warnt, wenn eine Secret-ähnliche Zeichenfolge gepostet wird.

Integritätsprüfung eines archivierten Batches:

```bash
sha256sum batch-2026-11-23.parquet
# compare with stored digest, then verify the signature over the digest
openssl dgst -sha256 -verify archive-signing-pub.pem \
  -signature batch-2026-11-23.sig batch-2026-11-23.digest
```

Prüfer können nun jeden archivierten Batch unabhängig verifizieren.

### Krypto-Agilität

Algorithmen werden mit der Zeit schwächer, und Quantencomputer bedrohen künftig einige Public-Key-Algorithmen. Planen Sie für **Krypto-Agilität**: Halten Sie fest, wo welcher Algorithmus eingesetzt wird (ein kryptografisches Inventar), nutzen Sie Bibliotheken und Dienste, die einen Wechsel von Algorithmen und Schlüssellängen erlauben, und folgen Sie den NIST-Leitlinien zu Übergängen, einschließlich Post-Quanten-Algorithmen, sobald diese standardisiert und von Anbietern unterstützt werden.

## Häufige Fehler

- **Sich auf die Standardverschlüsselung des Anbieters verlassen, wenn Kontrolle gefordert ist.** Verwenden Sie kundenseitig verwaltete oder externe Schlüssel, wo Richtlinien dies verlangen.
- **Hashes ohne Signaturen für Nichtabstreitbarkeit einsetzen.** Jeder kann einen Hash neu berechnen. Signieren Sie ihn.
- **Schnelle Hashes für Passwörter verwenden.** Sie lassen sich schnell knacken. Nutzen Sie gesalzene, langsame Passwort-Hash-Verfahren.
- **Schlüssel und Daten durch dieselben Personen verwalten lassen.** Trennen Sie die Aufgaben.
- **Secrets in Code oder Chat ablegen.** Sie verbreiten sich und bleiben bestehen. Nutzen Sie einen Secrets Manager und Scans.
- **Fehlendes kryptografisches Inventar.** Algorithmuswechsel lassen sich nicht mehr planen.

- **Rotation, die nie stattfindet.** Die Schlüsselrotation ist geplant, aber nicht automatisiert, sodass Schlüssel jahrelang im Einsatz bleiben. Automatisieren Sie die Rotation und überwachen Sie das Schlüsselalter.

## Prüfungsschwerpunkt

- Verschlüsselung at rest, in transit und in use anwenden, einschließlich Confidential Computing.
- Schlüsselbesitzmodelle (anbieterverwaltet, kundenseitig verwaltet, BYOK, HYOK) und HSMs auswählen.
- Den Schlüssellebenszyklus mit Funktionstrennung und Dual Control steuern.
- Hashing für Integrität und Signaturen für Nichtabstreitbarkeit nutzen.
- Schlüssel, Secrets und Zertifikate sicher verwalten.

## Zusammenfassung

- Überall verschlüsseln; die Schlüsselkontrolle bestimmt, wer Daten lesen kann.
- HYOK und HSMs bieten die stärkste Trennung bei Abwägungen hinsichtlich der Verfügbarkeit.
- Schlüssel durchlaufen einen Lebenszyklus von der Erzeugung bis zur Vernichtung.
- Hashes belegen Integrität; Signaturen ergänzen Nichtabstreitbarkeit.
- Secrets und Zertifikate erfordern verwaltete Speicherung, Rotation und Überwachung.
