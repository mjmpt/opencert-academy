---
id: cissp-l-8.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.3
lang: de
title: Die Wirksamkeit von Softwaresicherheit bewerten
summary: 'Wie sich beurteilen lässt, ob Softwaresicherheit funktioniert: Verifizierung gegen Standards wie OWASP ASVS, Auditierung und Protokollierung
  von Änderungen, Risikoanalyse und Risikominderung sowie Kennzahlen, die Verbesserungen über die Zeit zeigen.'
origin: ai-draft
sources:
- url: https://owasp.org/www-project-application-security-verification-standard/
  title: Application Security Verification Standard (OWASP ASVS)
  checked: 2026-11-25
  expect:
  - verification standard
- url: https://csrc.nist.gov/pubs/sp/800/218/final
  title: SP 800-218, Secure Software Development Framework (SSDF) (NIST)
  checked: 2026-11-25
  expect:
  - secure software development framework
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
Eine Behörde lagert die Entwicklung eines Bürgerportals für Sozialleistungen aus. Der Lieferant erklärt, die Anwendung sei "Secure by Design" und bestehe seine eigenen Scans. Die CISO der Behörde soll vor dem Start die Freigabe erteilen. Sie möchte sich nicht auf Zusicherungen verlassen. Sie braucht Nachweise: welche Sicherheitsanforderungen das Portal erfüllt, wie Code-Änderungen gesteuert und protokolliert werden, welche Risiken verbleiben und wer sie akzeptiert hat. Außerdem benötigt sie Kennzahlen, die nach dem Start zeigen, ob sich die Softwaresicherheit verbessert oder verschlechtert. Diese Lektion behandelt, wie die Wirksamkeit von Softwaresicherheit bewertet wird.
:::

## Was Sie wissen müssen

### Wirksamkeit statt bloßer Aktivität

Scanner auszuführen und Reviews abzuhalten sind Aktivitäten. Wirksamkeit bedeutet, dass die Software Angriffen tatsächlich standhält und Schwächen rechtzeitig gefunden und behoben werden. Eine Bewertung sucht nach Nachweisen dafür, dass Sicherheitsanforderungen erfüllt sind, dass Prozesse Probleme abfangen und dass das verbleibende Risiko von den richtigen Personen verstanden und akzeptiert wird.

### Verifizierung gegen einen Standard

Ein **Verifizierungsstandard** verwandelt "sicher" in eine Liste überprüfbarer Anforderungen. Der **OWASP Application Security Verification Standard (ASVS)** liefert Anforderungen für Webanwendungen und Dienste, gegliedert nach Bereichen wie Authentifizierung, Sitzungsmanagement, Zugriffskontrolle, Eingabevalidierung, Kryptografie, Fehlerbehandlung und Protokollierung sowie Datenschutz. Er definiert **Stufen (Levels)** mit steigender Strenge: die niedrigste für grundlegende Sicherheit, eine mittlere Stufe für die meisten Anwendungen mit sensiblen Daten und die höchste für kritische Anwendungen. Eine Organisation wählt die Stufe nach Risiko und nutzt die Anforderungen als Akzeptanzkriterien und als Testplan.

### Nachweisquellen

| Nachweis | Was er zeigt |
|---|---|
| Rückverfolgbarkeit der Sicherheitsanforderungen | Jede Anforderung ist mit Design, Code und Tests verknüpft |
| Testergebnisse (SAST, DAST, SCA, Penetrationstest) | Bekannte Schwächen gefunden und ihr aktueller Status |
| Code-Review-Protokolle | Änderungen wurden von qualifizierten Personen geprüft |
| Threat Models | Risiken im Design berücksichtigt und wie sie behandelt wurden |
| Daten aus dem Schwachstellenmanagement | Behebungszeit, offene Befunde nach Schweregrad |
| Lieferantenerklärungen gegen SSDF-Praktiken | Prozessreife des Lieferanten |

Das NIST SSDF wird häufig genutzt, um Lieferanten zu befragen, wie sie Software entwickeln: wie sie Code schützen, Änderungen prüfen, testen und auf Schwachstellen reagieren.

### Auditierung und Protokollierung von Änderungen

Die Wirksamkeit von Software hängt von kontrollierten Änderungen ab. Prüfer kontrollieren:

- jede Änderung an Code und Konfiguration wird in der Versionskontrolle mit Autor, Zeitpunkt und Grund nachverfolgt;
- Änderungen werden vor der Veröffentlichung geprüft und genehmigt, mit Trennung zwischen Autor und Genehmigendem;
- Deployments werden protokolliert und mit genehmigten Änderungen sowie spezifischen Builds verknüpft;
- die Produktion kann nicht außerhalb der Pipeline geändert werden, oder solche Änderungen werden erkannt und untersucht.

