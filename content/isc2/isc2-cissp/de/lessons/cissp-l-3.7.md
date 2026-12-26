---
id: cissp-l-3.7
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.7
lang: de
title: Methoden kryptoanalytischer Angriffe
summary: Brute Force, Ciphertext- und Plaintext-Angriffe, Häufigkeitsanalyse, Implementierungs- und Seitenkanalangriffe, Fault Injection, Timing,
  MITM, Pass the Hash, Kerberos-Ausnutzung und Ransomware.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/side_channel_attack
  title: Side-channel attack (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - side-channel
- url: https://csrc.nist.gov/glossary/term/replay_attack
  title: Replay attack (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - replay
- url: https://datatracker.ietf.org/doc/html/rfc4120
  title: RFC 4120, The Kerberos Network Authentication Service (V5) (IETF)
  checked: 2026-11-23
  expect:
  - kerberos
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
Ein Sicherheitsteam eines mittelständischen Unternehmens erhält innerhalb einer Woche drei Berichte. Ein Penetrationstester hat ein Klartext-Passwort aus Timing-Unterschieden einer Anmeldefunktion rekonstruiert. Ein Forscher zeigt, dass zwei verschiedene Dokumente unter einem veralteten Signaturverfahren, das das Unternehmen noch für Verträge akzeptiert, denselben Hash erzeugen können. Ein Threat-Intelligence-Feed meldet, dass Kriminelle heute verschlüsselten Datenverkehr sammeln, in der Hoffnung, ihn später mit Quantencomputern zu entschlüsseln. Der Architekt muss erklären, wie jeder Angriff funktioniert, welchen Teil des kryptografischen Systems er angreift und was das Unternehmen ändern sollte.
:::

## Was Sie wissen müssen

### Das System angreifen, nicht nur die Mathematik

Kryptoanalyse ist die Wissenschaft vom Brechen kryptografischer Systeme. In der Praxis greifen Angreifer das schwächste Glied an: die Schlüsselhandhabung, die Implementierung, das Protokoll, den Menschen. Einen modernen Algorithmus allein mathematisch zu brechen, ist selten. Die Kenntnis von Angriffsklassen hilft Ihnen, schwache Entwürfe zu erkennen.

### Angriffsmodelle nach Wissen des Angreifers

| Modell | Der Angreifer besitzt |
|---|---|
| Ciphertext-only | Nur verschlüsselte Nachrichten |
| Known Plaintext | Etwas Klartext und dessen Chiffretext |
| Chosen Plaintext | Die Möglichkeit, gewählte Klartexte verschlüsseln zu lassen |
| Chosen Ciphertext | Die Möglichkeit, gewählte Chiffretexte entschlüsseln zu lassen |
| Related-Key | Chiffretexte unter Schlüsseln mit bekannter Beziehung |

Gute Chiffren widerstehen all diesen Modellen. Schwache Entwürfe erliegen den stärkeren Modellen.

### Angriffe auf Schlüssel und Algorithmen

- **Brute Force**: alle Schlüssel ausprobieren. Längere Schlüssel machen dies undurchführbar. Ein 128-Bit-Schlüssel liegt außerhalb der Reichweite klassischer Rechner.
- **Wörterbuch- und Rainbow-Table-Angriffe**: gegen Passwort-Hashes. Salts machen vorberechnete Tabellen unbrauchbar, und langsame Hashes begrenzen die Raterate.
- **Häufigkeitsanalyse**: bricht einfache Substitutionschiffren, ein klassischer Angriff auf alte Systeme.
- **Geburtstagsangriff**: findet Kollisionen in Hashfunktionen mit deutlich weniger Versuchen als Brute Force, ungefähr in der Quadratwurzel des Raums. Deshalb müssen Hash-Ausgaben lang sein. Kollisionen bei MD5 und SHA-1 sind praktisch durchführbar.
- **Meet-in-the-Middle**: senkt den Aufwand doppelter Verschlüsselung, weshalb doppeltes DES kaum Gewinn brachte und Triple DES verwendet wurde.
- **Differenzielle und lineare Kryptoanalyse**: untersuchen, wie Unterschiede oder lineare Beziehungen eine Chiffre durchlaufen. Moderne Chiffren sind dagegen entworfen.
- **Faktorisierungs- und Diskrete-Logarithmus-Angriffe**: bedrohen RSA und Diffie-Hellman bei kurzen Schlüsseln. Große Quantencomputer würden beide einfach machen.

### Angriffe auf Implementierungen

- **Seitenkanalangriffe** gewinnen Geheimnisse aus physikalischem Verhalten: Timing, Stromverbrauch, elektromagnetische Abstrahlung, Cache-Zugriffsmuster, Geräusche. Abwehrmaßnahmen sind Constant-Time-Code, Blinding, Abschirmung und Rauschen.
- **Fault Injection** löst Fehler aus, etwa durch Spannungsspitzen, um Schlüssel offenzulegen.
- **Schwache Zufallszahlengeneratoren** erzeugen vorhersehbare Schlüssel oder Nonces.
- **Padding-Oracle**- und ähnliche Angriffe nutzen Fehlermeldungen, um Daten ohne den Schlüssel zu entschlüsseln. Setzen Sie authentifizierte Verschlüsselung und einheitliche Fehlermeldungen ein.
- **Schlüssel- und Nonce-Wiederverwendung** in Strom- oder Counter-Modi kann Klartext offenlegen.

### Angriffe auf Protokolle und Nutzung

| Angriff | Idee | Abwehr |
|---|---|---|
| Man-in-the-Middle | Angreifer leitet Verkehr zwischen Parteien weiter und verändert ihn | Authentifizierung der Endpunkte, Zertifikate, Mutual TLS |
| Replay | Angreifer sendet abgefangene gültige Nachrichten erneut | Nonces, Zeitstempel, Sequenznummern, Sitzungstokens |
| Downgrade | Angreifer erzwingt schwächeren Algorithmus oder schwächere Protokollversion | Schwache Versionen deaktivieren, signierte Aushandlung |
| Chosen-Prefix-Kollision | Erzeugt zwei Nachrichten mit demselben Hash zur Fälschung | Schwache Hashes abschalten |
| Geburtstagskollision bei kleinen Blockgrößen | Gibt Daten preis, wenn zu viel unter einem Schlüssel gesendet wird | Schlüssel rotieren, 128-Bit-Blockchiffren verwenden |
| Schlüsselexposition | Schlüssel aus Speicher, Datenträgern oder Backups gestohlen | HSMs, Zugriffskontrolle, Speicherschutz |
| Social Engineering | Verleitet eine Person zur Preisgabe von Schlüsseln oder Passwörtern | Schulungen, Verfahren |

Kerberos nutzt beispielsweise Zeitstempel, um Replays von Tickets zu begrenzen, und erfordert innerhalb eines engen Fensters synchronisierte Uhren.

### Quantenbedrohung und „harvest now, decrypt later“

Ein Angreifer kann verschlüsselten Datenverkehr heute speichern und ihn entschlüsseln, sobald ein leistungsfähiger Quantencomputer existiert. Daten mit langer Vertraulichkeitsdauer, wie Gesundheits- oder Staatsgeheimnisse, brauchen bereits heute Schutz durch hybriden oder Post-Quanten-Schlüsselaustausch sowie durch symmetrische Schlüssel mit 256 Bit.

### Rainbow Tables und Passwörter

Eine Rainbow Table tauscht Speicherplatz gegen Zeit, um ungesalzene Hashes umzukehren. Eindeutige Salts sorgen dafür, dass jedes Passwort eine eigene Berechnung erfordert. Key-Stretching-Algorithmen wie PBKDF2, bcrypt, scrypt und Argon2 erhöhen die Kosten pro Rateversuch.

### Erkennen und reagieren

Überwachen Sie ungewöhnliche Zertifikatsnutzung, auffällige Authentifizierungsfehler und Downgrade-Versuche. Führen Sie ein Inventar kryptografischer Algorithmen und Schlüssellängen (eine kryptografische Stückliste), damit das Abschalten eines Verfahrens möglich ist. Halten Sie einen Plan bereit, um Schlüssel schnell zu rotieren und Algorithmen zu migrieren.

## So funktioniert es in der Praxis

### Bearbeitung der drei Berichte

| Bericht | Angriff | Behebung |
|---|---|---|
| Passwort über Timing rekonstruiert | Seitenkanal im Vergleichscode | Vergleich in konstanter Zeit nutzen, Rate Limiting einsetzen, nur gesalzene langsame Hashes speichern |
| Zwei Dokumente mit demselben Hash unter Altverfahren | Kollisionsangriff auf einen schwachen Hash | Altes Hashverfahren nicht mehr akzeptieren, mit SHA-256 oder stärker neu signieren, damit signierte Verträge prüfen |
| „Harvest now, decrypt later“ | Künftige Quantenentschlüsselung aufgezeichneten Verkehrs | Langlebige Daten priorisieren, hybriden Schlüsselaustausch aktivieren wo verfügbar, Migration auf NIST-Post-Quanten-Standards planen |

### Beispiel für einen schwachen Vergleich

```
# Verwundbar: stoppt bei der ersten Abweichung, Antwortzeit verrät Position
def check(secret, guess):
    for i in range(len(secret)):
        if secret[i] != guess[i]:
            return False
    return True

# Sicherer: Vergleich in konstanter Zeit über eine Bibliotheksfunktion
import hmac
def check(secret, guess):
    return hmac.compare_digest(secret, guess)
```

Der Vergleich in konstanter Zeit hängt nicht davon ab, an welcher Stelle der erste Unterschied auftritt, sodass das Timing nichts über die Position verrät.

### Abschätzung einer Geburtstagsschranke

```
Hash-Ausgabe 128 Bit  -> Kollisionen erwartet nach etwa 2^64 Eingaben
Hash-Ausgabe 256 Bit  -> Kollisionen erwartet nach etwa 2^128 Eingaben
```

Deshalb sind 128-Bit-Hashes für Signaturen nicht mehr akzeptabel, während 256-Bit-Ausgaben einen komfortablen Sicherheitsabstand wahren.

### Checkliste zur Protokollhärtung

- Veraltete Protokollversionen und schwache Cipher Suites deaktivieren.
- Forward Secrecy verlangen, damit gestohlene Langzeitschlüssel keine vergangenen Sitzungen offenlegen.
- Zertifikate und Namen streng validieren.
- Wiederholte Nachrichten mit Nonces oder Zählern abweisen.
- Aushandlungsfehler protokollieren und bei Downgrade-Mustern alarmieren.

:::predict Nachweis: Ein Anmeldevergleich verrät Zeitunterschiede, eine ältere Signatur akzeptiert einen kollisionsanfälligen Hash, und vertraulicher Datenverkehr muss möglicherweise jahrelang geschützt werden. Was ist die zuerst vertretbare Reaktion?
Ersetzen Sie zuerst den zeitabhängigen Anmeldevergleich durch eine geprüfte Operation mit konstanter Laufzeit und testen Sie den Authentifizierungspfad erneut. Planen Sie davon getrennt die Abkehr vom kollisionsanfälligen Hash. Erfassen Sie dazu Abhängigkeiten und legen Sie ein getestetes Kompatibilitätsfenster fest. Ordnen Sie vertraulichen Datenverkehr mit langer Schutzdauer ein und verfolgen Sie die genehmigte Migration zu Post-Quanten-Verfahren. Keiner dieser Schritte ersetzt die Behebung des unmittelbaren Implementierungsfehlers.
:::
```oca-lab
{
  "id": "cissp-3-7-crypto-review-v1",
  "type": "branch",
  "title": "Kryptografische Befunde priorisieren",
  "start": "timing",
  "nodes": {
    "timing": {
      "prompt": "Bei einer Prüfung zeigt sich, dass die Antwortzeit der Anmeldung davon abhängt, wie viele Zeichen eines eingegebenen Geheimnisses übereinstimmen. Was sollte das Team ändern?",
      "choices": [
        {
          "label": "Nur die vorgeschriebene Passwortlänge erhöhen.",
          "verdict": "avoid",
          "outcome": "Das Signal in der Antwortzeit bleibt im Programm bestehen.",
          "explain": "Ein stärkeres Passwort der nutzenden Person behebt keinen zeitabhängigen Vergleich."
        },
        {
          "label": "Einen geprüften Vergleich mit konstanter Laufzeit verwenden und den Anmeldepfad erneut testen.",
          "verdict": "best",
          "outcome": "Der Vergleich des Geheimnisses verrät durch die Laufzeit nicht länger, wie viele Zeichen übereinstimmen.",
          "explain": "Der Befund betrifft das Verhalten der Implementierung. Beheben Sie deshalb den Vergleich und prüfen Sie seine Verwendung.",
          "next": "legacy"
        }
      ]
    },
    "legacy": {
      "prompt": "Ein Vertragsdienst akzeptiert weiterhin Signaturen, die mit einem kollisionsanfälligen älteren Hash erstellt wurden. Welche Migrationsmaßnahme ist sinnvoll?",
      "choices": [
        {
          "label": "Den älteren Hash ohne Endtermin weiter akzeptieren.",
          "verdict": "avoid",
          "outcome": "Die bekannte Schwachstelle bleibt ein akzeptierter Vertrauenspfad.",
          "explain": "Kompatibilität braucht eine kontrollierte Frist und eine für das Risiko verantwortliche Person."
        },
        {
          "label": "Abhängigkeiten erfassen und die Signaturprüfung mit einer getesteten Umstellung auf einen genehmigten, stärkeren Hash migrieren.",
          "verdict": "best",
          "outcome": "Der Dienst stellt die schwache Option ein und hält zugleich den Übergang unter Kontrolle.",
          "explain": "Ein schrittweiser Kompatibilitätsplan begrenzt Unterbrechungen und beseitigt den schwachen Akzeptanzpfad."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Fokus auf Algorithmusstärke bei Vernachlässigung der Schlüsselhandhabung.** Schlüssel sind das übliche Ziel.
- **Glaube, proprietäre Algorithmen seien sicherer.** Geheimhaltung des Entwurfs ist kein Schutz.
- **Detaillierte Fehlermeldungen.** Sie liefern Angreifern Orakel.
- **Akzeptieren veralteter Algorithmen aus Kompatibilitätsgründen.** Downgrade-Angriffe nutzen dies aus.
- **Kein Algorithmen-Inventar.** Man kann nicht abschalten, was man nicht findet.
- **Ignorieren physischen Zugriffs.** Seitenkanäle erfordern Nähe oder gemeinsam genutzte Hardware.
:::

:::exam-lens Prüfungsschwerpunkt
- Benennen Sie den Angriff anhand seiner Beschreibung: Geburtstag, Meet-in-the-Middle, Replay, Man-in-the-Middle, Seitenkanal, Downgrade.
- Wählen Sie die passende Abwehr, etwa Nonces gegen Replay, lange Hashes gegen Kollisionen, gegenseitige Authentifizierung gegen Man-in-the-Middle.
- Kennen Sie die Angriffsmodelle: Ciphertext-only, Known Plaintext, Chosen Plaintext, Chosen Ciphertext.
- Verstehen Sie Salting und Key Stretching gegen Wörterbuch- und Rainbow-Angriffe.
- Erkennen Sie das Quantenrisiko und das Problem „harvest now, decrypt later“.
:::

## Zusammenfassung

- Angreifer zielen auf Schlüssel, Implementierungen, Protokolle und Menschen, bevor sie die Mathematik angreifen.
- Brute Force hängt von der Schlüssellänge ab. Geburtstagsangriffe hängen von der Hashlänge ab.
- Seitenkanäle verraten Geheimnisse über Timing, Stromverbrauch und ähnliche Signale.
- Replay-, Man-in-the-Middle- und Downgrade-Angriffe erfordern Abwehrmaßnahmen auf Protokollebene.
- Salting und langsames Hashing wehren vorberechnete und schnelle Rateangriffe ab.
- Führen Sie ein Algorithmen-Inventar und einen Migrationsplan für den Fall, dass ein Verfahren schwächer wird.
