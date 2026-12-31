---
id: cisa-l-1A4
exam: cisa
lang: de
title: Kontrollen nach Zweck, Umfang und Abhängigkeit bewerten
summary: Ein Online-Kreditgeber nutzt automatisierte Zulassungsregeln, eine manuelle Warteschlange für Ausnahmen und einen
  nächtlichen Abgleich. Das Prüfungsteam muss bestimmen, was jede Kontrolle verhindern oder erkennen soll und ob sie zusammenwirken.
---
:::brief Arbeitssituation
Ein Online-Kreditgeber nutzt automatisierte Zulassungsregeln, eine manuelle Warteschlange für Ausnahmen und einen nächtlichen Abgleich. Das Prüfungsteam muss bestimmen, was jede Kontrolle verhindern oder erkennen soll und ob sie zusammenwirken.
:::

## Das Risiko erkennen, das eine Kontrolle behandelt

Eine Kontrolle ist eine Richtlinie, ein Prozess, eine Konfiguration oder Tätigkeit, die Wahrscheinlichkeit oder Auswirkung eines unerwünschten Ereignisses verändert. Der Auditor beginnt mit Risiko und Ziel und bewertet dann, ob die Kontrolle dazu passt. Der Name einer Kontrolle beweist nicht ihre Wirksamkeit. Eine „Vier-Augen-Freigabe“ klingt stark, hilft aber wenig, wenn dieselbe Person beide Schritte genehmigen kann oder das System nicht dokumentierte Überschreibungen zulässt.

Die automatisierten Zulassungsregeln des Kreditgebers können verhindern, dass bestimmte unzulässige Anträge weiterlaufen. Die manuelle Ausnahmewarteschlange leitet ungewöhnliche Fälle an berechtigte Prüfer. Ein nächtlicher Abgleich kann Unterschiede zwischen genehmigten Anträgen und ausgezahlten Krediten erkennen. Diese Kontrollen haben unterschiedliche Zwecke und greifen an verschiedenen Stellen. Die Prüfung sollte klären, wie sie voneinander abhängen.

Kontrollkategorien helfen beim Strukturieren. Sie ersetzen das Verständnis von System, Geschäftsprozess und Nachweisen nicht. Eine präventive Kontrolle kann ein Ereignis trotzdem nicht verhindern. Eine detektive Kontrolle kann ein Problem zu spät erkennen. Eine korrektive Kontrolle kann den Betrieb wiederherstellen, aber die Ursache unangetastet lassen. Bewerten Sie Gestaltung und Betrieb jeder Kontrolle im Verhältnis zu ihrem konkreten Risiko.

:::brief Die Ausnahme, die die Regel umging
Während einer Freigabe ändert ein Entwickler den Schwellenwert der Zulassungsregel. Die Regel blockiert gewöhnliche Anträge weiterhin, aber eine Notfallüberschreibung kann einen Kredit auszahlen, ohne dass er die manuelle Warteschlange durchläuft. Der tägliche Abgleich meldet den Unterschied am nächsten Morgen. Die präventive Regel ist nur ein Teil der Gestaltung. Der Auditor sollte Berechtigungen für Überschreibungen, Weiterleitung in die Warteschlange, Vollständigkeit des Abgleichs und zeitnahe Untersuchung der Ausnahme testen.
:::

## Nach der Funktion einordnen

Präventive Kontrollen sollen eine unerwünschte Handlung vor ihrem Eintritt verhindern. Beispiele sind Zugriffsbeschränkungen, erforderliche Freigaben, Eingabevalidierung und physische Barrieren. Detektive Kontrollen erkennen ein Ereignis oder einen Zustand während oder nach seinem Eintritt. Beispiele sind Abgleiche, Überwachungsalarme, Ausnahmeberichte und unabhängige Durchsichten. Korrektive Kontrollen stellen nach Entdeckung eines Problems einen Zustand wieder her oder verbessern ihn. Beispiele sind Backup-Wiederherstellung, Entzug unzulässiger Rechte und Behebung einer fehlerhaften Konfiguration.

Dieselbe Kontrolle kann mehrere Zwecke erfüllen. Ein Alarm kann eine Änderung erkennen und eine präventive Reaktion auslösen, wenn er einen unsicheren Vorgang blockiert. Ein Abgleich erkennt eine Differenz und trägt zur Behebung bei, wenn Mitarbeitende die Ursache untersuchen und Quelldaten korrigieren. Ordnen Sie Kontrollen nach ihrem tatsächlichen Verhalten und den Nachweisen ein, nicht nach einem starren Etikett.