Anwendungen selbst sollten sicherheitsrelevante Ereignisse protokollieren, etwa Anmeldungen, fehlgeschlagene Autorisierungen, Änderungen an sensiblen Daten und administrative Aktionen, sodass Untersuchungen unterstützt werden, ohne Geheimnisse oder übermäßig viele personenbezogene Daten zu protokollieren.

### Risikoanalyse und Risikominderung

Bewertungsergebnisse fließen in die **Risikoanalyse** ein: Wie wahrscheinlich ist bei jeder Schwäche eine Ausnutzung, und wie groß ist die Auswirkung? Optionen sind **Mindern** (Code korrigieren, Kontrolle hinzufügen), **Übertragen** (Vertrag oder Versicherung, wo angemessen), **Vermeiden** (Funktion entfernen) oder **Akzeptieren** (mit dokumentierter Genehmigung durch einen autorisierten Verantwortlichen). Verbleibende Risiken bei Release werden mit Verantwortlichen und Überprüfungsdaten aufgelistet.

### Kennzahlen im Zeitverlauf

Nützliche Kennzahlen für Softwaresicherheit sind:

- Schwachstellendichte (Befunde pro Codegröße oder pro Release);
- Behebungszeit nach Schweregrad;
- Prozentsatz der Releases, die Sicherheits-Gates ohne Ausnahmen bestehen;
- Wiederauftreten: derselbe Schwachstellentyp erscheint erneut;
- Abdeckung von Sicherheitstests über Anwendungen und Code hinweg.

Trends sind wichtiger als Einzelwerte.

### Wer die Bewertung durchführt

Unabhängigkeit ist bei der Beurteilung der Wirksamkeit entscheidend. Entwickler, die ihren eigenen Code testen, prüfen eher das, was sie zu bauen erwarteten, nicht das, was ein Angreifer versuchen würde. Ein gestaffelter Ansatz bewährt sich: Entwickler führen Unit-Tests und SAST in der Pipeline aus, ein internes Anwendungssicherheitsteam übernimmt Design-Reviews und gezielte Tests, und ein unabhängiger Tester oder Auditor führt die abschließende Bewertung für Releases mit hohem Risiko durch. Jede Ebene berichtet in einer Form, die die nächste nutzen kann, damit Befunde zwischen den Teams nicht verloren gehen.

### Von Befunden zu Entscheidungen

Eine Bewertung endet mit einer Entscheidung, nicht nur mit einem Bericht. Jeder Befund erhält einen Schweregrad, einen Verantwortlichen und ein Zieldatum. Befunde, die vor dem Release nicht behoben werden können, durchlaufen eine formale Risikoakzeptanz durch jemanden mit der Befugnis, dieses Risiko zu akzeptieren, samt kompensierender Kontrolle und festgelegtem Überprüfungsdatum. Ein Befund, der ohne Verantwortlichen oder Datum akzeptiert wird, wird nicht gemanagt; er wird schlicht vergessen. Das Verfolgen des Alters offener Befunde und der Anzahl akzeptierter Risiken pro System zeigt dem Management, ob der Prozess funktioniert oder ob sich still Risiko aufbaut.

## So funktioniert es in der Praxis

### Die Freigabe des Leistungsportals

```text
Standard:  mittlere ASVS-Stufe gewählt (Portal verarbeitet personenbezogene und Finanzdaten)
Vom Lieferanten angeforderte Nachweise:
  * Rückverfolgbarkeit von Anforderungen zu Tests für alle ASVS-Punkte im Scope
  * SAST-, SCA- und DAST-Berichte mit offenen Befunden und Behebungsdaten
  * unabhängiger Penetrationstest-Bericht (von der Behörde beauftragter Tester)
  * Versionskontroll- und Pipeline-Logs, die Review vor jedem Merge zeigen
  * SSDF-Selbsterklärung mit unterstützenden Dokumenten
Ergebnisse:
  * 92 % der ASVS-Anforderungen verifiziert; 6 teilweise erfüllt, 2 nicht erfüllt
  * nicht erfüllt: Benachrichtigung bei Kontosperrung; Audit-Log für Admin-Datenexporte
  * Pentest: ein hoher Befund (IDOR beim Dokument-Download), behoben und nachgetestet
Risikoentscheidung:
  * 2 unerfüllte Punkte: vor Launch beheben (Admin-Export-Log) oder mit
    kompensierender Überwachung für 60 Tage akzeptieren (Sperrbenachrichtigung), akzeptiert vom
    Programmleiter, Überprüfungsdatum festgelegt
Kennzahlen nach Launch: monatlicher Bericht zu offenen Befunden, Behebungszeit, wiederkehrenden Typen
```

### Eine Stichprobe des Änderungs-Audits

