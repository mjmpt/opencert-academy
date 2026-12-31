---
id: cisa-l-4A11
exam: cisa
lang: de
title: Datenbankverwaltung und Kontrollen prüfen
summary: Die Abrechnungsdatenbank gewährt breite Administratorrechte und erfasst Änderungen uneinheitlich. Monatsberichte
  weichen von Anwendungswerten ab und einheitlicher Abgleich fehlt.
---
:::brief Arbeitssituation
Die Abrechnungsdatenbank gewährt breite Administratorrechte und erfasst Änderungen uneinheitlich. Monatsberichte weichen gelegentlich von Anwendungswerten ab. Das Datenbankteam korrigiert Unterschiede manuell, kann aber keine einheitliche Abgleichspur zeigen.
:::

## Mit Service und Datenverantwortung beginnen

Datenbankmanagement umfasst Plattform, Datenstrukturen, Betrieb und Zuständige für zuverlässige, geschützte Informationen. Die Prüfung versteht zuerst Geschäftsservice und Datenbankabhängigkeiten. Ein gesunder Server kann unvollständige Anwendungsergebnisse, ausgelassene Stapeldatensätze oder undokumentierte Änderungen durch privilegierte Personen verbergen.

Bilden Sie Transaktion vom Nutzer durch Datenhaltung und zurück ab. Identifizieren Sie Anwendung, Datenbankmodul, Hosting, Schnittstellen, Stapeljobs, Berichtsexporte und Wiederherstellung. Bestimmen Sie Dateneigentümer, Genehmigende von Geschäftsregeln, Datenbankadministration und Bereitstellungsbefugte für Anwendungen. Aufgaben können Teams und Anbieter trennen. Dokumentieren Sie Überschneidungen und alleinige Rechte zum Anfordern, Genehmigen, Ausführen und Prüfen sensibler Änderungen.

Monatssummen weichen ab. Nehmen Sie Datenbank nicht automatisch als Ursache an. Verfolgen Sie Stichprobentransaktion durch Anwendungsprüfung, Commit, Schnittstelle und Bericht. Bestimmen Sie führendes System je Feld und erwarteten Abgleich. So entsteht prüfbares Kontrollziel statt allgemeiner Sorge um Datenbanksicherheit.

## Architektur und Konfigurations-Governance prüfen

Prüfen Sie Inventar, Klassifikation und Eigentümer von Instanzen und Schemas. Eine unbekannte Entwicklungskopie kann Produktionsdaten oder unsichere Konfiguration enthalten. Vergleichen Sie Inventar mit Cloud- und Infrastrukturaufzeichnungen, Anwendungsarchitektur und beobachteten Verbindungen. Fragen Sie nach Genehmigung neuer Datenbanken und Stilllegung alter Instanzen einschließlich Schutz und Aufbewahrung gespeicherter Informationen.

Konfigurations-Governance definiert genehmigte Versionen, Einstellungen, Erweiterungen, Netzexposition, Authentifizierung, Backup und Überwachung. Sichere Einstellung hängt von Modul, Geschäftsbedarf und Anbieteranleitung ab. Ein generisches Profil beweist keine Eignung. Prüfen Sie Produktionskonfiguration, vergleichen sie mit Basis und verfolgen Ausnahmen zu Risikoentscheidungen und Gegenkontrollen.

Änderungen an Schema, gespeicherten Verfahren, Indizes, Optionen oder Zugriffswegen beeinflussen Vertraulichkeit, Integrität, Verfügbarkeit und Anwendung. Prüfen Sie Antrag, Test, Genehmigung, Trennung von Produktionsausführung und Nachprüfung. Notfalländerungen brauchen Rückblick. Vergleichen Sie genehmigte Tickets mit bereitgestellten Datensätzen und Versionshistorie. Abschlussstatus beweist keine korrekte Zielbereitstellung.

## Privilegierten und Anwendungszugriff testen

