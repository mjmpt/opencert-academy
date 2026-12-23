---
id: cc-l-1.4
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.4]
lang: de
title: 'Sicherheitskontrollen: technisch, administrativ und physisch sowie ihre jeweilige Funktion'
summary: Wie sich jede Sicherheitskontrolle nach Kategorie (technisch, administrativ, physisch) und Funktion (präventiv, detektiv, korrigierend, abschreckend, kompensierend, wiederherstellend) einordnen lässt und wie gestaffelte Kontrollen Defense in Depth umsetzen.
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/111/final
    title: "NIST Guide to Storage Encryption Technologies for End User Devices"
    checked: 2026-12-23
    expect: ["full disk encryption", "restrict access"]
  - url: https://csrc.nist.gov/glossary/term/security_control
    title: "Security control (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security control"]
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense-in-depth (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["defense"]
  - url: https://csrc.nist.gov/glossary/term/compensating_security_control
    title: "Compensating security control (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["compensating"]
---

:::brief Mehrstufige Kontrollen stoppen Tailgating und USB-Versuch
Ein Forschungslabor einer Universität speichert sensible Daten aus klinischen Studien. Nachdem ein Laptop mit unverschlüsselten Daten aus einem Büro gestohlen wurde, führen Prüfer in ihrem Bericht zwölf „Kontrolllücken“ auf. Die Laborleiterin, eine Wissenschaftlerin ohne Sicherheitshintergrund, bittet den IT-Sicherheitsbeauftragten zu erklären, was eine „Kontrolle“ eigentlich ist, warum die Prüfer ständig Begriffe wie „detektiv“ und „kompensierend“ verwenden und wie sie entscheiden kann, welche Lücken zuerst geschlossen werden müssen.
:::

## Technische, administrative und physische Kontrollen klassifizieren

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

```oca-walkthrough
{
  "id": "cc-l-1-4-control-layers",
  "mode": "flow",
  "platform": "ISC2 Security Controls",
  "title": "Defense-in-Depth-Kontrollfunktionen entlang eines Vorfalls",
  "caption": "Die Kombination aus abschreckenden, präventiven, detektiven und korrigierenden Kontrollen verhindert Einzelfehler.",
  "trademark": "Veranschaulichendes Diagramm gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "nodes": [
    {
      "id": "deter",
      "label": "Abschreckend",
      "sub": "Missbrauch entmutigen"
    },
    {
      "id": "prevent",
      "label": "Präventiv",
      "sub": "Zugriff blockieren"
    },
    {
      "id": "detect",
      "label": "Detektiv",
      "sub": "Ereignisse erkennen"
    },
    {
      "id": "correct",
      "label": "Korrigierend",
      "sub": "Zustand wiederherstellen"
    }
  ],
  "steps": [
    {
      "label": "1. Abschreckung vor dem Zutritt",
      "note": "Hinweisschilder, Kameras und Nutzungsrichtlinien schrecken vor Verstößen ab.",
      "activeNodes": [
        "deter"
      ]
    },
    {
      "label": "2. Prävention an der Grenze",
      "note": "MFA, Firewalls, Zutrittskarten und Least Privilege stoppen unbefugte Versuche.",
      "activeNodes": [
        "prevent"
      ]
    },
    {
      "label": "3. Erkennung bei Aktivität",
      "note": "SIEM-Warnungen, IDS-Protokolle und Sensoren melden verdächtiges Verhalten rasch.",
      "activeNodes": [
        "detect"
      ]
    },
    {
      "label": "4. Korrektur nach Auswirkung",
      "note": "Backups, Patches und Incident Response stellen Systeme wieder her.",
      "activeNodes": [
        "correct"
      ]
    }
  ]
}
```

## Präventive, detektive und korrigierende Ebenen kombinieren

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

Der Beauftragte ordnet die Lücken nach Risiko. Die Verschlüsselung steht an erster Stelle. Eine Vollverschlüsselung kann gespeicherte Daten auf einem ausgeschalteten Laptop schützen, solange Zugangsdaten und Wiederherstellungsschlüssel sicher bleiben. Melden Sie den Diebstahl und prüfen Sie Gerätezustand und Schutzstatus, bevor Sie eine mögliche Offenlegung bewerten. Protokollierung und Überprüfung folgen als Nächstes, damit das Labor weiß, wer auf Daten zugreift. Die kompensierende Kontrolle für den alten Analyse-PC wird dokumentiert und von der Laborleiterin akzeptiert, verbunden mit einem Plan zum Austausch des Geräts im nächsten Jahr.

### Defense in Depth veranschaulichen

Der Laborleiterin erklärt der Beauftragte die Schichten an einem Beispiel. Falls erneut ein Laptop gestohlen wird: Der Türalarm kann das Eindringen erkennen, die Verschlüsselung verhindert den Datenzugriff, die Richtlinie sorgt dafür, dass die Daten gar nicht auf dem Laptop hätten liegen sollen, und die Protokolle zeigen, welche Daten dort waren. Vier Schichten, vier Chancen, den Schaden aufzuhalten.

### Die Funktionsweise einer Kontrolle statt nur ihres Entwurfs prüfen

Der Sicherheitsbeauftragte macht aus jeder Prüflücke einen Test mit verantwortlicher Person und Nachweis. Bei einer Entwurfsprüfung wird gefragt, ob Regel oder Gerät das genannte Risiko überhaupt behandeln können. Eine Betriebsprüfung stellt fest, ob dies in einer definierten Stichprobe oder einem Test tatsächlich geschieht. Wählen Sie für das Zugriffsprotokoll ein genehmigtes Testkonto, öffnen Sie eine dafür vorgesehene Beispieldatei und prüfen Sie, ob das erwartete Ereignis mit Konto, Ressource und Zeitstempel erscheint. Untersuchen Sie keine echten klinischen Datensätze außerhalb des genehmigten Prüfumfangs. Testen Sie den Türalarm in einem freigegebenen Zeitfenster und halten Sie fest, ob die Warnung die zuständige Person erreicht. Stellen Sie für die Backup-Kontrolle eine Testkopie an einem isolierten Testort wieder her und lassen Sie die Datenverantwortliche bestätigen, dass die erwarteten Dateien lesbar sind.

Dokumentieren Sie Testdatum, Umfang, Ergebnis, prüfende Person und Ausnahmen. Ein fehlgeschlagener Test wird zu einem neuen oder aktualisierten Risikoeintrag mit Verantwortlichen und Fälligkeit. Kategorie und Funktion bleiben getrennt: Ein Zugriffsprotokoll ist technisch und hat eine detektive Funktion; ein Wiederherstellungstest kann ein administrativer Ablauf sein, der eine Wiederherstellungskontrolle prüft. Ein einzelnes Etikett sagt nicht, ob eine Maßnahme geeignet oder wirksam ist. Passen Sie die Kontrollebenen anhand der Testergebnisse an, statt eine Kontrolle nur deshalb als erledigt zu markieren, weil ein Produkt gekauft oder eine Richtlinie veröffentlicht wurde.

:::predict Security-Awareness-Schulungen bringen Mitarbeitenden bei, Phishing zu erkennen. Welche Kontrollkategorie ist das?
Eine administrative Kontrolle, da sie auf Menschen, Richtlinien und Schulungen statt auf Technik oder physischen Barrieren basiert.
:::

:::warning Kritische Assets nicht nur mit einer Kontrollart absichern
- **Kategorie und Funktion verwechseln.** „Technisch“ beschreibt, was es ist; „präventiv“ beschreibt, was es bewirkt.
- **Eine Kamera als präventiv bezeichnen.** Kameras wirken abschreckend und detektiv; sie verhindern physisch nichts.
- **Eine kompensierende Kontrolle ohne Dokumentation einsetzen.** Prüfer müssen nachvollziehen können, warum die primäre Kontrolle fehlt.
- **Sich auf eine einzige starke Kontrolle verlassen**, statt mehrere Schichten aufzubauen.
- **Administrative Kontrollen vergessen**, wie Schulungen und Richtlinien.
:::

:::exam-lens Kontrollen nach Umsetzungsart und Funktion einordnen
- Kontrollen als technisch, administrativ oder physisch klassifizieren.
- Kontrollen als präventiv, detektiv, korrigierend, abschreckend, wiederherstellend oder kompensierend klassifizieren.
- Defense in Depth anhand gestaffelter Kontrollen erklären.
- Erkennen, wann eine kompensierende Kontrolle angemessen ist.

Wichtige Erkenntnisse:

- Kontrollen sind Schutzmaßnahmen, die Risiken für Vertraulichkeit, Integrität und Verfügbarkeit reduzieren.
- Kategorien: technisch, administrativ, physisch.
- Funktionen: präventiv, detektiv, korrigierend, abschreckend, wiederherstellend, kompensierend.
- Defense in Depth staffelt verschiedene Kontrollen, sodass ein einzelner Ausfall das Asset nicht preisgibt.
- Wählen Sie Kontrollen risikobasiert aus und prüfen Sie, ob sie in der Praxis funktionieren.
:::
