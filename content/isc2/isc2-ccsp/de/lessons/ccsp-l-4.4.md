---
id: ccsp-l-4.4
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-4.4
lang: de
title: Cloud-Software-Absicherung und -Validierung
summary: 'So testen Sie Cloud-Software auf Sicherheit: funktionale und nicht-funktionale Tests in CI/CD, Sicherheitstestmethoden (Black Box, White
  Box, SAST, DAST, IAST, SCA), Qualitätssicherung und Missbrauchsfalltests.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/218/final
  title: NIST SP 800-218, SSDF
  checked: 2026-11-24
  expect:
  - secure software development framework
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: NIST SP 800-115, Technical Guide to Information Security Testing and Assessment
  checked: 2026-11-24
  expect:
  - security testing
- url: https://owasp.org/www-project-application-security-verification-standard/
  title: OWASP ASVS
  checked: 2026-11-24
  expect:
  - asvs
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
Ein E-Commerce-Unternehmen stellt 30-mal täglich Änderungen in der Produktion bereit. Der letzte Penetrationstest vor sechs Monaten deckte eine Injection-Schwachstelle auf, die bereits wochenlang produktiv war, und bei einem Wettbewerber wurde eine verwundbare Open-Source-Bibliothek ausgenutzt. Der CTO möchte Sicherheitstests, die mit Continuous Delivery Schritt halten, ohne jedes Release zu blockieren. Der Cloud-Sicherheitsmanager muss das Testkonzept entwerfen.
:::

## Was Sie wissen müssen

### Funktionale und nicht-funktionale Tests

- **Funktionale Tests** prüfen, was die Software tut (Funktionen, Geschäftsregeln), einschließlich **Sicherheitsfunktionen** wie Anmeldung, Autorisierung und Eingabevalidierung.
- **Nicht-funktionale Tests** prüfen Qualitätsmerkmale: Leistung, Skalierbarkeit, Verfügbarkeit, Resilienz und Sicherheitseigenschaften.
- In **CI/CD** laufen bei jeder Änderung automatisierte Tests: Unit-, Integrations-, Vertrags- und End-to-End-Tests sowie Sicherheitsscans, wobei die Ergebnisse entscheiden, ob die Pipeline weiterläuft.

### Sicherheitstestmethoden

| Methode | Funktionsweise | Stärken | Grenzen |
|---|---|---|---|
| Black Box | Tester hat keine Kenntnis der Interna, testet von außen | Realistische Angreifersicht | Übersieht versteckte Pfade |
| White Box | Tester hat vollen Zugriff auf Code und Design | Gründliche Abdeckung | Erfordert Fachwissen und Zeit |
| Gray Box | Teilweise Kenntnis | Ausgewogenes Verhältnis | Hängt vom Umfang ab |
| SAST (statisch) | Analysiert Quellcode oder Binärdateien ohne Ausführung | Frühzeitig, findet Codemuster wie Injection | Fehlalarme, kein Laufzeitkontext |
| DAST (dynamisch) | Testet die laufende Anwendung von außen | Findet Laufzeit- und Konfigurationsprobleme | Benötigt eine laufende Umgebung, später im Zyklus |
| IAST (interaktiv) | Agenten in der laufenden App beobachten das Verhalten während Tests | Präzise Befunde mit Codeposition | Sprach- und Agentenunterstützung |
| SCA (Software Composition Analysis) | Inventarisiert Open-Source-Komponenten und findet bekannte Schwachstellen sowie Lizenzprobleme | Erkennt verwundbare Bibliotheken | Nur bekannte Probleme |
| Penetrationstest | Erfahrene Tester versuchen, das System auszunutzen | Findet komplexe Angriffsketten | Periodisch, kostspielig |

NIST SP 800-115 beschreibt die Planung und Durchführung von Sicherheitstests und -bewertungen.

### Qualitätssicherung

QA stellt sicher, dass Software die Anforderungen erfüllt, einschließlich Sicherheitsanforderungen: Testpläne, Abdeckungsziele, Fehlerverfolgung und Freigabekriterien. Sicherheitsfehler werden wie andere Fehler mit Behebungsfristen nach Schweregrad verfolgt.

### Missbrauchsfalltests

**Missbrauchsfälle** (Abuse Cases bzw. Misuse Cases) beschreiben, wie ein Angreifer oder ein unachtsamer Benutzer eine Funktion missbrauchen könnte: „ein Benutzer ändert den Preisparameter in der Checkout-Anfrage“, „ein Angreifer spielt einen Gutscheincode erneut ab“, „ein Bot erstellt tausende Konten“. Tests auf Basis von Missbrauchsfällen prüfen, ob das System diesen widersteht. Sie ergänzen Anwendungsfälle und werden aus Bedrohungsmodellen abgeleitet.

