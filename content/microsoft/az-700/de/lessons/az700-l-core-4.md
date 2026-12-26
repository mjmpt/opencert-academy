---
id: az700-l-core-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: de
title: Azure-Netzwerkzustand diagnostizieren und überwachen
summary: Wählen Sie Network-Watcher-Diagnosen, Connection Monitor und Netzwerkeinblicke abhängig von Umfang und Dauer des Netzwerkproblems aus.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-watcher-overview
  title: Azure Network Watcher overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides a suite of tools to monitor, diagnose, view metrics
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-insights-overview
  title: Azure Monitor Network Insights (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - It also provides access to network monitoring capabilities like Connection monitor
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
Ein Team einer Einzelhandelsplattform erhält Meldungen, dass Checkout-VMs in einer Region zeitweise einen Zahlungsendpunkt nicht erreichen können. Der Helpdesk hat Screenshots einer grünen VM-Integritätsanzeige, aber keine Belege zu Paketverlusten, Routenauswahl oder der verantwortlichen Netzwerkkomponente. Die Betriebsleitung verlangt eine wiederholbare Diagnose und eine Überwachungsansicht, die den nächsten Vorfall erkennen kann.
:::

## Was Sie wissen müssen

### Punktuelle Diagnosen von laufender Überwachung unterscheiden

Azure Network Watcher bietet Netzwerkdiagnose- und Überwachungsfunktionen für Azure-Ressourcen virtueller Netzwerke. Seine Tools beantworten gezielte Fragen zu einem bestimmten Datenfluss oder einer Schnittstelle. Azure Monitor erfasst und präsentiert Betriebsdaten, während Netzwerkeinblicke den Zustand von Ressourcen, Konnektivität und Verkehrskontext im Azure-Portal sichtbar machen. In der Prüfung müssen Sie das Tool passend zum Symptom auswählen und dürfen nicht alle Überwachungsansichten als austauschbar behandeln.

IP flow verify wertet eine NSG-Entscheidung für eine angegebene Schnittstelle und ein Paket-Tupel aus, einschließlich Quelle, Ziel, Protokoll und Ports. Das Tool kann die Regel nennen, die die Entscheidung verursacht hat. Es kann nicht nachweisen, dass die Zielanwendung auf Verbindungen wartet oder dass eine Firewall-Appliance den Datenfluss zulässt. Die Diagnose Next hop ermittelt das Routenziel, das Azure von einer VM-Schnittstelle aus für ein Ziel verwendet. Verwenden Sie sie, um zwischen einem Pfad zum Internet, einem Gateway, einer NVA oder einem nicht erreichbaren Ziel zu unterscheiden.

Connection troubleshoot testet die Konnektivität von einer Azure-VM zu einem Ziel. Das Tool kann dabei helfen, einen Konnektivitätsfehler entlang des getesteten Pfads zu ermitteln. Connection Monitor überwacht kontinuierlich die Verbindung zwischen konfigurierten Endpunkten und meldet Messwerte wie Paketverlust und Latenz. Es eignet sich besser, wenn eine Verbindung über einen längeren Zeitraum beobachtet und eine Verschlechterung erkannt werden soll, statt zum Zeitpunkt eines Tickets eine einzelne Diagnose auszuführen.

Packet capture zeichnet Netzwerkverkehr für eine tiefergehende Protokollanalyse auf, wenn einfachere Diagnosen einen Fehler nicht erklären. Dabei können sensible Daten entstehen. Begrenzen Sie daher Umfang und Dauer der Aufzeichnungen sowie den Zugriff darauf gemäß dem Vorfallverfahren der Organisation. Ein Flowprotokoll stellt Metadaten zu Netzwerkdatenflüssen für spätere Analysen und Trendermittlungen bereit. Es ist keine Paketerfassung und enthält keine Anwendungslastdaten.

### Netzwerkeinblicke für Ressourcenkontext verwenden

Netzwerkeinblicke bündeln Ansichten zu Netzwerkressourcen und Informationen über deren Konnektivität oder Datenverkehr. Eine Topologieansicht kann einem Betreiber helfen, Beziehungen zwischen Ressourcen und Regionen zu verstehen. Die Ansicht ist eine Betriebshilfe und ersetzt nicht die Prüfung effektiver Routen oder Sicherheitsrichtlinien. Wenn eine Visualisierung einen Pfad nahelegt, überprüfen Sie Route und Richtlinie bei den Ressourcen, die Pakete tatsächlich weiterleiten oder filtern.

Netzwerkzustand, Ressourcenmetriken, Diagnoseergebnisse und Protokolle decken unterschiedliche Zeiträume ab. Ein Integritätssignal kann einen Plattform- oder Ressourcenzustand melden. Eine Metrik kann eine Änderung des Durchsatzes oder des Verbindungsverhaltens zeigen. Ein Diagnosetool testet einen angegebenen Datenfluss. Ein Protokoll zeichnet Ereignisse oder Metadaten zu Datenflüssen über einen längeren Zeitraum auf. Stimmen Sie Zeitstempel und Ressourcenkennungen ab, bevor Sie aus mehreren Ansichten Schlussfolgerungen ziehen.

Azure Monitor for Networks und Network Watcher ergänzen sich. Network Watcher bietet gezielte Netzwerkdiagnosen und Verbindungsüberwachung. Azure Monitor ermöglicht umfassendere Metrik- und Protokollanalysen sowie Warnungen. Netzwerkeinblicke können Visualisierungen auf Ressourcenebene bereitstellen. Wählen Sie für den Vorfall das direkteste Signal aus und verwenden Sie anschließend die zentrale Überwachung, um Wiederholungen zu erkennen und das zuständige Team zu alarmieren.

### Eine nützliche Diagnosesequenz erstellen

Beginnen Sie, sofern zutreffend, mit einem präzisen Fünf-Tupel: Quelladresse, Quellport, Zieladresse, Zielport und Protokoll. Stellen Sie fest, ob die Namensauflösung eine Rolle spielt, indem Sie die aufgelöste Zieladresse testen. Prüfen Sie die effektive Route für die Quellschnittstelle. Wenn die Route stimmt, testen Sie die Sicherheitsregeln. Wenn das Paket zugelassen und geroutet wird, prüfen Sie die Protokolle der Firewall oder NVA und anschließend den Listener am Ziel. Testen Sie auch den Rückweg.

Ein Diagnoseergebnis ist nur so zuverlässig wie seine Eingaben. IP flow verify kann eine NSG-Entscheidung nur für die angegebene Schnittstelle und Flussrichtung melden. Ein Test einer IP-Adresse prüft DNS nicht. Ein Connection-Monitor-Endpunkt mit einem Hostnamen kann je nach Konfiguration und Verhalten des Agents die Namensauflösung einbeziehen. Halten Sie fest, ob das Ziel eine IP-Adresse oder ein vollqualifizierter Domänenname war, damit künftige Vergleiche aussagekräftig sind.

## So funktioniert es in der Praxis

Die Checkout-VM unter 10.70.2.8 verbindet sich über TCP-Port 443 mit einer Zahlungs-API unter 198.51.100.40. Zuerst bestätigt der Betreiber, dass die Anwendung die erwartete Endpunktadresse aufgelöst hat. In Network Watcher führt der Techniker IP flow verify auf der VM-NIC mit ausgehender Richtung, TCP-Protokoll, lokaler Adresse 10.70.2.8, lokalem Port 51000, entfernter Adresse 198.51.100.40 und entferntem Port 443 aus. Wenn das Tool eine NSG-Verweigerung meldet, prüft das Team die benannte Regel und ihre Priorität, bevor es die Richtlinie ändert.

Anschließend verwendet der Betreiber Next hop für 198.51.100.40. Wenn eine virtuelle Appliance gemeldet wird, prüft das Team die Route und Protokolle der NVA. Wenn Internet gemeldet wird, prüft das Team das vorgesehene Egress-Design und die Richtlinie für ausgehenden Datenverkehr. Ist der nächste Hop unerwartet, wird vor einer Änderung der NSG die Routentabelle des Subnetzes und die effektiven Routen geprüft. Eine Sicherheitsregel kann eine falsche Route nicht korrigieren.

Für die laufende Beobachtung richtet das Team einen Connection-Monitor-Test von repräsentativen Anwendungs-VMs zum Zahlungsendpunkt ein. Er verfolgt Erreichbarkeit und Leistung über einen längeren Zeitraum. Das Team wählt die Testhäufigkeit und den Warnschwellenwert anhand seines Dienstziels aus und leitet Warnungen anschließend an die Bereitschaftsgruppe weiter. Ein einzelner erfolgreicher Test zu einem bestimmten Zeitpunkt sollte einen Vorfall nicht beenden, wenn der gemeldete Fehler nur zeitweise auftritt.

Ein nützlicher Vorfallbericht enthält Testquelle, Ziel, Protokoll, Port, Zeitfenster, Routenergebnis, NSG-Ergebnis, Überwachungsdiagramm und gegebenenfalls einen Verweis auf NVA-Protokolle. Mit diesen Belegen kann ein zweiter Techniker die Diagnose wiederholen. Sie helfen außerdem, einen Fehler des Netzwerkpfads von einem Ausfall des Zahlungsdienstes oder einer DNS-Änderung zu unterscheiden.

| Tool oder Ansicht | Hauptfrage | Typische Belege |
| --- | --- | --- |
| IP flow verify | Hat eine NSG-Regel diesen Datenfluss zugelassen oder verweigert? | Entscheidung und zutreffende Regel |
| Next hop | Wohin leitet Azure dieses Ziel? | Ausgewählter Next-Hop-Typ und Adresse |
| Connection troubleshoot | Kann diese Quelle das angegebene Ziel jetzt erreichen? | Konnektivitätsbewertung und Hinweise auf Probleme |
| Connection Monitor | Bleibt die Konnektivität über einen längeren Zeitraum intakt? | Erreichbarkeit, Latenz, Paketverlust und Pfadansicht |
| Netzwerkeinblicke | Welcher Ressourcen- und Topologiekontext hilft, das Problem zu erklären? | Ressourcenansicht, Topologie und Einstiege zu Diagnosen |
| Packet capture | Welche Pakete sind an der ausgewählten Schnittstelle vorhanden? | Protokollaufzeichnung für eine gezielte Analyse |

:::predict Die Checkout-VM meldet zeitweise Fehler bei TCP 443. IP flow verify lässt das angegebene ausgehende Tupel zu, und Next hop wählt die erwartete virtuelle Appliance. Welche Nachweise sollte das Team als Nächstes sammeln, um ein vorübergehendes Pfadproblem von einem Anwendungsausfall zu unterscheiden?
Führen Sie Connection Monitor von repräsentativen Checkout-VMs zum Zahlungsendpunkt über einen geeigneten Beobachtungszeitraum aus und gleichen Sie Erreichbarkeit, Latenz und Paketverlust mit den Appliance-Protokollen und den Zeitstempeln der Anwendung ab. Die zulässige NSG-Entscheidung und die erwartete Route grenzen die offene Frage ein, belegen aber weder, dass die Appliance den Datenverkehr weitergeleitet hat, noch dass der Zahlungsdienst geantwortet hat. Auch ein einzelnes erfolgreiches Ergebnis von Connection troubleshoot schließt zeitweisen Verlust nicht aus. Verwenden Sie denselben Testendpunkt und dasselbe Protokoll, halten Sie fest, ob ein Hostname oder eine Adresse verwendet wird, und vergleichen Sie denselben Zeitraum in Überwachung und Dienstprotokollen. Zeigt die Überwachung einen stabilen Pfad, während Anwendungsfehler anhalten, kann die Anwendungsverantwortung die Listener- oder Abhängigkeitsgesundheit untersuchen. Fallen Beeinträchtigungen mit Appliance-Ereignissen zusammen, hat das Netzteam einen gezielt eingegrenzten Pfadfehler zu prüfen.
:::

:::warning Häufige Fehler
- IP flow verify als Nachweis für den Zustand einer Anwendung von Ende zu Ende verwenden. Das Tool meldet eine Entscheidung zu einer Sicherheitsregel, aber keinen Listener-Status.
- Next hop ausführen, wenn das Problem eine NSG-Verweigerung ist. Das Tool meldet die Weiterleitung, keine Regelauswertung.
- Einen einzelnen Connection-troubleshoot-Test für ein zeitweise auftretendes Problem verwenden. Richten Sie eine laufende Überwachung für wiederholte Beobachtungen ein.
- Eine Topologievisualisierung als Beweis für die ausgewählte Route behandeln. Überprüfen Sie die effektiven Routen an der Quellschnittstelle.
- Flowprotokolle mit einer Paketerfassung verwechseln. Flowdatensätze enthalten Metadaten und zeigen keine Anwendungslastdaten.
- Überwachungsdaten aus verschiedenen Zeiträumen oder von verschiedenen Zielen vergleichen. Stimmen Sie Endpunkt, Protokoll und Zeitstempel ab, bevor Sie Daten miteinander in Beziehung setzen.
:::

:::exam-lens Prüfungsschwerpunkte
- Ordnen Sie IP flow verify Fragen zur Zulassung oder Verweigerung durch eine NSG zu.
- Ordnen Sie Next hop Fragen zur Routenauswahl zu.
- Unterscheiden Sie punktuelle Troubleshoot-Tests von kontinuierlichen Connection-Monitor-Tests.
- Verwenden Sie Netzwerkeinblicke für Topologie- und Ressourcenkontext und überprüfen Sie anschließend Route und Richtlinie direkt.
- Wählen Sie Packet capture, wenn Belege auf Protokollebene erforderlich sind, und begrenzen Sie den Umfang der Aufzeichnung.
:::

## Zusammenfassung

- Network-Watcher-Tools untersuchen gezielte Fragen zu Konnektivität und Routing.
- Connection Monitor ist für die laufende Überwachung von Endpunkten ausgelegt.
- Netzwerkeinblicke liefern Betreibern Ressourcen- und Topologiekontext.
- Metriken, Flowprotokolle, Diagnosen und Paketerfassungen stellen unterschiedliche Belege dar.
- Eine wiederholbare Untersuchung dokumentiert Endpunkte, Protokoll, Zeitpunkt, Route und Sicherheitsbefunde.
