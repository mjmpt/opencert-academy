---
id: cissp-l-1.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.3
lang: de
title: 'Security Governance: Ausrichtung, Rollen, Due Care und Due Diligence, Frameworks'
summary: Wie Security Governance an Geschäftszielen ausgerichtet wird, wer Rechenschaft trägt, der Unterschied zwischen Due Care und Due Diligence
  und wo Kontroll-Frameworks ansetzen.
origin: ai-draft
sources:
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-23
  expect:
  - cybersecurity framework
- url: https://csrc.nist.gov/pubs/sp/800/39/final
  title: SP 800-39, Managing Information Security Risk (NIST)
  checked: 2026-11-23
  expect:
  - managing information security risk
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
Ein mittelständisches Logistikunternehmen wird von einer größeren Unternehmensgruppe übernommen. Die neuen Eigentümer verlangen eine einseitige Darstellung darüber, wer für Sicherheit rechenschaftspflichtig ist, wie das Programm mit den Geschäftszielen verknüpft ist und welchem Framework das Unternehmen folgt. Die bisherige Regelung ist informell: Der IT-Leiter „besitzt“ das Thema Sicherheit, niemand berichtet an den Vorstand, Budgets werden einmal jährlich ohne Risikobezug festgelegt und drei Geschäftseinheiten betreiben unterschiedliche Werkzeuge. Der neue Sicherheitsmanager hat 90 Tage Zeit, eine Governance-Struktur vorzuschlagen, die der Vorstand verstehen, finanzieren und prüfen kann.
:::

## Was Sie wissen müssen

### Governance gegenüber Management

Governance gibt die Richtung vor und prüft, ob sie eingehalten wird. Management setzt diese Richtung um. Vorstand und oberste Führungsebene üben Governance aus: Sie legen Ziele, Risikoappetit und Rechenschaftspflicht fest und erhalten Bestätigung (Assurance). Sicherheitsmanager betreiben das Programm innerhalb dieser Grenzen. Eine bekannte Merkhilfe lautet: Governance fragt „Tun wir die richtigen Dinge?“, Management fragt „Tun wir die Dinge richtig?“.

### Ausrichtung der Sicherheit am Geschäft

Sicherheit existiert zur Unterstützung des Unternehmenszwecks, nicht zur Maximierung von Sicherheit um ihrer selbst willen. Das bedeutet:

- Ziele leiten sich aus der Strategie ab. Ein Krankenhaus zielt auf Patientensicherheit und Datenschutz. Ein Einzelhändler zielt auf Vertrauen im Zahlungsverkehr und Verfügbarkeit.
- Die Sicherheitsstrategie ist dokumentiert, von der oberen Leitung genehmigt und wird turnusmäßig überprüft.
- Budgets und Prioritäten folgen Risiko und Geschäftswert, gestützt auf eine ausdrückliche Erklärung der Leitung zu Risikoappetit und Risikotoleranz.
- Kennzahlen sprechen die Sprache des Geschäfts, etwa vermiedene Ausfallstunden und geschlossene Audit-Feststellungen, nicht nur die Zahl blockierter Pakete.

Strategische, taktische und operative Pläne greifen ineinander. Strategische Pläne umfassen drei bis fünf Jahre, taktische Pläne decken Projekte über ein bis zwei Jahre ab, und operative Pläne regeln die täglichen Abläufe.

### Rollen und Verantwortlichkeiten

| Rolle | Kernverantwortung |
|---|---|
| Verwaltungsrat / Vorstand (Board) | Aufsicht, genehmigt den Risikoappetit, erhält Assurance-Berichte |
| Geschäftsführung (CEO, CFO) | Letzte Rechenschaftspflicht, finanziert das Programm, verantwortet das Unternehmensrisiko |
| CISO oder gleichwertig | Leitet das Sicherheitsprogramm, berät die Führung, berichtet über Risiken |
| Lenkungsausschuss (Steering Committee) | Bereichsübergreifendes Gremium, das priorisiert und Konflikte löst |
| Daten- oder Asset-Eigentümer (Owner) | Entscheidet über Klassifizierung und Zugriffsregeln für seine Informationen |
| Verwalter (Custodian) | Implementiert und betreibt Kontrollen im Tagesgeschäft |
| Nutzende | Befolgen Richtlinien und melden Vorfälle |
| Interne Revision | Unabhängige Prüfung von Kontrollen und Governance |

Die Rechenschaftspflicht (Accountability) verbleibt bei der oberen Führungsebene, auch wenn Aufgaben delegiert werden. Verantwortung (Responsibility) lässt sich delegieren, Rechenschaftspflicht nicht.

