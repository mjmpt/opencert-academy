---
id: aplus-l-2-4.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.1]
lang: de
title: "Dokumentation und Supportsysteme: Tickets, Asset-Management und Wissensdatenbanken"
summary: "Wie Ticketsysteme, Asset-Inventare, Wissensdatenbanken, Netzwerkdiagramme, Standardarbeitsanweisungen und Richtlinien zur akzeptablen Nutzung die IT-Arbeit unterstützen und was ein gutes Ticket von der Erfassung bis zum Abschluss enthält."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/128/final
    title: "NIST SP 800-128 Guide for Security-Focused Configuration Management"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls"
    checked: 2026-11-24
    expect: ["cis controls"]
  - url: https://www.comptia.org/en-us/certifications/a/core-2-v15/
    title: "CompTIA A+ Core 2 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1202"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Der IT-Support einer wachsenden Marketingagentur funktionierte bislang nach dem Prinzip „wer gerade Zeit hat, geht ans Telefon“. Niemand weiß, wie viele Laptops dem Unternehmen gehören, dasselbe WLAN-Problem wurde viermal von vier verschiedenen Personen gelöst und ein ehemaliger Mitarbeiter hat noch immer einen Laptop zu Hause. Die neue IT-Koordination möchte noch diesen Monat ein Ticketsystem, eine Bestandsliste und eine Wissensdatenbank einführen. Diese Lektion erklärt, wofür jedes Instrument dient und wie man es sinnvoll einsetzt.
:::

## Was Sie wissen müssen

### Ticketsysteme

Ein Ticket dokumentiert eine Anfrage oder Störung vom ersten Kontakt bis zur Lösung. Ein gutes Ticket enthält:

- **Benutzerinformationen**: Name, Kontaktdaten, Abteilung, Standort.
- **Geräteinformationen**: Inventarnummer (Asset Tag), Hostname, Betriebssystem.
- **Beschreibung**: klare Problembeschreibung, eigene Worte der anfragenden Person, Beginn des Problems, Schritte zur Reproduktion, Fehlermeldungen und Screenshots.
- **Kategorie** (Hardware, Software, Netzwerk, Konto, Sicherheit) und **Unterkategorie**.
- **Schweregrad und Priorität**: basierend auf Auswirkung (wie viele Personen, wie kritisch) und Dringlichkeit.
- **Eskalationsstufen**: Tier 1 (Helpdesk), Tier 2 (Spezialisten), Tier 3 (Engineers oder Hersteller).
- **Verlaufsnotizen**: was geprüft und durchgeführt wurde, jeweils mit Uhrzeit.
- **Lösung**: die durchgeführte Behebung, Ursache und Bestätigung durch die nutzende Person.
- **Abschluss**: nutzende Person informiert, Ticket geschlossen, Wissensartikel verknüpft oder erstellt.

**Service Level Agreements (SLAs)** legen Reaktions- und Lösungsziele je Priorität fest.

### Vorfall, Anfrage, Problem und Änderung

| Typ | Bedeutung | Beispiel |
|---|---|---|
| Vorfall (Incident) | Etwas ist ausgefallen oder beeinträchtigt | Drucker offline |
| Serviceanfrage (Service Request) | Etwas Neues oder Standardisiertes | Neuer Laptop für eine Neueinstellung |
| Problem | Grundursache hinter wiederholten Vorfällen | WLAN-Abbrüche durch AP-Firmware |
| Änderung (Change) | Geplante Anpassung | Aktualisierung einer Firewall-Regel |

### Asset-Management

Ein **Asset-Inventar** listet Hardware und Software auf: Asset Tag, Seriennummer, Modell, Kaufdatum, Garantie, zugewiesene Person, Standort, Betriebssystem, Status (im Einsatz, auf Lager, in Reparatur, entsorgt). Eine **Configuration Management Database (CMDB)** ergänzt Beziehungen und Konfigurationsdaten. Asset-Management unterstützt:

- Überblick darüber, was Ihnen gehört und wer es besitzt.
- Garantieansprüche und geplante Ersatzbeschaffung.
- Sicherheit: Sie können nicht schützen, was Sie nicht kennen.
- **Beschaffungslebenszyklus (Procurement Life Cycle)**: Anforderung, Genehmigung, Kauf, Bereitstellung, Wartung, Außerbetriebnahme, Entsorgung.

Asset Tags (Etiketten oder Barcodes) sowie Discovery-Werkzeuge halten das Inventar aktuell.

### Wissensdatenbank und Dokumentation

- **Wissensdatenbank-Artikel (KB-Artikel)**: kurze, durchsuchbare Antworten auf häufige Probleme, für Techniker (intern) oder Nutzende (Self-Service).
- **Standardarbeitsanweisungen (SOPs)**: Schritt-für-Schritt-Anleitungen für Routineaufgaben wie Onboarding, Offboarding und Datensicherungen.
- **Netzwerkdiagramme** und **IP-Pläne**: physischer und logischer Aufbau.
- **Vorfallberichte (Incident Reports)**: was passiert ist, Auswirkung, Ursache, Maßnahmen.
- **Richtlinien**: **Richtlinie zur akzeptablen Nutzung (AUP)**, Passwortrichtlinie, gesetzliche Compliance-Anforderungen.
- **Checklisten für die Einrichtung neuer Nutzender und für den Austritt von Mitarbeitenden**.

### Gute Dokumentation schreiben

Schreiben Sie für die nächste Person: kurze Schritte, Screenshots wo sie helfen, Datum und Version sowie eine verantwortliche Person, die das Dokument aktuell hält. Legen Sie es dort ab, wo es gefunden werden kann, und nicht auf dem Laptop einer einzelnen Person.

### Priorität in der Praxis

Die Priorität ergibt sich aus Auswirkung und Dringlichkeit. Eine defekte Maus der Geschäftsführung hat eine geringe Auswirkung und geringe Dringlichkeit, auch wenn die Position hoch ist; ein ausgefallener Gehaltsabrechnungsserver am Zahltag ist in beiden Punkten hoch. Manche Organisationen erlauben eine VIP-Behandlung, doch sollte das eine schriftliche Regel sein und keine Gewohnheit. Wenn mehrere Tickets konkurrieren, lösen Sie zuerst dasjenige, das die meisten Personen oder den wichtigsten Geschäftsprozess blockiert, und teilen Sie wartenden Nutzenden mit, wann sie mit Hilfe rechnen können.

### Onboarding und Offboarding

Checklisten für neue Nutzende umfassen Kontoerstellung, Gruppenmitgliedschaften, Lizenzen, ein eingerichtetes Gerät, MFA-Registrierung, Zugriff auf freigegebene Ressourcen und eine kurze Sicherheitseinweisung. Checklisten für das Ausscheiden von Mitarbeitenden umfassen die pünktliche Deaktivierung des Kontos, den Widerruf von Sitzungen und MFA, die Übertragung von Dateien und Postfach, das Entfernen von Lizenzen, das Einsammeln von Geräten und Ausweisen, das Löschen oder Neuzuweisen von Geräten sowie die Aktualisierung der Bestandsliste. Beide Prozesse sollten von der Personalabteilung ausgelöst werden und nicht davon abhängen, dass jemand daran denkt, die IT anzurufen.

### Regulatorische Dokumente

Manche Organisationen müssen Nachweise für Aufsichtsbehörden führen: Datenschutzaufzeichnungen, Nachweise zur Zahlungskartensicherheit oder Zugriffsprotokolle auf Gesundheitsdaten. Techniker unterstützen dies, indem sie Tickets, Asset-Datensätze und Änderungsprotokolle genau führen, da Prüfer diese häufig als Beleg dafür anfordern, dass Kontrollen wirksam sind.