### Cloud-Konfiguration und Infrastruktur testen

Anwendungstests allein reichen in der Cloud nicht aus; auch die Infrastruktur, auf der die Anwendung läuft, muss getestet werden:

- **IaC-Scanning** von Vorlagen vor der Bereitstellung findet öffentlichen Speicher, offene Sicherheitsgruppen, fehlende Verschlüsselung und Wildcard-Berechtigungen.
- **Policy-as-Code** in der Pipeline erzwingt Organisationsregeln (zulässige Regionen, erforderliche Tags, freigegebene Images).
- **Posture Management** scannt die laufende Umgebung auf Abweichungen (Drift) von der beabsichtigten Konfiguration.
- **Container-Image-Scanning** findet verwundbare Pakete und Fehlkonfigurationen, bevor Images Registries für die Produktion erreichen.
- **Erkennung von Geheimnissen** in Repositories, Images und Build-Logs.

Behandeln Sie Befunde dieser Werkzeuge wie Anwendungsfehler, mit Behebungsfristen nach Schweregrad und festen Verantwortlichen.

### Sicher in der Produktion testen

Manche Probleme treten erst in der Produktion auf: reale Datenverkehrsmuster, reale Integrationen und reale Datenmengen. Zu sicheren Praktiken gehören Canary-Releases mit Überwachung von Fehler- und Sicherheitssignalen, Bug-Bounty-Programme für öffentlich erreichbare Systeme, kontinuierliche Scans der externen Angriffsfläche sowie Laufzeitschutz, der Ausnutzungsversuche erkennt. Tests in der Produktion müssen vereinbarte Grenzen einhalten und dürfen niemals echte Kundenkonten ohne Einwilligung verwenden.

### Nachweise für Prüfer

Bewahren Sie Testnachweise automatisch auf: Pipeline-Protokolle mit Scan-Ergebnissen pro Release, Penetrationstestberichte mit Behebungsnachweisen sowie Dashboards offener Befunde nach Schweregrad und Alter. Diese Nachweise helfen auch dabei, Sicherheitsfragebögen von Kunden schnell zu beantworten.

## So funktioniert es in der Praxis

Das Testkonzept des Managers:

1. **Bei jedem Commit**: SAST mit Regeln, die auf die Programmiersprachen des Unternehmens abgestimmt sind; SCA, das Bibliotheken mit kritischen bekannten Schwachstellen blockiert; Secret Scanning; IaC-Prüfungen.
2. **Bei jedem Merge in main**: Unit- und Integrationstests einschließlich Tests von Sicherheitsfunktionen (Autorisierungstests, generiert aus einer Rollenmatrix).
3. **Nächtlich im Staging**: DAST gegen die bereitgestellte Anwendung mit authentifizierten Scans; IAST-Agenten im Staging während der Integrationstestläufe.
4. **Missbrauchsfall-Suite**: 40 Missbrauchsfälle aus dem Bedrohungsmodell, automatisiert als API-Tests (Preismanipulation, Gutschein-Replay, Kontoenumeration, Massenerstellung von Konten).
5. **Vierteljährlich**: Gray-Box-Penetrationstests mit Fokus auf neue Funktionen und risikoreiche Abläufe; jährlicher Volltest.
6. **Gates**: Kritische Befunde blockieren die Bereitstellung; hohe Befunde müssen innerhalb von 7 Tagen behoben werden; Ausnahmen werden vom Sicherheitsmanager mit Ablaufdatum genehmigt.

Ein Missbrauchsfalltest:

```python
def test_checkout_rejects_client_side_price():
    cart = create_cart(user, items=[{"sku": "TV-55", "qty": 1}])
    payload = {"cart_id": cart.id, "items": [{"sku": "TV-55", "qty": 1, "price": 1.00}]}
    resp = client.post("/checkout", json=payload, headers=auth(user))
    assert resp.status_code == 200
    order = get_order(resp.json()["order_id"])
    assert order.total == catalog_price("TV-55")   # server ignores client-supplied price
```

Innerhalb von drei Monaten sinkt die mittlere Zeit von der Bekanntgabe einer verwundbaren Bibliothek bis zur behobenen Bereitstellung von 40 Tagen auf 4 Tage.

### Feinabstimmung und Zuständigkeit

