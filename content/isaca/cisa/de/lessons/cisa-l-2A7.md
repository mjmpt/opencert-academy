---
id: cisa-l-2A7
exam: cisa
lang: de
title: Dateneigentum und Klassifikation praktisch prüfen
summary: Eine Universität führt Studierendendaten aus drei Standorten zusammen. Beschäftigte verwenden unterschiedliche Kennzeichnungen
  für dieselben Informationen, und eine Forschungsgruppe bewahrt lokale Exporte ohne dokumentierte Zuständigkeit auf.
---
:::brief Arbeitssituation
Eine Universität führt Studierendendaten aus drei Standorten zusammen. Beschäftigte verwenden unterschiedliche Kennzeichnungen für dieselben Informationen, und eine Forschungsgruppe bewahrt lokale Exporte ohne dokumentierte Zuständigkeit auf.
:::

## Daten brauchen während ihres Lebenszyklus klare Zuständigkeit

Data Governance legt fest, wer für Daten verantwortlich ist und wie die Organisation Qualität, Zugriff, Nutzung, Schutz, Aufbewahrung und Änderungen steuert. Klassifikation unterscheidet Informationen nach Sensibilität oder geschäftlicher Bedeutung. Eine Kennzeichnung hilft nur, wenn Zuständigkeiten und Handhabungsregeln klar sind.

Die Universität hat drei Standortsysteme und Forschungsexporte. Die Prüfung bestimmt, wem Studierendendaten gehören, wer Definitionen pflegt, welches System maßgeblich ist und wie lokale Kopien kontrolliert werden. Nutzen zwei Abteilungen unterschiedliche Bedeutungen von „aktiver Studierender“, kann ein Bericht Einschreibungen falsch darstellen, obwohl jedes System wie konfiguriert arbeitet.

:::brief Eine lokale Kopie wird zur neuen Quelle
Die Forschungsgruppe exportiert Studierendendaten zur Untersuchung von Einschreibungstrends. Die Datei wird monatlich aktualisiert und erhält manuell korrigierte Werte. Beschäftigte nutzen sie inzwischen für Beratungsentscheidungen. Der Auditor klärt, ob der Export genehmigt ist, wer für Genauigkeit verantwortlich ist, welche Klassifikation gilt, wie Zugriff beschränkt wird und ob Korrekturen mit dem offiziellen Datensatz abgeglichen werden.
:::

## Eigentümerschaft, Datenpflege und Verwahrung trennen

Der Dateneigentümer trägt Verantwortung für geschäftliche Nutzung und Entscheidungen zu Zugriff oder Qualität. Datenverantwortliche können Definitionen pflegen und Qualitätsregeln koordinieren. IT-Personal betreibt Systeme und Schutzmaßnahmen. Verwahrende Stellen können Daten hosten oder speichern. Kleine Organisationen kombinieren solche Rollen vielleicht, müssen Verantwortung aber klar festlegen.

Ordnen Sie wichtige Datensätze Eigentümern und Systemen zu. Prüfen Sie, ob eine Person Zugriff genehmigen, Qualitätsgrenzen bestimmen, widersprüchliche Datensätze lösen und Aufbewahrung genehmigen kann. Ein Eigentümer, der nicht sehen kann, wohin Daten kopiert werden, kann sie nicht wirksam steuern. Ein Anbieter, der Daten speichert, kann Verwahrer sein. Geschäftliche Rechenschaft bleibt üblicherweise bei der Organisation.

Prüfen Sie, wie Eigentümerschaft bei Wechsel oder Austritt übertragen wird. Eine ausscheidende Datenverantwortliche darf keinen kritischen Datensatz ohne Nachfolger lassen. Governance-Aufzeichnungen müssen aktuelle Zuständigkeit und Prüfverfahren für Änderungen geschäftlicher Rollen benennen.

## Klassifikation einheitlich anwenden

Klassifikationskategorien drücken erforderliche Handhabung aus. Eine Organisation unterscheidet vielleicht öffentlich, intern, vertraulich oder eingeschränkt. Definitionen müssen praktisch nutzbar sein. Beschäftigte müssen wissen, wie Klassifikation Zugriff, Verschlüsselung, Weitergabe, Speicherung und Entsorgung beeinflusst. Eine Kennzeichnung ohne Regel ist nur ein Wort.

