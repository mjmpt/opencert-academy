---
id: cism-l-1.b2
exam: cism
lang: de
title: Sicherheitsentscheidungen an Unternehmensarchitektur ausrichten
summary: Nutzen Sie Geschäftsfähigkeiten, Abhängigkeiten und Vertrauensgrenzen für Sicherheitsarchitektur im Wandel.
---
## Lesen Sie Architektur als Geschäftslandkarte

Unternehmensarchitektur zeigt, wie Fähigkeiten, Informationen, Anwendungen und Technik zusammenwirken. Sicherheitsarchitektur muss sich daran ausrichten. Sie beschreibt, wie Fähigkeiten und Informationen über unterstützende Systeme geschützt werden. Ein getrenntes Sicherheitsdesign übersieht Abhängigkeiten, verdoppelt Kontrollen oder blockiert nötige Abläufe.

Der Fulfillmentdienst des Händlers ist mehr als eine Cloudanwendung. Er hängt von Identität, Zahlung, Lieferanten, Lagerverbindung, Bestand und Kundenkommunikation ab. Sicherheit muss verstehen, welche Fähigkeit von welcher Komponente abhängt und welche Folgen ein Ausfall hat. Architektur beginnt beim Dienstziel und seinen Abhängigkeiten, nicht beim Produktbild.

Fachverantwortliche beschreiben kritische Abläufe und akzeptable Unterbrechung. Systemverantwortliche benennen Informationen, Vertrauensbeziehungen sowie vor- und nachgelagerte Dienste. Technik erklärt, wo Identität geprüft und Daten kopiert werden und was beim Ausfall einer Abhängigkeit passiert. Zusammen entsteht eine Landkarte. Ohne diese Perspektiven prüfen Sicherheitsteams nur leicht sichtbare Komponenten.

## Verknüpfen Sie Fähigkeiten mit Systemen und Daten

Beginnen Sie mit notwendigen Fähigkeiten: Bestellung, Zahlungsprüfung, Lagerbestand und Kundenbenachrichtigung. Ordnen Sie ihnen Prozesse, Personen, Anwendungen, Daten und Infrastruktur zu. Markieren Sie externe Dienste und manuelle Alternativen. Sie müssen nicht jedes technische Detail erfassen, sondern kritische Wege und betroffene Sicherheitsentscheidungen.

Für jeden wichtigen Fluss bestimmen Sie, welche Informationen eine Grenze überschreiten, warum sie gebraucht werden, wer sie sehen darf und wie der Empfänger geprüft wird. Ein Zahlungsereignis geht etwa vom Bestelldienst an einen Zahlungsanbieter und dann an Abstimmungssysteme. Jeder Übergang braucht Zweck und Zuständigkeit. „Zahlungsintegration“ allein reicht nicht für Prüfung von Zugang, Integrität oder Fehlerverhalten.

Verwenden Sie einheitliche Namen. Ein Diagramm unterscheidet Produktion von Test, Kundendaten von Betriebsprotokollen und interne Dienste von Anbieterendpunkten. Bedeutet ein Begriff in Teams Unterschiedliches, täuscht die Darstellung. Jede Sicht hat Verantwortliche und Datum. Architektur ist ein Arbeitsmodell, das sich verändert.

## Erkennen Sie Vertrauensgrenzen und Kontrollrollen

Eine Vertrauensgrenze ist eine Stelle, an der Annahmen zu Identität, Kontrolle oder Verantwortung wechseln. Beispiele sind öffentliche API, Lieferantenverbindung, getrennte Administration oder Übergabe an einen Anbieter. Das Design muss zeigen, was an jeder Grenze zu prüfen ist. Ein Netzwerkstandort beweist keine Berechtigung.

Lagergeräte können eingeschränkte Funktionen haben und doch an den Auftragsdienst angebunden sein. Die Lieferanten-API liegt womöglich außerhalb direkter Kontrolle. Zahlungsereignisse beeinflussen Fulfillment. Die Architektur nennt Benutzer- und Dienstidentitäten, erlaubte Daten, Anmeldung, Integritätsprüfung, Überwachung und Fehlerbehandlung. Kontrollen hängen von Risiko und Umgebung ab, die Entscheidung ist aber explizit.

