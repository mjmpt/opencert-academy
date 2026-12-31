---
id: cism-l-1.b2b
exam: cism
lang: de
title: Architektur bei Übernahme und Übergang steuern
summary: Nutzen Sie Architekturentscheidungen, um geerbte Risiken, Zielgrenzen und Übergangsbedingungen sichtbar zu machen.
---

## Behandeln Sie die Übernahme als Architekturänderung

Eine Übernahme verändert Geschäftsgrenzen, Technik, Personal, Lieferanten, Informationen und Befugnisse. Die Architekturfrage betrifft nicht nur Netzverbindung. Führungskräfte müssen wissen, welche Fähigkeiten zusammengeführt werden, welche Services getrennt bleiben und wie Risiken während des Übergangs gesteuert werden.

Die Logistikunternehmen nutzen unterschiedliche Identitätsmodelle. Eine schnelle Zusammenführung könnte gemeinsame Konten, doppelte Rechte oder Lücken beim Entzug schaffen. Beide Firmen können von demselben Spediteur oder Cloudanbieter abhängen, ohne dies zu wissen. Wiederherstellungsannahmen können sich unterscheiden. Vor Zielentscheidung braucht der Übergangsplan ein aktuelles Bild beider Umgebungen.

Bestimmen Sie Architekturverantwortliche aus beiden Organisationen und einen Sponsor, der gemeinsame Entscheidungen löst. Beziehen Sie Geschäftsprozesse, Security, Identitätsbetrieb, Infrastruktur, Recht, Beschaffung und Kontinuität ein. Jede Rolle bringt Informationen ein, die ein reiner Netzwerkentwurf übersieht.

## Erstellen Sie einen belegten Istzustand

Erfassen Sie kritische Geschäftsfähigkeiten und unterstützende Systeme. Bestimmen Sie Identitäten, Datenspeicher, Schnittstellen, Lieferanten, Standorte und Wiederherstellungsabhängigkeiten. Dokumentieren Sie Serviceeigentümer und geltende Pflichten. Ist Inventar unvollständig, nennen Sie Lücken und priorisieren Entdeckung kritischer Services.

Nutzen Sie Diagramme auf verschiedenen Ebenen. Eine Übersicht für Führungskräfte zeigt Fähigkeiten und Hauptabhängigkeiten. Eine Architekturansicht zeigt Identität, Datenfluss und Vertrauensgrenzen. Eine Betriebsansicht zeigt Schnittstellen und Wiederherstellungsfolge. Jede Ansicht nennt Umfang, Datum und Eigentümer. Vermeiden Sie polierte Diagramme, die bekannte Unsicherheit verschweigen.

Verfolgen Sie für die Logistikunternehmen eine Sendung von Auftragseingang bis Lager, Übergabe an Spediteur, Abrechnung und Kundenmeldung. Notieren Sie Identitätsänderung, Datenkopien und Systeme, deren Ausfall Prozess stoppt. So zeigt sich, welche Integration zuerst erfolgen sollte und was bis zu fertigen Kontrollen getrennt bleibt.

| Istzustandsfrage | Übergangsbeleg |
| --- | --- |
| Welche Identität ist für Beschäftigte maßgeblich? | Quellenakten, Kontenliste und Entzugsergebnisse |
| Welcher Service hängt von welchem Anbieter ab? | Vertragskarte und Servicearchitektur |
| Wo werden Sendungsdaten kopiert oder aufbewahrt? | Datenfluss und Speicherinventar |
| Welche Wiederherstellungswege sind gemeinsam? | Abhängigkeitskarte und Übungsakte |
| Wer verantwortet Ausnahmen? | Entscheidungsrechte und aktuelles Risikoregister |

## Definieren Sie Ziel- und Übergangszustände

Zielarchitektur beschreibt den gewünschten Endzustand. Übergangsarchitekturen beschreiben Zwischenstufen. Das Ziel könnte einen gemeinsamen Identitätsdienst mit kontrollierter Föderation nutzen. Vorübergehend bleiben lokale Konten, getrennte Mandantengrenzen oder Datenkopien vielleicht nötig. Jeder Übergang braucht Schutz und Endbedingung.

Ein Ziel rechtfertigt nicht, vorübergehendes Risiko zu ignorieren. Eine sechsmonatige Migration lässt womöglich alte Konten aktiv. Legen Sie Zugriffsprüfung, Ausnahmefreigabe, Logkorrelation und Eskalation fest. Nennen Sie Ende des Zwischenzustands und Person, die Verlängerung genehmigen darf.

Vergleichen Sie Übergangsoptionen. Schnelle Verbindung schafft Geschäftswert, kann aber Angriffswege erweitern. Gestaffelte Verbindung begrenzt Exposition, erfordert jedoch doppelte Arbeit. Vorübergehende Trennung kann Kontrolle sichern und Datenaustausch verlangsamen. Legen Sie Servicewirkung, Kosten, Risiko und Umkehrbarkeit dem Sponsor vor.

## Steuern Sie Identität und Zugriff während der Integration

Identitätsmigration ist Geschäfts- und Sicherheitsentscheidung. Legen Sie fest, wie Personen zwischen Unternehmen zugeordnet, Rollen abgeglichen und Konten entfernt werden. Führen Sie Konten nicht allein wegen ähnlicher Namen oder E-Mailadressen zusammen. Klären Sie Eigentum und Befugnis zuerst.

