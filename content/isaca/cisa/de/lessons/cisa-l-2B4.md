---
id: cisa-l-2B4
exam: cisa
lang: de
title: Qualitätsmanagement der Technologie bewerten
summary: Ein Freigabeteam meldet, dass jede Bereitstellung seine Checkliste bestanden hat. Nach der Freigabe treten wiederkehrende
  Fehler auf, und Geschäftsnutzer können nicht erkennen, ob Korrekturen die Ursache behoben haben.
---
:::brief Arbeitssituation
Ein Freigabeteam meldet, dass jede Bereitstellung seine Checkliste bestanden hat. Nach der Freigabe treten wiederkehrende Fehler auf, und Geschäftsnutzer können nicht erkennen, ob Korrekturen die Ursache behoben haben. Die Lieferleitung zählt geschlossene Tickets, hat jedoch keinen Blick auf Fehlertrends nach Ursache oder Servicewirkung.
:::

## Qualität bedeutet Eignung für den vorgesehenen Zweck

Qualitätsmanagement legt fest, wie eine Organisation Qualität ihrer IT-Produkte und -Services definiert, plant, sichert, misst und verbessert. Die Prüfung beginnt mit beabsichtigten Ergebnissen. Ein System kann einer Checkliste entsprechen und dennoch Nutzeranforderungen verfehlen. Ein Fehler beweist umgekehrt nicht automatisch, dass das gesamte Qualitätsprogramm unwirksam ist. Der Auditor braucht Kriterien für Service, Risiko und vereinbarte Anforderungen.

Unterscheiden Sie Qualitätsplanung, Qualitätssicherung, Qualitätskontrolle und Verbesserung. Planung definiert Ziele, Zuständigkeiten, Standards und Nachweise. Sicherung bewertet Gestaltung und Befolgung von Prozessen. Kontrollaktivitäten entdecken Produkt- oder Servicefehler. Verbesserung nutzt Ergebnisse zur Prozessänderung. Begriffe variieren. Ermitteln Sie tatsächliche Rollen und Aktivitäten statt Etiketten zu vertrauen.

Fragen Sie das Freigabeteam, was seine Checkliste verhindern oder erkennen soll. Klären Sie, ob Anforderungen, Entwurf, Code, Konfiguration, Datenmigration, Zugriff, Leistung, Nutzerabnahme und Betriebsbereitschaft relevant abgedeckt sind. Ein ausgefülltes Formular belegt erfassten Abschluss, nicht sinnvolle oder fachkundige Ausführung der Prüfungen.

## Qualitätskriterien mit Anforderungen verbinden

Verfolgen Sie ausgewählte Geschäftsanforderungen durch Entwurf, Implementierung und Validierung. Anforderungen müssen für Tests klar genug und von zuständigen Beteiligten genehmigt sein. Ändert sich eine Anforderung, prüfen Sie Anpassung von Umfang, Risiko, Testfällen, Dokumentation und Abnahmeentscheidungen. Unklare Abnahmekriterien erzeugen nach Freigabe Streit über Erfolg.

Eine Rückverfolgbarkeitsmatrix kann Anforderungen mit Designelementen, Tests, Fehlern und Genehmigung verbinden. Sie hilft nicht allein durch ihr Vorhandensein. Wählen Sie eine Anforderung und folgen den Verknüpfungen. Wählen Sie anschließend einen wichtigen Test und bestimmen Sie, welche Anforderung oder welches Risiko er behandelt. Fehlende Verknüpfungen können bedeuten, dass nie getestet wurde oder Tests Verhalten nicht mehr abbilden.

Qualitätskriterien müssen Nutzer und Betriebsbedingungen berücksichtigen. Ein Workflow, der in der Testumgebung besteht, kann bei realistischem Datenvolumen, Rollenrechten, Integrationen oder Barrierefreiheit versagen. Prüfen Sie die Auswahl repräsentativer Testdaten unter Schutz sensibler Informationen. Bewerten Sie, ob Umgebungsunterschiede verstanden und kontrolliert sind. Ziel sind glaubhafte Nachweise zum Produktionsverhalten, keine große, risikofremde Testzahl.

## Qualitätssicherung über den Lieferlebenszyklus prüfen

