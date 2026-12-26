---
id: cissp-l-6.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.4
lang: de
title: Testergebnisse analysieren und Berichte erstellen
summary: 'Rohe Testergebnisse in Entscheidungen umwandeln: Validierung von Feststellungen, risikobasierte Priorisierung, klare Berichte für verschiedene
  Zielgruppen, Behebungsverfolgung, Ausnahmemanagement und ethische Offenlegung.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-25
  expect:
  - information security testing
- url: https://csrc.nist.gov/glossary/term/vulnerability_assessment
  title: Vulnerability assessment (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - vulnerability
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
Ein E-Commerce-Unternehmen erhält seinen jährlichen Penetrationstestbericht: 180 Seiten, 214 Feststellungen, die meisten vom verwendeten Scanner als "mittel" eingestuft. Der CIO leitet ihn mit einer einzigen Zeile an das Infrastrukturteam weiter: "Beheben Sie das alles." Drei Monate später sind 30 Feststellungen geschlossen, meist die einfachen, während die eine Feststellung, mit der die Tester ein Konto eines Zahlungsadministrators übernehmen konnten, noch offen ist, weil sie eine Codeänderung erfordert. Der CISO kommt zu dem Schluss, dass nicht der Test das Problem war, sondern das, was danach geschah. Testergebnisse müssen analysiert, nach realem Risiko priorisiert, an die richtigen Personen berichtet und bis zum Abschluss verfolgt werden, wobei Ausnahmen formell zu behandeln sind.
:::

## Was Sie wissen müssen

### Vom Rohergebnis zur Feststellung

Testwerkzeuge und Tester liefern Rohergebnisse: Scanner-Resultate, Screenshots, Protokolle, Notizen. Die Analyse macht daraus validierte Feststellungen.

1. **Validieren**: Bestätigen Sie, dass jedes Ergebnis real ist. Scanner melden Fehlalarme (False Positives); eine manuelle Prüfung oder ein zweites Werkzeug bestätigt das Problem.
2. **Deduplizieren und gruppieren**: Derselbe fehlende Patch auf 400 Servern ist eine Feststellung mit 400 Instanzen, nicht 400 Feststellungen.
3. **Grundursachen finden**: Viele Feststellungen haben oft eine gemeinsame Ursache, etwa einen fehlenden Patch-Prozess oder ein schwaches Server-Image. Die Behebung der Ursache schließt viele Feststellungen und verhindert neue.
4. **Risiko bewerten**: Verbinden Sie technische Schwere mit Kontext.

### Nach Risiko priorisieren

Ein Schweregradwert wie CVSS beschreibt die technischen Merkmale einer Schwachstelle. Das Risiko hängt außerdem vom **Kontext** ab:

- Ist das Asset aus dem Internet erreichbar oder isoliert?
- Welche Daten oder Funktionen enthält es?
- Gibt es einen bekannten Exploit oder aktive Ausnutzung in der Praxis?
- Verringern kompensierende Kontrollen die Wahrscheinlichkeit oder Auswirkung?
- Ist die Feststellung Teil einer **Angriffskette**, wie etwa der Pfad der Tester zum Zahlungsadministrator?

Eine als "mittel" eingestufte Feststellung auf einem aus dem Internet erreichbaren Zahlungssystem mit öffentlichem Exploit kann dringender sein als eine "kritische" Feststellung auf einem isolierten Laborserver.

### Berichte für Zielgruppen verfassen

| Zielgruppe | Bedarf | Inhalt |
|---|---|---|
| Geschäftsleitung und Vorstand | Geschäftsrisiko und Entscheidungen | Kurze Zusammenfassung, zentrale Risiken in Geschäftssprache, Trends, benötigte Entscheidungen |
| Manager und Systemverantwortliche | Was bis wann zu beheben ist | Priorisierte Feststellungen, Verantwortliche, Fristen, benötigte Ressourcen |
| Technische Teams | Wie zu reproduzieren und zu beheben ist | Nachweise, betroffene Assets, Schritte zur Reproduktion, Behebungshinweise, Kriterien für den Nachtest |

Ein guter Bericht nennt Umfang und Methode, damit Leser wissen, was nicht getestet wurde. NIST SP 800-115 behandelt die Berichterstattung als eigene Phase mit Empfehlungen zur Risikominderung, nicht nur als Liste von Problemen.

### Behebung

Jede Feststellung erhält einen **Verantwortlichen**, ein **Zieldatum** je nach Risikoniveau und einen **Status**. Übliche Praxis ist ein Service Level nach Schweregrad, zum Beispiel kritische exponierte Probleme innerhalb von Tagen und geringere Probleme innerhalb von Wochen oder Monaten gemäß Richtlinie. Nach einer Behebung wird die Feststellung **erneut getestet (Retest)**, bevor sie geschlossen wird. Metriken wie die durchschnittliche Behebungszeit (Mean Time to Remediate) und der Anteil fristgerechter Behebungen zeigen, ob der Prozess funktioniert.

### Ausnahmemanagement

Manche Feststellungen lassen sich nicht bis zum Zieldatum beheben: Altsysteme, Herstellerabhängigkeiten, geschäftliche Einschränkungen. Ein Prozess für **Ausnahmen** (oder Risikoakzeptanz) dokumentiert:

- die Feststellung und den Grund, warum sie jetzt nicht behoben werden kann;
- kompensierende Kontrollen, die das Risiko reduzieren;
- das Restrisiko und wer es akzeptiert (ein Manager mit der Befugnis, dieses Risikoniveau zu akzeptieren, nicht die Person, die die Ausnahme beantragt);
- ein **Ablaufdatum**, nach dem die Ausnahme erneut geprüft werden muss.

Ausnahmen ohne Ablaufdatum werden unbemerkt zu dauerhaftem Risiko.

### Ethische Offenlegung

Manchmal deckt ein Test eine Schwachstelle in einem **Drittanbieterprodukt** auf und nicht in der eigenen Konfiguration der Organisation. Ethische Praxis ist die **koordinierte (verantwortungsvolle) Offenlegung**: Melden Sie das Problem vertraulich an den Hersteller, geben Sie ihm angemessene Zeit zur Behebung und stimmen Sie jede öffentliche Offenlegung ab. Viele Hersteller veröffentlichen eine Richtlinie zur Offenlegung von Schwachstellen oder einen Sicherheitskontakt. Tester müssen sich zudem an die Rules of Engagement und geltendes Recht halten: Feststellungen und Daten aus Tests sind vertraulich und werden nur mit autorisierten Personen geteilt.

## So funktioniert es in der Praxis

### Überarbeitung des E-Commerce-Berichts

```text
Rohdaten: 214 Scanner- und Tester-Feststellungen
Schritt 1 validieren:    31 Fehlalarme entfernt                -> 183
Schritt 2 gruppieren:    gleiches Problem auf vielen Hosts
                         zusammengefasst                       -> 47 Feststellungen
Schritt 3 Grundursache:  29 von 47 gehen auf ein veraltetes Server-Build-Image
                         und ein fehlendes Patch-Fenster für die Web-Schicht zurück
Schritt 4 mit Kontext bewerten:
  F-01 Angriffskette: schwacher Passwort-Reset + fehlendes MFA am Admin-Portal
       -> Übernahme des Zahlungsadmins. Internet-exponiert, Zahlungsdaten. -> Kritisch, 7 Tage
  F-02 veraltetes TLS auf internem Berichtsserver, keine sensiblen Daten   -> Niedrig, 90 Tage
  ...
Grundursachen-Behebungen: neues gehärtetes Build-Image, monatliches Patch-Fenster
```

### Die Zusammenfassung für die Geschäftsleitung in vier Sätzen

"Tester konnten ein Konto eines Zahlungsadministrators aus dem Internet in weniger als einem Tag übernehmen, indem sie zwei Schwachstellen verketteten. Wir werden dies innerhalb von sieben Tagen beheben und für alle Administratorkonten phishingsicheres MFA einführen. Die meisten anderen Feststellungen stammen aus einem veralteten Server-Build, das wir in diesem Quartal ersetzen werden. Wir beantragen die Genehmigung für zwei zusätzliche Wochen Entwicklerzeit."

### Ein Ausnahmedatensatz

```text
Feststellung: F-17 nicht unterstütztes OS auf Lageretiketten-Server (Hersteller-App auf neuerem OS nicht zertifiziert)
Kompensierende Kontrollen: isoliertes VLAN, eingehend nur vom Druckwarteschlangen-Server, EDR, tägliche Protokollprüfung
Restrisiko: mittel. Akzeptiert von: VP Operations. Läuft ab: 2027-06-30 (Hersteller-Upgrade fällig)
```

### Entscheiden, ob eine Ausnahme vertretbar ist

Das Zahlungsteam kann eine geplante Codeänderung nicht bis zum festgelegten Behebungstermin abschließen, weil der Anbieter des Zahlungsgateways die Freigabe zertifizieren muss. Der Befund bleibt offen: Die betroffene Administratorfunktion ist über das Internet erreichbar und hat hohe geschäftliche Auswirkungen. Die für den Dienst verantwortliche Person schlägt eine Ausnahme vor. Die Sicherheitsanalystin dokumentiert die Abhängigkeit, die betroffene Version und die vorgeschlagenen vorübergehenden Kontrollen. Dazu gehören die Beschränkung des Administrationswegs auf einen genehmigten Verwaltungszugang und die Prüfung seiner Zugriffsprotokolle. Die befugte geschäftliche Risikoverantwortung bewertet das verbleibende Risiko und dokumentiert die Entscheidung mit einem Ablaufdatum, das an das Freigabezeitfenster des Anbieters gebunden ist. Die Analystin schließt den ursprünglichen Befund nicht allein deshalb, weil die Ausnahme genehmigt wurde. Der Datensatz unterscheidet zwischen Behebung und vorübergehender Risikoakzeptanz. Das Nachverfolgungsdatum löst eine erneute Prüfung aus, falls sich die Freigabe verzögert. Nach Installation der Codeänderung testet das Team den ursprünglichen Sachverhalt erneut und schließt den Befund erst, wenn Nachweise die Behebung der Schwachstelle bestätigen. So weist der Bericht sowohl das verbleibende Risiko als auch die bestätigte Reparatur korrekt aus.

:::predict Der Befund zum Administratorzugang des Zahlungssystems bleibt offen, weil der Anbieter die Codeänderung zertifizieren muss. Die für den Dienst verantwortliche Person schlägt vorübergehende Zugriffsbeschränkungen und eine Protokollprüfung vor. Was macht den Ausnahmedatensatz angemessen?
Grund, betroffenen Befund, kompensierende Kontrollen und Restrisiko dokumentieren. Die Akzeptanz durch eine für dieses Risiko befugte Führungskraft einholen, ein Ablaufdatum setzen und den Befund offen lassen, bis ein erneuter Test die spätere Behebung bestätigt. Die Genehmigung dokumentiert eine befristete Entscheidung, sie belegt keine Behebung. Der Bericht sollte neben dem Status die für die Ausnahme verantwortliche Person und den nächsten Prüftermin zeigen. So kann die Leitung akzeptiertes Restrisiko von bereits erneut geprüften und geschlossenen Befunden unterscheiden.
:::

:::warning Häufige Fehler
- **Rohberichte weiterleiten.** Unvalidierte, ungruppierte Feststellungen überlasten Teams und verdecken das Wesentliche.
- **Allein nach Scanner-Score priorisieren.** Der Kontext verändert das Risiko.
- **Die einfachen Punkte zuerst beheben.** Sichtbarer Fortschritt kann kritische offene Risiken verbergen.
- **Feststellungen ohne Nachtest schließen.** Eine unwirksame Behebung bleibt eine Feststellung.
- **Ausnahmen ohne Ablaufdatum oder ordnungsgemäße Freigabe.** Sie werden zu dauerhaftem, unbetreutem Risiko.
- **Eine Drittanbieter-Schwachstelle veröffentlichen, bevor der Hersteller reagieren kann.** Nutzen Sie koordinierte Offenlegung.
:::

:::exam-lens Prüfungsschwerpunkt
- Beschreiben, wie Testergebnisse validiert, gruppiert, auf Grundursachen untersucht und priorisiert werden.
- Feststellungen und Zusammenfassungen passend für Geschäftsleitung, Manager und technisches Personal verfassen.
- Behebungsverfolgung, Nachtests und Service Levels erklären.
- Ausnahmemanagement beschreiben: kompensierende Kontrollen, verantwortliche Freigabe und Ablaufdatum.
- Ethische, koordinierte Offenlegung von Schwachstellen in Drittanbieterprodukten erklären.
:::

## Zusammenfassung

- Validieren und gruppieren Sie Rohergebnisse vor der Berichterstattung.
- Priorisieren Sie nach Risiko: Schweregrad plus Exposition, Daten, Ausnutzbarkeit und Angriffsketten.
- Passen Sie Berichte an Geschäftsleitung, Systemverantwortliche und technische Teams an.
- Weisen Sie Verantwortliche und Fristen zu, testen Sie Behebungen nach und verfolgen Sie die Behebungszeit.
- Ausnahmen erfordern kompensierende Kontrollen, eine verantwortliche Freigabe und ein Ablaufdatum.
- Melden Sie Schwachstellen in Drittanbieterprodukten über koordinierte Offenlegung.
