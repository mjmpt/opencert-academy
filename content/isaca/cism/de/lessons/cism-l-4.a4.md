---
id: cism-l-4.a4
exam: cism
lang: de
title: Disaster Recovery nach Serviceabhängigkeiten ordnen
summary: Stellen Sie Technik in einer geprüften Reihenfolge wieder her, die Geschäftsprioritäten und Datenintegrität schützt.
---

## Stellen Sie einen Service wieder her, keine Einzelkomponente

Disaster Recovery stellt Technik- und Informationsservices nach einer Störung wieder her. Ein erfolgreich gestarteter Server beweist nicht, dass der Geschäftsservice nutzbar ist. Wiederherstellung hängt von Daten, Identität, Netzwerk, Anwendungen, Lieferanten, Personal und Prozess ab. Der Plan beschreibt Reihenfolge und Prüfkriterien für die sichere Rückkehr.

Das Logistikunternehmen kann seine Datenbank wiederherstellen, doch das Lager kann sie ohne Identität und DNS nicht verwenden. Für den Versand können Speditionsverbindungen nötig sein. Die Datenbank ist nur ein Glied der Servicekette. Verantwortliche brauchen eine Architektur- und Abhängigkeitskarte für die aktuelle Umgebung.

Beginnen Sie mit Geschäftsprioritäten aus der Auswirkungsanalyse. Bestimmen Sie benötigte Services, Reihenfolge und Anforderungen an Datenintegrität. Technische Teams schätzen Schritte und Abhängigkeiten. Geschäftsverantwortliche definieren Abnahmekriterien. Security prüft Zugang, Belege und Bedrohungsannahmen während der Wiederherstellung.

## Erstellen Sie eine Reihenfolge anhand der Abhängigkeiten

Erfassen Sie technische und operative Abhängigkeiten. Ein Service braucht vielleicht Routing, Namensauflösung, Identität, Geheimnisse, Speicher, Middleware, Datenbank, Anwendung, Schnittstellen und externe Services. Markieren Sie gemeinsame Komponenten und alternative Wege. Dokumentieren Sie erwartete Reihenfolge und zuständiges Team.

Die Wiederherstellungsfolge enthält Voraussetzungen, Aufgaben, Validierung, Rückfall und Eskalation. Ist die Speditionsschnittstelle nicht verfügbar, braucht das Geschäft vielleicht einen vorläufigen Versandprozess. Ist Identität kompromittiert, kann die Wiederherstellung desselben Verzeichnisses ohne Validierung die Bedrohung zurückbringen. Der Plan beschreibt, wie die Vertrauenswürdigkeit der Wiederherstellungsumgebung entschieden wird.

| Wiederherstellungsstufe | Logistikbeispiel | Prüfung |
| --- | --- | --- |
| Vertrauenswürdigen Zugriff herstellen | Identität und Administrationskontrollen wiederherstellen | Rollen und Protokollierung bestätigen |
| Kerndaten wiederherstellen | Datenbank zum freigegebenen Zeitpunkt einspielen | Integrität und Abstimmung prüfen |
| Anwendungspfad starten | API und Lageranbindung starten | Typischen Auftragsablauf testen |
| Externen Service verbinden | Speditionsschnittstelle prüfen | Authentisierte Übertragung und Bestätigung prüfen |
| Geschäftsbetrieb aufnehmen | Aufträge ans Lager freigeben | Serviceannahme und Rückstandsplan bestätigen |

Nehmen Sie nicht an, jedes System könne parallel starten. Gemeinsame Abhängigkeiten können überlastet oder nicht verfügbar sein. Gleichzeitige Starts erzeugen vielleicht widersprüchliche Daten oder Konfigurationen. Die Wiederherstellungsleitung koordiniert Reihenfolge und führt ein Entscheidungsprotokoll.

## Schützen Sie Wiederherstellungsressourcen und Zugangsdaten

Sicherungen und Wiederherstellungsumgebungen sind wertvolle Angriffsziele. Begrenzen Sie Verwaltungszugriff, überwachen Sie Nutzung und schützen Sie Sicherungsintegrität. Wiederherstellungszugänge müssen bei Bedarf verfügbar sein, dürfen aber nicht über normale Produktionswege offengelegt werden. Testen Sie Zugriff kontrolliert.

Prüfen Sie Sicherungsumfang und Aufbewahrung anhand der Geschäftsanforderung. Ein erfolgreicher Sicherungslauf beweist nicht, dass die richtigen Daten erfasst wurden oder sich zurückspielen lassen. Testen Sie Wiederherstellung regelmäßig. Prüfen Sie bei sensiblen Services Vollständigkeit und korrekte Zugriffskontrollen.

Ein Wiederherstellungsstandort kann von der freigegebenen Konfiguration abweichen. Vergleichen Sie ihn mit der genehmigten Architektur und setzen Sie Änderungen kontrolliert um. Müssen in einer Krise Notfalländerungen erfolgen, dokumentieren und bereinigen Sie sie anschließend. Lassen Sie nach Rückkehr keine temporären Zugangsdaten oder Routen unbemerkt aktiv.

## Koordinieren Sie Technik- und Geschäftsentscheidungen

Disaster-Recovery-Pläne benennen Leitung, Technikverantwortliche, Serviceeigentümer, Anbieter und Eskalationsrollen. Das technische Team meldet verfügbare Komponenten. Der Geschäftsverantwortliche entscheidet, ob der wiederhergestellte Service akzeptablen Betrieb unterstützt. Verursachte ein Sicherheitsereignis die Störung, kann die Vorfallleitung koordinieren.