### Due Care und Due Diligence

Diese beiden Begriffe erscheinen häufig in der Prüfung.

- **Due Diligence** bedeutet, Risiken vor dem Handeln zu untersuchen und zu verstehen: einen Lieferanten prüfen, ein System bewerten, die Bedrohungslage sichten.
- **Due Care** bedeutet, auf Basis dieses Wissens vernünftig und umsichtig zu handeln: Patches einspielen, Richtlinien durchsetzen, Menschen schulen.

Kurz gesagt: Due Diligence ist das Prüfen und Verstehen, Due Care ist das umsichtige Handeln. Ein Versäumnis bei einem von beiden kann Fahrlässigkeit begründen. Der Maßstab der „umsichtigen Person“ (Prudent Person Standard) fragt, was eine vernünftige Fachkraft in derselben Rolle und Situation getan hätte.

### Frameworks und Standards

Frameworks geben Struktur, damit Sie ein Programm nicht bei null erfinden müssen. Sie unterscheiden sich in ihrem Zweck.

| Framework oder Standard | Einsatzbereich |
|---|---|
| ISO/IEC 27001 und 27002 | Informationssicherheits-Managementsystem und Maßnahmenkatalog; unterstützt Zertifizierung |
| NIST Cybersecurity Framework 2.0 | Ergebnisorientierte Funktionen (Govern, Identify, Protect, Detect, Respond, Recover) zur Strukturierung und Kommunikation eines Programms |
| NIST SP 800-53 | Detaillierter Maßnahmenkatalog, weit verbreitet in US-Behörden |
| COBIT | Ziele für IT-Governance und IT-Management |
| ITIL | Praktiken für das IT-Service-Management |
| CIS Critical Security Controls | Priorisierte, praxisnahe Schutzmaßnahmen |

Wählen Sie ein primäres Rahmenwerk und verknüpfen Sie andere damit. Organisationen passen Kontrollen an ihren eigenen Kontext an, statt jeden Punkt blind zu übernehmen.

### Entscheidungsstrukturen und Aufsicht

Richtlinien setzen die Regeln. Ein Lenkungsausschuss entscheidet bei Konflikten. Eskalationswege sind schriftlich festgelegt. Regelmäßige Berichte an den Vorstand behandeln Risikolage, Vorfälle, Audit-Feststellungen und Programmfortschritt. Unabhängige Audits prüfen, ob die erklärte Struktur der Realität entspricht.

## So funktioniert es in der Praxis

### Der 90-Tage-Plan für die Logistikgruppe

1. **Tage 1 bis 15: Verstehen.** Führungskräfte interviewen, Assets und Geschäftsprozesse erfassen, bestehende Richtlinien, frühere Vorfälle und Auditberichte sammeln sowie Pflichten wie Kundenverträge und Datenschutzrecht identifizieren.
2. **Tage 15 bis 30: Rahmenwerk wählen.** ISO/IEC 27001 für das Managementsystem auswählen und die NIST-CSF-Funktionen Govern, Identify, Protect, Detect, Respond und Recover als Berichtssprache nutzen. Begründung dokumentieren.
3. **Tage 30 bis 60: Governance entwerfen.** Eine Sicherheitscharta verfassen, die den CISO benennt, einen Lenkungsausschuss definiert, Dateneigentümer je Geschäftseinheit zuweist, den Risikoappetit zur Genehmigung formuliert und Berichtslinien an den Risikoausschuss des Vorstands festlegt.
4. **Tage 60 bis 90: Betreiben.** Das Richtlinienwerk veröffentlichen, die erste Lenkungssitzung abhalten, ein Risikoregister starten und drei Kennzahlen vereinbaren.

Eine Governance-Zusammenfassung für den Vorstand passt in eine Tabelle.

| Punkt | Entscheidung |
|---|---|
| Rechenschaftspflichtige Führungskraft | CEO, operativ an den COO delegiert |
| Programmverantwortlicher | CISO, berichtet vierteljährlich an den Risikoausschuss des Vorstands |
| Lenkungsausschuss | CISO, CIO, COO, CFO, Rechtsabteilung, Personalabteilung, Bereichsleitungen |
| Primäres Framework | ISO/IEC 27001 mit Berichterstattung nach NIST CSF 2.0 |
| Prüfzyklus | Richtlinien jährlich, Strategie alle drei Jahre, Risikoregister vierteljährlich |
| Kennzahlen | Durchschnittliche Zeit bis zum Patchen kritischer Schwachstellen, Anteil geschulter Mitarbeitender, überfällige offene Audit-Feststellungen |

