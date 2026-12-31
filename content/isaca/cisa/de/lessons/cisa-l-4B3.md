---
id: cisa-l-4B3
exam: cisa
lang: de
title: Backup, Speicherung und Wiederherstellung prüfen
summary: Das Backup-Dashboard einer Klinik meldet Erfolg, aber letzter Wiederherstellungstest bezog keine Anwendungsverantwortlichen
  ein und prüfte keine Suche nach Patientendaten.
---
:::brief Arbeitssituation
Das Backup-Dashboard einer Klinik meldet Erfolg. Beim letzten Wiederherstellungstest fehlten Anwendungsverantwortliche und niemand prüfte, ob Patientendatensätze durchsuchbar waren. Infrastruktur meldet gesunden Speicher, aber nutzbare Wiederherstellung klinischer Services ist unbelegt.
:::

## Mit Wiederherstellungsanforderungen beginnen

Backup- und Wiederherstellungskontrollen bewahren Informationen und unterstützen Recovery nach Verlust, Korruption, Fehler oder Unterbrechung. Beginnen Sie mit benötigten Daten und Services. Bestimmen Sie Eigentümer, Klassifikation, Abhängigkeiten, Aufbewahrung, Priorität und genehmigte Ziele. Erfolg eines Jobs ist nur im Verhältnis zum Ergebnis aussagekräftig.

Bilden Sie Daten über Produktionssysteme, Replikate, Backups, Archive, Endpunkte und Anbieter ab. Bestätigen Sie maßgebliche Kopien und Änderungsflüsse. Berücksichtigen Sie nötige Konfiguration, Verschlüsselungsschlüssel, Identität, Anwendungscode und Dokumentation. Ein Inventar nur von Datenbankdateien lässt vielleicht Wiederherstellungsbestandteile aus.

Klinik hat technischen Erfolg, aber keine Anwendungsvalidierung. Bestimmen Sie wichtige Patientendaten und Abläufe, tragbaren Wiederherstellungspunkt und nötige Wiederanlaufreihenfolge. Klinische Beschäftigte definieren „nutzbar“. Suchen, Historie prüfen und Teständerung sind vielleicht sichere Validierungsschritte.

## Backupgestaltung und Schutz bewerten

Prüfen Sie Ausrichtung von Häufigkeit und Abdeckung an Wiederherstellungspunkt und Datenänderung. Ermitteln Sie vollständige, inkrementelle oder andere Verfahren, konzentrieren sich aber auf Ergebnis statt Etikett. Prüfen Sie Zeitpläne, Umfang, Ausschlüsse, Fehler, Kapazität und Überwachung. Bestimmen Sie zeitnahe Bearbeitung durch Zuständige.

Bewerten Sie Schutz vor Löschung, unbefugter Änderung, Ransomware und Umweltvorfall. Prüfen Sie Trennung von Administration, Kennungen, Netz, Speicherort und Wiederherstellungswerkzeug. Backup unter kompromittierter Identität oder von Produktion leicht änderbar ist demselben Angriff ausgesetzt. Verifizieren Sie tatsächliche Rechte und Überwachung von Ausnahmen.

Verschlüsselung schützt vielleicht Vertraulichkeit, doch Wiederherstellung braucht gültige Schlüssel und Konfiguration. Prüfen Sie Schlüsselverantwortung, Recovery-Verfahren und Funktionstrennung. Verschlüsselung ersetzt keine Zugriffs-Governance. Eine geografisch getrennte Kopie kann weiterhin Anbieter, Konto, Steuerung oder Adminzugang teilen.

Aufbewahrung und Entsorgung folgen genehmigtem Bedarf. Längere Aufbewahrung ist nicht automatisch sicherer, sie vergrößert vielleicht Kosten und Exposition. Bestimmen Sie Kopien, Zweck, Zugriff und Löschverfahren. Rechtssperren und Vorfallsicherung brauchen Zuständige und dokumentierte Freigabe.

## Überwachung und Ausnahmebehandlung verifizieren

Ein Backup-Dashboard ist Betriebsanzeige, keine vollständige Prüfspur. Vergleichen Sie Status mit Jobprotokollen, Speicheraufzeichnungen, Alarmhistorie und Stichproben geschützter Daten. Prüfen Sie Erkennung fehlender Dateien, Teillauf, ungewöhnlich geringes Volumen, verspätete Jobs und Kapazitätsprobleme. Klären Sie gültig leeres Backup gegenüber Sammelfehler.

Verfolgen Sie Ausnahme von Erkennung bis Lösung. Fehlgeschlagener Job braucht Zuständigkeit, Priorität, Umgehung und Abschlussnachweis. Wiederholte Fehler weisen vielleicht auf Gestaltungsproblem statt Einzelfälle. Prüfen Sie Sichtbarkeit ungelöster Lücken für Geschäftsverantwortliche und Entscheidungsträger.

Verfolgen Sie Stichprobe wichtiger Daten durch Quelle, Backupauswahl, Abschluss, Repository, Aufbewahrung und Recovery. Bestätigen Sie System- und Zeitbezug. Behauptete Unveränderbarkeit prüfen Sie durch Konfiguration oder unabhängigen Nachweis statt Produktbeschreibung.

## Wiederherstellung statt nur Backup-Erstellung testen

Ein Wiederherstellungstest definiert Ziel, Umfang, Daten, Umgebung, Abhängigkeiten, Ergebnis, Beteiligte und Kriterien. Je Risiko wird Datei, Datenbank, Anwendung oder Service getestet. Lesbare Backupkennung beweist weniger als Wiederherstellung samt Integritäts- und Geschäftsprüfung.