Automatisierte Werkzeuge erzeugen Rauschen. Benennen Sie Verantwortliche, die Regeln feinabstimmen, bestätigte Fehlalarme mit Begründung unterdrücken und Trends auswerten. Entwickler vertrauen präzisen Werkzeugen; ungenaue werden umgangen.

:::predict Die für den Dienst verantwortliche Person stellt fest, dass ein gemeinsam genutztes Administratorkonto eine Änderung in der Produktionsumgebung vorgenommen hat. Im Ticket ist keine Einzelperson genannt und das Protokoll wird nur sieben Tage aufbewahrt. Welche Kontrollentscheidung ist als Nächstes erforderlich?
Die verantwortliche Person sollte für die routinemäßige Administration individuelle, eindeutig zuordenbare Identitäten verlangen und den Änderungsnachweis im zentralen Auditsystem während der genehmigten Aufbewahrungsfrist sichern. Mit dem aktuellen Nachweis lässt sich die Aktion weder zuverlässig einer Person zuordnen noch später prüfen. Gleichen Sie zuerst das Änderungsfenster, den Bereitstellungsdatensatz und verfügbare Anbieterprotokolle ab, um festzustellen, was geändert wurde und ob die Änderung genehmigt war. Entfernen Sie anschließend den gemeinsam genutzten Routinezugriff, legen Sie einen überwachten Notfallzugang fest und stellen Sie sicher, dass das Protokoll handelnde Person, Zeitpunkt, Ziel, Aktion und Ergebnis erfasst. Prüfen Sie gemeinsam mit den für die Untersuchung von Vorfällen zuständigen Personen, ob sich die Daten abrufen lassen. Stellen Sie sicher, dass der Speicher vor denselben Administratoren geschützt ist, deren Aktivitäten dort protokolliert werden. Behaupten Sie keine Zuordnung, die über die verfügbaren Nachweise hinausgeht. Dokumentieren Sie die Lücke bei der Aufbewahrung und die für ihre Behebung verantwortliche Person.
:::

:::warning Häufige Fehler
- **Nur jährliche Penetrationstests.** Schwachstellen bleiben monatelang bestehen. Ergänzen Sie kontinuierliche automatisierte Tests.
- **Nur SAST.** Es übersieht Laufzeit- und Konfigurationsprobleme. Kombinieren Sie SAST, DAST, IAST und SCA.
- **Open-Source-Komponenten ignorieren.** Bekannte Schwachstellen in Bibliotheken sind ein häufiger Angriffsweg. Nutzen Sie SCA.
- **Nur den Gutfall testen.** Angreifer tun das Unerwartete. Ergänzen Sie Missbrauchsfälle.
- **Gates, die bei jedem niedrigen Befund blockieren.** Teams umgehen sie. Setzen Sie Gates nach Schweregrad und Behebungs-SLAs.
- **Keine Feinabstimmung.** Fehlalarme untergraben das Vertrauen. Stimmen Sie Regeln ab und verfolgen Sie Trends.

- **Die Anwendung testen, aber nicht die Infrastruktur.** Fehlkonfigurierter Speicher und Berechtigungen umgehen sicheren Code. Scannen Sie auch Vorlagen und laufende Umgebungen.
:::

:::exam-lens Prüfungsschwerpunkt
- Kombinieren Sie funktionale und nicht-funktionale Tests in CI/CD.
- Vergleichen Sie Black Box, White Box, SAST, DAST, IAST, SCA und Penetrationstests.
- Wenden Sie QA-Praktiken und Behebungsfristen nach Schweregrad auf Sicherheitsfehler an.
- Nutzen Sie Missbrauchsfalltests, die aus Bedrohungsmodellen abgeleitet sind.
:::

## Zusammenfassung

- Testen Sie Sicherheitsfunktionen und Qualitätsmerkmale kontinuierlich in der Pipeline.
- Jede Testmethode findet unterschiedliche Probleme; kombinieren Sie sie.
- SCA adressiert das große Risiko verwundbarer Abhängigkeiten.
- Missbrauchsfälle prüfen, wie Funktionen missbraucht werden können.
- Stimmen Sie Werkzeuge ab und knüpfen Sie Freigaben an aussagekräftige Schweregrade.
- Testen Sie sowohl Infrastruktur und Konfiguration als auch Code und bewahren Sie Nachweise automatisch auf.
- Kombinieren Sie Canary-Überwachung, Bug Bounties und externe Scans für die Produktion.
- Verfolgen Sie Befunde nach Schweregrad und Alter.
