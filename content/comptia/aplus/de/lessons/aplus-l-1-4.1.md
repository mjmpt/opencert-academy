---
id: aplus-l-1-4.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-4.1]
lang: de
title: "Cloud-Computing-Konzepte für Support-Techniker"
summary: "Was einen Dienst zu einer \"Cloud\" macht, wie IaaS, PaaS und SaaS Zuständigkeiten aufteilen, wie sich Public, Private, Hybrid und Community Cloud unterscheiden und was Elastizität, nutzungsbasierte Abrechnung, Dateisynchronisierung und VDI für den täglichen Support bedeuten."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "NIST SP 800-145 The NIST Definition of Cloud Computing"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine wachsende Personalvermittlung betreibt ihren Dateiserver, Mailserver und eine alte HR-Anwendung noch auf zwei Servern in einer Abstellkammer. Die Geschäftsführung hört von jedem Anbieter das Schlagwort „in die Cloud wechseln“ und bittet die Leitung des Helpdesks um eine verständliche Erklärung der Optionen: Was würde wohin umziehen, was müsste das Unternehmen weiterhin selbst verwalten und warum könnte die monatliche Rechnung steigen oder sinken. Zudem klagen Benutzer darüber, dass das Netzlaufwerk im Homeoffice langsam ist.
:::

## Was Sie wissen müssen

### Was einen Dienst zur Cloud macht

NIST SP 800-145 definiert fünf wesentliche Merkmale:

- **On-Demand-Selbstbedienung (On-demand self-service)**: Kunden stellen Ressourcen selbst über ein Portal oder eine API bereit, ohne auf Mitarbeiter des Anbieters zu warten.
- **Breiter Netzwerkzugriff (Broad network access)**: Dienste sind über Standardnetzwerke von vielen Gerätetypen aus erreichbar.
- **Ressourcenbündelung (Resource pooling)**: Der Anbieter bedient viele Kunden aus gemeinsamen, gebündelten Ressourcen (**Mandantenfähigkeit / Multitenancy**).
- **Schnelle Elastizität (Rapid elasticity)**: Kapazitäten wachsen und schrumpfen schnell, teils automatisch.
- **Messbarer Dienst (Measured service)**: Die Nutzung wird erfasst, was eine nutzungsbasierte Abrechnung (Pay-as-you-go) ermöglicht.

Ein Server im Rack eines Hosting-Anbieters, den Sie jährlich mieten, ohne Selbstbedienung oder Verbrauchsmessung, ist Hosting und keine Cloud.

### Servicemodelle

| Modell | Anbieter verwaltet | Kunde verwaltet | Beispiel |
|---|---|---|---|
| IaaS (Infrastructure as a Service) | Hardware, Netzwerk, Virtualisierung | Betriebssystem, Apps, Daten, Benutzer | Virtuelle Maschinen in einer Public Cloud |
| PaaS (Platform as a Service) | Alles bis zur Laufzeitumgebung | Code, Daten, Benutzer | Verwaltete Web-App oder Datenbankdienst |
| SaaS (Software as a Service) | Die gesamte Anwendung | Daten, Benutzer, Einstellungen | Cloud-E-Mail, CRM, Office-Pakete |

In jedem Modell behält der Kunde die Verantwortung für seine **Daten**, **Benutzerkonten** und **Zugriffseinstellungen**. Das ist das **Modell der geteilten Verantwortung (Shared Responsibility Model)**.

### Bereitstellungsmodelle

- **Public Cloud**: Gemeinsam genutzte Infrastruktur eines Anbieters, offen für viele Kunden.
- **Private Cloud**: Exklusiv für eine Organisation, lokal (On-Premises) oder extern gehostet.
- **Hybrid Cloud**: Eine Kombination, etwa lokale Server plus Public-Cloud-Dienste, die miteinander verbunden und gemeinsam verwaltet werden.
- **Community Cloud**: Gemeinsam genutzt von Organisationen mit gleichen Anforderungen, etwa Behörden oder Krankenhäusern.