Das Team der CISO zieht eine Stichprobe von 25 Merges in den Main-Branch und bestätigt, dass jeder einen anderen Prüfer als den Autor, bestandene Checks und ein verknüpftes Ticket hatte. Ein Merge umging das Review während eines Ausfalls; er wird als Notfalländerung erfasst und nachträglich geprüft.

:::predict Das Vorteilsportal meldet, dass alle Sicherheitsscans ausgeführt wurden. In einer Stichprobe der Bewertung finden sich jedoch ungelöste schwerwiegende Befunde ohne verantwortliche Person oder Beleg für einen erneuten Test. Welche Schlussfolgerung ist belegt?
Die Belege zeigen, dass Scans ausgeführt wurden, nicht aber, dass die Befunde wirksam bearbeitet wurden. Dokumentieren Sie die Lücken, weisen Sie verantwortliche Personen und Fristen zu, bewerten Sie das verbleibende Risiko und verlangen Sie nach der Behebung Belege für erneute Tests. Berichten Sie Scan-Aktivität getrennt von Behebung und überprüften Ergebnissen.
:::

Eine Bewertung sollte Belege für den Entwurf einer Kontrolle von Belegen für ihre wirksame Anwendung unterscheiden. Eine schriftliche Regel kann eine unabhängige Prüfung verlangen. Stichproben aus Zusammenführungsdatensätzen zeigen, ob diese Prüfungen tatsächlich stattfanden und Ausnahmen behandelt wurden. Ebenso kann ein Scannerbericht Befunde zu einem bestimmten Zeitpunkt zeigen, während Behebungstickets und Ergebnisse erneuter Tests belegen, wie die Organisation reagiert hat. Legen Sie Grundgesamtheit und Stichprobenverfahren so fest, dass eine andere prüfende Person die Bewertung wiederholen kann. Erfassen Sie die Belegtermine, denn ein Bericht von vor einer größeren Veröffentlichung beschreibt den aktuellen Dienst möglicherweise nicht mehr. Befunde sollten Zustand, stützende Belege, Auswirkungen und zuständige verantwortliche Person nennen. Empfehlungen sollten umsetzbar und mit einer Risikobehandlungsentscheidung verknüpft sein. Bei teilweise erfüllten Anforderungen können weitere Belege, eine Korrekturmaßnahme oder die formelle Annahme eines Restrisikos nötig sein. Kennzahlen helfen beim Periodenvergleich. Vor Schlussfolgerungen sollte das Team jedoch Änderungen von Umfang und Schweregrad berücksichtigen. Eine steigende Zahl kann auf bessere Erkennung hinweisen, eine sinkende auf fehlende Abdeckung. Der Bewertungsbericht sollte die Grundlage seiner Schlussfolgerungen erläutern.

:::warning Häufige Fehler
- **Behauptungen von Lieferanten ohne Nachweise akzeptieren.** Fordern Sie Rückverfolgbarkeit, Testergebnisse und Logs an.
- **Scans statt Ergebnisse zählen.** Messen Sie Behebungen, Zeit und Wiederauftreten.
- **Kein definierter Standard.** Ohne testbare Anforderungen lässt sich "sicher" nicht verifizieren.
- **Nachweise zur Änderungskontrolle ignorieren.** Unkontrollierte Änderungen machen getestete Sicherheit zunichte.
- **Geheimnisse oder zu viele personenbezogene Daten protokollieren.** Logs werden dann selbst zum Risiko.
- **Risikoakzeptanz durch die falsche Person.** Der rechenschaftspflichtige Verantwortliche muss das Restrisiko akzeptieren.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären, wie ein Verifizierungsstandard wie ASVS die Bewertung unterstützt.
- Nachweise identifizieren, die zeigen, dass Softwaresicherheit wirksam ist.
- Auditierung und Protokollierung von Code- und Konfigurationsänderungen beschreiben.
- Risikoanalyse und Risikobehandlung auf Softwarebefunde anwenden.
- Kennzahlen auswählen, die Trends bei der Softwaresicherheit zeigen.
:::

## Zusammenfassung

- Wirksamkeit bedeutet echte Widerstandsfähigkeit gegen Angriffe und rechtzeitige Behebung, nicht bloße Aktivität.
- ASVS liefert testbare Anforderungen auf Stufen, die nach Risiko gewählt werden.
- Zu den Nachweisen zählen Rückverfolgbarkeit, Testergebnisse, Code-Reviews und Änderungsaufzeichnungen.
- Jede Änderung wird verfolgt, geprüft, genehmigt und mit einem Deployment verknüpft.
- Restrisiken werden behandelt oder von rechenschaftspflichtigen Verantwortlichen mit Überprüfungsdaten akzeptiert.
- Verfolgen Sie Schwachstellendichte, Behebungszeit, Gate-Bestehensquoten und Wiederauftreten über die Zeit.
