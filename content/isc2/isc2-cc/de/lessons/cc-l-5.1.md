---
id: cc-l-5.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.1]
lang: de
title: 'Datensicherheit: Klassifizierung, Verschlüsselung, Hashing, Aufbewahrung und Entsorgung'
summary: 'Wie Daten über ihren gesamten Lebenszyklus geschützt werden: Klassifizierung und Kennzeichnung, Datenzustände, symmetrische und asymmetrische Verschlüsselung, Hashing und digitale Signaturen, Data Loss Prevention, Aufbewahrung und sichere Entsorgung von Datenträgern.'
sources:
  - url: https://csrc.nist.gov/glossary/term/encryption
    title: "Encryption (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["encryption"]
  - url: https://csrc.nist.gov/glossary/term/hash_function
    title: "Hash function (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["hash function"]
  - url: https://csrc.nist.gov/glossary/term/digital_signature
    title: "Digital signature (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["private key", "public key"]
  - url: https://csrc.nist.gov/glossary/term/sanitization
    title: "Sanitization (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["sanitization"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)"
    checked: 2026-12-23
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/glossary/term/data_loss_prevention
    title: "Data loss prevention (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["data loss prevention"]
---

:::brief Unverschlüsseltes Backup-Laufwerk legt Finanzdaten offen
Eine Anwaltskanzlei verkauft 60 alte Büro-PCs an einen Aufbereiter. Einen Monat später ruft ein Journalist an: Auf einem der PCs befanden sich noch Mandantenakten, die mit einem einfachen Wiederherstellungstool lesbar waren. Im selben Quartal sendet eine Rechtsanwaltsfachangestellte eine Tabelle mit Bankdaten von Mandanten an ihre private E-Mail-Adresse, um von zu Hause aus weiterzuarbeiten, und die Kanzlei kann nicht sagen, welche ihrer tausenden Dokumente tatsächlich vertraulich sind. Der geschäftsführende Partner bittet die IT-Sicherheitsleitung um ein Datensicherheitskonzept von der Erstellung bis zur Entsorgung.
:::

## Daten durch Klassifizierung, Verschlüsselung, Hashing und Entsorgung schützen

### Der Datenlebenszyklus

Daten durchlaufen mehrere Phasen: **Erstellen**, **Speichern**, **Nutzen**, **Teilen**, **Archivieren** und **Vernichten**. In jeder Phase sind Kontrollen erforderlich. Zudem existieren Daten in drei **Zuständen**:

- **Ruhend (At Rest)**: gespeichert auf Festplatten, Datenbanken, Backups oder USB-Sticks.
- **In Übertragung (In Transit / In Motion)**: auf dem Weg durch Netzwerke.
- **In Verwendung (In Use)**: im Arbeitsspeicher während der Verarbeitung durch eine Anwendung oder einen Benutzer.

### Klassifizierung und Kennzeichnung

**Datenklassifizierung** ordnet Daten nach Schutzbedarf und Wert ein, damit passende Kontrollen angewendet werden können. Ein typisches Schema für Unternehmen:

- **Öffentlich**: für jeden freigegeben (Marketingmaterial).
- **Intern**: für Mitarbeitende gedacht, geringer Schaden bei Offenlegung (interne Abläufe).
- **Vertraulich**: erheblicher Schaden bei Offenlegung (Mandantenakten, Verträge).
- **Streng vertraulich / Eingeschränkt**: schwerwiegender Schaden (Bankdaten, Gesundheitsdaten, anwaltliche Geheimhaltung).

Behörden nutzen Stufen wie Vertraulich, Geheim und Streng geheim. **Dateneigentümer (Data Owners)** legen die Klassifizierung fest; **Verwalter (Custodians)**, häufig die IT, setzen die Kontrollen um. **Kennzeichnungen (Labels)** in Kopfzeilen, Dateimetadaten oder Dokumentmarkierungen machen die Klassifizierung für Menschen und Werkzeuge sichtbar.

### Verschlüsselung

**Verschlüsselung** wandelt lesbare Daten (Klartext) mithilfe eines Algorithmus und eines Schlüssels in unlesbaren Geheimtext um, sodass nur Inhaber des richtigen Schlüssels sie lesen können.

- **Symmetrische Verschlüsselung** verwendet **einen gemeinsamen Schlüssel** zum Ver- und Entschlüsseln. Sie ist schnell und eignet sich für große Datenmengen. Beispiel: **AES**. Die Herausforderung besteht darin, den Schlüssel sicher zu verteilen.
- **Asymmetrische Verschlüsselung** verwendet ein **Schlüsselpaar**: einen **öffentlichen Schlüssel**, den jeder kennen darf, und einen **privaten Schlüssel**, den der Eigentümer geheim hält. Daten, die mit dem öffentlichen Schlüssel verschlüsselt wurden, lassen sich nur mit dem privaten Schlüssel entschlüsseln. Beispiele: **RSA**, elliptische Kurvenkryptografie. Sie ist langsamer und wird für den Schlüsselaustausch und digitale Signaturen eingesetzt.
- Reale Systeme kombinieren beide Verfahren. **TLS** nutzt beispielsweise asymmetrische Verfahren zur Aushandlung eines Sitzungsschlüssels und anschließend symmetrische Verschlüsselung für die Nutzdaten.