### Cloud-Funktionen im Support-Alltag

- **Elastizität und Skalierbarkeit**: Kapazität bei Bedarf hinzufügen und im Leerlauf wieder abbauen.
- **Nutzungsbasierte Abrechnung (Metered utilization)**: Kosten richten sich nach dem Verbrauch; ungenutzte laufende Ressourcen kosten weiterhin Geld.
- **Hochverfügbarkeit (High availability)**: Dienste laufen über mehrere Rechenzentren oder Zonen verteilt.
- **Gemeinsam genutzte Ressourcen**: Intern (innerhalb einer Organisation) oder extern.
- **Dateisynchronisierung**: Cloud-Speicherclients synchronisieren Dateien zwischen Geräten und der Cloud, mit Versionsverlauf und Freigabelinks.
- **Virtual Desktop Infrastructure (VDI)**: Desktops laufen in der Cloud oder einem Rechenzentrum, und Benutzer verbinden sich aus der Ferne; hilfreich für externe Dienstleister und Remote-Mitarbeiter.

### Kosten und Abwägungen

Die Cloud verlagert Ausgaben vom Hardwarekauf (Investitionsausgaben) zu monatlichen Gebühren (Betriebsausgaben). Hardwarewartung entfällt, dafür kommen Abonnementverwaltung, Internetabhängigkeit und die sorgfältige Verwaltung von Identitäten und Dateifreigaben hinzu. Rechnungen steigen, wenn Ressourcen eingeschaltet bleiben oder Speicherplatz unkontrolliert wächst.

### Cloud-Identität und Zugriff

Mit dem Umzug in Cloud-Dienste wird die Identität zur wichtigsten Sicherheitsgrenze. Jeder Benutzer meldet sich beim Cloud-Anbieter an; daher sind starke Passwörter, **Multi-Faktor-Authentifizierung**, Regeln für bedingten Zugriff (etwa das Blockieren von Anmeldungen von nicht verwalteten Geräten) und das schnelle Entfernen von Konten ausgeschiedener Mitarbeiter wichtiger als die Büro-Firewall. Freigegebene Postfächer und Dienstkonten brauchen Verantwortliche und sollten nicht von mehreren Personen mit demselben Passwort genutzt werden. Administratorkonten müssen von täglichen Benutzerkonten getrennt sein. Scheidet ein Benutzer aus, lautet die Checkliste: Anmeldung blockieren, Passwort zurücksetzen, Sitzungen widerrufen, Dateien und Postfachdaten an die Führungskraft übertragen, Lizenzen entfernen und Geräte löschen oder einziehen.

### Konnektivitätsanforderungen

Cloud-Dienste sind auf die Internetverbindung angewiesen. Prüfen Sie vor dem Verschieben großer Dateifreigaben die Upload-Bandbreite, denn eine Erstsynchronisierung vieler Gigabyte kann eine kleine Büroleitung tagelang auslasten. Planen Sie die erste Synchronisierung außerhalb der Geschäftszeiten oder übertragen Sie die Daten schrittweise pro Team. Geben Sie die benötigten Domänen und Ports des Anbieters anhand der veröffentlichten Liste in der Firewall und im Webfilter frei.

### Zuständigkeiten dem Servicemodell zuordnen

Die Bezeichnung eines Dienstes ist ein guter Ausgangspunkt. Sie ersetzt jedoch nicht die Prüfung des tatsächlichen Vertrags und der Einstellungen. Bei SaaS-E-Mail betreibt der Anbieter die Anwendung und den zugrunde liegenden Dienst. Die Agentur entscheidet weiterhin, wer sich anmelden darf, welche Lizenz jede Person erhält, wie freigegebene Postfächer zugewiesen werden und wie lange Geschäftsunterlagen aufbewahrt werden. Bei einer IaaS-VM betreibt der Anbieter die physische Plattform. Die Agentur wartet zusätzlich das Gastbetriebssystem und die Anwendung und verwaltet Daten und Benutzerzugriff. PaaS verlagert mehr Plattformaufgaben zum Anbieter. Der Kunde schützt weiterhin den eigenen Code, die Daten und die Konten.

