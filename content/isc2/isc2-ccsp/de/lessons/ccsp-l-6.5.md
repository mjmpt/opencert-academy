---
id: ccsp-l-6.5
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-6.5
lang: de
title: Auslagerung und Cloud-Vertragsgestaltung
summary: 'Wie Cloud-Verträge gestaltet und Anbieter gesteuert werden: geschäftliche Anforderungen in SLAs, MSAs und SOWs, Anbieterbewertung, Lock-in
  und Bestandsfähigkeit, Escrow, Vertragsklauseln zu Prüfrechten, Kennzahlen, Kündigung, Dateneigentum und Sicherheit sowie Lieferkettenmanagement
  nach ISO/IEC 27036.'
origin: ai-draft
sources:
- url: https://www.iso.org/standard/82905.html
  title: ISO/IEC 27036 Supplier relationships
  checked: 2026-11-24
  expect:
  - '27036'
- url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
  title: NIST SP 800-161 Rev. 1
  checked: 2026-11-24
  expect:
  - supply chain
- url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
  title: CSA Cloud Controls Matrix
  checked: 2026-11-24
  expect:
  - cloud controls matrix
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
Eine mittelständische Bank steht kurz davor, einen Fünfjahresvertrag mit einem SaaS-Anbieter für die Kreditvergabe zu unterzeichnen. Die Standardbedingungen des Anbieters bieten 99,5 Prozent Verfügbarkeit „ausgenommen Wartung“, keine Prüfrechte, Datenrückgabe „auf Anfrage“ ohne Formatvorgabe sowie eine Haftungsbegrenzung auf eine Monatsgebühr. Die Einkaufsleitung fragt den Cloud Security Manager, welche Bedingungen die Bank verhandeln muss, wie der Anbieter zu bewerten ist und wie ein Lock-in vermieden werden kann.
:::

## Was Sie wissen müssen

### Vertragsdokumente

- **Master Service Agreement (MSA)**: die übergreifenden rechtlichen Bedingungen der Geschäftsbeziehung (Haftung, Vertraulichkeit, anwendbares Recht, Datenschutz).
- **Statement of Work (SOW)**: konkrete Leistungen, Liefergegenstände, Zeitpläne und Preise für ein Projekt oder einen Dienst.
- **Service Level Agreement (SLA)**: messbare Leistungszusagen (Verfügbarkeit, Reaktionszeiten im Support, Wiederherstellungsziele, Meldung von Sicherheitsvorfällen) samt Rechtsbehelfen wie Servicegutschriften.
- **Auftragsverarbeitungsvertrag (Data Processing Agreement)**: Datenschutzpflichten, wenn der Anbieter personenbezogene Daten verarbeitet.

### Anbietermanagement

- **Anbieterbewertung**: Sicherheitsniveau (Zertifikate, Berichte, Fragebögen), finanzielle Gesundheit, Standort, Unterauftragsverarbeiter, Vorfallhistorie, Referenzen.
- **Lock-in-Risiko**: proprietäre Formate, einzigartige Funktionen, hohe Wechselkosten; gemindert durch Exit-Pläne und portierbare Datenformate.
- **Bestandsfähigkeit des Anbieters (Vendor Viability)**: Risiko eines Ausfalls oder einer Übernahme; beobachten Sie finanzielle Signale.
- **Escrow**: Hinterlegung von Quellcode oder Daten bei einem neutralen Dritten zur Herausgabe im Falle des Ausfalls des Anbieters, hilfreich bei kritischer Software kleinerer Anbieter.

### Zentrale Vertragsklauseln

| Klausel | Was abzusichern ist |
|---|---|
| Prüf- und Nachweisrecht (Right to Audit) | Zugang zu SOC-Berichten, ISO-Zertifikaten, Sicherheitsfragebögen sowie Prüf- oder Auskunftsrechte für Aufsichtsbehörden und Kunden |
| Kennzahlen und Definitionen | Klare Definition der Verfügbarkeit, Messmethode, Wartungsfenster, Reaktionszeiten |
| Kündigung | Ordentliche und außerordentliche Kündigung, Übergangsunterstützung, Kündigungsfristen |
| Dateneigentum und Zugriff | Der Kunde bleibt Eigentümer seiner Daten; jederzeitiger Zugriff; Export in vereinbarten Formaten |
| Datenrückgabe und -löschung | Rückgabe binnen festgelegter Frist nach Vertragsende, danach zertifizierte Löschung |
| Sicherheitsanforderungen | Verschlüsselung, Zugriffskontrolle, Schwachstellenmanagement, Meldefristen bei Vorfällen, Genehmigung von Unterauftragsverarbeitern |
| Compliance | Einhaltung geltender Gesetze und Standards; Unterstützung bei regulatorischen Pflichten des Kunden |
| Rechtsstreitigkeiten und behördliche Anfragen | Umgang mit behördlichen und gerichtlichen Anfragen, Mitwirkung bei eDiscovery |
| Cyber-Risikoversicherung | Deckungssummen der Versicherung des Anbieters |
| Haftung und Freistellung | Haftungsobergrenzen, die das Risiko von Datenschutzverletzungen abbilden |

