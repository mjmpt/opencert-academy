---
id: cc-l-1.4
exam: isc2-cc
lang: de
title: "Sicherheitskontrollen: technisch, administrativ und physisch sowie ihre jeweilige Funktion"
summary: "Wie sich jede Sicherheitskontrolle nach Kategorie (technisch, administrativ, physisch) und Funktion (präventiv, detektiv, korrigierend, abschreckend, kompensierend, wiederherstellend) einordnen lässt und wie gestaffelte Kontrollen Defense in Depth umsetzen."
---

## Szenario

Ein Forschungslabor einer Universität speichert sensible Daten aus klinischen Studien. Nachdem ein Laptop mit unverschlüsselten Daten aus einem Büro gestohlen wurde, führen Prüfer in ihrem Bericht zwölf „Kontrolllücken“ auf. Die Laborleiterin, eine Wissenschaftlerin ohne Sicherheitshintergrund, bittet den IT-Sicherheitsbeauftragten zu erklären, was eine „Kontrolle“ eigentlich ist, warum die Prüfer ständig Begriffe wie „detektiv“ und „kompensierend“ verwenden und wie sie entscheiden kann, welche Lücken zuerst geschlossen werden müssen.

## Was Sie wissen müssen

### Was eine Kontrolle ist

Eine **Sicherheitskontrolle (Security Control)** ist eine Schutzmaßnahme oder Gegenmaßnahme, die die Vertraulichkeit, Integrität oder Verfügbarkeit eines Systems und seiner Informationen schützt. Kontrollen senken das Risiko, indem sie Eintrittswahrscheinlichkeit, Auswirkung oder beides verringern. Ein Schloss, eine Passwortregel, eine Sicherheitskamera, ein Backup und eine Schulung sind allesamt Kontrollen.

Kontrollen werden auf zwei Arten beschrieben: nach **Kategorie** (was für eine Maßnahme es ist) und nach **Funktion** (was sie bewirkt).

### Kontrollkategorien

- **Technische (logische) Kontrollen**: in Hardware oder Software umgesetzt. Beispiele: Verschlüsselung, Firewalls, MFA, Zugriffssteuerungslisten, Antivirensoftware, Intrusion Detection Systems (IDS).
- **Administrative (organisatorische) Kontrollen**: Richtlinien, Verfahren und auf Menschen ausgerichtete Maßnahmen. Beispiele: Sicherheitsrichtlinien, Zuverlässigkeitsprüfungen, Security-Awareness-Schulungen, Funktionstrennung (Separation of Duties), Risikobewertungen.
- **Physische Kontrollen**: schützen Gebäude, Räume und Geräte. Beispiele: Schlösser, Ausweisleser, Zäune, Wachpersonal, Kameras, Kabelschlösser für Laptops, Feuerlöschanlagen.

Manche Frameworks verwenden zusätzlich **operative** Kontrollen für alltägliche Verfahren, die von Menschen ausgeführt werden, wie Backups und Vorfallbearbeitung. In der CC-Prüfung bilden die drei oben genannten Kategorien den Kern.

### Kontrollfunktionen

- **Präventiv (Preventive)**: verhindert einen Vorfall, bevor er eintritt. Eine Firewall-Regel, eine verschlossene Tür, MFA.
- **Detektiv (Detective)**: erkennt einen Vorfall während oder nach dem Eintritt. Protokolle, Alarme, von Personal ausgewertete Kameras, Intrusion Detection.
- **Korrigierend (Corrective)**: behebt oder begrenzt Schäden nach einem Vorfall. Wiederherstellung aus einem Backup, Patchen der ausgenutzten Schwachstelle, Isolieren von Malware in Quarantäne.
- **Abschreckend (Deterrent)**: hält jemanden davon ab, einen Versuch überhaupt zu unternehmen. Warnhinweise, sichtbare Kameras, ein Schild mit dem Hinweis auf Videoüberwachung.
- **Wiederherstellend (Recovery)**: stellt den Normalbetrieb nach einem größeren Ereignis wieder her. Disaster-Recovery-Standorte, Backups, neu aufgebaute Systeme. Häufig mit korrigierenden Kontrollen zusammengefasst.
- **Kompensierend (Compensating)**: eine alternative Kontrolle, die eingesetzt wird, wenn die primäre Kontrolle nicht möglich oder nicht praktikabel ist, und einen vergleichbaren Schutz bietet. Beispiel: Ein älteres Laborgerät kann keine Vollfestplattenverschlüsselung ausführen und wird daher in einem verschlossenen Raum gehalten, vom Netzwerk getrennt und in einem Register erfasst.

