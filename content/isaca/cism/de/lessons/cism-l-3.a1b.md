---
id: cism-l-3.a1b
exam: cism
lang: de
title: Mehrschichtige Sicherheitsarchitektur über den Dienstlebenszyklus anwenden
summary: Koordinieren Sie Identität, Informationsschutz, Überwachung und Wiederherstellung, damit Kontrollen zusammenwirken.
---
## Gestalten Sie Schutzschichten um ein gemeinsames Ziel

Mehrschichtige Architektur nutzt zusammenwirkende Schutzmaßnahmen über den Lebenszyklus eines Dienstes. Netztrennung begrenzt Wege, Identität bestimmt zulässige Aktionen, Datenregeln schützen Information, Überwachung schafft Nachweis und Wiederherstellung bringt vertrauenswürdigen Dienst zurück. Mehr Schichten bedeuten nicht automatisch mehr Sicherheit, wenn sie sich widersprechen oder niemand sie verantwortet.

Die Forschungsplattform hat Netzzonen, erlaubt aber lokale Exporte und gemeinsame Dienstidentitäten. Das sind Fehler in verschiedenen Ebenen. Netzlayout löst weder Datenumgang noch Verantwortung von Arbeitslasten. Die Universität bestimmt zuerst genehmigten Forschungsablauf und schützt ihn von Aufnahme bis Analyse und Export.

Ziel lautet: genehmigte Forschung erlauben, Informationen schützen und unbefugte Nutzung begrenzen. Bestimmen Sie Datenarten, Projektrollen, Partnerpflichten und Abhängigkeiten. Datenschutz und Fachverantwortliche legen Zwecke fest. Architektur setzt diese Entscheidung in Grenzen und Kontrollrollen um.

## Legen Sie Identität für Menschen und Arbeitslasten fest

Forschende erhalten Identitäten, die genehmigten Projekten und Rollen entsprechen. Zugriff folgt Zweck und Dauer. Projektleitung kann Mitgliedschaft freigeben, Dateneigentümer Zugang zu sensiblen Beständen. Zentraler Dienst authentisiert, aber jede Anwendung braucht passende Berechtigung und Nachweis.

Arbeitslasten benötigen eigene Identitäten statt geteilter Zugangsdaten. Ein Datenprozess erhält nur nötige Rechte für Zeitraum und Daten. Geheimnisse sind geschützt, Rotation und Sperre haben Eigentümer. Wird Pipelinekonto geteilt, lässt sich Aktion nicht sicher zuordnen und Kompromittierung betrifft mehrere Projekte.

## Schützen Sie Information bei Bewegung und Nutzung

Netzgrenzen reichen nicht, wenn Daten exportiert oder kopiert werden. Legen Sie genehmigte Speicher und Analysewerkzeuge fest. Begrenzen Sie lokale Kopien und dokumentieren Zweck, Empfänger und Löschung. Sensible Felder können getrennt, minimiert oder ersetzt werden, wenn Forschung sie nicht braucht.

Partnerdatei wird vor Aufnahme geprüft und einer Quelle zugeordnet. Export aus Projektbereich braucht Eigentümerfreigabe. Schutz folgt Daten zu Zwischenablagen und Backups. Kontrollieren Sie, ob abgeleitete Ergebnisse Personen oder sensible Fakten offenbaren können. Die Plattform muss erlaubte Arbeit ermöglichen, damit Forschende nicht auf persönliche Werkzeuge ausweichen.

## Lassen Sie Kontrollen zusammenwirken

Eine Kontrolle darf keine andere Ebene ungewollt umgehen. Starke Anmeldung hilft wenig, wenn geteiltes Pipelinekonto weiter Zugang hat. Netztrennung kann durch unkontrollierten Export umgangen werden. Stimmen Sie Rollen, technische Grenzen, Protokolle und Freigaben auf denselben Ablauf ab. Wenn eine Ebene ausfällt, darf Ersatzweg nicht stillschweigend Schutz entfernen.

| Ebene | Entwurfsfrage | Nachweis |
| --- | --- | --- |
| Identität | Welche Projektrolle erlaubt Aktion? | Rollenfreigabe und Zugriffsnachweis |
| Arbeitslast | Welche Pipelineidentität liest oder schreibt? | Kontoübersicht und Aktivitätsprotokoll |
| Daten | Wohin dürfen Datensätze und Ergebnisse? | Flusskarte und Exportentscheid |
| Überwachung | Wer prüft sensiblen Zugriff und Export? | Alarmregel und Prüfprotokoll |
| Wiederherstellung | Ist sauberer Projektraum wiederherstellbar? | Test und Integritätsprüfung |

## Verbinden Sie Überwachung und Wiederherstellung

