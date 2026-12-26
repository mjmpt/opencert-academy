---
id: cissp-l-1.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.1
lang: de
title: 'Berufsethik: der ISC2 Code of Ethics und der Verhaltenskodex Ihrer Organisation'
summary: Die vier Grundsätze in ihrer Rangfolge, wie Sie sie bei Konflikten anwenden und was geschieht, wenn ein Mitglied dagegen verstößt.
origin: ai-draft
sources:
- url: https://www.isc2.org/ethics
  title: ISC2 Code of Ethics
  checked: 2026-11-23
  expect:
  - code of ethics
  - protect society
  - act honorably
- url: https://www.isc2.org/about/governance/professional-conduct-committee
  title: ISC2 Professional Conduct (Ethics) Committee
  checked: 2026-12-12
  expect:
  - ethical misconduct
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
Eine CISSP-Zertifizierte arbeitet als Sicherheitsleiterin bei einem Zahlungsdienstleister. Bei einer Designprüfung stellt sie fest, dass eine neue Funktion vollständige Kartennummern im Klartext in einer Datenbank speichert, auf die drei externe Auftragnehmer lesend zugreifen können. Der Vertriebsleiter erklärt, der Starttermin sei vertraglich mit einem Einzelhandelspartner festgelegt, und bittet sie, „das bis nach dem Start vertraulich zu behandeln“. Ihr eigener Vorgesetzter ist zwei Wochen im Urlaub. Sie hat keine schriftliche Befugnis, die Freigabe zu stoppen, weiß aber, welchen Wert die Daten für einen Angreifer haben und welchen Schaden die Karteninhaber erleiden könnten. Sie muss entscheiden, was sie der Gesellschaft, ihrem Arbeitgeber, dem Berufsstand und ihrer eigenen Integrität schuldet, und in welcher Reihenfolge.
:::

## Was Sie wissen müssen

### Warum Ethik ein Prüfungsthema ist

Eine Sicherheitsfachkraft verfügt über privilegiertes Wissen. Sie können E-Mails lesen, Gehälter einsehen, Protokollierung abschalten und entscheiden, welche Risiken die Geschäftsleitung erreichen. Niemand kann all das vollständig überwachen, daher ist der Berufsstand auf einen gemeinsamen Kodex angewiesen. ISC2 verlangt von jedem Mitglied die Anerkennung des Code of Ethics. Die Prüfung testet nicht, ob Sie ihn auswendig aufsagen können. Sie prüft, ob Sie die Antwort wählen, die eine vertrauenswürdige Fachkraft wählt, wenn Pflichten gegenüber Arbeitgeber, Gesetz, Öffentlichkeit und eigener Karriere in unterschiedliche Richtungen weisen.

### Die Präambel und die vier Grundsätze

Der ISC2 Code of Ethics umfasst eine kurze Präambel und vier Grundsätze (Canons). Die Präambel besagt, dass Sicherheit und Wohl der Gesellschaft sowie die Pflicht gegenüber unseren Auftraggebern an erster Stelle stehen und dass ethisches Handeln Voraussetzung für das Führen der Zertifizierung ist. Die Grundsätze sind in einer verbindlichen Rangfolge aufgeführt, die bei Konflikten entscheidend ist.

| Rang | Grundsatz (sinngemäß) | Was er von Ihnen verlangt |
|---|---|---|
| 1 | Schutz der Gesellschaft, des Gemeinwohls, des notwendigen öffentlichen Vertrauens sowie der Infrastruktur | Öffentliche Sicherheit und die Integrität gemeinsamer Systeme stehen über jedem einzelnen Arbeitgeber oder Kunden |
| 2 | Ehrenhaftes, ehrliches, gerechtes, verantwortungsvolles und rechtmäßiges Handeln | Nicht lügen, bekannte Risiken nicht verbergen, die Gesetze der Länder einhalten, in denen Sie arbeiten |
| 3 | Sorgfältige und kompetente Leistungserbringung für Auftraggeber | Das erfüllen, wofür Arbeitgeber oder Kunde Sie beauftragt haben, mit der Kompetenz, die Sie beanspruchen |
| 4 | Weiterentwicklung und Schutz des Berufsstands | Wissen teilen, Mentoring leisten und Handlungen vermeiden, die dem Vertrauen in die Sicherheitsarbeit schaden |

