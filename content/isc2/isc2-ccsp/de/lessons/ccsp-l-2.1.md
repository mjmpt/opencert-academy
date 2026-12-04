---
id: ccsp-l-2.1
exam: isc2-ccsp
lang: de
title: "Cloud-Datenkonzepte: Lebenszyklus, Dispersion und Datenflüsse"
summary: "Wie sich Daten in der Cloud verhalten: die Phasen des Datenlebenszyklus, Datendispersion über Speicherknoten und Standorte hinweg sowie die Kartierung von Datenflüssen zwischen Diensten, Regionen und Parteien als Grundlage für den Schutz."
---

## Szenario

Ein Marketing-Technologieunternehmen speichert Kundenprofile für europäische Einzelhändler. Eine Datenschutzaufsichtsbehörde fragt einen seiner Kunden, wo die Daten eines bestimmten Käufers gespeichert sind, welche Systeme sie verarbeiten und welche anderen Unternehmen sie erhalten. Den Architekten des Unternehmens fällt die Antwort schwerer als erwartet: Profildaten liegen in einer Datenbank, Kopien befinden sich in einem Data Lake, sind in einem CDN zwischengespeichert, über Zonen repliziert, werden an einen E-Mail-Anbieter und an einen Analysepartner gesendet und in Backups in einer anderen Region aufbewahrt. Die Cloud-Sicherheitsleitung muss die Daten sauber kartieren.

## Was Sie wissen müssen

### Der Datenlebenszyklus

Der Cloud-Datenlebenszyklus (Erstellen, Speichern, Verwenden, Teilen, Archivieren, Vernichten) bietet eine Struktur für die Frage, wo Daten liegen und welche Kontrollen in jeder Phase gelten. In der Cloud durchlaufen Daten oft mehrere Phasen gleichzeitig: Ein Datensatz wird zur selben Zeit gespeichert, von einer Anwendung genutzt und mit einem API-Konsumenten geteilt.

### Datendispersion

**Datendispersion (Data Dispersion)** beschreibt die Art und Weise, wie Cloud-Speicher Daten verteilt: Ein Objekt kann in Fragmente aufgeteilt, mit Erasure Coding codiert und über viele Festplatten, Racks oder Zonen hinweg gespeichert werden, sodass der Ausfall einzelner Fragmente nicht zum Datenverlust führt. Dispersion verbessert Haltbarkeit und Verfügbarkeit, hat aber Sicherheitsfolgen:

- Daten existieren an vielen physischen Orten, was für Standortregeln wichtig ist.
- Eine Löschung muss jede Kopie und jedes Fragment erreichen; Kunden verlassen sich auf die Prozesse des Anbieters und auf Cryptographic Erase.
- Die Replikation in andere Zonen oder Regionen kann Grenzen überschreiten, wenn sie nicht sorgfältig konfiguriert wird.

### Datenflüsse

Ein **Datenfluss (Data Flow)** beschreibt, wie sich Daten zwischen Komponenten, Diensten, Standorten und Parteien bewegen. Flüsse zu kartieren bedeutet, für jeden Datensatz festzuhalten:

- Quelle und Ziel (System, Dienst, Region).
- Transport und Schutz (TLS, VPN, private Konnektivität).
- Zweck und Rechtsgrundlage (bei personenbezogenen Daten).
- Beteiligte Parteien (Anbieter, Unterauftragnehmer, Partner).
- Erstellte Kopien (Caches, Backups, Protokolle, Analysen).

**Datenflussdiagramme** helfen dabei, Vertrauensgrenzen (Trust Boundaries) zu erkennen, also Stellen, an denen Daten von einer Kontrolldomäne in eine andere wechseln und Kontrollen wie Verschlüsselung, DLP oder Verträge erforderlich sind.

### Warum das wichtig ist

Sie können Daten, die Sie nicht finden, weder schützen noch klassifizieren, aufbewahren, löschen oder melden. Vorschriften verlangen Verarbeitungsverzeichnisse und Antworten auf Betroffenenanfragen; Incident Responder müssen wissen, welche Daten ein kompromittiertes System enthielt; und Verträge mit Anbietern müssen jeden Standort abdecken, an dem Daten landen.

### Fragen zum Aufbau einer Datenkarte

Ein praxisnaher Einstieg ist ein kurzes Gespräch mit jedem Systemverantwortlichen:

- Welche personenbezogenen oder sensiblen Daten erhält Ihr System, woher und zu welchem Zweck?
- Wo werden sie gespeichert, einschließlich Caches, Suchindizes, Protokollen und Backups?
- An welche Dienste oder Unternehmen sendet es Daten und in welchen Regionen?
- Wer hat Zugriff darauf, einschließlich Support-Personal und Anbietern?
- Wie lange werden sie aufbewahrt und wie werden sie gelöscht?

Kombinieren Sie die Antworten mit automatisierter Datenerkennung (Discovery) sowie mit Netzwerk- und Audit-Protokollen, die Flüsse sichtbar machen, an die niemand denkt. Legen Sie die Karte so ab, dass Datenschutz-, Sicherheits- und Entwicklungsteams sie einsehen können, und benennen Sie pro Datensatz eine verantwortliche Person. Diese Karte bildet die Grundlage für Klassifizierung, Aufbewahrung, Eingrenzung von Vorfällen und Auskünfte an Aufsichtsbehörden.

### Grenzüberschreitende Flüsse

