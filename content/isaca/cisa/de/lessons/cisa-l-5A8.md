---
id: cisa-l-5A8
exam: cisa
lang: de
title: Cloud- und virtualisierte Umgebungen prüfen
summary: Das Team nimmt an, der Cloudanbieter sichere die Plattform. Öffentlicher Speicherzugriff und ungeprüfte Adminrollen legen Kundendateien offen.
---
:::brief Arbeitssituation
Ein Team nimmt an, der Anbieter sichere die gehostete Plattform. Öffentlicher Speicherzugriff und ungeprüfte Administratorrollen legen Kundendateien außerhalb der beabsichtigten Servicegrenze offen. Der Vertrag verweist auf Anbieterkontrollen, während das Anwendungsteam Konfiguration für Anbieterpflicht hält.
:::
## Service- und Verantwortungsgrenze bestimmen
Cloud- und virtualisierte Umgebungen verändern Bereitstellung, Betrieb und gemeinsame Nutzung von Infrastruktur. Ermitteln Sie Servicemodell, Bereitstellung, Assets, Daten, Identitäten, Schnittstellen und Betriebszuständigkeiten. Bezeichnungen wie Public oder Private Cloud legen allein nicht fest, wer eine Kontrolle ausführt.

Dokumentieren Sie das Modell gemeinsamer Verantwortung für den konkreten Dienst. Wer verwaltet Gebäude, Hypervisoren, Betriebssysteme, Netz, Identität, Anwendungscode, Daten, Konfiguration und Vorfallreaktion? Zuständigkeiten unterscheiden sich bei Infrastruktur-, Plattform- und Softwarediensten sowie zwischen Anbieterangeboten. Vergleichen Sie Vertrag und Anbieterunterlagen mit tatsächlicher Architektur.

Im Szenario kann der Kunde Speicherzugriff und Administratorrollen selbst konfigurieren, obwohl der Anbieter die Plattform betreibt. Verfolgen Sie Konfiguration und Vertrag. Ein Prüfbericht des Anbieters deckt nicht automatisch Kundenidentität, Datenklassifikation und Zugriffsrichtlinien ab.
Definieren Sie, wie Konten und Projekte stillgelegt werden. Teamwechsel kann verwaiste Speicher oder Dienstidentitäten hinterlassen, obwohl zentrale Anwendung abgeschaltet wurde. Prüfen Sie Eigentümerwechsel, Datenaufbewahrung, Schlüsselzugriff und Entfernung öffentlicher Endpunkte. Vergleichen Sie abgerechnete Ressourcen mit Inventar und genehmigtem Geschäftsbedarf. Eine Ressource ohne verantwortliche Person ist schwer zu patchen, zu überwachen oder bei Vorfall zu schließen.

## Governance und Architektur prüfen
Führen Sie ein Inventar von Konten, Abonnements, Mandanten, Regionen, Projekten, virtuellen Maschinen, Containern, verwalteten Diensten, Speicher und Netzverbindungen. Weisen Sie Geschäfts- und Technikverantwortliche zu. Vergleichen Sie zentrale Listen mit Anbieterkonsole, Abrechnung, Infrastructure-as-Code und Netzbeobachtung. Unbekannte oder verlassene Ressourcen bleiben womöglich offengelegt und verursachen Kosten.

Prüfen Sie Genehmigung neuer Dienste und Änderungen. Vorlagen und Infrastructure-as-Code fördern Konsistenz, benötigen aber kontrollierte Quellen, Prüfung, Tests, Bereitstellungsrechte und Erkennung von Abweichungen. Vergleichen Sie Zielkonfiguration und bereitgestellten Zustand. Notfalländerungen in der Konsole können nicht dokumentierte Abweichungen erzeugen.

