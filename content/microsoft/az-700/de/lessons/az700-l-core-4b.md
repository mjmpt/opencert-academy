---
id: az700-l-core-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: de
title: DDoS-Schutz anwenden und Ergebnisse der Netzwerksicherheit bewerten
summary: Prüfen Sie den Umfang des DDoS-Schutzes und unterscheiden Sie Angriffstelemetrie von Defender for Cloud-Empfehlungen zur Sicherheitslage
  und modellierten Angriffspfaden.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
  title: Azure DDoS Protection overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides enhanced DDoS mitigation features to defend against DDoS attacks
- url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/secure-score-security-controls
  title: Secure score and security controls (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - The secure score aggregates security findings into a single score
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
Ein öffentlicher Ticketdienst verzeichnet während einer geplanten Veranstaltung ein hohes eingehendes Datenverkehrsvolumen. Das Netzwerkteam muss bestätigen, ob der DDoS-Schutz konfiguriert ist, wo Angriffstelemetrie überprüft werden kann und wie separate Defender for Cloud-Befunde zu exponierten Netzwerkressourcen priorisiert werden. Der Sicherheitsmanager möchte Belege, die die Angriffsminderung von Empfehlungen zur Sicherheitslage unterscheiden.
:::

## Was Sie wissen müssen

### DDoS-Schutz ist eine Verfügbarkeitskontrolle

Azure DDoS Protection hilft, öffentlich zugängliche Ressourcen in virtuellen Netzwerken vor verteilten Denial-of-Service-Angriffen zu schützen. DDoS Network Protection ist einem virtuellen Netzwerk zugeordnet und schützt berechtigte öffentliche IP-Ressourcen in diesem Netzwerk. Der Schutzplan und die Netzwerkzuordnung müssen Teil des Entwurfs sein. Allein das Vorhandensein eines öffentlichen Endpunkts belegt nicht, dass der vorgesehene Schutz aktiv ist.

Der DDoS-Schutz konzentriert sich auf die Verfügbarkeit bei Angriffen auf Netzwerkebene. Er ist weder eine Anwendungsfirewall noch eine Identitätskontrolle oder ein Ersatz für sicheres Anwendungsdesign. Eine Web Application Firewall begegnet Bedrohungen auf der HTTP-Anwendungsebene durch eigene Richtlinien und Regeln. Netzwerksicherheitsgruppen filtern den Datenverkehr anhand konfigurierter Regeln. Diese Dienste decken unterschiedliche Bedrohungsebenen ab und können gemeinsam eingesetzt werden.

Wenn der Schutz aktiviert ist, überwacht Azure Datenverkehrsmuster und wendet Schutzmaßnahmen an, sobald ein Angriff erkannt wird. Betreiber sollten wissen, welche virtuellen Netzwerke und öffentlichen IP-Ressourcen abgedeckt sind, wie Angriffstelemetrie und Berichte zu Schutzmaßnahmen angezeigt werden und wer Benachrichtigungen erhält. Eine Planspielübung sollte die Vorfallkontakte und die Reaktionsschritte des Anwendungsteams überprüfen. Setzen Sie einen konfigurierten Plan nicht mit einem erprobten Vorfallprozess gleich.

### Defender for Cloud-Befunde als Nachweise zur Sicherheitslage lesen

Microsoft Defender for Cloud stellt Empfehlungen und Kontext zur Sicherheitslage für Cloudressourcen bereit. Secure Score fasst die Sicherheitslage anhand von Empfehlungen und Sicherheitskontrollen zusammen. Eine netzwerkbezogene Empfehlung weist auf eine Konfigurationslücke oder Verbesserungsmöglichkeit hin. Sie bedeutet nicht, dass gerade ein DDoS-Angriff stattfindet. Priorisieren Sie eine Empfehlung nach Exposition, geschäftlicher Kritikalität, Ausnutzbarkeit und Auswirkungen der Behebung. Weisen Sie anschließend eine verantwortliche Person und einen Fälligkeitstermin zu.

Die Analyse von Angriffspfaden identifiziert mögliche Wege, über die ein Angreifer durch die Kombination relevanter Sicherheitsbedingungen eine hochwertige Ressource erreichen könnte. Der Pfad hilft Teams zu verstehen, wie ein Konfigurationsproblem zum Risiko beiträgt. Überprüfen Sie die Knoten und Kanten, bestätigen Sie, dass die Ressourcen und Beziehungen aktuell sind, und ermitteln Sie die konkrete Abhilfemaßnahme, die den Pfad unterbricht. Ein Angriffspfad ist ein Ergebnis der Risikoanalyse und kein Beleg dafür, dass ein Angreifer ihn durchlaufen hat.

Mit Cloud Security Explorer können Sicherheitsteams die Sicherheitslage und Ressourcenbeziehungen in der Cloud abfragen und untersuchen. Verwenden Sie das Tool, um Ressourcen zu ermitteln, die einer Risikofrage entsprechen, etwa öffentlich exponierte Ressourcen mit Verbindungen zu vertraulichen Daten. Es ergänzt Empfehlungen und Angriffspfade durch die Ermittlung und Untersuchung von Ressourcen. Prüfen Sie Umfang, Abonnementauswahl und Berechtigungen, bevor Sie ein leeres Ergebnis als Beweis dafür werten, dass keine Ressource exponiert ist.

### Betriebliche Signale getrennt betrachten

DDoS-Telemetrie zeigt, ob der Schutz einen Angriff erkannt oder abgewehrt hat und wie sich die geschützte Ressource verhalten hat. Defender-Empfehlungen zeigen, ob die Konfiguration einer Ressource eine Sicherheitskontrolle oder bewährte Vorgehensweise erfüllt. Angriffspfade zeigen einen modellierten Weg durch Bedingungen, die das Risiko erhöhen können. Cloud Security Explorer unterstützt Abfragen zu Beziehungen im Sicherheitsstatus. Diese Ansichten zur Sicherheit hängen zusammen, doch ihre Belege und Reaktionsmaßnahmen unterscheiden sich.

Ein guter Betriebsablauf verknüpft jeden Befund mit einer verantwortlichen Person für die jeweilige Kontrolle. Der Netzwerkbetrieb verantwortet den Schutzumfang, die Telemetrie und die Reaktion auf Verfügbarkeitsprobleme. Das Cloud-Sicherheitsteam verantwortet die Triage der Sicherheitslage und die Risikopriorisierung. Der Anwendungsverantwortliche überprüft die Auswirkungen auf Benutzer und die Wiederherstellung. Jedes Team sollte Zeitstempel, Ressourcenkennungen und Vorfallreferenzen zur Korrelation der Belege verwenden, ohne eine Score-Änderung als Ausfallbenachrichtigung zu behandeln.

## So funktioniert es in der Praxis

Vor dem Start des Ticketverkaufs erfasst das Unternehmen die öffentlichen IP-Ressourcen, über die Benutzer auf die Anwendung zugreifen. Der Netzwerkingenieur überprüft, ob das relevante VNet der vorgesehenen DDoS Network Protection-Konfiguration zugeordnet ist und ob die öffentlichen IP-Ressourcen im Schutzumfang liegen. Das Team bestätigt den Zugriff auf Überwachungsansichten und testet den Benachrichtigungsweg mit einer Benachrichtigung in einer Nichtproduktionsumgebung. Im Ablaufplan für die Veranstaltung sind die Personen benannt, die die Angriffstelemetrie prüfen und mit dem Anwendungsteam kommunizieren.

Während eines Ereignisses prüft der Betreiber die DDoS-Überwachungsdaten und die Dienstzustandssignale der geschützten Ressourcen. Wird eine Schutzmaßnahme gemeldet, hält der Vorfalldatensatz die betroffene öffentliche IP-Adresse, Start- und Endzeit, beobachtete Auswirkungen und Details zur Schutzmaßnahme fest. Anwendungsprotokolle und die Telemetrie der WAF helfen festzustellen, ob auch legitime Anforderungen betroffen sind. Der DDoS-Schutz auf Netzwerkebene erklärt nicht jede 5xx-Antwort oder Verlangsamung der Anwendung.

Bei einer getrennten Überprüfung der Sicherheitslage zeigt Defender for Cloud eine Netzwerkempfehlung für einen Verwaltungendpunkt, der breiter als erforderlich exponiert ist. Die prüfende Person kontrolliert den Umfang, die verantwortliche Person und den Behebungspfad. Ein Angriffspfad verbindet diesen Endpunkt über eine Identitäts- oder Netzwerkbeziehung mit einer vertraulichen Workload. Das Team entfernt die unnötige Exposition, bestätigt, dass der Pfad nicht mehr vorhanden ist, und dokumentiert den Empfehlungsstatus. Vor der Bereitstellung in der Produktion sollte die Behebung auf betriebliche Auswirkungen getestet werden.

Für eine umfassendere Suche fragt ein Sicherheitsanalyst Cloud Security Explorer nach Ressourcen ab, die einer festgelegten Expositionsbedingung entsprechen. Der Analyst dokumentiert die Abfragekriterien und den Abonnementumfang und überprüft anschließend repräsentative Ergebnisse anhand der Ressourcenkonfiguration. So werden überzogene Schlussfolgerungen vermieden, die auf einer ausgelassenen Abonnementauswahl oder einer zu eng gefassten Bedingung beruhen.

| Beweisquelle | Was sie belegen kann | Verantwortliche Stelle |
| --- | --- | --- |
| DDoS-Überwachung und Berichte zu Schutzmaßnahmen | Schutzaktivität und betroffene öffentliche Ressource während eines Ereignisses | Netzwerkbetrieb |
| Defender for Cloud Secure Score | Empfehlungen zur Sicherheitslage und Status der Sicherheitskontrollen | Cloud-Sicherheit und Ressourcenverantwortliche |
| Analyse von Angriffspfaden | Modellierter Pfad, der das Risiko für eine Ressource erhöht | Sicherheitsarchitektur und Verantwortliche entlang des Pfads |
| Cloud Security Explorer | Ressourcen und Beziehungen, die einer Untersuchungsabfrage entsprechen | Cloud-Sicherheitsanalyst |
| WAF-Protokolle | Überprüfung von Anforderungen auf Anwendungsebene und Regelergebnisse | Anwendungssicherheit |

:::predict Eine öffentliche Anwendungs-IP gehört zu einem VNet mit DDoS Network Protection. Defender for Cloud zeigt außerdem eine Empfehlung und einen Angriffspfad zu einer sensiblen Workload. Beweist das einen aktiven Angriff, und was sollte jedes Team prüfen?
Nein. Die Überwachungs- und Abwehrtelemetrie von DDoS liefert Nachweise für ein aktuelles Ereignis auf Netzwerkebene. Die Empfehlung beschreibt eine Lücke im Sicherheitsstatus, während der Angriffspfad verknüpfte Bedingungen modelliert, die das Risiko erhöhen könnten. Der Netzbetrieb sollte den geschützten VNet- und Bereich der öffentlichen Ressource bestätigen und die Ereignistelemetrie für den Vorfallszeitraum prüfen. Die Cloud-Sicherheit sollte die Empfehlung, Knoten des Pfads, Ressourcenbeziehungen und Abonnementbereich validieren und dann eine gezielte Behebung zuweisen. Die Anwendungsverantwortung sollte Auswirkungen auf den Dienst mit Anwendungs- und WAF-Protokollen abgleichen. Ein Befund zum Sicherheitsstatus kann auch ohne aktiven Angriff rasch behoben werden müssen, ist aber kein Beweis für eine Kompromittierung. Prüfen Sie nach einer kontrollierten Konfigurationsänderung, ob der modellierte Pfad verschwunden ist und der Dienst weiterhin ordnungsgemäß funktioniert.
:::
```oca-lab
{
  "id": "az700-core4b-risk-triage-v1",
  "type": "branch",
  "title": "Netzwerkrisiko-Nachweise bewerten",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Ein Angriffspfad in Defender for Cloud nennt einen öffentlichen Verwaltungsendpunkt und eine sensible Workload. Was sollten Sie prüfen, bevor Sie dies als Sicherheitsvorfall einstufen?",
      "choices": [
        {
          "label": "Allein aufgrund des Pfadergebnisses eine Kompromittierung erklären.",
          "verdict": "avoid",
          "outcome": "Für die Vorfallsbehauptung fehlen Laufzeitnachweise.",
          "explain": "Eine modellierte Beziehung belegt nicht, dass ein Angreifer sie genutzt hat."
        },
        {
          "label": "Aktuelle Ressourcen, Beziehungen und Abonnementbereich validieren.",
          "verdict": "best",
          "outcome": "Das Team weiß, ob der modellierte Pfad noch zutrifft.",
          "explain": "Die Angriffspfadanalyse modelliert Risikobedingungen und beweist keine tatsächliche Nutzung des Pfads.",
          "next": "signal"
        }
      ]
    },
    "signal": {
      "prompt": "Der Pfad ist bestätigt, und der Dienst meldet einen Verkehrsspitzenwert. Welche Nachweise sollte der Netzbetrieb zur Bewertung der DDoS-Abwehraktivität nutzen?",
      "choices": [
        {
          "label": "DDoS-Überwachungs- und Abwehrtelemetrie für die geschützte öffentliche IP und den betreffenden Zeitraum prüfen.",
          "verdict": "best",
          "outcome": "Das Team kann Schutzaktivität und Ressourcenauswirkungen bewerten.",
          "explain": "DDoS-Telemetrie meldet Erkennung und Abwehr auf Netzwerkebene für Ressourcen im Geltungsbereich."
        },
        {
          "label": "Secure Score als Signal für einen aktuellen Angriff verwenden.",
          "verdict": "avoid",
          "outcome": "Nachweise zum Sicherheitsstatus werden mit Laufzeittelemetrie verwechselt.",
          "explain": "Secure Score fasst Empfehlungen und den Status von Kontrollen zusammen."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- DDoS-Schutz mit einer Web Application Firewall gleichzusetzen. Sie decken unterschiedliche Datenverkehrsebenen und Signale ab.
- Davon auszugehen, dass jede öffentliche IP-Adresse im Abonnement geschützt ist. Überprüfen Sie die VNet-Zuordnung und den Ressourcenbereich.
- Eine Defender-Empfehlung als Beleg für einen aktiven Angriff zu lesen. Sie beschreibt die Sicherheitslage, keinen laufenden Angriffsverkehr.
- Einen Angriffspfad als Beweis für eine Kompromittierung zu behandeln. Er modelliert Risikobeziehungen und erfordert Überprüfung und Behebung.
- Einen höheren Secure Score als Beweis für einen fehlerfreien Dienst zu deuten. Sicherheitslage und Laufzeitverfügbarkeit sind unterschiedliche Messgrößen.
- Ein leeres Ergebnis in Cloud Security Explorer zu akzeptieren, ohne Abfrageumfang und Berechtigungen zu prüfen.
:::

:::exam-lens Prüfungsschwerpunkte
- Wählen Sie DDoS Network Protection für den Schutz der Verfügbarkeit von abgedeckten öffentlichen Ressourcen auf Netzwerkebene.
- Unterscheiden Sie DDoS-Schutzmaßnahmen von der WAF-Überprüfung und der NSG-Filterung.
- Interpretieren Sie Secure Score und Empfehlungen als Nachweise zur Sicherheitslage.
- Verwenden Sie die Analyse von Angriffspfaden, um verknüpfte Risikobedingungen zu verstehen, nicht um eine Kompromittierung zu behaupten.
- Verwenden Sie Cloud Security Explorer, um Ressourcenbeziehungen abzufragen und den Suchumfang zu überprüfen.
:::

## Zusammenfassung

- DDoS-Schutz begegnet Verfügbarkeitsangriffen auf Netzwerkebene bei Ressourcen im Schutzumfang.
- WAF, NSGs und DDoS-Schutz decken unterschiedliche Kontrollen und Belege ab.
- Defender for Cloud-Empfehlungen und Secure Score beschreiben die Sicherheitslage.
- Angriffspfade modellieren Risikobeziehungen und helfen, gezielte Behebungen zu planen.
- Cloud Security Explorer unterstützt eine auf Ressourcen und ihre Beziehungen begrenzte Untersuchung.
