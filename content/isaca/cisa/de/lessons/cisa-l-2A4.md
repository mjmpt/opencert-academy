---
id: cisa-l-2A4
exam: cisa
lang: de
title: Unternehmensarchitektur zur Bewertung von Ausrichtung und Risiko nutzen
summary: Ein regionales Gesundheitsnetz führt Patientenanwendungen zusammen. Mehrere Standorte nutzen eigene Identitätsspeicher,
  doppelte Datenfeeds und lokale Berichtswerkzeuge. Die Prüfung bewertet, ob die Zielarchitektur Geschäftsziele und kontrollierte
  Änderungen unterstützt.
---
:::brief Arbeitssituation
Ein regionales Gesundheitsnetz führt Patientenanwendungen zusammen. Mehrere Standorte nutzen eigene Identitätsspeicher, doppelte Datenfeeds und lokale Berichtswerkzeuge. Die Prüfung bewertet, ob die Zielarchitektur Geschäftsziele und kontrollierte Änderungen unterstützt.
:::

## Architektur bildet die Technologieunterstützung des Unternehmens ab

Unternehmensarchitektur beschreibt Beziehungen zwischen Geschäftsfähigkeiten, Prozessen, Informationen, Anwendungen, Technologie und externen Services. Sie unterstützt Führungskräfte beim Verständnis der aktuellen Umgebung, bei der Planung des Zielzustands und bei der Steuerung des Übergangs. Ein Architekturmodell ist nützlich, wenn es Entscheidungen informiert. Eine Sammlung nicht gepflegter Diagramme ist keine wirksame Aufsicht.

Doppelte Patientendatenfeeds und lokale Identitätsspeicher können uneinheitliche Datensätze, zusätzliche Zugriffswege und Supportkosten schaffen. Die Prüfung klärt, ob die Architektur eine verantwortliche Person hat, tatsächliche Serviceabläufe abbildet und das Ziel verlässlichen Patientenzugriffs unterstützt. Sie untersucht auch, ob Führungskräfte Risiken und Betriebskapazität bei der Genehmigung des Zielzustands berücksichtigen.

:::brief Das Zieldiagramm lässt ein lokales Berichtswerkzeug aus
Das Unternehmensdiagramm zeigt ein Patientenportal und einen zentralen Identitätsdienst. Eine Klinikleitung erklärt, dass Beschäftigte ein lokales Berichtswerkzeug mit eigener Kontenliste nutzen. Der Auditor gleicht das Diagramm mit Inventar, Beschaffung, Identitätsdaten und Datenflüssen ab. Die Auslassung kann Shadow-IT, schwache Architektursteuerung oder ein legitimes System anzeigen, das ins Modell gehört.
:::

## Aktuellen und angestrebten Zustand vergleichen

Der aktuelle Zustand zeigt vorhandene Systeme, Schnittstellen, Verantwortliche, Datenspeicher, Anbieter und Abhängigkeiten. Der Zielzustand beschreibt gewünschte Fähigkeiten und Beziehungen. Ein Übergangsplan erklärt den Weg dazwischen. Die Prüfung vergleicht alle drei. Ist der Zielzustand genehmigt, aber der Übergangsplan enthält keine Migrationskontrollen, weiß die Organisation vielleicht, wohin sie will, steuert aber den Weg nicht.

Validieren Sie die Darstellung des aktuellen Zustands. Vergleichen Sie Architekturaufzeichnungen mit Anlageninventar, Netzwerkdiagrammen, Verträgen, Anwendungskatalog, Identitätsplattformen und Gesprächen mit Serviceverantwortlichen. Achten Sie auf inoffizielle Tabellen, selbstgebaute Werkzeuge, Datenexporte und Anbieterintegrationen. Ein Modell kann eine Komponente auslassen, weil Zuständigkeit unklar oder das System nicht als strategisch angesehen ist. Solche Auslassungen können Risiken tragen.

Die Zielarchitektur muss auf Geschäftsziele zurückführen. Geht es um schnelleren klinischen Zugriff, bestimmen Sie die ermöglichenden Systeme und Datenflüsse. Geht es um weniger doppelte Datensätze, klären Sie das maßgebliche Anwendungssystem und den Abgleich lokaler Daten. Ein Technologiediagramm allein zeigt vielleicht weder Geschäftsverantwortung noch Servicekennzahlen oder Risikoakzeptanz.

## Architekturentscheidungen bewerten

Architektur-Governance legt fest, wer Entwürfe prüft, welche Standards gelten, wie Ausnahmen genehmigt und Entscheidungen dokumentiert werden. Prüfungen sollten an sinnvollen Punkten stattfinden, etwa bei Investitionsgenehmigung, Entwurf, großer Änderung und regelmäßiger Neubewertung. Nicht jede kleine Änderung braucht einen Unternehmensauschuss. Die Organisation definiert risikobasierte Schwellen und delegiert Routineentscheidungen eindeutig.

