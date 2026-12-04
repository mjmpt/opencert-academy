---
id: cissp-l-1.8
exam: isc2-cissp
lang: de
title: "Personalsicherheit: Überprüfung, Vereinbarungen, Einarbeitung, Versetzungen, Austritt und Dritte"
summary: "Kontrollen über den gesamten Lebenszyklus von Mitarbeitenden, von der Hintergrundprüfung bis zum Austritt, sowie Vereinbarungen mit Anbietern und Auftragnehmern."
---

## Szenario

Eine Bank stellt über eine Personalvermittlung einen Datenbankadministrator ein. In Woche zwei wird er in ein Projekt versetzt, das ihm Produktionszugriff verschafft, und niemand prüft, ob die Sicherheitsüberprüfung der Agentur dem Bankstandard entspricht. Sechs Monate später wechselt er in ein anderes Team, behält jedoch die Rechte des alten Projekts. Ein Jahr später kündigt er an einem Freitagnachmittag im Unfrieden und darf bis zum Ende des Arbeitstages mit Administratorrechten weiterarbeiten. Am Montagmorgen fehlt ein Bestand an Kundendatensätzen. Personalabteilung, IT und Sicherheit dachten jeweils, ein anderes Team sei für die Übergabe zuständig. Der Sicherheitsmanager wird beauftragt, Kontrollen aufzubauen, die den gesamten Lebenszyklus der Zusammenarbeit mit der Organisation abdecken.

## Was Sie wissen müssen

### Menschen sind Teil der Kontrollumgebung

Viele schwerwiegende Vorfälle gehen auf Innentäter zurück, sei es durch Vorsatz, Fehler oder kompromittierte Konten. Personalsicherheit steuert das Risiko, das durch Einstellung, Einsatz und Freisetzung von Personal entsteht. Sie arbeitet eng mit Personalabteilung und Rechtsabteilung zusammen. Die Sicherheit führt Hintergrundprüfungen nicht selbst durch, sondern definiert die Anforderungen und prüft deren Erfüllung.

### Bewerberprüfung und Einstellung

- **Hintergrundprüfungen**, abgestuft nach der Sensibilität der Rolle: Identität, beruflicher Werdegang, Ausbildung, Führungszeugnis soweit gesetzlich zulässig, Bonitätsprüfungen für Finanzrollen, Sicherheitsüberprüfungen für Behördentätigkeiten.
- Gesetze begrenzen, was und wie geprüft werden darf; arbeiten Sie daher mit Personal- und Rechtsabteilung zusammen. Prüfungen müssen einheitlich sein und dokumentiert werden.
- **Vereinbarungen**, die bei Einstellung unterzeichnet werden: Arbeitsvertrag mit Sicherheitspflichten, Richtlinie zur zulässigen Nutzung, Vertraulichkeitsvereinbarung (NDA), Abtretung geistigen Eigentums und gegebenenfalls Wettbewerbsverbote.
- **Stellenbeschreibungen**, die Sicherheitsverantwortlichkeiten und die Sensibilität der Position festhalten.

### Einarbeitung

Neue Mitarbeitende erhalten ein definiertes, rollenbasiertes Rechtepaket, eine Sicherheitseinweisung, die Bestätigung der Richtlinien und Schulungen, bevor sie auf sensible Systeme zugreifen. Konten werden in einem kontrollierten Prozess nach dem Prinzip der minimalen Rechtevergabe (Least Privilege) angelegt. Probezeiten bieten Gelegenheit zur Bewertung des Verhaltens.

### Während der Beschäftigung

- **Least Privilege und Need to Know** halten Zugriffsrechte an die konkrete Aufgabe gebunden.
- **Funktionstrennung (Separation of Duties)** stellt sicher, dass keine einzelne Person einen sensiblen Vorgang allein abschließen kann, etwa das Anlegen und Freigeben einer Zahlung.
- **Job Rotation und verpflichtender Urlaub** decken Betrug auf, da eine andere Person die Aufgaben übernimmt. Sie verringern zudem die Abhängigkeit von Einzelpersonen.
- **Vier-Augen-Prinzip (Dual Control)** erfordert das gemeinsame Handeln zweier Personen, etwa zweier Schlüsselinhaber für einen Tresorraum oder eine kryptografische Schlüsselzeremonie.
- **Regelmäßige Zugriffsüberprüfungen** kontrollieren, ob Berechtigungen noch zur Rolle passen.
- **Überwachung** innerhalb gesetzlicher und richtlinienkonformer Grenzen mit entsprechenden Hinweisen, die Mitarbeitende zur Kenntnis nehmen.
- **Sensibilisierung und Rechenschaftspflicht** durch Schulungen und konsequente Durchsetzung von Sanktionen.

