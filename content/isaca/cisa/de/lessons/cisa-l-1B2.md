---
id: cisa-l-1B2
exam: cisa
lang: de
title: Tests und Stichproben für eine tragfähige Schlussfolgerung gestalten
summary: Ein Online-Kreditgeber hat in einem Quartal 18.000 Kundenzugriffsänderungen verarbeitet. Der Auditor braucht Nachweise
  zu Genehmigungen und privilegierten Überschreibungen, kann aber nicht jeden Datensatz manuell prüfen.
---
:::brief Arbeitssituation
Ein Online-Kreditgeber hat in einem Quartal 18.000 Kundenzugriffsänderungen verarbeitet. Der Auditor braucht Nachweise zu Genehmigungen und privilegierten Überschreibungen, kann aber nicht jeden Datensatz manuell prüfen.
:::

## Die Grundgesamtheit kommt vor der Stichprobe

Eine Stichprobe untersucht weniger als die ganze Grundgesamtheit und zieht daraus eine Schlussfolgerung zu dieser Grundgesamtheit. Sie repariert keine schlechte Datenbasis. Vor Auswahl der Datensätze muss der Auditor bestimmen, was als Element zählt, woher die Aufzeichnungen stammen und ob die Grundgesamtheit den gesamten Zeitraum und die Systemgrenze abdeckt. Lässt sie Dienstkonten oder manuelle Änderungen aus, kann eine Stichprobe aus dem Export keine Schlussfolgerung zu diesen fehlenden Ereignissen tragen.

Der Zugriffs-Export des Kreditgebers enthält 18.000 Änderungen. Der Auditor sollte klären, ob Ergänzungen, Änderungen, Entzüge, Notfallaktionen und Änderungen durch Anbieterunterstützung enthalten sind. Gleichen Sie Summen mit einer zweiten Quelle ab, zum Beispiel einem Systemereignisbericht oder einem Service-Desk-Register. Untersuchen Sie Lücken vor der Auswahl. Eine vollständige Grundgesamtheit sollte auch stabile Kennungen, Zeitstempel, handelnde Personen und genügend Details zur Anwendung der Testkriterien haben.

Legen Sie das Testziel vor der Auswahl der Datensätze fest. Geprüft werden kann, ob Änderungen vor der Implementierung genehmigt wurden, privilegierte Überschreibungen protokolliert und unabhängig geprüft wurden oder beendete Nutzer zeitnah Zugriff verloren. Jedes Ziel nutzt andere Merkmale und kann eine eigene Grundgesamtheit benötigen. Unterschiedliche Transaktionen in einer Stichprobe zu vermischen, kann Ausnahmen verschleiern und zu unklaren Ergebnissen führen.

:::brief Ein Export übersieht den riskanten Weg
Der Zugriffsadministrator exportiert gewöhnliche Änderungen für Beschäftigte aus dem Identitätssystem. Notfalländerungen von Administratoren werden separat in einem Ereignisprotokoll gespeichert. Wählt der Auditor nur aus dem Export eine Zufallsstichprobe, kann sie niemals eine Überschreibung enthalten. Zuerst müssen die Grundgesamtheiten zusammengeführt oder getrennt geprüft und Grenze sowie Abgleich dokumentiert werden.
:::

## Entscheiden, ob eine Stichprobe zur Frage passt

Eine Stichprobe ist nützlich, wenn die Population groß ist und der Auditor Elemente anhand einer definierten Methode auswählen kann. Sie ist nicht immer erforderlich. Bei wenigen Transaktionen mit hoher Auswirkung kann eine Prüfung aller Elemente praktikabel sein. Der Auditor kann auch gezielt ungewöhnliche Datensätze untersuchen, um einem bekannten Anliegen nachzugehen. Zielgerichtete Auswahl kann Probleme finden, trägt allein aber keine statistische Schätzung für alle Elemente.

