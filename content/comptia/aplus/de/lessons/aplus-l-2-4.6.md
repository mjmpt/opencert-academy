---
id: aplus-l-2-4.6
exam: aplus
lang: de
title: "Unzulässige Inhalte, Datenschutz, Lizenzierung und Richtlinien"
summary: "Was Techniker beim Auffinden unzulässiger Inhalte oder eines Richtlinienverstoßes tun müssen (Erstreaktion, Beweismittelkette, Dokumentation), wie Lizenzmodelle und DRM funktionieren und wie Datenschutzregeln für PII, PHI und Zahlungsdaten die tägliche Support-Arbeit beeinflussen."
---

## Szenario

Während ein Techniker die Dateien eines Benutzers auf einen neuen Laptop überträgt, entdeckt er einen Ordner mit Bildern, die gegen die Unternehmensrichtlinie und möglicherweise gegen das Gesetz verstoßen. In derselben Woche findet ein anderer Techniker auf einem gemeinsam genutzten Desktop eine Tabellenkalkulation mit Kundenkartennummern, und ein Abteilungsleiter bittet den Helpdesk, eine Kopie einer Design-Anwendung „von der CD aus meinem früheren Job“ zu installieren. Für jede dieser Situationen gibt es klare Regeln darüber, was zu tun ist, was zu unterlassen ist und wer informiert werden muss.

## Was Sie wissen müssen

### Reaktion auf Vorfälle mit unzulässigen Inhalten

Wenn ein Techniker auf unzulässige Inhalte oder Aktivitäten stößt (illegales Material, Richtlinienverstöße, Hinweise auf Betrug):

1. **Identifizieren** Sie, was Sie gefunden haben, ohne weitere Dateien zu öffnen oder tiefer zu suchen als nötig.
2. **Melden** Sie den Fund über den vorgeschriebenen Meldeweg: Vorgesetzte, Sicherheitsteam, Personalabteilung oder Rechtsabteilung, je nach Richtlinie. Besprechen Sie den Vorfall nicht mit Kolleginnen, Kollegen oder dem Benutzer.
3. **Sichern** Sie die Beweise: löschen, kopieren, verschieben oder verändern Sie nichts. Belassen Sie das Gerät im vorgefundenen Zustand oder verwahren Sie es sicher gemäß Anweisung.
4. **Beweismittelkette (Chain of Custody)**: Wird das Gerät als Beweismittel eingezogen, dokumentieren Sie, wer es wann entgegengenommen hat und welche Schritte erfolgt sind, damit es vor Gericht verwertbar bleibt.
5. **Dokumentieren** Sie Ihre Handlungen mit Uhrzeiten und sachlichen Fakten, nicht mit Vermutungen.

Techniker ermitteln nicht auf eigene Faust. Das Verändern von Beweismitteln, selbst in guter Absicht, kann diese unbrauchbar machen und gegen das Gesetz verstoßen.

### Lizenzierung

| Modell | Bedeutung |
|---|---|
| Pro Benutzer (Per User) | Jede namentlich benannte Person benötigt eine Lizenz |
| Pro Gerät / Arbeitsplatz (Per Device / Per Seat) | Jedes Gerät benötigt eine Lizenz |
| Gleichzeitig (Concurrent) | Eine festgelegte Anzahl an Nutzern zur selben Zeit |
| Abonnement (Subscription) | Regelmäßige Zahlung; funktioniert bei Nichtverlängerung nicht mehr |
| Unbefristet (Perpetual) | Einmalig für eine Version erworben; Aktualisierungen können extra kosten |
| Open Source | Kostenfrei nutzbar unter Lizenzbedingungen (GPL, MIT, Apache), die Auflagen enthalten können |
| Private versus geschäftliche Nutzung | Viele „kostenlose“ Lizenzen gelten nur privat; geschäftliche Nutzung erfordert eine kommerzielle Lizenz |
| EULA | Endbenutzer-Lizenzvertrag: die rechtlichen Nutzungsbedingungen |

**Digital Rights Management (DRM)** schränkt das Kopieren oder Nutzen von Medien und Software technisch ein. **Gültige Lizenzen** müssen nachverfolgt werden: Unlizenzierte Nutzung setzt das Unternehmen Prüfungen, Bußgeldern und Sicherheitsrisiken durch manipulierte Software aus. Software von Datenträgern eines früheren Arbeitgebers zu installieren ist nicht zulässig, da die Lizenz jenem Arbeitgeber gehört.

### Regulierte Daten

- **PII (personenbezogene Daten, Personally Identifiable Information)**: Namen, Adressen, Ausweisnummern, E-Mail-Adressen und andere Angaben, die eine Person identifizieren. Geschützt durch Datenschutzgesetze wie die EU-DSGVO.
- **PHI (geschützte Gesundheitsdaten, Protected Health Information)**: Krankenakten und zugehörige Daten; in vielen Ländern durch besondere Gesundheitsdatenschutzgesetze geschützt.
- **PCI-Daten (Payment Card Industry)**: Kartennummern und zugehörige Zahlungsdaten; der PCI-DSS-Standard legt Sicherheitsanforderungen für alle fest, die diese speichern, verarbeiten oder übertragen.
- **Behördliche und exportkontrollierte Daten**: eingestufte oder kontrollierte Informationen mit speziellen Handhabungsvorschriften.
- **Aufbewahrungsfristen (Data Retention)**: Gesetze und Richtlinien, die festlegen, wie lange Daten gespeichert und wann sie gelöscht werden müssen.

