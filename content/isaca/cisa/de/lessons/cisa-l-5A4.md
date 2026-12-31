---
id: cisa-l-5A4
exam: cisa
lang: de
title: Netzwerk- und Endpunktsicherheit bewerten
summary: Ein aktueller Schutzagent läuft auf dem Laptop, doch der Nutzer erreicht sensible Server über ein nicht verwaltetes Netz und niemand kann die Konformität bestätigen.
---
:::brief Arbeitssituation
Ein entfernter Laptop hat aktuellen Endpunktschutz. Sein Nutzer erreicht sensible Server jedoch über ein nicht verwaltetes Netzwerk. Sicherheitsteams können nicht bestätigen, dass Geräteeinstellungen weiterhin den Anforderungen entsprechen oder Warnungen untersucht werden. Die Leitung verweist auf den installierten Agenten als Beleg für den Schutz.
:::
## Den vollständigen Kommunikationspfad bewerten
Netzwerk- und Endpunktsicherheit schützen Systeme und Daten auf Geräten, Verbindungen und an Grenzen. Beginnen Sie mit wichtigen Assets, Nutzern, Netzsegmenten, Fernzugriffspfaden, externen Verbindungen und Verwaltungssystemen. Ein Perimeterdiagramm zeigt selten den ganzen Weg. Berücksichtigen Sie drahtlose Netze, Fernzugriff, Cloudservices, Partnerverbindungen, Administrationskanäle und gegebenenfalls Verkehr zwischen Endpunkten.

Verfolgen Sie für einen sensiblen Server, wie ein berechtigter Nutzer ihn erreicht: Gerätezustand, Identität, Netzpfad, Anwendungsgateway, Serverrechte und Überwachung. Ermitteln Sie Kontrollen an jedem Punkt und den Umgang mit Fehlern. Ein sicherer Netzpfad gleicht übermäßige Serverrechte nicht aus. Endpunktsoftware belegt nicht, dass das Gerät wirksam konfiguriert und überwacht wird.

Prüfen Sie, ob Netzgrenzen den Vertrauensannahmen der Organisation entsprechen. Segmentierung kann Pfade zwischen Systemen begrenzen, aber ein Diagramm oder VLAN-Name beweist keine Verkehrsbeschränkung. Untersuchen Sie Regeln, Routing, Ausnahmen und repräsentative Verbindungstests. Bestätigen Sie, dass erlaubte Kommunikation geschäftlich begründet ist und unnötige Pfade entfernt oder genehmigt wurden.
## Endpunktbestand und Konfiguration prüfen
Ermitteln Sie Endpunkte nach Typ, Eigentümer, Standort, Betrieb und Verwaltungsstatus. Berücksichtigen Sie Laptops, Server, mobile Arbeitsplätze, virtuelle Desktops und Spezialgeräte. Vergleichen Sie Inventar mit Assetverwaltung, Identitätsdaten, Netzbeobachtungen und Endpunktverwaltung. Unbekannte Geräte können Patchen, Überwachung und Vorfallreaktion entgehen.

Baselines sollen zum Zweck und Risiko des Geräts passen. Prüfen Sie, wo angemessen, Secure Boot, lokale Konten, Administrationsrechte, Host-Firewall, Speicherschutz, Protokollierung, Software und Fernverwaltung. Vergleichen Sie den beobachteten Zustand mit genehmigten Anforderungen. Ausnahmen brauchen Eigentümer, Begründung, kompensierende Schutzmaßnahmen und Prüftermin.

Endpunktschutz kann Bedrohungen verhindern, erkennen oder darauf reagieren. Die Wirksamkeit hängt von Abdeckung, Konfiguration, Aktualisierung, Richtlinie und betrieblicher Reaktion ab. Stichproben sollten Agentenzustand, Richtlinienzuweisung, Telemetrie und Warnungsbearbeitung bestätigen. Suchen Sie nach Geräten, die offline, ausgeschlossen, veraltet oder unvollständig melden. Ein zentraler Gesundheitswert kann gerade die wichtigsten Endpunkte verdecken.
## Netzwerkkontrollen und Fernzugriff bewerten
Prüfen Sie, wie entfernte Nutzer und Administratoren verbunden werden. Untersuchen Sie Identitätsprüfung, Gerätekontrolle, Zugriffsumfang, Sitzungssteuerung, Protokollierung und Beendigung. Können Nutzer genehmigte Gateways umgehen oder direkt sensible Services erreichen? Bewerten Sie die Zulassung nicht verwalteter Geräte einschließlich verfügbarer Daten und Funktionen.

Netzwerkgeräte und Sicherheitsdienste brauchen gesteuerte Konfiguration und Änderungen. Prüfen Sie Administrationszugriff, Konfigurationssicherungen, Firmware- oder Softwarepflege, Überwachung und Notfalländerungen. Vergleichen Sie Stichproben mit Genehmigungen und tatsächlicher Konfiguration. Gemeinsame Gerätekennungen oder nicht verfolgte Regeländerungen erschweren Prävention und Untersuchung.

