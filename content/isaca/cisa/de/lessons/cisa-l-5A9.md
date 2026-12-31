---
id: cisa-l-5A9
exam: cisa
lang: de
title: Sicherheit mobiler, drahtloser und IoT-Geräte bewerten
summary: Ein Feldsensor nutzt WLAN mit altem gemeinsamen Kennwort. Eigentümer kennt weder Updateunterstützung des Herstellers noch Isolierbarkeit des Geräts.
---
:::brief Arbeitssituation
Ein Feldsensor nutzt eine drahtlose Verbindung und ein altes gemeinsames Kennwort. Der Eigentümer weiß nicht, ob der Hersteller noch Sicherheitsupdates liefert oder das Gerät isoliert werden kann. Der Sensor stützt einen Geschäftsprozess, fehlt jedoch im zentralen Endpunktinventar.
:::
## Geräte- und WLAN-Risiko verstehen
Mobile, drahtlose und Internet-of-Things-Geräte (IoT) erweitern Informationssysteme über verwaltete Computer und Server hinaus. Sie sind tragbar, physisch exponiert, vom Anbieter betrieben, zeitweise verbunden oder schwer aktualisierbar. Sicherheit hängt von Gerät, Anwendung, Netz, Verwaltungsdienst, Daten und physischer Umgebung ab.

Ermitteln Sie Gerätebestand und Zweck. Berücksichtigen Sie Smartphones, Tablets, robuste Feldgeräte, Sensoren, Kameras, Steuerungen, Wearables und verbundene Produkte mit Organisationsdaten. Wer besitzt sie, wo arbeiten sie, woran sind sie angeschlossen und welche Tätigkeit hängt davon ab? Unbekannte Geräte umgehen womöglich Patchen und Überwachung.

Der Feldsensor fehlt im Inventar. Verfolgen Sie Beschaffung, Bereitstellung, Netzanmeldung, Herstellersupport und Datenfluss. Kann er Sicherheit, Betrieb, Kundeninformationen oder andere Systeme beeinflussen? Kleine Bauform bedeutet kein kleines Risiko, wenn ein kompromittiertes Gerät Messwerte verändert oder als Brücke in ein vertrauenswürdiges Netz dient.
## Mobile Geräteverwaltung bewerten
Prüfen Sie Registrierung, Eigentumsmodell, Konfiguration, Anwendungen, Verschlüsselung, Authentifizierung, Fernzugriff, Updates und Verlustreaktion. Unterscheiden Sie Organisationsgeräte von privaten Geräten, da Verwaltung und Datenschutz abweichen. Nutzende müssen Regeln verstehen und Ausnahmen dokumentiert sein.

Die Verwaltung soll Konformität erkennen und angemessen handeln können. Werden veraltete Geräte, nicht unterstützte Systeme, gerootete Geräte und fehlende Verwaltungsprofile erkannt? Wie ändert sich Zugriff bei Verlust, Austritt einer Person oder Ende eines Anbieterauftrags?

Prüfen Sie, wie geschäftliche und private Daten getrennt sind. Untersuchen Sie Umfang und Freigabe einer Fernlöschung, Sicherung, lokalen Speicher und Supportzugriff. Schutz muss Datenschutz- und Arbeitsanforderungen beachten. Ein Gerät ist nicht allein deshalb verwaltet, weil eine Verwaltungsanwendung installiert wurde.
## WLAN-Zugriff und Segmentierung prüfen
Kartieren Sie WLAN-Netze, Zugangspunkte, Authentifizierung, Gästezugriff, Verwaltungswege und Verbindungen zu kabelgebundenen Ressourcen. Sind Geschäft, Gäste, Betriebstechnik und Gerätenetze nach Risiko getrennt? Prüfen Sie repräsentative Pfade oder technische Belege der Trennung.

Wie werden Netzkennungen und Geräteidentitäten angelegt, geändert und widerrufen? Gemeinsame Kennwörter erschweren Zuordnung und selektive Entfernung. Können Altgeräte stärkere Authentifizierung, oder bestehen kompensierende Netzbeschränkung und Überwachung? Versteckte SSID oder abgelegener Standort sind kein bedeutender Schutz.

WLAN-Überwachung sollte unbefugte Zugangspunkte, ungewöhnliche Verbindungen und Richtlinienverstöße erkennen. Wer prüft Warnungen und kann handeln? Feldumgebungen haben begrenzte Bandbreite oder zeitweise Verbindung. Lücken zentraler Überwachung müssen verstanden und praktisch kompensiert werden.
## IoT-Lebenszyklus und Herstellersupport beurteilen
IoT-Geräte bleiben oft lange im Einsatz und bieten eingeschränkte Aktualisierung. Prüfen Sie Beschaffungsanforderungen, sichere Konfiguration, Updateweg, Schwachstellenmeldungen, Supportende und Ersatzplanung. Ist klar, wer Firmware verantwortet und wie Updates getestet und verteilt werden?

Untersuchen Sie Geräteidentität, Voreinstellungen, Kennwörter, Schnittstellen, Ports, Dienste und Fernadministration. Lassen sich Geräte eindeutig erkennen und unnötige Funktionen abschalten? Prüfen Sie reale Konfiguration oder verlässliche Belege statt Werbematerial.