Definieren Sie Wiederherstellungsziele und Messung. Nennen Sie Ereignis für den Start der Zeitmessung, Servicegrenze und Bedeutung von „wiederhergestellt“. Eine betriebsbereite Datenbank ist nicht gleichbedeutend mit verfügbarem Auftragsfluss. Wird ein Ziel verfehlt, berichten Sie Ursache und verbleibende Geschäftsauswirkung.

Der Plan erklärt, wie Geschäftsdaten aus Ersatzbetrieb abgestimmt werden. Ein Lager kann vorübergehend Versand erfassen, während die Anwendung ausfällt. Bei Rückkehr werden Einträge abgeglichen, damit keine Sendungen doppelt oder gar nicht erfasst sind. Eine verantwortliche Person genehmigt die Abstimmung und bewahrt Belege.

## Üben und verbessern Sie den Plan

Eine Wiederherstellungsübung prüft Abhängigkeiten, Personalrollen, Datenintegrität, externe Services und Geschäftsabnahme. Ein Planspiel prüft Entscheidungen und Reihenfolge. Ein technischer Rückspieltest prüft eine Sicherung. Eine Vollübung validiert einen Ende-zu-Ende-Service. Wählen Sie den Typ passend zur Behauptung.

Das Logistikunternehmen sollte den Pfad von Identität über Datenbank und Lager bis zur Speditionsbestätigung testen. Wird eine Testumgebung des Spediteurs verwendet, nennen Sie nicht geprüfte Produktionsannahmen. Erfassen Sie Dauer, Fehler, Ersatzwege, Datenprüfungen und Entscheidungen. Auch ein erfolgreicher Test muss Grenzen angeben.

Verfolgen Sie Maßnahmen aus Übungen. Weisen Sie Eigentümer und Termine zu. Testen Sie wichtige Korrekturen erneut und aktualisieren Sie die Reihenfolge. Prüfen Sie nach Infrastruktur-, Anbieter-, Architektur- oder Geschäftsänderungen. Ein Ablauf mit alten DNS-Namen oder ausgeschiedenen Beschäftigten ist kein brauchbarer Wiederherstellungsplan.

## Wenden Sie die Prüfungsperspektive an

Verfolgen Sie bei Fragen zur Disaster Recovery den Geschäftsservice durch Abhängigkeiten und Wiederherstellungsfolge. Prüfen Sie Datenintegrität, vertrauenswürdigen Zugriff, Schnittstellen und geschäftliche Abnahme. Eine Sicherung oder ein gestartetes Bauteil beweist keine Wiederherstellung.

Die beste Antwort berücksichtigt Abhängigkeiten und Tests. Sie verbindet technische Wiederherstellung mit Geschäftsprioritäten und Vorfallreaktion. Sie dokumentiert Notfalländerungen und bestätigt, dass vorübergehender Zugriff und Ersatzprozesse nach der Rückkehr abgestimmt werden.

:::brief Versandwiederherstellung testen
Das Team stellt zuerst Identität her und prüft Administrationszugriff. Danach folgen Datenbank und Anwendung. Es testet Lagerauftrag und Speditionsbestätigung, bevor der Geschäftsverantwortliche den Service annimmt. Vorläufige Versanddaten werden abgestimmt und Notfallzugänge entfernt.
:::

## Behandeln Sie Konflikte und Rückfall

Wiederherstellung kann auf halbem Weg scheitern. Die Datenbank ist vielleicht bereit, während die Anwendung fehlt, oder ein Lieferant lehnt Verbindungen aus der Ersatzumgebung ab. Legen Sie fest, wie die Leitung pausiert, zurücksetzt oder einen anderen Pfad wählt. Ein Rückfall darf während der Wiederherstellung erzeugte Daten nicht überschreiben. Dokumentieren Sie Entscheidung und Zustand jeder Komponente.

Das Logistikunternehmen sollte vor erneuter Verbindung von Lagergeräten einen Prüfpunkt festlegen. Testen Sie wenige Transaktionen und vergleichen Sie erwartete Datensätze. Sind Ergebnisse inkonsistent, stoppen Sie den Ausbau und untersuchen die Ursache. Der Geschäftsverantwortliche muss wissen, was bestätigt ist und welche Funktionen fehlen.

Wiederherstellungsumgebungen brauchen laufende Pflege. Patch- und Konfigurationsabweichungen können ein Standbysystem unbrauchbar oder unsicher machen. Weisen Sie Verantwortliche zu, die Bereitschaft, Zugriff, Kapazität und Lieferantenvereinbarungen zwischen Übungen prüfen. Ändert sich die Umgebung, testen Sie den betroffenen Pfad erneut, statt sich auf ein altes Übungsergebnis zu verlassen.

## Bestätigen Sie Datenintegrität und Abnahme

Ein wiederhergestelltes System ist auf Vollständigkeit, Konsistenz und genehmigten Zugriff zu prüfen. Vergleichen Sie Datensätze mit bekannten Transaktionen oder vertrauenswürdigen Quellen. Prüfen Sie Änderungen während der Störung. Akzeptiert das System Aufträge, verknüpft aber Aufträge nicht mehr mit Speditionsmeldungen, ist der Geschäftsservice noch nicht bereit.

Die Wiederherstellungsleitung dokumentiert Testergebnis und Grenzen. Der Geschäftsverantwortliche bestätigt, dass der Service den vereinbarten Betrieb unterstützt. Ist nur eine reduzierte Funktion verfügbar, dokumentieren Sie fehlende Teile und die genehmigende Person. So wird technische Verfügbarkeit nicht mit vollständiger Servicewiederherstellung verwechselt.
