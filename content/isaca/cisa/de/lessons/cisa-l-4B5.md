---
id: cisa-l-4B5
exam: cisa
lang: de
title: Disaster-Recovery-Plan bewerten
summary: Hostausfall löst Recovery-Runbook aus, doch Kennungen hängen vom nicht verfügbaren Identitätsservice ab. Alternative
  Zugriffswege wurden nie geübt.
---
:::brief Arbeitssituation
Ein Hostingausfall löst Wiederherstellung aus. Recovery-Kennungen hängen vom nicht verfügbaren Identitätsservice ab. Niemand hat alternativen Zugriff geübt. Vorfallsleitung muss entscheiden, ob sie wartet, Notfallzugang verwendet oder zuerst einen anderen Service wiederherstellt.
:::

## Wiederherstellungsumfang definieren

Disaster Recovery Plan (DRP) organisiert Wiederherstellung von Informationssystemen und unterstützenden Fähigkeiten nach Störung. Er folgt Geschäftsprioritäten, genehmigten Zielen, Abhängigkeiten und verfügbaren Strategien. Der Plan verspricht keine sofortige Rückkehr aller Services. Er beschreibt Rollen, Reihenfolge, Verfahren, Kommunikation und Validierung für abgedeckte Bedingungen.

Identifizieren Sie Systeme, Einrichtungen, Daten, Anbieter und Betriebsteams im Umfang. Ordnen Sie jedem Service unterstützte Geschäftsaktivitäten zu. Bestätigen Sie Abdeckung von Infrastruktur, Anwendungen, Identität, Netz, Sicherheitstools, Daten und Drittkomponenten. Technisch detailliertes Runbook kann wichtige Abhängigkeit wie privilegierten Zugriff, Lizenz, DNS oder externe Kommunikation auslassen.

Beim Hostausfall hängt Recovery selbst vom Identitätsdienst ab. Der Auditor prüft Notzugang auf Gestaltung, Schutz, Verfügbarkeit und Test. Verfahren, das bei Ausfall normaler Authentifizierung normale Anmeldung voraussetzt, hat zirkuläre Abhängigkeit.

## Wiederherstellungsbefugnis und Reihenfolge prüfen

Pläne definieren Ausrufung eines Notfalls, Koordination, wesentliche Entscheidungen und Vertretung. Identifizieren Sie Ersatzpersonen und Kontakte. Prüfen Sie Befugnis zur Aktivierung einer Umgebung, Akzeptanz eingeschränkten Betriebs, Anbieteranruf und Rückkehr zum Normalbetrieb.

Reihenfolge folgt Geschäftsimpact und Technikabhängigkeit. Manche Basisdienste müssen vor Anwendungen laufen, doch Reihenfolge wird begründet. Prüfen Sie Kenntnis der Schritte, Voraussetzungen und Koordination paralleler Arbeit. Widersprüchliche Runbooks können unsichere Wiederherstellung inkonsistenter Daten erzeugen.

Der Plan legt Status und Eskalation fest. Entscheidungsträger brauchen Services, Ziellücken, Ressourcenprobleme und Wahlmöglichkeiten. Status trennt bestätigte Fakten von Schätzungen. Infrastrukturdashboard ohne Geschäftsvalidierung kann verfrühte Wiederherstellungsmeldung auslösen.

Verfolgen Sie einen Service von der technischen Bereitschaft bis zur geschäftlichen Abnahme. Ein Server kann erreichbar sein, obwohl Anmeldung, Schnittstellen oder wichtige Transaktionen noch scheitern. Statusbericht sollte zeigen, was erfolgreich getestet wurde, wer es bestätigt hat und welche Einschränkungen verbleiben. Fragen Sie außerdem, wie ein Team eine blockierte Voraussetzung meldet, statt stillschweigend mit einem nicht genehmigten Schritt fortzufahren.

## Alternative Fähigkeit und Zugriff bewerten

Prüfen Sie Strategie wichtiger Komponenten. Alternative kann separater Ort, Cloudregion, Anbieter oder Wiederaufbau sein. Bestimmen Sie Kapazität, Konfiguration, Personalzugriff, Netzwege, Daten und Anbietersupport. Bestätigen Sie Unabhängigkeit vom betrachteten Ausfall unter Kosten- und Pflegegrenzen.

