---
id: ccsp-l-4.7b
exam: isc2-ccsp
lang: de
title: "Autorisierungsmodelle, Geheimnisse und privilegierter Zugriff in Cloud-Anwendungen"
summary: "Wie Sie Benutzer und Dienste in Cloud-Anwendungen autorisieren: rollen- und attributbasierte Zugriffskontrolle, Minimalprinzip, Dienstidentitäten und Secrets-Verwaltung, Privileged Access Management sowie Just-in-Time-Zugriff."
---

## Szenario

Die Schadenanwendung eines Versicherers ist über zehn Jahre gewachsen. Sie hat 140 Rollen, viele mit sich überschneidenden Berechtigungen, Support-Mitarbeitende können die Schadensfälle jedes Kunden einsehen, Batch-Jobs laufen mit einem Datenbankkonto mit vollen Rechten, und Cloud-Administratoren behalten dauerhaften Owner-Zugriff „für Notfälle“. Ein Audit stuft übermäßige Zugriffsrechte als hohes Risiko ein. Der Identity-Architekt muss die Autorisierung für Benutzer, Dienste und Administratoren neu gestalten.

## Was Sie wissen müssen

### Autorisierungsmodelle

- **Rollenbasierte Zugriffskontrolle (RBAC)**: Berechtigungen werden in Rollen gebündelt, die Benutzern zugewiesen werden. Einfach zu verstehen; kann zu vielen Rollen ausufern, wenn jede Ausnahme eine neue Rolle erzeugt.
- **Attributbasierte Zugriffskontrolle (ABAC)**: Entscheidungen basieren auf Attributen des Benutzers (Abteilung, Region, Freigabe), der Ressource (Klassifizierung, Eigentümer), der Aktion und des Kontexts (Zeit, Gerät, Standort). Flexibel und bildet Regeln ab wie „Sachbearbeiter dürfen Schadensfälle in ihrer Region mit Klassifizierung bis Vertraulich einsehen“.
- **Beziehungsbasierte Zugriffskontrolle** (ReBAC): Entscheidungen basieren auf Beziehungen (der Benutzer ist Fallverantwortlicher), verbreitet in Kollaborations-Apps.
- **Richtlinienbasierte** Engines werten zentrale Richtlinien zur Laufzeit aus und trennen so Autorisierungslogik vom Anwendungscode.

NIST SP 800-210 behandelt Aspekte der Zugriffskontrolle für IaaS, PaaS und SaaS, einschließlich der Frage, wie das Cloud-Modell bestimmt, wer welche Richtlinien durchsetzt.

### Minimalprinzip und Funktionstrennung

- Gewähren Sie nur den minimal notwendigen Zugriff für die Aufgabe und für die minimal notwendige Zeit.
- **Funktionstrennung (Separation of Duties)**: Teilen Sie sensible Aufgaben (Zahlungsempfänger anlegen und Zahlung freigeben) auf mehrere Personen auf.
- **Kenntnis nur bei Bedarf (Need to Know)**: Datenzugriff nur dann, wenn die Aufgabe ihn erfordert.
- Überprüfen Sie Zugriffe regelmäßig und entfernen Sie ungenutzte Berechtigungen (Cloud-Anbieter geben Empfehlungen auf Basis der tatsächlichen Nutzung).

### Dienstidentitäten und Geheimnisse

Auch Dienste und Jobs benötigen Identitäten:

- Nutzen Sie **Workload-Identitäten** (Managed Identities, Service Accounts mit Föderation) statt Passwörtern oder langlebiger Schlüssel.
- Beschränken Sie die Berechtigungen jedes Dienstes auf seine eigenen Ressourcen.
- Wenn Geheimnisse unvermeidbar sind (API-Schlüssel von Drittanbietern, Datenbankpasswörter für Altsysteme), speichern Sie sie in einem **Secrets Manager**, injizieren Sie sie zur Laufzeit, rotieren Sie automatisch und protokollieren Sie den Zugriff.

