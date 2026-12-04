---
id: cissp-l-3.1
exam: isc2-cissp
lang: de
title: "Sichere Designprinzipien in Engineering-Prozessen"
summary: "Threat Modeling, Least Privilege, Defense in Depth, Secure Defaults, Fail Securely, Separation of Duties, Einfachheit, Zero Trust, Privacy by Design, Trust but Verify und Shared Responsibility."
---

## Szenario

Ein Logistikunternehmen entwirft ein neues Kundenportal und eine Partner-API. Der erste Architekturentwurf sieht ein einziges flaches Netzwerk vor, eine Datenbank, auf die das Web-Tier mit einem gemeinsamen Administratorkonto zugreift, Geheimnisse in einer Konfigurationsdatei sowie eine Entwurfsnotiz mit dem Inhalt „Sicherheit fügen wir vor dem Go-live hinzu“. Die Sicherheitsarchitektin wird zum Design Review hinzugezogen. Ihre Aufgabe besteht nicht darin, nachträglich Produkte anzuflanschen, sondern das Design selbst widerstandsfähig zu machen: weniger Berechtigungen, weniger exponierte Komponenten, mehr unabhängige Schutzschichten und sicheres Verhalten im Fehlerfall. Sie benötigt Prinzipien, die das gesamte Team akzeptiert, und eine wiederholbare Methode, um Entwürfe dagegen zu prüfen.

## Was Sie wissen müssen

### Security by Design

Security Engineering bedeutet, Sicherheit von Anfang an in Anforderungen, Architektur, Implementierung und Betrieb einzubauen. NIST SP 800-160 beschreibt Systems Security Engineering als eine Disziplin, die den gesamten Lebenszyklus umfasst und sich am Systems Engineering ausrichtet. Früh getroffene Entwurfsentscheidungen bestimmen den Großteil der Sicherheit eines Systems, und eine spätere Behebung eines Fehlers kostet weit mehr als dessen Vermeidung.

### Zentrale Prinzipien des sicheren Designs

| Prinzip | Bedeutung | Beispiel |
|---|---|---|
| Least Privilege | Jedem Benutzer, Prozess und Dienst nur den Zugriff gewähren, der für seine Aufgabe nötig ist, und nicht mehr | Das Web-Tier nutzt ein Datenbankkonto, das nur die benötigten Abfragen ausführen darf |
| Defense in Depth | Mehrere unabhängige Schutzschichten einsetzen, sodass ein einzelner Ausfall nicht alles preisgibt | Netzwerkfilterung, Authentifizierung, Anwendungsprüfungen, Verschlüsselung, Monitoring |
| Separation of Duties | Kritische Aufgaben auf verschiedene Personen oder Komponenten aufteilen | Entwickler darf nicht allein in die Produktion deployen |
| Secure Defaults (Secure by Default) | Die sicherste Einstellung ist der Ausgangszustand | Neue Konten haben keinen Zugriff, bis dieser gewährt wird |
| Fail Secure (Fail Closed) und Fail Safe | Bei einem Fehler verweigert das System den Zugriff oder schützt Menschen | Ein Türschloss fällt bei Serverräumen Fail Closed und bei Fluchtwegen Fail Safe (offen) |
| Economy of Mechanism (Keep it simple) | Einfache Designs weisen weniger Fehler auf und lassen sich leichter verifizieren | Einen bewährten Authentifizierungsdienst nutzen statt fünf Eigenentwicklungen |
| Complete Mediation | Autorisierung bei jedem Zugriff prüfen, nicht nur beim ersten | Server validiert die Berechtigung bei jedem API-Aufruf erneut |
| Open Design | Sicherheit hängt nicht von der Geheimhaltung des Entwurfs ab, sondern nur von den Schlüsseln | Öffentliche Algorithmen mit geheimen Schlüsseln |
| Least Common Mechanism | Gemeinsam genutzte Ressourcen zwischen Benutzern begrenzen, um Datenabfluss zu verhindern | Mandanten auf der Datenebene trennen |
| Psychological Acceptability | Kontrollen, die für Benutzer handhabbar sind, werden auch genutzt | Single Sign-on mit MFA statt zehn separater Passwörter |
| Zero Trust | Kein implizites Vertrauen aufgrund des Netzwerkstandorts. Explizit verifizieren, Least Privilege anwenden, von einer Kompromittierung ausgehen | Jede Anfrage authentifiziert und autorisiert, Mikrosegmentierung |
| Privacy by Design | Datenschutz von Anfang an in das System einbetten | Minimale Daten erheben, Identifikatoren trennen |
| Shared Responsibility | Anbieter und Kunde teilen Aufgaben bei Cloud-Diensten | Anbieter sichert Hardware, Kunde sichert Konfiguration und Daten |
| Trust but Verify | Partnern vertrauen, ihre Arbeit jedoch überprüfen | Auditrechte, Protokollierung von Lieferantenaktivitäten |