Wenn Daten Grenzen überschreiten, dokumentieren Sie den rechtlichen Mechanismus, der dies erlaubt (zum Beispiel Angemessenheitsbeschlüsse oder Vertragsklauseln nach der DSGVO), sowie eventuelle lokale Speicheranforderungen. Replikationseinstellungen, CDN-Caching und Support-Zugriffe aus anderen Ländern können allesamt Übermittlungen auslösen, die niemand beabsichtigt hat.

## So funktioniert es in der Praxis

Die Datenkartierung der Sicherheitsleitung für das Käuferprofil:

| Kopie | Standort | Zweck | Schutz | Aufbewahrung |
|---|---|---|---|---|
| Profildatenbank | Region A, drei Zonen | Anwendung | Verschlüsselung im Ruhezustand, Zugriffskontrolle | Aktiver Kunde plus 2 Jahre |
| Data Lake | Region A | Analysen | Verschlüsselung, pseudonymisierte IDs | 3 Jahre |
| CDN-Cache | Globale Edge-Standorte | Beschleunigung nur für Bilder (keine personenbezogenen Daten) | Cache-Regeln schließen Profil-Endpunkte aus | Minuten |
| Backups | Region B (gleiche Rechtsordnung) | Wiederherstellung | Verschlüsselung, unveränderlich | 35 Tage |
| E-Mail-Anbieter | EU-Region des Anbieters | Kampagnen-E-Mails | Vertrag, TLS, minimale Felder (E-Mail, Vorname) | Gemäß Vertrag |
| Analysepartner | Cloud des Partners | Attributionsberichte | Aggregiert, keine direkten Kennungen | 12 Monate |
| Anwendungsprotokolle | Region A | Fehlerbehebung | IDs maskiert | 30 Tage |

Die Kartierung deckt zwei Probleme auf: Anwendungsprotokolle enthielten vollständige E-Mail-Adressen, und das CDN speicherte einen Profil-API-Endpunkt für angemeldete Benutzer zwischen. Beides wird behoben: Protokolle maskieren E-Mail-Adressen, und die CDN-Regel schließt authentifizierte API-Pfade aus.

Eine einfache Beschreibung des Flussdiagramms im Design-Repository:

```
[Händler-App] --TLS--> [API-Gateway] --> [Profildienst] --> [Profil-DB (Region A)]
                                            |--> [Event-Stream] --> [Data Lake (Region A, pseudonymisiert)]
                                            |--> [E-Mail-Anbieter (EU), Felder: email, first_name]
[Data Lake] --Aggregate--> [Analysepartner]
Vertrauensgrenzen: Unternehmen/Anbieter, Unternehmen/E-Mail-Anbieter, Unternehmen/Partner
```

Die Leitung kann die Anfrage der Aufsichtsbehörde nun innerhalb eines Tages mit der Liste der Standorte, Auftragsverarbeiter und Aufbewahrungsfristen beantworten.

### Die Karte aktuell halten

Datenkarten veralten, sobald Entwickler neue Funktionen hinzufügen. Verknüpfen Sie Aktualisierungen mit dem Change Management: Jeder neue Datenspeicher, Export oder jede Drittanbieter-Integration erfordert vor der Freigabe eine Aktualisierung des Datenflusses. Automatisierte Discovery-Tools können personenbezogene Daten in unerwarteten Speichern finden und das Team alarmieren.

## Häufige Fehler

- **Nur primäre Datenbanken kartieren.** Kopien in Caches, Protokollen, Backups und Analysen werden übersehen.
- **Dispersion und Replikation ignorieren.** Daten befinden sich möglicherweise an mehr Orten und in mehr Regionen als erwartet.
- **Keine Vertrauensgrenzen.** Kontrollen fehlen genau dort, wo Daten Ihre Kontrolle verlassen.
- **Personenbezogene Daten in Protokollen.** Protokolle verteilen Daten breit. Maskieren oder minimieren Sie sie.
- **Veraltete Karten.** Neue Funktionen schaffen neue Flüsse. Aktualisieren Sie Karten über das Change Management.
- **Annehmen, Löschen sei einfach.** Jede Kopie und jedes Fragment muss abgedeckt sein.

- **Karten, die nur beim Sicherheitsteam liegen.** Entwickler wissen nicht, dass sie existieren, und aktualisieren sie nicht. Machen Sie Data Owner für ihre Einträge verantwortlich.

## Prüfungsschwerpunkt

- Die Phasen des Datenlebenszyklus auf Cloud-Daten anwenden.
- Datendispersion und ihre Auswirkungen auf Standort, Haltbarkeit und Löschung erklären.
- Datenflüsse, Vertrauensgrenzen und beteiligte Parteien kartieren.
- Datenkarten für Compliance, Vorfallsreaktion und Aufbewahrung nutzen.

## Zusammenfassung

- Der Datenlebenszyklus strukturiert Kontrollen von der Erstellung bis zur Vernichtung.
- Dispersion verteilt Daten zur Erhöhung der Haltbarkeit über viele Orte, mit Folgen für Standort und Löschung.
- Datenflusskarten zeigen Quellen, Ziele, Schutzmaßnahmen und Parteien.
- Kopien in Caches, Protokollen, Backups und bei Partnern müssen einbezogen werden.
- Halten Sie Karten über das Change Management aktuell.
- Erstellen Sie die Datenkarte aus Interviews mit Systemverantwortlichen, Discovery-Tools und Protokollen und dokumentieren Sie grenzüberschreitende Übermittlungen.
