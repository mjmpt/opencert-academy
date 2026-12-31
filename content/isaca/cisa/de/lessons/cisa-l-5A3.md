---
id: cisa-l-5A3
exam: cisa
lang: de
title: Identitäts- und Zugriffsmanagement prüfen
summary: Beschäftigte wechseln aus Finanzrolle und behalten alte Zahlungsrechte. Geteiltes Integrationskonto hat weder Eigentümer
  noch Prüfverlauf.
---
:::brief Arbeitssituation
Beschäftigte wechseln aus Finanzrolle in Berichtsfunktion und behalten alte Zahlungsrechte. Geteiltes Integrationskonto hat keinen dokumentierten Eigentümer oder Prüfverlauf. Führung glaubt, jährliche Zugriffsbescheinigung decke beides ab, doch letzter Lauf ließ Serviceidentitäten aus.
:::

## Identität vom Antrag bis Entzug verfolgen

Identity and Access Management (IAM) steuert, wer oder was auf Systeme zugreift, zu welchem Zweck und unter welchen Bedingungen. Prüfung verfolgt Lebenszyklus von Identitätsprüfung und Antrag durch Genehmigung, Bereitstellung, Authentifizierung, Autorisierung, Prüfung, Änderung und Entzug. Jeder Schritt braucht Zuständigkeit und angemessene Nachweise.

Beginnen Sie mit Identitätsquellen und Konteninventar. Erfassen Sie Beschäftigte, Auftragnehmer, Lieferanten, Kunden, Serviceidentitäten, Notfallkonten und privilegierte Nutzer. Vergleichen Sie Personal- und Anbieterdaten mit Verzeichnissen und Anwendungen. Unvollständige Population macht Zugriffsprüfung unzuverlässig.

Rechte wechselnder Finanzperson müssen aktueller Rolle entsprechen, nicht bloß Beschäftigungsverhältnis. Prüfen Sie Kommunikation von Rollenwechsel, Entzug alter und Genehmigung neuer Rechte. Beschäftigung kann fortbestehen, während alte Berechtigung unpassend wird.

## Genehmigung und geringste Rechte bewerten

Antrag nennt Ressource, Zweck, Rolle, bei temporärem Zugriff Laufzeit und genehmigende Person. Genehmiger kann geschäftlichen Bedarf beurteilen. Bei sensiblen Rechten kann Zustimmung von System- oder Dateneigentümer nötig sein. Vergleichen Sie beantragte Rechte und tatsächlich erteilte.

Least privilege beschränkt Zugriff auf Aufgabenbedarf. Rollenmodelle vereinheitlichen Rechte, müssen aber bei Arbeitsänderungen gepflegt werden. Prüfen Sie Mitgliedschaft, geerbte Gruppen, Ausnahmen und Interessenkonflikte. Titel beweist keine passende Rolle.

Funktionstrennung verhindert, dass eine Person Vorgang beginnt und verbirgt. Ermitteln Sie kritische Rollenkombinationen wie Lieferant anlegen und Zahlung genehmigen. Prüfen Sie tatsächliche Rechte und Ausnahmegenehmigung sowie Überwachung. Gegenkontrollen brauchen Betriebsnachweis.

## Authentifizierung und privilegierten Zugriff testen

Authentifizierung stellt Identität fest. Prüfen Sie wichtige Systeme, Fernzugriff, Administration und Wiederherstellung. Bewerten Sie Faktoren, Registrierung, Recovery, Sitzungen und Ausnahmen nach Risiko. Stärkere Anmeldung gleicht breite Rechte nach Anmeldung nicht aus.

Privilegierte Zugriffe verdienen gezielte Prüfung, denn Administratoren können Kontrollen, Daten und Konfiguration ändern. Identifizieren Sie Gruppen und direkte Zuweisungen bei Cloud, Datenbanken, Netz und Endpunkten. Bestimmen Sie individuelle Zurechenbarkeit, Genehmigung, Überwachung und Rezertifizierung. Geteilte Administration erschwert Untersuchung, sofern es keine Gegenmaßnahmen gibt.

Notfallkonten müssen gesteuert und getestet sein. Prüfen Sie Verwahrung, Genehmigung, Nutzungsmeldung, Protokollierung, Nachprüfung und Kennwortwechsel. Funktioniert Notzugriff bei Ausfall normaler Identität? Versiegelte Kennung hilft nicht, wenn Berechtigte sie nicht abrufen können; unbeschränktes Geheimnis schafft Exposition.

## Nichtmenschliche und externe Identitäten prüfen

Servicekonten, API-Kennungen, Workload-Identitäten und Integration haben vielleicht breite oder dauerhafte Rechte. Jede hat Eigentümer, Zweck, Genehmigung und Lebenszyklus. Prüfen Sie Speicherung und Erneuerung von Kennungen, interaktive Nutzung, Überwachung und Stilllegung nach Integrationsänderung.

Das geteilte Integrationskonto kann technisch nötig sein; fehlende Zuständigkeit und Prüfung erzeugen aber Unsicherheit. Verfolgen Sie Konto zu Anwendung, Prozess und Team. Prüfen Sie Zuordnung der Aktivität zu Workload oder Person. Teilen mehrere Integrationen dieselbe Kennung, bewerten Sie Least Privilege und Vorfallsuntersuchung.

Drittzugriff braucht definierten Zweck und Zeitraum. Prüfen Sie Aufnahme, Authentifizierung, Aufsicht, Sitzungsdaten, Entzug und Vertragsende. Anbieterzusicherung beweist keine richtige Kundenkonfiguration. Wählen Sie Konten und vergleichen aktuelle Engagements.