### Versetzungen

Wenn Mitarbeitende ihre Rolle wechseln, müssen alte Berechtigungen entfernt werden und dürfen sich nicht ansammeln. Privilege Creep bezeichnet das schleichende Anwachsen von Zugriffsrechten über mehrere Tätigkeiten hinweg. Eine Versetzung löst eine Überprüfung aus. Neue Rechte werden über den regulären Genehmigungsweg für die neue Rolle beantragt.

### Beendigung des Arbeitsverhältnisses

Ein Austritt kann freiwillig oder unfreiwillig erfolgen. Ziele sind der Schutz von Werten, die Sicherung von Beweisen und ein respektvoller Umgang mit den Betroffenen.

- Stimmen Sie Personalabteilung, IT, Sicherheit und Führungskraft vorab aufeinander ab.
- Deaktivieren Sie Konten und widerrufen Sie Token, Ausweise und Fernzugriffe bei risikoreichen Austritten zum Zeitpunkt der Mitteilung, bei regulären Austritten zum Ende des letzten Arbeitstages.
- Ziehen Sie Geräte, Schlüssel und Karten ein und löschen oder vergeben Sie diese neu.
- Erinnern Sie die Person an fortbestehende Pflichten wie das NDA.
- Führen Sie ein Austrittsgespräch und prüfen Sie aktuelle Aktivitäten auf auffälliges Verhalten, soweit Richtlinien dies zulassen.
- Übertragen Sie die Eigentümerschaft für Daten, geteilte Postfächer und Dienstkonten, die die Person verwaltet hat.

### Dritte und Auftragnehmer

Auftragnehmer, Berater, Leiharbeitende und Personal von Dienstleistern erfordern dieselbe Sorgfalt. Verträge sollten Überprüfungen nach Ihrem Standard, Sicherheitsklauseln, Beschränkungen der Untervergabe, Rückgabe von Arbeitsmitteln und ein Enddatum vorschreiben. Zugriffe Dritter sind zeitlich befristet, werden protokolliert und überprüft, und es gibt einen benannten internen Sponsor, der verantwortlich ist.

### Compliance und Konsequenzen

Richtlinienverstöße führen zu einem festgelegten Prozess aus Abmahnungen, Freistellung oder Kündigung. Sanktionen müssen über alle Hierarchieebenen hinweg einheitlich angewandt werden. Hinweisgeber- und anonyme Meldekanäle geben Mitarbeitenden eine sichere Möglichkeit, Bedenken zu melden.

### Datenschutz

Personaldaten sind selbst schutzbedürftig. Begrenzen Sie den Zugriff auf Ergebnisse von Hintergrundprüfungen, speichern Sie diese sicher und bewahren Sie sie nur so lange auf, wie Gesetz und Richtlinien es zulassen.

## So funktioniert es in der Praxis

### Die Lücken im Prozess der Bank schließen

Zeichnen Sie den Lebenszyklus auf und weisen Sie jeder Übergabe einen Verantwortlichen zu.

| Phase | Kontrolle | Verantwortlicher | Nachweis |
|---|---|---|---|
| Vor Einstellung | Überprüfung nach Bankstandard, einschließlich Leiharbeitenden | Personalabteilung, Lieferantenmanager | Prüfbescheinigung in der Akte |
| Einarbeitung | Rollenbasierte Zugriffsanforderung, NDA, Schulung | Vorgesetzter, IT | Ticket, unterzeichnete Dokumente |
| Versetzung | Rechteüberprüfung und Entzug alter Zugriffe | Vorgesetzter, IAM-Team | Protokoll der Zugriffsüberprüfung |
| Laufender Betrieb | Vierteljährliche Rechteprüfung, zwei Wochen Pflichturlaub für sensible Rollen | Dateneigentümer, Personalabteilung | Prüfbestätigung, Urlaubsnachweise |
| Austritt | Entzug innerhalb derselben Stunde bei Hochrisiko-Rollen | Personalabteilung, IAM-Team | Zeitstempel im Widerrufsprotokoll |
| Nach Austritt | Rückgabe von Geräten, Postfachweiterleitung, Beweisprüfung | IT, Sicherheit | Geräte-Checkliste |