Defense in Depth wirkt nur dann, wenn die Schichten unabhängig sind. Zwei Kontrollen, die aus derselben Ursache versagen, zählen wie eine einzige.

### Zero Trust Architecture

Zero Trust, beschrieben in NIST SP 800-207, schafft das Konzept eines vertrauenswürdigen internen Netzwerks ab. Zugriffsentscheidungen werden pro Anfrage auf Grundlage von Identität, Gerätezustand, Kontext und Richtlinie durch einen Policy Decision Point getroffen und von einem Policy Enforcement Point durchgesetzt. Ressourcen werden einzeln geschützt, und Sitzungen werden fortlaufend bewertet. Dies passt zu Cloud, Remote-Arbeit und mobiler Nutzung, wo kein klassischer Perimeter mehr existiert.

### Absicherung des gesamten Lebenszyklus

Sicherheitsanforderungen werden gemeinsam mit funktionalen Anforderungen formuliert, Risiken werden analysiert, Entwürfe werden geprüft, Implementierungen werden gegen die Anforderungen getestet, und der Betrieb hält die Zusicherung (Assurance) aufrecht. Dieselbe Denkweise gilt für Hardware, Firmware, Software, Dienste und Prozesse.

### Design Reviews und Threat Modeling

Ein Design Review prüft die Architektur anhand von Prinzipien und bekannten Schwachstellen. Threat Modeling, das in der Risiko-Domäne behandelt wird, liefert die Liste der Bedrohungen, gegen die der Entwurf getestet wird. Reviews finden an wichtigen Meilensteinen statt, und Feststellungen wandern mit verantwortlichen Eigentümern in das Projekt-Backlog.

### Resilienz und Diversität

Systeme sollten auch in eingeschränktem Zustand weiterarbeiten können. Redundanz, Graceful Degradation, Rate Limiting und Circuit Breaker verhindern die Ausbreitung eines Ausfalls. Diversität (verschiedene Hersteller oder Technologien in redundanten Schichten) senkt die Wahrscheinlichkeit, dass ein gemeinsamer Fehler beide Schichten außer Kraft setzt.

### Absicherung von Drittanbieter- und Open-Source-Komponenten

Wählen Sie Komponenten mit aktiver Wartung und bekannter Herkunft (Provenance). Erfassen Sie diese in einer Software Bill of Materials (SBOM), bewerten Sie deren Risiko und planen Sie Updates ein. Ein Entwurf, der von einer einzigen wenig bekannten Bibliothek abhängt, birgt ein verstecktes Lieferkettenrisiko.

### Eingebettete Systeme und Operational Technology

Wo physische Prozesse gesteuert werden, stehen Sicherheit (Safety) und Verfügbarkeit an erster Stelle. Entwürfe trennen Steuerungsnetze von Geschäftsnetzen, begrenzen Fernzugriffe und nutzen sichere Ausfallmodi. Updates sind schwieriger, daher sind Langzeitsupport und kompensierende Kontrollen entscheidend.

## So funktioniert es in der Praxis

### Überprüfung des Portalentwurfs

Prüfen Sie den Entwurf gegen die Prinzipien und dokumentieren Sie die Feststellungen.

| Beobachtung | Verletztes Prinzip | Änderung |
|---|---|---|
| Flaches Netzwerk, Web-Tier direkt neben Datenbank | Defense in Depth | Web-, Anwendungs- und Daten-Tier in getrennten Segmenten mit gefilterten Pfaden platzieren |
| Gemeinsames Admin-Datenbankkonto | Least Privilege | Getrennte Dienstkonten pro Komponente, wo möglich nur Lesezugriff |
| Geheimnisse in Konfigurationsdatei | Secure Defaults, Economy of Mechanism | Geheimnisse in einem verwalteten Vault speichern, zur Laufzeit injizieren, rotieren |
| Admin-Oberfläche offen im Internet | Least Privilege, Zero Trust | Nur über einen Bastion Host mit MFA und Sitzungsaufzeichnung erreichbar |
| Partner-API vertraut der Netzwerkadresse des Partners | Zero Trust, Complete Mediation | Mutual TLS und Token mit Scopes pro Anfrage |
| Kein definiertes Verhalten bei Ausfall einer Abhängigkeit | Fail Secure | Wenn der Autorisierungsdienst nicht erreichbar ist, verweigern und alarmieren |
| „Sicherheit vor dem Go-live hinzufügen“ | Security by Design | Sicherheitsanforderungen und Tests in jedem Sprint |

