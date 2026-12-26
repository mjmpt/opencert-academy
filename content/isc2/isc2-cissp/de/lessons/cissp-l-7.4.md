---
id: cissp-l-7.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.4
lang: de
title: Grundlegende Konzepte des Sicherheitsbetriebs anwenden
summary: Need-to-Know, Least Privilege, Aufgabentrennung (Separation of Duties), Verwaltung privilegierter Konten, Jobrotation, Pflichturlaub
  und Service Level Agreements im täglichen Betrieb angewendet.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/need_to_know
  title: Need-to-know (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - need-to-know
- url: https://csrc.nist.gov/glossary/term/separation_of_duty
  title: Separation of duty (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - separation
- url: https://csrc.nist.gov/glossary/term/service_level_agreement
  title: Service level agreement (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - service level agreement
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
Eine Regionalbank entdeckt, dass ein langjähriger IT-Administrator über Jahre hinweg stillschweigend die E-Mails von Führungskräften gelesen hat. Er war der Einzige, der das Mailsystem verwaltete, nahm nie länger als zwei Tage Urlaub, genehmigte seine eigenen Änderungen und besaß Domain-Admin-Rechte, „weil es einfacher war“. Als er schließlich für eine Familienhochzeit zwei Wochen Urlaub nahm, bemerkte seine Vertretung eine Weiterleitungsregel, die den Posteingang des CEO in ein verstecktes Postfach kopierte. Der Vorstand fragt, welche grundlegenden Betriebskontrollen gefehlt haben. Die Antwort listet die meisten Grundkonzepte des Sicherheitsbetriebs auf.
:::

## Was Sie wissen müssen

### Need-to-Know

**Need-to-Know** beschränkt den Zugriff auf Informationen auf das, was eine Person für ihre aktuellen Aufgaben benötigt, selbst wenn ihre Freigabe oder Rolle mehr erlauben würde. Ein Mail-Administrator muss das Mailsystem betreiben, nicht die Nachrichten des CEO lesen. Need-to-Know wird durch Zugriffskonzepte, Überwachung und bei sensiblen Inhalten durch technische Kontrollen wie Verschlüsselung durchgesetzt, die Administratoren nicht umgehen können.

### Least Privilege

**Least Privilege** (Prinzip der minimalen Rechte) erteilt Benutzern, Prozessen und Systemen nur die Berechtigungen, die sie zur Erfüllung ihrer Aufgaben benötigen, und auch nur so lange wie nötig. Im Betrieb bedeutet dies getrennte Administratorkonten, eng zugeschnittene Admin-Rollen (Mail-Admin ist kein Domain-Admin), Just-in-Time-Rechteausweitung (JIT) und regelmäßiges Entfernen nicht mehr genutzter Rechte.

### Aufgabentrennung und Zuständigkeiten

**Aufgabentrennung (Separation of Duties, SoD)** teilt eine sensible Aufgabe so auf, dass keine einzelne Person sie allein abschließen kann, wodurch das Risiko von Betrug und Fehlern sinkt. Beispiele: Eine Person beantragt eine Änderung, eine andere genehmigt sie; eine Person legt einen Lieferanten an, eine andere gibt Zahlungen frei; eine Person schreibt Code, eine andere stellt ihn bereit. Ein verwandtes Konzept, das **Vier-Augen-Prinzip (Two-Person Control / Dual Control)**, verlangt das gemeinsame Handeln zweier Personen, etwa zwei Schlüssel für einen Tresor oder zwei Freigaben für eine große Überweisung. SoD funktioniert nur, wenn **Absprachen (Collusion)** schwieriger sind als ein Alleingang; daher unterstützen Überwachung und Rotation dieses Prinzip.

### Verwaltung privilegierter Konten

Privilegierte Konten können Systeme verändern und Daten lesen. Zu den Kontrollen gehören ein Inventar privilegierter Konten, getrennte Admin-Identitäten, Tresor-Verwaltung (Vaulting) und Rotation von Zugangsdaten, Sitzungsaufzeichnung, Just-in-Time-Rechteausweitung und häufige Überprüfungen. Privilegierte Aktivitäten werden in ein System protokolliert, das privilegierte Benutzer nicht verändern können.

### Jobrotation und Pflichturlaub

**Jobrotation** versetzt Mitarbeitende in regelmäßigen Abständen zwischen Rollen. Sie verringert die Abhängigkeit von einer einzelnen Person, verteilt Wissen und erschwert langfristigen Betrug, da eine Nachfolge Unregelmäßigkeiten bemerken kann. **Pflichturlaub (Mandatory Vacations)** verpflichtet Mitarbeitende in sensiblen Rollen, zusammenhängende freie Tage zu nehmen, oft ein oder zwei Wochen, während derer jemand anderes ihre Aufgaben übernimmt. Betrugsmodelle, die tägliche Aufmerksamkeit erfordern, werden genau während solcher Abwesenheiten aufgedeckt, wie im Szenario.

### Service Level Agreements

Ein **Service Level Agreement (SLA)** ist ein Vertrag oder eine Vereinbarung, die das erwartete Leistungsniveau zwischen Anbieter und Kunde festlegt, mit messbaren Zielen wie Verfügbarkeit, Reaktionszeiten und Zeiten bis zur Störungsbehebung sowie Konsequenzen bei Verfehlung der Ziele. Verwandte Begriffe sind ein **Operational Level Agreement (OLA)** zwischen internen Teams und **Underpinning Contracts** mit Lieferanten. Für den Sicherheitsbetrieb decken SLAs Punkte wie Reaktionszeiten auf Sicherheitsvorfälle, Patch-Fristen, Protokollaufbewahrung und Meldefristen bei Sicherheitsverletzungen durch Lieferanten ab.

### Zusammenspiel der Konzepte

| Konzept | Reduziertes Risiko | Beispielkontrolle |
|---|---|---|
| Need-to-Know | Unnötige Offenlegung von Daten | Postfachzugriff nur über genehmigten, protokollierten Prozess |
| Least Privilege | Missbrauch und Schadensausmaß eines Angriffs | Eng zugeschnittene Admin-Rollen, JIT-Elevation |
| Aufgabentrennung | Betrug und unbemerkte Fehler | Antragsteller und Genehmiger einer Änderung sind verschiedene Personen |
| Verwaltung privilegierter Konten | Missbrauch mächtiger Konten | Passwort-Vault, Sitzungsaufzeichnung, Überprüfung |
| Jobrotation | Wissensmonopole und verdeckter Betrug | Geplante Rotation alle 12 bis 24 Monate |
| Pflichturlaub | Fortlaufend verschleierter Betrug | Zwei zusammenhängende Wochen Urlaub pro Jahr |
| SLAs | Unklare Erwartungen gegenüber Anbietern | Zielvorgaben für Vorfallreaktion und Benachrichtigung |

### Umsetzung dieser Konzepte in kleinen Teams

Kleine Organisationen sagen oft, Aufgabentrennung sei mit drei IT-Mitarbeitenden unmöglich. Es ist schwieriger, aber nicht unmöglich. Nutzen Sie kompensierende Kontrollen: Eine Führungskraft oder ein externer Dienstleister prüft Protokolle privilegierter Aktivitäten, Änderungen benötigen die Freigabe einer zweiten Person, auch wenn diese nicht technisch ist, und kritische Aktionen wie Änderungen an Zahlungsdaten erfordern zwei Personen aus dem Fachbereich. Auch Automatisierung hilft, denn eine Deployment-Pipeline kann erzwingen, dass niemand Code ohne Peer-Review ausrollt.

## So funktioniert es in der Praxis

### Der Korrekturplan der Bank

```text
1. Dauerhafte Domain-Admin-Rechte beim Mail-Administrator entfernen; eng zugeschnittene
   Mail-Admin-Rolle einrichten; Domain-Admin nur per JIT mit Genehmigung.
2. Zugriff auf Postfächer anderer Benutzer nur über protokollierten Antrag mit Freigabe
   durch Rechtsabteilung oder HR; Alarme bei neuen Weiterleitungsregeln an versteckte oder externe Postfächer.
3. Änderungen am Mailsystem: Antragsteller und Genehmiger müssen unterschiedliche Personen sein
   (im Ticketsystem erzwungen).
4. Zweiter geschulter Mail-Administrator; Jobrotationsplan für Infrastrukturrollen.
5. Zwei Wochen zusammenhängender Pflichturlaub für privilegierte IT-Mitarbeitende und
   Finanzpersonal mit Zahlungsbefugnis; Zugriffe während des Urlaubs ausgesetzt.
6. PAM-Vault und Sitzungsaufzeichnung für alle Admin-Sitzungen; monatliche Prüfung durch
   die Sicherheit, nicht durch die Administratoren selbst.
7. SLA mit dem Managed-Mail-Anbieter aktualisiert: Meldung von Sicherheitsverletzungen innerhalb von 24 Std.,
   Admin-Aktivitätsprotokolle an das SIEM der Bank geliefert.
```

### Prüfen, ob die Kontrollen wirken

Die interne Revision zieht Stichproben von Änderungen, um getrennte Antragsteller und Genehmiger zu bestätigen, prüft Urlaubsnachweise auf Einhaltung des Pflichturlaubs und kontrolliert, ob Alarme zu Weiterleitungsregeln im SOC eingehen.

:::predict Ein kleines IT-Team hat eine einzige Mailadministration mit weitreichenden dauerhaft geltenden Rechten. Dieselbe Person kann Änderungen beantragen und genehmigen. Welche Kontrolle sollte die Leitung zuerst einführen, um das unmittelbare Risiko zu verringern?
Die Leitung sollte unnötige dauerhafte Berechtigungen entziehen und für sensible Änderungen eine separate Genehmigung verlangen. Die Mailadministration kann für Routineaufgaben eine begrenzte Rolle verwenden und für Aufgaben mit weitergehenden Rechten eine zeitlich befristete Erhöhung beantragen. Eine Führungskraft kann die Änderung auch ohne tiefgehende technische Kenntnisse genehmigen, indem sie Zweck, Umfang, Zeitpunkt und Rücksetzplan prüft. Privilegierte Aktionen sollten an einem Ort protokolliert werden, den die Mailadministration nicht verändern kann. Eine unabhängige Person sollte die Protokolle prüfen. Jobwechsel und verpflichtender Urlaub helfen mit der Zeit, verborgene Abhängigkeiten aufzudecken. Sie ersetzen jedoch weder das Prinzip der geringsten Rechte noch eine unabhängige Genehmigung im aktuellen Fall. Das Team sollte für Notfälle einen geregelten Ablauf mit nachträglicher Prüfung durch eine zweite Person dokumentieren, damit Dringlichkeit nicht zum routinemäßigen Umgehen der Kontrollen führt. Benennen Sie für einen Wartungsantrag am Wochenende eine zweite Führungskraft, die die Änderung genehmigen kann, sowie eine prüfende Person, die das Aktivitätsprotokoll mit dem Ticket abgleicht. Dokumentieren Sie das Ablaufdatum des vorübergehenden Zugriffs und bestätigen Sie nach Ende des Zeitfensters, dass er abgelaufen ist.
:::

:::warning Häufige Fehler
- **Umfangreiche Admin-Rechte aus Bequemlichkeit vergeben.** Rollen eingrenzen und Rechte nur bei Bedarf erhöhen.
- **Eine Person, die alles weiß und kontrolliert.** Schafft sowohl ein Betrugsrisiko als auch ein Verfügbarkeitsrisiko.
- **Pflichturlaub ohne Aussetzung der Zugriffe.** Wenn die Person sich weiterhin täglich anmeldet, geht die Verschleierung weiter.
- **Aufgabentrennung, die von Werkzeugen nicht erzwungen wird.** Richtlinien allein lassen sich leicht umgehen.
- **Administratoren prüfen ihre eigenen Aktivitäten.** Die Prüfung muss unabhängig erfolgen.
- **SLAs ohne Sicherheitsklauseln.** Nehmen Sie Benachrichtigungs-, Reaktions- und Nachweispflichten auf.
:::

:::exam-lens Prüfungsschwerpunkt
- Need-to-Know von Least Privilege abgrenzen.
- Aufgabentrennung und Vier-Augen-Prinzip auf einen Prozess anwenden.
- Erklären, wie Jobrotation und Pflichturlaub Betrug aufdecken.
- Kontrollen für die Verwaltung privilegierter Konten beschreiben.
- SLAs, OLAs und die darin aufzunehmenden Sicherheitsvorgaben erläutern.
:::

## Zusammenfassung

- Need-to-Know begrenzt Informationen; Least Privilege begrenzt Berechtigungen und Zeitdauer.
- Aufgabentrennung verhindert, dass eine Person eine sensible Aufgabe allein abschließt.
- Privilegierte Konten benötigen Inventar, Vaulting, JIT, Aufzeichnung und unabhängige Überprüfung.
- Jobrotation und Pflichturlaub decken verborgenen Betrug auf und mindern Schlüsselpersonenrisiken.
- SLAs setzen messbare Leistungs- und Sicherheitserwartungen gegenüber Anbietern fest.
- Erzwingen Sie diese Konzepte in den Werkzeugen und überprüfen Sie sie durch Audits.