Qualitätssicherung begleitet den Lebenszyklus. Frühe Prüfungen erkennen unklare Anforderungen und Architekturprobleme, bevor Änderungen teuer werden. Entwurfsprüfung, Codeprüfung, Konfigurationssteuerung, Tests, Freigabe und Nachüberwachung behandeln verschiedene Fehlerarten. Der Auditor bestimmt geltende Kontrollen und klare Zuständigkeiten für Produkt, Entwicklung, Sicherheit, Betrieb und Geschäftsbereich.

Untersuchen Sie Auswahl und Pflege von Standards. Ein Standard muss genehmigt, zugänglich, relevant und bei Technologie- oder Risikowechsel aktualisiert sein. Abweichungen brauchen Begründung, Genehmigung und Zuständige. Misst eine Organisation Einhaltung veralteter Regeln, können beruhigende, aber irrelevante Kennzahlen entstehen. Vergleichen Sie aktuelles Verfahren mit Praxis und Risiken, die Kontrollen behandeln sollen.

Bewerten Sie Unabhängigkeit und Kompetenz, wo sie relevant sind. Wer eine Änderung erstellt, ist möglicherweise nicht allein für Prüfung der Testnachweise geeignet. Kleine Teams können nicht jede Aufgabe trennen, können aber kompensierende Prüfungen, automatisierte Kontrollen, Stichproben oder externe Bewertung einsetzen. Prüfen Sie, ob die Schutzmaßnahme Konflikt tatsächlich verringert und Ausnahmen Entscheidungsträgern sichtbar sind.

Wenn ein wiederkehrender Fehler auftritt, vergleichen Sie Fehlerbericht mit Freigabe und Änderung. War das Problem im Test bekannt, wurde es als unwesentlich umklassifiziert oder trat es erst nach Einsatz auf? Verfolgen Sie einen Fehler zurück zu Anforderung, erwarteter Ausgabe, Testversion und korrigiertem Build. Ohne diese Verbindung kann ein Team nicht belegen, ob es Ursache oder nur sichtbares Symptom behoben hat.

## Tests gestalten, die wesentliche Fehler finden

Eine gute Teststrategie erklärt Abdeckung, Risikopriorität, Umgebungen, Daten, erwartete Ergebnisse, Fehlerbehandlung und Austrittskriterien. Unit-, Integrations-, System-, Sicherheits-, Leistungs-, Regressionstests und Nutzerabnahme haben unterschiedliche Zwecke. Keine einzelne Ebene beweist vollständige Eignung. Prüfen Sie, wie wichtige Geschäfts- und Fehlerpfade getestet werden.

Untersuchen Sie Testfälle und Ausführungsnachweise für ausgewählte Änderungen. Bestätigen Sie, dass erwartete Ergebnisse vor dem Test definiert wurden und Fehler nicht stillschweigend als akzeptabel umklassifiziert wurden. Prüfen Sie Schweregrad, Zuständigkeit, Alter, Nachtest und Abschluss von Fehlern. Ein als behoben markiertes Ticket braucht Nachweis, dass Fehler nicht erneut auftritt und verwandte Funktionen weiterarbeiten.

Wiederkehrende Fehler können entstehen, weil Tests nur den Normalfall und nicht Rolle, Schnittstelle, Datengrenze oder Wiederherstellung abdecken. Vergleichen Sie Produktionsvorfälle mit Testszenarien. Suchen Sie nach entkommenen Fehlern, Mustern je Komponente und Änderungen nach Start. Eine hohe Bestehensquote ist keine starke Qualität, wenn Tests eng oder erwartete Ergebnisse schwach sind.

## Kennzahlen umsichtig verwenden

Nützliche Qualitätskennzahlen können nach Freigabe entdeckte Fehler nach Schwere, Nacharbeit, fehlgeschlagene Änderungen, Kundenmeldungen, Alter ungelöster Fehler, Abdeckung wichtiger Anforderungen und Zeit bis zur Korrektur umfassen. Wählen Sie wenige entscheidungsrelevante Werte. Definieren Sie Zähler, Nenner, Population, Zeitraum, Quelle, Eigentümer und Bedeutung. Eine Rate täuscht, wenn Nenner oder Klassifikation sich ändern.