Kontrollen können außerdem administrativ, technisch oder physisch sein. Administrative Kontrollen umfassen Richtlinien, Genehmigungen, Schulungen und zugewiesene Zuständigkeiten. Technische Kontrollen sind etwa Authentifizierung, Verschlüsselung, Validierung, Protokollierung und automatisierte Workflow-Regeln. Physische Kontrollen umfassen Schlösser, Barrieren, Umweltsensoren und Zutrittskarten. Ein vollständiger Prozess kombiniert oft mehrere Kategorien. Ein gesicherter Serverraum stellt nicht sicher, dass Datenbankadministratoren angemessene Zugriffe haben. Starke logische Zugriffe verhindern nicht, dass eine unberechtigte Person ein Gebäude betritt und Geräte manipuliert.

Eine weitere nützliche Unterscheidung ist die zwischen allgemeinen Kontrollen und Anwendungs- oder Prozesskontrollen. Allgemeine Kontrollen unterstützen den verlässlichen Betrieb von Technologie über mehrere Systeme hinweg. Dazu gehören Zugriffsverwaltung, Änderungssteuerung, Backups und Jobbetrieb. Anwendungskontrollen greifen innerhalb einer bestimmten Transaktion oder eines Systems. Sie können Felder validieren, Geschäftsregeln durchsetzen, Workflows steuern oder Ausgaben abgleichen. Ein schwacher allgemeiner Änderungsprozess kann die Zuverlässigkeit einer ansonsten gut gestalteten Anwendungskontrolle beeinträchtigen.

## Gestaltung vor Betrieb prüfen

Die Gestaltungsprüfung fragt, ob eine Kontrolle das Risiko behandeln könnte, wenn sie wie beschrieben umgesetzt wird. Die Implementierungsprüfung fragt, ob sie in der relevanten Umgebung vorhanden ist. Die Prüfung der Betriebswirksamkeit fragt, ob sie im Zeitraum konsistent funktioniert hat. Das sind getrennte Fragen. Eine dokumentierte Richtlinie kann eine geeignete Genehmigung beschreiben, aber das System erzwingt sie vielleicht nicht. Eine konfigurierte Regel kann eine Testtransaktion blockieren, obwohl Produktionsnutzer einen undokumentierten Umweg haben.

Beim Kreditgeber sollte eine Gestaltungsprüfung das Risiko unzulässiger Auszahlungen bis zu den Kontrollen zurückverfolgen, die es einschränken sollen. Ermitteln Sie, wer Schwellenwerte ändern und Überschreibungen nutzen darf, welche Nachweise für Ausnahmen nötig sind und welche Abgleiche nicht zugeordnete Auszahlungen aufdecken sollen. Prüfen Sie, ob die Kontrolle alle Kanäle umfasst, darunter API-Integrationen, Stapelverarbeitung und manuelle Anpassungen.

Eine Implementierungsprüfung kann Konfiguration, Rollen, Workflow und aktuelle Betriebsverfahren untersuchen. Sie sollte bestätigen, dass die Kontrolle in der Produktionsumgebung vorhanden ist, oder klar angeben, falls nur eine Testumgebung geprüft wurde. Betriebstests brauchen Nachweise aus dem Prüfungszeitraum. Eine erfolgreiche Vorführung heute belegt nicht, wie die Kontrolle vor sechs Monaten funktionierte.

## Manuelle und automatisierte Kontrollen bewerten

Automatisierte Kontrollen können Regeln konsistent anwenden und große Transaktionsmengen bewältigen. Ihre Verlässlichkeit hängt von der Integrität der Eingaben, korrekter Konfiguration, genehmigten Änderungen und abhängigen Technologiekomponenten ab. Eine automatisierte Schwellenwertkontrolle kann von privilegierten Bedienern umgangen werden. Sie kann von einer veralteten Kundeneinstufung abhängen. Die Änderung kann durch einen nicht geprüften Freigabeprozess gelangen.