Notfallkonten und Recovery-Kennungen sind besonders wichtig. Prüfen Sie Erstellung, Verwahrung, Genehmigung, Überwachung, Rotation und Nachprüfung. Berechtigte Response muss Geheimnisse bei Ausfall normaler Services erhalten, sie dürfen aber nicht allgemein offen liegen oder nur im geschützten System gespeichert sein. Recoveryweg muss Zurechenbarkeit und Belege erhalten.

Berücksichtigen Sie Schlüssel, Zertifikate, Konfigurationsbackups, Buildartefakte, Lizenzen und Endpunktwerkzeuge. Ein wiederhergestellter Server kann bei abgelaufenem Zertifikat oder fehlender Route unbrauchbar bleiben. Inventarisieren Sie Recoveryvoraussetzungen und testen Zugriff von Ausweichumgebung.

Notzugang sollte eng begrenzt und dennoch realistisch erreichbar sein. Eine versiegelte Kennung im Tresor hilft wenig, wenn der Tresor nur über das ausgefallene Netz erreichbar ist oder die einzige berechtigte Person nicht erreichbar ist. Prüfen Sie zwei voneinander unabhängige Abrufwege, Freigabe durch geeignete Rollen, Aufzeichnung der Nutzung und unverzügliche Rotation nach Verwendung. Die Prüfung sollte keine Geheimnisse offenlegen. Sie kann stattdessen den kontrollierten Ablauf beobachten und Protokolle mit dem genehmigten Ereignis abgleichen.

## Verfahren und Daten validieren

Verfahren sind genau, geordnet und ausführbar. Prüfen Sie relevante Schritte unter kontrollierten Bedingungen. Runbook nennt Eingaben, erwartete Ergebnisse, Fehlerpfade, Entscheidungsstellen und Rücksetzung. Veraltete Kopie kann nach Architekturänderung scheitern.

Datenwiederherstellung definiert Punkt und Integritätsprüfung. Klären Sie Schutz guter Daten, Transaktionsabgleich und Koordination abhängiger Systeme. Replikat ist vielleicht aktuell, enthält aber Korruption. Backup kann gültig sein, braucht jedoch langen Transfer. Management versteht Zielkonflikte je Szenario.

Wiederherstellung umfasst End-to-End-Test. Bestätigen Sie Start, Identität, Integration, Datenkonsistenz, aktive Überwachung und prioritäre Transaktionen. Nutzen Sie sichere Testdaten, die Kunden nicht beeinträchtigen. Bestimmen Sie Abnahmeverantwortung und Nachweise.

Unterscheiden Sie technische Integrität von fachlicher Vollständigkeit. Prüfsummen können zeigen, dass übertragene Dateien unverändert sind, aber nicht, dass die richtigen Buchungen am richtigen Tag vorhanden sind. Ein Prozessverantwortlicher kann einen repräsentativen Vorgang vom Eingang bis zur Bestätigung verfolgen und auf doppelte oder fehlende Schritte achten. Dokumentieren Sie Testumfang, erwartetes Ergebnis, beobachtete Abweichung und die Person, die die Wiederaufnahme genehmigt.

## DRP üben und pflegen

Übungen prüfen Planziele und Annahmen. Komponentenwiederherstellung, Failover und koordiniertes Szenario decken verschiedene Schwächen auf. Prüfen Sie Umfang, Beteiligte, Grenzen, Dauer, Probleme und Korrekturen. Ist Live-Failover zu riskant, prüft Tischübung Befugnis und Abhängigkeit, ihre Grenzen müssen klar sein.

Im Szenario simuliert eine Übung Ausfall des Identitätsanbieters und prüft kontrollierten Notzugriff. Sie verifiziert Überwachung und Zugriffsdaten und testet Wiederherstellungsfolge. Existenz versiegelter Kennung beweist nicht ihre Abrufbarkeit und Nutzung unter Druck.

Aktualisieren Sie Pläne nach Tests, Vorfällen und wesentlichen Änderungen. Prüfen Sie Eigentümer, Termin, Version, Verteilung und Entfernung veralteter Kopien. Anbieterwechsel bei Recoveryverantwortung oder Regionmigration verlangt Aktualisierung. Feststellungen brauchen Zuständige, Termine und Abschlussnachweise.

