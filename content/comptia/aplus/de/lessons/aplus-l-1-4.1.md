---
id: aplus-l-1-4.1
exam: aplus
lang: de
title: "Cloud-Computing-Konzepte für Support-Techniker"
summary: "Was einen Dienst zu einer \"Cloud\" macht, wie IaaS, PaaS und SaaS Zuständigkeiten aufteilen, wie sich Public, Private, Hybrid und Community Cloud unterscheiden und was Elastizität, nutzungsbasierte Abrechnung, Dateisynchronisierung und VDI für den täglichen Support bedeuten."
---

## Szenario

Eine wachsende Personalvermittlung betreibt ihren Dateiserver, Mailserver und eine alte HR-Anwendung noch auf zwei Servern in einer Abstellkammer. Die Geschäftsführung hört von jedem Anbieter das Schlagwort „in die Cloud wechseln“ und bittet die Leitung des Helpdesks um eine verständliche Erklärung der Optionen: Was würde wohin umziehen, was müsste das Unternehmen weiterhin selbst verwalten und warum könnte die monatliche Rechnung steigen oder sinken. Zudem klagen Benutzer darüber, dass das Netzlaufwerk im Homeoffice langsam ist.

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

### Ein Synchronisierungsproblem prüfen

Wenn ein Benutzer meldet „Meine Datei wurde nicht auf dem Netzlaufwerk gespeichert“, prüfen Sie das Symbol des Sync-Clients auf Fehler, vergewissern Sie sich, dass der Benutzer angemeldet ist, suchen Sie nach Dateinamen oder Pfaden, die der Dienst nicht zulässt, prüfen Sie freien Speicherplatz sowie Kontingent und nutzen Sie bei Bedarf den Versionsverlauf zur Wiederherstellung einer früheren Kopie. Dokumentieren Sie die Ursache, damit wiederkehrende Probleme durch Schulungen oder Einstellungen behoben werden können.

Bevor Sie die Server in der Abstellkammer abschalten, betreiben Sie altes und neues System für kurze Zeit parallel, bestätigen Sie, dass Benutzer alle Dateien und E-Mails in den neuen Diensten finden, und bewahren Sie eine abschließende Sicherung der alten Server für den Fall auf, dass etwas übersehen wurde. Notieren Sie das Migrationsdatum und den Speicherort dieser abschließenden Sicherung in der Dokumentation und legen Sie ein Prüfdatum für deren Löschung nach Ablauf der Aufbewahrungsfrist fest.

## Häufige Fehler

- **Annehmen, dass der Anbieter alles sichert.** Viele SaaS-Dienste bewahren gelöschte Elemente nur begrenzt auf; prüfen Sie die Aufbewahrungsfristen und erwägen Sie einen Sicherungsdienst.
- **Test-VMs eingeschaltet lassen.** Nutzungsbasierte Abrechnung berechnet auch ungenutzte laufende Ressourcen.
- **Identitätssicherheit vernachlässigen.** Cloud-Konten ohne MFA sind bevorzugte Angriffsziele.
- **Die Internetanbindung ignorieren.** Die gesamte Arbeit hängt davon ab; planen Sie eine Ausfallleitung ein.
- **Jeden gehosteten Server als „Cloud“ bezeichnen.** Prüfen Sie auf Selbstbedienung, Elastizität und Verbrauchsmessung.

## Prüfungsschwerpunkt

- Erklären Sie die Cloud-Merkmale: On-Demand-Selbstbedienung, breiter Zugriff, Ressourcenbündelung, Elastizität, messbarer Dienst.
- Vergleichen Sie IaaS, PaaS und SaaS sowie die jeweilige Zuständigkeit.
- Vergleichen Sie Public, Private, Hybrid und Community Cloud.
- Beschreiben Sie Dateisynchronisierung, VDI, gemeinsam genutzte Ressourcen und Hochverfügbarkeit.

## Zusammenfassung

- Cloud bedeutet selbstbediente, gebündelte, elastische und nutzungsabhängig abgerechnete Ressourcen über das Netzwerk.
- IaaS, PaaS und SaaS verlagern in dieser Reihenfolge immer mehr Verwaltung zum Anbieter.
- Kunden sind stets für Daten, Benutzer und Zugriffseinstellungen verantwortlich.
- Hybrid kombiniert lokale Infrastruktur und Cloud; Community Clouds dienen gemeinsamen Interessen.
- Behalten Sie nach der Migration Kosten, Sicherungen und Identitätssicherheit im Blick.