Die Stichprobeneinheit muss zum Test passen. Bei Zugriffsfreigaben kann eine Einheit eine Zugriffsänderung sein. Beim Benutzerentzug kann es ein Kündigungsereignis sein. Bei einem Stapeljob kann die Einheit ein geplanter Lauf oder eine Jobkonfiguration sein. Ist die Einheit unklar, zählt der Auditor möglicherweise das Falsche oder testet nur einen Teil der Kontrolle.

Berücksichtigen Sie Art der Nachweise und Kontrollhäufigkeit. Ein täglicher Abgleich kann im Quartal 90 Ausführungen erzeugen. Eine Zugriffsprüfung findet möglicherweise zweimal jährlich statt. Eine Ereignispopulation ist nicht zwangsläufig dieselbe wie die Population von Kontrollausführungen. Betrifft die Schlussfolgerung, ob die Prüfung erfolgte, sind Prüfzyklen möglicherweise relevanter als jedes Konto in einer einzelnen Durchsicht.

## Einen zur Gefahr passenden Stichprobenansatz auswählen

Statistische Stichproben nutzen zufallsbasierte Auswahl und statistische Auswertung. Bei korrekter Planung und Ausführung können sie Schätzungen zu einer Population mit ausgewiesenem Stichprobenrisiko unterstützen. Nichtstatistische Stichproben beruhen auf fachlichem Urteil statt Wahrscheinlichkeitstheorie. Sie können für gezielte Tests geeignet sein, doch der Auditor darf Ergebnisse nicht als statistische Hochrechnung darstellen.

Attributstichproben bewerten, ob ein Element eine Eigenschaft aufweist, etwa dokumentierte Genehmigung. Geldwerteinheiten-Stichproben wählen Geldwerte aus und dienen häufig Fragen zur Überbewertung eines erfassten Betrags. Entdeckungsstichproben können bei der Suche nach seltenen Ausnahmen nützlich sein. Die Verfahren haben verschiedene Zwecke. Wählen Sie nach Aussage und Risiko, nicht danach, was ein Tabellenwerkzeug standardmäßig anbietet.

Risiken beeinflussen die Stichprobenplanung. Schwere Folgen, erwartete Abweichungen, eine schwache Kontrollhistorie oder geringe Fehlertoleranz können stärkere Nachweise erfordern. Bei statistischen Verfahren hängen Umfang auch von Population, gewünschter Sicherheit und erwarteter Abweichung ab. Behaupten Sie keine universelle Stichprobengröße. Eine feste Zahl aus einer früheren Prüfung kann nach einer Prozessänderung oder bei anderem Ziel ungeeignet sein.

| Planungswahl | Zu klärende Frage | Beispiel für Zugriffsänderungen |
| --- | --- | --- |
| Grundgesamtheit | Welche vollständige Menge unterstützt dieses Ziel? | Beschäftigtenänderungen und getrennt erfasste privilegierte Überschreibungen |
| Einheit | Welches einzelne Element wird ausgewählt und bewertet? | Ein Änderungsereignis mit Akteur, Zeitpunkt, Ziel und Genehmigungsdatensatz |
| Methode | Geht es um Hochrechnung, gezielten Test oder seltene Ereignisse? | Wahrscheinlichkeitsstichprobe für eine Rate, gezielte Datensätze für eine bekannte Umgehung |
| Merkmal | Was muss für ein Element erfüllt sein? | Gültige vorherige Genehmigung durch eine berechtigte Person |
| Toleranz | Wie viele oder welcher Anteil an Abweichungen ist vertretbar? | Vorab anhand von Kontrollziel und Risiko festgelegt, nicht nach Ergebnissen |

## Elemente ohne Verzerrung auswählen

