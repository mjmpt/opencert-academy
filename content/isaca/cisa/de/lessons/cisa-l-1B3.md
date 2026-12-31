---
id: cisa-l-1B3
exam: cisa
lang: de
title: Nachweise erheben, die eine Prüfungsschlussfolgerung tragen
summary: Ein Einzelhandelsunternehmen stellt Screenshots und eine Tabelle zu einer Zugriffsprüfung bereit. Die Nachweise können
  unvollständig, verändert oder aus einer gefilterten Population erzeugt sein.
---
:::brief Arbeitssituation
Ein Einzelhandelsunternehmen stellt Screenshots und eine Tabelle zu einer Zugriffsprüfung bereit. Die Nachweise können unvollständig, verändert oder aus einer gefilterten Population erzeugt sein.
:::

## Nachweise müssen eine definierte Frage beantworten

Prüfungsnachweise sind Informationen, mit denen ein Zustand anhand von Kriterien bewertet wird. Eine große Datei ist nicht automatisch ein starker Nachweis. Ein kurzer Systemereigniseintrag kann nützlicher sein, wenn er authentisch, vollständig, relevant und mit dem Prüfungsziel verbunden ist. Vor einer Anfrage sollte der Auditor sagen, welche Frage die Nachweise beantworten müssen. Das verhindert, dass Teams große Datenmengen sammeln, die keine Schlussfolgerung stützen.

Das Einzelhandelsunternehmen liefert Screenshots, die zeigen sollen, dass ein Manager Zugriffe geprüft hat. Die Bilder können eine ausgefüllte Seite zeigen. Der Auditor muss trotzdem klären, welche Population geprüft wurde, wann die Prüfung stattfand, ob der Manager befugt war und was mit gefundenen Ausnahmen geschah. Die Anforderung sollte Population, Berichtseinstellungen, Prüferkennung, Abschlussdatum, Entscheidungen und Behebungsnachweise umfassen.

Verschiedene Verfahren liefern verschiedene Nachweise. Befragungen erklären Abläufe. Beobachtung zeigt, was im beobachteten Zeitraum geschah. Einsicht prüft Unterlagen oder Konfigurationen. Nachvollzug wiederholt unabhängig eine Berechnung oder einen Schritt. Bestätigungen fordern Informationen von einer externen Partei an. Analysen können ungewöhnliche Muster in einer Population erkennen. Eine belastbare Prüfung kombiniert oft Verfahren, weil keine einzelne Methode jede Frage beantwortet.

:::brief Ein Screenshot ohne die Population
Der Zugriffsverantwortliche schickt einen Screenshot mit dem grünen Status „abgeschlossen“. Berichtdatum, Filter und Anzahl der geprüften Konten fehlen. Der Auditor sollte den zugrunde liegenden Prüfbericht samt Parametern anfordern, die Population mit einer vertrauenswürdigen Quelle abstimmen und ausgewählte Ausnahmen bis zum Abschluss verfolgen. Der Screenshot kann Kontext liefern, beweist allein aber keine vollständige Prüfung.
:::

## Verlässlichkeit an der Quelle beurteilen

Die Verlässlichkeit von Nachweisen hängt davon ab, woher sie kommen und wie sie erstellt wurden. Ein systemgenerierter Datensatz kann nützlich sein. Der Auditor sollte dennoch klären, wer die Protokollierung ändern kann, ob die Systemuhr verlässlich ist und ob Einträge gelöscht werden können. Ein Bericht eines Prozessverantwortlichen kann korrekt sein, doch Vollständigkeit und Genauigkeit müssen bestätigt werden, wenn sie für die Schlussfolgerung wichtig sind.

Bestätigung aus mehreren Quellen erhöht die Aussagekraft. Vergleichen Sie einen Zugriffsbericht mit Ereignisprotokoll des Identitätssystems, Service-Desk-Ticket und HR-Kündigungsdaten. Widersprechen sich Datensätze, untersuchen Sie die Differenz. Ein Eintrag kann verspätet, gefiltert oder unter einer anderen Kennung erfasst sein. Wählen Sie nicht ohne Begründung die Quelle, die das gewünschte Ergebnis stützt.

Nachweise eines externen Anbieters können wertvoll sein. Der Auditor berücksichtigt aber Rolle des Anbieters, Berichtsumfang, Zeitraum, Testmethode und Ausnahmen. Ein Anbieterbericht kann eine Kontrollumgebung abdecken und eine kundenspezifische Konfiguration auslassen. Die Organisation kann außerdem auf ergänzende Kundenkontrollen angewiesen sein. Bestimmen Sie, was der externe Bericht tatsächlich belegt und was in Verantwortung des Kunden bleibt.

## Integrität und Beweiskette bewahren

