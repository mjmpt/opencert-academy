---
id: ccsp-l-3.3
exam: isc2-ccsp
lang: de
title: "Analyse von Risiken für Cloud-Infrastruktur und -Plattformen"
summary: "Wie Cloud-Infrastrukturrisiken bewertet werden: Risikoidentifikation und -analyse, cloudspezifische Schwachstellen, Bedrohungen und Angriffe wie Fehlkonfigurationen, Kontoübernahmen und unsichere APIs sowie Strategien zur Risikobehandlung."
---

## Szenario

Der Risikoausschuss eines Online-Händlers verlangt vor der Hauptsaison eine Risikobewertung der Cloud-Plattform. Die vorherige Bewertung war eine Tabelle allgemeiner Risiken aus einer Vorlage. Der neue CISO wünscht eine Bewertung, die genau die cloudspezifischen Bedrohungen identifiziert, die für dieses Unternehmen relevant sind, deren Eintrittswahrscheinlichkeit und Auswirkung abschätzt sowie Maßnahmen mit Verantwortlichen und Kosten empfiehlt. Die Cloud-Security-Leitung muss diese Bewertung durchführen.

## Was Sie wissen müssen

### Schritte der Risikobewertung

NIST SP 800-30 beschreibt die Risikobewertung: Vorbereiten (Geltungsbereich, Annahmen, Quellen), Durchführen (Identifizieren von Bedrohungsquellen und -ereignissen, Identifizieren von Schwachstellen und begünstigenden Bedingungen, Bestimmen der Eintrittswahrscheinlichkeit, Bestimmen der Auswirkung, Bestimmen des Risikos), Ergebnisse kommunizieren und die Bewertung fortlaufend pflegen.

- **Risikoidentifikation**: Auflisten von Assets (Daten, Dienste, Identitäten), Bedrohungen (wer oder was Schaden verursachen könnte) und Schwachstellen (Schwächen, die ausgenutzt werden könnten).
- **Risikoanalyse**: Schätzen von Eintrittswahrscheinlichkeit und Auswirkung, **qualitativ** (hoch, mittel, niedrig) oder **quantitativ** (Single Loss Expectancy, Annualized Rate of Occurrence, Annualized Loss Expectancy: ALE = SLE x ARO).

### Cloud-Schwachstellen, Bedrohungen und Angriffe

| Kategorie | Beispiele | Typischer Angriff |
|---|---|---|
| Fehlkonfiguration | Öffentlicher Speicher, offene Security Groups, deaktivierte Protokollierung | Datenoffenlegung, unbefugter Zugriff |
| Identitätsschwächen | Keine MFA, überprivilegierte Rollen, langlebige Schlüssel | Kontoübernahme, Rechteausweitung |
| Unsichere Schnittstellen und APIs | Schwache Authentifizierung, fehlende Rate-Limits | Data Scraping, Missbrauch |
| Unzureichende Sichtbarkeit | Fehlende Protokolle oder Alarme | Unentdecktes Eindringen |
| Probleme geteilter Technologien | Hypervisor- oder CPU-Schwachstellen | Mandantenübergreifende Angriffe (selten) |
| Lieferkette | Kompromittierte Images, Bibliotheken, SaaS-Integrationen | Schadcode in Deployments |
| Insider-Bedrohungen | Missbrauch durch Kunden- oder Provider-Personal | Datendiebstahl |
| Denial of Service | Volumetrische oder Anwendungsfluten; auch Kostenerschöpfung | Ausfall, finanzieller Verlust |
| Ressourcenmissbrauch | Krypto-Mining in kompromittierten Konten | Unerwartete Kosten |

Die MITRE ATT&CK Cloud Matrix dokumentiert reale Angreifertechniken gegen Cloud-Plattformen (zum Beispiel gültige Konten, Modifizieren von Cloud-Compute-Infrastruktur, Daten aus Cloud-Speicher) und eignet sich gut für szenariobasierte Analysen. **CVSS**-Werte helfen bei der Bewertung der technischen Schwachstellenschwere, aber das tatsächliche Risiko hängt auch von Exposition und geschäftlicher Auswirkung ab.

### Strategien zur Risikobehandlung

- **Vermeiden (Avoid)**: die riskante Aktivität einstellen (keine Kartennummern speichern).
- **Mindern (Mitigate/Reduce)**: Kontrollen hinzufügen, um Eintrittswahrscheinlichkeit oder Auswirkung zu senken.
- **Übertragen oder Teilen (Transfer/Share)**: finanzielle Auswirkungen auf eine andere Partei verlagern (Versicherung, Verträge mit Providern).
- **Akzeptieren (Accept)**: das Risiko innerhalb der Risikobereitschaft bewusst akzeptieren, dokumentiert durch eine befugte verantwortliche Person.

Die Wahl hängt von der Risikobereitschaft, den Kosten der Kontrollen und dem Restrisiko ab. Jede Maßnahme hat eine verantwortliche Person und ein Fälligkeitsdatum, und akzeptierte Risiken werden überprüft.

### Bedrohungsmodellierung der Cloud-Landschaft

Eine strukturierte Methode zur Risikoidentifikation ist die Modellierung von Angriffen auf die Umgebung. Beginnen Sie bei dem, was Angreifer wollen (Kundendaten, Zahlungsflüsse, Rechenleistung für Mining, Betriebsunterbrechung), und listen Sie auf, wie sie dorthin gelangen könnten: Phishing gegen einen Administrator, Finden eines geleakten API-Schlüssels, Ausnutzen einer öffentlichen Anwendung, Missbrauch einer SaaS-Integration oder Kompromittierung einer CI-Pipeline. Halten Sie für jeden Pfad fest, welche Kontrollen ihn stoppen oder erkennen würden und wie hoch Ihr Vertrauen in deren Wirksamkeit ist. Techniken aus MITRE ATT&CK liefern eine Checkliste realer Methoden. Dieser Ansatz liefert unternehmensspezifische Risiken und deckt Single Points of Failure auf, etwa eine einzelne Administratorgruppe, die die gesamte Protokollierung deaktivieren kann.

