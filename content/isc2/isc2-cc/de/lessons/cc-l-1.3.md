---
id: cc-l-1.3
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.3]
lang: de
title: 'Governance: Richtlinien, Standards, Verfahren, Leitlinien, Vorschriften und Frameworks'
summary: Wie Governance-Dokumente zusammenwirken (Richtlinien, Standards, Verfahren, Leitlinien), welche Rolle Gesetze, Vorschriften und Verträge spielen und wie Frameworks wie das NIST Cybersecurity Framework dem gesamten Programm eine Struktur geben.
sources:
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-12-23
    expect: ["cybersecurity framework"]
  - url: https://csrc.nist.gov/glossary/term/security_control
    title: "Security control (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["security control"]
---

:::brief Audit zeigt fehlende Verbindung zwischen Policy und Alltagsschritten
Ein Logistik-Startup wächst innerhalb eines Jahres von 20 auf 200 Mitarbeitende. Sicherheitsregeln existieren nur im Kopf des CTO und in einigen Chatnachrichten. Ein Team verwendet Passwörter mit 8 Zeichen, ein anderes mit 16. Ein neuer Kunde, ein großer Einzelhändler, sendet einen Sicherheitsfragebogen und bittet um „Ihre Informationssicherheitsrichtlinie, Ihren Passwortstandard und Ihr Verfahren zur Vorfallreaktion“. Der CTO bittet den neuen Sicherheitsanalysten, schnell ordentliche Governance-Dokumente aufzusetzen, ohne einen 200-seitigen Ordner zu schreiben, den niemand liest.
:::

## Policies, Standards, Procedures, Guidelines und Vorschriften trennen

### Was Governance bedeutet

**Governance** beschreibt, wie eine Organisation ihre Aktivitäten steuert und kontrolliert: wer entscheidet, welche Regeln gelten und wie die Leitung prüft, ob die Regeln eingehalten werden. Sicherheits-Governance gibt die Richtung für den Schutz von Informationen vor, weist Verantwortlichkeiten zu und überprüft Ergebnisse. Sie beginnt bei der Unternehmensleitung: Ohne Unterstützung des Managements sind Sicherheitsregeln bloße Vorschläge.

### Die Dokumentenhierarchie

Governance-Dokumente bilden eine Hierarchie, von allgemein und stabil bis spezifisch und veränderlich.

- **Richtlinien (Policies)**: übergeordnete Aussagen zu **Absicht und Richtung**, die von der oberen Leitung genehmigt werden. Sie sagen, **was** erreicht werden muss und **warum**, nicht wie. Beispiel: „Jeder Zugriff auf Unternehmenssysteme muss authentifiziert und auf den geschäftlichen Bedarf beschränkt sein.“ Richtlinien sind **verbindlich** und ändern sich selten.
- **Standards**: **verbindliche**, spezifische Anforderungen, die eine Richtlinie unterstützen. Sie definieren messbare Regeln. Beispiel: „Passwörter müssen mindestens 14 Zeichen lang sein; für jeden Fernzugriff ist MFA erforderlich.“ Standards können auch die Übernahme eines externen Standards bedeuten, etwa eines Verschlüsselungsstandards der Branche.
- **Verfahren (Procedures)**: **verbindliche Schritt-für-Schritt-Anweisungen** zur Ausführung einer Aufgabe im Einklang mit Richtlinien und Standards. Beispiel: „So legen Sie das Konto eines neuen Mitarbeitenden an: Schritt 1, HR-Ticket erhalten; Schritt 2, Konto im Verzeichnis erstellen“ Verfahren ändern sich, wenn sich Tools ändern.
- **Leitlinien (Guidelines)**: **empfohlene**, **nicht verbindliche** Hinweise, die Mitarbeitenden helfen, Richtlinien anzuwenden, wenn keine strenge Regel greift. Beispiel: „Tipps zum Erstellen leicht merkbarer Passphrasen.“
- **Baselines** (oft den Standards zugeordnet): eine Mindestkonfiguration, die Systeme erfüllen müssen, etwa eine gehärtete Serverkonfiguration.

Eine einfache Merkhilfe: Die Richtlinie sagt Was und Warum, der Standard sagt Was genau, das Verfahren sagt Wie, und die Leitlinie sagt „Ziehen Sie dies in Betracht“.

### Gesetze, Vorschriften und Verträge

Governance muss auch externe Anforderungen abbilden:

- **Gesetze (Laws)**, die von Regierungen verabschiedet werden, wie Datenschutz- und Meldepflichtgesetze bei Datenschutzverletzungen.
- **Vorschriften (Regulations)**, die von Behörden zur Umsetzung von Gesetzen erlassen werden, oft mit Bußgeldern bei Verstößen. Beispiele sind Regeln für Gesundheitsdaten oder Vorschriften im Finanzsektor.
- **Verträge und Branchenstandards**, wie der Datensicherheitsstandard der Zahlungskartenbranche (PCI DSS), den Händler aufgrund ihrer Verträge mit den Kartenorganisationen einhalten müssen.