Erstellen Sie vor der Migration eine Zuständigkeitsliste. Benennen Sie Verantwortliche für Identität, Registrierung der Endgeräte, Datenaufbewahrung, Support-Eskalation und Prüfung der Abrechnung. Die Dienststatusseite des Anbieters kann einen allgemeinen Ausfall bestätigen. Sie zeigt aber nicht, ob bei einer einzelnen Person Konto, Lizenz, Berechtigung oder Gerätrichtlinie fehlerhaft ist. Diese Abgrenzung hilft dem Helpdesk, das richtige Team einzubeziehen und einen funktionierenden Netzpfad nicht zu ändern, wenn die Ursache in einer Kontoeinstellung liegt.

### Remote-Desktops und freigegebene Dateien unterstützen

Bei VDI ändert sich der Ausführungsort des Desktops, nicht die Aufgabe des Benutzers. Weiterhin benötigt die Person eine funktionierende Anmeldung, eine erlaubte Verbindung, einen verfügbaren Desktop und Zugriff auf die dafür zugewiesenen Dateien und Anwendungen. Meldet eine externe Arbeitskraft eine leere oder getrennte Sitzung, fragen Sie zuerst, ob weitere Personen betroffen sind und ob der Anbieter einen Vorfall meldet. Prüfen Sie dann Konto und Zuweisung, testen Sie den Netzpfad und kontrollieren Sie den Clientstatus. Behandeln Sie eine VDI-Sitzung nicht als Sicherung der Benutzerdateien. Prüfen Sie, wo die Organisation diese Daten speichert und schützt.

Unterscheiden Sie bei der Dateisynchronisierung zwischen einer lokalen Datei und einer bestätigten Cloud-Datei. Ein aktueller Clientstatus, das richtige angemeldete Konto, ein zulässiger Dateiname und Pfad, genügend lokaler Speicherplatz sowie verfügbares Cloud-Kontingent sind getrennte Prüfpunkte. Ist die Datei im Versionsverlauf vorhanden, stellen Sie die benötigte Version über das genehmigte Serviceverfahren wieder her. Scheitert derselbe Pfad oder Name wiederholt, notieren Sie den genauen Fehler und beheben Sie die Ursache, bevor Benutzer Duplikate anlegen. Halten Sie während einer Migration alten und neuen Speicherort klar auseinander, damit niemand zwei konkurrierende Versionen bearbeitet.

## So funktioniert es in der Praxis

Ein sinnvoller Plan für die Personalvermittlung:

```text
Mailserver        -> SaaS-E-Mail (Anbieter betreibt Server; Agentur verwaltet Benutzer, MFA, Aufbewahrung)
Dateiserver       -> SaaS für Dateisynchronisierung und -freigabe (Sync-Client auf Laptops; Team-Berechtigungen)
HR-Anwendung      -> SaaS-Version des Herstellers, falls verfügbar; sonst IaaS-VM in einer Public Cloud
Identität         -> Cloud-Identität mit MFA; Geräteverwaltung über einen MDM-/UEM-Dienst
Server im Schrank -> Nach Migration und Datenprüfung außer Betrieb nehmen; Laufwerke sicher löschen
```

So verändert sich der Support nach dem Umzug:

- Neue Benutzer werden im Cloud-Admin-Portal angelegt und erhalten dort Lizenzen.
- Laptops werden in die Geräteverwaltung aufgenommen und erhalten Richtlinien und Apps automatisch.
- Dateiprobleme werden zu Synchronisierungsproblemen: Prüfen Sie den Status des Sync-Clients, das Speicherkontingent und die Pfadlänge.
- Ausfälle können beim Anbieter liegen; prüfen Sie die Dienststatusseite des Anbieters, bevor Sie lokal nach Fehlern suchen.