Erstellen Sie Zugriffsbild aus Datenbankkonten, Verzeichnisgruppen, Serviceidentitäten, Anwendungsrollen und Administrationstools. Vergleichen Sie Rechte mit Aufgaben und Genehmigungen. Breite Administratorgruppen können unnötige Berechtigungen verstecken; Rollenname allein beschreibt effektiven Zugriff nicht. Prüfen Sie wirksame Berechtigungen und risikoreiche Aktivität.

Trennen Sie Anwendungszugriff von Datenbankadministration. Anwendungsidentität braucht vielleicht definierte Lese- und Änderungsrechte, aber keine Schemaverwaltung. Administratorrechte sind für Wartung nötig, müssen jedoch individueller Person zurechenbar und gesteuert sein. Prüfen Sie geteilte, verwaiste und Anbieteridentitäten, Zugangsdaten, Notfallkonten und Protokollierung privilegierter Sitzungen.

Berücksichtigen Sie den gesamten Ablauf von Antrag, Genehmigung, Einrichtung, periodischer Prüfung, Rollenwechsel, Austritt und Notfallzugriff. Vergleichen Sie Identitätsquellen mit Datenbankkonten und Gruppen. Verifizieren Sie Ausnahmeprüfungen und Zugriffsentzug in allen Systemen. Unterstützt technische Aufgabe keine individuelle Identität, suchen Sie Gegenmaßnahmen für Zuordnung und Überwachung statt nicht nachvollziehbares Konto hinzunehmen.

## Integrität, Transaktionen und Abgleich bewerten

Datenintegrität hängt von Anwendungsvalidierung, Beschränkungen, Transaktionssteuerung, genehmigten Änderungen und Abgleich zusammengehöriger Datensätze ab. Wählen Sie Stichproben normaler und wichtiger Verarbeitung. Verfolgen Sie Quelldokumente zu Anwendung und Datenbank. Prüfen Sie fehlgeschlagene, doppelte, umgekehrte und nur teilweise abgeschlossene Transaktionen. Ausnahmen benötigen Zuständige, Termine und Abschlussnachweise.

Vergleichen Sie für Abrechnungsabweichung Summen und Anzahlen an definierten Punkten. Bestimmen Sie, ob Bericht Momentaufnahme, Replikat oder verzögerter Export nutzt. Prüfen Sie verspätete Datensätze, Korrekturen, Rundung und Zeitgrenzen. Verfolgen Sie Unterschiede zu bekannter Regel, Schnittstellenfehler, manueller Anpassung oder ungeklärtem Verlust. Dokumentieren Sie Population und Kriterien für Reproduzierbarkeit.

Protokolle müssen Geschäftsfrage beantworten. Datenbanklog zeigt vielleicht Statement und Konto, aber Verbindung mit Anwendungsanfrage, genehmigter Änderung oder Transaktion kann fehlen. Prüfen Sie Zeitsynchronisation, Identitätszuordnung, Ereignisvollständigkeit, Zugriff und Aufbewahrung. Beschuldigen Sie keine Person, wenn nur geteilte technische Identität bekannt ist.

## Resilienz und Betrieb bewerten

Prüfen Sie Backup- und Wiederherstellungsverantwortung mit Serviceeigentümer. Bestimmen Sie Daten und Konfiguration für Wiederherstellung, Abhängigkeiten und Validierung des Services. Erfolgreicher Backupjob beweist keine nutzbare, konsistente Datenbankwiederherstellung. Prüfen Sie Wiederherstellungsübungen einschließlich Zugriff, Integritätsprüfung, Anwendungsvalidierung und Fehlernachverfolgung.

Verfügbarkeit hängt auch von Kapazität, Replikation, Wartung, Patching, Überwachung und Vorfallreaktion ab. Prüfen Sie Betriebsgrenzen und Untersuchung von Leistungsabfall. Replikat kann Kontinuität verbessern, aber auch Korruption oder unberechtigte Änderungen kopieren. Verstehen Sie Zweck und Wirksamkeitsnachweis jeder Resilienzmaßnahme.

