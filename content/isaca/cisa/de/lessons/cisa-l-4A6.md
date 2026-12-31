---
id: cisa-l-4A6
exam: cisa
lang: de
title: Verfügbarkeit messen und Servicekapazität planen
summary: Ein Online-Steuerdienst erreicht sein monatliches Verfügbarkeitsziel, wird aber an Abgabeterminen langsamer und hat
  keine getestete Alternative für eine regionale Abhängigkeit.
---
:::brief Arbeitssituation
Ein Online-Steuerdienst erreicht sein monatliches Verfügbarkeitsziel, wird aber an Abgabeterminen langsamer und hat keine getestete Alternative für eine regionale Abhängigkeit.
:::

## Verfügbarkeit ist ein Geschäftsergebnis

Verfügbarkeit bedeutet, dass ein Service bei Nutzerbedarf seine erforderliche Funktion ausführen kann. Eine Antwort des Servers auf Zustandsprüfung beweist nicht, dass Kunden Transaktionen abschließen können. Vor Bewertung bestimmt der Auditor Servicegrenze, Geschäftszeiten, kritische Funktionen und akzeptable Unterbrechung.

Der Steuerdienst erreicht Monatsziel, wird aber an Fristen langsam. Für regionale Abhängigkeit gibt es keine getestete Alternative. Die Prüfung klärt, ob Messwerte Nutzererlebnis abbilden, Kapazitätsplanung Spitzen voraussieht und Kontinuität Geschäftsanforderungen entspricht.

:::brief Portal erreichbar, Eingabe unmöglich
Überwachung meldet antwortende Webserver. Kunden erhalten Fehler, wenn die Datenbankwarteschlange wächst, Supporttickets nehmen zu. Die Verfügbarkeitskennzahl schließt Eingabefunktion aus. Die Organisation braucht End-to-End-Messung und zuständige Person für Verschlechterung vor Totalausfall.
:::

## Serviceziele und Messung definieren

Serviceziele spiegeln Geschäftsbedarf und Abhängigkeiten wider. Definieren Sie Ausfall, eingeschränkten Betrieb, Wartung und Wiederherstellung. Nennen Sie Messpunkt, Quelle, Zeitraum, Ausschlüsse und Verantwortliche. Kommen Ziele aus Service-Level-Vereinbarung, prüfen Sie, ob der Vertrag benötigtes Geschäftsergebnis misst.

Nutzen Sie, wo nötig, mehrere Indikatoren. Verfügbarkeit kann mit Transaktionserfolg, Antwortzeit, Warteschlangentiefe, Fehlerrate oder Wiederherstellungszeit wichtiger Funktion ergänzt werden. Ein Monatsdurchschnitt kann kurzen, schweren Ausfall zur Spitze verdecken. Unterteilen Sie nach Service, Region, Funktion oder Kundengruppe, wenn das Verständnis steigt.

Validieren Sie Messwerte. Verfolgen Sie Berichtswerte zu Überwachungsdaten, Vorfallsakten und Transaktionsnachweisen. Prüfen Sie genehmigte Wartungsausschlüsse und Erfassung teilweiser Fehler. Ein Dashboard darf nicht grün sein, wenn Service technisch erreichbar ist, aber Hauptfunktion versagt.

## Kapazität gegen Nachfrage prognostizieren

Kapazitätsmanagement stellt sicher, dass Systeme aktuelle und erwartete Nachfrage bewältigen. Prognosen berücksichtigen Transaktionswachstum, Saisonspitzen, neue Funktionen, Datenzuwachs, Abhängigkeiten und Ressourcenbegrenzungen. Durchschnittsauslastung genügt nicht. Wenige CPU-Prozente im Mittel können mit zu wenig Datenbankverbindungen bei Lastspitze einhergehen.

Prüfen Sie Durchsatz, Latenz, Speicher, Netz, Warteschlangen, Parallelität und Sättigungstrends. Bestimmen Sie messbare Beziehung zum Serviceziel. Schwellen und Eskalation stehen fest, bevor Kapazität erschöpft ist. Schwellen ohne Verantwortliche und Reaktion schützen den Service nicht.

Kapazitätsplanung umfasst Anbieterlizenzen und Abhängigkeiten. Cloud kann eine Komponente skalieren, während nachgelagerte Datenbank fix bleibt. Ein Betreiber kann Vertragsgrenze setzen. Identitätsanbieter begrenzt vielleicht Anmeldung. Bilden Sie Engpässe ab und testen erwartete sowie Spitzenlast.

| Frage | Bedeutung | Nachweise |
| --- | --- | --- |
| Welche Funktion muss verfügbar sein? | Definiert Serviceergebnis | Servicebeschreibung, Nutzerprozess |
| Wann ist Nachfrage am höchsten? | Zeigt Spitzen und Saison | Transaktionshistorie, Geschäftskalender |
| Wo liegt Engpass? | Findet limitierende Abhängigkeit | Leistungswerte, Warteschlange und Fehlerdaten |
| Was löst Handlung aus? | Ermöglicht frühe Reaktion | Schwellen, Alarme, Zuständige, Runbook |
| Was bei Region- oder Anbieterausfall? | Prüft Resilienzannahmen | Abhängigkeitskarte, Failoverübung |
| Erfüllte Wiederherstellung das Ziel? | Vergleicht Ergebnis mit Bedarf | Vorfallszeitlinie, Wiederherstellungsdaten |

## Redundanz von Resilienz unterscheiden