Bewerten Sie die Aussagekraft des Übungsformats. Eine Tischübung kann zeigen, dass Zuständigkeiten unklar sind, testet aber keinen tatsächlichen Datentransfer. Ein technischer Wiederherstellungstest kann Kopien und Startschritte prüfen, bildet aber möglicherweise kein Kundenaufkommen ab. Die Organisation sollte Lücken zwischen Übungen erkennen und entscheiden, ob ein ergänzender Test erforderlich ist. Wiederkehrende Feststellungen sollten eskaliert werden, wenn frühere Maßnahmen nicht umgesetzt wurden oder die getestete Annahme weiterhin falsch ist.

| Wiederherstellungsnachweis | Prüfungsfokus | Zu beachtende Grenze |
| --- | --- | --- |
| Runbook | Schritte, Voraussetzungen, Eigentümer | Aktuelles Dokument kann ungeprüft sein |
| Failoverprotokoll | Alternative funktionierte | Geschäftsvalidierung fehlt vielleicht |
| Wiederherstellung | Daten wurden geladen | Abhängige Services sind nicht belegt |
| Notzugriffsprüfung | Kennungen sind gesteuert | Verfügbarkeit bei Ausfall ist nicht bewiesen |
| Übungsmaßnahmen | Lücken wurden zugewiesen | Abschluss braucht Wirksamkeitsnachweis |

## Wiederherstellbarkeit beurteilen

Kombinieren Sie Plan, Beobachtung, Techniknachweise, Übung, Anbieterinformation und Geschäftsvalidierung. Bestätigen Sie Architekturanpassung und genehmigte Ziele. Berichten Sie unbelegte Annahmen, Abhängigkeiten und ungetestete Fähigkeiten genau. Ein erfolgreicher Infrastrukturtest allein beweist keine DR-Wirksamkeit.

Bei Hostausfall löst Management Identitätsabhängigkeit und zeigt alternativen Zugang. Es validiert Wiederherstellung in erforderlicher Reihenfolge und bewahrt Nachweise zu Notzugriff. Empfehlung kann unabhängige Kennungen, kontrollierte Zugriffsverfahren und Übung der Wiederherstellung sowie Geschäftsfunktion verlangen.

Formulieren Sie eine Empfehlung so, dass Verantwortliche Umfang und Abschluss verstehen. Zum Beispiel soll der Serviceeigentümer gemeinsam mit Identitätsbetrieb und Sicherheitsfunktion einen vom primären Identitätsanbieter unabhängigen Abrufweg genehmigen, Überwachung und Rotation dokumentieren und ihn in einer Übung mit simuliertem Ausfall nachweisen. Der Abschluss verlangt Protokoll des Zugriffs, Bestätigung der prioritären Geschäftstransaktion und Nachweis, dass Notberechtigungen anschließend überprüft wurden.

## Rückkehr zum Normalbetrieb steuern

Pläne erklären Entscheidung zur sicheren Rückkehr in Primärumgebung anhand Ursachenbehebung, Datenabgleich, Sicherheitsprüfung, Kapazität, Überwachung und Geschäftsabnahme. Zu frühes Umschalten bringt Fehler zurück oder verteilt Transaktionen. Zu langer Alternativbetrieb erschöpft Kapazität oder schafft Lizenz- und Supportprobleme.

Prüfen Sie Änderungen während Alternativbetrieb. Bestimmen Sie maßgebliche Kopie, Transaktionsstichtag, Abgleichverantwortung und Konfliktlösung. Wählen Sie Übung oder Vorfall mit eingeschränktem Betrieb. Bestätigen Sie Genehmigung, Validierung und verbleibende Risiken im Plan.

Die Rückkehr kann schwieriger sein als das Failover. Wenn beide Umgebungen zeitweise Änderungen annehmen, muss geklärt sein, welche Aufzeichnungen maßgeblich sind und wie Konflikte behandelt werden. Prüfen Sie Schutz gegen Split-Brain-Verarbeitung, die Reihenfolge der Umschaltung und die Kommunikationsfreigabe. Bei der Stichprobe sollten Zeitstempel, abgeglichene Transaktionen, ausstehende Konflikte und die Genehmigung sichtbar sein. Ein Plan, der nur das Einschalten der Primärumgebung beschreibt, deckt diese Geschäftsrisiken nicht ab.

:::exam-lens Wiederherstellungspfad durch Störung testen
Bewerten Sie Umfang, Befugnis, Reihenfolge, Alternative, Abhängigkeiten, Zugriff, Datenintegrität, Validierung und Übungsnachverfolgung. Plan muss bei Ausfall gewöhnlicher Services benutzbar bleiben.
:::
