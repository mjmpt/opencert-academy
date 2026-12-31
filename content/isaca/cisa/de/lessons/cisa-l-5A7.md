---
id: cisa-l-5A7
exam: cisa
lang: de
title: Governance der Public-Key-Infrastruktur bewerten
summary: Das Zertifikat eines Kundenportals läuft während einer Übergabe ab. Ein weiteres Zertifikat wurde für den falschen Dienst ausgestellt, weil dieselbe Person beantragte und genehmigte.
---
:::brief Arbeitssituation
Das Zertifikat eines Kundenportals läuft während einer Verlängerungsübergabe ab. Ein internes Zertifikat wurde für den falschen Dienst ausgestellt, weil Antragsteller und Genehmiger dieselbe Person waren. Kunden sehen Verbindungsfehler und der Betrieb kennt nicht alle betroffenen Systeme.
:::
## Rollen und Vertrauen in PKI verstehen
Public Key Infrastructure (PKI) unterstützt Lebenszyklus und Nutzung öffentlicher Schlüsselzertifikate und zugehörigen kryptografischen Materials. Je nach Gestaltung kann sie Identität belegen, Kommunikation schützen oder Signaturen unterstützen. Ein Zertifikat bindet öffentlichen Schlüssel an Identität oder Attribute unter festgelegten Regeln. Vertrauen hängt von Aussteller, Validierung, Status, Schlüsselkontrolle und Verhalten des nutzenden Systems ab.

Kartieren Sie das Zertifikatssystem: interne und externe Zertifizierungsstellen, Registrierung, Inventar, Anwendungen, Geräte, Nutzer und Vertrauensstellen. Berücksichtigen Sie automatisierte Dienste und Anbieterzertifikate. Welche Zertifikattypen unterstützen Kundendienst, Authentifizierung, Codesignatur, E-Mail, Gerätevertrauen oder interne Kommunikation?

Der Portalausfall zeigt, warum Inventar Zertifikat, Serviceeigentümer und Verlängerungsverantwortung verbinden muss. Eine Liste mit Seriennummern ohne System, Eigentümer, Zweck und Ablauf hilft wenig. Das falsch ausgestellte Zertifikat wirft eine andere Frage auf: Haben Identitätsprüfung und Genehmigung eine falsche Zuordnung verhindert?
## Ausstellung und Identitätsprüfung prüfen
Zertifikatanträge müssen authentifiziert und berechtigt sein. Untersuchen Sie, wie Antragsteller verifiziert, Identität oder Dienst bestätigt, Zweck genehmigt und Zertifikatsattribute beschränkt werden. Folgt die ausstellende Stelle dokumentierten Regeln, und prüft eine unabhängige Person sensible Anträge?

Verfolgen Sie ausgestellte Zertifikate vom Antrag über Genehmigung bis zur Bereitstellung. Vergleichen Sie Subjekt, Zweck, Schlüsselverwendung, Gültigkeit und Zielsystem mit der Genehmigung. Prüfen Sie abgelehnte, erneuerte, widerrufene und außergewöhnliche Anträge. Ein technisch gültiges Zertifikat kann ungeeignet sein, wenn es den falschen Dienst bezeichnet oder unbeabsichtigtes Vertrauen erlaubt.

Untersuchen Sie Registrierungsoberflächen und Automatisierung. Automatisierung verringert manuelle Fehler, doch zu weit gefasste Vorlagen oder Dienstidentitäten ermöglichen falsche Ausstellung. Prüfen Sie Vorlagenänderungen, Antragsrechte, Protokolle und Schutz gegen unbefugte Anträge. Ausstellungsaufzeichnungen müssen geschützt und durchsuchbar sein.
## Schlüssel, Zertifikate und Widerruf steuern
Private Zertifikatsschlüssel brauchen passenden Schutz. Wo werden sie erzeugt, gespeichert, genutzt, kopiert, gesichert und vernichtet? Prüfen Sie, ob Hardware- oder Softwareschutz dem Risiko entspricht und Administratoren Schlüssel exportieren können. Getrennte Schlüsselverwaltung und Zertifikatsgenehmigung kann Missbrauch mindern.

Verlängerung und Ablauf brauchen Zuständigkeit, Warnung, Eskalation und getestete Verfahren. Erreichen Meldungen sowohl Serviceeigentümer als auch Betrieb? Untersuchen Sie verlorene, kompromittierte, falsch ausgestellte oder unnötige Zertifikate. Widerruf muss den nutzenden Systemen so mitgeteilt werden, dass zeitnahe Reaktion möglich ist.

Wie prüfen Anwendungen Gültigkeit und Status? Eine Zertifizierungsstelle kann Statusinformationen veröffentlichen, doch Clients können Abruf oder Durchsetzung versäumen. Prüfen Sie Konfiguration und Belege kritischer Systeme. Berücksichtigen Sie Zwischenspeicherung, unerreichbare Prüfstellen und Verhalten bei Netzausfall. Ein Status „widerrufen“ beweist keine wirksame Sperre.
## Dienstabhängigkeiten und Lebenszyklus testen
Verfolgen Sie das Portalzertifikat von Inventar, Eigentümer, Zertifizierungsstelle und Verlängerung über Bereitstellung und Überwachung bis zur Nutzerverbindung. Berücksichtigen Sie DNS, Lastverteiler, APIs, mobile Anwendungen und externe Vertrauensspeicher. Passt die Zertifikatsidentität zu den tatsächlich verwendeten Endpunkten?