Eine Kontrolle kann mehr als eine Funktion erfüllen. Eine sichtbare Kamera wirkt sowohl abschreckend als auch detektiv.

### Defense in Depth

**Defense in Depth** (gestaffelte Verteidigung) kombiniert mehrere Kontrollen unterschiedlicher Art, sodass beim Ausfall einer Maßnahme weitere das Asset schützen. Für das Labor:

- Physisch: Ausweiszugang zum Labor, Kabelschlösser an Laptops.
- Technisch: Vollfestplattenverschlüsselung, MFA, Datenspeicherung auf einem gesicherten Server statt auf Laptops.
- Administrativ: Richtlinie zur Datenhandhabung, Schulungen, vierteljährliche Zugriffsüberprüfung.

Ein Angreifer, der einen Laptop stiehlt (und damit die physische Kontrolle umgeht), stößt weiterhin auf Verschlüsselung (technisch). Eine Mitarbeiterin, die eine Richtlinie ignoriert (administratives Versagen), wird durch Protokolle erkannt (technisch, detektiv).

### Kontrollen auswählen und bewerten

Gute Kontrollen werden risikobasiert ausgewählt: Die wertvollsten Assets und höchsten Risiken erhalten die stärksten Schutzschichten. Kontrollen verursachen zudem Kosten in Form von Geld, Zeit und Aufwand. Eine Kontrolle, die Benutzer regelmäßig umgehen, etwa eine so komplexe Passwortregel, dass alle ihre Passwörter auf Haftnotizen schreiben, bietet möglicherweise weniger Schutz als eine einfachere. Kontrollen müssen außerdem überprüft werden, etwa ob Protokolle tatsächlich gelesen werden.

### KI-bezogene Kontrollen

Auch KI-Systeme benötigen Kontrollen: technische (Eingabefilter und Ausgabekontrollen bei einem Chatbot, Zugriffsbeschränkungen für Trainingsdaten), administrative (eine Richtlinie zur zulässigen KI-Nutzung, menschliche Prüfung von KI-Entscheidungen) und physische (Schutz der Server, auf denen die Modelle laufen).

### Kontrollen und ihre Kosten

Jede Kontrolle hat ihren Preis: Anschaffungskosten, Personalzeit, Schulung und Reibung für Benutzer. Eine sinnvolle Frage vor der Einführung lautet: „Welches Risiko verringert dies, und in welchem Ausmaß?“ Ein Ausweisleser an einem Lagerraum für Druckerpapier ist vermutlich schlecht investiertes Geld. Derselbe Leser am Serverraum ist unverzichtbar. Der Vergleich zwischen den Kosten einer Kontrolle und dem erwarteten verhinderten Schaden hält die Ausgaben zielgerichtet.

### Prüfen, ob Kontrollen funktionieren

Eine Kontrolle, die nur auf dem Papier existiert, funktioniert in der Praxis möglicherweise nicht. Protokolle, die niemand liest, erkennen nichts. Ein Backup, das nie wiederhergestellt wurde, ist vielleicht leer. Gute Programme testen Kontrollen regelmäßig: Protokollalarme prüfen, Wiederherstellungstests durchführen, Türalarme kontrollieren, stichprobenartige Zugriffsüberprüfungen vornehmen. Prüfer nennen dies die Prüfung der **Betriebswirksamkeit (Operating Effectiveness)** im Gegensatz zum bloßen **Design**. Eine gut entworfene Kontrolle, die nicht im Betrieb läuft, vermittelt ein falsches Sicherheitsgefühl.