Nutzen Sie Verschlüsselung ruhender Daten (Festplattenverschlüsselung, Datenbankverschlüsselung) und während der Übertragung (TLS, VPN). **Schlüsselverwaltung** (Erzeugung, Speicherung, Rotation, Widerruf) ist ebenso wichtig wie der Algorithmus selbst.

### Hashing und digitale Signaturen

- Eine **Hashfunktion** verwandelt eine Eingabe beliebiger Größe in eine Ausgabe fester Länge (einen Digest). Schon eine winzige Änderung der Eingabe führt zu einem völlig anderen Digest, und ein Hash lässt sich nicht umkehren, um die ursprüngliche Eingabe zurückzugewinnen. Hashes unterstützen die **Integrität**: Vergleichen Sie den Digest vor und nach einem Vorgang, um Änderungen zu erkennen. Beispiele: SHA-256, SHA-3. MD5 und SHA-1 gelten als schwach.
- Passwörter sollten als **gesalzene Hashes** mit langsamen, speziell dafür entwickelten Algorithmen gespeichert werden, nicht verschlüsselt und nicht im Klartext.
- Eine **digitale Signatur** wird mit dem **privaten Schlüssel** des Absenders über den Daten erstellt, häufig unter Verwendung eines Hashwerts. Die prüfende Person verwendet den zugehörigen öffentlichen Schlüssel, um die Signatur zu verifizieren und Änderungen zu erkennen. Je nach System und Zertifikatskontrollen kann dies Integrität und die Authentizität des Schlüsselinhabers unterstützen und zur **Nichtabstreitbarkeit** beitragen. Eine Signatur verschlüsselt die Nachricht nicht und bietet keine Vertraulichkeit; wenn der Inhalt geheim bleiben muss, ist Verschlüsselung erforderlich.

### Data Loss Prevention

**Data Loss Prevention (DLP)** erkennt und blockiert das Abfließen sensibler Daten an unzulässige Ziele: E-Mails mit Kartennummern an externe Adressen, Uploads in private Cloud-Speicher oder Kopien auf USB-Sticks. DLP arbeitet mit Mustern, Klassifizierungs-Labels und Kontext und funktioniert am besten auf Basis einer sauberen Klassifizierung.

### Aufbewahrung

Eine **Aufbewahrungsrichtlinie** legt fest, wie lange jede Datenart gespeichert wird, basierend auf Gesetzen, Vorschriften, Verträgen und geschäftlichem Bedarf. Zu kurze Aufbewahrung verletzt gesetzliche Pflichten; zu lange Aufbewahrung erhöht Risiken und Speicherkosten. Ein **Legal Hold** setzt die Löschung für Daten aus, die für ein Rechtsverfahren relevant sind.

### Sichere Entsorgung

Das Löschen einer Datei oder das Formatieren eines Laufwerks hinterlässt Daten meist wiederherstellbar. **Datenträgerbereinigung (Media Sanitization)** macht Daten unwiederbringlich unlesbar. NIST SP 800-88 Rev. 2 behandelt die Mediensanitisierung als Programm, das abhängig von Informationssensibilität, Medium und geplanter Verwendung ein Verfahren auswählt und verifiziert. Es unterscheidet drei Ergebnisarten:

- **Clear (Löschen/Überschreiben)**: Überschreiben von Daten mit Standard-Lese-/Schreibbefehlen zum Schutz gegen einfache Wiederherstellungstools.
- **Purge (Bereinigen)**: stärkere Verfahren wie kryptografisches Löschen oder firmwarebasiertes Secure Erase zum Schutz gegen Laborwiederherstellung.
- **Destroy (Vernichten)**: physische Zerstörung wie Schreddern, Zerkleinern oder Verbrennen, wonach der Datenträger nicht mehr verwendbar ist.

Weitere Methoden umfassen das **Entmagnetisieren (Degaussing)** magnetischer Medien (bei SSDs wirkungslos). Papierunterlagen werden geschreddert oder eingestampft. Bewahren Sie ein **Bereinigungs- oder Vernichtungszertifikat** als Nachweis auf.

### Lebenszyklus von Schlüsseln und Zertifikaten

Verschlüsselungsschlüssel und digitale Zertifikate laufen ab, können kompromittiert werden und müssen ersetzt werden. Eine **Public Key Infrastructure (PKI)** stellt Zertifikate über eine **Zertifizierungsstelle (Certificate Authority, CA)** aus und ermöglicht ihren Widerruf. Abgelaufene Zertifikate verursachen Ausfälle; verlorene Schlüssel können Daten unwiederbringlich unzugänglich machen.

## Hashing oder Verschlüsselung passend zur Anforderung wählen

Der Plan der Sicherheitsleitung:

```text
Klassifizierung: Öffentlich / Intern / Vertraulich / Streng vertraulich
  Mandantenakten = Vertraulich; Bank- und Ausweisdaten = Streng vertraulich
  Labels im Dokumentensystem vergeben; Standardwert ist Vertraulich
Verschlüsselung
  Ruhend: vollständige Festplattenverschlüsselung auf allen Laptops und PCs (AES)
  In Übertragung: TLS für E-Mails zwischen Kanzleien; sicheres Mandantenportal
  Schlüssel: hinterlegte Wiederherstellungsschlüssel im Verzeichnis, Zugriff eingeschränkt
Integrität: signierte PDFs für Gerichtseinreichungen (digitale Signaturen)
DLP: streng vertrauliche Daten an externe E-Mails und USB blockieren; Warnung bei Vertraulich
Aufbewahrung: Mandantenakten 10 Jahre nach Abschluss, danach löschen; Legal-Hold-Prozess
  liegt beim Records Manager
Entsorgung: Laufwerke bereinigen (kryptografisches Löschen) oder durch zertifizierten
  Dienstleister schreddern; Zertifikat je Gerät im Asset-Register hinterlegen
```

### Warum die alten PCs zum Problem wurden

Der Aufbereiter erhielt PCs, die lediglich neu formatiert worden waren. Mit vollständiger Festplattenverschlüsselung und kryptografischem Löschen wären die Daten selbst ohne Schreddern unlesbar gewesen, da die Vernichtung des Schlüssels den Geheimtext unbrauchbar macht.

### Was DLP abfängt

Im ersten Monat blockiert DLP 11 Versuche, streng vertrauliche Tabellen per E-Mail nach außen zu senden. Die meisten waren ehrliche Versehen; Mitarbeitende erhalten stattdessen einen Hinweis auf das sichere Portal.

Beim Ausmustern eines Laptops bestätigt die Asset-Verantwortliche zunächst Datenklassifizierung, mögliche Legal Holds, Medientyp und ob das Gerät wiederverwendet, an einen Anbieter zurückgegeben oder zerstört wird. Die für Aufzeichnungen zuständige Person wählt anschließend ein freigegebenes Clear-, Purge- oder Destroy-Verfahren aus der organisationsinternen Sanitisierungsanweisung und den Herstellerangaben. Eine neu formatierte Festplatte beweist nicht, dass Daten unwiederbringlich gelöscht sind. Cryptographic Erase kommt nur infrage, wenn die relevanten Daten bereits vor dem Schreiben verschlüsselt wurden, die Implementierung geeignet ist und alle Kopien der Schlüssel zuverlässig sanitisiert werden können. Sind diese Bedingungen nicht belegt, ist ein anderes freigegebenes Verfahren zu verwenden oder das Medium zu zerstören. Eine zweite Person prüft die Durchführung anhand des Verfahrens. Asset-Kennung, Methode, Ergebnis, Datum und Dienstleister oder Zertifikat werden dokumentiert. NIST SP 800-88 Rev. 2 behandelt Verifizierung und Validierung als Teil des Programms. Deshalb muss das Ticket Freigabe und Abschlussnachweis verknüpfen, bevor das Asset den Gewahrsam verlässt.

:::predict Ein Team möchte Passwörter prüfen, ohne sie entschlüsseln zu können. Verschlüsselung oder Hashing?
Ein starkes gesalzenes Hashing-Verfahren, da die Prüfung nur einen Einweg-Abgleich benötigt.
:::

:::warning Hashing nicht einsetzen, wenn die Ursprungsdaten wiederhergestellt werden müssen
- **Glauben, dass Löschen oder Formatieren Daten entfernt.**
- **Hashing und Verschlüsselung verwechseln.** Hashing ist eine Einwegfunktion für Integrität; Verschlüsselung ist mit einem Schlüssel umkehrbar.
- **Passwörter verschlüsseln**, statt gesalzene Hashes zu speichern.
- **Degaussing bei SSDs einsetzen.**
- **Daten klassifizieren, aber keine unterschiedlichen Kontrollen anwenden.**
:::

:::exam-lens Schutzmaßnahmen für ruhende, übertragene und genutzte Daten zuordnen
- Klassifizierungsstufen sowie die Rollen von Dateneigentümern und Verwaltern beschreiben.
- Daten im Ruhezustand, während der Übertragung und in Verwendung unterscheiden.
- Symmetrische und asymmetrische Verschlüsselung vergleichen und wissen, wo welches Verfahren eingesetzt wird.
- Hashing, gesalzene Passwortspeicherung und digitale Signaturen erklären.
- DLP, Aufbewahrung sowie Clear, Purge und Destroy beschreiben.

Wichtige Erkenntnisse:

- Klassifizieren Sie Daten, damit die Kontrollen zu ihrem Schutzbedarf passen.
- Symmetrische Verschlüsselung ist schnell und nutzt einen Schlüssel; asymmetrische nutzt ein Paar aus öffentlichem und privatem Schlüssel.
- Hashes erkennen Veränderungen; Signaturen ergänzen Authentizität und Nichtabstreitbarkeit.
- DLP verhindert das Abfließen sensibler Daten; Aufbewahrungsrichtlinien legen die Speicherdauer fest.
- Bereinigen Sie Datenträger durch Clear, Purge oder Destroy und bewahren Sie Nachweise auf.
:::
