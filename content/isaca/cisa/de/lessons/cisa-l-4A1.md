---
id: cisa-l-4A1
exam: cisa
lang: de
title: Komponenten eines IT-Services abbilden
summary: Ein Vertriebsunternehmen hat zeitweise Verzögerungen bei Bestellungen. Das Anwendungsteam meldet verfügbare Software,
  das Netzteam keinen Ausfall. Der Service hängt von Servern, Cloudspeicher, Identität, Netzwerkverbindungen, Datenbanken
  und Anbieterschnittstelle ab.
---
:::brief Arbeitssituation
Ein Vertriebsunternehmen hat zeitweise Verzögerungen bei Bestellungen. Das Anwendungsteam meldet verfügbare Software, das Netzteam keinen Ausfall. Der Service hängt von Servern, Cloudspeicher, Identität, Netzwerkverbindungen, Datenbanken und Anbieterschnittstelle ab.
:::

## Ein Service ist mehr als seine Anwendung

IT-Komponenten umfassen Hardware, Software, Netze, Datenspeicher, Cloudservices, Identitätssysteme, Schnittstellen, Einrichtungen und Betriebspersonal. Ein Geschäftsservice hängt von mehreren Komponenten ab. Prüft man nur die Anwendung, kann die Ursache einer Verzögerung oder Kontrolllücke in einer Abhängigkeit übersehen werden.

Der Bestellservice nutzt Server, Speicher, Identität, Verbindung, Datenbank und Schnittstelle zu einem Spediteur. Jedes Team meldet seine Komponente als verfügbar, doch Bestellungen verzögern sich. Der Auditor bildet den Serviceweg vom Kundenauftrag bis zur Abwicklung ab, bestimmt Zuständigkeit und prüft Nachweise an Komponentengrenzen.

:::brief Anwendung gesund, Bestellungen bleiben stecken
Die Anwendung antwortet Nutzern erfolgreich. Bestellungen bleiben in einer Warteschlange, weil die Spediteurschnittstelle fehlgeschlagene Nachrichten erneut sendet. Das Problem betrifft Anwendungs-, Netz- und Anbietergrenzen. Die Prüfung klärt, wer die Warteschlange überwacht, wie Nachrichten abgeglichen werden und ob Serviceberichte Geschäftsauswirkungen zeigen.
:::

## Servicegrenze festlegen

Beginnen Sie mit dem Geschäftsergebnis und verfolgen Sie unterstützende Technologie. Identifizieren Sie Nutzer, Prozesse, Anwendungen, Infrastruktur, Daten, Anbieter und externe Verbindungen. Die Grenze schließt Komponenten ein, die Vertraulichkeit, Integrität oder Verfügbarkeit beeinflussen können, auch wenn sie einem anderen Team gehören.

Nutzen Sie Inventare, Architekturunterlagen, Verträge, Betriebsdiagramme, Netzwerkpfade und Gespräche. Vergleichen Sie Quellen, weil jede unvollständig sein kann. Eine Beschaffungsakte zeigt vielleicht Cloud-Abonnement, das im Anwendungskatalog fehlt. Ein lokales Skript kann einen wichtigen Prozess auslösen, ohne im Architekturbild zu erscheinen.

Bestimmen Sie für jede Komponente Eigentümer, Zweck, Standort, Kritikalität, Abhängigkeiten und Supportstatus. Der Eigentümer muss den Servicebeitrag und Änderungsbefugte kennen. Ist Verantwortung zwischen Organisation und Anbieter geteilt, dokumentieren Sie die Grenze und von jeder Partei verfügbare Nachweise.

## Komponentenbeziehungen verstehen

Komponenten tauschen Daten aus und hängen voneinander ab. Anmeldung kann von DNS, Zertifikaten, Netz und Verzeichnis abhängen. Datenbanken brauchen vielleicht Speicher, Backup, Überwachung und Betriebssystemkonfiguration. Ein Service versagt auch dann, wenn jede Komponente einzeln funktioniert, aber die Beziehungen nicht kontrolliert sind.