Beobachten Sie Vollständigkeit, Konsistenz und genehmigten Wiederherstellungspunkt. Prüfen Sie Zeit, Anzahl, Prüfsummen, Anwendungsfunktion, Zugriff und Schnittstellen. Beziehen Sie realistische Abhängigkeiten mit Schutz der Produktion ein. Grenzen wie fehlender Drittservice oder vereinfachte Testdaten werden dokumentiert.

Verfahren müssen für ausführende Personen nutzbar sein. Prüfen Sie Runbooks, Kontakte, Zugang, Reihenfolge und Eskalation. Technisch korrektes Verfahren scheitert vielleicht bei nicht verfügbarem Schlüsselpersonal oder Zugriff, der vom wiederherzustellenden System abhängt. Übungen erfassen solche Lücken und erzeugen Maßnahmen.

| Nachweis | Belegt | Weiterer Test |
| --- | --- | --- |
| Jobabschluss | Konfigurierter Job meldete Fertigstellung | Erfasste er erwartete Quelle und Periode? |
| Repositoryinventar | Backupobjekte scheinen vorhanden | Können Berechtigte sie unabhängig abrufen? |
| Wiederherstellungsprotokoll | Recovery-Vorgang lief | Validierten Eigentümer oder Anwendung Daten? |
| Übungsbericht | Geplanter Test fand statt | Wurden Grenzen und Maßnahmen verfolgt? |
| Aufbewahrungseinstellungen | Frist ist konfiguriert | Sind Kopien geschützt, abgelaufen und entsorgt? |

## Speicherabhängigkeiten und Lebenszyklus bewerten

Speichermanagement umfasst Kapazität, Integrität, Verfügbarkeit, Zugriff, Standort, Lebenszyklus und Anbieterabhängigkeit. Wachstumsprognosen berücksichtigen Produktionsdaten und Kopien. Prüfen Sie rechtzeitige Kapazitätswarnung und Folgen eines Ausfalls für Sammlung oder Recovery.

Bei Cloud- oder ausgelagertem Speicher bestimmen Sie Servicegrenze, Kundenverantwortung, Export, Zugriffsbelege und Wiederherstellungsunterstützung. Vertrag oder Assurance-Bericht belegt nicht zwingend nutzbaren Datenabruf durch Klinik. Prüfen Sie Portabilität, Kennungen, Netzkapazität und Anbieterwerkzeuge.

Bei Wechseldatenträgern bewerten Sie Kennzeichnung, Verfolgung, Schutz, Transport, Speicherung, Wiederverwendung und Vernichtung. Beweiskette kann für sensible oder forensische Daten wichtig sein. Bestätigen Sie physische und logische Schutzmaßnahmen im echten Ablauf.

## Schlussfolgerung zur Klinik bilden

Vergleichen Sie genehmigte Ziele mit Abdeckung, Schutz, Überwachung, Wiederherstellungsnachweisen und Geschäftsvalidierung. Test ist unvollständig, weil keine klinische Zuständigkeit Nutzbarkeit bestätigt. Das beweist kein unbrauchbares Backup, lässt aber wesentliche Assurance-Lücke.

Empfehlen Sie risikobasierte Wiederherstellungsübung mit klinischen und Anwendungsverantwortlichen, klaren Kriterien, Abhängigkeiten und Maßnahmen. Prüfen Sie Fehlerstichproben und Sichtbarkeit ungelöster Lücken. Nachprüfung untersucht späteres Ergebnis und bestätigt Servicefunktion, nicht bloßen Datenkopiervorgang.

Ein konkreter Testplan für die Klinik könnte ein anonymisiertes Patientenkonto aus einer festgelegten Sicherung wiederherstellen. Der Datenverantwortliche prüft, ob Kernfelder, Historie und Suchfunktion verfügbar sind. Der Anwendungseigentümer testet Anmeldung, Schnittstellen und eine kontrollierte Teständerung. Das Team protokolliert den Wiederherstellungszeitpunkt, die Dauer, fehlende Datensätze und erforderliche Schlüssel. Falls ein externer Dienst im Übungssystem nicht erreichbar ist, wird der eingeschränkte Umfang festgehalten und separat bewertet. Die Übung endet erst mit zugewiesenen Maßnahmen, etwa einer geänderten Sicherungsfrequenz oder einem getesteten Runbook. Ein grüner Jobstatus allein schließt die Lücke nicht.
Für den Umfang lässt sich eine risikobasierte Auswahl begründen: ein einzelner Datensatz eignet sich für eine Wiederherstellungsprobe, belegt aber keine Wiederherstellung des gesamten klinischen Dienstes. Planen Sie zusätzlich einen Anwendungstest mit repräsentativer Datenmenge und den nötigen Identitäts- und Netzabhängigkeiten. Vereinbaren Sie vorher, welche Prüfungen in einer nicht produktiven Umgebung sicher möglich sind und wer den Erfolg bestätigt. Wenn der Test länger als das genehmigte Wiederherstellungsziel dauert, erfassen Sie den Unterschied und seine Ursache. Ein fehlender Schlüssel, ein langsamer Export oder ein nicht verfügbares Teammitglied ist jeweils eine konkrete Abweichung, für die ein Eigentümer und ein Folgetermin festgelegt werden.
:::exam-lens Kopie durch Recovery verfolgen
Bewerten Sie Umfang, Häufigkeit, Schutz, Überwachung, Aufbewahrung, Wiederherstellung und Geschäftsvalidierung. Backupstatus ist nur ein Nachweis, dass Informationen sicher wiederherstellbar sind.
:::