### Sicherheitsanforderungen formulieren

```
SR-04  Jede Anfrage an die Partner-API muss ein vom Identity Service ausgestelltes
       Token mitführen; der Scope muss serverseitig bei jedem Aufruf geprüft werden.
SR-09  Das Datenbankkonto des Web-Tiers darf nur SELECT und INSERT auf den
       aufgeführten Tabellen besitzen; keine Schema- oder Admin-Rechte.
SR-12  Ist der Identity Service nicht erreichbar, muss die API einen Fehler
       zurückgeben und darf nicht auf zwischengespeicherten oder Standardzugriff zurückfallen.
SR-15  Geheimnisse dürfen nicht in Source Control, Images oder Logs erscheinen;
       Secret Scanning muss Commits blockieren, die solche enthalten.
```

Jede Anforderung ist testbar. Das Team ergänzt Tests und verknüpft jede Anforderung mit Designelementen.

### Unabhängigkeit von Schutzschichten prüfen

Wenn die Web Application Firewall und die Anwendung beide auf dieselbe Bibliothek zur Eingabevalidierung setzen, setzt ein Fehler in dieser Bibliothek beide außer Kraft. Ergänzen Sie eine Schicht, die auf einem anderen Mechanismus beruht, etwa ein Datenbankkonto mit eingeschränkten Rechten, sodass ein Validierungsfehler weiterhin nur begrenzte Auswirkungen hat.

### Wahl des Ausfallmodus

Beim Türschloss des Rechenzentrums schützt Fail Secure (verschlossen bleiben) die Daten, könnte aber Personen einschließen. Daher verlangen Sicherheitsvorschriften eine Notentriegelung. Der Schutz von Menschenleben hat Vorrang. Dokumentieren Sie diese Entscheidung, da in der Prüfung häufig nach der Priorität gefragt wird.

## Häufige Fehler

- **Sicherheit als späte Ergänzung.** Die Kosten steigen, und manche Fehler lassen sich ohne Neuentwurf nicht beheben.
- **Ähnliche Schichten als Tiefe zählen.** Schichten müssen unabhängig voneinander ausfallen können.
- **Fail Safe und Fail Secure verwechseln.** Fail Safe schützt Menschen, Fail Secure schützt Assets. Die Sicherheit von Menschen hat Vorrang.
- **Sich auf Obskurität verlassen.** Versteckte Entwürfe sind keine Kontrolle.
- **Dem internen Netzwerk übermäßig vertrauen.** Insider und kompromittierte Hosts existieren auch innerhalb des Perimeters.
- **Benutzbarkeit ignorieren.** Kontrollen, die die Arbeit blockieren, werden umgangen.

## Prüfungsschwerpunkt

- Wenden Sie die Prinzipien namentlich auf einen beschriebenen Designfehler an und wählen Sie die passende Behebung.
- Unterscheiden Sie Fail Secure von Fail Safe und wissen Sie, dass der Schutz von Menschenleben Vorrang hat.
- Beschreiben Sie Zero Trust anhand von expliziter Verifizierung, Least Privilege und Assume Breach.
- Erkennen Sie Shared Responsibility in der Cloud und dass Sie für Ihre Daten verantwortlich bleiben.
- Wählen Sie Entwürfe, die Sicherheit in Anforderungen und frühe Reviews einbetten.

## Zusammenfassung

- Sichere Designprinzipien leiten Architekturentscheidungen von Beginn an.
- Least Privilege, Defense in Depth, Separation of Duties und Secure Defaults bilden das Fundament.
- Zero Trust beseitigt implizites Vertrauen aufgrund des Netzwerkstandorts.
- Fail Secure schützt Assets, Fail Safe schützt Menschen, und Sicherheit von Menschen hat Vorrang.
- Nutzen Sie Design Reviews und Bedrohungsmodelle, um Entwürfe gegen die Prinzipien zu testen.
- Formulieren Sie testbare Sicherheitsanforderungen und verfolgen Sie diese durch den gesamten Lebenszyklus.