Bei Wahrscheinlichkeitsstichproben braucht jedes Element nach dem gewählten Verfahren eine bekannte Auswahlchance. Ein Zufallszahlverfahren kann dies unterstützen, wenn die Population stabil ist und eindeutige Kennungen hat. Systematische Auswahl kann passen, wenn der Startpunkt zufällig bestimmt ist und die Sortierung kein verborgenes Muster erzeugt. Eine willkürliche Auswahl ist keine Zufallsauswahl. Datensätze zu nehmen, die leicht abrufbar sind, kann die Stichprobe zu gut dokumentierten Fällen verzerren.

Eine Schichtung kann Elemente mit bedeutsam unterschiedlichen Risikomerkmalen trennen. Der Auditor kann privilegierte Änderungen getrennt von gewöhnlichen Änderungen auswerten oder Transaktionen nach Dienst, Standort oder Monat aufteilen. Das kann den Fokus verbessern, aber Schichten und Schlussfolgerungen müssen dokumentiert werden. Werden riskantere Elemente überproportional ausgewählt, dürfen Bestehensquoten nicht so zusammengeführt werden, als hätte jedes Element gleiche Auswahlwahrscheinlichkeit.

Zielgerichtete Auswahl kann für urteilsgestützte Tests passen. Der Auditor wählt etwa Notfalländerungen, Änderungen um eine Freigabe herum, Datensätze mit fehlenden Feldern oder Aktionen ungewöhnlicher Konten. So lassen sich konkrete Risikoindikatoren untersuchen. Es ist keine Grundlage zur Schätzung der Gesamtfehlerrate. Machen Sie die Unterscheidung im Bericht deutlich.

## Bestehenskriterium vor der Prüfung festlegen

Definieren Sie vor dem Test, was für ein Element als bestanden gilt. Bestimmen Sie bei Genehmigungstests die berechtigte Person, akzeptable Nachweise und ob die Genehmigung vor der Umsetzung erfolgen muss. Ein nach der Änderung erstelltes Ticket kann das Ereignis dokumentieren, erfüllt aber keine vorherige Genehmigung. Der Name eines Vorgesetzten in einem Kommentar beweist nicht, dass die Person die konkrete Maßnahme genehmigte.

Legen Sie fest, was bei fehlenden Nachweisen geschieht. Ein fehlender Genehmigungsdatensatz kann eine Abweichung, ein Aufbewahrungsproblem oder ein Populationsproblem sein. Das Team darf ihn nicht allein deshalb als bestanden einstufen, weil der Verantwortliche sagt, die Genehmigung habe stattgefunden. Suchen Sie nach Bestätigung und wenden Sie das dokumentierte Kriterium einheitlich an. Gibt es eine gültige alternative Quelle, halten Sie ihre Verlässlichkeit fest.

## Ausnahmen bewerten und Tests gezielt erweitern

Beschreiben Sie eine Ausnahme genau. Nennen Sie ausgewähltes Element, nicht erfülltes Merkmal, geprüfte Nachweise und geltendes Kriterium. Bestimmen Sie dann, ob sie isoliert ist oder eine gemeinsame Ursache hat. Eine verspätete Genehmigung, ein geteiltes Konto und ein fehlender Datensatz können auf verschiedene Schwächen hinweisen. Fassen Sie ungleiche Ausnahmen nicht unter einem unscharfen Titel wie „Prozess nicht eingehalten“ zusammen.

Enthält die Stichprobe mehr Abweichungen als erwartet, halten Sie inne und bewerten Sie neu. Der Auditor kann Tests erweitern, eine gezielte Teilmenge prüfen, einen Gestaltungsfehler untersuchen oder die Risikobewertung ändern. Zusätzliche Elemente müssen eine definierte Frage beantworten. So lange Datensätze hinzuzufügen, bis das Ergebnis günstig aussieht, ist unzulässig. Ändert sich die Population nach dem Export, bewahren Sie die ursprüngliche Menge und erläutern, wie die überarbeitete erstellt wurde.

