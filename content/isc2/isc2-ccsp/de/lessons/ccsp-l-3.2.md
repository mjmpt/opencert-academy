---
id: ccsp-l-3.2
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-3.2
lang: de
title: Entwurf eines sicheren Rechenzentrums
summary: 'Wie sichere Rechenzentren für Cloud-Dienste entworfen werden: logischer Entwurf mit Mandantentrennung und Zugriffskontrolle, physischer
  Entwurf mit Standortwahl sowie Build-or-Buy-Entscheidungen, Umgebungsdesign (HVAC, Multi-Vendor-Konnektivität) und Ausfallsicherheit bei Stromversorgung,
  Kühlung und Anbindung.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
  title: NIST SP 800-53 Rev. 5 (physical and environmental protection)
  checked: 2026-11-24
  expect:
  - security and privacy controls
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
  title: NIST SP 800-34 Rev. 1, Contingency Planning Guide
  checked: 2026-11-24
  expect:
  - contingency planning
- url: https://www.iso.org/standard/27001
  title: ISO/IEC 27001
  checked: 2026-11-24
  expect:
  - '27001'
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
Eine Regierungsbehörde beschließt, eine Private Cloud für eingestufte Workloads aufzubauen, die nicht an Public-Cloud-Provider ausgelagert werden dürfen, und ein regionaler Cloud-Provider möchte in ein neues Land expandieren. Beide benötigen sichere und ausfallsichere Rechenzentrumsdesigns. Der CISO der Behörde beauftragt die Cloud-Security-Architektur damit, Anforderungen an die Anlage, den Standort, die Umgebungssysteme und die logische Trennung von Mandanten zu definieren sowie zu erläutern, wann es besser ist, selbst zu bauen, Colocation-Flächen anzumieten oder bei einem Provider einzukaufen.
:::

## Was Sie wissen müssen

### Logischer Entwurf

- **Mandantentrennung**: Trennung von Mandanten durch Virtualisierung, Netzwerksegmentierung (VLANs, VXLAN, VRFs), separate Speicherpools oder eigene Verschlüsselungsschlüssel je Mandant sowie für hohe Sicherheitsanforderungen dedizierte Hardware.
- **Zugriffskontrolle**: rollenbasierter Zugriff auf Managementsysteme, Trennung zwischen Betriebspersonal und Mandantendaten, Privileged Access Management sowie Protokollierung aller administrativen Zugriffe.
- **Management-Netzwerke** getrennt vom Mandantenverkehr; Out-of-Band-Zugriff für den Betrieb.
- **Sichere Konfigurationsbaselines** für Hypervisoren, Switches und Storage-Controller.

### Physischer Entwurf

- **Standort**: Vermeidung von Überschwemmungsgebieten, Erdbebenzonen, Einflugschneisen und gefährlichen Nachbarn; Berücksichtigung von politischer Stabilität, Rechtsraum, Nähe zum Personal, Latenz zu den Nutzern sowie Verfügbarkeit von Strom- und Netzbetreibern. Ein Sekundärstandort sollte weit genug entfernt liegen, um nicht von derselben regionalen Katastrophe betroffen zu sein.
- **Build or Buy**: Der Bau eines eigenen Rechenzentrums bietet volle Kontrolle, kostet jedoch Jahre und viel Kapital; die Anmietung von **Colocation**-Flächen liefert Gebäudedienste, während der Kunde seine Racks selbst kontrolliert; der Einkauf von Cloud-Diensten verlagert die Anlagenverantwortung auf den Provider. Die Entscheidung wägt Kontrolle, Compliance, Kosten, Zeit und Fachwissen ab.
- **Perimeter- und Gebäudesicherheit**: Zäune, Poller, kontrollierte Zugangspunkte, Wachpersonal, Kameras, Personenschleusen (Mantraps), Ausweis- und biometrischer Zutritt, Besucherverfahren sowie Zonen mit zunehmender Zutrittsbeschränkung (Lobby, Betrieb, Rechenzentrumsfläche, Cages).

### Umgebungsdesign

- **HVAC**: Kühlkapazität mit Redundanz, Warm- und Kaltgangeinhausung, Überwachung von Temperatur und Luftfeuchtigkeit innerhalb der von Branchenleitlinien (wie ASHRAE) empfohlenen Bereiche.
- **Branderkennung und -bekämpfung**: Brandfrüherkennung und eine für Elektronik geeignete Löschtechnik (gasförmige Clean Agents oder vorgesteuerte Sprinkleranlagen).
- **Wasser- und Leckageerkennung**.
- **Multi-Vendor-Wegeverbindung**: Netzwerkanbindung über mehrere Carrier, die über physisch getrennte Trassen (unterschiedliche Kabelkanäle und Gebäudeeinführungen) ins Gebäude führen, damit ein durchtrenntes Kabel den Standort nicht isoliert.

### Ausfallsicheres Design