Eine Übergabe kann scheitern, weil eine Meldung ignoriert, ein Schlüssel am falschen System erzeugt, Genehmigung verzögert oder Bereitstellung unvollständig ist. Untersuchen Sie Zeitablauf und tatsächliche Kontrolllücke. Verifizieren Sie Konfiguration nach Bereitstellung und testen Sie Nutzerweg. Machen Sie eine Einzelperson nicht verantwortlich, wenn Belege einen Prozessfehler zeigen.

Lebenszyklusregeln decken geplante und dringende Änderungen ab. Ein Zertifikat braucht Ersatz nach Anwendungsänderung, vermuteter Kompromittierung oder Umstrukturierung. Prüfen Sie die Entfernung veralteter Zertifikate und die Ermittlung abhängiger Systeme vor Widerruf. Entfernen ohne Abhängigkeitsanalyse kann Ausfall verursachen; kompromittierten Schlüssel behalten schafft Sicherheitsrisiko.
| PKI-Kontrolle | Prüfungsnachweis | Prüfungsrisiko |
| --- | --- | --- |
| Identitätsprüfung | Antrag und Genehmigung | Antragsteller genehmigt eigene Dienstidentität |
| Zertifikatinventar | Eigentümer, Zweck, System, Ablauf | Abhängigkeiten sind bei Verlängerung unbekannt |
| Schlüsselkontrolle | Speicher-, Zugriffs- und Sicherungsnachweise | Privater Schlüssel ist breit exportierbar |
| Statusbehandlung | Widerruf und Validierungsverhalten | System ignoriert Statusfehler |
| Verlängerungsüberwachung | Warnung und Eskalation | Ablaufmeldung hat keinen Eigentümer |
## Sicherheit und Governance bewerten
Prüfen Sie Richtlinie, Zertifikatpraxis, Betriebsverfahren, Anbietervereinbarungen und regelmäßige Prüfung. Versteht die Leitung Vertrauensmodell und Folgen einer kompromittierten Ausstellungsstelle? Vorfallreaktion muss vermutete Schlüsselkompromittierung und Falschausstellung mit Eindämmung, Kommunikation, Ersatz und Analyse behandeln.

Nutzen Sie verschiedene Nachweise. Inventar zeigt aufgezeichneten Umfang, Konfiguration tatsächliche Bereitstellung, Ausstellungsprotokolle Prozessaktivität und Vorfälle Betriebsschwächen. Vergleichen Sie diese Quellen auf Lücken und veraltete Einträge. Ziehen Sie wichtige öffentliche Dienste und interne Fälle verschiedener Eigentümer heran.

Im Szenario stellen Sie Ursache des Ablaufs fest, Reichweite der Falschausstellung und Wirksamkeit der Genehmigung. Unterscheiden Sie Einzelfehler von Lebenszyklusschwäche. Empfehlungen können Zuständigkeit klären, sensible Freigabe trennen, Ablaufwarnungen testen und Inventar mit Bereitstellungen abgleichen.
## Dienstverantwortung und Verlängerungssignale prüfen
Zertifikatsüberwachung muss technische Warnung mit Serviceeigentümer und Handlung verbinden. Verfolgen Sie Ablaufmeldung, Bestätigung, Antrag, Genehmigung, Bereitstellung und Nachtest. Schwellen müssen Zeit für Anbieter- oder Änderungsverfahren lassen. Eine Nachricht an ein stillgelegtes Postfach ist keine wirksame Kontrolle.

Bei extern verwalteten Zertifikaten prüfen Sie die Arbeitsteilung. Wer bestätigt Identität, kontrolliert privaten Schlüssel, verlängert, installiert und reagiert auf Kompromittierung? Kontakt- und Eskalationswege im Vertrag müssen aktuell sein. Vergleichen Sie ein Inventarzertifikat mit einem aktiven Dienst, um veraltete Angaben oder undokumentierte Bereitstellungen zu finden.
## Widerrufsverhalten untersuchen
Wählen Sie ein widerrufenes oder stillgelegtes Zertifikat und verfolgen Sie, wie nutzende Systeme vom Vertrauensverlust erfuhren. Prüfen Sie erfolgreichen Statusabruf und Einfluss zwischengespeicherter Prüfung. Bestätigen Sie, dass abhängige Dienste das alte Merkmal nicht weiter akzeptierten, nachdem es gesperrt sein sollte.
Ein Widerrufstest sollte den gesamten Weg vom Entscheid bis zum abhängigen Dienst abdecken. Wählen Sie ein Testzertifikat, erfassen Sie den Widerrufszeitpunkt und prüfen Sie, wann Verzeichnis, Statusdienst und Anwendung die Änderung erkennen. Wenn ein Dienst bei Nichterreichbarkeit des Statusservers standardmäßig vertraut, ist das eine bewusste Verfügbarkeits- und Sicherheitsentscheidung. Prüfen Sie, ob Eigentümer diese Einstellung genehmigt haben und ob ein Alarm auslöst. Kontrollieren Sie außerdem, ob abgelaufene Zertifikate, nicht mehr genutzte Schlüssel und veraltete Vertrauensanker aus der Umgebung entfernt werden.
:::exam-lens Vertrauen vom Antrag bis zum nutzenden System verfolgen
Bewerten Sie Identitätsprüfung, Ausstellung, Schlüsselverwahrung, Inventar, Verlängerung, Widerruf, Überwachung und Vorfallreaktion. PKI-Prüfungssicherheit hängt von korrekter Bindung und durchgängiger Verwaltung ab.
:::
