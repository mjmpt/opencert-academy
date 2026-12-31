---
id: cisa-l-4A8
exam: cisa
lang: de
title: Änderungen, Konfiguration und Patching im Betrieb steuern
summary: Eine Bank meldet kritisches Patchen als abgeschlossen, doch Inventar ist unvollständig und Serviceverantwortliche
  melden Konfigurationsänderung.
---
:::brief Arbeitssituation
Eine Bank meldet kritisches Patchen als abgeschlossen, doch Anlageninventar ist unvollständig und Serviceverantwortliche melden Konfigurationsänderung.
:::

## Produktionszustand steuern

Änderungsmanagement steuert Änderungen an Systemen, Konfiguration, Services und Betriebsprozessen. Konfigurationsmanagement erfasst genehmigte Zustände und Abweichungen. Patchmanagement bewertet und installiert Aktualisierungen für Fehler oder Schwachstellen. Die Prozesse hängen zusammen, beantworten aber verschiedene Fragen: Was änderte sich, welcher Zustand ist genehmigt und welche Aktualisierung ist anzuwenden?

Die Bank meldet ein kritisches Patch als erledigt, doch Inventar ist unvollständig und ein Serviceverantwortlicher meldet Konfigurationsänderung. Der Auditor bestimmt betroffene Anlagen, Versionen, Genehmigung und Übereinstimmung von Produktion und freigegebener Basis.

:::brief Patchstatus grün, ein Server fehlt
Das Dashboard meldet 98 Prozent abgeschlossen. Die übrigen zwei Prozent enthalten einen Internetserver, der im Inventar fehlt. Das Patchteam weiß nicht, ob er ausgemustert oder übersehen wurde. Vor Abschluss braucht die Organisation Inventarabgleich und verantwortliche Ausnahmebehandlung.
:::

## Konfigurationsbasis pflegen

Eine Basis dokumentiert genehmigte Konfiguration eines Systems oder einer Komponente. Sie umfasst relevante Versionen, Einstellungen, Rollen, Services und Abhängigkeiten. Baselines brauchen Eigentümer und Prüfung nach Änderungen. Vergleichen Sie sie anhand verlässlicher technischer Datensätze oder Überwachung mit tatsächlicher Produktion.

Untersuchen Sie Abweichungen. Manche sind genehmigte Ausnahmen, Notfalländerungen oder Drift. Eine Differenz ist nicht automatisch ein Fehler, braucht aber Grund, Eigentümer, Genehmigung und Risikobewertung. Unerklärte Abweichungen schwächen Sicherheit und Wiederherstellung.

Konfigurationsdatensätze unterstützen Vorfallreaktion und Patching. Kennt die Organisation Betriebssystem- oder Anwendungsversion eines Geräts nicht, kann sie Exposition nicht verlässlich bewerten. Gleichen Sie Inventar mit Endpoint-Werkzeugen, Netzaufzeichnungen, Cloudkonten und Beschaffung ab.

## Änderungen bewerten und genehmigen

Ein Änderungsantrag beschreibt Zweck, betroffene Anlagen, Risiko, Umsetzung, Test, Genehmigung und Rücksetzung. Prüfung erfolgt vor Umsetzung, außer über gesteuertes Notfallverfahren. Genehmiger brauchen genügend Informationen zu Geschäftswirkung und Abhängigkeiten.

Die Konfigurationsänderung der Bank kann Service beeinflussen, obwohl sie nicht Teil des Patches ist. Verfolgen Sie Antrag und Prüfung, Test sowie Genehmigung. Prüfen Sie Produktionsänderungsbefugte, Protokollierung und nötige unabhängige Prüfung.

Notfalländerungen sind auf notwendigen Umfang zu begrenzen und zu dokumentieren. Nachprüfung bewertet Änderung, Tests, Auswirkung und weitere Notwendigkeit. Zeitweilige Einstellung darf ohne Bewertung nicht dauerhaft werden.

| Prozess | Kontrollfrage | Nachweise |
| --- | --- | --- |
| Inventar | Sind alle relevanten Anlagen bekannt? | Abgeglichene Inventare, Erkennung |
| Basis | Ist Sollzustand genehmigt? | Konfigurationsdatensatz, Eigentümer und Version |
| Änderung | Wurde Änderung bewertet und genehmigt? | Antrag, Risikoprüfung, Genehmigung, Test |
| Patch | Gelang korrektes Update auf richtige Anlage? | Anwendbarkeit, Bereitstellungsprotokoll, Version |
| Ausnahme | Sind verzögerte oder fehlgeschlagene Arbeit und Zuständigkeit sichtbar? | Begründung, Schutzmaßnahme, Prüftermin |
| Verifikation | Entspricht Produktion erwartetem Zustand? | Scan, Konfigurationsvergleich, Servicetest |

## Patches nach Risiko priorisieren

Patchprogramm identifiziert anwendbare Updates, bewertet Risiko, priorisiert, testet, installiert und verifiziert sie. Priorität kann Schwere, Exposition, Exploitinformationen, Kritikalität, Gegenkontrollen und Betriebsgrenzen berücksichtigen. Einheitlicher Zeitplan ist einfacher, lässt aber möglicherweise hoch exponiertes System ungeschützt.

Prüfen Sie Anwendbarkeit und Fristen. Anbietermitteilung betrifft vielleicht nur bestimmte Versionen. Scannerbefund wird anhand Konfiguration bestätigt. Kann Update nicht installiert werden, dokumentieren Sie Grund, Risikoakzeptanz, Schutzmaßnahmen und Prüfungstermin.