Bewerten Sie Netz- und Vertrauensgrenzen: öffentliche Endpunkte, Ein- und Ausgangsregeln, private Verbindung, Administration, Arbeitslasttrennung und gemeinsame Dienste. Virtuelle Netze und Container schaffen logische Isolation, deren Durchsetzung zu belegen ist. Verwaltungsoberflächen sollen nur über genehmigte Pfade erreichbar sein.
Prüfen Sie auch Identitätsföderation und Notzugriff. Zentraler Anbieter kann den Zugang zu mehreren Cloudkonten bündeln. Bestimmen Sie, ob Notfallkonten getrennt geschützt, überwacht und getestet sind. Prüfen Sie, ob ein kompromittierter Administrator Berechtigungen in anderen Mandanten verändern kann und ob Meldungen diese Grenze überschreiten. Eine Sicherheitsbehauptung für Plattformebene deckt kundenspezifische Rollen nicht ab.

## Identitäts-, Daten- und Arbeitslastkontrollen bewerten
Cloudidentitäten können weitreichenden Zugriff gewähren. Prüfen Sie Adminrollen, Gruppen, Dienstidentitäten, Verbundzugriff und privilegierte Aktionen. Sind Rechte genehmigt, minimal, überwacht und zeitnah entzogen? Vergleichen Sie Identitätsanbieter mit Berechtigungen in Plattformen und Anwendungen.

Datenschutz umfasst Klassifikation, Ort, Zugriff, Verschlüsselung, Schlüsselverwaltung, Sicherung, Aufbewahrung und Löschung. Verfolgen Sie Beispieldaten von Erzeugung bis Speicherung und Freigabe. Ist öffentlicher Zugriff beabsichtigt und genehmigt? Erkennen Warnungen unerwartete Offenlegung? Können Protokolle zeigen, wer Zugriff wann änderte?

Virtuelle Maschinen, Container und verwaltete Arbeitslasten benötigen sichere Images, Patches, Konfiguration, Schwachstellenbehandlung und Laufzeitüberwachung. Prüfen Sie Erstellung, Scan, Genehmigung und Erneuerung von Basisimages. Wo liegen Geheimnisse, haben Arbeitslasten übermäßige Rechte? Auch ein kurzlebiger Container kann wertvolle Daten lesen oder bösartigen Code ausführen.
Gehen Sie bei einer Datenprobe über die Speicheroberfläche hinaus. Prüfen Sie, ob Kopien, exportierte Dateien und Sicherungen dieselbe Klassifikation und Zugriffsregel erhalten. Ein Objekt kann privat sein, während ein Download in einen unverwalteten Ordner gelangt. Ermitteln Sie, ob Richtlinien Ereignisse bei Freigabe, Rollenänderung und Datenexport erzeugen und ob das Team sie tatsächlich untersucht.

## Überwachung und Widerstandsfähigkeit untersuchen
Überwachung soll je nach Risiko Steuerungsebene, Ressourcenkonfiguration, Arbeitslast, Identität und Serviceergebnis erfassen. Prüfen Sie Protokollabdeckung, Aufbewahrung, Zugriff, Warnschwellen, Zuständigkeit und Einbindung in Vorfallmanagement. Anbieterprotokolle helfen, doch Zugriff und Aufbewahrung müssen für eigene Anforderungen genügen.

Wie funktioniert Vorfallreaktion über die Kundengrenze hinweg? Vertrag und Betrieb müssen Meldung, Belegzugriff, Eindämmungsbefugnis und Kommunikation klären. Können Teams betroffenes Konto oder Region erkennen und bestimmen, wer handeln kann? Eine Statusseite sagt nicht zwingend, ob eine konkrete Kundenarbeitslast kompromittiert ist.