- **Stromversorgung**: nach Möglichkeit mehrere Versorgerzuführungen, unterbrechungsfreie Stromversorgungen (USV), Generatoren mit Treibstoff für mehrere Tage und Belieferungsverträgen, automatische Umschalter sowie Redundanzmodelle wie N+1 oder 2N.
- **Kühlungsredundanz** passend zur Stromversorgung.
- **Konnektivitätsredundanz** mit verschiedenen Carriern und Routen.
- **Tier-Klassifizierungen** von Branchenorganisationen beschreiben Redundanz- und Wartbarkeitsstufen; sie helfen beim Vergleich von Anlagen.
- **Tests**: regelmäßige Lasttests der Generatoren, Failover-Tests und Wartung ohne Ausfallzeit (Concurrent Maintainability).

### Bewertung von Provider-Anlagen

Die meisten Organisationen bauen niemals ein eigenes Rechenzentrum; sie bewerten die Anlagen ihrer Cloud- und Colocation-Provider. Nutzen Sie dieselbe Struktur wie beim Entwurf: Standortrisiken, Perimeter- und Gebäudesicherheit, Zugang zur Rechenzentrumsfläche, Umgebungskontrollen, Strom- und Kühlungsredundanz, Carrier-Diversität und Testnachweise. Belege liefern Zertifizierungen (ISO/IEC 27001 mit den Anlagen im Geltungsbereich), SOC 2-Berichte mit physischen Kontrollen, Tier-Zertifizierungen für das Anlagendesign sowie Standortbesichtigungen, sofern der Vertrag diese erlaubt. Fragen Sie gezielt nach, wie der Provider Kundenbereiche trennt, wie er Wartungsarbeiten handhabt, die die Redundanz betreffen, wie viel Treibstoff vorrätig ist und wie er Vorfälle in der Anlage kommuniziert. In der Public Cloud sind physische Besuche meist nicht gestattet; stützen Sie sich dort auf Berichte und das regionale Design des Providers, etwa mehrere isolierte Zonen pro Region.

### Physische Sicherheit und Personal

Menschen sind Teil der Anlagensicherheit: Zuverlässigkeitsprüfungen für Personal mit physischem Zutritt, Schulungen, klare Abläufe für Lieferungen und Auftragnehmer sowie der Entzug des Zutritts am selben Tag, an dem jemand das Unternehmen verlässt. Protokolle physischer Zutritte sollten ebenso wie logische Zugriffsprotokolle aufbewahrt und überprüft werden.

## So funktioniert es in der Praxis

Die Anforderungen der Architekturabteilung für die Private Cloud der Behörde:

| Bereich | Anforderung |
|---|---|
| Standort | Zwei Standorte mindestens 100 km voneinander entfernt, außerhalb von Überschwemmungsgebieten, im Inland |
| Build or Buy | Colocation in einer zertifizierten, behördlich zugelassenen Anlage für Standort 1 (schneller), zweckgebauter Standort 2 in Jahr 3 |
| Perimeter | Umzäunt, Fahrzeugsperren, Wachdienst rund um die Uhr, Personenschleuse mit Ausweis und PIN, Besucherbegleitung |
| Rechenzentrumsfläche | Verschlossene Cages je Sicherheitszone, Kameras mit 90 Tagen Aufbewahrung, Vier-Augen-Prinzip für den Cage-Zutritt |
| Stromversorgung | 2N-USV, N+1-Generatoren mit Treibstoff für 72 Stunden, zwei Versorgerzuführungen |
| Kühlung | N+1-Kühleinheiten, Warmgangeinhausung, überwachte Temperatur und Luftfeuchtigkeit |
| Konnektivität | Drei Carrier, zwei physisch getrennte Gebäudeeinführungen |
| Logisch | Mandanten-Workloads in getrennten virtuellen Netzwerken und mit eigenen Speicherschlüsseln; Management-Netzwerk Out-of-Band; Admin-Zugriff über ein PAM-System mit Sitzungsaufzeichnung |
| Tests | Monatlicher Generatortest unter Last, jährlicher vollständiger Failover zwischen den Standorten |

Für den regionalen Provider wird dieselbe Struktur Teil seines Compliance-Programms mit Nachweisen für Prüfer und Kunden (Zertifizierungen, Testprotokolle, Besucherlisten).

### Gemeinsam genutzte Anlagen und Kunden-Assurance

Kunden von Colocation- und Cloud-Providern können nicht jede Kontrolle selbst prüfen. Verträge sollten Prüfungsrechte oder den Zugang zu Berichten Dritter gewähren, Benachrichtigungen über Vorfälle und Änderungen bei Anlagenereignissen definieren sowie Wartungsfenster festlegen. Für besonders sensible Workloads können Kunden innerhalb der gemeinsam genutzten Anlage eigene Cages, eigene Schlösser und eigene Kameras verlangen.

### Praxisbeispiel: Widerstandsfähigkeit der Betriebsstätte

