---
id: cissp-l-1.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.2
lang: de
title: 'Sicherheitskonzepte: Vertraulichkeit, Integrität, Verfügbarkeit, Authentizität und Nichtabstreitbarkeit'
summary: Die CIA-Triade und ihre Erweiterungen, die Kontrollen zum Schutz jeder Eigenschaft und wie Sie erkennen, welche Eigenschaft ein Vorfall
  verletzt hat.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/12/r1/final
  title: SP 800-12 Rev. 1, An Introduction to Information Security (NIST)
  checked: 2026-11-23
  expect:
  - information security
- url: https://csrc.nist.gov/glossary/term/non_repudiation
  title: Non-repudiation, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - non-repudiation
- url: https://csrc.nist.gov/glossary/term/confidentiality
  title: Confidentiality (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - confidentiality
- url: https://csrc.nist.gov/glossary/term/availability
  title: Availability (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - availability
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Eine regionale Krankenhausgruppe erlebt innerhalb eines Quartals drei getrennte Vorfälle. Eine Pflegekraft schaut aus Neugier die Patientenakte eines Nachbarn nach. Ein Abrechnungsskript rundet stillschweigend Dosierungseinheiten in einem Bericht, den die Apotheke nutzt. Ein Ransomware-Angriff legt das System zur Patiententerminplanung für neun Stunden lahm. Der Vorstand stellt dem neuen Sicherheitsmanager eine Frage: „Was genau haben wir jedes Mal verloren?“ Die Antwort erfordert präzise Begriffe. Der erste Vorfall verletzte die Vertraulichkeit, der zweite die Integrität, der dritte die Verfügbarkeit, und der Prüfpfad, der belegt, wer was angesehen hat, betrifft Nachvollziehbarkeit und Nichtabstreitbarkeit.
:::

## Was Sie wissen müssen

### Die CIA-Triade

Die drei klassischen Schutzziele bilden die Grundlage jeder CISSP-Frage.

- **Vertraulichkeit (Confidentiality)**: Informationen werden nur den Personen offengelegt, die zu ihrer Einsicht berechtigt sind. Werkzeuge sind Verschlüsselung, Zugriffskontrolllisten, Klassifizierungskennzeichnungen, Need-to-know-Prinzip und Datenmaskierung.
- **Integrität (Integrity)**: Informationen und Systeme werden nur auf autorisierte Weise verändert, und Änderungen sind erkennbar. Werkzeuge sind Hashing, digitale Signaturen, Versionskontrolle, Eingabevalidierung, Änderungssteuerung und Schreibschutz. Integrität umfasst Datenintegrität (die Werte stimmen) und Systemintegrität (das System arbeitet wie vorgesehen).
- **Verfügbarkeit (Availability)**: Autorisierte Nutzende können bei Bedarf auf Informationen und Dienste zugreifen. Werkzeuge sind Redundanz, Backups, Lastverteilung, Kapazitätsplanung, Patching, DDoS-Schutz und getestete Wiederherstellung.

Die Triade hilft zu klären, wozu eine Kontrolle dient. Eine Firewall-Regel dient der Vertraulichkeit und der Verfügbarkeit. Ein Hot-Standby-System dient der Verfügbarkeit. Eine Prüfsumme dient der Integrität. Die meisten Kontrollen berühren mehrere Schutzziele, und manche stehen in einem Zielkonflikt: Eine sehr strenge Zugriffskontrolle kann die Verfügbarkeit mindern, und starke Redundanz erhöht die Zahl der Kopien, die vertraulich bleiben müssen.

### Erweiterung der Triade

Praxis und Standards ergänzen weitere Eigenschaften, weil die drei allein nicht jeden Bedarf abdecken.

| Eigenschaft | Bedeutung | Typische Kontrolle |
|---|---|---|
| Authentizität (Authenticity) | Die Quelle oder Identität von Daten oder einer Person ist echt | Digitale Signaturen, Zertifikate, starke Authentifizierung |
| Nichtabstreitbarkeit (Nonrepudiation) | Eine Partei kann eine vorgenommene Handlung nicht glaubhaft leugnen | Digitale Signaturen mit geschützten Schlüsseln, manipulationssichere Protokolle, Zeitstempel |
| Nachvollziehbarkeit (Accountability) | Handlungen lassen sich einer Person oder einem Prozess zuordnen | Eindeutige Kennungen, Audit-Protokollierung, keine gemeinsam genutzten Konten |
| Datenschutz (Privacy) | Personenbezogene Daten werden rechtmäßig und fair verarbeitet | Datenminimierung, Einwilligung, Zweckbindung |
| Sicherheit im Betrieb (Safety) | Systeme schädigen weder Menschen noch die physische Welt | Ausfallsicheres Design, sicherheitsgerichtete Systeme, manueller Eingriff |

Nichtabstreitbarkeit verdient besondere Aufmerksamkeit. Sie beruht auf dem Zusammenspiel aus Herkunftsnachweis und Integritätsnachweis. Ein Hash allein zeigt, ob sich der Inhalt geändert hat, nicht aber, wer ihn erstellt hat. Ein gemeinsam genutztes Passwort kann keine Nichtabstreitbarkeit bieten, weil mehrere Personen es hätten verwenden können. Signaturen mit einem privaten Schlüssel, den nur eine einzige Person kontrolliert, leisten dies.

### Das Gegenteil von CIA

Manche Lehrbücher bezeichnen die Ausfälle als DAD-Triade: Disclosure (Offenlegung), Alteration (Veränderung), Destruction (Zerstörung oder Verweigerung). Einen Vorfall auf Offenlegung, Veränderung oder Zerstörung abzubilden, ist der schnellste Weg zum passenden Schutzziel.

### Verwandte Konzepte in der Prüfung

- **Identification, Authentication, Authorization, Accounting (AAA)**: wer Sie zu sein behaupten, der Nachweis dieser Behauptung, was Sie tun dürfen und die Aufzeichnung dessen, was Sie getan haben.
- **Defense in Depth**: gestaffelte Kontrollen, damit kein einzelner Ausfall den gesamten Schutz aufhebt.
- **Least Privilege und Need to Know**: nur jene Zugriffsrechte gewähren, die für die Aufgabe erforderlich sind.
- **Sicherheit gegenüber Nutzbarkeit und Kosten**: Kontrollen werden passend zum Wert der Assets und zum Risikoappetit gewählt, nicht um Schutz in jedem Fall zu maximieren.
- **Assurance (Vertrauenswürdigkeit)**: das Vertrauen darauf, dass Kontrollen wie beabsichtigt funktionieren, gewonnen durch Tests und Evaluation.

### Zuordnung von Kontrollen zu Schutzzielen

Eine gute Führungskraft erkennt bei jeder Kontrolle, was sie schützt. Vollständige Festplattenverschlüsselung schützt die Vertraulichkeit auf verlorenen Laptops. File Integrity Monitoring erkennt unbefugte Änderungen an Konfigurationen. Eine USV und ein Generator sichern die Stromverfügbarkeit. Funktionstrennung verringert die Betrugsgefahr, was vor allem ein Integritätsthema ist. Änderungsmanagement schützt sowohl Integrität als auch Verfügbarkeit, indem es ungetestete Änderungen verhindert.

## So funktioniert es in der Praxis

### Einordnung eines Vorfalls nach Schutzzielen

Nehmen Sie die drei Vorfälle im Krankenhaus und ordnen Sie sie ein.

| Vorfall | Was versagt hat | Schutzziel | Wahrscheinliche Reaktion |
|---|---|---|---|
| Pflegekraft liest Akte eines Nachbarn | Zugriff über das Need-to-know-Prinzip hinaus | Vertraulichkeit (und Nachvollziehbarkeit) | Zugriffsprotokolle prüfen, Sanktionen nach Richtlinie verhängen, Warnung bei Abfragen bekannter Kontakte einrichten, nachschulen |
| Skript rundet Dosierungswerte | Unautorisierte oder fehlerhafte Veränderung | Integrität | Aus geprüften Daten wiederherstellen, Validierung und Prüfung der Berichtslogik ergänzen, Änderung über Change Control steuern |
| Ransomware legt Terminplanung lahm | Dienst neun Stunden nicht verfügbar | Verfügbarkeit | Vorfall- und Wiederherstellungspläne aktivieren, aus Offline-Backups wiederherstellen, Segmentierung und Wiederanlaufzeiten prüfen |

### Bewertung der Auswirkung mit der Triade

Viele Organisationen bewerten jedes Asset für jedes Schutzziel mit niedrig, mittel oder hoch, wie es etwa bei der US-Bundesklassifizierung üblich ist. Das Gesamtniveau eines Systems entspricht dem höchsten der drei Werte. Für das Terminplanungssystem kann ein Eintrag wie folgt aussehen.

```
System:           Patiententerminplanung
Vertraulichkeit:  Mittel  (Namen, Terminarten)
Integrität:       Mittel  (falscher Termin führt zu versäumter Behandlung)
Verfügbarkeit:    Hoch    (Kliniken können ohne System nicht arbeiten)
Gesamt:           Hoch
```

Die hohe Bewertung bei Verfügbarkeit rechtfertigt einen Failover-Knoten, getestete Wiederherstellungen und ein Wiederanlaufziel von vier Stunden. Dieselbe Logik wird in späteren Domänen im größeren Maßstab bei der Auswahl von Kontrollen genutzt.

### Abwägung zwischen konkurrierenden Schutzzielen

Angenommen, ein Forschungslabor wünscht uneingeschränkte Dateifreigabe für mehr Tempo (Verfügbarkeit, Nutzbarkeit), während die Rechtsabteilung strenge Zugriffskontrolle verlangt (Vertraulichkeit). Die Sicherheitsmanagerin entscheidet nicht aus dem Bauch heraus. Sie fragt, um welche Daten es geht, was das Gesetz vorschreibt und was ein Verlust kosten würde, und schlägt ein Design vor: offene Freigabe für öffentliche Datensätze sowie eine kontrollierte Enklave mit Protokollierung für regulierte Daten. Die Prüfung belohnt Antworten, die die Kontrolle an den Wert des Assets und an die genannte Anforderung knüpfen.

:::predict Nachweis: Eine Pflegekraft im Krankenhaus hat ohne Bezug zur Behandlung die Akte eines Nachbarn geöffnet, ein Apothekenbericht enthält unbemerkt gerundete Dosierungseinheiten, und die Terminplanung war neun Stunden lang nicht verfügbar. Welches Sicherheitsziel wurde bei jedem Ereignis verletzt?
Der Zugriff auf die Akte ist eine Verletzung der Vertraulichkeit, weil Informationen eine Person ohne dienstlichen Bedarf erreicht haben. Die Dosisänderung ist eine Verletzung der Integrität, weil die für die Behandlung verwendeten Werte nicht mehr verlässlich sind. Der Ausfall ist eine Verletzung der Verfügbarkeit, weil berechtigte Mitarbeitende die Terminplanung bei Bedarf nicht nutzen konnten. Das Team sollte relevante Aufzeichnungen sichern und die Auswirkungen jedes Ereignisses einzeln bewerten. Ein Vorfall kann mehrere Ziele betreffen. Bei der ersten Einordnung sollte der deutlichste Schaden benannt werden, statt alle Folgen in eine einzige Kategorie zu zwingen. Unbefugter Zugriff wirft zum Beispiel auch Fragen zur Nachvollziehbarkeit auf, während ein Ausfall bei unvollständig gebliebenen Transaktionen die Integrität gefährden kann.
:::

:::warning Häufige Fehler
- **Jedes Datenproblem als Vertraulichkeitsproblem bezeichnen.** Beschädigte oder veränderte Daten betreffen die Integrität. Ein Dienstausfall betrifft die Verfügbarkeit.
- **Annehmen, Verschlüsselung liefere Integrität.** Reine Verschlüsselung verbirgt Inhalte. Ohne MAC oder authentifizierten Modus kann ein Angreifer Chiffretext unbemerkt verändern.
- **Denken, ein Hash biete Nichtabstreitbarkeit.** Ein Hash zeigt Veränderungen, nicht die Herkunft. Der Nachweis des Urhebers erfordert eine Signatur mit einem kontrollierten Schlüssel.
- **Die Kosten von Verfügbarkeit ignorieren.** Redundanz, Tests und Personal kosten Geld. Das richtige Maß hängt von der geschäftlichen Auswirkung ab.
- **Die Triade als starre Checkliste für jedes Asset behandeln.** Gewichten Sie die drei Ziele je Asset. Eine öffentliche Marketingseite braucht Integrität und Verfügbarkeit weit dringender als Vertraulichkeit.
- **Safety vergessen.** In der Betriebstechnik (OT) steht die Sicherheit von Menschenleben über jedem anderen Schutzziel.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie einen beschriebenen Vorfall oder eine Kontrolle Vertraulichkeit, Integrität, Verfügbarkeit, Authentizität, Nichtabstreitbarkeit oder Nachvollziehbarkeit zu.
- Erklären Sie, warum Nichtabstreitbarkeit digitale Signaturen oder gleichwertige Nachweise benötigt, keine geteilten Zugangsdaten.
- Wägen Sie Zielkonflikte zwischen Schutzzielen ab und wählen Sie die Kontrolle passend zur geschäftlichen Auswirkung, nicht die abstrakt stärkste Kontrolle.
- Erkennen Sie, dass der Schutz von Menschenleben bei Konflikten höchste Priorität hat.
- Nutzen Sie das CIA- und DAD-Vokabular, um die Wirkung eines Angriffs präzise zu beschreiben.
:::

## Zusammenfassung

- Vertraulichkeit, Integrität und Verfügbarkeit sind die zentralen Schutzziele, und DAD beschreibt deren Ausfälle.
- Authentizität, Nichtabstreitbarkeit, Nachvollziehbarkeit, Datenschutz und Safety erweitern das Modell.
- Nichtabstreitbarkeit erfordert Herkunfts- und Integritätsnachweis, meist Signaturen mit einem geschützten privaten Schlüssel.
- Bewerten Sie die Auswirkung je Schutzziel und lassen Sie den höchsten Wert die Kontrollstärke bestimmen.
- Kontrollen dienen oft mehreren Schutzzielen und stehen bisweilen im Zielkonflikt zueinander.
- Die Prüfung verlangt die Antwort, die zum geschäftlichen Bedarf passt, nicht die technisch maximal mögliche Maßnahme.
