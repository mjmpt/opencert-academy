---
id: cisa-l-3A3
exam: cisa
lang: de
title: Passung der Entwicklungsmethode zum System beurteilen
summary: Eine öffentliche Behörde entwickelt ein Fallverwaltungssystem. Das Lieferteam veröffentlicht alle zwei Wochen kleine
  Änderungen, während Rechts- und Betriebsteams vor Änderungen an Anforderungen und Datensätzen eine formale Genehmigung erwarten.
---
:::brief Arbeitssituation
Eine öffentliche Behörde entwickelt ein Fallverwaltungssystem. Das Lieferteam veröffentlicht alle zwei Wochen kleine Änderungen, während Rechts- und Betriebsteams vor Änderungen an Anforderungen und Datensätzen eine formale Genehmigung erwarten.
:::

## Eine Entwicklungsmethode bestimmt den Ort von Kontrollen

Eine Systementwicklungsmethode organisiert Arbeit von Bedarf über Entwurf, Aufbau, Test und Implementierung bis zum Betrieb. Sie beeinflusst Genehmigungszeitpunkte für Anforderungen, Änderungssteuerung, Prüfungen durch Beteiligte und entstehende Nachweise. Der Auditor versteht die tatsächlich gelebte Methode und nimmt kein benanntes Framework an, nur weil es im Projektplan steht.

Die Behörde nutzt häufige Freigaben, während Recht und Betrieb formale Genehmigung erwarten. Das kann zusammenpassen, wenn die Methode feste und veränderliche Entscheidungen unterscheidet und jede Änderung testet und genehmigt. Die Prüfungsfrage lautet, ob Prozess Risiken steuert und Anforderungen erfüllt, nicht ob das Projekt sich „iterativ“ oder „sequenziell“ nennt.

:::brief Schnelle Lieferung ohne klare Abnahme
Das Team stellt alle zwei Wochen Aktualisierungen bereit. User Stories werden im Entwicklungssystem abgenommen, rechtliche Anforderungen stehen in einer getrennten Tabelle, und Betrieb prüft Änderungen erst nach Produktionsstart. Der Auditor verfolgt eine rechtliche Anforderung durch Entwurf, Implementierung, Tests, Freigabe und Betriebsnachweise. Das Liefertempo hebt Rückverfolgbarkeit nicht auf.
:::

## Lebenszyklusansätze nach Kontrollbedarf vergleichen

Ein sequenzieller Ansatz legt größere Phasen und Prüfungen vor Übergängen fest. Bei stabilen Anforderungen kann er klare Dokumentation und Phasenentscheidungen bieten. Werden Nutzende erst nach langer Entwurfs- und Bauarbeit einbezogen, können Bedienungs- oder Integrationsprobleme spät auffallen.

Ein iterativer Ansatz entwickelt und prüft kleinere Schritte. Er ermöglicht früheres Feedback und Anpassung. Dafür braucht er disziplinierte Backlogsteuerung, Versionskontrolle, automatisierte Tests und Freigabe-Governance. „Agil“ bedeutet nicht, dass Dokumentation, Genehmigung und Sicherheitsprüfung unnötig sind. Teams organisieren Arbeit anders und müssen Kontrollen in diesen Ablauf integrieren.

Prototyping hilft, Anforderungen vor der endgültigen Entwicklung zu klären. Ein Prototyp hat vielleicht keine Produktionssicherheit, Leistung oder Datenschutzgestaltung. Nutzende und Entscheidungsträger müssen wissen, was er zeigt und was ungeprüft bleibt. Ein Prototyp darf nicht unbemerkt zum Live-Service werden, ohne geeignete Prüfung.

Der Auditor bewertet die Passung der Methode. Berücksichtigen Sie Stabilität der Anforderungen, Sicherheits- oder Aufsichtspflichten, Integrationskomplexität, Nutzerfeedback, Lieferrisiko und Supportfähigkeit. Die Methode eignet sich, wenn Kontrollpunkte diese Bedingungen behandeln. Eine allein auf Geschwindigkeit ausgerichtete Methode kann versteckte Risiken schaffen.