## So funktioniert es in der Praxis

Grundlagen für die Agentur einrichten:

```text
Ticketsystem:
  - Einheitlicher Eingang: E-Mail an support@ und ein Portal; Telefonanrufe werden zu Tickets
  - Kategorien: Hardware, Software, Netzwerk, Konten, Sicherheit, Anfrage
  - Prioritätsmatrix: Auswirkung (1 Person / Team / Unternehmen) x Dringlichkeit (kann warten / blockierend)
  - SLA: P1 Reaktion 15 Min., P2 1 Stunde, P3 4 Stunden, P4 nächster Arbeitstag
Asset-Inventar:
  - Jeden Laptop und Monitor etikettieren; Seriennummer, Modell, Nutzende, Garantieende erfassen
  - Discovery-Agent meldet Hardware und Software automatisch
  - Offboarding-Checkliste enthält "Laptop einsammeln, Asset-Status aktualisieren"
Wissensdatenbank:
  - Erste Artikel: WLAN-Verbindung reparieren, Drucker einrichten, MFA zurücksetzen, VPN einrichten
  - Jedes geschlossene Ticket mit wiederverwendbarer Lösung erhält einen KB-Link oder einen neuen Artikel
```

Eine gute Ticketnotiz sieht so aus:

```text
2026-11-24 09:42  Nutzende Person angerufen. Laptop LT-0231 (Win 11 Pro). WLAN "Agency-Staff" verbindet,
                  kein Internet. ipconfig: 169.254.x.x. Andere Nutzende OK.
09:48             DHCP-Bereich voll (KB-014). Lease auf 8h verkürzt, Bereich erweitert. Erneuert.
09:51             Nutzende Person bestätigt, dass Surfen funktioniert. KB-014 verknüpft. Schließe Ticket.
```

### Support messen

Ticketdaten zeigen, wohin die Zeit fließt: die häufigsten Kategorien, wiederkehrende Probleme, Lösungszeiten und SLA-Einhaltung. Werten Sie diese monatlich aus. Wiederkehrende Vorfälle weisen auf Probleme hin, die an der Wurzel behoben werden sollten, und häufige Anfragen verdienen eventuell Self-Service-Anleitungen. Asset-Daten zeigen Geräte, deren Garantie bald endet, was in das Budget für Ersatzbeschaffungen einfließt.

Überprüfen Sie die Checklisten jedes Jahr gemeinsam mit der Personalabteilung und den Teamleitungen.

### Durchgearbeitetes Beispiel: Wiederholte WLAN-Meldungen sinnvoll dokumentieren

Das Beispielticket meldet, dass Laptop LT-0231 mit Agency-Staff verbunden ist, aber eine APIPA-Adresse erhält, während andere Nutzende online sind. Erfassen Sie einen Vorfall, weil der Dienst dieser Person aktuell beeinträchtigt ist. Verknüpfen Sie das Gerät über Asset Tag und Hostname, dokumentieren Sie Beginn und genaue Meldung der anfragenden Person und halten Sie jede Diagnose mit Uhrzeit fest. Die Notiz zeigt bereits, dass der DHCP-Bereich voll war, die Lease verkürzt, der Bereich erweitert und das Surfen nach der Erneuerung wieder möglich wurde. Erfassen Sie die Bestätigung der nutzenden Person und verknüpfen Sie KB-014. Passwörter, MFA-Codes und nicht benötigte persönliche Angaben gehören nicht in das Ticket.

