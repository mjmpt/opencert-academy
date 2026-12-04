---
id: cissp-l-5.1
exam: isc2-cissp
lang: de
title: "Physischen und logischen Zugriff auf Assets steuern"
summary: "Zugriffskontrolle für Informationen, Systeme, Geräte, Einrichtungen und Anwendungen auf Basis von Subjekten und Objekten, der Kette von Identifikation bis Nachvollziehbarkeit, Least Privilege und einem einheitlichen Identitätslebenszyklus für physischen und logischen Zugriff."
---

## Szenario

Ein internes Audit bei einem Logistikunternehmen prüft den Austrittsprozess für Mitarbeitende. Es wählt zehn externe Fachkräfte aus, die das Unternehmen im letzten Quartal verlassen haben. Bei sieben von ihnen wurde das VPN-Konto rechtzeitig deaktiviert. Vier der zehn haben jedoch noch funktionierende Ausweise für das Rechenzentrum, und zwei können sich weiterhin in der Lagerverwaltungsanwendung anmelden, die eigene lokale Konten verwendet. Das Ausweissystem gehört zum Gebäudemanagement, das VPN zur IT und die Anwendung zum Lagerteam. Keines dieser Teams gleicht seine Listen ab. Der Maßnahmenplan des CISO muss den Zugriff auf jede Art von Asset abdecken und an einen einzigen Identitätslebenszyklus koppeln, sodass „Austritt“ in jedem System dasselbe bedeutet.

## Was Sie wissen müssen

### Subjekte, Objekte und Zugriff

Zugriffskontrolle entscheidet, ob ein **Subjekt** eine Aktion an einem **Objekt** ausführen darf. Ein Subjekt ist eine aktive Entität: eine Person, ein Prozess, ein Gerät oder ein Dienst. Ein Objekt ist eine passive Ressource: eine Datei, eine Datenbanktabelle, ein Server, eine Anwendungsfunktion, ein Raum. Die Aktion kann Lesen, Schreiben, Ausführen, Löschen, Öffnen oder Betreten sein. NIST definiert Zugriffskontrolle als den Prozess, bei dem spezifische Anfragen zum Erhalt und zur Nutzung von Informationen und zugehörigen Diensten sowie zum Betreten bestimmter physischer Einrichtungen gewährt oder verweigert werden. Diese Definition deckt bereits beide Welten ab: logisch und physisch.

### Die Zugriffskontrollkette

Jede Zugriffsentscheidung stützt sich auf vier Schritte, die oft mit **IAAA** abgekürzt werden:

| Schritt | Frage | Beispiele |
|---|---|---|
| Identifikation | Wer behaupten Sie zu sein? | Benutzername, Ausweisnummer, Zertifikatssubjekt |
| Authentifizierung | Können Sie das beweisen? | Passwort plus Authenticator-App, Ausweis plus PIN, Fingerabdruck |
| Autorisierung | Was dürfen Sie tun? | Gruppenmitgliedschaft, Rolle, Türzugangsstufe |
| Nachvollziehbarkeit (Accountability) | Können wir nachverfolgen, was Sie getan haben? | Protokolle, Audit-Trails, Kameraaufnahmen |

Nachvollziehbarkeit hängt von eindeutigen Identitäten ab. Gemeinsam genutzte Konten und Ausweise unterbrechen diese Kette, weil ein Protokolleintrag dann nicht mehr auf eine einzelne Person verweist.

### Asset-Typen und ihre Kontrollen

Die Prüfung ordnet Assets fünf Typen zu. Jeder Typ benötigt Zugriffskontrolle, doch die Mechanismen unterscheiden sich.

- **Informationen**: Datei- und Ordnerberechtigungen, Datenbankberechtigungen, Row-Level Security, Verschlüsselung mit kontrollierten Schlüsseln, Digital Rights Management, das ein Dokument begleitet, sowie Klassifizierungskennzeichnungen, die Verarbeitungsregeln steuern.
- **Systeme**: Anmeldungen an Servern, Cloud-Konsolen, Hypervisoren und Netzwerkgeräten; Kontrolle lokaler Administratorrechte; Privileged Access Management für Administratoren.
- **Geräte**: Authentifizierung des Geräts selbst mit Zertifikaten oder 802.1X, Mobile Device Management zur Durchsetzung von Verschlüsselung und Bildschirmsperren, Port Security auf Switches und Kontrolle von Wechselmedien.
- **Einrichtungen**: Ausweise, PINs, Biometrie, Sicherheitskräfte, Besucherregistrierung, Begleitregeln und Zutrittsschleusen für sensible Räume.
- **Anwendungen**: Rollen und Berechtigungen innerhalb der Anwendung, API-Schlüssel und Token, Sitzungs-Timeouts sowie Schutz administrativer Funktionen.

### Least Privilege und Need to know

**Least Privilege** (Prinzip der minimalen Rechte) bedeutet, dass ein Subjekt nur die Berechtigungen erhält, die für seine Aufgabe erforderlich sind, und auch nur so lange wie nötig. **Need to know** (Kenntnis nur bei Bedarf) ergänzt dies um eine Datensicht: Selbst wer die passende Freigabe oder Rolle besitzt, sieht nur die Informationen, die für die aktuelle Arbeit erforderlich sind. Beides gilt für Türen genauso wie für Dateien: Eine Reinigungskraft benötigt nachts Zugang zu den Büros, aber nicht zum Serverraum.

### Physischer und logischer Zugriff wachsen zusammen