## Anforderungen durch den Lebenszyklus verfolgen

Anforderungen müssen konkret genug für Entwurf und Test sein. Sie umfassen Geschäftsabläufe, Daten, Zugriff, Verfügbarkeit, Datenschutz, Prüfaufzeichnungen, Leistung und Support. Weisen Sie Zuständigkeiten zu und lösen Konflikte. Verlangt eine Anforderung die Aufbewahrung eines Falls über eine festgelegte Zeit, bestimmen Sie System, Datensatzart und Start des Zeitraums.

Verfolgen Sie repräsentative Anforderungen bis zu Entwurfsentscheidungen, Code oder Konfiguration, Tests, Fehlern und Abnahme. So wird sichtbar, ob die Anforderung umgesetzt und geprüft wurde. Ändert sie sich, bewahren Sie ältere Versionen auf und dokumentieren Genehmigung und Anpassung betroffener Tests.

Rückverfolgbarkeit unterstützt Wirkungsanalyse. Eine Statusänderung eines Falls kann Berichte, Aufbewahrung, Zugriff und nachgelagerte Integrationen betreffen. Das Projekt identifiziert betroffene Anforderungen und Kontrollen vor Freigabe. Bei dringender Änderung nutzen Sie genehmigten Notfallweg und erledigen erforderliche Nachprüfung.

## Sicherheit und Datenschutz integrieren

Sicherheit und Datenschutz sind während der ganzen Entwicklung zu berücksichtigen. NIST Secure Software Development Framework kann in verschiedene Lebenszyklusmodelle integriert werden. Das ist wichtig, weil eine Methode nicht jede Sicherheitspraktik ausdrücklich behandelt. Die Organisation legt fest, wie sichere Anforderungen, Codeprüfung, Abhängigkeitsverwaltung, Tests, Freigabeschutz, Schwachstellenbehandlung und Fehlerlernen in den Ablauf passen.

Der Auditor prüft, ob Teams erforderliche Praktiken kennen und Nachweise sie belegen. Untersuchen Sie Zugriff auf Quellcode, Änderungsgenehmigung, Sicherheitstestergebnisse, Abhängigkeitsdaten und Fehlerbehandlung. Ein Scan belegt keine Sicherheit. Er zeigt, was ein bestimmtes Werkzeug mit seiner Konfiguration zu einem Zeitpunkt erkannte.

Prüfen Sie Umgang mit fehlgeschlagenen Tests und ungelösten Schwachstellen. Die Freigabeverantwortung muss Schwere, betroffene Komponenten, kompensierende Schutzmaßnahmen und Risikoeigentümer kennen. Eine Ausnahme braucht Genehmigung einer befugten Person und Bedingung für erneute Prüfung. Entwickler dürfen eine fehlgeschlagene Kontrolle nicht stillschweigend übergehen, um einen Termin zu halten.

| Lebenszyklusaktivität | Kontrollfrage | Nachweise |
| --- | --- | --- |
| Anforderungen | Sind Geschäfts- und Kontrollbedarf genehmigt und verfolgbar? | Anforderungsversionen, Verantwortliche, Abnahmekriterien |
| Entwurf | Sind Architektur, Daten und Vertrauensgrenzen geprüft? | Entwurfsentscheidungen, Bedrohungsanalyse, Freigaben |
| Erstellung | Sind Änderungen gesteuert und zuordenbar? | Repositoryzugriff, Prüfungen, Abhängigkeitsdaten |
| Test | Decken Testfälle Anforderungen und Risiken ab? | Ergebnisse, Fehler, Nachtests, Abdeckungsbegründung |
| Freigabe | Erfolgt Bereitschaftsgenehmigung anhand definierter Kriterien? | Freigabedatensatz, Risikoausnahmen, Rücksetzplan |
| Betrieb | Verbessern Vorfälle und Fehler die Entwicklung? | Überwachung, Schwachstellenreaktion, Erkenntnisse |

## Quellcodekontrolle und Build-Integrität bewerten