Die Regel ist einfach zu formulieren. Wenn zwei Grundsätze in Konflikt geraten, gewinnt die niedrigere Nummer. Eine Anweisung eines Kunden (Grundsatz 3) rechtfertigt niemals eine Täuschung der Öffentlichkeit (Grundsatz 1 und 2). Der Wunsch, das Ansehen des Berufsstands zu schützen (Grundsatz 4), rechtfertigt niemals das Verschweigen eines Vorfalls gegenüber den Betroffenen.

### Auftraggeber und wer dazu zählt

Ein Auftraggeber (Principal) ist die Partei, der Sie dienen: Ihr Arbeitgeber, ein Mandant oder ein Kunde, den Sie beraten. Grundsatz 3 besagt, dass Sie Auftraggebern sorgfältig dienen, jedoch nur innerhalb der Grenzen der Grundsätze 1 und 2. Deshalb ist „mein Vorgesetzter hat es mir befohlen“ in der Prüfung niemals eine vollständige Rechtfertigung.

### Unternehmensrichtlinien und weitere Kodizes

Ihr Arbeitgeber verfügt in der Regel über einen Verhaltenskodex (Code of Conduct) mit Ethikregeln. Berufsverbände veröffentlichen weitere Kodizes, etwa für IT-Audit und digitale Forensik. Eine gute Sicherheitsführungskraft hilft dabei, den Unternehmenskodex zu verfassen und durchzusetzen, schult Mitarbeitende darin und nutzt ihn zur Klärung von Grauzonen. Der Unternehmenskodex ergänzt Pflichten (beispielsweise kein privater Gebrauch von Überwachungsdaten), senkt aber niemals die durch Gesetz oder ISC2-Grundsätze gesetzte Messlatte. Bei einem Konflikt gilt zuerst das Gesetz, dann die ISC2-Grundsätze, danach die Regeln des Arbeitgebers.

### Typische ethische Konfliktpunkte in der Sicherheitsarbeit

- **Privilegierter Zugriff**: Daten lesen, für die Sie keinen geschäftlichen Bedarf haben, selbst wenn Sie technisch darauf zugreifen können.
- **Überwachung**: Mitarbeitende über das durch Richtlinie und Gesetz erlaubte Maß hinaus beobachten oder Überwachungsdaten aus Rache nutzen.
- **Offenlegung**: Entscheiden, wie und wann eine Schwachstelle oder ein Sicherheitsvorfall gemeldet wird.
- **Kompetenz**: Aufträge in einem Fachgebiet annehmen, das Sie nicht beherrschen, etwa Forensik oder eine stark regulierte Branche, und Vermutungen als Fakten darstellen.
- **Interessenkonflikte**: Ein Produkt eines Anbieters empfehlen, der Sie bezahlt, oder ein System prüfen, das Sie selbst gebaut haben.
- **Missbrauch von Werkzeugen**: Systeme testen, für deren Prüfung Sie keine Autorisierung hatten.

### Meldungen und Beschwerden

Wer bei ISC2 eine formelle Beschwerde einreicht, benennt den betroffenen Kanon und legt dar, welchen Schaden das Verhalten verursacht hat. Bei Kanon 1 und 2 kann sich jeder beschweren, der einen eigenen Schaden geltend macht. Bei Kanon 3 ist das dem Arbeitgeber oder einem vertraglichen Auftraggeber des Mitglieds vorbehalten. Bei Kanon 4 muss die Beschwerde von einer anderen zertifizierten oder zugelassenen Fachkraft kommen, die einem Ethikkodex folgt. Das Professional Conduct Committee prüft die vorgelegten Belege und gibt dem Vorstand Empfehlungen. Es ermittelt nicht im Auftrag der beschwerdeführenden Person.

## So funktioniert es in der Praxis

### Anwendung der Rangfolge auf das Zahlungsszenario

Eine kurze Entscheidungsmethode funktioniert für die meisten Prüfungsszenarien und Praxisfälle.