```oca-lab
{
  "id": "aplus-l-1-4-1-cloud-support-branch",
  "type": "branch",
  "title": "HR-Migration planen und Synchronisierungsproblem eingrenzen",
  "prompt": "Wählen Sie ein Servicemodell, ordnen Sie die verbleibenden Zuständigkeiten zu und nutzen Sie die Supportbefunde, bevor Sie die Umgebung ändern.",
  "start": "hr",
  "nodes": {
    "hr": {
      "prompt": "Der Anbieter der HR-Anwendung bietet eine SaaS-Version an. Die Agentur möchte weniger Serverwartung, muss aber weiterhin Mitarbeiterkonten und Datensätze verwalten. Was empfehlen Sie zuerst?",
      "choices": [
        {
          "label": "Den SaaS-Dienst und Vertrag des Anbieters bewerten, Zuständigkeiten für Konten, Daten, Aufbewahrung und Zugriff zuordnen und die benötigten HR-Abläufe vor der Migration testen.",
          "next": "sync",
          "verdict": "best",
          "outcome": "Anbieterbetrieb und Zuständigkeiten der Agentur werden getrennt",
          "explain": "Mit SaaS geht der Betrieb der Anwendung auf den Anbieter über. Die Agentur verwaltet weiterhin Daten, Benutzer, Einstellungen und Zugriff. Prüfen Sie Dienst und Arbeitsabläufe, bevor Sie Datensätze verschieben."
        },
        {
          "label": "Die bestehende Anwendung sofort auf eine VM in einer Public Cloud verschieben, weil der Anbieter dann Betriebssystem und Anwendung verwaltet.",
          "verdict": "avoid",
          "outcome": "Die Zuständigkeitsgrenze von IaaS wird missverstanden",
          "explain": "Ein IaaS-Anbieter verwaltet die physische Infrastruktur und Virtualisierung. Der Kunde bleibt für Gastbetriebssystem, Anwendung, Daten und Zugriff verantwortlich. Eine VM beseitigt die Serververwaltung nicht automatisch."
        }
      ]
    },
    "sync": {
      "prompt": "Nach einer Dateimigration kann sich eine Personalvermittlerin anmelden, meldet aber eine fehlende Tabelle auf dem freigegebenen Laufwerk. Der Synchronisierungsclient zeigt eine Kontingentwarnung. Was sollte der Support als Nächstes prüfen?",
      "choices": [
        {
          "label": "Zugewiesenes Kontingent und Aufbewahrung prüfen, das Speicherproblem über eine genehmigte Änderung beheben und bestätigen, dass die Datei am vorgesehenen freigegebenen Ort erscheint.",
          "verdict": "best",
          "outcome": "Der beobachtete Synchronisierungsbefund steuert die Korrektur",
          "explain": "Die Anmeldung funktioniert, daher ist ein Kennwort-Reset kein sinnvoller erster Schritt. Der Client meldet eine konkrete Kontingentgrenze. Prüfen Sie den Speicher und anschließend Synchronisierung und freigegebenen Pfad."
        },
        {
          "label": "Das Kennwort zurücksetzen und ohne Prüfung des Synchronisierungsstatus dauerhaft eine Kopie in einem persönlichen Ordner erstellen.",
          "verdict": "avoid",
          "outcome": "Ursachenbefund und Schutz der freigegebenen Daten werden umgangen",
          "explain": "Das Konto kann sich bereits anmelden und der Client meldet eine Kontingentwarnung. Eine Kopie kann widersprüchliche Versionen erzeugen und löst die Speicherbegrenzung des freigegebenen Bereichs nicht."
        }
      ]
    }
  },
  "trademark": "Illustrative Supportübung zu allgemeinen Cloud-Servicemodellen. OpenCert Academy ist nicht mit NIST, Microsoft oder CompTIA verbunden und wird von diesen nicht unterstützt."
}
```

### Ein Synchronisierungsproblem prüfen