Redundanz bietet alternative Komponenten oder Wege, garantiert aber keine Wiederherstellung. Alternativen können Stromquelle, Region, Identitätsplattform, Konfigurationsfehler oder Netzanbieter teilen. Umschaltung kann Datenabweichung schaffen oder Kapazität übersteigen.

Der Auditor prüft Gestaltung und Testergebnisse. Bestimmt, was umgeschaltet wird, Auslöser, replizierte Daten und Rückschaltentscheidung. Testergebnisse nennen Umfang, Dauer, Fehler und Korrekturen. Zwei Regionen auf einem Diagramm beweisen nicht, dass eine allein gesamte Last tragen kann.

Manuelle Umgehungen können wichtigen Betrieb stützen, aber Aufzeichnungs- oder Datenschutzrisiken schaffen. Legen Sie Befugnis, zu erfassende Transaktionen und Abgleich nach Wiederherstellung fest.

## Vorfall- und Kapazitätsreaktion prüfen

Bei Serviceverschlechterung alarmiert Überwachung richtige Gruppe mit brauchbarer Diagnose. Vorfallverfahren definieren Schwere, Kommunikation, Eskalation, Wiederherstellung und Nachprüfung. Betrieb bewahrt Ereigniszeiten auf und untersucht Ursache. Wiederholte Vorfälle können Kapazität, Konfiguration oder Abhängigkeitssteuerung offenlegen.

Prüfen Sie, ob Vorfall nach Wiederherstellung oder erst nach Ursachenbehandlung geschlossen wird. Neustart kann Service kurzfristig wiederherstellen. Zuständige verfolgen Korrektur und bestätigen nötige Änderungen an Kapazität, Architektur oder Überwachung.

Planänderungen beeinflussen Kapazität, etwa neue Funktionen, Migration oder Anbieterwechsel. Projekte prognostizieren Nachfrage und testen Leistung vor Start. Verursacht Änderung einen Schub, braucht Serviceverantwortung Kapazitätsanpassung oder Startbegrenzung.

## Steuerfrist praktisch untersuchen

Der Auditor vergleicht Kundentransaktionen mit Portalzustandskennzahlen an Abgabetagen. Er prüft Antwortzeit, Warteschlange, Datenbankkapazität, Vorfalltickets und regionale Abhängigkeiten. Der Verfügbarkeitsbericht lässt fehlgeschlagene Eingaben aus, und alternative Region wurde nicht mit Produktionslast getestet.

Bericht benennt Kennzahllücke und ungetestete Wiederherstellungsannahme. Ein regionaler Ausfall wird nicht als sicher behauptet. Empfehlenswert sind Kennzahl erfolgreicher Eingaben, Schwellen mit Zuständigkeit und realistischer Failover-Test. Nachprüfung bestätigt Abdeckung der gesamten Transaktion.

## Anbieter- und Regionalannahmen bewerten

Wiederherstellungsoptionen werden mit Service und Abhängigkeiten abgeglichen. Prüfen Sie vertragliche Alternativkapazität, nutzbare Anmeldedaten und Daten am Alternativort sowie Personalverfügbarkeit. Plan nimmt vielleicht unabhängige Region an, obwohl Identität, DNS oder Netz gemeinsam sind. Testen und dokumentieren Sie Annahmen und Grenzen eines unvollständigen Tests.

## Was dieses Lernziel prüft

Achten Sie auf geschäftsbezogene Messung, validierte Leistungsdaten, Nachfrageprognose, überwachte Schwellen und getestete Kontinuitätsabhängigkeiten. Komponentenverfügbarkeit oder Redundanz allein belegt keine Serviceverfügbarkeit.

Für die Steuerfrist ist die Spitzenlast entscheidender als ein Jahresdurchschnitt. Wenn 4.000 zusätzliche Nutzer in zwei Stunden Anträge einreichen, muss die Prognose Datenbank, Identitätsdienst, Netzwerk und Support berücksichtigen. Prüfen Sie historische Spitzen, geplante Kampagnen und Belastungstests. Ein zweites Rechenzentrum schafft wenig Sicherheit, wenn beide Regionen dieselbe Identitätsplattform oder denselben Netzbetreiber benötigen. Fragen Sie, welche Kapazität unter einem Ausfallszenario verbleibt und wie lange ein Wechsel dauert. Serviceziele sollten festlegen, welche Kernfunktion zuerst verfügbar sein muss. So werden Investitionen an tatsächlicher Geschäftswirkung und nicht nur an Infrastrukturverfügbarkeit ausgerichtet.
Prüfen Sie neben der Spitzenlast auch die Wiederanlaufannahme. Ein System kann genug Kapazität besitzen, aber nach einem Ausfall erst nach manueller Freigabe durch den Anbieter erreichbar sein. Simulieren Sie anhand von Ablaufprotokollen, wie lange Erkennung, Entscheidung, Umschaltung und Nutzerprüfung dauern. Stimmen Sie den Endpunkt mit dem Geschäftseigentümer ab. Ein Infrastrukturdiagramm ersetzt diese Messung nicht. Dokumentieren Sie, welche Nachfrage während der Umschaltung bedient wird und welche Aufträge sicher warten können.
:::exam-lens Nutzerfunktion durch Abhängigkeiten messen
Wählen Sie die Handlung, die Geschäftsfunktion definiert, End-to-End-Messung validiert und Kapazität sowie Failover unter passenden Bedingungen testet. Verfügbarkeit betrifft Serviceergebnis, nicht Einzelkomponentenstatus.
:::