Tests sind verhältnismäßig. Kritischer Service braucht Tests in repräsentativer Umgebung. Ergebnisse nennen Build, Konfiguration, Abhängigkeiten und Fehler. Ein erfolgreicher Test anderer Version stützt Produktionsbereitstellung nicht zwingend.

## Bereitstellung verifizieren und Ausnahmen überwachen

Nachweis nennt Zielanlage, Paket oder Version, Datum, Ausführende und Ergebnis. Prüfen Sie Stichprobe unabhängig. Dashboard meldet vielleicht Erfolg, obwohl Gerät nicht meldete oder Scanner Komponente nicht sieht. Gleichen Sie mit tatsächlicher Version und Servicezustand ab.

Fehlgeschlagene, verschobene und ausgeschlossene Anlagen brauchen Aufmerksamkeit. Weisen Sie Zuständige und Termine zu. Prüfen Sie, ob Gerät aktiv ist, isoliert werden kann und kompensierende Überwachung wirkt. Abgelaufene Ausnahmen sind zu eskalieren statt stillschweigend zu verlängern.

Nach Bereitstellung überwachen Sie Konfigurationsdrift und unbefugte Änderungen. Patch kann Einstellungen ändern oder Service stören. Bestätigen Sie Baseline und Prüfung wichtiger Änderungen. Wesentliche Konfigurationsänderung verlangt eventuell erneuten Test.

## Bank-Patchbericht praktisch prüfen

Der Auditor gleicht Patchliste mit Anlageninventar und Endpunkterkennung ab. Er wählt kritischen Server, vergleicht gemeldetes Paket mit tatsächlicher Version und prüft Ticket, Testergebnisse, Bereitstellungsprotokoll und Konfigurationshinweis des Serviceverantwortlichen.

Der fehlende Server ist aktiv und im Internet exponiert. Der Bericht nennt unvollständige Population und unverifizierte Anlage, behauptet aber nicht, alle anderen Patches seien fehlgeschlagen. Reaktion legt Eigentümer fest, bewertet Exposition und installiert Update oder genehmigte Gegenmaßnahme sowie korrigiert Inventar.

## Kennzahlen mit ihrem Nenner prüfen

Patchberichte zeigen anwendbare Population, Abschluss, Alter, Schwere und Ausnahmen. Hohe Quote verdeckt vielleicht wenige wesentliche exponierte Systeme. Prüfen Sie Nenner, Ausbleiber und Einordnung ungescannter Anlagen als unbekannt statt compliant. Verfolgen Sie Ausnahmen nach Verantwortlichen und Alter. Führungskräfte brauchen Informationen zur Priorisierung und Prüfung überfälliger Punkte.

## Ausnahmen zeitweilig halten

Verschobenes Update braucht dokumentierten Grund, Gegenmaßnahme, Zuständigkeit und Prüftermin. Neubewerten Sie bei Änderung der Exposition, Exploitlage, Nutzung oder Geschäftsbedingungen. Wird Gerät vorübergehend isoliert, verifizieren Sie Überwachung und Schutz vor Umgehung. Ausnahmen schließen nach Update, Stilllegung oder genehmigter Ersatzentscheidung.

## Was dieses Lernziel prüft

Achten Sie auf genauen Anlagenumfang, genehmigte Baselines, kontrollierte Änderungen, risikobasierte Patchpriorität, verifizierte Bereitstellung und verwaltete Ausnahmen. Prozentabschluss ist bei unvollständiger Population unzuverlässig.

Ein Patchbericht mit 98 Prozent Abdeckung kann ein hohes Restrisiko verbergen. Bestimmen Sie den Nenner: alle verwalteten Endpunkte, nur erreichbare Geräte oder nur Systeme mit unterstütztem Betriebssystem? Prüfen Sie, ob kritische Server in der kleinen Restmenge liegen und ob Ausnahmen ein Ablaufdatum, Eigentümer und Kompensationsmaßnahme besitzen. Für eine Bank kann ein nicht gepatchter Zahlungsserver wichtiger sein als viele bereits aktuelle Bürogeräte. Vergleichen Sie Berichtsdaten mit Inventar und Stichproben auf dem System. Ein erfolgreicher Deployment-Job beweist außerdem nicht, dass die Schwachstelle geschlossen oder die Anwendung nach dem Neustart weiterhin betriebsfähig ist.
Für eine Stichprobe wählen Sie nicht nur Geräte aus, die im Dashboard als aktuell erscheinen. Vergleichen Sie Inventar mit Schwachstellenpriorität und greifen Sie gezielt Systeme mit hohem Geschäftswert oder Internetkontakt heraus. Prüfen Sie Freigabezeit, tatsächliche Installation, Neustart und Ergebnis des Sicherheitsscans. Wird ein Patch aus Kompatibilitätsgründen zurückgestellt, muss die Ausnahme begrenzt bleiben. Eine kompensierende Netzregel kann das Risiko senken, beseitigt aber die technische Schwachstelle nicht. Berichten Sie beides getrennt.
:::exam-lens Anlage und tatsächlichen Zustand verifizieren
Wählen Sie die Handlung, die Population abgleicht, genehmigte Änderung und installierte Version prüft und Ausnahmen verfolgt. Grüner Bericht hilft nur mit verlässlichem Umfang und Daten.
:::