### Nachweis von Due Care bei einer Vorfallprüfung

Nach einem Vorfall durch einen ungepatchten Server fragen Aufsichtsbehörden: Hat das Unternehmen Due Diligence und Due Care ausgeübt? Der Befund: Ein Schwachstellenscan (Diligence) fand den Fehler 40 Tage zuvor, das Ticket war offen, doch niemand spielte den Patch ein (kein Care). Eine Governance-Lösung ist die verbindliche Regel, dass kritische Fehler eine feste Frist, einen Verantwortlichen und eine Eskalation bei Überschreitung erhalten.

:::predict Nachweis: Nach einer Übernahme verwenden Geschäftsbereiche unterschiedliche Sicherheitstools, Budgets sind nicht mit Risiken verknüpft, und dem Vorstand liegt kein Sicherheitsbericht vor. Wer sollte die Richtung vorgeben, und was sollte die Sicherheitsleitung vorlegen?
Vorstand und Geschäftsleitung sollten Ziele, Risikobereitschaft und Verantwortlichkeit festlegen. Der Sicherheitsmanager sollte ein an den Geschäftszielen ausgerichtetes Programm vorschlagen, operative Zuständigkeiten zuweisen und aussagekräftige Risiko- und Sicherheitskennzahlen zur Aufsicht durch die Führungsebene vorlegen. Ein Rahmenwerk kann die Arbeit strukturieren, doch seine Auswahl schafft für sich genommen noch keine Governance. Der Manager sollte darlegen, wie die Prioritäten den Auftrag im Logistikbereich unterstützen, wo Entscheidungen getroffen werden und woran die Führungskräfte erkennen, ob die vereinbarten Kontrollen funktionieren. So erhält der Vorstand eine Grundlage, um das Programm zu finanzieren und zu überprüfen, ohne seine Governance-Verantwortung auf das IT-Team zu übertragen.
:::

:::warning Häufige Fehler
- **Sicherheit ausschließlich unter der IT ansiedeln.** Das Programm braucht Befugnisse und Sichtbarkeit über alle Geschäftseinheiten hinweg sowie häufig eine Berichtslinie zu einer vom Betrieb unabhängigen Risiko- oder Revisionsfunktion.
- **Rechenschaftspflicht mit Verantwortung verwechseln.** Der CISO mag das Programm leiten, doch die Geschäftsleitung bleibt rechenschaftspflichtig.
- **Strategie ohne Einbindung des Geschäfts schreiben.** Eine Strategie, die Umsatzziele ignoriert, erhält keine Finanzierung.
- **Due Care und Due Diligence vertauschen.** Das eine ist Untersuchung, das andere ist umsichtiges Handeln.
- **Ein Framework unbesehen komplett übernehmen.** Passen Sie Kontrollen an Risiko und Kontext an und dokumentieren Sie Gründe für Ausnahmen.
- **Nur technische Aktivitäten messen.** Vorstände erwarten Risiko- und Ergebniskennzahlen.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie die Antwort, die Sicherheit mit Geschäftszielen verknüpft und die Rechenschaftspflicht bei der oberen Führungsebene belässt.
- Unterscheiden Sie Due Care von Due Diligence und erkennen Sie den Prudent-Person-Maßstab.
- Ordnen Sie Rollen (Owner, Custodian, Lenkungsausschuss, Prüfer) ihren Pflichten zu.
- Wissen Sie, wofür die wichtigsten Frameworks dienen und dass Frameworks angepasst statt kopiert werden.
- Erkennen Sie, dass Governance Richtung, Aufsicht und Risikoappetit vorgibt, während Management umsetzt.
:::

## Zusammenfassung

- Governance lenkt und überwacht; Management führt innerhalb des genehmigten Risikoappetits aus.
- Sicherheitsstrategie folgt der Geschäftsstrategie und gliedert sich in taktische und operative Pläne.
- Die obere Führungsebene bleibt rechenschaftspflichtig, auch wenn Aufgaben delegiert werden.
- Due Diligence ist das Untersuchen von Risiken, Due Care ist das umsichtige Handeln auf dieser Grundlage.
- Frameworks wie ISO/IEC 27001, NIST CSF 2.0 und CIS Controls geben Struktur und erfordern Anpassung.
- Lenkungsausschüsse, schriftliche Eskalationswege und unabhängige Audits machen Governance wirksam.