Prüfen Sie eine Stichprobe von Datensätzen und vergleichen ihre Kennzeichnung mit Inhalt und Nutzung. Ein Studierendendatensatz kann öffentliche Kursangaben und geschützte persönliche Informationen enthalten. Eine kombinierte Datei sollte eine Klassifikation erhalten, die den sensibelsten relevanten Inhalt berücksichtigt, oder in angemessen geschützte Teile geteilt werden. Berücksichtigen Sie auch Kontext und Aggregation, denn mehrere wenig sensible Felder können gemeinsam eine Person identifizieren.

Neue Datenprodukte benötigen vor breiter Nutzung eine Klassifikation. Kopien in Testumgebung, Analyseplattform oder Anbieterservice müssen passende Handhabungsanforderungen behalten. Das Verfahren sollte verhindern, dass Kennzeichnungen bei Export oder Umwandlung verschwinden.

## Qualität und Bedeutung steuern

Datenqualität umfasst Genauigkeit, Vollständigkeit, Konsistenz, Aktualität und Eignung für einen bestimmten Zweck. Verschiedene Datensätze benötigen unterschiedliche Qualitätsregeln. Ein Einschreibungsbericht braucht vielleicht korrekten Status und Zeitraum. Eine Forschungsanalyse kann fehlende Werte zulassen, wenn die Einschränkung verstanden wird. Governance sollte Erwartungen definieren und wesentliche Mängel beheben.

Verfolgen Sie ein wichtiges Datenelement von Quelle über Schnittstelle bis zum Bericht. Bestimmen Sie, ob Transformationen dokumentiert sind, Summen abgeglichen werden und Zuständige Fehler beheben. Nutzen Standortsysteme verschiedene Codes, prüfen Sie Zuordnungstabelle und Änderungsprozess. Eine Änderung der Zuordnung kann Berichte beeinflussen, ohne Quellsätze zu ändern.

Qualitätsdashboards brauchen Verantwortliche und Schwellenwerte. Eine Grafik mit Fehlerzahlen genügt nicht, wenn niemand sie untersucht. Prüfen Sie, ob Zuständige Ausnahmen erhalten, sie an der geeigneten Quelle korrigieren und nachgelagerte Systeme ebenfalls reparieren.

| Governance-Tätigkeit | Prüfungsfrage | Nachweise |
| --- | --- | --- |
| Eigentümerschaft | Wer darf Nutzung und Zugriff genehmigen? | Rollenzuweisungen und Freigabeaufzeichnungen |
| Klassifikation | Steuern Kennzeichnungen angemessene Handhabung? | Definitionen, Datenstichprobe, Zugriffsregeln |
| Qualität | Werden Genauigkeit und Vollständigkeit für einen Zweck gemessen? | Abgleiche, Ausnahmewarteschlangen, Korrekturaufzeichnungen |
| Herkunftslinie | Können wichtige Werte durch Systeme verfolgt werden? | Schnittstellenkarten, Transformationslogik, Berichtsdefinitionen |
| Aufbewahrung | Werden Kopien nur wie erlaubt und nötig behalten? | Plan, Löschungsnachweis, Ausnahmegenehmigung |

## Herkunft und Kopien verfolgen

Datenherkunft dokumentiert Ursprung, Änderungen und Nutzung von Informationen. Sie hilft Auswirkungen von Änderungen einzuschätzen, Fehler zu korrigieren und Kopien zu finden. Herkunft lässt sich in Diagrammen, Metadatenkatalogen, Schnittstellenunterlagen oder Systemaufzeichnungen pflegen. Das Format ist weniger wichtig als Genauigkeit und praktische Nutzung.

Der Auditor wählt ein Datenelement für eine bedeutsame Entscheidung und verfolgt es. Vergleichen Sie Quellsatz, Umwandlung, Ziel und Endbericht. Prüfen Sie, ob Eigentümerschaft und Klassifikation mit den Daten weitergegeben werden. Wird eine Tabelle manuell angepasst, bestimmen Sie, wer änderte und wie die Änderung genehmigt wurde.

