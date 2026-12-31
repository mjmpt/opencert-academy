---
id: cisa-l-5A6
exam: cisa
lang: de
title: Informationsverschlüsselung prüfen
summary: Kundendateien sind gespeichert verschlüsselt, doch dasselbe Administrationsteam kann Daten ändern und Schlüssel nutzen. Eine Schlüsselwiederherstellung wurde nie getestet.
---
:::brief Arbeitssituation
Ein Unternehmen verschlüsselt Kundendateien im Speicher. Dasselbe Administrationsteam kann Daten ändern und auf Schlüssel zugreifen. Niemand testete die Schlüsselwiederherstellung. Die Leitung behandelt die Verschlüsselungseinstellung als Beleg für Schutz während des gesamten Lebenszyklus.
:::
## Schutzwirkung der Verschlüsselung verstehen
Verschlüsselung wandelt Informationen so um, dass sie ohne passende kryptografische Schlüssel oder Mechanismen nicht verständlich sind. Sie kann Vertraulichkeit bei Speicherung und Übertragung schützen. Ihr Wert hängt von korrekter Implementierung, Schlüsselkontrolle, Endpunktschutz, Zugriff und Betrieb ab. Allein garantiert Verschlüsselung weder Integrität noch Schutz vor berechtigtem Missbrauch oder die Eignung eines Empfängers.

Bestimmen Sie Information, Bedrohung, Ort und Lebenszyklusphase. Daten können zwischen Systemen übertragen, auf Servern oder Geräten gespeichert oder in Sicherungen und Archiven gehalten werden. Welche Bedrohung soll Verschlüsselung mindern? Vollständige Datenträgerverschlüsselung kann bei Geräteverlust helfen, schützt jedoch nicht zwingend vor berechtigtem Nutzer oder schädlichem Prozess nach Anmeldung.

Die Aussage „im Speicher verschlüsselt“ lässt wesentliche Fragen offen. Sind Kopien und Exporte umfasst? Wer kann entschlüsseln? Kann ein Administrator Daten lesen? Wie werden sie bei Übertragung und Verarbeitung geschützt? Definieren Sie Grenzen und testen Sie eine Stichprobe, statt ein Produktetikett anzunehmen.
## Kryptografisches Design und Einsatz prüfen
Prüfen Sie genehmigte Algorithmen, Protokolle, Konfigurationen und Auswahlkriterien. Die Organisation soll aktuelle, geeignete Mechanismen gemäß Risiko und geltenden Anforderungen einsetzen. Erfinden Sie keine technischen Standards und unterstellen Sie nicht, dass ein Anbieterstandard passt. Vergleichen Sie reale Konfiguration mit genehmigter Architektur und maßgeblicher Anleitung.

Prüfen Sie, wo Verschlüsselung angewandt wird und wo Klartext vorliegt. Anwendungen können Felder verschlüsseln, Speicherschichten Volumes und Transportmechanismen Netzverbindungen. Jede Methode bringt andere Offenlegung und Betriebsfolgen. Können Daten in temporären Dateien, Protokollen, Caches, Exporten, Arbeitsspeicher oder nachgelagerten Systemen lesbar werden?

Beurteilen Sie Integrität gesondert. Verschlüsselung kann mit Verfahren zur Erkennung von Änderungen kombiniert sein. Verifizieren Sie, was die gewählte Methode tatsächlich leistet und wie die Anwendung sie prüft. Eine vertrauliche, aber unbemerkt veränderte Datei kann erhebliches Geschäftsrisiko darstellen.
## Eigentum und Lebenszyklus der Schlüssel regeln
Schlüsselverwaltung umfasst Erzeugung, Verteilung, Speicherung, Zugriff, Nutzung, Sicherung, Wechsel, Widerruf, Wiederherstellung und Vernichtung. Bestimmen Sie Schlüsselverwalter, Systemeigentümer, Administratoren und Genehmiger. Zuständigkeiten müssen vergeben sein und sensible Aktionen Spuren hinterlassen.

Schlüsselzugriff soll begrenzt und überwacht werden. Prüfen Sie gegebenenfalls getrennte Speicherung von Schlüssel und verschlüsselten Daten, getrennte Administrationsrollen und die Möglichkeit, dass eine Person Daten ändert und ohne Aufsicht entschlüsselt. Automatisierte Systeme benötigen manchmal Zugriff; eingeschränkte Dienstidentitäten und Überwachung können dann Schutz bieten.

Bewerten Sie Verlust- und Wiederherstellungsszenarien. Ohne Schlüssel sind verschlüsselte Informationen möglicherweise nicht wiederherstellbar. Zu breit zugängliche Wiederherstellungskopien können den Schutz entkräften. Prüfen Sie Ort, Zugriff, Verschlüsselung, Tests und Befugnis der Wiederherstellung. Verfahren müssen auch bei Ausfall normaler Identitäts- oder Verwaltungsdienste funktionieren.

Schlüsselwechsel braucht Begründung und Prozess. Wie werden alte Daten, Sicherungen, Replikate und abhängige Dienste behandelt? Ein Wechsel scheitert, wenn Anwendungen noch altes Material nutzen oder Archivdaten keinen Wiederherstellungspfad haben. Prüfen Sie Änderungsbelege und Ausnahmen.
## Implementierung und Betriebsnachweise testen
Wählen Sie Systeme aus und verfolgen Sie Information von Quelle über Speicherung, Übertragung und Sicherung bis zum berechtigten Zugriff. Prüfen Sie Konfiguration, Schlüsselrichtlinie, Zugriffsprotokolle, Änderungsfreigaben und Überwachung. Wo fachlich angemessen, bestätigen Sie aktive Verschlüsselung und eingeschränkten unberechtigten Zugriff. Genehmigte Tests dürfen Produktionsdaten nicht offenlegen oder verändern.

