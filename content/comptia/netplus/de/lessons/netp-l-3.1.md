---
id: netp-l-3.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.1]
lang: de
title: "Organisatorische Prozesse: Dokumentation, Änderungsmanagement und Lebenszyklus"
summary: "Prozesse, die Netze stabil halten: Dokumentation (Diagramme, Inventare, Baselines), Change Management, Konfigurationsmanagement, Asset- und Lebenszyklusmanagement sowie Richtlinien wie AUP und SLAs."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/final
    title: "NIST SP 800-128, Security-Focused Configuration Management"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/baseline
    title: "Baseline (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["baseline"]
  - url: https://csrc.nist.gov/glossary/term/service_level_agreement
    title: "Service level agreement (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["service level agreement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Nicht genehmigte Änderung am Freitagnachmittag verursacht zwei Stunden Ausfall
Ein Logistikunternehmen hatte am vergangenen Freitag einen vierstündigen Ausfall. Um 15:00 Uhr änderte jemand aus der Technik eine Routing-Einstellung auf dem Core-Switch, um ein kleines Problem zu beheben, informierte niemanden, und die Änderung unterbrach die Verbindung zum Lager. Niemand sonst wusste, was geändert worden war, die letzte gesicherte Konfiguration war acht Monate alt, und das Netzwerkdiagramm zeigte noch eine Firewall, die längst ersetzt worden war. Die Nachbesprechung fordert Prozesse, damit so etwas nicht wieder geschieht. Diese Lektion behandelt die organisatorische Seite des Netzwerkbetriebs.
:::

## Diagramme, Baselines, SOPs und Change Management pflegen

### Dokumentation

Gute Dokumentation beantwortet "was ist vorhanden, wie ist es verbunden und wie soll es sich verhalten":

- **Physische Diagramme** zeigen Geräte, Racks, Kabelwege und Ports.
- **Logische Diagramme** zeigen VLANs, Subnetze, Routing, VPNs und Vertrauenszonen.
- **Layer-1-, Layer-2- und Layer-3-Ansichten**: Viele Teams pflegen getrennte Diagramme für Verkabelung, Switching und Routing.
- **Rack-Diagramme** (Belegungspläne) zeigen, was in welcher Höheneinheit montiert ist.
- **IP-Adressmanagement (IPAM)** erfasst Subnetze, Zuweisungen, Reservierungen und DNS-Namen.
- **Asset-Inventar** listet Hardware und Software mit Seriennummern, Standorten, Verantwortlichen sowie Garantie- und Support-Daten.
- **Baselines** zeichnen normales Verhalten auf: Bandbreite, CPU, Fehlerraten und Latenz zu verschiedenen Zeiten. Eine Baseline zeigt Ihnen, ob heutige Messwerte ungewöhnlich sind.
- **Standard Operating Procedures (SOPs)** und **Runbooks** beschreiben Routine- und Notfallaufgaben Schritt für Schritt.

### Change Management

Ein Change-Management-Prozess macht Änderungen planbar, geprüft und umkehrbar:

1. **Antrag (Request)**: was geändert wird, warum, welche Systeme betroffen sind, Risiko, Testplan und **Rollback-Plan**.
2. **Prüfung und Genehmigung**: Ein Change Advisory Board (CAB) oder eine genehmigende Person prüft Risiko und Zeitpunkt. **Standard Changes** (geringes Risiko, vorab genehmigt, wiederholbar) überspringen die vollständige Prüfung; **Emergency Changes** erhalten eine schnelle Genehmigung und eine nachträgliche Überprüfung.
3. **Zeitplanung**: ein **Wartungsfenster** mit geringster Auswirkung, das den Nutzenden mitgeteilt wird.
4. **Umsetzung** gemäß dem Plan.
5. **Überprüfung und Dokumentation**: testen, Diagramme und Aufzeichnungen aktualisieren, Änderung abschließen.

### Konfigurationsmanagement

Konfigurationsmanagement hält Geräte in einem bekannten, genehmigten Zustand:

- **Golden Configurations** und Vorlagen für jede Geräterolle.
- **Backups** der laufenden Konfigurationen nach jeder Änderung (automatisiert durch ein Werkzeug zur Netzwerkkonfiguration).
- **Versionskontrolle**, um Konfigurationen über die Zeit zu vergleichen und exakt zu sehen, was geändert wurde.
- **Drift-Erkennung**: Alarmierung, wenn die Konfiguration eines Geräts von der genehmigten Baseline abweicht.
- NIST SP 800-128 beschreibt sicherheitsorientiertes Konfigurationsmanagement: planen, Konfigurationen identifizieren und umsetzen, Änderungen steuern und überwachen.

### Lebenszyklusmanagement

Jedes Gerät durchläuft einen Lebenszyklus: planen, beschaffen, bereitstellen, betreiben, warten, außer Betrieb nehmen. Verfolgen Sie **End-of-Life- (EOL)** und **End-of-Support-Daten (EOS)** der Hersteller, weil Geräte ohne Sicherheitsupdates zum Risiko werden. Planen Sie **Software- und Firmware-Updates**, testen Sie diese und halten Sie ein Verfahren zur Außerbetriebnahme bereit, das Konfigurationen und Daten vor der Entsorgung löscht.

### Richtlinien und Vereinbarungen

| Dokument | Zweck |
|---|---|
| Acceptable Use Policy (AUP) | Was Nutzende im Netz tun dürfen und was nicht |
| Service Level Agreement (SLA) | Messbare Zusagen, etwa 99,9 % Verfügbarkeit oder 4 Stunden Reaktionszeit |
| Memorandum of Understanding (MOU) | Weniger formelle Vereinbarung zwischen Parteien |
| Non-Disclosure Agreement (NDA) | Schützt vertrauliche Informationen, die mit Partnern geteilt werden |
| Passwort- und Fernzugriffsrichtlinien | Regeln für Zugangsdaten und VPN-Nutzung |
| Richtlinien zu Datenhaltung und Incident Response | Wie lange Protokolle und Daten aufbewahrt werden und wie Vorfälle bearbeitet werden |

### Incident- und Problem-Management

Change Management verhindert manche Ausfälle, doch andere treten dennoch auf. Zwei verwandte Prozesse kümmern sich darum:

- **Incident Management** stellt den Dienst so schnell wie möglich wieder her: Vorfall erfassen, Priorität anhand von Auswirkung und Dringlichkeit einstufen, bearbeiten, mit Nutzenden kommunizieren und abschließen.
- **Problem Management** findet und beseitigt die **Grundursache (Root Cause)**, damit Vorfälle sich nicht wiederholen. Ein Problem-Datensatz kann nach Abschluss des Incidents offen bleiben, bis die zugrunde liegende Ursache (ein Firmware-Fehler, ein Design-Mangel) behoben ist.

Vorfälle decken häufig fehlende Dokumentation oder nicht erfasste Änderungen im Änderungsprotokoll auf. Ein **Post-Incident Review** fragt, was passiert ist, warum, wie es erkannt wurde, wie es behoben wurde und was es beim nächsten Mal verhindert, ohne Einzelpersonen zu beschuldigen, damit alle ehrlich berichten.

### Härtung und Sicherheits-Baselines

Eine **Sicherheits-Baseline** ist der Mindestsatz an Einstellungen, den jedes Gerät eines Typs aufweisen muss: deaktivierte ungenutzte Dienste, sichere Management-Protokolle, Protokollierung an einen zentralen Server, Banner-Text sowie Passwort- und AAA-Einstellungen. Werkzeuge für das Konfigurationsmanagement vergleichen jedes Gerät mit seiner Baseline und melden Abweichungen, was Richtlinien täglich überprüfbar macht.

## Anlagenlebenszyklen von Beschaffung bis Außerbetriebnahme verfolgen

Das Unternehmen führt einen schlanken Prozess ein:

1. **Change Requests** im Ticketsystem mit Pflichtfeldern: Beschreibung, Geräte, Risiko (niedrig, mittel, hoch), Testschritte, Rollback-Schritte, Zeitfenster, genehmigende Person.
2. **Wöchentliches CAB** von 30 Minuten für Änderungen mit mittlerem und hohem Risiko; Standardänderungen (etwa das Hinzufügen eines VLANs zu einem Access Port) sind vorab genehmigt.
3. **Wartungsfenster**: Dienstag und Donnerstag von 21:00 bis 23:00 Uhr für produktive Netzwerkänderungen.
4. **Konfigurations-Backups**: Ein Werkzeug meldet sich jede Nacht und nach jeder Änderung auf jedem Switch, Router und jeder Firewall an, legt Konfigurationen in der Versionskontrolle ab und sendet einen Diff:

```
--- core-sw1 2026-11-20
+++ core-sw1 2026-11-21
 router ospf 1
- network 10.20.0.0 0.0.255.255 area 0
+ network 10.20.0.0 0.0.0.255 area 0
```

Der Fehler vom Freitag wäre innerhalb von Minuten als dieser einzeilige Diff aufgefallen, und das Zurückrollen hätte einen einzigen Befehl gedauert.

5. **Dokumentationsverantwortung** pro Standort, mit vierteljährlicher Überprüfung der Diagramme und nach jeder größeren Änderung.
6. **Baselines**: Das Monitoring bewahrt 90 Tage an Schnittstellenauslastung und Latenz auf, sodass "ist es langsam?" eine konkrete Vergleichszahl hat.

Planen Sie riskante Firmware-Updates in Wartungsfenstern mit geprüften Config-Backups und Rauchtests.

:::predict Warum muss jedes Change-Ticket vor Freigabe einen dokumentierten Rollback-Plan enthalten?
Ein Rollback-Plan bietet einen getesteten Rückweg in den letzten funktionsfähigen Zustand bei unerwarteten Fehlern.
:::

:::warning Dokumentationsaktualisierung nach Notfall-Hotfixes nicht auslassen
- **Änderungen ohne Rollback-Plan.** Wenn etwas ausfällt, improvisieren Beteiligte unter Druck. Schreiben Sie zuerst das Rollback.
- **Diagramme, die nie aktualisiert werden.** Falsche Dokumentation ist schlimmer als keine. Machen Sie die Aktualisierung zum Teil des Abschlusses einer Änderung.
- **Keine Konfigurations-Backups.** Der Neuaufbau aus dem Gedächtnis dauert Stunden. Sichern Sie automatisch.
- **Notfalländerungen ohne nachträgliche Prüfung.** Derselbe Notfall wiederholt sich. Überprüfen Sie jede Notfalländerung.
- **End-of-Support-Daten ignorieren.** Ungepatchte Geräte bleiben jahrelang im Netz. Verfolgen Sie Termine und planen Sie Ablösungen.
- **Keine Baseline.** Sie können normal nicht von ungewöhnlich unterscheiden. Erfassen Sie Leistungsdaten kontinuierlich.
- **Prozesse, die so schwerfällig sind, dass sie umgangen werden.** Wenn eine triviale Änderung eine Woche an Freigaben benötigt, nehmen Fachkräfte Änderungen am Prozess vorbei vor. Halten Sie Standardänderungen vorab genehmigt und schnell, und investieren Sie Prüfzeit nur in riskante Änderungen.
:::

:::exam-lens CAB-Schritte, SOPs und Lifecycle-Prozesse anwenden
- Identifizieren von Dokumentationstypen: physische und logische Diagramme, Rack-Diagramme, IPAM, Inventare, Baselines, SOPs.
- Erklären der Schritte des Change Managements, der Freigaben, Wartungsfenster und des Rollbacks.
- Erklären von Konfigurationsmanagement, Golden Configurations, Backups und Drift.
- Beschreiben des Lebenszyklusmanagements (EOL, EOS, Updates, Außerbetriebnahme) und von Richtlinien wie AUP, SLA, MOU und NDA.

Wichtige Punkte:

- Dokumentation hält fest, was existiert, wie es verbunden ist und wie der Normalzustand aussieht.
- Change Management macht Änderungen geplant, genehmigt, terminiert und umkehrbar.
- Konfigurationsmanagement hält Geräte in einem genehmigten, gesicherten und versionierten Zustand.
- Lebenszyklusmanagement begleitet Geräte von der Beschaffung bis zur sicheren Entsorgung.
- Richtlinien und Vereinbarungen legen Regeln und messbare Zusagen fest.
:::