Manuelle Kontrollen hängen von Personen ab, die Prüfungen oder Freigaben ausführen. Sie können Kontext berücksichtigen, den Software nicht auswertet, schwanken aber nach Prüfer, Arbeitslast und Schulungsstand. Eine manuelle Ausnahmeprüfung benötigt klare Kriterien, zugewiesene Befugnisse, Ausführungsnachweise und Eskalation ungewöhnlicher Fälle. Eine Unterschrift allein beweist nicht, dass die zuständige Person die relevanten Informationen geprüft hat.

Prüfen Sie bei automatisierten Kontrollen, wer sie ändern darf, wie Änderungen genehmigt werden und wie die veröffentlichte Konfiguration verifiziert wird. Prüfen Sie bei manuellen Kontrollen Ausführungsnachweise und ob die prüfende Person notwendige Informationen hatte. Bei beiden Typen sind Funktionstrennung, Vollständigkeit der Grundgesamtheit, Ausnahmen und Überwachung der Ausführung zu berücksichtigen.

| Kontrollzweck | Beispiel beim Kreditgeber | Zu prüfende Nachweise | Möglicher Fehler |
| --- | --- | --- | --- |
| Präventiv | Zulassungsregel blockiert einen unzulässigen Antragszustand | Genehmigte Regelspezifikation, Produktionskonfiguration, Änderungsnachweis | Nicht genehmigte Überschreibung oder veraltete Eingabe |
| Detektiv | Abgleich vergleicht genehmigte und ausgezahlte Kredite | Vollständige Eingabepopulationen, Abgleichausgabe, Ausnahmetickets | Fehlende Datensätze oder ungeklärte Differenzen |
| Korrektiv | Mitarbeitende stornieren eine unzulässige Auszahlung und beheben die Ursache | Genehmigung der Stornierung, Untersuchung, korrigierende Änderung | Stornierung ohne Ursachenbehebung |
| Administrativ | Richtlinie weist Personen für Ausnahmengenehmigungen zu | Aktuelle Richtlinie, Rollenzuweisung, Kommunikationsnachweis | Zuständigkeit ist unklar oder wird ignoriert |
| Technisch | Rollenbasierter Workflow begrenzt Überschreibungszugriffe | Zugriffskonfiguration, Rollenmitgliedschaft, Aktivitätsnachweise | Übermäßige Rechte oder geteilte Konten |
| Physisch | Beschränkter Bürgschaftszugang schützt Zahlungsvorgänge | Zutrittsaufzeichnungen, Besucherprozess, Zugriffsprüfung | Geteilte Karten oder mangelhafte Besucherbegleitung |

## Das Kontrollsystem statt eines isolierten Etiketts testen

Kontrollen können als Verbund gestaltet sein. Eine präventive Kontrolle verringert ein Ereignis, eine detektive Kontrolle erkennt Fehler und eine korrektive Maßnahme begrenzt anhaltenden Schaden. Der Verbund braucht klare Zuständigkeit und Eskalation. Erkennt ein täglicher Abgleich eine Differenz, aber niemand ist für den Alarm zuständig, kann die Kontrolle technisch existieren und im Betrieb dennoch versagen.

Betrachten Sie sich ergänzende Kontrollen. Ein System für privilegierte Zugriffe kann eine starke Anmeldung verlangen und administrative Änderungen protokollieren. Die Anmeldung unterstützt die Autorisierung, das Protokoll die Erkennung und Zurechenbarkeit. Ist das Konto geteilt, verlieren beide Kontrollen an Wert, weil das Protokoll die Person möglicherweise nicht erkennen lässt. Der Auditor muss die Abhängigkeit verstehen und die Identitätszuordnung testen, nicht nur bestätigten, dass Protokollierung aktiv ist.

Kompensierende Kontrollen können eine Exposition verringern, wenn die bevorzugte Kontrolle nicht praktikabel ist. Ein kleiner Betrieb kann nicht für jeden Genehmigungsschritt eigenes Personal haben. Eine dokumentierte unabhängige tägliche Prüfung kann kompensieren, wenn sie zeitnah und nachweisbasiert erfolgt und eine berechtigte Person sie ausführt. Die Behauptung des Managements, „jemand schaut drauf“, genügt nicht. Klären Sie, welche Datensätze geprüft werden, welche Ausnahmen untersucht und wie der Abschluss belegt wird.

## Wirksamkeit anhand von Risiken und Nachweisen beurteilen