Führen Sie Zugriff stufenweise ein. Beginnen Sie mit begrenzter Gruppe und definierten Services. Bestätigen Sie Authentisierung, Berechtigung, Protokollierung und Wiederherstellung. Testen Sie Eintritt, Rollenwechsel und Austritt in beiden Unternehmen. Halten Sie Rückfall bereit, falls Integration Zugriffsfehler oder Ausfälle erzeugt.

Altkonten brauchen benannte Eigentümer und Prüftermine. Privilegierter Zugriff wird getrennt behandelt. Externe Beschäftigte und Lieferanten können in beiden Umgebungen Konten haben. Stimmen Sie Vertragsende und Entzugsverantwortung ab.

## Steuern Sie Anbieter- und Resilienzabhängigkeiten

Übernahmen schaffen möglicherweise verborgene Lieferantenkonzentration. Beide Firmen nutzen vielleicht denselben Hosting- oder Identitätsanbieter unter verschiedenen Verträgen. Ein Ausfall könnte das kombinierte Geschäft stärker treffen als bisher angenommen. Erfassen Sie kritische Anbieter, Unterauftragnehmer, Supportwege und Wiederherstellungsannahmen.

Vertragsbedingungen können sich widersprechen. Eine Vereinbarung verlangt einen Meldeweg, eine andere abweichende Belege. Beschaffung und Recht müssen Änderungen prüfen. Geschäftsverantwortliche entscheiden, ob Servicebedingungen die Zielarchitektur unterstützen. Security berät zu Risiko und Schutz.

Testen Sie Wiederherstellung des kombinierten Services. Eine Ersatzumgebung hängt womöglich vom zu migrierenden Identitätsdienst ab. Ein Spediteur akzeptiert vielleicht nur Adressen aus alter Umgebung. Üben Sie typische Transaktionen und Übergaben, bevor der alte Weg stillgelegt wird.

## Dokumentieren Sie Entscheidungen und Auslöser

Architekturentscheidungen nennen Kontext, Optionen, Einschränkungen, Folgen, Eigentümer und Freigabe. Verknüpfen Sie sie mit Risikobewertungen und Investitionsplänen. Weicht ein Team vom Ziel ab, dokumentieren Sie Grund und Prüfzeitpunkt. Eine undokumentierte Ausnahme wird leicht dauerhafte Architektur.

Legen Sie Auslöser für Neubewertung fest: neuer Lieferant, veränderter Datenfluss, Zugriffsvorfall, verzögerte Migration, neue Rechtsanforderung oder fehlgeschlagener Wiederherstellungstest. Leiten Sie Signale an handlungsfähige Eigentümer. Halten Sie Architektur und Inventar während des Übergangs aktuell.

## Wenden Sie die Prüfungsperspektive an

Verändern Übernahmen die Unternehmensarchitektur, erfassen Sie Fähigkeiten und Abhängigkeiten vor Auswahl der Integration. Definieren Sie Ziel- und Übergangszustände mit Fokus auf Identität, Daten, Lieferanten und Wiederherstellung. Weisen Sie Eigentümer zu und steuern Sie vorübergehende Exposition mit Schutz und Endbedingungen.

Die starke Antwort verbindet Umgebungen nicht nur für eine schnellere Übernahme. Sie nutzt Geschäftsziele und Risikokontext für die Reihenfolge, prüft Annahmen und hält Führungsentscheidungen nachvollziehbar fest.

:::brief Integrationsfreigabe
Der Sponsor genehmigt Föderation zunächst für eine begrenzte Servicegruppe, behält privilegierte Konten in der ersten Phase getrennt und verlangt Abgleich beim Austritt. Eine Spediteurtransaktion und Wiederherstellungsübung müssen bestehen, bevor die alte Identitätsplattform abgeschaltet wird.
:::

## Steuern Sie Integrationsstandards und Ausnahmen

Ein Unternehmen kann Muster für Identitätsföderation, Datenaustausch, Protokollierung und Wiederherstellung festlegen. Diese verringern wiederholte Entwurfsarbeit, aber übernommene Systeme erfüllen sie vielleicht nicht sofort. Architekturverantwortliche unterscheiden Übergangsausnahme und dauerhaftes Ziel. Erfassen Sie Service, Geschäftszweck, Schutz, Freigabe und Prüfzeitpunkt.

Muss während der Migration ein lokales Konto bestehen bleiben, bestimmen Sie Prüfer, Zugriff und Entfernungszeitpunkt. Die Ausnahme darf keine anderen Konten erfassen. Testen Sie Entfernung vor Abschaltung des alten Identitätsdienstes. Verknüpfen Sie Ausnahmeende mit Projektmeilenstein.

Ein Governanceforum löst Konflikte zwischen Geschäftstempo und Risiko. Beteiligte sehen Optionen und Folgen. Das Forum genehmigt Zwischenzustand innerhalb delegierter Befugnis oder eskaliert bei Schwellenüberschreitung. Bewahren Sie Entscheidung auf und aktualisieren Sie Diagramme. Architekturprüfung ist laufende Governance und kein einmaliges Projektgate.

Ein Übergangsplan sollte zudem festhalten, welche Architekturentscheidungen durch neue Geschäftsdienste erneut geprüft werden. Wenn die Akquisition eine weitere Region oder einen neuen Spediteur einbindet, ändern sich vielleicht Datenfluss, Ausfallfolgen und Vertragsgrenzen. Eigentümer müssen die Auswirkung beurteilen und Diagramme aktualisieren, bevor neue Verbindungen bereitgestellt werden. Das vermeidet, dass Übergangsausnahmen still auf einen größeren Umfang ausgedehnt werden.