Bewahren Sie Originaldatensätze unverändert auf. Notieren Sie Quelle, Erhebungsmethode, Erhebungsdatum, verantwortliche Person, Systemgrenze und alle für die Analyse vorgenommenen Umwandlungen. Bewahren Sie bei einem Datenbankexport Abfrage oder Berichtsdefinition auf. Halten Sie bei einem Bild fest, woher es stammt und ob es zugeschnitten oder kommentiert wurde. Erstellt ein Spezialist eine Arbeitskopie, bewahren Sie das Original auf und dokumentieren den Zusammenhang.

Der Zugriff auf Nachweise ist auf berechtigte Personen zu beschränken. Zugriffsprotokolle, Payroll-Daten, Vorfallsakten und Sicherheitskonfigurationen können personenbezogene oder sensible betriebliche Informationen enthalten. Speichern Sie sie in einem genehmigten Repository und verschieben Sie sie nicht in private E-Mails oder unverwaltete Dateifreigaben. Behalten Sie nur für den Auftrag benötigtes Material und beachten Sie Aufbewahrungsregeln.

Können Nachweise für eine Untersuchung relevant sein, folgen Sie festgelegten Sicherungsverfahren. Ändern Sie keine Zeitstempel, führen Sie keine Befehle auf einem Quellsystem ohne Genehmigung aus und bitten Sie Bediener nicht, ein Ereignis so nachzustellen, dass sich der Datensatz ändert. Beziehen Sie bei Bedarf Incident Response oder Rechtsberatung ein. Das Prüfungsteam dokumentiert sein Vorgehen und vermeidet Störungen des Systembetriebs.

## Vollständigkeit, Genauigkeit und Relevanz prüfen

Vollständigkeit fragt, ob Nachweise die vom Ziel verlangte Population oder den Zeitraum abdecken. Genauigkeit fragt, ob erfasste Werte die zugrunde liegenden Ereignisse wiedergeben. Relevanz fragt, ob die Nachweise das geprüfte Kriterium betreffen. Ein korrekter Bericht aus dem falschen Zeitraum ist für eine aktuelle Kontrollfrage irrelevant. Eine vollständige Kontenliste beweist nicht, dass Genehmigungen stattgefunden haben.

Vergleichen Sie bei der Zugriffsprüfung ersten und letzten Exporttag mit dem Quartal. Stimmen Sie Kennungen und Anzahl mit einer zweiten Quelle ab. Prüfen Sie Filter, die inaktive Konten, Dienstidentitäten oder privilegierte Rollen ausschließen. Bestätigen Sie, dass die Datenfelder den Test erlauben, etwa Konto, Eigentümer, Berechtigung, Prüfentscheidung und Ausnahmestatus. Kann die Quelle keine verlässliche Population liefern, sollte das Team die Einschränkung angeben und eine alternative Quelle erwägen.

Nachweise müssen auch präzise genug sein. Eine Richtlinie beschreibt, was geschehen soll. Ein Workflow-Protokoll kann einen Vorgang zeigen. Ein Gespräch kann erklären, weshalb eine Ausnahme entstand. Zusammen können diese Belege eine Aussage zu Gestaltung und Betrieb stützen. Eine Richtlinie allein beweist nicht, dass Beschäftigte sie einhielten. Ein Protokoll allein belegt womöglich nicht, dass eine Handlung genehmigt war. Stimmen Sie die Nachweise auf die genaue geprüfte Aussage ab.

| Prüfungsbehauptung | Nützliche Nachweise | Verlässlichkeitsfrage |
| --- | --- | --- |
| Die gesamte Kontenpopulation wurde geprüft | Quellbericht und Abgleich mit Identitätsdatensätzen | Sind Filter und Auslassungen erkennbar? |
| Ein berechtigter Manager führte die Prüfung aus | Prüferidentität, Rollenaufzeichnung und Abschlussereignis | Konnte der Prüfer den eigenen Zugriff genehmigen? |
| Ausnahmen wurden untersucht | Ausnahmetickets, Belege und Erledigungsstatus | Belegt der Nachweis eine Untersuchung statt bloßer Schließung? |
| Zugriffe wurden entzogen | Identitätsereignis, Systemzustand und Zeitstempel | Zeigt die Zeitmarke den tatsächlichen Entzug in verbundenen Systemen? |

## Ein Verfahren für die Nachweislücke wählen

Fehlen dem Screenshot Berichtsparameter, prüfen Sie die Berichtsdefinition oder führen den Bericht unter kontrollierten Bedingungen erneut aus. Ist die Population möglicherweise unvollständig, gleichen Sie sie mit Quelldatensätzen ab. Behauptet ein Prüfer, Ausnahmen untersucht zu haben, prüfen Sie Fallakten und verfolgen eine Stichprobe zu stützenden Belegen. Wird der Zugriffsentzug bestritten, vergleichen Sie Identitätsereignisse mit aktuellem Zustand und Ereignishistorie des Zielsystems.