Verantwortungsgrenzen sind ebenso wichtig wie technische. Anbieter betreibt Infrastruktur, der Händler verwaltet Identitäten und Anwendungszugriff. Lieferant schützt Endpunkt, der Händler steuert übermittelte Daten. Gemeinsame Verantwortung muss sich auf Dienst und Vertrag beziehen. Allgemeine Anbietertexte sagen nicht, wer bei Kontrollausfall handelt.

Eine Architekturprüfung fragt, was geschieht, wenn eine Komponente ausfällt oder kompromittiert ist. Kann Fulfillment weiterarbeiten? Gibt es manuellen Ablauf? Führt die Wiederholung eines Ereignisses zu Doppelbestellungen? Wer bemerkt eine verzögerte Lieferantenantwort? Wer genehmigt einen Notfallweg? Diese Fragen verbinden Sicherheit, Verfügbarkeit und Geschäftsprozess.

| Frage | Architekturhinweis | Nachweis |
| --- | --- | --- |
| Welche Fähigkeit hängt ab? | Zeigt Geschäftsauswirkung | Dienstkarte und Eigentümer |
| Welche Information fließt? | Zeigt Schutzbedarf | Datenfluss und Klassifizierung |
| Wo ändert sich Vertrauen? | Zeigt Prüfbedarf | Grenze und Authentisierung |
| Wer betreibt Kontrolle? | Zeigt Verantwortungsübergang | Vertrag und Zuständigkeitskarte |
| Was passiert bei Fehler? | Zeigt Resilienz und Ausweichrisiko | Szenario und Wiederherstellung |

## Vergleichen Sie Ist- und Zielzustand

Bei Migration entsteht erst ein Istbild, dann Ziel und Übergangsweg. Ein Zielbild allein verbirgt Übergangsrisiken. Alt und neu können parallel laufen, Daten in Zwischenumgebungen kopiert oder Verbindungen zeitweise zugelassen werden.

Für jede Stufe erfassen Sie Datenbewegung, Zugriff, Protokollierung, Rücknahme und Ausnahmeverantwortliche. Legen Sie Ablaufzeit temporärer Wege fest. Ist Zielarchitektur vor Start nicht erreichbar, dokumentieren Sie Lücke und Optionen. Eine Ausnahme nennt Eigentümer, Begründung, Schutz und Prüfauslöser. Sie darf nicht unbemerkt Teil der Dauerarchitektur werden.

Bewerten Sie Optionen anhand Geschäftsziel und Grenzen. Zentralisierung kann Konsistenz verbessern, aber einen Konzentrationspunkt schaffen. Regionaler Dienst kann Latenz oder Standortpflicht lösen, aber Kontrollen uneinheitlich machen. Lieferantenintegration senkt interne Arbeit und erhöht Abhängigkeit. Sicherheit legt Zielkonflikte der entscheidenden Stelle vor, statt eine Architektur immer für richtig zu erklären.

## Nutzen Sie Architektur zur Kontrollauswahl

Architektur zeigt, wo Kontrollen die richtige Grenze schützen. Identität gehört an relevante Zugriffswege, Datenschutz folgt Information in Speicherung und Übertragung, Überwachung deckt kritische Aktionen und Abhängigkeiten ab, Resilienz folgt Ausfall- und Wiederherstellungswegen. Wählen Sie keine Katalogkontrolle, ohne zu prüfen, ob sie das Risiko trifft.

Verfolgen Sie einen Auftrag von Eingabe über Zahlungsbestätigung und Lager bis zur Kundenmeldung. Fragen Sie an jedem Schritt, was verändert, offengelegt, verzögert oder fehlgeleitet werden kann. Wer kann Administration ändern? Sind Lieferantenereignisse authentisiert? Erzeugen doppelte oder verspätete Ereignisse fehlerhafte Bestellungen? Dokumentieren Sie Design und Zuständigkeit. So wird Geschäftslogikrisiko sichtbar, das ein Netzwerkbild verfehlt.

