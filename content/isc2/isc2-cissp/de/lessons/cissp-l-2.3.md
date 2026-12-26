---
id: cissp-l-2.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.3
lang: de
title: Informationen und Assets sicher bereitstellen
summary: Eigentümerschaft, Inventar und sichere Konfiguration bei der Ausgabe und Nutzung von Informationen und Assets.
origin: ai-draft
sources:
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (CIS)
  checked: 2026-11-23
  expect:
  - controls
- url: https://csrc.nist.gov/glossary/term/baseline_configuration
  title: Baseline configuration (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - baseline
- url: https://csrc.nist.gov/glossary/term/hardening
  title: Hardening (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - hardening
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
Ein Einzelhändler eröffnet innerhalb eines Jahres 40 Filialen. Jede neue Filiale erhält Kassenterminals, einen Router, einen WLAN-Access-Point und ein Tablet für die Filialleitung. Die Filialen werden eingerichtet, von wem immer gerade Zeit hat: manche mit Standardpasswörtern, manche mit offen gelassenem Fernzugriff für den Techniker, manche ohne Eintrag in der Asset-Liste. Ein Kreditkarten-Audit findet ein Terminal mit herstellerseitigem Standardpasswort und einen Router, den niemand kennt. Gleichzeitig startet das Cloud-Team Entwicklungsumgebungen in mehreren Konten ohne Tags oder Eigentümer. Der Sicherheitsmanager wird beauftragt festzulegen, wie jedes neue Asset, ob physisch, virtuell, Daten oder Dienst, von Anfang an sicher bereitgestellt wird.
:::

## Was Sie wissen müssen

### Was „sicher bereitstellen“ bedeutet

Bereitstellung (Provisioning) umfasst die Beschaffung, Erstellung, Konfiguration und Übergabe eines Assets zur Nutzung. Sichere Bereitstellung stellt sicher, dass das Asset vom ersten Tag an autorisiert, inventarisiert, einem Eigentümer zugeordnet, gehärtet, klassifiziert und überwacht ist. Sie gilt ebenso für Informationen: das Anlegen eines neuen Datensatzes, das Kopieren von Daten in ein neues System oder die Einführung einer neuen SaaS-Anwendung.

### Phasen und Kontrollen

| Phase | Kontrolle |
|---|---|
| Anforderung und Genehmigung | Geschäftsbegründung, benannter Eigentümer, angegebene Datenklassifizierung, Risikoprüfung bei neuen Diensten |
| Beschaffung | Sicherheitsanforderungen in Einkaufsspezifikationen, zugelassene Lieferanten, Prüfung der Lieferkettenintegrität |
| Wareneingang | Verpackung prüfen, Seriennummern abgleichen, im Inventar erfassen, sicher lagern |
| Aufbau | Vertrauenswürdige Images und Vorlagen nutzen, gehärtete Baseline anwenden, Standardkonten entfernen, patchen, Protokollierung und Endpunktschutz aktivieren |
| Identität und Zugriff | Eindeutige Konten, Least Privilege, MFA für Administration, Geheimnisse in einem Vault speichern |
| Netzwerk | Im richtigen Segment platzieren, Firewall-Regeln anwenden, Konnektivität dokumentieren |
| Registrierung | In Asset-Inventar, Configuration Management Database (CMDB) und Überwachung aufnehmen |
| Abnahme | Konfiguration gegen die Baseline prüfen, Schwachstellenscan durchführen, schriftlich abnehmen |
| Übergabe | Eigentümer und Verwalter bestätigen Verantwortlichkeiten |

Die CIS Critical Security Controls beginnen aus demselben Grund mit dem Inventar von Unternehmens-Assets und Software sowie der sicheren Konfiguration: Nachgelagerte Kontrollen setzen voraus, dass Sie wissen, was existiert, und von einem sicheren Zustand ausgehen.

### Eigentümerschaft und Rechenschaftspflicht

Jedes Asset hat einen Eigentümer, der dafür rechenschaftspflichtig ist. Der Eigentümer ist eine Geschäftsrolle. Betriebspersonal übernimmt die Rolle des Verwalters (Custodian). Informations-Assets können einen eigenen Dateneigentümer haben. Ist die Eigentümerschaft unklar, verfallen Kontrollen. Bei Informationen entscheidet der Eigentümer über Klassifizierung, Zugriffsregeln und Aufbewahrung. Bei Geräten ist der Eigentümer meist die nutzende Geschäftseinheit.

### Sichere Konfiguration und Baselines

Nutzen Sie gehärtete Baselines für jede Plattform: unnötige Software und Dienste entfernen, Standardzugangsdaten ändern, starke Authentifizierung einrichten, Fernadministration einschränken, Protokollierung und Zeitsynchronisation aktivieren sowie Verschlüsselung konfigurieren. Branchenbenchmarks (CIS Benchmarks) und Herstellerleitfäden liefern Ausgangspunkte. Automatisieren Sie die Baseline über Images, Infrastructure as Code und Konfigurationsmanagement-Werkzeuge. Versionieren Sie die Vorlagen.

### Sichere Bereitstellung in der Cloud

- Nutzen Sie Konten oder Abonnements pro Umgebung mit Guardrails (organisationsweiten Richtlinien), die riskante Einstellungen blockieren.
- Schreiben Sie Tags für Eigentümer, Datenklassifizierung und Kostenstelle vor.
- Stellen Sie per Code bereit (Infrastructure as Code), der wie Software geprüft wird.
- Speichern Sie Geheimnisse in einem verwalteten Vault, nicht im Code.
- Nutzen Sie rollenbasierten und Just-in-Time-Zugriff.
- Aktivieren Sie Protokollierung und automatisches Scanning direkt bei der Erstellung.

### Bereitstellung von Informationen

Wenn Sie Daten erstellen oder verschieben, legen Sie Klassifizierung, Speicherort, Zugriffsberechtigte, Schutz bei Übertragung und im Ruhezustand, Aufbewahrungsdauer und Kontrolle von Kopien fest. Testdaten sollten keine Kopie produktiver personenbezogener Daten sein, es sei denn, sie sind maskiert oder die Testumgebung bietet denselben Schutz. Daten, die in Analyse- oder KI-Werkzeuge kopiert werden, behalten ihre ursprüngliche Klassifizierung.

### Bereitstellung von Diensten und Zugängen für Personen

Neue SaaS-Anwendungen durchlaufen eine Sicherheitsprüfung: verarbeitete Daten, Authentifizierungsoptionen (Single Sign-on, MFA), Protokollierung, Speicherort, Zertifizierungen, Ausstiegsbedingungen. Schatten-IT lässt sich reduzieren, indem der genehmigte Weg schnell gestaltet wird. Neue Konten für Mitarbeitende und Auftragnehmer folgen dem Eintrittsprozess.

### Verifizierung

Die Bereitstellung ist erst abgeschlossen, wenn eine Prüfung zeigt, dass das Asset der Baseline entspricht. Automatisiertes Compliance-Scanning vergleicht den Ist-Zustand mit der Vorlage und meldet Abweichungen. Ein regelmäßiger Abgleich vergleicht das Inventar mit Netzwerkerkennung und Einkaufsdaten, um nicht verwaltete Assets aufzuspüren.

## So funktioniert es in der Praxis

### Ein Filial-Bereitstellungspaket für den Einzelhändler

1. Der Einkauf beschafft ausschließlich zugelassene Modelle mit signierter Firmware und Support über die gesamte Nutzungsdauer.
2. Ein zentrales Team bespielt Terminals aus einem signierten Image und hinterlegt gerätespezifische Zertifikate vor dem Versand.
3. Router werden mit einem eindeutigen Admin-Passwort aus dem Vault, deaktiviertem Fernzugriff und VPN zur Zentrale vorkonfiguriert.
4. Die Seriennummern des Pakets werden im Inventar erfasst und einer Filial-ID zugeordnet.
5. Bei der Installation unterzeichnet die Filialleitung die Übernahme, und das Monitoring-Team bestätigt, dass die Geräte sichtbar sind.
6. In der ersten Nacht läuft ein Scan, und jede Abweichung eröffnet ein Ticket.

Ein Inventareintrag zeigt die erforderlichen Daten.

```
Asset:          POS-ST041-03
Typ:            Zahlungsterminal, Modell T-500
Seriennummer:   T5-88421907
Eigentümer:     Leiter Filialbetrieb
Verwalter:      Filialsystem-Team
Standort:       Filiale 41, Kasse 3
Baseline:       POS-Baseline v3.2 (gehärtet, P2PE aktiviert)
Netzwerk:       VLAN 30 (Karteninhaber-Umgebung)
Status:         In Betrieb; erster Scan bestanden am 2026-11-14
Aussonderung:   2031-11 (Ende des Hersteller-Supports)
```

### Cloud-Entwicklungsumgebungen

Fügen Sie eine Guardrail-Richtlinie hinzu, die die Erstellung von Ressourcen ohne Eigentümer- und Klassifizierungs-Tags verweigert, öffentlichen Speicher standardmäßig blockiert und die Protokollierung an ein zentrales Konto erzwingt. Entwickelnde starten Umgebungen weiterhin in Minuten, doch jede ist auffindbar und hat eine verantwortliche Person.

```
Richtlinie (konzeptionell):
  Erstellung verweigern, wenn tag.owner fehlt
  Erstellung verweigern, wenn tag.data_class fehlt
  Öffentlichen Zugriff auf Speicher verweigern, sofern keine Ausnahme genehmigt ist
  Protokollzustellung an zentrales Sicherheitskonto vorschreiben
```

### Umgang mit einem unbekannten Router

Die Netzwerkerkennung findet den unbekannten Router. Das Team identifiziert die Filiale, bestätigt die Installation durch einen Auftragnehmer, ändert die Zugangsdaten, wendet die Baseline an, trägt ihn ins Inventar ein und erfasst eine Korrekturmaßnahme für den Vertrag des Dienstleisters.

### Abnahmeprotokoll für den Router der Filiale

Die Filialleitung bestätigt den genehmigten Antrag und die physische Seriennummer. Das Systemteam weist eine verantwortliche Person für den Filialbetrieb zu, erfasst Gerät und Standort, spielt die versionierte Router-Grundkonfiguration ein und hinterlegt das eindeutige Administratorkennwort im genehmigten Kennworttresor. Vor der Freigabe der Produktionsverbindung prüft das Team den Verwaltungszugriff, die Protokollierung, die Netzwerkeinbindung und den Status der Grundkonfiguration. Anschließend meldet die Überwachung das Gerät anhand derselben Bestandskennung. Jeder fehlgeschlagene Prüfschritt wird mit einer verantwortlichen Person und einem Fälligkeitsdatum als Ausnahme dokumentiert und nicht als unverbindliches Versprechen, ihn später zu beheben.

:::predict Ein neuer Filialrouter wird bei der Erkennung sichtbar, hat aber weder einen Bestandseintrag noch eine benannte verantwortliche Person oder eine genehmigte Grundkonfiguration. Sollte der Betrieb ihn mit dem Produktionsnetz verbinden?
Nein. Isoliert lassen, antragstellende und verantwortliche Person ermitteln, Genehmigung und Modell bestätigen, Seriennummer erfassen, die genehmigte gehärtete Grundkonfiguration anwenden und die Konfiguration vor der Abnahme verifizieren. Danach Netzwerkeinbindung und Überwachung dokumentieren. Die Erkennung ist ein Anlass zur Prüfung und keine Genehmigung, ein unbekanntes Gerät zu verwenden.
:::

:::warning Häufige Fehler
- **Das Inventar überspringen.** Unbekannte Assets können weder gepatcht noch überwacht werden.
- **Standardzugangsdaten.** Sie sind das Erste, was Angreifer ausprobieren.
- **Kein benannter Eigentümer.** Niemand fühlt sich zuständig, also pflegt niemand das Asset.
- **Produktionsdaten in Testumgebungen kopieren.** Sensible Daten in schwächer geschützten Umgebungen verursachen Datenschutzverletzungen.
- **Bereitstellung ohne Verifizierung.** Eine Baseline, die nie geprüft wird, bleibt eine bloße Absicht.
- **Die Cloud als Sonderfall behandeln.** Es gelten dieselben Regeln, nur mit anderen Werkzeugen.
:::

:::exam-lens Prüfungsschwerpunkt
- Benennen Sie die Schritte für eine sichere Bereitstellung: Genehmigung, Inventar, Eigentümerschaft, Baseline, Zugriff, Verifizierung.
- Kennen Sie die Rollen von Eigentümer und Verwalter für Assets und Daten.
- Wählen Sie Härtungsmaßnahmen und erkennen Sie, dass Standardeinstellungen riskant sind.
- Wenden Sie Bereitstellungskontrollen auf Cloud und SaaS ebenso an wie auf Hardware.
- Bevorzugen Sie Antworten mit Automatisierung und Verifizierung statt manueller Erinnerung.
:::

## Zusammenfassung

- Sichere Bereitstellung sorgt dafür, dass jedes neue Asset autorisiert, einem Eigentümer zugeordnet, klassifiziert, gehärtet und überwacht ist.
- Inventar und Eigentümerschaft bilden das Fundament für nachfolgende Kontrollen.
- Gehärtete Baselines und Automatisierung reduzieren Fehler und Konfigurationsabweichungen.
- Informationen benötigen Schutz ab dem Moment ihrer Erstellung oder Kopie.
- Prüfen Sie gegen die Baseline und gleichen Sie das Inventar regelmäßig ab.
- Machen Sie den genehmigten Weg zum schnellsten Weg, um Schatten-IT zu begrenzen.