### Lieferkettenmanagement

**ISO/IEC 27036** bietet Leitlinien zur Informationssicherheit in Lieferantenbeziehungen einschließlich Cloud-Diensten: Anforderungen definieren, Lieferanten auswählen, Vereinbarungen treffen, die Beziehung steuern und beenden. NIST SP 800-161 behandelt Praktiken des Supply-Chain-Risikomanagements. Vierte Parteien (Lieferanten des Anbieters) sollten offengelegt und vertraglich erfasst sein.

### Laufende Steuerung

Verträge erfordern Nachverfolgung: SLA-Berichte prüfen, Prüfnachweise jährlich einholen, Service-Reviews abhalten, Vorfälle und Mängel verfolgen, Risiken bei Änderungen neu bewerten und den Exit-Plan aktuell halten.

### Checkliste für die Vertragsprüfung

Gehen Sie vor der Unterzeichnung mit Einkauf und Rechtsabteilung eine Standardcheckliste durch: Leistungsbeschreibung und SLA-Definitionen, Sicherheitsanforderungen und Nachweise, Datenstandort und Übermittlungen, Unterauftragsverarbeiter, Vorfallmeldung, Prüf- und Informationsrechte, Zusagen zur Business Continuity, Dateneigentum, Export und Löschung, Kündigung und Übergangsunterstützung, Haftung, Versicherung sowie anwendbares Recht. Kennzeichnen Sie jeden Punkt als akzeptiert, verhandelt oder dokumentiertes Risiko. Bewahren Sie die Checkliste beim Vertrag auf, sodass die nächste Überprüfung auf bekannten Lücken aufbaut, statt den gesamten Vertrag erneut durchzulesen.

### Ein Praxisbeispiel: eine wirksame Exit-Klausel
Vergleichen Sie zwei Exit-Klauseln. Die schwache besagt, der Anbieter „stelle Kundendaten auf Anfrage zur Verfügung“. Die starke legt fest, dass der Anbieter innerhalb von 30 Tagen nach Kündigung alle Kundendaten und Metadaten in dokumentierten CSV- und JSON-Formaten exportiert, einmal jährlich einen Testexport unterstützt, den Dienst während der Übergangsphase bis zu 90 Tage weiterbetreibt und anschließend alle Kopien einschließlich Backups binnen einer festgelegten Frist löscht sowie dies schriftlich bestätigt. Die zweite Fassung lässt sich testen, bevor sie gebraucht wird. Der Einkauf sollte den jährlichen Testexport einfordern und dessen Ergebnisse bei der Vertragsakte ablegen.

## So funktioniert es in der Praxis

Die Verhandlungsliste des Managers für das Kredit-SaaS:

1. **SLA**: 99,9 Prozent monatliche Verfügbarkeit mit Wartung von höchstens vier Stunden pro Monat bei siebentägiger Vorankündigung; RTO 4 Stunden und RPO 15 Minuten für den Dienst; Support-Reaktion bei Schweregrad 1 innerhalb von 30 Minuten; spürbare Servicegutschriften und Kündigungsrecht bei wiederholten Verstößen.
2. **Sicherheit**: Jährlicher SOC 2 Type II, ISO/IEC 27001-Zertifikat, Verschlüsselung mit bankkontrollierten Schlüsseln, Fristen zur Behebung von Schwachstellen, Meldung von Sicherheitsvorfällen binnen 24 Stunden, Vorabinformation über neue Unterauftragsverarbeiter mit Widerspruchsrecht.
3. **Audit**: Prüf- oder Informationsrecht für die Bank und ihre Aufsichtsbehörde, wie es Auslagerungsvorschriften für Banken verlangen.
4. **Daten**: Die Bank bleibt Eigentümerin aller Daten; jederzeitiger Export in dokumentierten Formaten (CSV und JSON mit Schema); Rückgabe binnen 30 Tagen nach Vertragsende und Löschzertifikat binnen 60 Tagen; Übergangsunterstützung bis zu sechs Monaten.
5. **Bestandsfähigkeit**: jährliche Finanzprüfung; Escrow-Hinterlegung von Konfigurations- und Datenexporten bei einem neutralen Treuhänder.
6. **Haftung**: höhere Haftungsgrenze für Datenschutzverletzungen; Cyber-Versicherung des Anbieters mit vereinbarter Mindestdeckung.
7. **Exit-Plan**: dokumentierter Ersatzanbieter und Migrationsansatz, halbjährlich getesteter Datenexport.

