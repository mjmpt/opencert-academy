---
id: cissp-l-2.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.2
lang: de
title: Anforderungen an die Handhabung von Informationen und Assets festlegen
summary: Markierung, Kennzeichnung, Speicherung, Übertragung und Vernichtungsregeln, die sich aus der Klassifizierung ergeben.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/security_label
  title: Security label (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - label
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)
  checked: 2026-11-23
  expect:
  - media sanitization
- url: https://csrc.nist.gov/glossary/term/media_sanitization
  title: Media sanitization (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - sanitization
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
Eine Anwaltskanzlei schickt einen Kurier mit einem verschlüsselten Laptop zu einem Mandantenstandort. Der Kurier lässt ihn im Zug liegen. In einem weiteren Vorfall druckt eine Rechtsanwaltsfachangestellte Vergleichsdokumente aus und lässt sie über Nacht auf einem gemeinsam genutzten Drucker liegen, und ein Gebäudereiniger wirft einen Karton alter Fallakten in den Restmüll. Alle drei Ereignisse betreffen korrekt gekennzeichnete, aber falsch gehandhabte Informationen. Das Klassifizierungsschema der Kanzlei existiert, doch niemand hat festgelegt, was jede Stufe für Speicherung, Transport, Weitergabe, Drucken und Entsorgung bedeutet. Der Sicherheitsmanager wird beauftragt, diese Handhabungsanforderungen zu definieren und leicht umsetzbar zu machen.
:::

## Was Sie wissen müssen

### Von der Kennzeichnung zu den Regeln

Die Klassifizierung beschreibt, wie sensibel Informationen sind. Handhabungsanforderungen legen fest, was Menschen und Systeme aufgrund dieser Kennzeichnung in jeder Phase tun müssen. Ein gutes Regelwerk beantwortet: Wer darf zugreifen, wo darf gespeichert werden, wie muss bei Übertragung und im Ruhezustand geschützt werden, wer darf kopieren oder drucken, wie wird geteilt, wie lange wird aufbewahrt und wie wird vernichtet.

### Phasen der Handhabung

| Phase | Fragen, die die Regel beantwortet |
|---|---|
| Erstellung und Markierung | Muss gekennzeichnet werden? Wer legt die Stufe fest? |
| Speicherung | Zugelassene Speicherorte, erforderliche Verschlüsselung, physischer Verschluss, Backups |
| Zugriff | Wer ist berechtigt, Genehmigungsweg, Protokollierung |
| Nutzung | Sichtschutz am Bildschirm, keine Nutzung auf Privatgeräten, keine Gespräche in der Öffentlichkeit |
| Übertragung | Zugelassene Kanäle, Verschlüsselung, sicherer Dateitransfer, Prüfung der Empfängeradressen |
| Kopieren und Drucken | Erlaubt oder verboten, sichere Druckfreigabe, Wasserzeichen |
| Transport von Datenträgern | Manipulationssichere Verpackung, nachverfolgte Kuriere, Übergabe durch zwei Personen |
| Weitergabe an Dritte | Vertrag, NDA, Auftragsverarbeitungsbedingungen, minimal erforderlicher Umfang |
| Archivierung und Aufbewahrung | Aufbewahrungsfrist, Lagerbedingungen |
| Entsorgung | Bereinigungsmethode, Verifizierung, Vernichtungsnachweis |

### Beispiel einer Handhabungsmatrix

| Kontrolle | Öffentlich | Intern | Vertraulich | Streng vertraulich |
|---|---|---|---|---|
| Kennzeichnung erforderlich | Nein | Optional | Ja | Ja, plus Hinweisbanner |
| Speicherverschlüsselung | Nein | Empfohlen | Erforderlich | Erforderlich mit verwalteten Schlüsseln |
| E-Mail nach extern | Erlaubt | An Geschäftskontakte erlaubt | Nur verschlüsselt an benannte Empfänger | Verboten außer über freigegebenes Portal |
| Drucken | Frei | Frei | Sichere Druckfreigabe | Verboten oder protokolliert |
| Wechselmedien | Erlaubt | Nur vom Unternehmen freigegebene | Nur verschlüsselt | Verboten |
| Entsorgung | Normal | Schreddern | Kreuzschnitt-Schreddern, Löschen | Bezeugte Vernichtung, Zertifikat |

Solche Matrizen machen Richtlinien zu einem Arbeitsmittel, das Mitarbeitende auf einen Blick anwenden können.

### Schutz und Bereinigung von Datenträgern

Datenträger sind alles, was Daten aufnehmen kann: Festplatten, Bänder, USB-Sticks, Telefone, Drucker mit Speicher, Papier und Cloud-Volumes. NIST SP 800-88 beschreibt Stufen der Bereinigung (Media Sanitization):

| Methode | Was sie bewirkt | Wann sie passt |
|---|---|---|
| Clear | Überschreibt vom Nutzer adressierbaren Speicher mit Standardbefehlen, schützt vor einfacher Wiederherstellung | Datenträger, die intern bei ähnlicher Sensibilität wiederverwendet werden |
| Purge | Macht Wiederherstellung selbst mit Labortechniken unmöglich, etwa kryptografische Löschung, Block-Erase oder Entmagnetisierung (Degaussing) bei Magnetmedien | Datenträger, die die Organisation verlassen oder auf niedrigerer Sensibilitätsstufe genutzt werden |
| Destroy | Physische Zerstörung wie Schreddern, Zerkleinern oder Verbrennen | Höchste Sensibilität, defekte oder nicht unterstützte Datenträger |

Die Wahl hängt von der Datensensibilität, dem Medientyp und davon ab, ob das Medium Ihre Kontrolle verlässt. SSDs und Flash-Speicher verhalten sich anders als Magnetplatten, sodass einfaches Überschreiben Daten in umgeleiteten Blöcken (Remapped Blocks) belassen kann. Kryptografische Löschung, bei der der Verschlüsselungsschlüssel eines verschlüsselten Geräts vernichtet wird, ist wirksam, sofern Verschlüsselung aktiv war und die Schlüssel ordnungsgemäß verwaltet wurden. Verifizieren Sie stets das Ergebnis und führen Sie einen Nachweis.

### Datenremanenz

Remanenz bezeichnet Restdaten, die nach einem Löschvorgang verbleiben. Das Löschen einer Datei entfernt nur einen Zeiger. Auch Formatieren löscht nicht immer zuverlässig. Deshalb erfordern Entsorgungsregeln zugelassene Bereinigungsmethoden und eine Verifizierung.

### Handhabung in der Cloud und bei Dritten

Handhabungsregeln gelten ebenso für Cloud-Dienste und Lieferanten. Verträge legen fest, wo Daten liegen, wer darauf zugreifen darf, wie sie zurückgegeben und bei Vertragsende gelöscht werden. Kunden behalten die Rechenschaftspflicht für die Klassifizierung und die Auswahl von Diensten, die die Anforderungen der jeweiligen Stufe erfüllen.

### Regeln praxistauglich gestalten

Regeln sollten kurz, an die Kennzeichnung gekoppelt und durch Werkzeuge unterstützt sein: standardmäßige Verschlüsselung, Data Loss Prevention (DLP), sichere Druckfreigabe, freigegebene Austauschportale und automatisches Ablaufdatum für externe Links. Der einfachste Weg sollte der regelkonforme Weg sein.

## So funktioniert es in der Praxis

### Die drei Vorfälle der Kanzlei beheben

| Vorfall | Fehlende Anforderung | Neue Regel | Unterstützung |
|---|---|---|---|
| Laptop im Zug verloren | Regeln für Transport und Verschlüsselung | Vertrauliche oder streng vertrauliche Daten nur auf verschlüsselten, verwalteten Geräten; Geräte nie unbeaufsichtigt lassen; Verlust innerhalb einer Stunde melden | Vollverschlüsselung, Fernlöschung, Reiseeinweisung |
| Ausdrucke über Nacht liegen gelassen | Sicheres Drucken | Sichere Druckfreigabe ab Stufe Vertraulich | Drucker mit Ausweisfreigabe, täglicher Kontrollgang |
| Papier im Restmüll | Entsorgungsanforderungen | Verschlossene Sicherheitsbehälter und Kreuzschnitt-Schreddern durch geprüften Dienstleister, Zertifikat bei Abholung | Vertragsklauseln, Abholprotokoll |

### Entscheidung zur Bereinigung ausgemusterter Laufwerke

```
Datenträger:        Server-SSD mit Mandantenfalldaten (Streng vertraulich)
Verlässt Org.?:     Ja, Rückgabe an Leasinggeber
Verschlüsselung:    Vollständige Laufwerksverschlüsselung mit Schlüsseln im Unternehmens-KMS
Entscheidung:       Purge durch kryptografische Löschung (Schlüssel vernichten), danach
                    vom Hersteller unterstützter Secure-Erase-Befehl
Verifizierung:      Leseversuch auf Stichprobenblöcken; Ergebnis protokollieren
Nachweis:           Asset-ID, Datum, Methode, Ausführender, Zeuge, Zertifikat
```

Wäre das Laufwerk defekt und könnte keine Befehle mehr ausführen, wäre die Methode die physische Vernichtung mit Zertifikat des Dienstleisters.

### Überprüfung eines Handhabungsprozesses

Testen Sie anhand einer Stichprobe: Wählen Sie zehn vertrauliche Dokumente aus und verfolgen Sie deren Lebenszyklus. Wo lagen sie, wer hatte Zugriff, wie wurden sie geteilt und was geschah mit alten Kopien? Dokumentieren Sie Lücken und passen Sie Prozesse oder Werkzeuge an.

:::predict Eine ausgemusterte SSD enthielt Kundendateien und verlässt den Einflussbereich des Unternehmens. Im Anlagenbestand steht, dass die Verschlüsselung aktiviert war, aber der Schlüsselverlauf fehlt. Welche Entscheidung zur Datenbereinigung ist vertretbar?
Nicht auf kryptografisches Löschen vertrauen, solange es keine Nachweise für wirksame Verschlüsselung und Schlüsselverwaltung gibt. Die SSD bis zur Anwendung eines zugelassenen, für Datenträger und Sensibilität geeigneten Verfahrens zurückhalten, bei Bedarf einen qualifizierten Dienstleister beauftragen und Prüf- sowie Vernichtungsnachweise aufbewahren. Ein erfolgreich ausgeführter Befehl allein ist kein Beleg, wenn die Voraussetzung unbekannt ist.
:::
```oca-lab
{
  "id": "cissp-2-2-media-exit",
  "type": "branch",
  "title": "Ein vertretbares Verfahren für das Ausscheiden von Datenträgern wählen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Eine SSD mit Kundendaten verlässt das Unternehmen, doch der Anlagenbestand bestätigt weder die Verschlüsselung noch die Schlüsselkontrolle. Welche Maßnahme ist begründbar?",
      "choices": [
        {
          "label": "Ein zugelassenes Bereinigungsverfahren passend zum Datenträger und seiner Sensibilität auswählen, es anschließend verifizieren und dokumentieren.",
          "verdict": "best",
          "outcome": "Die Entscheidung zum Ausscheiden beruht nicht auf einer ungeprüften Annahme zur Verschlüsselung.",
          "explain": "Kryptografisches Löschen setzt Vertrauen in Verschlüsselung und Schlüsselverwaltung voraus.",
          "next": "second"
        },
        {
          "label": "Die Dateien löschen und die SSD an den Lieferanten zurückgeben.",
          "verdict": "avoid",
          "outcome": "Wiederherstellbare Daten können auf dem Gerät verbleiben.",
          "explain": "Das Löschen von Dateien ist keine verifizierte Bereinigung des Datenträgers."
        }
      ]
    },
    "second": {
      "prompt": "Der ausgewählte Bereinigungsdienst stellt eine Abschlussbescheinigung aus, aber ohne Seriennummer des Geräts. Was sollte die verwahrende Person tun?",
      "choices": [
        {
          "label": "Die Bescheinigung mit der Anlage abgleichen und einen Nachweis anfordern, der das bearbeitete Gerät eindeutig ausweist.",
          "verdict": "best",
          "outcome": "Aus der Dokumentation muss hervorgehen, welcher Datenträger wann bereinigt wurde.",
          "explain": "Der Nachweis muss das genehmigte Verfahren mit der konkreten Anlage verknüpfen."
        },
        {
          "label": "Den Anlagenbestand schließen, weil eine Bescheinigung ausgestellt wurde.",
          "verdict": "avoid",
          "outcome": "Die Bescheinigung belegt nicht, dass genau diese SSD bearbeitet wurde.",
          "explain": "Eine Dokumentation ohne Anlagenbezug verifiziert die Aussonderung nicht."
        }
      ]
    }
  }
}
```
### Die Entsorgungsdokumentation vervollständigen

Die verwahrende Person verknüpft den Arbeitsauftrag mit der Anlagenkennung der SSD, der Seriennummer, der Datenklassifizierung, dem genehmigten Verfahren, der ausführenden Person und dem Datum. Der Dienstleister stellt eine Bescheinigung aus, die dasselbe Gerät und Verfahren nennt. Die verwahrende Person prüft das Ergebnis anhand der unternehmensinternen Verifizierungsanforderungen, dokumentiert etwaige Abweichungen und schließt die Anlage erst, wenn alle Nachweise vollständig sind. Kann der Datenträger nicht bearbeitet oder verifiziert werden, bleibt er unter Kontrolle, bis eine genehmigte Alternative organisiert ist. So erhält das Unternehmen einen nachvollziehbaren Aussonderungsnachweis statt einer Entsorgungsbehauptung, die sich nur auf eine Lieferantenrechnung stützt.

:::warning Häufige Fehler
- **Kennzeichnungen ohne Regeln.** Mitarbeitende müssen wissen, was sie konkret anders tun sollen.
- **Regeln, die niemand befolgen kann.** Ist der sichere Weg langsam, nehmen Mitarbeitende Abkürzungen.
- **Sich auf Löschen oder Formatieren verlassen.** Nutzen Sie zugelassene Bereinigungsverfahren und verifizieren Sie diese.
- **Kopierer, Drucker und Telefone vergessen.** Auch diese Geräte speichern Daten.
- **Für jeden Datenträger dieselbe Methode verwenden.** SSDs, Bänder und Papier erfordern unterschiedliche Verfahren.
- **Fehlende Nachweise.** Bewahren Sie Zertifikate und Protokolle über die Vernichtung auf.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie Handhabungsanforderungen passend zur Klassifizierungsstufe und Lebenszyklusphase.
- Entscheiden Sie zwischen Clear, Purge und Destroy anhand von Sensibilität und der Frage, ob Datenträger Ihre Kontrolle verlassen.
- Erkennen Sie Datenremanenz und warum einfaches Löschen keine Bereinigung ist.
- Wissen Sie, dass kryptografische Löschung eine saubere Verschlüsselung und Schlüsselvernichtung voraussetzt.
- Wählen Sie Kontrollen, die sicheres Handeln zur einfachsten Option machen.
:::

## Zusammenfassung

- Handhabungsanforderungen übersetzen Klassifizierungsstufen in konkrete Regeln.
- Regeln decken Speicherung, Zugriff, Übertragung, Kopieren, Transport, Weitergabe und Entsorgung ab.
- Eine Matrix je Stufe macht die Vorgaben sichtbar und prüfbar.
- NIST SP 800-88 definiert Clear, Purge und Destroy.
- Verifizieren und dokumentieren Sie Bereinigungen, insbesondere wenn Datenträger Ihre Kontrolle verlassen.
- Unterstützen Sie Regeln mit Werkzeugen, damit der sichere Weg zugleich der bequeme Weg ist.