Unverwaltete Kopien erhöhen Exposition und erschweren Korrekturen. Suchen Sie nach Exporten, Freigaben, lokalen Datenbanken und Anbieterkopien. Nutzen Sie genehmigte Suchwege und sammeln Sie keine unnötigen persönlichen Daten. Ist eine Kopie legitim, bestimmen Sie Eigentümer, Zweck, Zugriff, Aktualisierung und Aufbewahrung.

## Zugriff und Lebenszyklusentscheidungen behandeln

Zugriff richtet sich nach Aufgabe und Datensensibilität. Prüfen Sie Rollen und privilegierte Zugriffe. Eine breite Forschungsrolle braucht vielleicht einen begrenzten Auszug statt kompletter Studierendendaten. Prüfen Sie, ob Änderungen genehmigt und Zugriffe regelmäßig geprüft werden. Klassifikation informiert diese Entscheidung, aber Zugriff hängt auch von Zweck und Berechtigung ab.

Aufbewahrung muss geschäftlichen Bedarf und geltende Pflichten berücksichtigen. Unbegrenztes Aufbewahren vergrößert Datenschutz- und Sicherheitsrisiko. Zu frühes Löschen kann Pflichten und Betrieb beeinträchtigen. Eigentümer müssen Regeln, Systemmöglichkeiten, Backups, Archive und Anbieter-Löschung verstehen. Ausnahmen sind zu dokumentieren und zu prüfen.

Bei Entsorgung bestätigen Sie angemessene Behandlung aktiver Kopien und relevanter Anbieterdatensätze. Ein Löschjob muss Fehler erfassen. Datensätze in Backups können einen anderen Lebenszyklus als eine Live-Anwendung haben. Unterscheiden Sie normale Backup-Aufbewahrung von unverwalteter Doppelspeicherung und nennen Sie geprüfte Systeme.

## Den zusammengeführten Studierendendatensatz praktisch prüfen

Das Team wählt ein Statusfeld für Studierende, das bei Finanzhilfen verwendet wird. Es identifiziert Quellsysteme an allen Standorten, Geschäftseigentümer und Zuordnung zur konsolidierten Plattform. Es vergleicht Definitionen, prüft Datensätze anhand von Quellnachweisen und untersucht Ausnahmen mit widersprüchlichen Werten. Es prüft, wer Zuordnungen ändern darf und ob Änderungen getestet werden.

Danach verfolgt das Team einen Forschungsexport mit diesem Feld. Es prüft Genehmigung, Zweck, Eigentümer, Klassifikation, Zugriffsliste, Aktualisierung und Aufbewahrung. Werden manuell korrigierte Werte für Beratung genutzt, sollte die Organisation entscheiden, ob sie ins maßgebliche System gehören. Der Auditor berichtet belegte Governance- und Kontrolllücken, keine pauschale Behauptung, Forschung sei unzulässig.

## Governance-Lücken mit Kontext berichten

Beschreiben Sie betroffene Daten, Systeme, Zuständige, Klassifikation und Nutzung. Erklären Sie, wie unklare Verantwortung oder Datenherkunft Entscheidungen, Datenschutz, Sicherheit oder Aufbewahrung beeinflusst. Behaupten Sie nicht, „Daten seien ungesteuert“, wenn Nachweise nur einen Datensatz betreffen. Empfehlen Sie Eigentümerschaft, Handhabungsregeln, Qualitätsschwellen oder Lebenszykluskontrollen, die die Ursache behandeln.

## Was dieses Lernziel prüft

Achten Sie auf verantwortliche Eigentümer, brauchbare Klassifikationen, Qualitätsregeln, nachvollziehbare Herkunft und kontrollierte Lebenszyklusentscheidungen. Gute Prüfungsarbeit verfolgt ein wichtiges Datenelement durch seine Nutzung und Kopien und prüft dann, ob Zuständige richtige Entscheidungen treffen und belegen können.

:::exam-lens Daten durch ihre Nutzung verfolgen
Wählen Sie die Antwort, die Eigentümer und Zweck bestimmt, Klassifikation mit tatsächlichem Inhalt vergleicht und Qualität, Zugriff, Kopien sowie Aufbewahrung verfolgt. Eine Metadatenkennzeichnung allein belegt keine wirksame Data Governance.
:::
