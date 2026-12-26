---
id: cissp-l-3.6
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.6
lang: de
title: Kryptografische Lösungen auswählen und festlegen
summary: Symmetrische, asymmetrische, elliptische Kurven- und quantenresistente Algorithmen, Hashing, Signaturen, PKI und der Lebenszyklus des
  Schlüsselmanagements.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
  title: SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)
  checked: 2026-11-23
  expect:
  - key management
- url: https://csrc.nist.gov/pubs/fips/197/final
  title: FIPS 197, Advanced Encryption Standard (NIST)
  checked: 2026-11-23
  expect:
  - advanced encryption standard
- url: https://csrc.nist.gov/pubs/fips/203/final
  title: FIPS 203, Module-Lattice-Based Key-Encapsulation Mechanism Standard (NIST)
  checked: 2026-11-23
  expect:
  - module-lattice
- url: https://csrc.nist.gov/glossary/term/public_key_infrastructure
  title: Public key infrastructure (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - public key infrastructure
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
Ein Softwareunternehmen überprüft, wie es Kundendaten schützt. Backups werden mit einem selbst entwickelten Verfahren verschlüsselt, das Daten per XOR mit einem sich wiederholenden Passwort verknüpft. Eine mobile App sendet API-Anfragen mit einer „Signatur“, die lediglich ein ungesalzener Hash der Nachricht ist. Ein neuer Entwickler fragt, warum das Team nicht einfach dasselbe geteilte Geheimnis für alles verwenden kann. Der Sicherheitsarchitekt muss kryptografische Bausteine auswählen, die für jeden Zweck geeignet sind: Vertraulichkeit gespeicherter Daten, Integrität und Authentizität von Nachrichten, Herkunftsnachweis sowie sicherer Austausch von Schlüsseln. Die Auswahl muss auf öffentlichen, geprüften Algorithmen und soliden Schlüssellängen basieren, nicht auf Eigenentwicklungen.
:::

## Was Sie wissen müssen

### Ziele der Kryptografie

| Ziel | Bereitgestellt durch |
|---|---|
| Vertraulichkeit | Verschlüsselung |
| Integrität | Hashes, Message Authentication Codes, digitale Signaturen |
| Authentifizierung der Herkunft | Message Authentication Codes, digitale Signaturen, Zertifikate |
| Nichtabstreitbarkeit | Digitale Signaturen mit geschützten privaten Schlüsseln |

Kryptografie ist ein Werkzeug innerhalb eines größeren Entwurfs. Algorithmen sind öffentlich (Kerckhoffs' Prinzip). Das Geheimnis ist der Schlüssel.

### Symmetrische Verschlüsselung

Ein einziger gemeinsamer Schlüssel verschlüsselt und entschlüsselt. Sie ist schnell und eignet sich für große Datenmengen.

- **Blockchiffren** verarbeiten Blöcke fester Größe. AES (FIPS 197) verwendet 128-Bit-Blöcke und Schlüssel mit 128, 192 oder 256 Bit. Triple DES ist veraltet und wurde von NIST für neue Anwendungen zurückgezogen. DES ist durch Brute-Force gebrochen.
- **Stromchiffren** erzeugen einen Schlüsselstrom, der mit den Daten kombiniert wird, wie etwa ChaCha20.
- **Betriebsmodi** bestimmen, wie Blöcke verkettet werden. ECB verschlüsselt identische Blöcke zu identischer Ausgabe und verrät Muster, weshalb er für allgemeine Daten nicht verwendet werden sollte. CBC verkettet Blöcke und benötigt einen unvorhersehbaren Initialisierungsvektor, bietet aber keine Integrität. CTR macht aus einer Blockchiffre eine Stromchiffre. **GCM** ist ein authentifizierter Modus, der Vertraulichkeit und Integrität gemeinsam liefert und in TLS sowie Speicherlösungen weit verbreitet ist.
- **Schlüsselverteilung** ist die Schwachstelle: Wie tauschen zwei Parteien den Schlüssel sicher aus?

### Asymmetrische Verschlüsselung

Ein Schlüsselpaar besteht aus einem öffentlichen Schlüssel, der offen geteilt wird, und einem privaten Schlüssel, der geheim bleibt.

| Algorithmusfamilie | Basiert auf | Verwendungszwecke |
|---|---|---|
| RSA | Schwierigkeit der Faktorisierung großer Zahlen | Verschlüsselung von Schlüsseln, Signaturen, Zertifikate; Schlüssel mit 2048 Bit oder mehr |
| Diffie-Hellman (DH, ECDH) | Diskreter Logarithmus | Schlüsselaustausch über einen offenen Kanal |
| Elliptische-Kurven-Kryptografie (ECC) | Diskreter Logarithmus auf elliptischen Kurven | Signaturen (ECDSA, EdDSA) und Schlüsselaustausch mit kürzeren Schlüsseln |
| ElGamal, DSA | Diskreter Logarithmus | Verschlüsselung, Signaturen (DSA inzwischen veraltet) |

ECC bietet bei deutlich kleineren Schlüsseln eine ähnliche Sicherheit. NIST SP 800-57 ordnet Sicherheitsstärken zu: Ein Sicherheitsniveau von 128 Bit entspricht ungefähr einem 3072-Bit-RSA-Schlüssel und einem 256-Bit-Schlüssel auf elliptischen Kurven.

Asymmetrische Operationen sind langsam, daher nutzen reale Systeme einen **hybriden** Ansatz: Asymmetrische Kryptografie vereinbart oder verpackt einen Sitzungsschlüssel, und symmetrische Verschlüsselung schützt die Daten.

### Hashfunktionen

Eine Hashfunktion bildet eine beliebige Eingabe auf einen Prüfwert fester Länge ab. Eigenschaften: Einwegfunktion (Urbildresistenz), zweite Urbildresistenz und Kollisionsresistenz. SHA-2 (SHA-256, SHA-384, SHA-512) und SHA-3 sind aktuell nach FIPS 180-4 und FIPS 202. MD5 und SHA-1 weisen praktische Kollisionsangriffe auf und dürfen für Sicherheitszwecke wie Signaturen nicht mehr verwendet werden.

Hashes unterstützen Integritätsprüfungen, Passwortspeicherung (mit speziellen langsamen, gesalzenen Funktionen wie PBKDF2, bcrypt, scrypt oder Argon2, nicht mit einem einfachen schnellen Hash), digitale Signaturen und Blockchain.

### Nachrichtenauthentifizierung und Signaturen

- **MAC**: ein schlüsselabhängiger Hash, wie HMAC. Beide Seiten teilen den Schlüssel, sodass ein MAC Integrität und den Besitz des Schlüssels beim Absender beweist, jedoch nicht, welche der beiden Parteien ihn erstellt hat. Keine Nichtabstreitbarkeit.
- **Digitale Signatur**: Die Nachricht wird gehasht und der Hashwert anschließend mit dem privaten Schlüssel signiert. Jeder mit dem öffentlichen Schlüssel kann dies prüfen. Sie bietet Integrität, Authentizität und Nichtabstreitbarkeit.
- **Authentifizierte Verschlüsselung (AEAD)** kombiniert Verschlüsselung und Integrität in einem einzigen Vorgang.

### Zufälligkeit und Salts

Starke Schlüssel und Nonces erfordern einen kryptografisch sicheren Zufallszahlengenerator. Vorhersehbare Zufälligkeit macht selbst gute Algorithmen unsicher. Ein **Salt** ist ein zufälliger Wert, der vor dem Hashen eines Passworts hinzugefügt wird, sodass gleiche Passwörter unterschiedliche Hashes ergeben. Eine **Nonce** ist eine einmalig verwendete Zahl. Die Wiederverwendung einer Nonce kann bei manchen Modi Schlüssel preisgeben.

### Post-Quanten-Kryptografie

Ein großer Quantencomputer könnte RSA und Elliptische-Kurven-Kryptografie mit dem Shor-Algorithmus brechen. NIST veröffentlichte 2024 Standards für Post-Quanten-Algorithmen: FIPS 203 (ML-KEM für den Schlüsselaustausch), FIPS 204 (ML-DSA für Signaturen) und FIPS 205 (SLH-DSA, hashbasierte Signaturen). Organisationen planen die Migration und beginnen mit einer Bestandsaufnahme, wo Public-Key-Kryptografie eingesetzt wird. Symmetrische Schlüssel mit 256 Bit und starke Hashes bleiben gegenüber bekannten Quantenangriffen geeignet.

### Lösungen auswählen

Stimmen Sie den Algorithmus auf den Bedarf, die Sensitivität und Lebensdauer der Daten, rechtliche Vorgaben, Leistung, Interoperabilität und das betreibbare Schlüsselmanagement ab. Bevorzugen Sie Standardbibliotheken und validierte Module (FIPS 140), niemals eigene Algorithmen.

## So funktioniert es in der Praxis

### Behebung der Entwürfe des Softwareunternehmens

| Schwacher Entwurf | Problem | Ersatz |
|---|---|---|
| Backups per XOR mit wiederholtem Passwort verschlüsselt | Trivial zu brechen, keine Integrität | AES-256 in einem authentifizierten Modus, Schlüssel zufällig erzeugt und in einem Schlüsselverwaltungsdienst gehalten |
| API-Signatur als einfacher Hash der Nachricht | Jeder kann ihn berechnen | HMAC-SHA-256 mit einem Geheimnis pro Client oder eine Signatur mit einem Client-Schlüsselpaar |
| Gemeinsames Geheimnis für alles | Ein einziges Leck kompromittiert alle Verwendungen | Getrennte Schlüssel pro Zweck und Umgebung, nach Zeitplan rotiert |
| Passwörter mit SHA-1 gehasht | Schnell zu knacken | Argon2id oder bcrypt mit eindeutigen Salts und abgestimmten Kosten |
| Schlüssel in der Anwendungskonfiguration gespeichert | Zusammen mit dem Code offengelegt | Schlüssel in einem HSM oder verwalteten Schlüsseldienst, Zugriff nach Identität |

### Einsatz hybrider Verschlüsselung

```
Sender                                           Empfänger
1. Zufälligen 256-Bit-Sitzungsschlüssel K erzeugen
2. Nachricht mit AES-256-GCM und K verschlüsseln -> ciphertext + tag
3. K mit öffentlichem Schlüssel des Empfängers   -> wrapped key
   verschlüsseln
4. ciphertext, tag, wrapped key senden
                                                 5. K mit privatem Schlüssel entpacken
                                                 6. Mit K entschlüsseln und Tag prüfen
```

Schlägt die Prüfung des Tags fehl, verwirft der Empfänger die Nachricht. Dies zeigt Integrität und Vertraulichkeit im Zusammenspiel.

### Wahl zwischen MAC und Signatur

Eine mobile App und ihr eigener Server können einen MAC-Schlüssel teilen. Müssen jedoch viele Clients unterschieden werden und darf ein Client keine Nachrichten eines anderen fälschen können, verwenden Sie Signaturen oder Schlüssel pro Client. Wo rechtliche Beweiskraft erforderlich ist, setzen Sie Signaturen mit hardwaregeschützten Schlüsseln ein.

### Eine schnelle Stärkeprüfung

```
Anforderung:  Daten 15 Jahre lang gegen finanzstarke Angreifer schützen
Symmetrisch:  AES-256
Asymmetrisch: Jetzt RSA 3072 oder ECC P-384; Migration auf ML-KEM / ML-DSA planen
Hash:         SHA-384 oder SHA-512
```

Die Schätzung berücksichtigt künftige Quantenrisiken, was für Daten mit langer Vertraulichkeitsdauer („harvest now, decrypt later“) wichtig ist.

:::predict Nachweis: Die „Signatur“ der API ist ein ungesalzener Hash, und der Sicherungsentwurf verwendet XOR mit einem wiederholten Passwort. Was muss die Architekturperson zuerst ersetzen?
Ersetzen Sie den ungesalzenen Hash durch einen passenden Schlüssel-MAC oder eine digitale Signatur, abgestimmt auf das Vertrauensmodell der API. Ersetzen Sie XOR mit wiederholtem Passwort durch authentifizierte Verschlüsselung. Beziehen Sie Schlüsselverwaltung, Nonces, Rotation und Wiederherstellung in den Entwurf ein. Diese Verfahren verfolgen unterschiedliche Ziele: Authentizität der Anfrage sowie Vertraulichkeit und Integrität der Sicherungen.
:::

:::warning Häufige Fehler
- **Eigene Algorithmen oder Modi erfinden.** Verwenden Sie geprüfte Standards.
- **ECB-Modus.** Er macht Strukturen in den Daten sichtbar.
- **Verschlüsselung als Integrität behandeln.** Verwenden Sie authentifizierte Modi oder fügen Sie einen MAC hinzu.
- **Schnelle Hashes für Passwörter verwenden.** Nutzen Sie langsames, gesalzenes Passwort-Hashing.
- **Nonces oder Schlüssel zweckübergreifend wiederverwenden.** Das zerstört Sicherheitsbeweise.
- **Schwache Zufälligkeit.** Vorhersehbare Schlüssel machen den Algorithmus wirkungslos.
- **Zu kurze Schlüssel oder veraltete Algorithmen.** Folgen Sie den aktuellen NIST-Empfehlungen.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie Schutzziele (Vertraulichkeit, Integrität, Authentizität, Nichtabstreitbarkeit) symmetrischen, asymmetrischen Verfahren, Hashes, MACs und Signaturen zu.
- Erkennen Sie die Familien AES, RSA, ECC, DH und SHA sowie deren typische Verwendung und Schlüssellängen.
- Erklären Sie hybride Verschlüsselung und warum sie eingesetzt wird.
- Wissen Sie, dass ein MAC keine Nichtabstreitbarkeit bietet, Signaturen hingegen schon.
- Identifizieren Sie veraltete Verfahren wie DES, MD5 und SHA-1 sowie die Post-Quanten-Ausrichtung.
:::

## Zusammenfassung

- Symmetrische Verfahren schützen Massendaten. Asymmetrische Verfahren tauschen Schlüssel aus und signieren.
- Hybride Nutzung verbindet Geschwindigkeit mit sicherem Schlüsselaustausch.
- Hashes liefern Integrität, MACs fügen einen gemeinsamen Schlüssel hinzu, Signaturen ergänzen Nichtabstreitbarkeit.
- Authentifizierte Modi wie GCM bieten Vertraulichkeit und Integrität gemeinsam.
- Zufälligkeit, Salts und Nonces müssen korrekt eingesetzt werden.
- Planen Sie die Post-Quanten-Migration und vermeiden Sie zurückgezogene Algorithmen.