Gesetze und Vorschriften sind verbindlich. Die internen Richtlinien der Organisation müssen mit ihnen im Einklang stehen.

### Frameworks

Ein **Framework** liefert einen strukturierten Satz von Praktiken und Ergebnissen für den Aufbau eines Sicherheitsprogramms. Beispiele:

- Das **NIST Cybersecurity Framework (CSF)** gliedert Ergebnisse der Cybersicherheit in Funktionen: **Govern, Identify, Protect, Detect, Respond und Recover**. Version 2.0 ergänzte Govern, um Führung, Richtlinien und Lieferkettenrisiken hervorzuheben. Es ist freiwillig und weit verbreitet.
- **ISO/IEC 27001** legt Anforderungen an ein Informationssicherheits-Managementsystem (ISMS) fest, nach dem Organisationen zertifiziert werden können.
- Kataloge von **Sicherheitskontrollen**, wie NIST SP 800-53, führen konkrete Schutzmaßnahmen zur Auswahl auf.

Frameworks sparen Arbeit: Anstatt ein Programm neu zu erfinden, gleicht die Organisation sich mit einer bewährten Struktur ab und erkennt Lücken.

### Rollen in der Governance

- **Vorstand und obere Leitung** genehmigen Richtlinien, legen den Risikoappetit fest und tragen die Gesamtverantwortung.
- **Sicherheitsleitung** (etwa ein CISO) verfasst und pflegt das Programm.
- **Daten- und Systemeigentümer** entscheiden, wer Zugriff auf ihre Assets erhält.
- **Alle Mitarbeitenden** befolgen die Richtlinien und bestätigen deren Kenntnisnahme, häufig jährlich.

### KI-Governance

Viele Organisationen ergänzen inzwischen eine Richtlinie zur **zulässigen Nutzung von KI (Acceptable Use of AI)**: welche KI-Tools freigegeben sind, welche Daten nicht eingegeben werden dürfen und wer KI-Ergebnisse prüft, die in Entscheidungen einfließen. Sie folgt derselben Hierarchie mit einer Richtlinie, Standards für freigegebene Tools und Verfahren zur Beantragung neuer Werkzeuge.

### Sorgfaltspflicht: Due Care und Due Diligence

Zwei Begriffe treten im Zusammenhang mit Governance häufig auf. **Due Diligence** ist die Arbeit, Risiken und Verpflichtungen zu verstehen: recherchieren, bewerten und planen, bevor man handelt, zum Beispiel die Sicherheit eines Lieferanten vor Vertragsabschluss zu prüfen. **Due Care** bedeutet, das zu tun, was eine vernünftige Organisation zum Schutz ihrer Assets tun würde, sobald sie die Risiken kennt: Kontrollen anwenden, funktionsfähig halten und auf Erkenntnisse reagieren. Gerichte und Aufsichtsbehörden prüfen beides. Eine Organisation, die eine gute Richtlinie geschrieben, aber nie umgesetzt hat, zeigte Due Diligence ohne Due Care.

### Ausnahmen

Manchmal kann ein Team einen Standard nicht erfüllen, zum Beispiel bei einer älteren Maschine, die eine neue Passwortregel nicht unterstützt. Ein formaler **Ausnahmeprozess (Exception Process)** dokumentiert den Grund, das Risiko, etwaige kompensierende Kontrollen, die genehmigende Person und ein Ablaufdatum. Ausnahmen ohne Enddatum werden oft zu dauerhaften Lücken.

## Interne Governance-Dokumente an Frameworks ausrichten

Der Analyst entwirft ein schlankes Dokumentenset:

```text
Informationssicherheitsrichtlinie (4 Seiten, vom CEO unterzeichnet)
  - Zweck, Geltungsbereich, Rollen, Risikoansatz, Konsequenzen bei Verstößen
Standards
  - Passwort- und MFA-Standard: mindestens 14 Zeichen, MFA für jeden Fern- und Admin-Zugriff
  - Verschlüsselungsstandard: TLS 1.2+ bei der Übertragung, Vollfestplattenverschlüsselung auf Laptops
  - Standard zur zulässigen KI-Nutzung: Liste freigegebener Tools; keine Kundendaten in öffentlichen Tools
Verfahren
  - Konto-Onboarding und -Offboarding
  - Verfahren zur Vorfallreaktion
  - Patch-Management-Verfahren
Leitlinien
  - Wahl einer Passphrase; Erkennen von Phishing
Framework-Zuordnung
  - NIST CSF 2.0 Profil: Ist-Zustand im Vergleich zum Zielzustand für jede Funktion
```