Zusammenfassung der Exit-Klausel:

```
Bei Beendigung aus beliebigem Grund wird der Anbieter: (1) den Dienst auf Anfrage bis zu 6 Monate fortführen;
(2) binnen 30 Tagen einen vollständigen Export der Kundendaten in vereinbarten Formaten liefern;
(3) mit dem Nachfolgeanbieter zusammenarbeiten; (4) alle Kundendaten einschließlich Backups
binnen 60 Tagen nach Exportbestätigung löschen und ein schriftliches Löschzertifikat ausstellen.
```

### Verhandlungsspielraum

Große Anbieter ändern Standardbedingungen für kleinere Kunden selten, bieten aber häufig Zusatzvereinbarungen für regulierte Branchen, Enterprise-Stufen mit strengeren SLAs sowie Dokumentationen an, die Audit-Anforderungen erfüllen. Wo Bedingungen nicht geändert werden können, erfassen Sie die Lücke als Risiko, ergänzen kompensierende Kontrollen (eigene Backups, kundeneigene Schlüssel, Exit-Tests) und lassen das Risiko auf der passenden Ebene akzeptieren.

:::predict Nachweis prüfen: Ein Vertragsentwurf zur Verlängerung verspricht eine zeitnahe Benachrichtigung über Vorfälle, legt aber weder den Mitteilungsweg noch die erforderlichen Angaben oder eine Kontaktperson des Anbieters außerhalb der Geschäftszeiten fest. Was sollte die für den Anbieter verantwortliche Person vor der Verlängerung klären?

Recht, Sicherheit und die für den Dienst verantwortlichen Personen sollen im Vertrag oder einem darin einbezogenen Verfahren den Auslöser der Mitteilung, den Übermittlungsweg, die erforderlichen Fakten, den Eskalationskontakt und den Rhythmus der Aktualisierungen festlegen. Bestätigen, dass die Bedingungen zum Vorfallablauf und zu den Pflichten des Kunden passen. Anschließend prüfen, ob die benannten Kontaktpersonen und Eskalationswege während der Vertragslaufzeit aktuell gehalten werden. Ein allgemeines Versprechen einer zeitnahen Mitteilung lässt sich schwer umsetzen, wenn Teams nicht wissen, wann die Frist beginnt oder wohin die Mitteilung gesendet werden muss.
:::

:::warning Häufige Fehler
- **Standardbedingungen ungelesen unterzeichnen.** Wichtige Schutzmechanismen fehlen. Prüfen Sie anhand einer Checkliste.
- **Verfügbarkeit vage definieren.** Ausnahmen machen das SLA wertlos. Definieren Sie Messung und Ausnahmen.
- **Kein Prüfrecht vereinbaren.** Aufsichtsbehörden können es verlangen. Verhandeln Sie Prüf- oder Auskunftsrechte.
- **Datenrückgabe ohne Format oder Frist.** Ein Exit wird unmöglich. Legen Sie beides fest.
- **Vierte Parteien ignorieren.** Unterauftragsverarbeiter verarbeiten Ihre Daten. Verlangen Sie Offenlegung und Zustimmung.
- **Kein Exit-Plan.** Lock-in wächst unbemerkt. Dokumentieren und testen Sie den Ausstieg.
:::

:::exam-lens Prüfungsschwerpunkt
- MSA, SOW, SLA und Auftragsverarbeitungsverträge unterscheiden.
- Anbieter steuern: Bewertung, Lock-in, Bestandsfähigkeit, Escrow.
- Zentrale Klauseln verhandeln: Prüfrechte, Kennzahlen, Kündigung, Dateneigentum, Sicherheit, Versicherung.
- Leitlinien zum Lieferkettenmanagement wie ISO/IEC 27036 anwenden.
:::

## Zusammenfassung

- Verträge machen Sicherheits- und Resilienzanforderungen zu durchsetzbaren Verpflichtungen.
- SLAs benötigen klare Definitionen und Rechtsbehelfe.
- Prüfrechte, Dateneigentum und Exit-Regelungen schützen den Kunden.
- Anbieterbewertung und Prüfung der Bestandsfähigkeit laufen während des Vertrags weiter.
- Planen und testen Sie den Ausstieg von Beginn an.
