---
id: cissp-l-7.11
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.11
lang: de
title: Disaster-Recovery-Prozesse umsetzen
summary: 'Was geschieht, wenn ein Katastrophenfall ausgerufen wird: Reaktion und Ausrufung, Rollen und Personal, Kommunikation, Schadensbewertung,
  Wiederherstellung in Prioritätsreihenfolge, Rückkehr zum Normalbetrieb und die Schulung, die den Plan funktionsfähig macht.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
  title: SP 800-34 Rev. 1, Contingency Planning Guide for Federal Information Systems (NIST)
  checked: 2026-11-25
  expect:
  - contingency planning
- url: https://csrc.nist.gov/glossary/term/recovery_time_objective
  title: Recovery time objective (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - recovery time objective
- url: https://csrc.nist.gov/glossary/term/recovery_point_objective
  title: Recovery point objective (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - recovery point objective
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
Ein Rohrbruch überflutet an einem Werktag um 05:30 Uhr das Rechenzentrum im Untergeschoss eines regionalen Distributionsunternehmens. Die Feuerwehr schaltet den Strom für den Raum ab. Das Unternehmen verfügt über einen Disaster-Recovery-Plan, eine Cloud-Wiederherstellungsumgebung und aktuelle Backups. Dennoch gehen die ersten zwei Stunden verloren: Die Person, die den Katastrophenfall ausrufen könnte, sitzt im Flugzeug, die Telefonliste enthält Mitarbeitende, die vor zwei Jahren ausgeschieden sind, niemand weiß, in welcher Reihenfolge die Systeme wiederhergestellt werden sollen, und das Lager ruft ständig beim Helpdesk an, ob es mit dem Beladen der Lkw beginnen soll. Die Systeme laufen irgendwann wieder, aber der Vorstand fragt, warum ein vorhandener Plan nicht funktioniert hat. Die Antwort lautet, dass ein DR-Plan ein von Menschen ausgeführter Prozess ist und jeder Teil dieses Prozesses einsatzbereit sein muss.
:::

## Was Sie wissen müssen

### Disaster Recovery und seine Einordnung

**Disaster Recovery (DR)** stellt Informationssysteme und IT-Dienste nach einer schweren Störung wieder her, häufig an einem Ausweichstandort. Es ist Teil der umfassenderen **Notfallplanung (Contingency Planning)** nach NIST SP 800-34, die auch Business Continuity, Krisenkommunikation und Incident Response umfasst. DR orientiert sich am **Recovery Time Objective (RTO)**, der Zeitspanne, innerhalb derer ein System wiederhergestellt sein muss, und am **Recovery Point Objective (RPO)**, dem Zeitpunkt, auf den Daten wiederhergestellt werden müssen. Beide stammen aus der Business Impact Analysis.

### Reaktion: vom Ereignis zur Ausrufung

Die erste Phase besteht darin, das Ereignis zu bemerken, Menschen zu schützen und zu entscheiden, ob ein Katastrophenfall vorliegt.

- **Schutz von Menschenleben zuerst**: Evakuieren, Vollzähligkeit der Belegschaft prüfen, Anweisungen der Rettungskräfte befolgen.
- **Erstmeldung**: Das Bereitschaftspersonal alarmiert den DR-Koordinator.
- **Erstbewertung**: Was ist geschehen, was ist betroffen, wie lange dürfte es dauern?
- **Ausrufung (Declaration)**: Eine autorisierte Person ruft den Katastrophenfall aus, wodurch der Plan, der Ausweichstandort und etwaige Verträge aktiviert werden. Der Plan muss festlegen, wer den Fall ausrufen darf, inklusive **Stellvertretern**, sowie die Kriterien, etwa "Rechenzentrum voraussichtlich länger als vier Stunden nicht verfügbar".

### Personal und Rollen

Ein DR-Plan benennt Teams und Rollen, jeweils mit Hauptverantwortlichen und Stellvertretern:

| Rolle oder Team | Verantwortung |
|---|---|
| DR-Koordinator / Einsatzleiter | Leitet die Wiederherstellung, trifft Entscheidungen, verfolgt den Fortschritt |
| Schadensbewertungsteam (Damage Assessment Team) | Inspiziert den Standort, schätzt die Reparaturdauer |
| Wiederherstellungsteams (Infrastruktur, Anwendungen, Daten) | Stellen Systeme am Ausweichstandort in Prioritätsreihenfolge wieder her |
| Kommunikationsleitung | Interne und externe Mitteilungen |
| Fachbereichs-Verbindungsperson (Business Liaison) | Bestätigt, welche Prozesse funktionieren und was Benutzer benötigen |
| Sicherheit (Security) | Hält Kontrollen am Ausweichstandort aufrecht, achtet auf opportunistische Angriffe |

Die Beteiligten müssen ihre Rolle vor dem Ernstfall kennen. Kontaktdaten werden aktuell gehalten und offline verfügbar gemacht, da E-Mail und Telefone im Unternehmensnetz ausfallen können.

### Kommunikation

Die Kommunikation richtet sich an mehrere Zielgruppen: Mitarbeitende (was zu tun ist, wo gearbeitet wird), Management und Vorstand (Status und Entscheidungen), Kunden und Partner (Auswirkungen und erwartete Wiederherstellung), Lieferanten (was von ihnen benötigt wird), Aufsichtsbehörden falls erforderlich sowie Medien. Nutzen Sie vorab freigegebene Textvorlagen, einen einzigen Sprecher, einen festen Aktualisierungsrhythmus und Kanäle, die nicht vom ausgefallenen Standort abhängen.

### Schadensbewertung

Die **Schadensbewertung (Damage Assessment)** beantwortet: Was ist beschädigt, was kann gerettet werden, wie lange dauert die Reparatur? Sie entscheidet, ob am Ausweichstandort wiederhergestellt oder auf den Primärstandort gewartet wird. Sie identifiziert zudem Sicherheitsrisiken und Nachweise, die für die Versicherung benötigt werden.

### Wiederherstellung

Systeme werden in der durch die BIA festgelegten **Prioritätsreihenfolge** wiederhergestellt, nicht in der Reihenfolge, in der am lautesten gerufen wird. Typische Reihenfolge: zuerst Basisinfrastruktur (Netzwerk, Identität, DNS, Sicherheitswerkzeuge), dann die kritischsten Geschäftssysteme, dann der Rest. Für jedes System folgt das Wiederherstellungsteam einem Runbook, prüft die Datenintegrität, bestätigt, dass der wiederhergestellte Stand die RPO einhält, und lässt Fachbenutzer validieren, dass das System funktioniert, bevor es freigegeben wird.

Sicherheit pausiert während der Wiederherstellung nicht. Ausweichstandorte benötigen dieselben Zugriffskontrollen, Protokollierung und Patch-Stände. Die Wiederherstellung aus Backups, die möglicherweise Schadsoftware enthalten, etwa nach Ransomware, erfordert Scans und saubere Neuaufbauten. Angreifer nutzen Katastrophen zudem für Phishing aus, das sich als Wiederherstellungs-Update tarnt.

### Rückkehr zum Normalbetrieb

Sobald der Primärstandort repariert ist, kehrt der Betrieb geplant und getestet zurück, was selbst eine risikoreiche Änderung darstellt. Die am wenigsten kritischen Systeme ziehen oft zuerst zurück, damit Probleme erkannt werden, bevor kritische Systeme gefährdet sind. DR endet erst, wenn der Normalbetrieb wiederhergestellt und der Ausweichstandort wieder in den Standby-Modus versetzt ist.

### Schulung und Awareness

Pläne funktionieren nur, wenn die Menschen sie kennen. Schulungen decken die Aufgaben jedes Teams, den Ausrufungsprozess, die Kommunikation und die Werkzeuge am Ausweichstandort ab. Neue Mitarbeitende in DR-Rollen werden bei Eintritt geschult, und alle nehmen an regelmäßigen Übungen teil. Nach jeder Übung und jedem realen Ereignis wird der Plan aktualisiert.

## So funktioniert es in der Praxis

### Die überarbeiteten ersten Stunden des Distributionsunternehmens

```text
05:30  Überflutung erkannt; Gebäudemanagement evakuiert Untergeschoss;
       Bereitschaftsingenieur alarmiert DR-Koordinator
05:45  DR-Koordinator (Stellvertreter, da Hauptperson auf Reisen) prüft Kriterien:
       Rechenzentrum voraussichtlich > 4 h ausgefallen -> ruft um 06:00 Katastrophenfall aus
06:00  Telefonkette über Out-of-Band-Messaging; Teams treffen sich in der DR-Schaltkonferenz
06:15  Kommunikation: Mitteilung an Belegschaft (Homeoffice, Lager: auf Update um 08:00 warten);
       Kundenmitteilung mit Rechtsabteilung abgestimmt
06:30  Wiederherstellung startet in der Cloud-Wiederherstellungsumgebung:
         1. Netzwerk und VPN, Identität, DNS, EDR und SIEM-Weiterleitung
         2. Lagerverwaltungssystem (RTO 4 h)
         3. Bestellportal (RTO 6 h)
         4. E-Mail und Dateidienste (RTO 24 h)
09:40  Lagersystem vom Lagerleiter validiert; Beladung der Lkw läuft wieder an
       Datenverlust: 12 Minuten (RPO 15 min eingehalten)
```

### Nachweise für die Nachbesprechung (Lessons Learned)

Das Team dokumentiert die Zeitachse, Entscheidungen, erreichte RTO und RPO für jedes System sowie gefundene Lücken: Zwei Runbooks verwiesen auf alte Servernamen, und eine Firewall-Regel am Wiederherstellungsstandort fehlte.

### Entscheiden, ob die Wiederherstellung beginnt oder wartet

Nach der Überschwemmung des Untergeschosses meldet das Gebäudemanagement, dass der Raum unsicher ist. Für die Wiederherstellung der Stromversorgung gibt es keine verlässliche Zeitschätzung. Die für die Notfallwiederherstellung verantwortliche Person wendet die dokumentierten Ausrufungskriterien an und stimmt sich mit der Stellvertretung ab, da die hauptverantwortliche Person nicht erreichbar ist. Das Team zur Schadensbewertung betritt den Raum erst, wenn die Einsatzkräfte ihn freigegeben haben. Währenddessen folgen die Wiederherstellungsteams der BIA-Reihenfolge: zuerst Netzwerkzugang, Identität, DNS und Sicherheitsüberwachung wiederherstellen, dann das Lagersystem starten. Die Lagerleitung bittet darum, zuerst das Bestellportal hochzufahren. Dieses ist jedoch von Identität und gemeinsam genutzten Netzwerkdiensten abhängig. Die koordinierende Person erläutert die Abhängigkeit und teilt dem Lager einen festen Zeitpunkt für die nächste Statusmeldung mit, statt eine unbelegte Zeitangabe zu versprechen. Sobald das Lagersystem verfügbar ist, prüft dessen verantwortliche Person einen repräsentativen Arbeitsablauf und bestätigt, dass der wiederhergestellte Datenstand innerhalb des RPO liegt. Die Kommunikationsleitung dokumentiert die Kundenmitteilung und den Zeitpunkt der nächsten Aktualisierung. So können die Teams sicher handeln und zugleich die geschäftlichen Beteiligten darüber informieren, was bekannt ist, was noch blockiert und welcher Dienst als Nächstes geprüft wird.

:::predict Die Überschwemmung macht das primäre Rechenzentrum unsicher. Die hauptverantwortliche Koordinationsperson ist nicht erreichbar. Das Lager fordert seine Anwendung an, bevor Identitäts- und Netzwerkdienste wiederhergestellt sind. Was sollte die Stellvertretung tun?
Die dokumentierten Ausrufungskriterien anwenden, die Koordination übernehmen und gemeinsam genutzte Abhängigkeiten nach BIA-Priorität wiederherstellen. Mitarbeitende schützen, den Zeitpunkt der nächsten Statusmeldung mitteilen und die Lagerverantwortung Anwendung und wiederhergestellte Daten prüfen lassen, bevor die Wiederherstellung des Dienstes gemeldet wird.
:::


```oca-lab
{
  "id": "cissp-711-disaster-recovery-branch",
  "type": "branch",
  "title": "Die Notfallwiederherstellung koordinieren",
  "start": "declare",
  "nodes": {
    "declare": {
      "prompt": "Eine Überschwemmung macht das primäre Rechenzentrum unsicher. Die hauptverantwortliche Koordinationsperson ist nicht erreichbar. Das Lager bittet um Wiederherstellung seiner Anwendung vor den Identitäts- und Netzwerkdiensten. Was sollte die Stellvertretung tun?",
      "choices": [
        {
          "label": "Die Ausrufungskriterien anwenden und gemeinsam genutzte Abhängigkeiten nach BIA-Priorität wiederherstellen. Dem Lager dabei eine planmäßige Statusmeldung senden.",
          "verdict": "best",
          "outcome": "Die Wiederherstellung beginnt unter autorisierter Leitung und folgt den Dienstabhängigkeiten.",
          "explain": "Die Stellvertretungsregelung und die Ausrufungskriterien halten die Reaktion in Gang. Identitäts- und Netzwerkdienste bilden die Grundlage für die Lageranwendung. Deshalb sind die BIA-Reihenfolge und eine klare Statusmeldung angemessen.",
          "next": "validate"
        },
        {
          "label": "Auf die hauptverantwortliche Koordinationsperson warten und zuerst die Lageranwendung starten, um der lautesten Forderung nachzukommen.",
          "verdict": "avoid",
          "outcome": "Die Ausrufung verzögert sich, und dem angeforderten Dienst könnten Abhängigkeiten fehlen.",
          "explain": "Der Plan benennt eine Stellvertretung für den Fall, dass die Koordinationsperson fehlt. Die Wiederherstellung folgt den BIA-Prioritäten und nicht der Zahl oder Dringlichkeit der Forderungen. Gemeinsam genutzte Abhängigkeiten sind zuerst wiederherzustellen."
        }
      ]
    },
    "validate": {
      "prompt": "Die Lageranwendung läuft in der Wiederherstellungsumgebung. Die Lagerleitung hat jedoch weder einen repräsentativen Arbeitsablauf noch den wiederhergestellten Datenstand geprüft. Was sollte das Team vor der Meldung der Wiederherstellung tun?",
      "choices": [
        {
          "label": "Die Wiederherstellung für abgeschlossen erklären, weil der Anwendungsprozess läuft.",
          "verdict": "avoid",
          "outcome": "Ein gestarteter Prozess wird mit der Wiederherstellung des Geschäftsbetriebs verwechselt.",
          "explain": "Der Plan verlangt Prüfungen der Datenintegrität und des RPO sowie die Bestätigung durch geschäftliche Nutzende. Ein laufender Prozess belegt nicht, dass der Arbeitsablauf oder die wiederhergestellten Datensätze verwendbar sind."
        },
        {
          "label": "Die Lagerleitung einen repräsentativen Arbeitsablauf prüfen, den Wiederherstellungspunkt mit dem RPO abgleichen und das Ergebnis dokumentieren lassen.",
          "verdict": "best",
          "outcome": "Der Wiederherstellungsnachweis stützt sich auf betriebliche und datenbezogene Belege.",
          "explain": "Die geschäftliche Prüfung bestätigt, dass der Dienst die Arbeit unterstützt. Der Abgleich des Wiederherstellungspunkts zeigt, ob das Ziel für den Datenverlust eingehalten wurde."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Nur eine Person kann den Katastrophenfall ausrufen.** Benennen Sie immer Stellvertreter und klare Kriterien.
- **Kontaktlisten nur auf Unternehmenssystemen speichern.** Halten Sie aktuelle Kopien offline verfügbar.
- **In der falschen Reihenfolge wiederherstellen.** Folgen Sie den BIA-Prioritäten, beginnend mit gemeinsam genutzter Infrastruktur.
- **Die Sicherheit am Ausweichstandort absenken.** Wiederherstellungsumgebungen benötigen dieselben Kontrollen.
- **Fachliche Validierung überspringen.** Ein wiederhergestelltes System gilt erst als wiederhergestellt, wenn Benutzer seine Funktion bestätigen.
- **Die Rückkehr zum Primärstandort vergessen.** Sie ist selbst eine geplante, risikoreiche Änderung.
:::

:::exam-lens Prüfungsschwerpunkt
- Den DR-Prozess beschreiben: Reaktion, Ausrufung, Bewertung, Wiederherstellung und Rückkehr.
- DR-Rollen und die Notwendigkeit von Stellvertretern benennen.
- Kommunikation für interne und externe Zielgruppen planen.
- BIA-Prioritäten, RTO und RPO während der Wiederherstellung anwenden.
- Erklären, warum Schulungen und Aktualisierungen nach Ereignissen Teil von DR sind.
:::

## Zusammenfassung

- DR stellt IT-Dienste nach einer schweren Störung wieder her; es ist Teil der Notfallplanung.
- Menschenleben gehen vor; danach bewerten und den Katastrophenfall formell ausrufen.
- Jede Rolle hat geschulte Hauptverantwortliche und Stellvertreter mit Offline-Kontaktdaten.
- Kommunizieren Sie frühzeitig und regelmäßig mit Belegschaft, Führungskräften, Kunden, Lieferanten und Aufsichtsbehörden.
- Stellen Sie in BIA-Prioritätsreihenfolge wieder her, wahren Sie Sicherheitskontrollen und holen Sie die fachliche Validierung ein.
- Schulen Sie Teams und aktualisieren Sie den Plan nach jeder Übung und jedem Ereignis.