Techniker kommen mit diesen Daten mittelbar in Berührung, wenn sie Geräte reparieren und Dateien verschieben. Grundregeln: greifen Sie nur auf das zu, was für die Aufgabe nötig ist, kopieren Sie keine Daten auf private Geräte, melden Sie Daten an unzulässigen Speicherorten und halten Sie Aufbewahrungs- und Löschvorgaben ein.

### Richtlinien

Richtlinien zur akzeptablen Nutzung (AUP), Datenverarbeitungsrichtlinien, BYOD-Richtlinien und Datenschutzhinweise legen für Benutzer und Personal fest, was erlaubt ist. Techniker setzen technische Kontrollen durch und melden Verstöße; sie erteilen keine Ausnahmen im Alleingang.

### Software-Lizenzprüfungen

Hersteller können prüfen, wie ihre Software eingesetzt wird. Bewahren Sie Kaufbelege auf, verwalten Sie Lizenzschlüssel in einem sicheren System und führen Sie ein genaues Software-Inventar, idealerweise mithilfe eines Erkennungswerkzeugs. Entfernen Sie Software von Geräten, die sie nicht mehr benötigen, damit Lizenzen für andere frei werden.

## So funktioniert es in der Praxis

```text
Unzulässige Bilder bei der Dateiübertragung gefunden:
  - Übertragung stoppen; keine weiteren Dateien öffnen; Ordnerpfad und Uhrzeit notieren
  - IT-Leitung / Sicherheitsverantwortliche gemäß Richtlinie anrufen; Benutzer nicht informieren
  - Alten Laptop gemäß Anweisung eingeschaltet lassen; mit Chain-of-Custody-Formular übergeben:
    Gegenstand, Seriennummer, von, an, Datum/Uhrzeit, Unterschrift, Grund
  - Sachliche Notizen in einem zugriffsbeschränkten Vorfallsprotokoll erfassen (nicht in der normalen Ticket-Warteschlange)

Kartennummern in einer freigegebenen Tabelle:
  - Dem Sicherheitsteam melden (möglicher PCI-DSS-Verstoß)
  - Datei nicht per E-Mail versenden oder kopieren; der Datenverantwortliche verschiebt sie auf ein
    freigegebenes System oder löscht sie gemäß Anweisung; Sicherungen und Synchronisationskopien prüfen
  - Eine DLP-Regel vorschlagen, die Kartennummern in Dokumenten erkennt

„Installation von der CD aus meinem alten Job“:
  - Höflich ablehnen; erklären, dass die Lizenz dem anderen Unternehmen gehört
  - Beschaffungsantrag für eine ordnungsgemäße Lizenz stellen oder eine freigegebene Alternative vorschlagen
```

### Datenschutz während Support-Sitzungen

Fragen Sie bei Fernwartungs- oder Vor-Ort-Einsätzen nach, bevor Sie persönliche Dateien oder E-Mails ansehen, schließen Sie Fenster, die für die Aufgabe nicht benötigt werden, und fertigen Sie keine Screenshots an, auf denen unbeteiligte personenbezogene Daten zu sehen sind. Fernwartungswerkzeuge sollten dem Benutzer anzeigen, dass eine Sitzung aktiv ist, und ihm ermöglichen, sie zu beenden. Protokollieren Sie Sitzungen, damit nachvollziehbar ist, wer worauf zugegriffen hat.

Wenn Sie unsicher sind, wie Sie mit sensiblen Daten oder Inhalten umgehen sollen, auf die Sie stoßen, halten Sie inne und fragen Sie vor dem Handeln Ihre Führungskraft oder das Sicherheitsteam. Eine kurze Verzögerung ist immer besser als eine gut gemeinte Aktion, die Beweismittel zerstört, regulierte Daten weiter verbreitet oder gegen einen Lizenzvertrag verstößt. Dokumentieren Sie die Frage und die Antwort zur späteren Nachvollziehbarkeit im zugriffsbeschränkten Protokoll.

Halten Sie Richtlinien, Ansprechpartner und das Meldeformular für jeden Techniker leicht auffindbar bereit.

## Häufige Fehler

- **Selbst ermitteln** oder Kolleginnen und Kollegen zeigen, was Sie gefunden haben.
- **Beweismittel löschen oder verschieben.**
- **Fehlende Nachweise zur Beweismittelkette** für Geräte, die an Ermittler übergeben werden.
- **Software ohne gültige Lizenz installieren** oder private Lizenzen geschäftlich nutzen.
- **Sensible Daten per E-Mail versenden**, um sie „an einen sicheren Ort zu bringen“.

## Prüfungsschwerpunkt

- Wenden Sie das Verfahren bei unzulässigen Inhalten an: identifizieren, über vorgesehene Wege melden, Beweise sichern, Beweismittelkette einhalten, dokumentieren.
- Erklären Sie Lizenzmodelle, EULAs, DRM, Open Source, private versus geschäftliche Nutzung und Lizenzverfolgung.
- Erkennen Sie regulierte Daten: PII, PHI, PCI, behördliche Daten sowie Aufbewahrungspflichten.
- Befolgen Sie Richtlinien wie AUPs und Datenschutzregeln im Support-Alltag.

## Zusammenfassung

- Bei unzulässigem Fund: stoppen, melden, sichern, dokumentieren; nicht allein ermitteln.
- Die Beweismittelkette hält Beweise verwertbar.
- Jedes installierte Programm benötigt eine für den Einsatzzweck gültige Lizenz.
- PII, PHI und Kartendaten erfordern besondere Handhabung und eine Meldung bei Fehlplatzierung.
- Greifen Sie nur auf die Daten zu, die für Ihre Aufgabe erforderlich sind.