### Privileged Access Management

Privilegierte Konten (Cloud-Administratoren, Datenbankadministratoren, Break-Glass-Konten) tragen das höchste Risiko. Praktiken im **Privileged Access Management (PAM)**:

- **Just-in-Time (JIT)**-Rechteerhöhung: keine dauerhaften Privilegien; Benutzer beantragen zeitlich begrenzte Rollen mit Genehmigung und Begründung.
- **Getrennte Admin-Konten** von den Alltagskonten, mit phishing-resistenter MFA.
- **Sitzungsaufzeichnung und -überwachung** für sensible Zugriffe.
- **Break-Glass-Konten**: Notfallzugang mit sicher verwahrten starken Zugangsdaten, Alarmierung bei jeder Nutzung und anschließender Überprüfung.
- **Privileged Access Workstations** oder verwaltete Geräte für administrative Aufgaben.

### Ausrichtung an Zero Trust

Zero Trust (NIST SP 800-207) bewertet jede Zugriffsanfrage anhand von Identität, Gerät und Kontext und setzt Richtlinien nahe an der Ressource durch. Feingranulare Autorisierung, kontinuierliche Überprüfung und Minimalprinzip bilden den Kern.

### Wahl zwischen RBAC und ABAC

RBAC passt zu Organisationen mit stabilen Berufsfunktionen und einfachen Regeln; es lässt sich leicht auditieren („Wer hat die Rolle Sachbearbeiter?“). ABAC eignet sich für Regeln, die von Daten und Kontext abhängen, etwa Regionen, Klassifizierungen, Fallzuweisung oder Tageszeit; es verringert die Zahl der Rollen, erschwert aber ohne Werkzeuge die Frage „Wer darf auf diesen Datensatz zugreifen?“. Viele Systeme kombinieren beide: Rollen für grobe Berechtigungen, Attribute für feingranulare Bedingungen. Unabhängig vom Modell sollten Sie Richtlinien an einem Ort halten, versionieren, mit realistischen Fällen testen und sicherstellen, dass Prüfer Berichte über effektive Zugriffsrechte erhalten.

### Zugriff in der Cloud-Verwaltungsebene

Dieselben Prinzipien gelten für Cloud-Konsolen und APIs: vordefinierte Rollen auf Projektebene begrenzt, Bedingungen (nur von verwalteten Geräten, bei manchen Rollen nur während der Arbeitszeit), JIT-Erhöhung für administrative Rollen sowie regelmäßige Überprüfungen mit den Zugriffsanalysetools des Anbieters, um ungenutzte Berechtigungen zu entfernen.

## So funktioniert es in der Praxis

Die Neugestaltung des Architekten:

1. **Rollenbereinigung**: Die Analyse der tatsächlichen Nutzung reduziert 140 Rollen auf 22 Berufsrollen; ABAC-Regeln ergänzen Regions- und Klassifizierungsbedingungen:

```
Erlauben: Schadensfall ansehen, wenn
  user.role in {adjuster, senior_adjuster}
  und user.region == claim.region
  und claim.classification in {internal, confidential}
Erlauben: Schadensfall ansehen, wenn user.role == fraud_investigator und case.assigned_to == user.id
Verweigern: Export von Schadensfällen > 100 Datensätze, außer user.role == data_steward
```

2. **Support-Mitarbeitende**: können einen Schadensfall nur einsehen, wenn ein Kundenkontakt-Ticket für diesen Kunden offen ist (Beziehung und Kontext), mit Hinweisbanner und Audit-Protokoll.
3. **Batch-Jobs**: Jeder Job läuft mit seiner eigenen Workload-Identität und einer Datenbankrolle, die auf die benötigten Tabellen beschränkt ist; das Datenbankkonto mit Vollrechten wird abgeschaltet; verbleibende Alt-Passwörter wandern in den Secrets Manager mit 30-Tage-Rotation.
4. **Cloud-Administratoren**: Dauerhafte Owner-Rollen entfernt; JIT-Erhöhung für bis zu 4 Stunden mit Genehmigung durch einen weiteren Administrator; Break-Glass-Konten mit Hardware-Schlüsseln im Tresor und Alarmierung bei Nutzung.
5. **Überprüfungen**: Vierteljährliche Zugriffsüberprüfungen durch Führungskräfte, monatliche Berichte über ungenutzte Berechtigungen.