Das Verfahren sollte verhältnismäßig sein. Die gesamte Prüfung erneut auszuführen ist unnötig, wenn ein verlässlicher Bericht und ein gezielter Nachtest die Frage beantworten. Eine mündliche Erklärung reicht vielleicht nicht, wenn es darum geht, ob eine Genehmigung stattfand. Dokumentieren Sie, weshalb das ausgewählte Verfahren für das Risiko relevante Nachweise erzeugt.

## Widersprüchliche Nachweise direkt behandeln

Widersprüche sind Anlass zur Untersuchung, nicht zum Mitteln von Datensätzen oder Verwerfen des unbequemen. Zeigt HR eine Beendigung am Montag, aber das Identitätsprotokoll den Zugriffsentzug erst am Donnerstag, bestimmen Sie die geltende Anforderung und prüfen, ob während der Lücke Zugriff stattfand. Steht in einem Ticket „abgeschlossen“, aber das System zeigt das Konto weiterhin als aktiv, untersuchen Sie, ob das Ticket zu früh geschlossen wurde oder die Anzeige veraltet ist.

Dokumentieren Sie Widerspruch und Auflösung. Prozessverantwortliche können weitere Nachweise liefern. Bewerten Sie Quelle und Konsistenz. Bleibt der Konflikt ungeklärt, berichten Sie die Einschränkung und ihre Auswirkung auf die Schlussfolgerung. Behaupten Sie nicht allein aufgrund der Managementaussage, die Kontrolle funktioniere normalerweise, dass sie bestanden wurde.

## Eine konkrete Nachweisanfrage formulieren

Die Prüfungsleitung kann eine gezielte Anfrage für die vierteljährliche Zugriffsprüfung senden:

1. Fordern Sie Prüfbericht, gespeicherte Parameter und Erstellungsdatum an.
2. Erheben Sie die Quellpopulation und gleichen Kennungen sowie Summen mit dem Identitätssystem ab.
3. Bestimmen Sie die prüfende Person und prüfen ihre Rolle im Zeitraum.
4. Wählen Sie abgeschlossene Datensätze und Ausnahmen nach der geplanten Methode aus.
5. Verfolgen Sie Ausnahmen bis zu Untersuchungsnotizen, Freigaben und Zugriffsänderungen.
6. Vergleichen Sie bei ausgewählten beendeten Konten Entzugsdaten mit Nachweisen des Zielsystems.
7. Halten Sie Quelle, Datum, Umwandlungen und ungelöste Differenzen im Arbeitspapier fest.

Die Anfrage ist spezifisch, weil jedes Element einen eigenen Teil der Schlussfolgerung stützt. Sie vermeidet auch die Anforderung nicht benötigter Beschäftigtendaten. Liegt ein Teil der Nachweise bei einem Anbieter, sollte das Team Zugriff und Umfang früh klären.

## Nachweise schützen und nutzbar halten

Nachweise haben wenig Wert, wenn Prüfende sie nicht verstehen oder den Test nicht nachvollziehen können. Verwenden Sie verständliche Dateinamen und Verweise, erklären Sie Abkürzungen und verknüpfen Sie Feststellungen mit Quelldatensätzen. Behalten Sie bei Screenshots relevanten Kontext. Bewahren Sie bei analysierten Exporten Datenwörterbücher und Felddefinitionen auf. Dokumentieren Sie Formeln und Filter. Entfernen Sie unnötige sensible Felder aus Arbeitskopien, sofern dies den Test nicht beeinträchtigt.

Verwechseln Sie Aufbewahrung nicht mit wahlloser Sammlung. Erheben Sie nur Material, das das definierte Ziel unterstützt. Schützen Sie es im genehmigten Repository und gewähren Sie nur nötigen Zugriff. Wenn Nachweise nicht mehr gebraucht werden, behandeln Sie sie gemäß Aufbewahrungs- und Löschvorgaben.

## Was dieses Lernziel prüft

Achten Sie darauf, ob Nachweise einem konkreten Kriterium entsprechen, an der Quelle verlässlich, für Zeitraum und Population vollständig und während der Verarbeitung geschützt sind. Ist ein Beleg schwach, wählen Sie ein Verfahren, das die Lücke behandelt. Bei widersprüchlichen Quellen untersuchen und dokumentieren Sie die Auflösung. Die Schlussfolgerung darf nicht stärker sein als ihre Nachweise.

:::exam-lens Fragen, was Nachweise belegen
Wählen Sie die Antwort, die für das Prüfungsziel benötigte Datensätze beschafft oder bestätigt, Vollständigkeit und Integrität prüft und Vertraulichkeit wahrt. Ein Screenshot oder Gespräch kann beitragen, beantwortet aber selten jede Kontrollfrage.
:::