Bilden Sie wichtige Schnittstellen ab. Identifizieren Sie Quelle, Ziel, Protokoll oder Transferweg, Zeitplan, Dateneigentümer, Validierung, Fehlerbehandlung und Überwachung. Klären Sie, ob eine fehlgeschlagene Übertragung wiederholt, eingereiht, verworfen oder manuell korrigiert wird. Diagramme werden mit Protokollen oder Ablaufprüfung bestätigt.

Berücksichtigen Sie Konzentration und gemeinsame Abhängigkeiten. Mehrere kritische Services können denselben Identitätsanbieter, Cloudstandort, Netzbetreiber oder dieselbe Datenbankplattform verwenden. Eine stark vernetzte Komponente kann umfassenden Ausfall oder Sicherheitswirkung erzeugen. Das Management berücksichtigt diese Abhängigkeiten bei Priorisierung und Wiederherstellung.

## Konfiguration und Änderungszuständigkeit prüfen

Konfigurationen beeinflussen Sicherheit und Serviceverhalten. Die Organisation kennt genehmigten Zustand, Änderungsbefugte und Verfahren für Tests und Überwachung. Eine Anlagenbezeichnung oder Anbieter-Voreinstellung belegt keine geeignete aktuelle Konfiguration.

Wählen Sie eine wichtige Komponente und vergleichen Sie Produktionszustand mit genehmigter Dokumentation. Prüfen Sie Version, Zugriff, Kapazität, Überwachung und relevante Sicherheitseinstellungen. Untersuchen Sie Abweichungen und ihre Genehmigung. Verwaltet ein Anbieter die Komponente, bestimmen Sie direkten Zugriff der Organisation und erhaltene Assurance-Nachweise.

Änderungszuständigkeit über Grenzen hinweg muss klar sein. Ein Netzbetreiber ändert vielleicht Routing, während die Organisation ihre Schnittstellenkonfiguration steuert. Anbieteränderungen können Kundensysteme betreffen, auch wenn der Kunde sie nicht initiierte. Verträge und Betriebsverfahren legen Mitteilung, Test und Reaktion fest.

| Komponente | Serviceabhängigkeit | Prüfungsnachweis |
| --- | --- | --- |
| Anwendung | Wendet Bestellregeln an und erstellt Anfragen | Version, Konfiguration, Transaktionsprotokolle |
| Identität | Authentifiziert Beschäftigte und Servicekonten | Rollen, Zugriffsereignisse, Ausnahmeprüfung |
| Datenbank | Speichert Bestellungen und Zustandsänderungen | Schema, Zugriff, Integritätsprüfungen, Backupnachweis |
| Netzwerk | Verbindet Nutzer und abhängige Services | Pfadkarte, Überwachung, Kapazitäts- und Vorfallsdaten |
| Anbieterschnittstelle | Sendet Bestellungen an Spediteur | Vertrag, Nachrichtenprotokolle, Warteschlangenabgleich |
| Betriebspersonal | Überwacht und löst Ausnahmen | Runbooks, Tickets, Zuständigkeit und Eskalation |

## Support, Kapazität und Lebenszyklus bewerten

Komponenten brauchen Support, Fähigkeiten, Reservekapazität und Wartung. Ermitteln Sie nicht unterstützte Hardware oder Software, auslaufende Verträge, Ressourcenengpässe und Spezialistenabhängigkeiten. Eine alte Komponente ist nicht automatisch fehlerhaft, aber Management muss Risiken und geplante Behandlung verstehen.

Kapazitätskennzahlen müssen Servicebedarf abbilden. Durchschnittliche Serverlast kann Warteschlangenwachstum oder Spitzen verbergen. Prüfen Sie Volumen, Antwortzeit, Speicherwachstum, Schnittstellenrückstand und Geschäftsperioden. Bestimmen Sie, ob Schwellen Maßnahmen auslösen und Prognosen neue Projekte berücksichtigen.