Bei statistischen Stichproben wenden Sie die Auswertungsregeln des ausgewählten Verfahrens an, auch für Nichtantworten und Abweichungen. Berücksichtigen Sie Stichprobenrisiko und die für die geplante Aussage nötige Sicherheit. Bei einer urteilsgestützten Stichprobe beschreiben Sie den Auswahlgrund und vermeiden statistische Hochrechnungen. In beiden Fällen verknüpfen Sie Ergebnisse mit geprüfter Population und Umfang.

## Den Kreditgebertest durchgehen

Der Auditor erhält zuerst Populationen der Beschäftigten- und privilegierten Änderungen für das Quartal. Summen werden mit Identitätssystemereignissen und Service-Desk-Aufzeichnungen abgeglichen. Danach werden gewöhnliche und privilegierte Änderungen getrennt, weil sie unterschiedliche Freigabewege haben. Der Auditor definiert eine vorherige Genehmigung als dokumentierte Entscheidung einer berechtigten Person vor der Umsetzung. Für die privilegierte Population wird zusätzlich geprüft, ob Notfallnutzung protokolliert und anschließend überprüft wurde.

Der Auditor wählt Elemente nach dokumentierter Methode, bewahrt die Auswahlliste und hält Nachweise für jedes Element fest. Zeigt das System eine Änderung vor der Genehmigung, wird eine Abweichung markiert und geprüft, ob ein gültiger Notfallweg galt. Fehlt das Ticket, sucht der Auditor nach System- und Workflow-Nachweisen, ohne dem Prozessverantwortlichen eine Neudefinition des Kriteriums zu erlauben. Die Ergebnisse werden pro Population ausgewertet und mit Auswahlmethode und Einschränkungen berichtet.

Das Verfahren unterstützt eine Schlussfolgerung zu Genehmigung und Aufsicht. Es beweist nicht automatisch, dass jedes Zugriffsrecht angemessen, jeder Benutzer autorisiert oder der Identitätsdienst sicher ist. Dafür sind gesonderte Ziele und Tests erforderlich.

## Die Schlussfolgerung auf das beschränken, was die Stichprobe trägt

Berichten Sie Population, Zeitraum, Auswahlmethode, Stichprobengröße, Kriterien, Abweichungen und Auswertungsansatz. Sagen Sie bei einer urteilsgestützten Stichprobe, dass sie gezielt ausgewählt wurde und keine statistische Schätzung liefert. Erklären Sie bei statistischer Arbeit Hochrechnung und Unsicherheit in angemessener Form. Nennen Sie unvollständige Populationen, nicht verfügbare Nachweise oder angepasste Stichproben.

Die Prüfungsleitung sollte Reproduzierbarkeit sichern. Eine weitere prüfende Person sollte Population und Auswahl nachvollziehen, Bestehenskriterien sehen und jede Ausnahme bis zum Nachweis verfolgen können. Bewahren Sie Abfrage, Zufallsmethode, Filterlogik und Abgleich auf. Eine Tabelle mit unerklärter Sortierung ist keine belastbare Stichprobenakte.

## Was dieses Lernziel prüft

Achten Sie auf Vollständigkeit der Population, eine klar definierte Einheit, passende Auswahlmethode und vorab festgelegte Bestehenskriterien. Unterscheiden Sie statistische Hochrechnung von urteilsgestützter Auswahl. Bei einer Abweichung untersuchen Sie sie und bewerten die Wirkung, ohne das Kriterium nachträglich zu verändern. Die beste Antwort stützt die beabsichtigte Schlussfolgerung und benennt Grenzen der Stichprobe.

:::exam-lens Eine Stichprobe ist nur so tragfähig wie ihre Population
Wählen Sie die Handlung, die den auswählbaren Umfang festlegt, Elemente nach einer zum Ziel passenden Methode bestimmt und Abweichungen gegen vorher definierte Kriterien bewertet. Vermeiden Sie breite Aussagen aus einer unvollständigen oder bequem ausgewählten Menge.
:::