Der Auditor kann eine wichtige Anwendungsintegration auswählen und Geschäftsfall, Entwurfsprüfung, Sicherheitsbewertung, Dateneigentum, Schnittstellenkontrollen, Implementierungsgenehmigung und Betriebsüberwachung verfolgen. Prüfen Sie Befugnis und Fachkenntnis der Beteiligten. Klären Sie, ob ungelöste Risiken von einer berechtigten Person akzeptiert wurden und ob die Akzeptanz ein Prüfdatum hat.

Architekturstandards können genehmigte Technologie, Identität, Datenaustausch, Verfügbarkeit und Supportfähigkeit betreffen. Ein Standard hilft nur, wenn Teams ihn kennen und Ausnahmen gesteuert werden. Vergleichen Sie ausgewählte Systeme mit geltenden Standards. Bei einer Abweichung prüfen Sie Begründung, kompensierende Schutzmaßnahmen, Eigentümer, Ablauf und Genehmigung.

## Informations- und Anwendungsbeziehungen untersuchen

Datenarchitektur beschreibt wichtige Informationen, Quellen, Eigentümerschaft, Bewegung und Nutzung. Anwendungsarchitektur zeigt Systeme für Geschäftsaufgaben und ihre Datenaustausche. Technologiearchitektur beschreibt Plattformen und Services, auf denen Anwendungen laufen. Diese Sichten müssen verbunden sein. Eine Änderung an Identität oder Datenspeicherung kann mehrere Anwendungen und Geschäftsprozesse betreffen.

Bestimmen Sie bei Patientendaten das maßgebliche System für Identität, klinische Informationen und Berichte. Verfolgen Sie, wie Korrekturen durch Schnittstellen fließen. Können zwei Systeme denselben Datensatz ändern, prüfen Sie Konfliktbehandlung, Abgleich und Zuständigkeit. Betreibt ein Anbieter eine Komponente, klären Sie, was das Gesundheitsnetz untersuchen kann und welche Nachweise der Anbieter liefert.

Schnittstellenkontrollen sind besonders wichtig. Eine Datenübertragung kann Datensätze auslassen, Transaktionen duplizieren oder Werte verändern. Bestimmen Sie Quelle, Ziel, Häufigkeit, Fehlerbehandlung, Überwachung und Abgleich. Testen Sie ein Schnittstellenereignis von Anfang bis Ende. Ein Verbindungsdiagramm belegt nicht, dass die Schnittstelle Integrität bewahrt.

| Architektursicht | Prüfungsfokus | Nachweise |
| --- | --- | --- |
| Geschäftsfähigkeit | Unterstützt Technologie den beabsichtigten Service? | Strategie, Prozesskarten, Servicekennzahlen |
| Information | Sind Zuständigkeit, Qualität und Bewegung verstanden? | Datenkatalog, Herkunftslinie, Abgleichaufzeichnungen |
| Anwendung | Sind Rollen und Abhängigkeiten bekannt? | Anwendungsinventar, Schnittstellenkarte, Verträge |
| Technologie | Sind Plattformen unterstützt und kontrolliert? | Standards, Konfiguration, Lebenszyklus- und Kapazitätspläne |
| Übergang | Werden Migration und Abhängigkeiten gesteuert? | Roadmap, Änderungsfreigaben, Test- und Umstellungsnachweise |

## Lebenszyklus und technische Altlasten bewerten

Architekturentscheidungen schaffen langfristige Betriebsverantwortung. Eine Plattform ist heute vielleicht unterstützt, nähert sich aber dem Lebensende. Eine lokale Umgehung löst ein unmittelbares Problem und erhöht zugleich künftige Kosten und Risiken. Die Prüfung klärt, ob Führungskräfte technische Altlasten, Supportgrenzen, Anbieterabhängigkeit und Migrationskosten verstehen.

Prüfen Sie Lebenszykluspläne und Ausnahmen. Bestimmen Sie, ob nicht unterstützte Komponenten weiter betrieben werden, ob Migrationstermine Zuständige haben und ob kompensierende Kontrollen verhältnismäßig sind. Nehmen Sie nicht an, eine neuere Plattform sei automatisch sicherer. Eine Migration kann Datenkonvertierungsfehler, Zugriffslücken oder Verfügbarkeitsprobleme verursachen. Der Übergang braucht Tests und Rücksetzplanung.

Architektur sollte auch Resilienz und Konzentration behandeln. Hängen viele kritische Services von einem Identitätsanbieter oder Netzwerkanschluss ab, kann der Ausfall die ganze Organisation treffen. Prüfen Sie, ob Architekturprüfungen Wiederherstellungswege und Kapazität berücksichtigen, nicht nur Funktionsbereitstellung.

## Architektur im Betrieb überwachen