Vier ähnliche WLAN-Tickets wurden von vier Technikern gelöst. Halten Sie jedes Ereignis mit Auswirkungen auf die Nutzenden als Vorfall fest. Erstellen oder aktualisieren Sie zusätzlich einen Problem-Datensatz für die gemeinsame Ursache. Verknüpfen Sie die zusammengehörigen Tickets und vergleichen Sie betroffenen Access Point, Zeitpunkt, Firmware und Symptome. Stützen die Nachweise eine AP-Firmware als Grundursache, leiten Sie das Problem an das zuständige Team weiter und planen eine kontrollierte Änderung. Bezeichnen Sie nicht jede neue Störung als Anfrage und schließen Sie wiederkehrende Tickets nicht ohne ihren Zusammenhang zu dokumentieren. Ein Wissensartikel hilft, eine genehmigte Behelfslösung einheitlich anzuwenden. Er ersetzt aber nicht die Erfassung und Behebung des Grundproblems.

Das Asset-Inventar liefert Kontext für die Untersuchung. Nutzen Sie Asset Tag und zugewiesene Person, um das richtige Gerät zu bestätigen. Erfassen Sie Access Point oder Konfiguration in der CMDB, wenn solche Beziehungen dort verwaltet werden. Prüfen Sie monatlich Kategorien, wiederkehrende Vorfälle, Lösungszeit und SLA-Leistung. Betreffen viele Tickets dasselbe Modell oder denselben Standort, kann dieser Nachweis eine Ersatzplanung oder gezielte Untersuchung unterstützen. Garantiefristen helfen bei der Budgetplanung, beweisen für sich genommen aber nicht, dass ein Ersatz die richtige Lösung ist.

Wenden Sie dieselbe Sorgfalt auf Onboarding und Offboarding an. Die Personalabteilung löst die Checkliste aus; das Ticket dokumentiert Verantwortliche und Abschlussnachweise für Konto, Gruppen, Lizenz, Gerät, MFA, Ausweis und Dateiübertragung. Ein Gerät mit Status „eingesammelt“ muss zum Asset-Datensatz mit Status und zugewiesener Person passen. Wird ein Laptop nicht zurückgegeben, dokumentieren Sie Lücke, Verantwortliche und nächsten Schritt, statt den Bestand auf „auf Lager“ zu setzen. Prüfen Sie die Prozedur jährlich mit HR und Teamleitungen und aktualisieren Sie den KB-Artikel, wenn sich der freigegebene Ablauf ändert.

Vergleichen Sie in der Überprüfung den Ticketdatensatz mit Asset-Status und verknüpftem Artikel. Beschreibt der Artikel eine Behelfslösung, kennzeichnen Sie sie entsprechend und lassen Sie den Problem-Datensatz offen, bis die wiederkehrende Ursache behoben ist. Eine Abschlussnotiz nennt, was die nutzende Person bestätigt hat. Sie behauptet nicht, alle Geräte im Büro seien repariert, wenn nur ein Laptop getestet wurde. Weisen Sie dem Artikel Verantwortliche und Prüftermin zu, damit die nächste Fachkraft die Aktualität der Schritte einordnen kann.

:::predict Vier Nutzende melden WLAN-Abbrüche, und jedes Vorfallticket wurde nach Wiederherstellung des Dienstes geschlossen. Welcher Datensatz sollte die wiederholten Vorfälle verbinden, und welche Nachweise sollte der Techniker vor einem Vorschlag zur Grundursache vergleichen?
Erstellen oder aktualisieren Sie einen Problem-Datensatz und verknüpfen Sie die Vorfälle. Vergleichen Sie betroffene Access Points, Zeitpunkt, Firmware und Symptome. Nutzen Sie die Nachweise zur Suche nach einer gemeinsamen Ursache und leiten Sie danach eine geplante Änderung an das zuständige Access-Point-Team. Ein wiederholtes Symptom beweist allein keine bestimmte Ursache.
:::