Zählen Sie Kontrollen nicht, ohne ihre Abdeckung zu betrachten. Vier schwache Kontrollen bieten möglicherweise weniger Schutz als eine gut gestaltete Kontrolle mit verlässlicher Überwachung. Umgekehrt kann eine einzelne Kontrolle ein kritischer Ausfallpunkt sein, wenn keine unabhängige Prüfung existiert. Berücksichtigen Sie Fehlerfolgen, Nachweisstärke, Ausführungshäufigkeit und ob die Kontrolle die ganze Population abdeckt.

Legen Sie vor der Prüfung einer Kontrolle fest, was als erfolgreiche Ausführung gilt. Bestimmen Sie für eine Genehmigungskontrolle die berechtigte genehmigende Person, den Zeitpunkt, Transaktionsdetails und erforderliche Nachweise. Bestimmen Sie für eine automatisierte Regel das erwartete Verhalten und die relevante Konfiguration. Legen Sie für einen Abgleich die vollständigen Quellpopulationen, Toleranz, prüfende Zuständigkeit und Behandlung von Ausnahmen fest. Klare Kriterien machen Ergebnisse wiederholbar und verringern Rückschaufehler.

Entdecken Sie eine Ausnahme, untersuchen Sie Ursache und Reichweite. Eine einzelne Überschreibung kann auf eine Schulungslücke, einen Gestaltungsfehler, eine bewusste Umgehung oder einen Notfallprozess hinweisen. Bestimmen Sie, ob sie isoliert ist oder zu einem Muster gehört. Vergleichen Sie verwandte Protokolle, Tickets und Freigaben. Verallgemeinern Sie einen Einzelfall nicht, bevor Population und Stichprobenverfahren die Aussage tragen.

## Die Änderung der Freigabe praktisch prüfen

Das Prüfungsteam kann die Änderung des Schwellenwerts durch das Kontrollsystem verfolgen. Vergleichen Sie zuerst die beantragte Änderung mit einer genehmigten Geschäftsanforderung. Prüfen Sie dann Änderungsticket, Tests, Freigabe und Produktionsbereitstellung. Ermitteln Sie, wer den Schwellenwert ändern konnte und ob der konfigurierte Wert dem genehmigten Wert entspricht. Wählen Sie Anträge rund um den Freigabezeitraum, um das erwartete Verhalten zu prüfen.

Bestimmen Sie für die manuelle Warteschlange die vollständige Ausnahmepopulation und ziehen Sie eine Stichprobe. Bestätigen Sie, dass die zugewiesene prüfende Person berechtigt war und vor der Auszahlung geprüft hat. Prüfen Sie, wie ungewöhnliche Entscheidungen eskaliert wurden. Vergleichen Sie beim Abgleich die Eingabepopulationen mit Quelldatensätzen, prüfen Sie offene Einträge und bestätigen Sie Untersuchung und Behebung durch die Verantwortlichen. Bewerten Sie abschließend, ob die Kontrollen gemeinsam zeitnah schützen und ob eine Überschreibung den Verbund umgehen kann.

So vermeiden Sie eine enge Schlussfolgerung wie „die Zulassungsregel ist aktiviert“. Die eigentliche Prüfungsfrage lautet, ob Regel und zugehörige Kontrollen unzulässige Auszahlungen einschränken, Ausnahmen entdecken und Korrekturen auslösen. Der Bericht muss Nachweise und Grenzen nennen, etwa unvollständige historische Protokolle oder fehlende Bestätigung der gesamten Population.

## Was Sie bei diesem Lernziel erkennen sollen

Nennt ein Szenario eine Kontrolle, ordnen Sie ihren beabsichtigten Zweck ein und prüfen Sie, ob Gestaltung und Nachweise diesen Zweck stützen. Achten Sie auf Abhängigkeiten und Umgehungen. Unterscheiden Sie eine Richtlinie von einem konfigurierten Mechanismus, den Mechanismus von Betriebsnachweisen und einen Alarm von einer abgeschlossenen Untersuchung. Die beste Antwort verbindet Kontrolle und Risiko und benennt die Nachweise, die für eine Bewertung nötig sind.

:::exam-lens Den Kontrollweg von Gestaltung bis Ergebnis verfolgen
Bevorzugen Sie Antworten, die Risiko, Kontrollzweck, Betriebsnachweise und ergänzende Schutzmaßnahmen benennen. Ein Kontrollname oder ein Konfigurationsbildschirm allein trägt selten eine weitreichende Schlussfolgerung.
:::