1. Fakten ohne Wertungen festhalten: Kartennummern im Klartext, drei Auftragnehmer mit Lesezugriff, Start in fünf Tagen.
2. Auflisten, wer geschädigt oder geschützt werden kann: Karteninhaber, das Unternehmen, der Einzelhandelspartner, Prüfer, der Berufsstand.
3. Jeden Druck einem Grundsatz zuordnen: Die Bitte des Vertriebsleiters ist Druck auf Ebene von Grundsatz 3; der Schaden für Karteninhaber betrifft Grundsatz 1; das Verschweigen eines bekannten Mangels betrifft Grundsatz 2.
4. Die Maßnahme wählen, die den betroffenen Grundsatz mit der niedrigsten Nummer erfüllt und den geringsten zusätzlichen Schaden verursacht.
5. Die Entscheidung und den gewählten Weg dokumentieren.

Ein Eintrag im Ethik-Entscheidungsprotokoll für diesen Fall sieht wie folgt aus.

```
Datum:        2026-11-23
Thema:        Kartennummern (PAN) im Klartext gespeichert, Lesezugriff für Auftragnehmer
Fakten:       Bei Designprüfung entdeckt; Start in 5 Tagen; Vorgesetzter im Urlaub
Grundsätze:   1 (öffentliches Vertrauen) und 2 (Ehrlichkeit) wiegen schwerer als 3 (Termin)
Optionen:     a) schweigen  b) intern schriftlich eskalieren
              c) Freigabe verweigern  d) an die Presse gehen
Entscheidung: b) und c). Schriftlicher Risikobericht an stellvertretenden CISO und Risikoausschuss,
              Freigabe zurückgehalten, bis Tokenisierung oder Verschlüsselung umgesetzt ist
Ergebnis:     Start um 12 Tage verschoben, Tokenisierungsdienst ergänzt
Folgeaktion:  Prüfpunkt zur PAN-Speicherung in die Vorlage für Designprüfungen aufnehmen
```

Beachten Sie, was das Protokoll vermeidet. Es geht nicht als ersten Schritt an die Presse, weil interne Kanäle bestehen und noch nicht versagt haben. Es behebt den Fehler nicht stillschweigend unter Verheimlichung seiner Existenz. Es übernimmt auch nicht die Darstellung des Vertriebsleiters.

### Die Eskalationsleiter

Eskalieren Sie in dieser Reihenfolge, sofern keine unmittelbare Gefahr besteht: Ihr Vorgesetzter, die nächsthöhere Führungsebene, der CISO oder der Risikoausschuss, die interne Revision oder die Rechtsabteilung, der Prüfungsausschuss des Vorstands und erst dann externe Stellen wie Aufsichtsbehörden oder Strafverfolgungsbehörden. Steigen Sie eine Stufe höher, wenn die vorherige nicht handelt und Schaden wahrscheinlich ist. Überspringen Sie Stufen nur bei unmittelbarer Gefahr für Leben oder kritische Infrastrukturen oder wenn eine Person auf der Eskalationsleiter selbst am Fehlverhalten beteiligt ist. Halten Sie jeden Schritt schriftlich fest.

### Weitere Übungsfälle

Ein Berater entdeckt bei der Reparatur eines Laptops private Fotos einer Führungskraft. Er schließt die Dateien, spricht mit niemandem darüber und vermerkt den Zugriff im Arbeitsauftrag: Das ist ehrlich, kompetent und respektiert den Auftraggeber. Eine Administratorin wird gebeten, die E-Mails eines ausscheidenden Mitarbeitenden zu lesen, „um zu sehen, mit wem er spricht“. Sie verlangt eine schriftliche Genehmigung von Rechtsabteilung und Personalabteilung, weil ihr Zugriff für den Betrieb besteht, nicht für Neugier. Ein Sicherheitsforscher findet eine Schwachstelle im Portal eines Zulieferers und meldet sie über dessen Offenlegungskanal, bevor er etwas öffentlich macht.

