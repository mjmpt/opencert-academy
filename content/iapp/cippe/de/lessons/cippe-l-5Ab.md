---
id: cippe-l-5Ab
exam: cippe
lang: de
title: "Überwachung am Arbeitsplatz und Datenverlustprävention"
summary: "Zeigt, wie Sie Sicherheitsüberwachung von Arbeitsplatzüberwachung trennen, den Verhältnismäßigkeitstest der DSGVO und die Vertraulichkeitsregeln der ePrivacy-Richtlinie anwenden und eine Überwachungsfolgenabschätzung dokumentieren, bevor ein Werkzeug in Betrieb geht."
review:
  expert: { by: "Hermes German technical review AI", date: "2027-01-01" }
  second: { by: "Hermes German editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Halden Manufacturing startet einen DLP-Pilotversuch

Halden Manufacturing betreibt drei Werke und ein Shared Service Center. Nach einem Beinahevorfall, bei dem eine Konstruktionsdatei auf ein persönliches USB-Laufwerk kopiert wurde, schlägt das Sicherheitsteam ein Werkzeug zur Datenverlustprävention vor, das jeden E-Mail-Anhang scannt, jede Dateikopie protokolliert und bei einem Schlüsselwort Bildschirmfotos erstellt. Das Werkzeug soll auf Büro-Laptops und Terminals in der Produktion laufen. Der Betriebsrat hat nach Zweck, Rechtsgrundlage, Zugriffsberechtigten auf Warnmeldungen und Aufbewahrungsdauer der Bildschirmfotos gefragt. Der Pilot soll in vier Wochen beginnen.

:::

## Wofür Überwachung da ist und was sie nicht werden darf

Sicherheitsüberwachung dient dazu, ein definiertes Risiko zu erkennen: Daten, die das Netzwerk verlassen, Malware, unbefugter Zugriff, Missbrauch privilegierter Konten oder Diebstahl von Konstruktionen und Kundenlisten. Ein Werkzeug zur Datenverlustprävention kann diesen Zweck gut erfüllen, wenn seine Regeln zum Risiko passen und seine Ausgabe bei einem benannten Ermittler landet. Dasselbe Werkzeug wird zur Überwachung, wenn es alles aufzeichnet, Inhalte unbegrenzt aufbewahrt und in Leistungsbeurteilungen einfließt.

Die Grundsätze der DSGVO in Artikel 5 setzen den Rahmen. Personenbezogene Daten müssen rechtmäßig, fair und transparent verarbeitet werden. Sie müssen für festgelegte, eindeutige und legitime Zwecke erhoben, auf das Notwendige beschränkt, nur so lange wie nötig aufbewahrt und mit angemessener Sicherheit geschützt werden. Fairness ist der Grundsatz, der in Überwachungsprojekten zuerst scheitert, weil Beschäftigte von einem Werkzeug oft durch eine Kollegin oder einen Kollegen erfahren und nicht von ihrem Arbeitgeber.

Function Creep ist das praktische Risiko. Eine Regel, die eine durchgesickerte Preisliste abfangen soll, meldet plötzlich Gewerkschaftsnewsletter. Ein Bildschirmfoto, das bei einer Betrugswarnung entstand, landet in einer Disziplinarakte über Anwesenheit. Die Organisation sollte die zulässigen Verwendungen der Überwachungsdaten schriftlich festhalten und für eine zweite Verwendung eine neue Bewertung verlangen, keine stille Änderung der Werkzeugkonfiguration.

## Rechtsgrundlagen für die Überwachung

Die Einwilligung von Beschäftigten ist selten eine verlässliche Grundlage für Überwachung. Die Leitlinien der Kommission nennen das Verhältnis zwischen Arbeitgeber und Arbeitnehmer als Beispiel für ein klares Ungleichgewicht, und der EDSA-Leitfaden für kleine Unternehmen sagt, dass Beschäftigte grundsätzlich nicht in der Lage sind, ihrer Arbeitgeberverarbeitung freiwillig einzuwilligen. Ein Einwilligungsformular, das einer Laptop-Ausgabe beigefügt wird, löst dieses Problem nicht.

Für einen privaten Arbeitgeber sind berechtigte Interessen nach Artikel 6 Absatz 1 Buchstabe f die übliche Grundlage. Sie brauchen eine dokumentierte Bewertung. Das Interesse muss real und rechtmäßig sein, etwa der Schutz von geistigem Eigentum oder die Verhinderung von Betrug. Die Verarbeitung muss erforderlich sein, was bedeutet, dass eine mildere Kontrolle den Zweck nicht erfüllt. Die Abwägung muss die berechtigten Erwartungen der Beschäftigten, die Sensibilität der Daten, Umfang und Dauer der Überwachung und die Folgen für die Beschäftigten berücksichtigen.

Eine rechtliche Verpflichtung nach Artikel 6 Absatz 1 Buchstabe c kann Protokollierungen abdecken, die Branchenregeln verlangen, etwa Aufzeichnungen, die ein reguliertes Unternehmen führen muss, oder Sicherheitsprüfungen in einem Werk. Benennen Sie das konkrete Gesetz und den geforderten Nachweis. Vertrag nach Artikel 6 Absatz 1 Buchstabe b passt selten zur Überwachung, weil das Beobachten eines Beschäftigten nicht zur Erfüllung des Arbeitsvertrags erforderlich ist. Öffentliche Arbeitgeber können sich auf eine Aufgabe im öffentlichen Interesse nach Artikel 6 Absatz 1 Buchstabe e stützen, wenn das Gesetz sie vorsieht.

Besondere Kategorien können in Überwachungsergebnissen auftauchen. Ein Bildschirmfoto kann einen Arzttermin, eine religiöse Handlung oder eine Gewerkschaftsnachricht zeigen. Eine DLP-Warnung kann Gesundheitsdaten eines Kunden zitieren. Vermeiden Sie die Erfassung solcher Inhalte, wo möglich, und verarbeiten Sie sie nicht weiter ohne eine Bedingung nach Artikel 9. Das sicherste Design hält Inhalte aus dem Protokoll heraus, solange eine Warnung nicht bestätigt ist.

## Verhältnismäßigkeit in der Praxis: Die Kontrolle entwerfen

Verhältnismäßigkeit ist eine Designentscheidung, kein Absatz, der nach der Konfiguration des Werkzeugs geschrieben wird. Die Tabelle vergleicht übliche Kontrollen und die Fragen, die vor dem Einschalten zu stellen sind.

| Kontrolle | Sicherheitszweck | Erfasste Daten | Frage zur Verhältnismäßigkeit |
|---|---|---|---|
| E-Mail-Anhangsscan | Daten am Verlassen per Mail hindern | Absender, Empfänger, Dateiname, Regelübereinstimmung | Kann das Werkzeug zuerst mit Metadaten arbeiten und Inhalte nur bei bestätigter Warnung öffnen? |
| USB-Sperre | Kopieren auf Wechselmedien verhindern | Gerätekennung, Dateiname, Zeitpunkt | Gibt es genehmigte Ausnahmen für legitime Arbeit? |
| Webfilter | Malware und illegale Inhalte blockieren | URL, Benutzer, Zeitpunkt | Blockiert die Organisation Kategorien oder protokolliert sie jede besuchte Seite? |
| Bildschirmaufnahme bei Warnung | Eine Aktion mit hohem Risiko untersuchen | Bildschirmfoto des aktiven Fensters | Wird die Aufnahme durch eine enge Regel ausgelöst und nicht durch Daueraufzeichnung? |
| Ausweis- und Türprotokolle | Physische Sicherheit | Ausweisnummer, Tür, Zeitpunkt | Wird das Protokoll aggregiert geprüft, außer bei einer Ermittlung? |
| Produktivitäts-Dashboard | Leistung messen | App-Nutzung, Leerlaufzeit, Tastaturanschläge | Ist das Werkzeug für die Arbeit erforderlich oder ist es Leistungsüberwachung? |

Die mildeste Option, die das Risiko abdeckt, ist zu wählen. Eine Dateiübertragung zu blockieren ist milder als jeden Bildschirm aufzuzeichnen. Metadaten aufzuzeichnen ist milder als Nachrichteninhalte zu lesen. Warnungen nach Team zu aggregieren ist milder als Einzelpersonen zu ranken. Eine gezielte Ermittlung nach einem konkreten Verdacht ist milder als die dauerhafte Überwachung aller.

Die Zugriffsgestaltung zählt so viel wie die Datenerhebung. Benennen Sie die Ermittler, beschränken Sie die Warteschlange auf sie, verlangen Sie eine zweite prüfende Person, bevor Inhalte geöffnet werden, protokollieren Sie jeden Zugriff auf ein Bildschirmfoto oder eine Nachricht und halten Sie Überwachungsdaten aus der allgemeinen Personalakte heraus. Die Aufbewahrung sollte kurz und zweckgebunden sein: genug Zeit, um eine Warnung zu untersuchen und einen Fall zu schließen, dann Löschung. Dreißig Tage als Standard sind eine Richtlinienentscheidung, keine gesetzliche Regel; der Grund für die Frist gehört in die Bewertung.

## Die ePrivacy-Schicht für Kommunikation

Die ePrivacy-Richtlinie fügt eine separate Regel für Kommunikation hinzu. Artikel 5 verlangt von den Mitgliedstaaten, dass Kommunikation und zugehörige Verkehrsdaten in öffentlichen Kommunikationsnetzen und öffentlich zugänglichen elektronischen Kommunikationsdiensten vertraulich bleiben. Er verbietet das Abhören, Aufzeichnen, Speichern oder sonstige Abfangen oder Überwachen von Kommunikation und zugehörigen Verkehrsdaten durch andere als die Nutzer ohne deren Einwilligung, außer wenn dies nach Artikel 15 Absatz 1 gesetzlich erlaubt ist.

Ob die eigenen E-Mail- und Telefonanlagen eines Arbeitgebers in dieses Anbieterverhältnis fallen, hängt vom nationalen Recht ab, mit dem die Richtlinie umgesetzt wurde. Viele Mitgliedstaaten wenden Vertraulichkeitsregeln auch auf Arbeitgeberkommunikation an. Gehen Sie nicht davon aus, dass das Eigentum am Mailserver dem Arbeitgeber freie Hand gibt, Postfächer zu lesen. Prüfen Sie das nationale Umsetzungsgesetz und Branchenregeln, bevor Sie E-Mail-Inhalte, Anrufaufzeichnungen oder Nachrichtenverkehr überwachen.

Artikel 5 Absatz 3 der Richtlinie erfasst das Speichern von Informationen oder den Zugriff auf Informationen, die in Endeinrichtungen gespeichert sind, etwa einem Laptop, einem Telefon oder einem Terminal in der Produktion. Ein Geräteverwaltungsagent, eine Browsererweiterung oder ein lokaler Cache können unter diese Regel fallen. Sie verlangt klare und umfassende Informationen und das Recht, die Speicherung abzulehnen, außer bei Speicherung, die unbedingt erforderlich ist, um eine Kommunikation zu übertragen oder einen vom Nutzer ausdrücklich angeforderten Dienst zu erbringen. Der Einsatz eines Agenten auf Geräten von Beschäftigten braucht daher sowohl eine DSGVO-Grundlage als auch eine Prüfung der Regel für Endeinrichtungen.

Artikel 15 Absatz 1 erlaubt den Mitgliedstaaten Rechtsmaßnahmen, die den Anwendungsbereich der Vertraulichkeitsregel beschränken, wenn die Beschränkung notwendig, angemessen und verhältnismäßig in einer demokratischen Gesellschaft ist, um nationale Sicherheit, Verteidigung, öffentliche Sicherheit oder die Verhütung, Ermittlung, Aufdeckung und Verfolgung von Straftaten zu schützen. Das nationale Recht ist unterschiedlich. Für einen Arbeitgeber lautet die praktische Frage, ob nationales Arbeits- oder Kommunikationsrecht die konkrete Überwachung erlaubt und welche Anhörung oder Genehmigung es verlangt.

## Beschäftigten sagen, was passiert

Transparenz ist nicht eine Intranetseite, die niemand liest. Beschäftigte müssen verstehen, was überwacht wird, warum, wie die Daten verwendet werden, wer sie sehen kann und wie lange sie aufbewahrt werden. Artikel 13 der DSGVO legt den Inhalt für Daten fest, die bei der Person erhoben werden: Identität des Verantwortlichen, Zwecke und Rechtsgrundlage, Empfänger, Aufbewahrung, Rechte und jede automatisierte Entscheidungsfindung. Artikel 14 ergänzt die Kategorien personenbezogener Daten und die Quelle, wenn Daten von jemand anderem stammen. Artikel 5 Absatz 1 Buchstabe a ergänzt den Fairnessmaßstab, was bedeutet, dass der Hinweis für die betroffenen Personen verständlich sein sollte.

Ein brauchbarer Hinweis beantwortet konkrete Fragen. Werden E-Mail-Inhalte gelesen oder nur Anhänge, die eine Regel auslösen? Protokolliert das Werkzeug jede Website oder nur blockierte Kategorien? Kann eine Führungskraft den Warnungsverlauf einer Einzelperson sehen? Was passiert, wenn eine Warnung ein Fehlalarm ist? Wer entscheidet, ob eine Warnung an das HR-Team geht? Beschäftigte sollten auch wissen, wie sie Auskunft über ihre Daten verlangen und sich beschweren können.

Der Zeitpunkt zählt. Veröffentlichen Sie den Hinweis vor Beginn des Piloten, informieren Sie Teamleitungen und stellen Sie eine kurze Zusammenfassung neben die vollständige Richtlinie. Aktualisieren Sie den Hinweis, wenn sich eine Regel ändert oder ein neues Werkzeug hinzukommt. Wenn ein Betriebsrat oder eine Arbeitnehmervertretung nach nationalem Recht oder Tarifvertrag ein Informations- oder Anhörungsrecht hat, beziehen Sie sie früh ein, teilen Sie die Bewertung und protokollieren Sie Fragen und Antworten.

Dritte tauchen auch in Überwachungsdaten auf. Eine gescannte E-Mail kann Bankdaten eines Kunden oder Gesundheitsdaten eines Bewerbers enthalten. Eine Anrufaufzeichnung erfasst beide Seiten des Gesprächs. Der Hinweis für Kunden und Partner muss möglicherweise aktualisiert werden, wenn Anrufaufzeichnung oder E-Mail-Scanning beginnt, und die Aufbewahrungsfrist für diese Aufzeichnungen sollte sowohl DSGVO- als auch Branchenregeln abdecken.

## Überwachung vor dem Start bewerten

Eine Datenschutz-Folgenabschätzung ist das richtige Instrument für ein neues Überwachungssystem. Artikel 35 Absatz 1 gilt, wenn eine Verarbeitung, insbesondere mit neuen Technologien, wahrscheinlich ein hohes Risiko für die Rechte und Freiheiten natürlicher Personen mit sich bringt. Die systematische Überwachung von Beschäftigten kann diese Schwelle erreichen, und Artikel 35 Absatz 3 nennt bestimmte Fälle wie die umfangreiche Verarbeitung besonderer Kategorien und die systematische umfangreiche Überwachung eines öffentlich zugänglichen Bereichs. Selbst wenn kein aufgeführter Fall passt, sollte der allgemeine Hochrisikotest dokumentiert werden.

Die Bewertung sollte die folgende Abfolge abdecken:

1. Beschreiben Sie die Überwachung: Werkzeug, Regeln, erfasste Daten, Geräte und betroffene Personen.
2. Nennen Sie das Sicherheitsrisiko und den Zweck, einschließlich dessen, was ohne die Kontrolle passieren würde.
3. Zeichnen Sie den Datenfluss: wo Daten erhoben, gespeichert, geprüft, mit einem Anbieter geteilt und gelöscht werden.
4. Bestimmen Sie die Rechtsgrundlage und jede Bedingung aus ePrivacy-Richtlinie oder nationalem Arbeitsrecht.
5. Prüfen Sie Erforderlichkeit und Verhältnismäßigkeit: Listen Sie die geprüften milderen Alternativen auf und warum sie verworfen wurden.
6. Bewerten Sie Risiken für Beschäftigte und Dritte, einschließlich der Exposition besonderer Kategorien, Fehlalarme und Function Creep.
7. Legen Sie Schutzmaßnahmen fest: Zugriffsrollen, Prüfung, Aufbewahrung, Transparenz, Schulung und einen Beschwerdeweg.
8. Dokumentieren Sie die Entscheidung, die Genehmigungsperson, das Ergebnis der Anhörung und ein Überprüfungsdatum.

Wenn die Bewertung ein verbleibendes hohes Risiko hinterlässt, das Schutzmaßnahmen nicht senken können, verlangt Artikel 36 eine vorherige Konsultation der Aufsichtsbehörde vor Beginn der Verarbeitung. Dieser Schritt ist selten, aber die Bewertung sollte ausdrücklich festhalten, ob das Restrisiko akzeptabel ist.

## Warnmeldungen und Ermittlungen bearbeiten

Der Ermittlungsprozess ist der Ort, an dem ein verhältnismäßiges Werkzeug noch unverhältnismäßig werden kann. Sortieren Sie Warnungen nach der Schwere der Regel. Eine bestätigte Übertragung mit hohem Risiko bekommt einen benannten Ermittler; eine Stichwortübereinstimmung mit geringer Zuverlässigkeit wird geprüft und geschlossen. Lassen Sie Ermittler nicht aus Neugier durch die Warteschlange stöbern. Protokollieren Sie, wer welche Warnung wann und warum geöffnet hat.

Halten Sie die Sicherheitsermittlung von jedem HR- oder Disziplinarverfahren getrennt. Das Sicherheitsteam stellt fest, was passiert ist; HR entscheidet über beschäftigungsrechtliche Folgen nach eigener Richtlinie und nationalem Recht. Wenn Beweise gesichert werden, protokollieren Sie Grund, Dauer und Genehmigung und löschen Sie sie, wenn der Fall abgeschlossen ist. Verwenden Sie DLP-Daten nicht für Leistungssteuerung oder Anwesenheitsüberwachung ohne neue Bewertung.

Technische und organisatorische Maßnahmen gelten auch für das Überwachungssystem selbst. Der EDSA-Leitfaden für kleine Unternehmen verlangt von Verantwortlichen und Auftragsverarbeitern geeignete technische und organisatorische Maßnahmen, die ein angemessenes Sicherheitsniveau erreichen und an den Kontext angepasst sind. Für eine DLP-Plattform bedeutet das verschlüsselte Speicherung, rollenbasierte Zugriffe, Audit-Protokolle, sicheren Anbietersupport und einen Vertrag mit dem Anbieter als Auftragsverarbeiter nach Artikel 28. Wenn der Anbieter das Werkzeug außerhalb des EWR hostet oder unterstützt, prüfen Sie den Übermittlungsweg vor dem Piloten.

Schließlich prüfen Sie die Überwachung jedes Jahr. Betrachten Sie die Regeln, die ausgelöst haben, die Fehlalarmquote, die aufbewahrten Daten, das Zugriffsprotokoll und Beschwerden. Entfernen Sie Regeln, die dem Zweck nicht mehr dienen. Ein Überwachungssystem, das nie geprüft wird, neigt dazu zu wachsen.

:::exam-lens Sicherheitsüberwachung von Überwachung trennen

Dieses Ziel verlangt von Ihnen, eine Sicherheitskontrolle von Arbeitsplatzüberwachung zu trennen und das Instrument zu benennen, das jede Ebene regelt. Die DSGVO deckt die Verarbeitung personenbezogener Daten von Beschäftigten ab: Zweck, Rechtsgrundlage, Verhältnismäßigkeit, Transparenz und Folgenabschätzung. Die ePrivacy-Richtlinie und ihre nationale Umsetzung regeln die Vertraulichkeit der Kommunikation und den Zugriff auf Endeinrichtungen. Artikel 88 und nationales Arbeitsrecht ergänzen arbeitsspezifische Bedingungen und Beteiligungsrechte. Häufige Verwechslungen sind anzunehmen, der Arbeitgeber besitze den Mailserver und könne alles lesen, die Einwilligung als übliche Grundlage zu behandeln, ein Werkzeug als verhältnismäßig zu bezeichnen, weil es der Sicherheit dient, und zu vergessen, dass ein Bildschirmfoto besondere Kategorien Dritter enthalten kann. Ein Szenario kann nach dem ersten fehlenden Schritt fragen: meist ein dokumentierter Zweck- und Verhältnismäßigkeitstest, bevor das Werkzeug in Betrieb geht.

:::

:::predict Ein Sicherheitsteam möchte den Bildschirm jedes Beschäftigten dauerhaft aufzeichnen, um jeden Vorfall nachträglich prüfen zu können. Der angegebene Zweck ist Datenverlustprävention. Ist die Kontrolle verhältnismäßig?

Nein. Die dauerhafte Bildschirmaufzeichnung erfasst weit mehr, als das Risiko verlangt, einschließlich persönlicher Nachrichten, Gesundheitsdaten und nicht relevanter Arbeit. Ein verhältnismäßiges Design blockiert oder markiert bestimmte Aktionen mit hohem Risiko, behält Metadaten wo möglich, prüft Inhalte nur bei einer bestätigten Warnung und beschränkt den Zugriff auf benannte Ermittler. Das Team sollte dokumentieren, warum mildere Optionen verworfen wurden, und eine kurze Aufbewahrungsfrist für erfasste Inhalte festlegen.

:::