Untersuchen Sie Filterung und Erkennung an relevanten Grenzen. Verstehen Sie das Kontrollziel und testen Sie repräsentative Regeln. Die bloße Existenz einer Firewall belegt keinen sicheren Verkehr. Prüfen Sie pauschale Erlaubnisregeln, befristete Ausnahmen, veraltete Objekte, offengelegte Verwaltungsoberflächen und Zuständigkeit für Regelrezertifizierung. Warnungen müssen Mitarbeitende mit Befugnis und Kontext erreichen.
## Patchen, überwachen und reagieren
Patchen verringert bekannte Schwächen, setzt aber Asset-Erkennung, Priorisierung, Test, Verteilung und Prüfung voraus. Untersuchen Sie, wie Updates ermittelt werden, nicht unterstützte Geräte behandelt und Aufschübe dokumentiert werden. Vergleichen Sie Patchberichte mit unabhängigem Inventar und Schwachstelleninformationen. Status „gesendet“ beweist keine erfolgreiche Installation.

Überwachung sollte Endpunkt- und Netzinformationen möglichst mit Identität, Anwendung und Bedrohungskontext verbinden. Ermitteln Sie Ereignisse, Priorisierung und verfügbare Untersuchungschronologie. Verfolgen Sie Stichproben von Erzeugung über Triage, Eindämmung und Eskalation bis Abschluss. Rückstand oder häufige Fehlalarme schwächen die Erkennung.

Verfahren zur Vorfallreaktion müssen verlorene Geräte, Schadsoftware, kompromittierte Konten, verdächtigen Verkehr und verwundbare Systeme abdecken. Bestätigen Sie, dass Teams Geräte isolieren, Belege sichern, Betrieb wiederherstellen und betroffene Eigentümer informieren können. Isolation kann Arbeit unterbrechen; Entscheidungsbefugnis und sichere Alternativen müssen klar sein.
| Kontrollaussage | Zu vergleichende Nachweise | Prüfungsrisiko |
| --- | --- | --- |
| Geräte werden verwaltet | Assetliste, Konsole, Netzbeobachtung | Unbekannte oder veraltete Endpunkte fehlen |
| Baselines gelten | Richtlinie und Gerätestichprobe | Ungeprüfte Ausnahmen umgehen Einstellungen |
| Fernzugriff ist gesteuert | Gatewayprotokolle und Regeln | Direkte Pfade umgehen Gerätekontrollen |
| Patches sind aktuell | Verteilung und Installationsprüfung | „Gesendet“ gilt fälschlich als installiert |
| Warnungen werden bearbeitet | Fälle und Reaktionszeiten | Ereignisse bleiben ohne Zuständigkeit |
## Den Fall des entfernten Laptops analysieren
Wählen Sie den Laptop und verfolgen Sie Nutzer, Verwaltung, Konfiguration, Sicherheitstelemetrie, Netzroute und Serverrechte. Ist er konform, und blockiert oder begrenzt die Richtlinie den Zugriff bei Abweichung? Prüfen Sie den konkreten Serverpfad statt einer allgemeinen Zusicherung, Fernzugriff sei sicher.

Bei einem nicht verwalteten Laptop bewerten Sie erreichbare Informationen und Risikoakzeptanz. Bei veralteter Telemetrie eines verwalteten Geräts prüfen Sie, ob die Durchsetzungslücke erkannt wird. Gibt es Warnungen, untersuchen Sie ihre Bearbeitung. Unterscheiden Sie fehlende technische Kontrollen von fehlenden Nachweisen und beschreiben Sie die Auswirkung auf die Prüfungssicherheit.

Eine belastbare Schlussfolgerung verknüpft Geräte- und Netzwerkkontrollen mit einem Sicherheitsziel. Empfehlungen können Inventarabgleich, Fernzugriffsbedingungen, Konfigurationsprüfung oder Zuständigkeit für Warnungen verbessern. Die Nachprüfung sollte technische Belege tatsächlicher Geräte und Verbindungen verwenden, nicht nur eine geänderte Richtlinie.
## Gerätezustand und Netzreichweite abgleichen
Vergleichen Sie den Verwaltungsstatus mit den Netzwerkentscheidungen. Wählen Sie als konform, nicht konform und unbekannt gekennzeichnete Geräte aus. Prüfen Sie Richtlinie, letzten Kontakt, Updatezustand und erreichbare Ressourcen. Wird ein nicht mehr meldendes Gerät eingeschränkt, oder bleibt es aufgrund eines alten Status vertrauenswürdig? Ausnahmen für Spezialgeräte sollten genehmigt und isoliert sein.

Netzregeln sollten nach dem Organisationsverfahren Eigentümer, Zweck, Quelle, Ziel, Dienst und Prüftermin haben. Prüfen Sie befristete Regeln nach ihrem Ablaufdatum. Vergleichen Sie kritische Pfade mit genehmigten Diagrammen und Anwendungsabhängigkeiten. So kann eine großzügige, ursprünglich zur Fehlersuche eingerichtete Regel auffallen.
## Grenzänderungen nach Vorfällen prüfen
Nach einem Sicherheitsereignis oder Netzentwurf prüfen Sie, ob temporäre Routen und Geräteausnahmen entfernt oder genehmigt verlängert wurden. Vergleichen Sie aktive Regeln mit Änderungsnachweis und lassen Sie den Serviceeigentümer den Geschäftszweck erläutern. Eine berechtigte Notfallreaktion kann eine Offenlegung schaffen, die ihren Zweck überdauert.
:::exam-lens Den Endpunkt bis zur geschützten Ressource verfolgen
Bewerten Sie Inventar, Konfiguration, Netzpfade, Fernzugriff, Patchen, Überwachung und Reaktion. Prüfen Sie das Zusammenspiel der Kontrollen anhand von Geräte- und Verbindungsnachweisen.
:::