Regelmäßige Prüfungen klären, ob Systeme und Architektur weiterhin mit Zielen übereinstimmen. Änderungen bei Verordnungen, Übernahmen, Servicenachfrage, Cloud-Nutzung, Bedrohungen oder Anbieterverträgen können passende Gestaltung verändern. Die Prüfung sollte Entscheidungen auslösen: beibehalten, korrigieren, ersetzen, isolieren oder ein dokumentiertes Risiko akzeptieren.

Nutzen Sie Kennzahlen mit klaren Zuständigen. Beispiele sind Systeme ohne verantwortliche Person, abgelaufene Ausnahmen, ungeprüfte Schnittstellen, nicht unterstützte Komponenten und doppelte Datenquellen. Indikatoren müssen validiert und mit Maßnahmen verbunden sein. Ein Dashboard technischer Altlasten ist keine Governance, wenn Führungskräfte es nicht für Prioritäten und Ressourcenplanung nutzen.

## Die Architektur des Gesundheitsnetzes praktisch prüfen

Das Team wählt eine Patientenidentitätsintegration. Es vergleicht Architekturdiagramme mit Anwendungsinventar, Anbietervereinbarungen und tatsächlicher Identitätskonfiguration. Es verfolgt eine Patientenänderung über Quellanwendung, Schnittstelle, zentralen Speicher und Berichtswerkzeug. Abgleich und Ausnahmebehandlung werden geprüft. Zusätzlich untersucht das Team Entwurfsgenehmigung, Datenschutz- und Sicherheitsprüfung sowie lokale Ausnahmen.

Das Team findet ein nicht eingezeichnetes Klinikberichtswerkzeug ohne synchronisierte Kontenliste. Der Auditor prüft, ob es Patientendaten enthält, wer Zugriff hat, ob der Eigentümer bekannt ist und wofür die Berichte dienen. Die Feststellung benennt konkrete Exposition und Nachweise. Eine einzelne Auslassung rechtfertigt nicht die Behauptung, alle Architekturunterlagen seien ungenau.

## Unternehmensübergreifende Abhängigkeiten bewerten

Architekturentscheidungen müssen Abhängigkeiten zwischen Abteilungen und Anbietern berücksichtigen. Ein klinischer Service kann von Identität eines zentralen Teams, Netzwerk eines Betreibers und einer Anbieterlösung für Patientenzuordnung abhängen. Prüft jedes Team nur seine Komponente, bewertet vielleicht niemand den vollständigen Service. Bestimmen Sie eine Serviceverantwortung, die Abhängigkeiten koordinieren kann, und prüfen Sie, ob Verträge, Betriebsverfahren und Überwachung zusammenpassen. Eine Abhängigkeitskarte sollte Fehlerszenarien und Wiederherstellungserwartungen enthalten. Testen Sie ein konkretes Beispiel, etwa den Entzug eines kompromittierten Kontos in verbundenen Anwendungen. Bleibt Zugriff in einem System nach Abschaltung der zentralen Identität bestehen, betrifft dies Servicearchitektur und Betriebskontrollen.

## Architektur-Schlussfolgerungen klar kommunizieren

Berichte verbinden Architekturlücken mit Geschäftszielen und Risiken. Nennen Sie geprüfte Modelle oder Systeme, Validierung des aktuellen Zustands und getestete Übergangs- oder Entscheidungskontrollen. Unterscheiden Sie ein unvollständiges Diagramm von einem Kontrollversagen. Erläutern Sie betroffene Daten, Services oder Abhängigkeiten und welche Nachweise eine Korrektur zeigen würden.

Empfehlungen können Zuständigkeit, Inventarabgleich, Ausnahmebehandlung, Schnittstellenüberwachung oder Lebenszyklusplanung verbessern. Sie sollten zur Governance-Struktur passen. Die Prüfung entwirft nicht jede Komponente und übernimmt keine Verantwortung für Architekturentscheidungen. Das Management trägt Verantwortung für Zielzustand und Risikoreaktion.

## Was dieses Lernziel prüft

Achten Sie auf Abstimmung zwischen Geschäftszielen, Architektur, Systemen, Datenflüssen und Übergangsplänen. Prüfen Sie das Modell anhand des Betriebs. Berücksichtigen Sie Schnittstellen, Verantwortung, Ausnahmen und Lebenszyklusrisiken. Ein Diagramm ist ein Prüfungsinput, kein Beweis der Unternehmensausrichtung.

:::exam-lens Architektur anhand eines echten Services testen
Wählen Sie die Antwort, die Modellvalidierung, Nachverfolgung wichtiger Abhängigkeiten oder Datenflüsse und Prüfung von Entscheidungen auf Unternehmensziele und Risiko verbindet. Vermeiden Sie Schlussfolgerungen allein aus einem genehmigten Diagramm oder Ausschussnamen.
:::