Überwachung zeigt, ob Kontrollen arbeiten. Erfassen Sie Anmeldungen, Datenzugriff, Rollenänderung, Export und administrative Aktion. Ein Alarm ohne Verantwortliche und Reaktionsweg ist keine wirksame Schicht. Protokolle müssen menschliche und maschinelle Identität sowie Projektbezug verbinden.

Wiederherstellung umfasst Identität, Daten, Konfiguration und Forschungsablauf. Prüfen Sie saubere Arbeitsumgebung und verhindern Sie, dass alte Konten zurückkehren. Bestimmen Sie, ob Backups temporäre Exporte oder Dienstgeheimnisse enthalten. Fachverantwortliche nehmen restaurierten Zustand ab.

Neue Daten, Partnerschaft, Zweck oder Infrastruktur können Annahmen verändern. Prüfen Sie Design bei neuem Bestand, Projekterweiterung, Anbieterwechsel oder Umgehungsweg. Halten Sie Diagramme mit aktuellen Eigentümern und Umfang.

## Wenden Sie die Prüfungsperspektive an

Bei einer starken Ebene und verbleibender Lücke folgen Sie dem gesamten Weg. Berücksichtigen Sie Nutzer- und Arbeitslastidentität, Datenbewegung, Überwachung, Wiederherstellung und Zuständigkeit. Kontrollen sollen genehmigten Ablauf unterstützen und konkretes Risiko treffen.

Die beste Architektur macht genehmigte Wege nutzbar und verhindert unkontrollierte Alternativen. Sie weist Rollen an Grenzen zu und prüft Zusammenspiel. Netzdarstellung allein beweist keinen korrekten Datenumgang.

:::brief Exportdesign
Die Universität ersetzt geteilte Pipelinezugänge durch benannte Arbeitslastidentitäten, hält Analyse in Projekträumen und leitet Exporte zur Eigentümerprüfung. Eine Wiederherstellungsübung prüft Datenintegrität und Rechte vor Forschungsstart.
:::

## Prüfen Sie Zusammenspiel an einem repräsentativen Fall

Wählen Sie einen Forschungsfall mit Nutzer, Arbeitslast, Bestand, Export und Wiederherstellung. Verfolgen Sie alle Kontrollen. Projektmitgliedschaft erlaubt richtigen Raum, Pipeline liest nur erforderliche Daten, Export hält Eigentümerentscheidung fest und Protokoll verbindet Aktionen mit Person oder Arbeitslast.

Fragen Sie, was bei Ausfall einer Schicht geschieht. Fällt Identität aus, darf Administration Notweg nutzen, ohne geteiltes und unprotokolliertes Konto zu schaffen? Stoppt Export bei Ausfall der Protokollierung oder wird er sicher vorgemerkt? Nach Wiederherstellung: Wie werden Projektrollen geprüft? Antworten werden dokumentiert und getestet.

Bewerten Sie Ergebnisse mit Forschungsverantwortlichen, nicht nur Technik. Sichere Architektur, die genehmigte Analyse unmöglich macht, erzeugt informelle Umwege. Fachverantwortliche beurteilen Zweck und nötige Kontrollform. Sicherheit gestaltet diese mit und prüft Restrisiko gegen genehmigte Grenze.

Bei der Freigabe prüfen Sie nicht nur einzelne Kontrollkomponenten, sondern deren Zusammenspiel über den Ablauf. Ein Rollenmodell kann korrekt sein, während ein Exportdienst außerhalb der Projektverwaltung Dateien annimmt. Ein Protokoll kann vorhanden sein, aber keine Daten enthalten, die Aktionen mit Projekt und Identität verbinden. Die fachliche Abnahme sollte deshalb einen konkreten Vorgang nachvollziehen und die tatsächlich verfügbaren Belege benennen.

Ein Wiederherstellungstest prüft zusätzlich, ob nach Rückkehr die richtigen Projektmitglieder und Datenrechte gelten. Alte Rollen können in einer Kopie fortbestehen, auch wenn sie im Ursprung entfernt wurden. Bereinigen Sie solche Abweichungen vor der Nutzung. Der Dienstverantwortliche bestätigt Datenintegrität, die Projektleitung prüft Aufgaben und Sicherheit kontrolliert Zugriff und Protokollierung. Damit hat jede Ebene klare Abnahme.

Wenn eine Kontrolle mit dem Forschungsablauf kollidiert, suchen Sie eine sichere Alternative, die die genehmigte Arbeit unterstützt. Eine pauschale Sperre kann zu privaten Exportwegen führen. Eine offene Freigabe schafft dagegen neue Exposition. Fachbereich und Sicherheit bewerten Optionen gemeinsam, dokumentieren Grenzen und testen die ausgewählte Lösung mit einer repräsentativen Arbeitslast.

Freigabeprotokoll nennt Prüfer und offenen Nachweis.

Der Fachbereich hält die bestätigte Nutzung schriftlich fest.

Das Freigabeprotokoll nennt Prüfer, offenen Nachweis und verantwortliche Stelle.