### Kommunikation von Risiken

Risikoausschüsse entscheiden über Budget und Prioritäten. Stellen Sie jedes Top-Risiko mit einem kurzen Szenario, seiner Bewertung, der vorgeschlagenen Behandlung, den Kosten, dem Restrisiko und der verantwortlichen Person vor. Verwenden Sie über die Zeit hinweg dieselbe Skala, damit Mitglieder erkennen, ob das Risiko sinkt.

## So funktioniert es in der Praxis

Die Bewertung der Leitung für den Händler (Auszug):

| Risiko | Wahrscheinlichkeit | Auswirkung | Bewertung | Behandlung | Verantwortlich |
|---|---|---|---|---|---|
| Gestohlene Admin-Zugangsdaten gegen Management-Ebene genutzt | Mittel | Sehr hoch | Hoch | Mindern: Phishing-resistente MFA, JIT-Admin, Alarmierung | CISO |
| Öffentliche Exposition von Kundenexporten im Object Storage | Mittel | Hoch | Hoch | Mindern: öffentlichen Zugriff per Richtlinie blockieren, Posture Monitoring | Cloud-Plattform-Leitung |
| DDoS während der Hauptsaison | Mittel | Hoch | Hoch | Mindern und übertragen: Provider-DDoS-Schutz, CDN, Cyberversicherung | Leitung E-Commerce |
| Kompromittiertes Drittanbieter-JavaScript beim Checkout | Niedrig | Sehr hoch | Mittel | Mindern: Subresource Integrity, Content Security Policy, Lieferantenprüfung | Web-Leitung |
| Regionaler Provider-Ausfall | Niedrig | Hoch | Mittel | Mindern: Multi-Region für Checkout; akzeptieren für Analytics | CTO |
| Krypto-Mining über geleakten API-Schlüssel | Mittel | Mittel | Mittel | Mindern: keine langlebigen Schlüssel, Budget-Anomalie-Alarme | Plattform-Leitung |

Quantitatives Beispiel für das Risiko der Speicherexposition:

```
SLE (Kosten pro Vorfall: Benachrichtigung, Bußgelder, Reaktion) = 400,000 EUR
ARO (geschätzte Vorfälle pro Jahr ohne neue Kontrollen) = 0.3
ALE = 400,000 x 0.3 = 120,000 EUR pro Jahr
Kosten der Kontrollen (Richtlinie, Monitoring-Tool, Personalzeit) = 35,000 EUR pro Jahr
ALE nach Kontrollen (ARO 0.03) = 12,000 EUR -> Nettonutzen etwa 73,000 EUR pro Jahr
```

Der Ausschuss genehmigt die Minderungsmaßnahmen, schließt eine zusätzliche Cyberversicherung für DDoS-bedingte Verluste ab und akzeptiert Single-Region-Analytics mit einem Überprüfungsdatum.

### Die Bewertung aktuell halten

Cloud-Umgebungen ändern sich wöchentlich. Aktualisieren Sie das Risikoregister bei größeren Architekturänderungen, neuen Diensten, neuen Bedrohungen (wie einer neu ausgenutzten Schwachstellenklasse) oder Vorfällen, und überprüfen Sie es mindestens vierteljährlich. Verknüpfen Sie Risiken mit den Kontrollen und dem Monitoring, die sie überwachen, damit der Ausschuss sieht, ob das Risiko steigt oder sinkt.

## Häufige Fehler

- **Allgemeine Risikolisten.** Sie verfehlen, was für das Unternehmen zählt. Stützen Sie Risiken auf reale Assets und Bedrohungen.
- **Management-Ebene und Identitäten ignorieren.** Sie sind die häufigsten Angriffspfade. Bewerten Sie diese zuerst.
- **CVSS als einziges Maß.** Schweregrad ist nicht gleich Risiko. Beziehen Sie Exposition und geschäftliche Auswirkung ein.
- **Risiko ohne befugte verantwortliche Person akzeptieren.** Niemand übernimmt Rechenschaft. Dokumentieren Sie, wer akzeptiert hat und warum.
- **Keine Überprüfung.** Das Register veraltet. Überprüfen Sie es regelmäßig und nach Änderungen.
- **Versicherung als Ersatz für Kontrollen betrachten.** Eine Versicherung deckt Geld ab, nicht Reputation oder Daten. Kombinieren Sie sie mit Risikominderung.

## Prüfungsschwerpunkt

- Durchführen von Risikoidentifikation und -analyse, qualitativ und quantitativ (SLE, ARO, ALE).
- Erkennen cloudspezifischer Schwachstellen, Bedrohungen und Angriffe.
- Auswählen der Risikobehandlung: Vermeiden, Mindern, Übertragen oder Teilen, Akzeptieren.
- Pflegen des Risikoregisters mit Verantwortlichen und regelmäßigen Überprüfungen.

## Zusammenfassung

- Die Risikobewertung identifiziert Assets, Bedrohungen und Schwachstellen und schätzt anschließend Wahrscheinlichkeit und Auswirkung.
- Cloud-Risiken konzentrieren sich auf Fehlkonfigurationen, Identitäten, APIs, Sichtbarkeit und Lieferkette.
- ALE = SLE x ARO unterstützt Kosten-Nutzen-Entscheidungen.
- Behandeln Sie Risiken durch Vermeidung, Minderung, Übertragung oder Akzeptanz.
- Halten Sie die Bewertung aktuell, während sich die Cloud-Landschaft verändert.