Die Nachprüfung im Audit zeigt 85 Prozent weniger Benutzer mit Zugriff auf alle Schadensfälle und null dauerhafte Cloud-Owner-Zuweisungen.

### Autorisierung in APIs und Microservices

Setzen Sie Autorisierung in jedem Dienst durch, nicht nur im Frontend. Übergeben Sie die Identität und relevante Attribute des Benutzers in signierten Tokens, prüfen Sie sie in jedem Dienst und protokollieren Sie Entscheidungen. Zentrale Policy-Engines helfen, Regeln über Dienste hinweg einheitlich zu halten, während jeder Dienst sie lokal durchsetzt.

### Zugriffsrisiken messen

Verfolgen Sie die Anzahl privilegierter Identitäten, dauerhafte versus JIT-Privilegien, Konten mit seit 90 Tagen ungenutzten Berechtigungen, Geheimnisse jenseits ihrer Rotationsfrist sowie die Zeit bis zum Entzug des Zugriffs bei Ausscheidenden. Berichten Sie Trends an das Risikokomitee.

## Häufige Fehler

- **Rollenexplosion.** Hunderte Rollen werden unbeherrschbar. Nutzen Sie weniger Rollen mit Attributen.
- **Autorisierung nur in der Benutzeroberfläche.** APIs bleiben offen. Setzen Sie sie in jedem Dienst durch.
- **Geteilte Dienstkonten mit weitreichenden Rechten.** Eine Kompromittierung legt alles offen. Eine Identität pro Workload.
- **Dauerhafte Administratorprivilegien.** Gestohlene Admin-Zugangsdaten sind sofort mächtig. Nutzen Sie JIT.
- **Break-Glass-Konten ohne Überwachung.** Missbrauch bleibt unbemerkt. Alarmieren Sie bei jeder Nutzung.
- **Keine Zugriffsüberprüfungen.** Berechtigungen sammeln sich an. Überprüfen Sie regelmäßig.

- **Richtlinien verstreut im Code.** Regeln unterscheiden sich zwischen Diensten und lassen sich nicht auditieren. Zentralisieren Sie Richtliniendefinitionen und testen Sie sie.
- **Kein Bericht über effektiven Zugriff.** Prüfer sehen nicht, wer was lesen darf. Stellen Sie Zugriffsberichte aus der Policy-Engine oder den Werkzeugen bereit.

## Prüfungsschwerpunkt

- Vergleichen Sie RBAC, ABAC und beziehungsbasierte Modelle.
- Wenden Sie Minimalprinzip, Funktionstrennung und Need-to-Know an.
- Nutzen Sie Workload-Identitäten und Secrets-Verwaltung für Dienste.
- Implementieren Sie Privileged Access Management mit JIT, getrennten Konten und Break-Glass-Verfahren.

## Zusammenfassung

- RBAC ist einfach; ABAC ergänzt Kontext und reduziert Rollenexplosion.
- Minimalprinzip und Funktionstrennung begrenzen Schäden durch Fehler und Angriffe.
- Dienste benötigen eigene Identitäten; Geheimnisse gehören mit Rotation in einen Secrets Manager.
- PAM beseitigt dauerhafte Privilegien und überwacht privilegierte Sitzungen.
- Messen und überprüfen Sie Zugriffe kontinuierlich.
- Kombinieren Sie Rollen für grobe Zugriffe mit Attributen für feingranulare Bedingungen und zentralisieren und testen Sie Richtlinien.