Bewerten Sie Verfahren für direkte Datenkorrektur in Produktion. Manuelle Änderung kann nötig sein, braucht aber genehmigten Grund, begrenzten Umfang, unabhängige Prüfung, Vorher-Nachher-Nachweise und Abgleich nachgelagerter Daten. Wiederkehrende manuelle Korrekturen können Fehler in Prozess oder Anwendung zeigen.

## Belastbare Schlussfolgerung bilden

Kombinieren Sie Gestaltungs- und Betriebsnachweise. Gespräche erklären Zuständigkeit; Konfiguration und Zugriffslisten zeigen Zustand; Änderungsdatensätze zeigen Governance; Transaktionsstichproben testen Integrität und Wiederherstellungsergebnisse belegen Recovery. Bestätigen Sie wesentliche Aussagen aus mehreren Quellen. Behauptet Management monatliche Administratorprüfung, prüfen Sie Population, Ausnahmen und Maßnahmen.

Eine nützliche Feststellung nennt Zustand, Kriterien, belegte Ursache und Geschäftsfolge. Hier können breite Rechte und schwach verknüpfte Änderungen zu unberechtigten oder nicht erklärbaren Abrechnungsänderungen führen. Empfehlung behandelt Rollen, unabhängige Prüfung und Nachverfolgbarkeit. Unterscheiden Sie bestätigte Fehler von Kontrollschwächen, die Exposition schaffen.

Prüfen Sie, ob die Datenbank Rollen und Transaktionen für einen konkreten Geschäftsprozess unterstützt. Beispiel: Bei Änderung eines Kreditlimits muss klar sein, welche Anwendung die Änderung einreichte, welche Person oder Regel sie genehmigte, welcher Datensatz betroffen war und ob nachgelagerte Berichte den neuen Wert erhielten. Fehlt diese Verbindung, kann eine korrekte Datenbankprotokollierung dennoch keine vollständige Prüfung des Geschäftsereignisses ermöglichen.

Bei Wiederherstellung klären Sie, wer die Daten fachlich abnimmt und welche Abstimmungen erforderlich sind. Eine technische Prüfsumme kann zeigen, dass Dateiübertragung unverändert war, aber nicht, dass alle Buchungen vorhanden oder fachlich korrekt sind. Wählen Sie repräsentative Datensätze, gleichen Sie Summen und Abhängigkeiten ab und dokumentieren Sie offene Unterschiede, bevor Service als vollständig zurückgekehrt gilt.

Auch Anbieter- und Datenbankrollen sind gemeinsam zu untersuchen. Ein Anbieter kann Wartung benötigen, aber seine Kennung sollte zeitlich begrenzt, genehmigt und protokolliert sein. Prüfen Sie Notfallzugriff, geteilte Konten, Sitzungserfassung und Entfernung nach Vertragsende. Wird Anbieterdienst über Serviceidentität verbunden, bestätigen Sie Zweck, Rechte und Rotationsverantwortung. Vertragszusicherung allein belegt nicht, dass die aktuelle Konfiguration angemessene Grenzen einhält.

Bei privilegierten Änderungen prüfen Sie, ob unabhängige Überwachung auf Datenbankebene eingerichtet wurde. Eine Administratorin kann eine Zugriffsliste ändern oder Prüfprotokollierung beeinflussen; der Auditor bewertet daher getrennte Funktionen, unveränderbare Protokolle oder zeitnahe externe Auswertung. Ziehen Sie konkrete Änderungsereignisse heran und vergleichen Sie sie mit genehmigter Aufgabe und Ticket. Sind wichtige Änderungen nicht aufgezeichnet, benennen Sie begrenzte Zuordnung statt unbelegter Absicht.

:::exam-lens Datenlebenszyklus verfolgen
Bewerten Sie Eigentümerschaft, Konfiguration, Zugriff, Änderungssteuerung, Transaktionsintegrität, Betrieb und Wiederherstellung. Gute Nachweise verbinden Geschäftsereignis mit genehmigter Handlung und bestätigen vollständige, nutzbare Daten.
:::