Wenn ein Benutzer meldet „Meine Datei wurde nicht auf dem Netzlaufwerk gespeichert“, prüfen Sie das Symbol des Sync-Clients auf Fehler, vergewissern Sie sich, dass der Benutzer angemeldet ist, suchen Sie nach Dateinamen oder Pfaden, die der Dienst nicht zulässt, prüfen Sie freien Speicherplatz sowie Kontingent und nutzen Sie bei Bedarf den Versionsverlauf zur Wiederherstellung einer früheren Kopie. Dokumentieren Sie die Ursache, damit wiederkehrende Probleme durch Schulungen oder Einstellungen behoben werden können.

Bevor Sie die Server in der Abstellkammer abschalten, betreiben Sie altes und neues System für kurze Zeit parallel, bestätigen Sie, dass Benutzer alle Dateien und E-Mails in den neuen Diensten finden, und bewahren Sie eine abschließende Sicherung der alten Server für den Fall auf, dass etwas übersehen wurde. Notieren Sie das Migrationsdatum und den Speicherort dieser abschließenden Sicherung in der Dokumentation und legen Sie ein Prüfdatum für deren Löschung nach Ablauf der Aufbewahrungsfrist fest.

:::warning Häufige Fehler
- **Annehmen, dass der Anbieter alles sichert.** Viele SaaS-Dienste bewahren gelöschte Elemente nur begrenzt auf; prüfen Sie die Aufbewahrungsfristen und erwägen Sie einen Sicherungsdienst.
- **Test-VMs eingeschaltet lassen.** Nutzungsbasierte Abrechnung berechnet auch ungenutzte laufende Ressourcen.
- **Identitätssicherheit vernachlässigen.** Cloud-Konten ohne MFA sind bevorzugte Angriffsziele.
- **Die Internetanbindung ignorieren.** Die gesamte Arbeit hängt davon ab; planen Sie eine Ausfallleitung ein.
- **Jeden gehosteten Server als „Cloud“ bezeichnen.** Prüfen Sie auf Selbstbedienung, Elastizität und Verbrauchsmessung.
:::

:::predict Eine Personalvermittlerin kann das Cloudportal öffnen, aber eine neu gespeicherte Tabelle erscheint nicht auf dem freigegebenen Laufwerk. Der Synchronisierungsclient meldet, dass das Speicherkontingent des Kontos erreicht ist. Sollten Sie zuerst das Kennwort zurücksetzen oder den Client neu installieren?
Nein. Die Anmeldung funktioniert, und der Client meldet eine Kontingentgrenze. Prüfen Sie das zugewiesene Speichervolumen und die Aufbewahrungsvorgaben der Organisation. Geben Sie anschließend über eine genehmigte Änderung Speicherplatz frei oder erweitern Sie das Kontingent. Prüfen Sie danach, ob die Datei synchronisiert wird und am vorgesehenen freigegebenen Ort liegt. Dokumentieren Sie das Ergebnis. Eine zweite Kopie ist keine dauerhafte Lösung.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären Sie die Cloud-Merkmale: On-Demand-Selbstbedienung, breiter Zugriff, Ressourcenbündelung, Elastizität, messbarer Dienst.
- Vergleichen Sie IaaS, PaaS und SaaS sowie die jeweilige Zuständigkeit.
- Vergleichen Sie Public, Private, Hybrid und Community Cloud.
- Beschreiben Sie Dateisynchronisierung, VDI, gemeinsam genutzte Ressourcen und Hochverfügbarkeit.
:::

## Zusammenfassung

- Cloud bedeutet selbstbediente, gebündelte, elastische und nutzungsabhängig abgerechnete Ressourcen über das Netzwerk.
- IaaS, PaaS und SaaS verlagern in dieser Reihenfolge immer mehr Verwaltung zum Anbieter.
- Kunden sind stets für Daten, Benutzer und Zugriffseinstellungen verantwortlich.
- Hybrid kombiniert lokale Infrastruktur und Cloud; Community Clouds dienen gemeinsamen Interessen.
- Behalten Sie nach der Migration Kosten, Sicherungen und Identitätssicherheit im Blick.
