---
id: ccsp-l-2.6
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.6
lang: de
title: Information Rights Management in der Cloud
summary: 'Wie IRM Dokumente unabhängig von ihrem Speicherort schützt: Ziele wie dauerhafter Schutz, Bereitstellungs- und Zugriffsmodelle, Rechte
  wie Anzeigen, Bearbeiten, Drucken und Weiterleiten, Ausstellung und Widerruf von Zertifikaten und Schlüsseln sowie Grenzen von IRM.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/digital_rights_management
  title: Digital rights management (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - rights
- url: https://cloudsecurityalliance.org/research/guidance
  title: CSA Security Guidance
  checked: 2026-11-24
  expect:
  - security guidance
- url: https://www.rfc-editor.org/rfc/rfc5280
  title: RFC 5280, X.509 PKI Certificate and CRL Profile
  checked: 2026-11-24
  expect:
  - certificate
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Luft- und Raumfahrtzulieferer teilt Konstruktionszeichnungen über einen Cloud-Dateifreigabedienst mit 30 Unterauftragnehmern. Die Zugriffskontrolle im Dienst greift, solange die Dateien dort bleiben, doch Unterauftragnehmer laden Zeichnungen auf Laptops herunter, leiten sie per E-Mail weiter und drucken sie aus. Endet die Zusammenarbeit mit einem Unterauftragnehmer, hat der Zulieferer keine Möglichkeit zu verhindern, dass der frühere Partner bereits heruntergeladene Dateien öffnet. Die Cloud-Sicherheitsleitung schlägt Information Rights Management vor.
:::

## Was Sie wissen müssen

### Was IRM ist

**Information Rights Management (IRM)**, auch als Enterprise Digital Rights Management bezeichnet, schützt den **Inhalt selbst** statt nur den Speicherort. Dateien werden verschlüsselt, und das Recht zum Öffnen sowie die erlaubten Aktionen werden bei jedem Zugriff gegen einen Richtlinienserver geprüft. Der Schutz reist mit der Datei mit, egal wohin sie gelangt: beim Download, per E-Mail, auf einem USB-Laufwerk oder beim Upload in eine andere Cloud.

### Ziele

- **Datenrechte**: festlegen, was jeder Benutzer darf: anzeigen, bearbeiten, kopieren, drucken, weiterleiten, Screenshots erstellen (sofern der Client dies durchsetzen kann) und für welchen Zeitraum.
- **Dauerhafter Schutz**: Kontrollen bleiben bestehen, nachdem die Datei das ursprüngliche Repository verlassen hat.
- **Dynamische Richtliniensteuerung**: Eigentümer können Rechte ändern oder den Zugriff nach dem Teilen widerrufen.
- **Ablauf**: der Zugriff endet zu einem festgelegten Datum.
- **Auditierung**: protokollieren, wer eine Datei wann und von wo aus geöffnet hat.
- **Bereitstellung**: Benutzer und Gruppen, einschließlich externer Partner, erhalten Rechte auf Basis ihrer Identität.

### Zugriffsmodelle

- **Identitätsbasiert**: Benutzer authentifizieren sich (Unternehmensidentität, föderierte Partneridentität oder Konten für externe Benutzer), bevor der Client einen Schlüssel zum Öffnen des Dokuments erhält.
- **Gruppen- und rollenbasiert**: Rechte werden Gruppen wie „Ingenieure Unterauftragnehmer X“ zugewiesen.
- **Vorlagenbasiert**: vordefinierte Richtlinien („Confidential: nur anzeigen, kein Drucken, läuft in 90 Tagen ab“) werden über Labels angewendet.
- **Kontinuierliche oder Online-Prüfungen**: der Client prüft bei jedem Öffnen beim Server; **Offline-Zugriffszeiträume** erlauben begrenztes Arbeiten ohne Verbindung auf Kosten eines langsameren Widerrufs.

### Werkzeuge und Zertifikate

IRM-Systeme stützen sich auf Kryptografie und PKI: Dokumente werden mit Inhaltsschlüsseln verschlüsselt; Inhaltsschlüssel sind durch Schlüssel geschützt, die an den Rechtedienst gebunden sind; Benutzer und Geräte authentifizieren sich mit Zugangsdaten oder Zertifikaten. **Ausstellung und Widerruf von Zertifikaten oder Lizenzen** steuern den Zugriff: Der Widerruf einer Benutzerlizenz oder der Richtlinie des Dokuments verhindert künftiges Öffnen, sobald der Client sich verbindet. Die Integration mit Klassifizierungslabels (ein Restricted-Label wendet eine IRM-Vorlage an) erleichtert die Nutzung.

### Grenzen

- IRM erfordert **kompatible Clients** (Office-Anwendungen, PDF-Reader, Viewer); nicht unterstützte Formate oder Apps können geschützte Dateien nicht öffnen.
- Es kann nicht verhindern, dass jemand einen Bildschirm abfotografiert.
- **Offline-Caches** verzögern den Widerruf.
- **Benutzerfreundlichkeit**: Partner benötigen Konten oder Föderation; eine schlechte Erfahrung führt zu Umgehungswegen.
- **Schlüssel- und Dienstverfügbarkeit**: Fällt der Rechtedienst aus, lassen sich geschützte Dateien nicht öffnen.

### IRM und Cloud-Kollaboration

Moderne SaaS-Suiten enthalten IRM-Funktionen, die über Vertraulichkeitslabels gesteuert werden: Wenn ein Benutzer ein Dokument kennzeichnet, werden Verschlüsselung und Rechte automatisch angewendet, und das gemeinsame Bearbeiten funktioniert für berechtigte Benutzer weiterhin. Externes Teilen hängt dann davon ab, dass die Identität des Partners vom Rechtedienst erkannt wird. Klären Sie diese Punkte vor dem Rollout mit dem Fachbereich: welche Partner Zugriff benötigen, welche Anwendungen sie nutzen, ob sie online arbeiten können und was nach Projektende mit den Dateien geschieht. Ein kleiner Pilot mit zwei Partnern deckt die praktischen Probleme (nicht unterstützte Viewer, Reibung bei Gastkonten, Offline-Bedarf) meist auf, bevor alle betroffen sind.

### Widerruf in der Praxis

Ein Widerruf wirkt nur so schnell wie das Prüfintervall der Clients. Verkürzen Sie bei hochsensiblen Projekten den Offline-Zugriff, verlangen Sie Online-Prüfungen und kombinieren Sie den Widerruf mit der Entfernung des Kontos beim Identitätsanbieter.

## So funktioniert es in der Praxis

Der IRM-Rollout des Zulieferers:

1. **Vorlagen**, verknüpft mit Labels: „Partner Restricted“ erlaubt Anzeigen und Bearbeiten für die benannte Partnergruppe, kein Drucken, kein Weiterleiten an andere Domains, Offline-Zugriff 3 Tage, Ablauf am Vertragsende.
2. **Partneridentitäten** über Föderation mit den Identitätsanbietern der Unterauftragnehmer, wo möglich, und sonst Gastkonten mit MFA.
3. **Repository-Integration**: Dateien in den Projektordnern der Partner erhalten automatisch die Vorlage und bleiben beim Herunterladen geschützt.
4. **Widerrufsprozess**: Endet ein Vertrag, werden die Rechte der Partnergruppe widerrufen; nach Ablauf des Offline-Zeitraums lassen sich die Dateien auf Geräten ehemaliger Partner nicht mehr öffnen.
5. **Auditierung**: Öffnungen und Zugriffsversuche werden protokolliert; ungewöhnliche Muster (viele Öffnungen aus einem neuen Land) alarmieren das Sicherheitsteam.

Zusammenfassung einer Richtliniendefinition:

```
Vorlage: Partner-Restricted-ProjectX
Rechte: VIEW, EDIT für Gruppe "projx-partner-engineers"; VIEW für "projx-partner-qa"
Verweigert: PRINT, FORWARD außerhalb von @supplier.example und @partner.example, COPY in die Zwischenablage
Offline-Zugriff: 72 Stunden
Ablauf: Vertragsende (2027-06-30)
Wasserzeichen: Benutzer-E-Mail und Zeitstempel auf jeder Seite
```

Als sechs Monate später die Zusammenarbeit mit einem Unterauftragnehmer endet, greift der Widerruf innerhalb von drei Tagen, und spätere Zugriffsversuche werden protokolliert.

### IRM mit anderen Kontrollen kombinieren

IRM wirkt am besten als eine von mehreren Schichten: Die Klassifizierung bestimmt, welche Dateien es benötigen, DLP überwacht ungeschützte sensible Dateien beim Verlassen, das Repository steuert, wer Dateien überhaupt erhält, und Verträge mit Partnern regeln Umgangspflichten und Auditrechte. Sichtbare Wasserzeichen schrecken vom Abfotografieren ab und helfen bei der Rückverfolgung von Lecks.

### Ein heruntergeladener Bericht nach Projektabschluss

Ein Finanzteam gibt einem Auftragnehmer einen geschützten Bericht für einen monatlichen Abgleich frei. Vor der Verteilung prüft die verantwortliche Person die der Projektgruppe zugewiesenen Rechte, die zulässigen Aktionen und den Zeitraum, in dem ein Client offline arbeiten darf. Das Team verwendet ein Testkonto, um eine Kopie herunterzuladen und sie in einem unterstützten Anzeigeprogramm zu öffnen.

Bei Projektabschluss entfernt die Administration das Testkonto aus der Gruppe. Ein verbundener Client fordert erneut eine Autorisierung an, während auf einem getrennten Gerät möglicherweise noch eine nutzbare Lizenz vorliegt. Die prüfende Person dokumentiert die Richtlinie, den Zeitpunkt der letzten Autorisierung und das beobachtete Verhalten auf jedem Gerät. Benötigt das Unternehmen ein kürzeres Zugriffsfenster, muss die verantwortliche Person die Offline-Richtlinie anpassen und vor der Verteilung des nächsten Berichts prüfen. Für eine separat exportierte, ungeschützte Kopie ist ein eigener Umgangs- und Entsorgungsprozess erforderlich.

:::predict Ein Berater verlässt ein Projekt. Das Team entzieht den Ordnerzugriff, aber der Berater hat gestern einen geschützten Bericht heruntergeladen. Was sollte die Administration prüfen?
Die an diesen Bericht gebundene Rechte-Richtlinie und die Gültigkeit eventuell zwischengespeicherter Nutzungslizenzen prüfen. Die betreffende Berechtigung widerrufen, dokumentieren, wann der Offlinezugriff ablaufen sollte, und eine zuvor heruntergeladene Kopie mit einer autorisierten Testidentität prüfen. Der Entzug des Ordnerzugriffs allein belegt nichts über lokale Kopien.
:::

:::warning Häufige Fehler
- **Sich allein auf Repository-Berechtigungen verlassen.** Der Schutz endet beim Download. Nutzen Sie IRM für Dateien, die weitergegeben werden.
- **Lange Offline-Zeiträume.** Der Widerruf verzögert sich um Wochen. Wägen Sie Offline-Zugriff und Widerrufsgeschwindigkeit ab.
- **Kein Konzept für Partneridentitäten.** Externe Benutzer können Dateien nicht öffnen und umgehen Kontrollen. Planen Sie Föderation oder Konten.
- **Nicht unterstützte Dateiformate.** Manche Werkzeuge können geschützte Dateien nicht verarbeiten. Testen Sie den Partner-Workflow.
- **IRM als absoluten Schutz betrachten.** Screenshots und Fotos bleiben möglich. Ergänzen Sie Wasserzeichen und Verträge.
- **Single Point of Failure beim Rechtedienst.** Planen Sie die Verfügbarkeit des IRM-Dienstes ein.

- **Alles mit IRM schützen.** Die Benutzerfreundlichkeit leidet und Anwender umgehen das System. Wenden Sie IRM auf Dateien an, die wirklich dauerhafte Kontrolle erfordern.
- **Kein Plan für verlorenen Zugriff.** Verlässt ein Eigentümer das Unternehmen, können geschützte Dateien unlesbar werden. Vergeben Sie Superuser- oder Wiederherstellungsrollen unter strenger Kontrolle.

- **Keine Auswertung der Protokolle.** IRM-Protokolle zeigen Missbrauch nur, wenn sie jemand liest. Alarmieren Sie bei ungewöhnlichen Öffnungen und prüfen Sie Zugriffsberichte mit Projekteigentümern.
:::

:::exam-lens Prüfungsschwerpunkt
- IRM-Ziele erklären: dauerhafter Schutz, Rechte, dynamische Richtlinien, Ablauf und Auditierung.
- Bereitstellungs- und Zugriffsmodelle beschreiben, einschließlich externer Benutzer und Offline-Zugriff.
- Die Rolle von Schlüsseln, Zertifikaten sowie Lizenzausstellung und -widerruf kennen.
- Grenzen von IRM und ergänzende Kontrollen erkennen.
:::

## Zusammenfassung

- IRM schützt Inhalte überall dort, wo sie hingelangen, nicht nur am Speicherort.
- Rechte definieren Anzeigen, Bearbeiten, Drucken und Weiterleiten samt Ablauf und Widerruf.
- Identität und Zertifikate entscheiden, wer geschützte Dateien öffnen darf.
- Offline-Zugriff verzögert den Widerruf; planen Sie die Balance sorgfältig.
- Kombinieren Sie IRM mit Klassifizierung, DLP, Wasserzeichen und Verträgen.
- Pilotieren Sie IRM zunächst mit wenigen Partnern, halten Sie Offline-Zeiträume für sensible Projekte kurz und planen Sie Wiederherstellungsrollen für geschützte Dateien ein.