## Zugriffsprüfung und Überwachung untersuchen

Zertifizierung zeigt prüfenden Personen verständliche, vollständige Daten und klare Entscheidung. Prüfen Sie Umfang, Häufigkeit, Befugnis, Rollenkontext, privilegierte und Servicekonten, Ausnahmen und Entzugsnachweise. Checkbox ohne Identitäts- und Berechtigungsdetails ist schwach.

Testen Sie Entscheidungen. Bestätigen Sie Entzug in allen Systemen und Ausnahmen mit Eigentümer und Ablauf oder Neubewertung. Vergleichen Sie Reviews mit Rollenwechsel, Kündigung, Vorfällen und Anwendungsinventar. Verfolgen Sie ungelöste Ausnahme zur Managemententscheidung.

Überwachung erkennt ungewöhnlichen Zugriff, Anmeldungsfehler, Privilegänderung und Missbrauch. Prüfen Sie erfasste Ereignisse, Alarmlogik, Zuständigkeit und Untersuchung. Überwachung muss proportional sein und Datenschutz- sowie Arbeitsrecht beachten. Ungeprüfter Alarm ist keine Erkennung.

| IAM-Nachweis | Prüfung | Mögliche Schwäche |
| --- | --- | --- |
| Eintritt, Wechsel, Austritt | Ereignisdatum mit Zugriffsänderung vergleichen | Rollenwechsel lässt alte Rechte zurück |
| Genehmigung und Rollenkarte | Bedarf bis effektives Recht verfolgen | Genehmigung ist zu weit oder uninformiert |
| Privilegiertes Kontenregister | Mitgliedschaft und Aktivität prüfen | Geteilter Zugriff verhindert Zuordnung |
| Serviceidentitätsinventar | Eigentümer und Workload identifizieren | Kennung bleibt nach Integrationsänderung |
| Zertifizierung | Entscheidung und Entzug testen | Prüfer sieht unvollständige Population |

## Zugriffsrisiko beurteilen

Vergleichen Sie Zahlungsrechte mit aktueller Rolle und prüfen, ob Wechselprozess Entzug auslösen musste. Bei Integration bestimmen Sie Eigentum, Umfang und Überwachung. Bewerten Sie Gestaltung und Betrieb. Technisches Rollenetikett allein beweist keine übermäßigen Rechte; ermitteln Sie tatsächliche Fähigkeit und Geschäftskontext.

Feststellung benennt Konten oder Population, Prozessschwäche und mögliche Geschäftsauswirkung. Empfehlungen können rechtzeitigen Rollenwechsel, vollständige Zertifizierung, Zuständigkeit nichtmenschlicher Identitäten und privilegierte Überwachung behandeln. Nachprüfung bestätigt Zielsystemrechte und Einbezug weiterer Konten in regelmäßige Prüfung.

## Zugriffsänderung über Systeme verfolgen

Wählen Sie jüngsten Rollenwechsel, Austritt, Privilegienantrag und Serviceidentitätsänderung. Vergleichen Sie autoritative Anforderung mit Verzeichnis, Anwendungsrechten, Cloudrollen und tatsächlichem Änderungszeitpunkt. Erfassen Sie Verzögerungen und getrennte Systeme. Zentraler Workflow kann Antrag schließen, während Anwendungskonto aktiv ist.

Bei Finanzwechsel klären Sie, ob Zahlungsrechte vor Berichtszuweisung entfernt wurden. Prüfen Sie Rollenanzeige und Erläuterung in Managerzertifizierung. War Prüfung verspätet, untersuchen Sie Überwachung in der Zwischenzeit. Berichten Sie Dauer und Rechte präzise, ohne unbelegten Missbrauch zu behaupten.

Nehmen Sie einen ausscheidenden Sachbearbeiter mit Zugriff auf das Kundensystem als Beispiel. Verfolgen Sie HR-Meldung, Genehmigung, Deaktivierung zentraler Identität, Entzug lokaler Rollen und Sperrung aktiver Sitzungen. Ein deaktiviertes Hauptkonto schließt nicht automatisch ein separat verwaltetes Cloudkonto oder einen gespeicherten API-Schlüssel. Prüfen Sie den Zeitabstand zwischen Austritt und Entzug anhand von Ereignissen. Für einen Rollenwechsel prüfen Sie zusätzlich, ob alte Rechte entfernt wurden, statt neue Rechte nur anzuhängen. Ausnahmen benötigen begrenzte Dauer, Genehmigung und nachträgliche Überprüfung. So unterscheidet die Prüfung einen einmaligen Verzögerungsfehler von einem wiederkehrenden Prozessmangel.
Bei der Stichprobe sollten auch Sammelkonten, Notfallzugänge und externe Supportidentitäten berücksichtigt werden. Ein gemeinsames Konto erschwert die Zuordnung einer Handlung zu einer Person. Prüfen Sie, ob eine individuelle Anmeldung vor der Nutzung protokolliert wird und ob Zugangsdaten nach dem Einsatz geändert werden. Vergleichen Sie genehmigte Rollenzuordnung mit tatsächlichen Berechtigungen in Zielsystemen. Abweichungen können durch lokale Gruppen oder direkte Datenbankrechte entstehen, die im zentralen Verzeichnis nicht sichtbar sind.
:::exam-lens Identitätslebenszyklus und effektiven Zugriff testen
Bewerten Sie vollständige Population, Genehmigung, geringste Rechte, Authentifizierung, privilegierte und nichtmenschliche Konten, Reviews und Überwachung. Zugriffsgovernance wirkt, wenn aktuelle Rechte belegtem Bedarf entsprechen und Änderungen nachgewiesen sind.
:::