### Den Fragebogen beantworten

Der Fragebogen des Einzelhändlers erhält nun fundierte Antworten: die Richtlinie (vom CEO genehmigt), den Passwortstandard (mit messbaren Regeln) und das Verfahren zur Vorfallreaktion. Der Analyst legt außerdem das CSF-Profil bei, das zeigt, welche Bereiche bereits ausgereift sind und welche gerade verbessert werden. Der Einzelhändler akzeptiert das Ergebnis mit zwei Folgepunkten.

### Dokumente aktuell halten

Jedes Dokument hat einen Verantwortlichen und ein Überprüfungsdatum. Richtlinien werden jährlich überprüft, Verfahren immer dann, wenn sich Tools ändern. Neue Mitarbeitende bestätigen die Richtlinie während des Onboardings, und diese Bestätigung wird protokolliert.

### Externe Anfragen auf Nachweise zurückführen

Der Fragebogen ist ein nützlicher Test für die neue Dokumentenhierarchie. Für jede Anfrage verweist die Analystin auf die genehmigte Richtlinie, die die Richtung vorgibt, den Standard mit messbaren Anforderungen und das Verfahren für die Umsetzung durch Mitarbeitende. Fragt der Einzelhändler nach Passwort- und Vorfalldokumenten, kann sie den Passwortstandard und das Verfahren zur Vorfallreaktion benennen, ohne eine unpassende Sammlung interner Dateien zu senden. Eine kurze Zuordnung hält Anfrage, passendes Dokument, verantwortliche Person, Genehmigungsdatum, Prüftermin und offene Ausnahmen fest.

Eine Zuordnung zu einem Framework ist ein separates Hilfsmittel. Ein CSF-Profil beschreibt aktuellen und angestrebten Zustand, damit die Leitung Lücken erkennt und Arbeiten priorisiert. Es zertifiziert das Unternehmen nicht und ersetzt keine internen Regeln. Die Analystin kann zum Beispiel die genehmigte Zugriffsrichtlinie nennen und dann Nachweise zeigen, dass das Onboarding ihr folgt und Zugriffsprüfungen eine verantwortliche Person haben. Nennt ein Verfahren ein inzwischen ersetztes Werkzeug, aktualisiert die Dokumentverantwortliche das Verfahren und die zugehörige Schulung. Die Richtlinie kann stabil bleiben, während sich technischer Standard und Arbeitsschritte ändern. So bleibt das Dokumentenset übersichtlich und jede externe Aussage verweist auf etwas, das tatsächlich genehmigt und nachweisbar ist.

:::predict Ein Dokument schreibt vor, dass Produktionspasswörter mindestens 14 Zeichen haben und API-Schlüssel alle 90 Tage rotieren müssen. Was ist das?
Ein Standard, weil er verbindliche, messbare technische Anforderungen festlegt, die eine übergeordnete Policy unterstützen.
:::

:::warning Keine Werkzeugdetails in übergeordnete Policies schreiben
- **Schritt-für-Schritt-Details in eine Richtlinie schreiben.** Richtlinien sollten kurz und stabil bleiben.
- **Leitlinien als verbindlich** oder Standards als optional behandeln.
- **Richtlinien schreiben, die die Leitung nicht genehmigt hat.** Sie besitzen keine Autorität.
- **Gesetze und Verträge ignorieren**, wenn interne Regeln erstellt werden.
- **Annehmen, ein Framework sei ein Gesetz.** Die meisten Frameworks sind freiwillig, sofern sie nicht durch Vorschriften oder Verträge verlangt werden.
:::

:::exam-lens Verbindliche Vorgaben von Empfehlungen unterscheiden
- Richtlinien, Standards, Verfahren und Leitlinien nach Zweck und Verbindlichkeit unterscheiden.
- Gesetze, Vorschriften und Verträge als externe Anforderungen erkennen.
- Den Zweck von Frameworks wie NIST CSF und ISO/IEC 27001 beschreiben.
- Bestimmen, wer Governance-Dokumente genehmigt und wer sie befolgt.

Wichtige Erkenntnisse:

- Governance steuert und kontrolliert Sicherheit durch Führung und Dokumente.
- Richtlinien legen die Absicht fest, Standards setzen spezifische verbindliche Regeln, Verfahren liefern Schritte, Leitlinien geben Empfehlungen.
- Gesetze und Vorschriften sind verbindliche externe Anforderungen.
- Frameworks wie NIST CSF bieten eine Struktur: Govern, Identify, Protect, Detect, Respond, Recover.
- Dokumente benötigen Verantwortliche, Genehmigungen und regelmäßige Überprüfungen.
:::