Sicherheitsarchitektur muss auch Unternehmensstandards beachten. Nutzen Sie genehmigte Muster, wenn sie passen. Macht neue Anforderung ein Muster ungeeignet, begründen Sie die Ausnahme und leiten sie an zuständige Stelle. Wiederverwendung bedeutet nicht, Kontrollen ohne Prüfung neuer Daten, Nutzer, Abhängigkeiten und Bedrohungen zu kopieren.

## Steuern Sie Architekturänderungen fortlaufend

Große Änderungen lösen Prüfung aus, bevor sie schwer umkehrbar sind. Auslöser können neue Fähigkeit, Übernahme, Anbieterwechsel, Datenkategorie, relevante Bedrohung oder Rechtspflicht sein. Definieren Sie Initiator und benötigte Informationen. Verknüpfen Sie Architekturentscheidungen mit Risiko und Investition.

Nach Start vergleichen Sie Dienst und genehmigte Sicht. Prüfen Sie Identitäten, Integrationen, Datenziele und Protokollierung. Ist Produktion anders, klären Sie Genehmigung, Versehen oder falsche Annahme. Bei akzeptierter Änderung aktualisieren Sie Diagramm und Kontrollnachweise. Veraltete Architektur erschwert Vorfall und Planung.

Im Vorfall zeigt die Karte betroffene Dienste, externe Parteien und Wiederherstellungsabhängigkeiten. Deshalb braucht es eine knappe, zutreffende Arbeitsansicht und kein Diagramm nur für Projektfreigabe. Verantwortliche nutzen es für Änderung und Störung.

## Wenden Sie die Prüfungsperspektive an

Bei neuer Technik oder Migration identifizieren Sie Fähigkeit, Datenfluss, Identitätsweg, Vertrauensgrenze und externe Abhängigkeit. Prüfen Sie dann Ausrichtung der Sicherheitsarchitektur und Betriebsfähigkeit der Kontrollen. Ein Blockdiagramm oder Anbietermerkmal reicht nicht.

Widerspricht Architektur dem Geschäftsbedarf, klären Sie das Ergebnis und legen Optionen mit Risiko und Betriebswirkung vor. Ändert sich das Design nach Freigabe, prüfen Sie Annahmen und Zuständigkeit neu. Eine nachvollziehbare Entscheidung muss Fachbereiche und Betrieb verwenden können.

:::brief Architekturprüfung
Der Händler ergänzt eine Dienstkarte für Auftrag, Zahlung, Lager und Lieferant. Jede Grenze erhält Verantwortliche und Nachweis. Die Migration enthält temporäre Wege, Rücknahmebedingungen und Prüftermine. Das Freigabegremium erkennt, welche Ergebnisse von welcher Sicherheitsentscheidung abhängen.
:::

Ein Architekturreview kann außerdem eine Annahmenliste führen. Wenn das Projekt etwa davon ausgeht, dass ein Lieferant Ereignisse innerhalb einer bestimmten Zeit sendet, benennt die Liste Quelle, Eigentümer und Prüfung dieser Aussage. Ändert sich Vertrag oder Schnittstelle, erhält die zuständige Person einen Auslöser zur Neubewertung. So wird eine stille Änderung nicht erst im Ausfall sichtbar.

Die Landkarte soll für Betrieb und Vorfallteams auffindbar sein. Kennzeichnen Sie vertrauliche Details und erlaubte Empfänger. Eine zu breite Verteilung kann Angriffswege offenlegen, eine unzugängliche Darstellung hilft im Notfall nicht. Legen Sie eine kurze Betriebssicht und eine detaillierte, beschränkte Sicht ab. Verantwortliche prüfen Aktualität nach Releases und Lieferantenwechsel.

Genehmigte Abweichungen werden mit einem Prüftermin und messbarem Abschlusskriterium verbunden.

Ein Verantwortlicher prüft den Abschluss und aktualisiert die freigegebene Architektursicht.

Die verantwortliche Person bestätigt, dass die beschlossene Architektur im Betrieb noch gilt.