Ein Dienst ist von einem kleinen Netzwerkraum vor Ort abhängig, der mit Cloud-Workloads verbunden ist. Bei der Risikoprüfung sollten Zutrittsberechtigungen, Umgebungsüberwachung, Stromversorgung, Konnektivität und Wiederherstellungsmaßnahmen berücksichtigt werden. Eine zweite Leitung ist nur dann nützlich, wenn ihr physischer Verlauf und die Abhängigkeiten vom Anbieter für das betrachtete Ereignis ausreichend unabhängig sind. Die Kapazität der UPS sollte den vorgesehenen Übergang abdecken. Für Generator- oder Failover-Verfahren müssen Verantwortliche benannt und Ergebnisse dokumentiert werden. Wassersensoren und Temperaturwarnungen sind nur dann sinnvoll, wenn jemand sie empfängt und darauf reagiert. Zutrittsprotokolle der Betriebsstätte sollten mit den aktuellen Zuordnungen von Beschäftigten und Auftragnehmern abgeglichen werden. Im Wiederherstellungsplan sind die Dienste aufgeführt, die zuerst wiederhergestellt werden müssen, sowie die Abhängigkeiten, die dafür erforderlich sind. Eine Planspielübung kann unklare Entscheidungsbefugnisse aufdecken. Eine kontrollierte technische Übung kann bestätigen, dass die dokumentierte Reihenfolge funktioniert. Halten Sie Feststellungen, Verantwortliche und Fälligkeitstermine fest, damit Aussagen zur Widerstandsfähigkeit weiterhin durch Belege gestützt werden.

:::predict Eine Betriebsstätte hat zwei Cloud-Verbindungen von unterschiedlichen Netzbetreibern. Beide Kabel verlaufen durch denselben Gebäudeeingang. Welchen Ausfall sollte die Kontinuitätsübung abdecken?
Simulieren Sie den Ausfall dieses Eingangs, ermitteln Sie, welche Dienste beide Wege verlieren würden, und testen Sie während eines kontrollierten Zeitfensters den genehmigten Ausweichweg. Verlangen Sie Belege für unterschiedliche physische Leitungswege, bevor Sie die Verbindungen als unabhängig einstufen. Zwei Verträge mit Netzbetreibern können den Ausfall eines gemeinsam genutzten Kabelkanals nicht verhindern.
:::

:::warning Häufige Fehler
- **Standortwahl allein nach Kosten.** Naturgefahren und Rechtsraum sind entscheidend. Bewerten Sie Standortrisiken.
- **Zwei Carrier im selben Kabelkanal.** Ein einziger Bagger isoliert den Standort. Fordern Sie physisch getrennte Trassen.
- **Generatoren nie unter Last getestet.** Sie versagen im Ernstfall. Testen Sie regelmäßig.
- **Schwache Trennung zwischen Mandanten und Betreibern.** Personal kann auf Mandantendaten zugreifen. Trennen Sie Aufgaben und protokollieren Sie Zugriffe.
- **Sekundärstandort zu nah.** Ein regionales Ereignis legt beide lahm. Halten Sie ausreichend Abstand.
- **Keine Besucherkontrolle.** Auftragnehmer und Besucher werden zum Risiko. Begleiten und protokollieren Sie Besuche.
- **Verlassen auf Zertifikate ohne Prüfung des Geltungsbereichs.** Ein Anlagenzertifikat deckt möglicherweise nicht das von Ihnen genutzte Gebäude oder die Dienste ab. Prüfen Sie Geltungsbereich und Laufzeit.
- **Kein Entzug physischer Zutrittsrechte am selben Tag.** Ehemalige Beschäftigte behalten Ausweise. Verknüpfen Sie den physischen Zutritt mit den HR-Austrittsprozessen.
:::

:::exam-lens Prüfungsschwerpunkt
- Entwerfen der logischen Trennung: Mandantentrennung, Zugriffskontrolle, Management-Netzwerke.
- Auswählen von Standorten und Entscheiden zwischen Eigenbau (Build), Colocation und Einkauf (Buy).
- Spezifizieren von Umgebungskontrollen (HVAC, Brand, Wasser) und Multi-Vendor-Konnektivität.
- Entwerfen ausfallsicherer Stromversorgung, Kühlung und Konnektivität sowie deren Überprüfung durch Tests.
:::

## Zusammenfassung

- Sichere Rechenzentren verbinden logisches, physisches und Umgebungsdesign.
- Der Standort beeinflusst Naturgefahren, Rechtsraum und Latenz.
- Bauen, anmieten oder einkaufen hängt von Kontrolle, Kosten, Zeit und Compliance ab.
- Redundante Stromversorgung, Kühlung und vielfältige Konnektivität sorgen für Ausfallsicherheit.
- Testen Sie Anlagen regelmäßig und dokumentieren Sie Nachweise für die Assurance.
