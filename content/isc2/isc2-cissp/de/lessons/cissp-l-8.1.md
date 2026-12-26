---
id: cissp-l-8.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.1
lang: de
title: Sicherheit in den Software Development Life Cycle integrieren
summary: Sicherheit in jede SDLC-Phase und Methodik (Wasserfall, Spiral, Agil, DevOps und DevSecOps) einbauen, mithilfe von Reifegradmodellen
  wie CMMI und OWASP SAMM, dem NIST SSDF sowie sicherem Betrieb, Change Management und integrierten Produktteams.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/218/final
  title: SP 800-218, Secure Software Development Framework (SSDF) (NIST)
  checked: 2026-11-25
  expect:
  - secure software development framework
- url: https://owasp.org/www-project-samm/
  title: Software Assurance Maturity Model (OWASP SAMM)
  checked: 2026-11-25
  expect:
  - samm
- url: https://csrc.nist.gov/glossary/term/devsecops
  title: DevSecOps (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - devsecops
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
Ein Fintech-Unternehmen liefert jede Woche neue Funktionen über eine automatisierte Pipeline aus. Die Sicherheit ist ein separates Team, das zweimal im Jahr einen Penetrationstest durchführt. Der letzte Test fand eine Autorisierungslücke, durch die jeder angemeldete Kunde die Kontoauszüge anderer Kunden einsehen konnte. Sie befand sich seit fünf Monaten in der Produktion, eingeführt in einem Sprint, in dem das Team eine Neugestaltung überstürzt hat. CTO und CISO sind sich einig, dass halbjährliche Tests mit wöchentlichen Releases nicht mithalten können. Sie beschließen, Sicherheit direkt in den Entwicklungslebenszyklus einzubauen, ihren Reifegrad zu messen und jedem Produktteam die Fähigkeiten und Werkzeuge zu geben, Probleme vor der Veröffentlichung zu erkennen.
:::

## Was Sie wissen müssen

### Warum Sicherheit in den SDLC integrieren

Fehler in den Anforderungen und im Design zu beheben kostet weitaus weniger als in der Produktion. Sicherheit, die erst am Ende hinzugefügt wird, wird zu einem Gate, das Releases verlangsamt und Probleme zu spät findet. Integration bedeutet, dass jede Phase Sicherheitsaktivitäten enthält, die von den Menschen verantwortet werden, die die Arbeit erledigen, mit Sicherheitsspezialisten als Coaches und Prüfern.

### Sicherheitsaktivitäten nach Phase

| Phase | Sicherheitsaktivitäten |
|---|---|
| Anforderungen (Requirements) | Sicherheits- und Datenschutzanforderungen, Missbrauchsfälle (Abuse Cases), Compliance-Vorgaben, Datenklassifizierung |
| Design | Threat Modeling, Prinzipien für sicheres Design, Sicherheitsarchitektur-Review |
| Implementierung | Richtlinien für sichere Programmierung, Peer Review, statische Analyse, Abhängigkeitsprüfung, Secrets Management |
| Testen | Sicherheitstestfälle, dynamisches Testen, Fuzzing, Penetrationstests für Änderungen mit hohem Risiko |
| Bereitstellung (Deployment) | Gehärtete Konfiguration, signierte Artefakte, sicherer Release-Prozess |
| Betrieb und Wartung | Überwachung, Schwachstellenreaktion, Patchen von Komponenten, Vorfallsbehandlung |
| Außerbetriebnahme (Disposal) | Datenaufbewahrung und Löschung, Stilllegung von Diensten und Schlüsseln |

### Entwicklungsmethodiken

- **Wasserfall (Waterfall)**: sequenzielle Phasen, die jeweils vor der nächsten abgeschlossen werden. Sicherheit passt natürlich an Phasen-Gates, aber die späte Entdeckung von Fehlern ist kostspielig.
- **Spiralmodell (Spiral)**: iterative Zyklen mit expliziter **Risikoanalyse** in jeder Schleife. Sicherheitsrisiken können in jeder Iteration überprüft werden.
- **Agil** (zum Beispiel Scrum): kurze Iterationen und kontinuierliches Feedback. Sicherheit funktioniert über Security Stories, Akzeptanzkriterien, eine sicherheitsbewusste Definition of Done und Security Champions in jedem Team.
- **DevOps**: Entwicklung und Betrieb arbeiten mit Automatisierung und Continuous Delivery zusammen.
- **DevSecOps**: DevOps mit Sicherheit, die durchgehend in die Pipeline integriert und automatisiert ist: automatisierte Tests, Richtlinienprüfungen und schnelles Feedback an Entwickler.

Prototyping und Rapid Application Development existieren ebenfalls; das Prinzip bleibt gleich: Je schneller der Zyklus, desto mehr muss Sicherheit automatisiert und in die Routine des Teams eingebaut sein.

### Reifegradmodelle

Reifegradmodelle helfen einer Organisation einzuschätzen, wo sie steht, und Verbesserungen zu planen.

- **CMMI (Capability Maturity Model Integration)** beschreibt fünf Stufen: Initial (ad hoc), Managed, Defined, Quantitatively Managed und Optimizing.
- **OWASP SAMM (Software Assurance Maturity Model)** ist ein offenes Modell für Softwaresicherheit. Es gliedert Praktiken in Geschäftsfunktionen wie Governance, Design, Implementierung, Verifizierung und Betrieb, jeweils mit Reifegradstufen, sodass Teams Schritt für Schritt messen und sich verbessern können.
- **BSIMM** beschreibt beobachtete Praktiken in vielen Organisationen und dient dem Vergleich.

### Das NIST Secure Software Development Framework

NIST SP 800-218, das **SSDF**, gruppiert sichere Entwicklungspraktiken in vier Bereiche: Organisation vorbereiten, Software schützen, gut gesicherte Software produzieren und auf Schwachstellen reagieren. Es ist ergebnisorientiert, lässt sich also auf jede Methodik anwenden, und wird häufig genutzt, um Erwartungen an Softwarelieferanten zu beschreiben.

### Betrieb, Wartung und Change Management

Softwaresicherheit geht nach der Veröffentlichung weiter. Änderungen am Produktionscode durchlaufen das **Change Management**: geprüft, getestet und genehmigt, mit der Möglichkeit zum Rollback. Schwachstellen, die nach der Veröffentlichung durch Tests, Kunden oder Forscher gemeldet werden, werden über einen definierten Schwachstellen-Reaktionsprozess triagiert und behoben. Zur Wartung gehört die Aktualisierung von Drittanbieterkomponenten, was selbst dann Änderungen erfordern kann, wenn sich der Anwendungscode nicht ändert.

### Integrierte Produktteams

Ein **integriertes Produktteam (IPT)** vereint die für ein Produkt erforderlichen Disziplinen wie Entwicklung, Test, Betrieb, Sicherheit, Produktverantwortliche und manchmal Recht in einem Team mit gemeinsamen Zielen. Sicherheit als Teammitglied statt als externes Gate erkennt Probleme früher und verbreitet Wissen. Viele Organisationen setzen **Security Champions** ein: Entwickler mit zusätzlicher Sicherheitsschulung, die als erste Anlaufstelle in ihrem Team dienen.

### Sicherheitsanforderungen und Akzeptanzkriterien

Sicherheitsarbeit lässt sich am einfachsten steuern, wenn sie am selben Ort wie die übrige Arbeit festgehalten wird. Eine User Story für eine Passwort-Zurücksetzen-Funktion kann Akzeptanzkriterien enthalten wie "der Reset-Link läuft nach 30 Minuten ab", "der Link funktioniert nur einmal" und "die Antwort verrät nicht, ob die E-Mail-Adresse existiert". Tester können jedes Kriterium prüfen, und der Product Owner kann die Story nicht als erledigt markieren, solange eines fehlschlägt. Missbrauchsfälle (Abuse Cases), aus Sicht des Angreifers geschrieben ("als Angreifer fordere ich Resets für viele Konten an, um gültige E-Mail-Adressen zu finden"), helfen Teams, an die Kontrollen zu denken, bevor der Code existiert. Anforderungen, die zu Tests nachverfolgt werden, liefern Auditoren zudem eine saubere Spur vom Risiko über die Kontrolle bis zum Nachweis.

## So funktioniert es in der Praxis

### Der Integrationsplan des Fintechs

```text
Anforderungen: jede User Story mit Kundendaten hat Autorisierungs-Akzeptanzkriterien
               ("Benutzer sieht nur eigene Kontoauszüge")
Design:        Threat Model für jede neue Funktion, die Datenflüsse ändert;
               30-minütige Sitzung mit dem Security Champion
Code:          Richtlinie für sichere Programmierung; Peer Review Pflicht; SAST und
               Abhängigkeitsscan bei jedem Pull Request; Secrets-Scan blockiert Commits mit Schlüsseln
Test:          automatisierte Autorisierungstests (Benutzer A kann Daten von Benutzer B nicht lesen);
               nächtlicher DAST auf Staging
Release:       signierte Build-Artefakte; Pipeline blockiert kritische Befunde ohne Genehmigung
Betrieb:       Laufzeitüberwachung; SLA für Schwachstellenreaktion; Bug-Bounty-Programm
Messung:       jährliche SAMM-Selbstbewertung; Ziel eine Stufe höher bei Verifizierung
```

### Wo die ursprüngliche Lücke entdeckt worden wäre

Die Autorisierungslücke wäre an den Autorisierungs-Akzeptanzkriterien, den automatisierten benutzerübergreifenden Tests und wahrscheinlich am Threat Model für die Neugestaltung gescheitert. Drei unabhängige Prüfungen, alle vor der Veröffentlichung.

:::predict Die Veröffentlichung des Fintech-Produkts liegt im Zeitplan, aber für einen vorgeschriebenen Test der Kontoberechtigungen ist kein Ergebnis dokumentiert. Sollte die Veröffentlichung freigegeben werden?
Nein. Das Team sollte die Sicherheitsfreigabe zurückstellen, den festgelegten Test mit dem Freigabekandidaten ausführen und das Ergebnis dokumentieren. Schlägt der Test fehl, ist der Fehler zu beheben und erneut zu testen. Kann der Test nicht abgeschlossen werden, muss die zuständige Risikoverantwortung die Lücke bewerten und vor der Veröffentlichung eine genehmigte Entscheidung dokumentieren.
:::
```oca-lab
{
  "id": "cissp-8-1-sdlc-gate",
  "type": "branch",
  "title": "Eine Lücke im SDLC-Freigabeprozess beheben",
  "start": "requirement",
  "nodes": {
    "requirement": {
      "prompt": "Ein Fintech-Team entwickelt den Zugriff auf Kundenkonten. Laut Anforderung dürfen Nutzende nur ihre eigenen Konten sehen. Was sollte die Entwurfsprüfung verlangen?",
      "choices": [
        {
          "label": "Autorisierung auf dem Server und einen Abnahmetest für kontoübergreifenden Zugriff festlegen",
          "verdict": "best",
          "outcome": "Der Entwurf enthält eine prüfbare Maßnahme, die an die genannte Anforderung gebunden ist.",
          "explain": "Eine Einschränkung der Benutzeroberfläche allein belegt nicht, dass der Dienst Zugriffsentscheidungen durchsetzt.",
          "next": "release"
        },
        {
          "label": "Andere Kontoverknüpfungen in der Oberfläche ausblenden",
          "verdict": "avoid",
          "outcome": "Die Sicherheitsanforderung wird nicht nachweislich serverseitig durchgesetzt.",
          "explain": "Der Server muss jede Anfrage zu einem Konto autorisieren."
        }
      ]
    },
    "release": {
      "prompt": "Der Freigabekandidat ist bereit, aber der Beleg zum Test für kontoübergreifenden Zugriff fehlt. Was sollte die freigabeverantwortliche Person tun?",
      "choices": [
        {
          "label": "Den Test ausführen und das Ergebnis dokumentieren, bevor die Sicherheitsfreigabe entschieden wird",
          "verdict": "best",
          "outcome": "Die Freigabeentscheidung stützt sich auf Belege zum tatsächlichen Kandidaten.",
          "explain": "Abnahmekriterien brauchen dokumentierte Ergebnisse mit Bezug zur Freigabeversion."
        },
        {
          "label": "Das fehlende Ergebnis als bestanden werten, weil die Codeprüfung keine Probleme ergab",
          "verdict": "avoid",
          "outcome": "Eine vorgeschriebene Abnahmebedingung ist weiterhin ungeprüft.",
          "explain": "Die Codeprüfung ersetzt nicht den vorgeschriebenen Testbeleg."
        }
      ]
    }
  }
}
```

Sicherheitsarbeit im SDLC ist besonders wirksam, wenn das Ergebnis einer Phase als Eingabe für die nächste dient. Eine Anforderung, nach der Kundinnen und Kunden nur ihre eigenen Datensätze sehen dürfen, sollte zu einer Entwurfsentscheidung, einer serverseitigen Autorisierung und einem Testfall führen. Das Team sollte für jede Sicherheitsanforderung eine verantwortliche Person benennen und vor Beginn der Umsetzung festlegen, welche Belege zur Abnahme nötig sind. Bei der Entwurfsprüfung können Vertrauensgrenzen, Datenflüsse und Fehlerverhalten untersucht werden, solange Änderungen noch wenig kosten. Während der Entwicklung decken Codeprüfungen und automatisierte Kontrollen Abweichungen vom vereinbarten Entwurf auf. Vor der Veröffentlichung prüft die Produktverantwortung offene Befunde und bestätigt, dass jedes verbleibende Risiko korrekt genehmigt ist. Nach der Bereitstellung können Überwachung und Vorfallberichte Annahmen sichtbar machen, die angepasst werden müssen. Ein Reifegradmodell kann einem Programm helfen, Prozesslücken zu finden. Ein Reifegradwert beweist jedoch nicht, dass eine bestimmte Veröffentlichung sicher ist. Freigabebelege müssen dem tatsächlichen Produkt, der Version und den Betriebsbedingungen zugeordnet bleiben.

:::warning Häufige Fehler
- **Sicherheit erst am Ende testen.** Späte Befunde sind teuer und verzögern Releases.
- **Agil einführen, ohne Sicherheit anzupassen.** Sicherheit muss durch Stories, Kriterien und Automatisierung zu Sprints passen.
- **DevSecOps als Tool-Kauf behandeln.** Es ist eine Arbeitsweise, unterstützt durch Werkzeuge.
- **Reifegrad einmal messen und das Ergebnis abheften.** Nutzen Sie Modelle, um Verbesserungen zu planen und zu verfolgen.
- **Arbeit nach der Veröffentlichung vergessen.** Schwachstellenreaktion und Komponenten-Updates gehören zum SDLC.
- **Sicherheit nur als externes Gate.** Integrierte Teams und Champions erkennen Probleme früher.
:::

:::exam-lens Prüfungsschwerpunkt
- Sicherheitsaktivitäten jeder SDLC-Phase zuordnen.
- Wasserfall, Spiralmodell, Agil, DevOps und DevSecOps aus Sicherheitssicht vergleichen.
- CMMI-Stufen, OWASP SAMM und den Zweck von Reifegradmodellen beschreiben.
- Die Praxisbereiche des NIST SSDF beschreiben.
- Die Rolle von Change Management und integrierten Produktteams bei der sicheren Entwicklung erklären.
:::

## Zusammenfassung

- Sicherheit ist am günstigsten und wirksamsten, wenn sie in jede SDLC-Phase eingebaut wird.
- Wasserfall nutzt Phasen-Gates; das Spiralmodell analysiert Risiken in jeder Schleife; Agil und DevSecOps automatisieren und integrieren.
- CMMI, SAMM und BSIMM helfen, den Reifegrad zu messen und zu verbessern.
- Das NIST SSDF gruppiert Praktiken in Vorbereiten, Schützen, Produzieren und Reagieren.
- Change Management und Schwachstellenreaktion setzen Sicherheit nach der Veröffentlichung fort.
- Integrierte Produktteams und Security Champions machen Sicherheit zum Teil der täglichen Arbeit.