Anbieterabhängigkeiten umfassen Dashboards, Apps, Update-Server, Datenverarbeitung und Supportzugriff. Vertrag und Architektur sollen Datennutzung, Vorfallmeldung, Zugriff, Aufbewahrung und Vertragsende regeln. Ein Anbieterdienst kann Ausfallpunkt oder Eintrittsweg in interne Systeme sein. Prüfen Sie Überwachung und Entfernung von Zugriff.
| Gerätefrage | Nachweis | Prüfungsfrage |
| --- | --- | --- |
| Inventar | Beschaffung, Netz- und Verwaltungsdaten | Kennt Eigentümer jedes verbundene Gerät? |
| Identität | Kennungs- und Bereitstellungsnachweis | Ist Aktivität einem Gerät zuzuordnen? |
| Updates | Herstellerhinweis und Verteilungsbeleg | Was geschieht nach Ende der Updates? |
| Netzpfad | Segmentierung und Verbindungstest | Erreicht das Gerät sachfremde Systeme? |
| Reaktion | Isolier- und Ersatzverfahren | Lässt sich ein kompromittiertes Gerät eindämmen? |
## Feldsensor-Szenario testen
Verfolgen Sie Identität, Netzsegment, Kommunikationsziele, Datensensibilität und Betriebsrolle des Sensors. Prüfen Sie Kennwörter und ob der Hersteller noch aktualisieren kann. Können Protokolle Konfigurationsänderungen zeigen? Lässt sich das Gerät isolieren, ohne gefährliche Unterbrechung?

Unterstützt es keine Updates, prüfen Sie dokumentierte Risikoannahme und kompensierende Maßnahmen wie eingeschränkten Netzpfad, überwachten Gateway oder Ersatzplan. Verifizieren Sie die tatsächliche Aktivität der Kontrollen. Eine undatierte Ausnahme ohne verantwortlichen Eigentümer löst Offenlegung nicht.

Werden Sensorwerte validiert, bevor sie Geschäftsentscheidungen beeinflussen? Ein Gerät kann plausible, aber manipulierte Werte senden. Vergleichen Sie Messungen mit Wartung und Folgeaktionen. Vorfallverfahren sollen Belege sichern und vertrauenswürdige Messung wiederherstellen.
## Risikobasierte Schlussfolgerung ziehen
Verbinden Sie Inventar-, Konfigurations-, WLAN-, Verwaltungs-, Anbieter- und Betriebsnachweise. Unterscheiden Sie technische Grenzen von Kontrollfehlern und Managemententscheidungen. Sind Eigentum und Support klar, Zugriff begrenzt und Überwachung sowie Reaktion rechtzeitig möglich?

Empfehlungen können Inventareigentum etablieren, gemeinsame Kennwörter ersetzen, Netzpfade beschränken, Updateunterstützung prüfen und Isolierung und Ersatz definieren. Nachprüfung testet Gerät und reale Verbindungen und bestätigt, dass Eigentümer Restrisiko versteht.
## Ende der Gerätelebensdauer planen
Support ist von Beschaffung bis Betrieb zu prüfen. Dokumentieren Sie Zusage, Updateweg, erwartete Nutzungsdauer und Ersatzkriterium. Eigentümer müssen erfahren, wenn Modell oder Firmware nicht mehr unterstützt wird. Nicht aufrüstbare Geräte brauchen Risikoannahme, Netzbeschränkung, Überwachung und finanzierten Ausstiegs- oder Ersatzplan.

Testen Sie Isolierung ohne unsichere Betriebsunterbrechung. Wer darf trennen, welcher Prozess hängt ab und wie wird nach Wiederanschluss Datenvertrauen bestätigt? Ein Wiederherstellungstest umfasst Anbietereskalation und alternative Messung oder manuelle Arbeit, wenn Ausfall Sicherheit oder Produktion beeinflusst.
Für einen Feldsensor prüfen Sie zuerst den Datenweg: Gerät, Funkzugangspunkt, Gateway, Managementdienst und Geschäftsanwendung. Ein Sensor kann verschlüsselt senden und trotzdem über ein Standardpasswort erreichbar sein oder ungeprüfte Firmware ausführen. Nehmen Sie eine Stichprobe der Geräteversionen und vergleichen Sie sie mit dem Hersteller-Supportstatus. Fragen Sie, wer Updates genehmigt und wie ein nicht patchbares Gerät isoliert wird. Bei WLAN untersuchen Sie, ob Gast- und Geräteverkehr getrennt sind und ob ein Verlust gemeldet wird. Ein Standort ohne zuverlässige Verbindung braucht ein Verfahren für lokale Datenhaltung und spätere Synchronisierung.
Prüfen Sie zusätzlich, wie ein verlorenes oder kompromittiertes Gerät aus der Ferne gesperrt wird und welche Daten lokal verbleiben. Eine Richtlinie allein beweist weder, dass ein Befehl zugestellt wurde, noch dass das Gerät die Sperre umgesetzt hat. Vergleichen Sie Verwaltungsprotokoll, letzten Kontakt und tatsächlichen Gerätestatus. Für Geräte, die lange offline bleiben, braucht der Eigentümer eine alternative Reaktion, etwa Widerruf von Zertifikaten und Segmentierung am nächsten Netzkontakt.
:::exam-lens Nicht traditionelle Endpunkte einbeziehen
Bewerten Sie mobile Verwaltung, WLAN, Geräteidentität, Lebenszyklus, Anbieterabhängigkeiten, Überwachung und Eindämmung. Ein Gerät gehört zur Sicherheitsgrenze, sobald es Daten verarbeitet oder Geschäftsdienste erreicht.
:::
