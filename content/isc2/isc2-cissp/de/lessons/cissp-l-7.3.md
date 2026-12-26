---
id: cissp-l-7.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.3
lang: de
title: Konfigurationsmanagement durchführen
summary: 'Sicherheitsorientiertes Konfigurationsmanagement: Inventare, Bereitstellung aus freigegebenen Images, sichere Baselines, Erkennung von
  Konfigurationsabweichungen, Automatisierung mit Infrastructure as Code sowie die Verknüpfung mit dem Änderungsmanagement.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
  title: SP 800-128, Guide for Security-Focused Configuration Management (NIST)
  checked: 2026-11-25
  expect:
  - configuration management
- url: https://csrc.nist.gov/glossary/term/baseline_configuration
  title: Baseline configuration (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - baseline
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
Ein Ransomware-Vorfall bei einer Einzelhandelskette breitet sich am schnellsten über 60 Filialserver aus, die über acht Jahre hinweg jeweils manuell aufgebaut wurden. Bei einigen ist Remote Desktop zum Internet geöffnet, einige nutzen alte lokale Administratorkennwörter, und keine zwei sind gleich konfiguriert. Während der Wiederherstellung stellt das Team fest, dass es nicht einmal auflisten kann, welche Software auf den einzelnen Servern lief. Der CIO fordert einen Plan, damit der nächste Neuaufbau Stunden statt Wochen dauert und eine gefährliche Einstellung nicht unbemerkt wieder auftauchen kann. Die Antwort lautet sicherheitsorientiertes Konfigurationsmanagement.
:::

## Was Sie wissen müssen

### Was Konfigurationsmanagement ist

**Konfigurationsmanagement (Configuration Management, CM)** umfasst alle Aktivitäten, mit denen die Integrität von Systemen über ihren gesamten Lebenszyklus hinweg hergestellt und aufrechterhalten wird, indem ihre Konfiguration kontrolliert wird. NIST SP 800-128 beschreibt **sicherheitsorientiertes Konfigurationsmanagement**, das die klassische IT-Disziplin um Sicherheitsziele erweitert: bekannte sichere Einstellungen, kontrollierte Änderungen und Erkennung unbefugter Änderungen.

### Inventar: Wissen, was vorhanden ist

CM beginnt mit einem genauen **Inventar** von Hardware, Software, Cloud-Ressourcen und deren Verantwortlichen, das häufig in einer **Configuration Management Database (CMDB)** geführt wird. Jedes Element ist ein **Configuration Item (CI)** mit Attributen wie Version, Standort, Verantwortlichem und Beziehungen zu anderen Elementen. Ohne Inventar können Sie weder zuverlässig patchen noch überwachen oder wiederherstellen.

### Baselines

Eine **Baseline-Konfiguration** ist ein dokumentierter, geprüfter und freigegebener Satz von Spezifikationen für ein System, der als Grundlage für Bereitstellungen, Änderungen und Audits dient. Eine Sicherheits-Baseline legt Einstellungen fest wie:

- aktivierte Dienste und Ports, während alles andere deaktiviert ist;
- lokale Konten sowie Passwort- und Sperrrichtlinien;
- Protokollierungs- und Zeiteinstellungen;
- installierte Sicherheitswerkzeuge (EDR, Host-Firewall);
- Verschlüsselungseinstellungen und freigegebene Protokolle.

Organisationen starten häufig mit veröffentlichten Härtungs-Benchmarks und passen diese an. Baselines werden versioniert und durchlaufen den Änderungsprozess wie jede andere Konfiguration auch.

### Bereitstellung (Provisioning)

Systeme sollten aus **freigegebenen Images** oder Vorlagen erstellt werden, die bereits die Baseline enthalten, anstatt manuell aufgebaut zu werden. Bei Cloud- und virtueller Infrastruktur erfolgt die Bereitstellung zunehmend über Code. Zur Bereitstellung gehört auch, das neue System im Inventar und in den Überwachungswerkzeugen zu registrieren.

### Automatisierung und Infrastructure as Code

**Infrastructure as Code (IaC)** definiert Server, Netzwerke und Cloud-Ressourcen in Textdateien, die von Werkzeugen automatisch angewendet werden. **Konfigurationsmanagement-Werkzeuge** wenden Einstellungen auf laufende Systeme an und setzen sie durch. Vorteile:

- Konsistenz: Jedes System wird auf dieselbe Weise aufgebaut;
- Geschwindigkeit: Neuaufbau aus Code innerhalb von Stunden;
- Überprüfung: Änderungen durchlaufen Versionskontrolle und Peer-Review;
- Nachweis: Der Code selbst dokumentiert die Konfiguration.

Risiken: Fehler breiten sich schnell aus, und die Pipeline sowie ihre Zugangsdaten werden zu hochwertigen Zielen. Code erfordert Review, Tests und Secret-Management.

### Drift-Erkennung und Durchsetzung

**Konfigurationsdrift (Configuration Drift)** ist die schleichende Abweichung eines laufenden Systems von seiner Baseline durch manuelle Korrekturen, Notfalländerungen oder Angriffe. Kontrollen vergleichen die tatsächliche Konfiguration regelmäßig mit der Baseline und alarmieren oder stellen den freigegebenen Zustand automatisch wieder her. Unerwartete Drift kann zudem ein Hinweis auf eine Kompromittierung sein.

### CM und Änderungsmanagement

Konfigurationsmanagement und Änderungsmanagement greifen ineinander. Das Änderungsmanagement entscheidet, **ob** eine Änderung stattfinden darf, und dokumentiert die Freigabe. Das Konfigurationsmanagement erfasst, **wie** die Konfiguration vorher und nachher aussieht, und erkennt Änderungen, die die Freigabe umgangen haben.

| Element | Frage, die es beantwortet |
|---|---|
| Inventar / CMDB | Was haben wir und wer ist dafür verantwortlich? |
| Baseline | Wie soll es aussehen? |
| Bereitstellung aus Images oder Code | Wie bauen wir es jedes Mal gleich auf? |
| Drift-Erkennung | Entspricht es noch der Baseline? |
| Änderungsmanagement | Wer hat die Änderung freigegeben? |

### Konfigurationsmanagement in der Cloud

Cloud-Plattformen machen das Konfigurationsmanagement zugleich einfacher und dringlicher. Einfacher, weil jede Ressource über eine API erstellt wird, sodass Vorlagen und Richtlinien sie definieren und prüfen können. Dringlicher, weil eine einzige falsche Einstellung, etwa ein öffentlich geschalteter Storage-Bucket, innerhalb von Sekunden wirksam wird und Daten gegenüber dem gesamten Internet offenlegen kann. Werkzeuge für Cloud Security Posture Management vergleichen Live-Cloud-Einstellungen mit der Baseline der Organisation sowie mit gängigen Benchmarks und melden Drift. Policy-Engines in der Cloud-Plattform können zudem nicht konforme Ressourcen bereits bei der Erstellung blockieren, was die Baseline von einem Bericht zu einer Leitplanke macht.

### Ausnahmen von der Baseline

Manche Systeme können nicht jede Baseline-Einstellung erfüllen, häufig weil eine Herstelleranwendung ein älteres Protokoll oder einen bestimmten Dienst benötigt. Erfassen Sie solche Fälle als dokumentierte Abweichungen: welche Einstellung, warum, die kompensierende Kontrolle, der Verantwortliche und ein Überprüfungsdatum. Undokumentierte Abweichungen sehen exakt wie Drift oder Manipulation aus; sie kosten Untersuchungszeit und verdecken echte Probleme.

### Zuständigkeiten im Konfigurationsmanagement

Konfigurationsmanagement braucht klare Rollen. Ein Configuration Control Board oder das Change Advisory Board genehmigt Baseline-Änderungen, Systemverantwortliche halten ihre Configuration Items aktuell, und Betriebsteams betreiben die Werkzeuge. Die Sicherheit definiert die Sicherheitseinstellungen in der Baseline und prüft Drift-Berichte.

## So funktioniert es in der Praxis

### Der Plan der Einzelhandelskette

```text
1. Inventar: agentenbasierte Erkennung auf allen Filialservern -> CMDB mit Verantwortlichem,
   Softwareliste, OS-Version. Gefundene unbekannte Server: 7.
2. Baseline v1.0 für Filialserver: kein eingehender Remote Desktop aus dem Internet,
   eindeutige lokale Admin-Passwörter aus dem Vault, EDR, Host-Firewall,
   Protokollierung ins SIEM, nur freigegebene Filialanwendungen.
3. Golden Image aus der Baseline erstellt; IaC-Vorlagen für das Filialnetzwerk.
4. Filialen in Wellen aus dem Image neu aufbauen (zwei Filialen pro Nacht).
5. Konfigurationswerkzeug prüft alle 4 Stunden; Drift -> Alarm + automatisches Zurücksetzen
   bei sicherheitskritischen Einstellungen (Firewall, Fernzugriff, EDR-Status).
6. Baseline-Änderungen nur über das Change Board; Versionshistorie in git geführt.
```

### Messung des Fortschritts

| Kennzahl | Vorher | Nach 6 Monaten |
|---|---|---|
| Server im Inventar mit Verantwortlichem | Unbekannt | 100% |
| Server konform zur Baseline | 0% | 96% |
| Zeit zum Neuaufbau eines Filialservers | Tage | 3 Stunden |
| Drift-Ereignisse pro Monat | Nicht gemessen | 14, meist automatisch zurückgesetzt |

:::predict Ein Server weicht nach einer Notfalländerung von der genehmigten Baseline ab. Die Serviceverantwortliche sagt, die Einstellung sei nötig, findet aber keinen Genehmigungsnachweis. Was sollte das Konfigurationsmanagement als Nächstes dokumentieren?
Die Verantwortliche sollte die festgestellte Einstellung, den betroffenen Service, die geschäftliche Begründung, das Risiko, kompensierende Kontrollen, die genehmigende Person sowie ein Ablauf- oder Überprüfungsdatum dokumentieren. Das Team sollte die Einstellung weder stillschweigend überschreiben noch das Fehlen eines Tickets als Beweis für böswillige Aktivität ansehen. Das Änderungsmanagement stellt fest, ob die Ausnahme genehmigt ist. Das Konfigurationsmanagement hält den laufenden Zustand fest und vergleicht ihn mit dem genehmigten Zustand. Ist die Einstellung unsicher, sollten Serviceverantwortliche und Änderungsstelle ein sicheres Zeitfenster für die Korrektur planen. Die Überwachung sollte den Nachweis der Abweichung aufbewahren und melden, falls sich die Ausnahme erneut ändert. Eine Befristung verhindert, dass eine Notfalllösung zu einer dauerhaften, undokumentierten Baseline wird. Nach Genehmigung der Änderung ist die Baseline zu aktualisieren und der resultierende Systemzustand damit abzugleichen.
:::

:::warning Häufige Fehler
- **Kein Inventar.** Sie können nicht absichern oder wiederherstellen, was Sie nicht auflisten können.
- **Baselines, die niemand pflegt.** Eine fünf Jahre alte Baseline erzwingt alte Risiken.
- **Manuell aufgebaute Systeme.** Jedes ist ein Unikat und schwer wiederherzustellen.
- **Drift ignorieren.** Kleine manuelle Änderungen summieren sich zu unbekannten Zuständen und versteckten Hintertüren.
- **IaC-Pipelines als geringes Risiko einstufen.** Sie steuern alles; schützen Sie sie wie die Produktion.
- **CM mit Änderungsmanagement verwechseln.** Das eine erfasst und erzwingt Konfigurationen; das andere genehmigt Änderungen.
:::

:::exam-lens Prüfungsschwerpunkt
- Inventar, Configuration Items und die CMDB erklären.
- Baseline-Konfigurationen sowie deren Erstellung und Pflege beschreiben.
- Bereitstellung aus Images und Automatisierung mit Infrastructure as Code erläutern.
- Konfigurationsdrift und deren Erkennung beschreiben.
- Den Zusammenhang zwischen Konfigurationsmanagement und Änderungsmanagement herstellen.
:::

## Zusammenfassung

- Konfigurationsmanagement erhält die Systemintegrität, indem es Konfigurationen über den gesamten Lebenszyklus steuert.
- Ein genaues Inventar bildet das Fundament.
- Baselines definieren freigegebene sichere Einstellungen und werden versioniert.
- Erstellen Sie Systeme aus Images oder Code, nicht von Hand.
- Erkennen Sie Drift und stellen Sie die Baseline wieder her; unerwartete Drift kann auf eine Kompromittierung hindeuten.
- Änderungsmanagement genehmigt Änderungen; Konfigurationsmanagement dokumentiert sie und setzt sie durch.