Prüfen Sie Sicherung und Wiederherstellung über Regionen oder Anbieter, soweit relevant. Replikation, Snapshots und Haltbarkeitszusagen ersetzen keinen Wiederherstellungstest. Sind Kennungen, Netzwege, Kapazität und Anwendungsabhängigkeiten verfügbar, falls primäres Konto oder Steuerungsebene betroffen ist? Prüfen Sie Portabilität und Ausstieg.
| Cloud-Prüfungsbereich | Nachweis | Prüfungsfrage |
| --- | --- | --- |
| Verantwortung | Vertrag, Servicemodell, Kontrollmatrix | Wer konfiguriert jede Schutzmaßnahme? |
| Inventar | Anbieterunterlagen und Eigentümerliste | Werden unbekannte Ressourcen erkannt? |
| Identität | Rollen, Freigaben, Zugriffsprotokolle | Sind privilegierte Änderungen zuordenbar? |
| Konfiguration | Vorlagen und bereitgestellter Zustand | Werden Offenlegung und Abweichung erkannt? |
| Widerstandsfähigkeit | Wiederherstellung und Ausstiegsplan | Gelingt Wiederherstellung außerhalb des Normalbetriebs? |
## Offen gelegten Speicher prüfen
Ermitteln Sie Speicherressource, Datenklassifikation, öffentlichen Zugriff, Zugriffshistorie und Eigentümer. Entstand die Offenlegung durch Voreinstellung, Änderung, geerbte Rolle oder Missverständnis? Prüfen Sie Zeitlinie und Warnungen. Wer konnte und musste die Einstellung ändern?

Ziehen Sie vergleichbare Speicherressourcen heran, um die Reichweite festzustellen. Vergleichen Sie Richtlinie mit bereitgestellter Konfiguration und prüfen Sie Aktualität von Ausnahmen. Bewerten Sie, ob Daten tatsächlich abgerufen wurden. Unterscheiden Sie bestätigten Zugriff von Offenlegung ohne Zugriffsnachweis. Sichern Sie relevante Aufzeichnungen nach Vorfallverfahren.

Die Schlussfolgerung erklärt Verantwortlichkeitslücke, Konfigurationsschwäche und Kundenrisiko. Empfehlungen können Eigentum klären, genehmigte Vorlagen erzwingen, öffentlichen Zugriff entdecken, Adminrechte prüfen und Reaktion testen. Nachprüfung kontrolliert echte Anbieterparameter und Überwachungsbelege.
## Identitäts- und Konfigurationsnachweise abgleichen
Wählen Sie eine hoch privilegierte Cloudidentität und verfolgen Sie Eigentümer, Ursprung, Rechte, Genehmigung, Aktivität und Prüfung. Vergleichen Sie Plattformrollen mit Verzeichnisgruppen und Zugriffsvorgang. Laufen temporäre Rechte ab, sind Notfalländerungen sichtbar? Ein Rollenname kann Rechte aus verschachtelten Gruppen verbergen; bewerten Sie effektiven Zugriff.

Vergleichen Sie Vorlagen im Repository mit bereitgestellten Ressourcen. Prüfen Sie Abweichungswarnungen und Ausnahmen. Wird Abweichung behoben, die Vorlage aktualisiert oder begründet akzeptiert? Bei Notfalländerungen verifizieren Sie nachträgliche Prüfung und dass künftige Bereitstellung wichtige Korrekturen nicht unbemerkt rückgängig macht.
## Mandantentrennung und Kontowiederherstellung prüfen
Sind Entwicklungs-, Test- und Produktionsressourcen administrativ getrennt? Könnte kompromittierte Arbeitslast auf andere Projekte zugreifen? Prüfen Sie kontenübergreifende Rollen, gemeinsame Images, Bereitstellungspipelines und Verwaltungsnetze. Bei verwalteten Diensten klären Sie, welche Isolationszusagen prüfbar sind und welche unabhängige Prüfung verfügbar ist.

Untersuchen Sie Wiederherstellung nach Administratorkompromittierung. Sie kann von E-Mail, Verbundidentität, Abrechnungskontakten oder Anbietersupport abhängen. Kontakte müssen aktuell, geschützt und den Reagierenden bekannt sein. Üben Sie den Weg ohne Produktionsänderung, damit Zuständigkeit und Anbieterkontakt unter Druck geklärt sind.
:::exam-lens Konfigurierte Kontrollen über die Servicegrenze hinweg testen
Bewerten Sie Verantwortung, Inventar, Identität, Daten, Arbeitslast, Überwachung und Wiederherstellung. Anbieterprüfung und Kundenkonfiguration sind gemeinsam für den jeweiligen Dienst zu beurteilen.
:::