| Kennzahl | Unterstützte Entscheidung | Frage für die Prüfung |
| --- | --- | --- |
| Nach Freigabe entdeckte Fehler nach Schweregrad | Ob Vorabkontrollen wichtige Fehler übersehen | Werden Vorfälle konsistent Freigaben zugeordnet? |
| Wiedereröffnete Fehler | Ob Korrekturen die gemeldete Ursache beheben | Welche Nachweise sind für den Abschluss erforderlich? |
| Fehlgeschlagene Änderungen | Ob Änderungsrisiko gesteuert ist | Wie werden Rücksetzung und Wirkung definiert? |
| Abdeckung kritischer Anforderungen | Ob wichtige Nutzerbedürfnisse getestet sind | Wer genehmigt Anforderung und erwartetes Ergebnis? |
| Nacharbeitsaufwand | Wo Prozessschwäche vermeidbare Kosten schafft | Sind Schätzungen teamübergreifend vergleichbar? |

Kennzahlen benötigen Kontext. Ein Team kann gemeldete Fehler durch Entmutigung von Nutzern senken. Ein Rückgang kann auch aus einer ruhigeren Freigabeperiode stammen. Gleichen Sie Dashboardwerte mit Vorfallsakten, Rückmeldungen, Stichproben und unabhängigen Tests ab. Prüfen Sie, ob Führungskräfte negative Trends untersuchen und Korrekturen zuweisen.

## Ursachen untersuchen und Verbesserungen verifizieren

Ein gutes Qualitätsprogramm lernt aus Fehlern und Beinahevorfällen. Ursachenanalyse trennt unmittelbaren Auslöser von Prozessbedingungen, die ihn ermöglichten. Ein falsches Rechenergebnis kann beispielsweise Symptom sein. Ursachen können unklare Anforderungen, übersehener Schnittstellenvertrag, schwache Prüfung oder unrealistische Testdaten sein. „Menschlicher Fehler“ ist ohne Prüfung der Prozessbedingungen keine vollständige Erklärung.

Korrekturmaßnahmen brauchen Zuständige, Termine, Umfang und Wirksamkeitsnachweis. Manche Maßnahmen reparieren einen einzelnen Fehler. Andere ändern Standards, Schulung, Werkzeuge, Prüfung oder Freigabekriterien. Prüfen Sie Umsetzung und spätere Daten auf Verbesserung. Eine Richtlinienänderung allein belegt nicht, dass wiederkehrende Fehler aufgehört haben.

Vergleichen Sie vor und nach vorgeschlagenen Änderungen Fehlerdaten. Prüfen Sie Klassifikation, Beispiele und Bestätigung der Servicewiederherstellung durch betroffene Nutzer. Kann die Organisation keine verlässliche Ausgangsbasis herstellen, empfehlen Sie zuerst bessere Datenqualität. Berichten Sie Grenzen deutlich und übertreiben Sie keine Kausalität.

## Prüfungsurteil bilden

Nutzen Sie ausgewogene Nachweise: Standards, Pläne, Anforderungsrückverfolgbarkeit, Testunterlagen, Fehler, Produktionsvorfälle, Kennzahlen und Gespräche. Bewerten Sie Gestaltung und Betrieb. Ein reifer Prozess kann Einzelfehler haben; eine fehlerfreie Stichprobe kann schwache Abdeckung verbergen. Erläutern Sie Umfang und Grenzen der Stichprobe.

Eine Feststellung verbindet beobachtete Praxis mit genehmigter Anforderung oder belegbarem Geschäftsrisiko. Nennen Sie, ob Qualitätsbarrieren angemessen gestaltet, konsistent angewendet und anhand von Ergebnissen verbessert werden. Empfehlungen behandeln Ursachen im Einflussbereich des Managements, etwa risikobasierte Testabdeckung, unabhängige Prüfung, stärkere Fehlerverifikation oder Trendverfolgung mit Zuständigkeit.

:::exam-lens Ergebnisse statt Papierkram verifizieren
Bewerten Sie, ob Qualitätskriterien Geschäftsbedarf abbilden, Lebenszykluskontrollen funktionieren, Tests wesentliche Fehler erkennen und Fehlerwissen wirksame Änderungen auslöst. Eine ausgefüllte Checkliste ist ein Nachweis, nicht das Qualitätsurteil.
:::