```oca-lab
{
  "id": "aplus-l-2-4-1-ticket-triage",
  "type": "branch",
  "title": "Supportarbeit klassifizieren und dokumentieren",
  "prompt": "Wählen Sie Datensatztyp und nächsten Schritt, damit Nutzerwirkung und wiederkehrende Ursache nachvollziehbar bleiben.",
  "trademark": "Windows ist eine Marke der Microsoft Corporation. OpenCert Academy ist unabhängig von Microsoft.",
  "start": "wifi",
  "nodes": {
    "wifi": {
      "prompt": "Vier Nutzende melden WLAN-Abbrüche im selben Büro. Nach einzelnen Korrekturen kehrt der Dienst zurück, aber die Ursache am Access Point ist noch nicht bestätigt. Was sollte die Koordination tun?",
      "choices": [
        {"label": "Jeden Ausfall als Vorfall erfassen, mit einem Problem-Datensatz verknüpfen und Access-Point-Nachweise vergleichen, bevor eine kontrollierte Änderung vorgeschlagen wird.", "verdict": "best", "outcome": "Individuelle Auswirkungen und eine mögliche gemeinsame Ursache bleiben sichtbar.", "explain": "Vorfälle dokumentieren die Auswirkungen auf den Dienst. Ein Problem-Datensatz verfolgt eine mögliche Grundursache über wiederholte Vorfälle hinweg. Vergleichen Sie Nachweise, bevor AP-Firmware als bestätigte Ursache gilt."},
        {"label": "Die Access-Point-Firmware sofort ersetzen und alle Tickets als Serviceanfragen schließen.", "verdict": "avoid", "outcome": "Klassifizierung und Änderung überspringen die Belegprüfung.", "explain": "Die Ursache ist nicht bestätigt, und ein geplantes Firmwareupdate ist eine Änderung. Verknüpfen Sie Vorfälle mit einer Problemprüfung und folgen Sie dem genehmigten Änderungsprozess."},
        {"label": "Jedes Ticket mit „behoben“ schließen und die Fälle nicht verknüpfen.", "verdict": "avoid", "outcome": "Wiederholungsmuster und Fehlerbehebungshistorie gehen verloren.", "explain": "Ein Ticket braucht Verlaufsnotizen, Ursache, Lösung und Bestätigung durch die nutzende Person. Verknüpfte Vorfälle helfen, ein Problem zu erkennen, das an der Wurzel gelöst werden sollte."}
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Tickets mit lediglich „behoben“.** Dokumentieren Sie Ursache und Schritte.
- **Telefonische Lösungen ohne Ticket.** Geleistete Arbeit bleibt unsichtbar und für das nächste Mal fehlt die Historie.
- **Inventar nur einmal im Jahr aktualisieren.** Nutzen Sie Discovery-Werkzeuge und Checklisten, damit es aktuell bleibt.
- **Wissensartikel, die nie aktualisiert werden.** Weisen Sie jedem Artikel eine verantwortliche Person und ein Prüfdatum zu.
- **Keine Offboarding-Checkliste.** Geräte und Zugriffsrechte gehen verloren.
:::

:::exam-lens Prüfungsschwerpunkt
- Elemente eines Ticketsystems beschreiben: Benutzer- und Geräteinformationen, Beschreibung, Kategorien, Schweregrad, Eskalation, Verlaufsnotizen, Lösung und Abschluss.
- Asset-Management erklären: Inventar, Asset Tags, Beschaffungslebenszyklus, Garantie, zugewiesene Personen, CMDB.
- Dokumenttypen kennen: KB-Artikel, SOPs, Netzwerkdiagramme, Vorfallberichte, AUPs, Checklisten für neue Nutzende und Austritte sowie Dokumente zur regulatorischen Compliance.
:::

## Zusammenfassung

- Jede Anfrage und jede Behebung gehört mit klaren Notizen in ein Ticket.
- Priorität ergibt sich aus Auswirkung und Dringlichkeit; SLAs setzen Ziele.
- Asset-Inventare verfolgen, was Ihnen gehört, wer es nutzt und wie lange Garantie besteht.
- Wissensartikel und SOPs machen Lösungen wiederholbar.
- Onboarding- und Offboarding-Checklisten schützen Geräte und Zugriffsrechte.