Die Entwicklungsumgebung braucht zurechenbaren Zugriff, angemessene Funktionstrennung und verlässliche Aufzeichnungen. Prüfen Sie, wer Code ändern, Zusammenführungen genehmigen, Build-Einstellungen anpassen und bereitstellen kann. Geteilte Konten schwächen Zuordnung. Kann ein Entwickler Code ändern, Prüfungen umgehen und selbst bereitstellen, werden unabhängige Kontrollen geschwächt.

Build- und Bereitstellungsprozesse erhalten den Zusammenhang zwischen genehmigter Quelle, getestetem Artefakt und Produktionsfreigabe. Wählen Sie eine Freigabe und verfolgen Quellversion, Genehmigungen, Testergebnisse, Paket und Bereitstellung. Wird ein Build manuell auf einem Arbeitsplatz erstellt, prüfen Sie Reproduzierbarkeit und Risiko unbefugter Änderung.

## Testansatz bewerten

Testplanung verbindet Anforderungen und Risiko. Funktionstests prüfen Verhalten, Sicherheitstests Risiken wie unbefugten Zugriff und unsichere Eingaben. Integrationstests prüfen Schnittstellen und Austausch. Leistungs- und Wiederherstellungstests behandeln Serviceanforderungen. Nutzerabnahme bestätigt geschäftliche Eignung, ersetzt aber keine technischen Kontrolltests.

Untersuchen Sie Testdatenauswahl. Produktionsdaten können personenbezogen oder vertraulich sein. Prüfen Sie Genehmigung und Schutz oder Eignung repräsentativer synthetischer Daten. Begutachten Sie Fehlergrad, Nachtest und Freigabeentscheidung. Ein als „geschlossen“ markierter Fehler braucht Nachweis, dass die Korrektur getestet wurde.

## Behördenfreigabe praktisch prüfen

Der Auditor wählt eine aktuelle Änderung zur Fallaufbewahrung. Das Team verfolgt Story bis zu Rechtsanforderung und Genehmigung. Es prüft Entwurf, Codeprüfung, Testfall, fehlgeschlagenes Ergebnis, Korrektur und Freigabe. Das System zeigt Abnahme durch Product Owner, nicht jedoch Prüfung durch Recht oder Betriebsbereitschaft. Der Auditor klärt, ob die Methode diese Genehmigungen an anderer Stelle zuweist.

Wurde eine Anforderung nicht verfolgt, prüfen Sie anhand anderer Nachweise, ob das System sie dennoch erfüllt. Andernfalls berichten Sie Lücke und Wirkung. Aus einem verpassten Schritt dürfen Sie nicht die gesamte iterative Methode als mangelhaft erklären. Die Empfehlung behandelt Anforderungsverantwortung und Freigabenachweise innerhalb des bestehenden Liefermodells.

## Was dieses Lernziel prüft

Achten Sie auf Integration von Anforderungen, Sicherheit, Tests, Genehmigung und Feedback über den gesamten Lebenszyklus. Die stärkste Antwort bewertet Nachweise aus tatsächlicher Arbeit und nimmt nicht an, der Methodenname garantiere Kontrolle.

Ein Versionswechsel oder eine Migration kann bestehende Kontrollen verändern, auch wenn fachliche Funktion unverändert scheint. Prüfen Sie, ob Konfiguration, Datenabbildung, Schnittstellen und Berechtigungen nach der Übertragung erneut validiert wurden. Achten Sie darauf, ob Testumgebung dieselben Integrationen und Lastbedingungen abbildete. Bei Abweichung braucht Management eine dokumentierte Einschätzung und gegebenenfalls zusätzliche Nachweise vor endgültiger Abnahme.

:::exam-lens Methode in der Praxis prüfen
Wählen Sie die Antwort, die Anforderung oder Risiko durch Entwurf, Aufbau, Test, Freigabe und Betrieb verfolgt. Eine Methode wirkt, wenn ihre Kontrollen Nachweise und informierte Entscheidungen an den richtigen Stellen erzeugen.
:::