## So funktioniert es in der Praxis

Der Sicherheitsbeauftragte fasst die Prüflücken in einer Tabelle zusammen:

```text
Lücke                                  Kontrolle                         Kategorie       Funktion
Daten auf Laptops unverschlüsselt      Vollfestplattenverschlüsselung    Technisch       Präventiv
Kein Nachweis über Dateizugriffe       Dateizugriffsprotokoll + Prüfung  Technisch       Detektiv
Keine Regeln zur Datenhandhabung       Richtlinie zur Datenhandhabung    Administrativ   Präventiv/Abschreckend
Labortür wird offen gehalten           Türalarm ab > 30 s offen          Physisch        Detektiv
Alter Analyse-PC nicht verschlüsselbar Isolierter, verschlossener Raum   Physisch/Admin  Kompensierend
Keine getestete Wiederherstellung      Vierteljährlicher Restore-Test    Administrativ   Korrigierend/Recovery
Mitarbeitende kennen Risiken nicht     Jährliche Schulung                Administrativ   Präventiv
```

### Priorisieren

Der Beauftragte ordnet die Lücken nach Risiko. Die Verschlüsselung steht an erster Stelle: Sie hätte den gestohlenen Laptop zu einem Hardwareverlust statt zu einer Datenschutzverletzung gemacht. Protokollierung und Überprüfung folgen als Nächstes, damit das Labor weiß, wer auf Daten zugreift. Die kompensierende Kontrolle für den alten Analyse-PC wird dokumentiert und von der Laborleiterin akzeptiert, verbunden mit einem Plan zum Austausch des Geräts im nächsten Jahr.

### Defense in Depth veranschaulichen

Der Laborleiterin erklärt der Beauftragte die Schichten an einem Beispiel. Falls erneut ein Laptop gestohlen wird: Der Türalarm kann das Eindringen erkennen, die Verschlüsselung verhindert den Datenzugriff, die Richtlinie sorgt dafür, dass die Daten gar nicht auf dem Laptop hätten liegen sollen, und die Protokolle zeigen, welche Daten dort waren. Vier Schichten, vier Chancen, den Schaden aufzuhalten.

## Häufige Fehler

- **Kategorie und Funktion verwechseln.** „Technisch“ beschreibt, was es ist; „präventiv“ beschreibt, was es bewirkt.
- **Eine Kamera als präventiv bezeichnen.** Kameras wirken abschreckend und detektiv; sie verhindern physisch nichts.
- **Eine kompensierende Kontrolle ohne Dokumentation einsetzen.** Prüfer müssen nachvollziehen können, warum die primäre Kontrolle fehlt.
- **Sich auf eine einzige starke Kontrolle verlassen**, statt mehrere Schichten aufzubauen.
- **Administrative Kontrollen vergessen**, wie Schulungen und Richtlinien.

## Prüfungsschwerpunkt

- Kontrollen als technisch, administrativ oder physisch klassifizieren.
- Kontrollen als präventiv, detektiv, korrigierend, abschreckend, wiederherstellend oder kompensierend klassifizieren.
- Defense in Depth anhand gestaffelter Kontrollen erklären.
- Erkennen, wann eine kompensierende Kontrolle angemessen ist.

## Zusammenfassung

- Kontrollen sind Schutzmaßnahmen, die Risiken für Vertraulichkeit, Integrität und Verfügbarkeit reduzieren.
- Kategorien: technisch, administrativ, physisch.
- Funktionen: präventiv, detektiv, korrigierend, abschreckend, wiederherstellend, kompensierend.
- Defense in Depth staffelt verschiedene Kontrollen, sodass ein einzelner Ausfall das Asset nicht preisgibt.
- Wählen Sie Kontrollen risikobasiert aus und prüfen Sie, ob sie in der Praxis funktionieren.