### Austritts-Checkliste für einen risikoreichen Abgang

```
T-1 Tag    HR und Sicherheit vereinbaren Timing; Vorgesetzter vertraulich informiert
T-0 09:00  Gespräch durchgeführt; Konten während des Gesprächs deaktiviert
T-0 09:10  VPN-, SSO-Sitzungen und API-Token widerrufen; Ausweis deaktiviert
T-0 09:30  Begleitung zum Abholen persönlicher Gegenstände; Laptop und Telefon eingezogen
T-0 10:00  Geteilte Zugangsdaten, die die Person kannte, werden rotiert
T+1 Tag    Postfach an Vorgesetzten delegiert; Protokolle der letzten 30 Tage geprüft
T+7 Tage   Bestätigung, dass in keinem System Restzugriffe verbleiben
```

### Privilege Creep erkennen

Eine Zugriffsüberprüfung exportiert die Berechtigungen jedes Nutzers, vergleicht sie mit der Rollenvorlage und markiert Abweichungen. Beim Datenbankadministrator aus dem Szenario würden die alte Projektrolle und die neue Teamrolle sichtbar, und die Überprüfung würde die alte Rolle entfernen.

## Häufige Fehler

- **Auftragnehmer anders behandeln.** Sie verfügen oft über privilegierte Zugriffe bei schwächerer Überprüfung.
- **Kontolöschung bei Austritten verzögern.** Bei einem feindseligen Austritt können Stunden entscheidend sein.
- **Angesammelte Berechtigungen.** Versetzungen ohne Bereinigung erzeugen mächtige Konten, die niemand im Blick hat.
- **Einmal prüfen und nie wieder.** Sensible Rollen erfordern im gesetzlichen Rahmen regelmäßige Nachprüfungen.
- **Geteilte Konten und Dienstkonten ignorieren, die ein Ausscheidender kannte.** Rotieren Sie diese Zugangsdaten.
- **Die Sicherheit handelt allein.** Personal- und Rechtsabteilung müssen bei Überprüfungen, Sanktionen und Überwachung eingebunden werden.

## Prüfungsschwerpunkt

- Ordnen Sie Kontrollen den Lebenszyklusphasen zu: Überprüfung, Einarbeitung, Versetzung, Austritt.
- Erklären Sie Funktionstrennung, Vier-Augen-Prinzip, Job Rotation und verpflichtenden Urlaub sowie deren Schutzwirkung.
- Wählen Sie die Antwort, die bei Kündigungen einen umgehenden Zugriffsentzug und die Abstimmung mit der Personalabteilung vorsieht.
- Wenden Sie Regeln für externes Personal mit Sponsoren, Überprüfung und Befristung an.
- Erkennen Sie NDAs, Vereinbarungen zur zulässigen Nutzung und Sanktionen als Teil des Kontrollrahmens.

## Zusammenfassung

- Personalsicherheit deckt die gesamte Beziehung ab: Einstellung, Eintritt, Wechsel, Austritt und Dritte.
- Überprüfungen und Vereinbarungen richten sich nach der Rolle und den gesetzlichen Vorgaben.
- Funktionstrennung, Rotation und Vier-Augen-Prinzip reduzieren Betrug und Fehler.
- Versetzungen erfordern eine Bereinigung alter Rechte, um Privilege Creep zu vermeiden.
- Austritte erfordern einen abgestimmten, zeitnahen Zugriffsentzug und die Rückholung von Arbeitsmitteln.
- Auftragnehmer und Lieferantenpersonal gehören in den Geltungsbereich und benötigen einen rechenschaftspflichtigen Sponsor.