:::predict Nachweis: Die Zahlungsfunktion speichert vollständige Kartennummern unverschlüsselt, externe Auftragnehmer können sie abfragen, und der Vertriebsleiter bittet die Sicherheitsverantwortliche, bis nach der Einführung zu warten. Welche Pflicht bestimmt die nächste Entscheidung?
Die Sicherheitsverantwortliche sollte die Offenlegung dokumentieren und über einen geeigneten internen Risiko- oder Führungskanal eskalieren. Sie sollte die Sicherheitsfreigabe zurückhalten, bis ein angemessener Schutz eingerichtet ist. Der geplante Einführungstermin ist ein geschäftliches Anliegen, beseitigt aber nicht den vorhersehbaren Schaden für Karteninhaber. Die Erfassung der Fakten, betroffenen Personen und Entscheidung sorgt für eine nachvollziehbare Reaktion. Die Verantwortliche sollte keine unbelegten Behauptungen zu gesetzlichen Meldepflichten aufstellen und die Rechtsberatung einbeziehen, wenn solche Pflichten gelten könnten. Diese Reaktion berücksichtigt das öffentliche Interesse und ehrliches Handeln und bietet dem Arbeitgeber zugleich einen praktikablen Weg zur Risikominderung.
:::

:::warning Häufige Fehler
- **Loyalität zum Arbeitgeber als oberste Pflicht behandeln.** Grundsatz 3 steht an dritter Stelle. Wenn die Befolgung einer Anweisung der Öffentlichkeit schadet oder Unehrlichkeit verlangt, hat die Anweisung das Nachsehen.
- **Sofort an die Presse oder in soziale Medien gehen.** Öffentliche Bekanntgabe kann eigenen Schaden anrichten. Nutzen Sie zuerst interne und formelle Kanäle und dokumentieren Sie diese.
- **Das Problem still beheben und schweigen.** Verheimlichung verstößt gegen Grundsatz 2, selbst wenn das technische Ergebnis gut ist.
- **Arbeit annehmen, für die Sie nicht kompetent sind.** Sprechen Sie es offen an, ziehen Sie eine Fachkraft hinzu oder lehnen Sie ab. Grundsatz 3 umfasst Kompetenz.
- **Legal mit ethisch verwechseln.** Eine Handlung kann legal und dennoch unethisch sein, etwa die E-Mails einer ungeliebten Person zu lesen, weil Ihre Rolle dies technisch erlaubt. Denken Sie auch an das Umgekehrte: Brechen Sie kein Gesetz, um das Richtige zu tun.
- **Annehmen, der ISC2-Kodex ersetze den Unternehmenskodex.** Beide gelten, und die strengere Regel bestimmt Ihr Verhalten.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie die Grundsätze ein und lösen Sie Konflikte nach Rangfolge: zuerst die Gesellschaft, dann Ehrlichkeit und Rechtmäßigkeit, dann Auftraggeber, dann der Berufsstand.
- Wählen Sie die Antwort, die über ordnungsgemäße interne Kanäle eskaliert und die Entscheidung dokumentiert, nicht jene, die das Problem verbirgt oder sofort an die Öffentlichkeit geht.
- Erkennen Sie, dass die Anweisung eines Vorgesetzten, ein Termin oder eine Vertragsklausel weder Gesetzesverstöße noch eine Schädigung der Öffentlichkeit entschuldigt.
- Unterscheiden Sie Probleme bei Kompetenz, Interessenkonflikten und Missbrauch von Privilegien und ordnen Sie sie dem jeweils betroffenen Grundsatz zu.
- Wissen Sie, dass Mitglieder andere melden können, Verstöße zum Verlust der Zertifizierung führen können und Unternehmensrichtlinien den ISC2-Kodex sowie Gesetze ergänzen, aber niemals außer Kraft setzen.
:::

## Zusammenfassung

- Der ISC2 Code of Ethics umfasst vier geordnete Grundsätze: Gesellschaft, ehrenhaftes und rechtmäßiges Handeln, Dienst am Auftraggeber sowie den Berufsstand.
- Frühere Grundsätze gewinnen bei Konflikten, sodass das öffentliche Interesse vor dem Termin des Arbeitgebers steht.
- Eskalieren Sie schriftlich über interne Kanäle und wenden Sie sich nur dann nach außen, wenn diese versagen oder unmittelbare Gefahr besteht.
- Verbergen Sie keine bekannten Risiken, übernehmen Sie keine Aufgaben außerhalb Ihrer Kompetenz und missbrauchen Sie keine privilegierten Zugriffe.
- Unternehmensrichtlinien ergänzen den ISC2-Kodex und sind durch Gesetz und Grundsätze begrenzt.
- Führen Sie ein Entscheidungsprotokoll, damit Sie später belegen können, dass Sie überlegt und ehrlich gehandelt haben.