Supportvereinbarungen legen Reaktion, Vorfallsweiterleitung und verfügbare Informationen fest. Hängt der Betrieb von einer Person oder einem Anbieter ab, prüfen Sie Kontinuität. Runbooks müssen aktuelle Architektur und Wiederherstellungsabhängigkeiten abbilden.

## Komponentensicherheit im Kontext bewerten

Sicherheitskontrollen wirken über mehrere Komponenten. Zugriff, Konfiguration, Protokollierung, Patchen, physischer Schutz und Netzsicherheit müssen zum Risiko passen. Eine sichere Anwendung kann durch exponierte Verwaltungsschnittstelle oder geteiltes Servicekonto geschwächt werden. Eine gehärtete Datenbank bleibt gefährdet, wenn Backups breit zugänglich sind.

Arbeiten Sie risikoorientiert. Identifizieren Sie sensible Daten und wichtige Funktionen und prüfen Kontrollen bei Komponenten, die sie speichern, verarbeiten, übertragen oder verwalten. Prüfen Sie Protokolle wichtiger Ereignisse und deren Zuständigkeit. Überwachung muss interne und Anbietergrenzen verbinden, damit Ereignisse korreliert werden können.

Nehmen Sie nicht an, eine Cloud-, virtualisierte oder fachkundig verwaltete Komponente sei sicher. Prüfen Sie Konfiguration und Verantwortungsaufteilung. Die Organisation braucht genügend Informationen zum Verständnis von Risiken und zur Reaktion auf Vorfälle.

## Verzögerten Bestellservice praktisch prüfen

Der Auditor bildet den Weg von Auftragseingabe zur Spediteursbestätigung ab. Das Team prüft Anwendungsprotokolle, Warteschlangenkennzahlen, Netzwerkereignisse, Datenbankzustand und Anbietertickets. Es erkennt: Anwendung erstellt Nachrichten, Integrationsservice wiederholt fehlgeschlagene Zustellung, aber Betrieb erhält keinen Alarm, wenn Warteschlangenalter Geschäftsschwelle überschreitet.

Die Feststellung benennt fehlende Überwachung und Abgleich an der Schnittstelle. Sie behauptet nicht, alle Anwendungskomponenten seien ausgefallen. Die Prüfung kann Zuständigkeit, Warteschwellwert, Ausnahmeworkflow und End-to-End-Kennzahl empfehlen. Nachprüfung bestätigt zeitnahe Alarme und Erkennung fehlender Bestellungen.

## Was dieses Lernziel prüft

Achten Sie auf vollständige Servicegrenze, Komponentenverantwortliche, Abhängigkeiten, Schnittstellen, Konfiguration, Kapazität und Support. Die stärkste Antwort verfolgt ein Geschäftsergebnis über Komponenten hinweg, statt einem einzelnen Statusbericht zu vertrauen.

Beim verzögerten Bestellservice sollte die Prüfung eine Transaktion über alle Komponenten verfolgen. Eine Anfrage kann in der Anwendung bestätigt werden, obwohl die Warteschlange wächst und das Lagerverwaltungssystem veraltete Bestände liefert. Erfassen Sie Zeitstempel an Gateway, Anwendung, Datenbank und Schnittstelle. Vergleichen Sie die tatsächliche Latenz mit dem vereinbarten Serviceziel und bestimmen Sie, wo Verzögerung entsteht. Ein Anbieter-Dashboard kann den eigenen Teil als verfügbar melden, obwohl der Ende-zu-Ende-Ablauf fehlschlägt. Prüfen Sie außerdem, wer Schwellenwerte überwacht und welche Rolle bei einem Problem über mehrere Anbieter hinweg die Koordination übernimmt.
:::exam-lens Service über seine Grenzen verfolgen
Wählen Sie die Handlung, die Komponenten und Schnittstellen eines Geschäftsprozesses abbildet und Zuständigkeit sowie Nachweise an Abhängigkeiten prüft. Verfügbarkeit einer isolierten Komponente beweist keinen funktionierenden End-to-End-Service.
:::
