---
id: ccsp-l-4.1
exam: isc2-ccsp
lang: de
title: "Schulung und Awareness für Cloud-Anwendungssicherheit"
summary: "Wie Sie Bewusstsein für Anwendungssicherheit bei Cloud-Entwicklern aufbauen: Grundlagen der Cloud-Entwicklung, häufige Fehler sowie bekannte Schwachstellenlisten wie OWASP Top 10, ASVS, API Security Top 10, LLM Top 10 und SANS Top 25."
---

## Szenario

Die Entwickler eines Fintech-Unternehmens sind von einem On-Premises-Monolithen auf Microservices in einer Public Cloud umgestiegen. Innerhalb von sechs Monaten fand das Sicherheitsteam Folgendes: eine fest im Code hinterlegte und öffentlich lesbare Storage-Bucket-URL, eine API, die Daten anderer Kunden zurückgab, wenn eine ID in der URL geändert wurde, Secrets in Container-Images sowie einen neuen Chatbot, der dazu gebracht werden konnte, seinen System-Prompt preiszugeben. Der CISO bittet den Cloud-Security-Manager um ein Awareness-Programm für Anwendungssicherheit, das die Arbeitsweise der Entwickler verändert und nicht nur aus einer jährlichen Folienpräsentation besteht.

## Was Sie wissen müssen

### Grundlagen der Cloud-Entwicklung, die Entwickler kennen müssen

- **Geteilte Verantwortung**: Der Provider sichert die Plattform; Entwickler tragen die Verantwortung für Code, Konfiguration, Identitäten und Datenverarbeitung.
- **Identität für Code**: Nutzen Sie Workload-Identitäten und Rollen, niemals eingebettete Schlüssel.
- **Konfiguration ist Code**: Speicher, Netzwerke und Berechtigungen werden in Templates definiert; Fehler dort sind Sicherheitslücken.
- **APIs überall**: Jeder Dienst ist über APIs erreichbar; Authentifizierung und Autorisierung bei jedem Aufruf.
- **Kurzlebige Infrastruktur**: Protokolle müssen Instanzen verlassen; Zustand darf nicht auf ihnen verbleiben.
- **Verwaltete Dienste (Managed Services)**: Verstehen Sie deren Sicherheitseinstellungen (Verschlüsselung, Netzwerkexposition, Protokollierung), bevor Sie sie einsetzen.

### Häufige Fehler in der Cloud-Entwicklung

Fest einprogrammierte Secrets, zu weit gefasste IAM-Rollen für Dienste, öffentlicher Speicher, fehlende Autorisierungsprüfungen zwischen Microservices ("intern bedeutet vertrauenswürdig"), ausführliche Fehlermeldungen, unsichere Standardwerte aus Tutorials, Wildwuchs bei Abhängigkeiten sowie Protokollierung sensibler Daten.

### Schwachstellenlisten für Schulungen

| Liste | Fokus | Einsatz in Schulungen |
|---|---|---|
| OWASP Top 10 | Kritischste Risiken für Webanwendungen (zum Beispiel Broken Access Control, Injection, Security Misconfiguration) | Basis-Awareness für alle Webentwickler |
| OWASP ASVS | Detaillierte Verifizierungsanforderungen nach Stufe | Anforderungen und Checklisten für Code-Reviews |
| OWASP API Security Top 10 | API-spezifische Risiken (zum Beispiel Broken Object Level Authorization, Broken Authentication) | Teams, die APIs und Microservices entwickeln |
| OWASP Top 10 for LLM Applications | Risiken wie Prompt Injection, Offenlegung sensibler Informationen, Excessive Agency | Teams, die KI-Funktionen entwickeln |
| SANS / CWE Top 25 | Gefährlichste Softwareschwächen | Sichere Programmierung auf Sprachebene |

### Wirksame Awareness-Programme

- **Rollenbasiert**: unterschiedliche Inhalte für Backend-, Frontend-, Data-, KI- und Plattform-Engineers.
- **Praxisnah**: Hands-on-Labs mit dem eigenen Stack des Unternehmens, Secure-Coding-Katas, Capture-the-Flag-Events.
- **Just in time**: Feedback in Pull Requests und Pipelines mit Verknüpfung von Befunden zu kurzen Erklärungen.
- **Security Champions**: Entwickler in jedem Team mit zusätzlicher Schulung, die ihren Kolleginnen und Kollegen helfen.
- **Messbar**: Erfassen Sie die in Reviews und in der Produktion gefundenen Schwachstellenarten und passen Sie die Schulungen an.

### Awareness zum Teil der täglichen Arbeit machen

Schulungstermine sind nur der Anfang. Die Gewohnheiten, die Schwachstellen verhindern, entstehen im Arbeitsalltag: Code-Review-Checklisten, die nach Autorisierung und Eingabevalidierung fragen, Pipeline-Meldungen, die erklären, warum ein Build fehlgeschlagen ist und wie er behoben wird, interne Dokumentation mit sicheren Beispielen für typische Aufgaben (Aufruf einer API mit einer Workload-Identität, Speichern eines Secrets, sicheres Hochladen einer Datei) sowie kurze monatliche Termine, in denen Champions einen realen Befund aus dem eigenen Code des Unternehmens vorstellen. Neue Entwickler sollten das Basismodul in ihren ersten Wochen abschließen und bei einer sicherheitsrelevanten Änderung im Pair-Programming mit einem Champion arbeiten.

### Infrastruktur und Konfiguration abdecken