Vergleichen Sie Systeme mit Verschlüsselungspflicht mit realer Konfiguration und Inventar. Suchen Sie unverschlüsselte Ausnahmen, Altsysteme, Endpunkte, Exporte, Wechseldatenträger und Kopien bei Anbietern. Ausnahmen dokumentieren Daten, Grund, Dauer, kompensierende Schutzmaßnahmen und Risikoannahme.

Untersuchen Sie Warnungen und Vorfälle zu fehlender Verschlüsselung, Schlüsselzugriff, Zertifikatsablauf, Entschlüsselungsfehlern oder auffälliger Administration. Wie wird untersucht und Betrieb wiederhergestellt? Abgelaufene Zertifikate oder unerreichbare Schlüssel schaffen Verfügbarkeitsrisiko. Überwachung und Zuständigkeit müssen Vertraulichkeit und Kontinuität abdecken.
| Prüfungsfrage | Nachweis | Risiko bei offener Frage |
| --- | --- | --- |
| Welche Daten sind erfasst? | Klassifikation und Systeminventar | Wichtige Kopien bleiben außerhalb |
| Wer kann entschlüsseln? | Schlüsselregeln und Protokolle | Privilegierter Zugriff ist nicht zuordenbar |
| Sind Daten wiederherstellbar? | Getestete Schlüssel- und Sicherungswiederherstellung | Schlüsselverlust macht Datensätze unbrauchbar |
| Sind Ausnahmen gesteuert? | Genehmigung, Grund, Prüftermin | Temporäre Lücken werden dauerhaft |
| Passt Konfiguration zur Richtlinie? | Systemeinstellung und Änderung | Schutzbehauptung ist nicht umgesetzt |
## Unternehmensbeispiel analysieren
Ermitteln Sie Fähigkeiten des Administrationsteams: Kann es verschlüsselte Daten ändern, Entschlüsselungsschlüssel verwenden oder Protokollierung abschalten? Prüfen Sie Genehmigungen und Überwachung dieser Handlungen. Die Kombination kann betrieblich begründet sein, doch das Risiko muss verstanden und durch unabhängige Prüfung, eingeschränkte Rollen oder andere passende Kontrollen gemindert werden.

Eine Wiederherstellungsübung soll Anwendungs- und Geschäftsverantwortliche einbeziehen. Kann die Organisation ausgewählte Datensätze zugänglich machen und dabei Rechenschaft erhalten? Dokumentieren Sie, ob Testbedingungen die Produktion abbilden und Kopien ausgeschlossen waren. Ein ungetestetes Verfahren ist kein bewiesenes Können.

Die Schlussfolgerung nennt Stichproben, Schutzwirkung der Verschlüsselung und Abhängigkeit von Schlüsselsteuerung. Empfehlungen können Abdeckung, Trennung von Schlüsseln, Zugriffsprüfung, Überwachung, Wiederherstellungstest oder Ausnahmen betreffen. Nachprüfung bestätigt technische Konfiguration und Betrieb.
## Betriebs- und Wiederherstellungsabwägungen beurteilen
Wiederherstellungstests müssen Vertraulichkeit und Dienstkontinuität zeigen. Ein verantwortlicher Eigentümer wählt einen repräsentativen verschlüsselten Datenbestand, ruft den passenden Schlüssel genehmigt ab, stellt Daten kontrolliert wieder her und prüft den Zugriff berechtigter Rollen. Dokumentieren Sie Genehmigung und Übereinstimmung der wiederhergestellten Inhalte mit den erwarteten Datensätzen.

Prüfen Sie das Vorgehen bei mutmaßlich kompromittiertem Schlüssel. Es kann Nutzung einschränken, Ersatzmaterial ausgeben, Daten erneut verschlüsseln, abhängige Systeme aktualisieren und historische Datensätze zugänglich halten. Zuständigkeit und Reihenfolge müssen klar sein. Ein Wechselplan ohne Archivbetrachtung kann alte Geschäftsunterlagen unzugänglich machen.
Prüfen Sie Schlüssel auch im Kontext automatisierter Dienste. Anwendung kann Schlüsselzugriff für jedes Lesen benötigen, doch Rolle soll auf notwendige Vorgänge und Daten beschränkt bleiben. Vergleichen Sie Richtlinienrechte mit tatsächlichen Protokollen und Änderungen. Ungewöhnliche Entschlüsselungen, Export oder Anpassung von Zugriffsregeln müssen untersucht und gegebenenfalls eskaliert werden. Nach einem Notfallzugriff sollen Kennungen rotiert und Berechtigung erneut bestätigt werden.

:::exam-lens Schlüsselkontrolle und Chiffretext verfolgen
Bewerten Sie Abdeckung, Konfiguration, Schlüsselzyklus, privilegierten Zugriff, Wiederherstellung, Überwachung und Ausnahmen. Verschlüsselung schützt nur bei gesteuerten Schlüsseln und betrieblichen Abhängigkeiten.
:::