Organisationen speisen zunehmend eine einzige maßgebliche Identitätsquelle, meist gesteuert durch HR-Datensätze, sowohl in IT-Systeme als auch in das physische Zutrittssystem ein. Endet der HR-Datensatz, enden Ausweis und Konten gleichzeitig. Manche nutzen für beides denselben Berechtigungsnachweis, etwa eine Smartcard, die Türen öffnet und Benutzer an Arbeitsplätzen anmeldet. Die Konvergenz verbessert auch die Erkennung: Eine VPN-Anmeldung aus dem Ausland für eine Person, die sich zehn Minuten zuvor mit ihrem Ausweis im Büro angemeldet hat, ist ein starkes Alarmsignal.

### Zentrale und dezentrale Verwaltung

| Modell | Funktionsweise | Vorteil | Risiko |
|---|---|---|---|
| Zentral | Ein Team oder System verwaltet den Zugriff für viele Ressourcen | Konsistenz, schneller Entzug, klares Audit | Engpass; Single Point of Failure |
| Dezentral | Jeder Systemverantwortliche verwaltet seinen eigenen Zugriff | Lokales Wissen, Geschwindigkeit | Inkonsistenz, verwaiste Konten |
| Hybrid | Zentrale Identität, lokale Berechtigungsentscheidungen durch Verantwortliche | Ausgewogene Kombination | Erfordert klare Zuständigkeiten |

Das Auditszenario zeigt das Risiko dezentraler Verwaltung: drei Teams, drei Listen, kein einheitliches Austrittsereignis.

## So funktioniert es in der Praxis

### Der Plan des CISO

```text
1. Maßgebliche Quelle: HR-System speist die Identitätsplattform für Mitarbeitende;
   Vendor-Management-System speist sie für externe Kräfte (mit Enddaten).
2. Angebundene Ziele: Verzeichnisdienst und SSO, VPN, Ausweissystem, Lageranwendung
   (auf SSO umgestellt; lokale Konten bis auf ein Notfallkonto entfernt).
3. Austrittsereignis: Vertragsende oder HR-Austritt deaktiviert Identität ->
   alle angebundenen Konten und Ausweise innerhalb einer Stunde deaktiviert.
4. Monatlicher Abgleich: Ausweisinhaber und Anwendungskonten mit der
   Identitätsplattform vergleichen; jedes Konto ohne Verantwortlichen wird deaktiviert.
5. Protokollierung: Ausweisereignisse und Anmeldungen an das SIEM senden; Alarm bei Zugriff nach
   Austrittsdatum und bei unmöglichen Kombinationen aus Ausweis und Remote-Anmeldung.
```

### Zuordnung jedes Asset-Typs zu seinem Kontrollverantwortlichen

| Asset-Typ | Beispiel | Kontrolle | Verantwortlicher |
|---|---|---|---|
| Informationen | Freigabe für Kundenverträge | Gruppenbasierte Berechtigungen aus Rollen | Data Owner (Vertriebsleitung) |
| Systeme | Lagerserver | PAM mit namentlichen Admin-Konten | IT-Betrieb |
| Geräte | Handscanner | Gerätezertifikate, MDM | IT-Endgeräteteam |
| Einrichtungen | Rechenzentrum | Ausweis plus PIN, Zutrittsschleuse | Gebäudesicherheit |
| Anwendungen | Lagerverwaltung | SSO-Rollen, keine lokalen Benutzer | Anwendungsverantwortlicher |

## Häufige Fehler

- **Physischen und logischen Zugriff in getrennten Silos verwalten.** Ausscheidende Personen behalten Ausweise oder Konten; binden Sie beides an eine einzige Identitätsquelle an.
- **Gemeinsame Konten oder Ausweise erlauben.** Sie zerstören die Nachvollziehbarkeit.
- **Anwendungslokale Konten vergessen.** In Anwendungen außerhalb von SSO verstecken sich verwaiste Konten.
- **Zugriff „für alle Fälle“ gewähren.** Übermäßige Rechte verletzen Least Privilege und wachsen mit der Zeit an.
- **Enddaten externer Kräfte ignorieren.** Externe Kräfte benötigen Enddaten im Identitätssystem, damit der Zugriff automatisch abläuft.
- **Protokollieren ohne Überprüfung.** Nachvollziehbarkeit erfordert jemanden, der die Protokolle sichtet und handelt.

## Prüfungsschwerpunkt

- Subjekte, Objekte sowie die Kette aus Identifikation, Authentifizierung, Autorisierung und Nachvollziehbarkeit erklären.
- Zugriffskontrollen für Informationen, Systeme, Geräte, Einrichtungen und Anwendungen auswählen.
- Least Privilege und Need to know auf physischen und logischen Zugriff anwenden.
- Den Nutzen der Zusammenführung von physischem und logischem Zugriff in einem Identitätslebenszyklus erläutern.
- Zentrale und dezentrale Zugriffsverwaltung vergleichen.

## Zusammenfassung

- Zugriffskontrolle steuert Handlungen von Subjekten an Objekten, sowohl in IT- als auch in physischen Umgebungen.
- Identifikation, Authentifizierung, Autorisierung und Nachvollziehbarkeit bilden eine durchgehende Kette.
- Jeder Asset-Typ hat eigene Mechanismen, folgt aber denselben Prinzipien.
- Least Privilege und Need to know begrenzen sowohl Rechte als auch Datenzugriffe.
- Eine einzige maßgebliche Identitätsquelle sollte Ausweise und Konten gemeinsam steuern.
- Eindeutige Identitäten und geprüfte Protokolle machen Nachvollziehbarkeit wirksam.