In der Cloud entstehen viele der schwerwiegendsten Vorfälle durch Konfiguration statt durch Code: ein öffentlich geöffneter Storage-Bucket, eine Rolle mit Wildcard-Berechtigungen, eine Datenbank ohne Netzwerkbeschränkungen. Nehmen Sie Infrastructure as Code mit Beispielen unsicherer und sicherer Templates in die Awareness-Schulung auf und zeigen Sie den Entwicklern, welche Richtlinienprüfungen in der Pipeline laufen und warum es sie gibt. Plattformteams können sichere Module bereitstellen (etwa ein Bucket-Modul, das standardmäßig privat und verschlüsselt ist), damit die sichere Wahl zugleich die einfachste ist.

### Führungskräfte und Product Owner

Product Owner legen Prioritäten fest. Geben Sie ihnen eine kurze Schulung zu den Kosten von Sicherheitsfehlern, zum Lesen von Bedrohungsmodellen und zum Akzeptieren oder Ablehnen von Risiken, damit Sicherheitsarbeit geplant statt am Ende noch hineingequetscht wird.

## So funktioniert es in der Praxis

Das Programm des Managers:

1. **Basismodul** (zwei Stunden, praxisnah) zu Grundlagen der Cloud-Entwicklung und OWASP Top 10 anhand des eigenen Beispieldienstes mit eingebauten Fehlern.
2. **API-Track** für Microservice-Teams: die API Security Top 10 mit Übungen zu Object-Level-Autorisierung, genau dem Fehler, der Kundendaten offengelegt hat.
3. **KI-Track** für das Chatbot-Team: die LLM Top 10, Übungen zu Prompt Injection und Entwurfsmuster zur Begrenzung dessen, worauf das Modell zugreifen darf.
4. **Champions**: einer pro Team, monatliches Treffen, früher Zugang zu Tools, fest eingeplante Zeit in Sprints.
5. **Pipeline-Feedback**: Secret-Scanning und Infrastrukturprüfungen kommentieren Pull Requests mit Links zur passenden Schulungsseite.
6. **Kennzahlen**: Anzahl der Befunde pro Kategorie pro Quartal; Probleme durch fehlerhafte Zugriffskontrolle sinken innerhalb von zwei Quartalen von 14 auf 3.

Beispiel des in der Schulung verwendeten Zugriffskontrollfehlers:

```python
# Vulnerable: trusts the ID in the URL
@app.get("/accounts/{account_id}")
def get_account(account_id: str, user=Depends(current_user)):
    return db.get_account(account_id)

# Fixed: checks that the account belongs to the caller
@app.get("/accounts/{account_id}")
def get_account(account_id: str, user=Depends(current_user)):
    account = db.get_account(account_id)
    if account is None or account.owner_id != user.id:
        raise HTTPException(status_code=404)
    return account
```

### Unterstützung durch die Führungsebene

Awareness-Programme funktionieren, wenn Führungskräfte Zeit für Schulungen einräumen und Sicherheitsbefunde als Teil der Qualität behandeln. Nehmen Sie Sicherheitsziele in Teamziele auf, würdigen Sie Behebungen und vermeiden Sie Schuldzuweisungen bei gefundenen Schwachstellen, damit Entwickler Probleme offen melden und beheben.

## Häufige Fehler

- **Allgemeine jährliche Folienpräsentationen.** Sie ändern kein Verhalten. Nutzen Sie praxisnahe, rollenbasierte Schulungen.
- **Nur die OWASP Top 10 schulen.** API-, Cloud-Konfigurations- und KI-Risiken benötigen eigene Inhalte.
- **Annahme, interne Dienste seien vertrauenswürdig.** Jeder Aufruf braucht Authentifizierung und Autorisierung.
- **Keine Rückkopplungsschleife.** Schulungen ignorieren reale Befunde. Nutzen Sie Kennzahlen zur gezielten Ausrichtung der Inhalte.
- **Champions ohne Zeitbudget.** Die Rolle verkommt zu einem Titel. Planen Sie Zeit ein.
- **Schuldzuweisungen an Entwickler.** Probleme werden verborgen. Pflegen Sie eine Lernkultur.

- **Schulungsinhalte, die sich nie ändern.** Angriffstechniken und der Stack des Unternehmens entwickeln sich weiter. Überprüfen Sie die Inhalte jedes Jahr anhand aktueller Befunde und Vorfälle.

## Prüfungsschwerpunkt

- Identifizieren von Grundlagen der Cloud-Entwicklung und häufigen Fehlern.
- Kennen des Zwecks von OWASP Top 10, ASVS, API Security Top 10, LLM Top 10 und SANS/CWE Top 25.
- Gestalten wirksamer, rollenbasierter Awareness-Programme mit Champions und Kennzahlen.

## Zusammenfassung

- Cloud-Entwickler verantworten Code, Konfiguration, Identitäten und Datenverarbeitung.
- Häufige Fehler sind fest einprogrammierte Secrets, zu breite Rollen und fehlende Autorisierung.
- OWASP- und SANS-Listen bieten ein gemeinsames Vokabular für Risiken.
- Praxisnahe, rollenbasierte Schulungen mit Champions und Pipeline-Feedback verändern das Verhalten.
- Messen Sie Befunde, um das Programm zu verbessern.
- Bauen Sie Gewohnheiten durch Checklisten, Pipeline-Feedback, sichere Beispiele und standardmäßig sichere Plattformmodule auf.
- Geben Sie Product Ownern und Führungskräften kurze Sicherheitsschulungen, damit Sicherheitsarbeit eingeplant wird.
