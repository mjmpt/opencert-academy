---
id: cc-l-3.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-3.1
lang: de
title: 'Identitätslebenszyklus: Joiner, Mover, Leaver und Zugriffsüberprüfungen'
summary: Wie eine Identität über ihren gesamten Lebenszyklus hinweg erstellt, geprüft, bereitgestellt, geändert und entfernt wird (Joiner, Mover, Leaver), wie privilegierte und Dienstkonten verwaltet werden und warum regelmäßige Zugriffsüberprüfungen Lücken in den Prozessen aufdecken.
sources:
- url: https://csrc.nist.gov/glossary/term/identity_proofing
  title: Identity proofing (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - identity proofing
- url: https://csrc.nist.gov/glossary/term/provisioning
  title: Provisioning (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - provisioning
- url: https://csrc.nist.gov/pubs/sp/800/63/4/final
  title: SP 800-63-4, Digital Identity Guidelines (NIST)
  checked: 2026-11-24
  expect:
  - digital identity
---

:::brief Abteilungswechsel hinterlässt veraltete Admin-Rechte
Die interne Revision eines Krankenhauses prüft eine Stichprobe von 50 Benutzerkonten. Sieben gehören Personen, die das Haus vor Monaten verlassen haben, darunter ein externer Dienstleister, dessen VPN-Konto noch letzte Woche verwendet wurde. Eine Pflegekraft, die von der Notaufnahme in die Radiologie gewechselt ist, hat weiterhin vollen Zugriff auf Patientenakten der Notaufnahme. Und niemand kann sagen, wem ein Konto namens „svc_lab_export“ mit Domänenadministratorrechten gehört. Der CIO beauftragt das Identitätsteam, den Identitätslebenszyklus vor dem externen Audit in drei Monaten durchgängig zu bereinigen.
:::

## Joiner, Mover, Leaver und Zugriffsüberprüfungen steuern

### Was ein Identitätslebenszyklus ist

Eine **Identität** repräsentiert eine Person, ein Gerät oder einen Dienst in den Systemen einer Organisation. Sie durchläuft einen Lebenszyklus: Sie wird erstellt, genutzt, geändert und schließlich entfernt. **Identity and Access Management (IAM)** steuert diesen Lebenszyklus, damit jede Identität zur richtigen Zeit genau die passenden Rechte besitzt und nicht mehr.

Der Lebenszyklus wird häufig als **Joiner, Mover, Leaver (JML)** zusammengefasst.

### Joiner: Eine Identität erstellen

1. **Antrag und Genehmigung**: Die Personalabteilung (HR) oder eine Führungskraft stellt auf Basis einer tatsächlichen Einstellung oder eines Vertrags einen Antrag.
2. **Identitätsprüfung (Identity Proofing)**: Bestätigung, dass die Person tatsächlich diejenige ist, die sie vorgibt zu sein, zum Beispiel durch Prüfung eines amtlichen Ausweises beim Onboarding. Die Digital Identity Guidelines von NIST beschreiben hierfür Vertrauensstufen (Levels of Assurance).
3. **Registrierung und Ausgabe von Zugangsdaten**: Das Konto wird mit einer eindeutigen Kennung erstellt, und Zugangsdaten werden ausgegeben (Passwort, MFA-Registrierung, Ausweis, Smartcard).
4. **Provisioning (Bereitstellung)**: Zuweisung des Zugriffs auf die für die Rolle erforderlichen Systeme und Daten. NIST beschreibt Provisioning als das Erstellen und Zuweisen von Zugriffsrechten. Bewährte Praxis ist die Bereitstellung über **Rollen** (zum Beispiel „Pflegekraft Radiologie“), statt die Rechte einer anderen Person zu kopieren.

Das Prinzip der **geringsten Rechte (Least Privilege)** gilt vom ersten Tag an: vergeben Sie nur das, was die Rolle wirklich benötigt.

### Mover: Rollenwechsel

Wenn eine Person Aufgabe, Team oder Standort wechselt:

- Gewähren Sie die Zugriffsrechte, die die neue Rolle erfordert.
- **Entfernen Sie Rechte, die die neue Rolle nicht mehr benötigt.** Dieser Schritt wird oft vergessen, sodass langjährige Mitarbeitende über Jahre Rechte ansammeln, ein Problem namens **Privilege Creep** (Rechteansammlung).
- Änderungen sollten durch HR-Ereignisse ausgelöst werden, nicht dadurch, dass Mitarbeitende selbst daran denken.

### Leaver: Zugriff entfernen

Wenn eine Person das Unternehmen verlässt:

- **Deaktivieren Sie Konten zeitnah**, idealerweise genau zum Zeitpunkt des Austritts und sofort bei unfreiwilligen Kündigungen.
- Entziehen Sie Fernzugriff, VPN-Zertifikate, Token und Zutrittsausweise.
- Übertragen Sie die Zuständigkeit für Dateien und Postfächer gemäß Richtlinie.
- **Löschen** Sie Konten erst später nach den Aufbewahrungsregeln, nachdem alle aus geschäftlichen oder rechtlichen Gründen benötigten Daten gesichert wurden.

Für externe Dienstleister, Zeitarbeitskräfte und Praktikanten müssen bereits bei der Erstellung **Enddaten** hinterlegt werden, damit ihre Konten automatisch ablaufen.

### Privilegierte Konten

**Privilegierte Konten** wie Domänenadministratoren, Datenbankadministratoren und Root-Konten können Systeme und Sicherheitseinstellungen verändern. Sie erfordern besonderen Schutz:

- Trennung von Administratorkonten und Alltagskonten (E-Mails werden mit einem normalen Konto bearbeitet).
- Starke MFA bei jeder privilegierten Anmeldung.
- **Just-in-Time-Zugriff**: Rechte werden nur für die tatsächlich benötigte Dauer vergeben und danach wieder entzogen.
- Protokollierung und Überprüfung privilegierter Aktivitäten.
- **Privileged-Access-Management-Werkzeuge (PAM)** zum sicheren Verwahren von Passwörtern und Aufzeichnen von Sitzungen.

### Dienstkonten und nicht-menschliche Identitäten

Auch Anwendungen, Skripte und Geräte besitzen Identitäten: Dienstkonten, API-Schlüssel, Zertifikate, Bots und KI-Agenten. Sie haben oft weitreichende Rechte und keinen menschlichen Eigentümer, weshalb sie Folgendes benötigen:

- Einen **benannten Verantwortlichen**, der für das Konto zuständig ist.
- Nur genau die Berechtigungen, die der Dienst benötigt.
- Sicher gespeicherte und regelmäßig rotierte Zugangsdaten.
- Regelmäßige Überprüfung sowie Entfernung, sobald der Dienst abgeschaltet wird.

### Zugriffsüberprüfungen (Rezertifizierung)

Selbst bei guten Prozessen weichen Berechtigungen mit der Zeit ab. Bei **regelmäßigen Zugriffsüberprüfungen (Access Reviews)** bestätigen Führungskräfte oder Dateneigentümer für jede Person, dass deren Zugriff weiterhin erforderlich ist. Übliche Zyklen sind vierteljährlich für privilegierte und sensible Zugriffe sowie jährlich für alle übrigen. Alles, was nicht bestätigt wird, wird entzogen. Überprüfungen liefern zudem **Nachweise** für Audits.

### Automatisierung

Ein Werkzeug für **Identity Governance** kann HR-Systeme mit Verzeichnissen und Anwendungen verbinden, sodass Einstellungen, Wechsel und Austritte Kontoänderungen automatisch auslösen. Automatisierung verringert Verzögerungen und vergessene Schritte, die Hauptursachen für verwaiste Konten.

### Kontotypen im Überblick

Das Identitätsverzeichnis sollte alle Kontotypen erfassen, da jeder einen eigenen Lebenszyklus hat:

- **Standardbenutzerkonten** für Mitarbeitende.
- **Privilegierte Konten** für Administratoren.
- **Gast- und externe Konten** für Partner und Dienstleister mit festem Enddatum.
- **Geteilte Konten (Shared Accounts)**, die vermieden werden sollten, weil sie die Zurechenbarkeit aufheben; wo sie unvermeidbar sind (etwa ein Notfall-Break-Glass-Konto), werden sie im Tresor verwahrt und jede Nutzung protokolliert.
- **Dienstkonten, API-Schlüssel und Zertifikate** für Anwendungen.
- **KI-Agenten und Bots**, die im Auftrag von Benutzern oder Systemen handeln.

Ein vierteljährlicher Bericht über jeden Typ mit Anzahl und Verantwortlichen zeigt schnell ungeplantes Wachstum.

## Privilege Creep bei menschlichen und technischen Identitäten verhindern

Der Plan des Identitätsteams:

```text
Joiner
  - HR-System ist führende Quelle; Neueinstellung legt Konto automatisch an
  - Identitätsprüfung am Onboarding-Schalter (Lichtbildausweis geprüft, dokumentiert)
  - Rollenbasierte Zugriffspakete: „Pflege Notaufnahme“, „Pflege Radiologie“, „Labortechnik“
Mover
  - HR-Stellenwechsel: neues Rollenpaket hinzufügen, altes nach 14 Tagen entfernen
Leaver
  - HR-Austrittsereignis: Konto, VPN und Ausweis innerhalb von 1 Stunde deaktivieren
  - Externe: Enddatum verpflichtend; Konten laufen automatisch ab
Privilegierte Konten
  - Getrennte Admin-Konten, MFA, PAM-Tresor, vierteljährliche Überprüfung
Dienstkonten
  - Inventar; Verantwortlicher benannt; svc_lab_export von Domänenadmin auf
    Lesezugriff auf die Laborexport-Freigabe reduziert
Zugriffsüberprüfungen
  - Vierteljährlich für klinische Systeme und Admins; jährlich für alle anderen
```

### Altlasten bereinigen

Bevor die Automatisierung startet, führt das Team eine einmalige Bereinigung durch. Es gleicht jedes aktive Konto mit der HR-Liste ab. 312 Konten haben keinen zugehörigen aktiven Mitarbeitenden. Nach Rücksprache mit den Führungskräften werden 280 Konten deaktiviert, und 32 entpuppen sich als Dienstkonten, die nun Verantwortliche erhalten. Die VPN-Anmeldung des ehemaligen Dienstleisters wird dem Incident-Response-Team gemeldet.

### Was die Prüfer sehen

Beim externen Audit zeigt das Team den HR-gesteuerten Ablauf, den Bereinigungsbericht und die erste vierteljährliche Zugriffsüberprüfung mit Freigaben der Führungskräfte. Eine Stichprobe von zehn Ausgetretenen belegt, dass alle Konten innerhalb einer Stunde nach dem Austritt deaktiviert wurden.

:::predict Eine Person wechselt von der Finanzabteilung ins Marketing. Was sollte mit ihren Finanzrechten geschehen?
Nicht mehr benötigte Finanzrechte sollten umgehend entzogen werden, sobald die neuen Marketingrechte eingerichtet sind.
:::

:::warning Neue Rollenrechte nicht ohne Entzug alter Rechte vergeben
- **Zugriffsrechte eines Kollegen kopieren**, wenn jemand neu startet, wodurch übermäßige Rechte weitergegeben werden.
- **Alte Rechte bei internen Wechseln nicht entfernen.**
- **Langsame Bearbeitung von Austritten**, besonders bei externen Dienstleistern.
- **Dienstkonten ohne Verantwortlichen** und mit Administratorrechten.
- **Zugriffsüberprüfungen blind abnicken**, statt sie sorgfältig zu prüfen.
:::

:::exam-lens Lebenszykluslücken bei Wechsel und Austritt erkennen
- Den Identitätslebenszyklus beschreiben: Identitätsprüfung, Provisioning, Änderungen und Deprovisioning.
- Joiner, Mover, Leaver sowie Privilege Creep erklären.
- Schutzmaßnahmen für privilegierte Konten und Dienstkonten beschreiben.
- Den Zweck regelmäßiger Zugriffsüberprüfungen erklären.

Wichtige Erkenntnisse:

- Identitäten werden erstellt, geprüft, bereitgestellt, geändert und wieder entfernt.
- Das Prinzip der geringsten Rechte gilt ab dem ersten Tag.
- Mover müssen alte Rechte verlieren; Leaver müssen zeitnah deaktiviert werden.
- Privilegierte Konten und Dienstkonten brauchen Verantwortliche, MFA, enge Grenzen und regelmäßige Prüfungen.
- Zugriffsüberprüfungen und HR-gesteuerte Automatisierung halten Berechtigungen dauerhaft korrekt.
:::
