---
exam: lfcs
lang: de
id: lfcs-l-008
title: SELinux-Richtlinie bei Dienständerungen durchsetzen
summary: Zugriffsverweigerungen diagnostizieren und dauerhafte SELinux-Labels und Richtlinienänderungen anwenden, ohne die
  Durchsetzung zu deaktivieren.
---

:::brief Webinhalte nach Verzeichniswechsel nicht erreichbar
Eine Registratur verlegt die Dokumente einer Webanwendung aus dem Web-Stammverzeichnis der Distribution nach `/srv/records-site`. Unix-Eigentümerschaft und Modusbits sehen korrekt aus, aber der Webdienst gibt nach dem Umzug Berechtigungsfehler zurück. Der Änderungsantrag verlangt, dass der neue Pfad auch nach einer erneuten Kennzeichnung und einem Neustart verwendbar bleibt, während SELinux im Enforcing-Modus bleibt.
:::

## SELinux-Kontexte, dauerhafte Regeln und Auditdaten

### Obligatorische Zugriffskontrolle und Kontexte

SELinux ergänzt die gewöhnlichen, benutzerdefinierten Berechtigungen um Entscheidungen zur obligatorischen Zugriffskontrolle. Linux-Eigentümer-, Gruppen- und Modusbits gelten weiterhin. SELinux kann den Zugriff auch dann verweigern, wenn diese Prüfungen ihn erlauben. Ein Prozess läuft in einer Sicherheitsdomäne, und Dateien sowie andere Objekte tragen Sicherheitskontexte. Ein Kontext umfasst üblicherweise einen SELinux-Benutzer, eine Rolle, einen Typ und eine Ebene. Der Typ ist für viele gezielte Richtlinienentscheidungen zentral. Beispielsweise kann eine HTTP-Dienstedomäne Inhalte mit einem geeigneten Web-Inhaltstyp lesen dürfen, während ihr der Zugriff auf einen allgemeinen Typ verweigert wird.

Die Richtlinie legt fest, welche Interaktionen erlaubt sind. Eine Verweigerung ist kein Beweis dafür, dass die Richtlinie fehlerhaft ist; sie kann darauf hindeuten, dass ein Prozess eine nicht genehmigte Aktion versucht oder ein Objekt eine unerwartete Kennzeichnung hat. Administratoren sollten den Quellprozess, das Zielobjekt, die angeforderte Operation und den Richtlinienkontext ermitteln, bevor sie die Konfiguration ändern. SELinux zu deaktivieren oder eine ganze Domäne in den Permissive-Modus zu versetzen, kann den tatsächlichen Fehler verschleiern und den Schutz nicht betroffener Ressourcen aufheben.

SELinux verfügt über Betriebsmodi. Im Enforcing-Modus werden Richtlinienentscheidungen durchgesetzt und Verweigerungen protokolliert. Im Permissive-Modus werden mögliche Verweigerungen protokolliert, aber nicht blockiert. Der Permissive-Modus kann bei einer autorisierten Wartungsprozedur helfen, die Diagnose einzugrenzen, sollte jedoch keine undokumentierte dauerhafte Behelfslösung werden. Auf Systemen, deren Werkzeuge dies unterstützen, kann auch eine Domäne eine richtlinienspezifische Permissive-Einstellung haben. Prüfen Sie die installierte Distribution und Richtlinie, bevor Sie sich auf distributionsspezifische Befehle verlassen.

### Dateikennzeichnungen und dauerhafte Regeln

Der aktuelle Kontext einer Datei lässt sich mit `ls -Z` anzeigen. Die erwartete Kennzeichnung eines Pfads ergibt sich aus den aktiven Dateikontextregeln der Richtlinie. `restorecon` wendet die für den Pfad erwartete Kennzeichnung erneut an. Dies ist die übliche Reparatur, wenn eine Kennzeichnung versehentlich geändert wurde oder nicht mit der Richtlinie übereinstimmt. Ein manuelles `chcon` ändert die aktuelle Kennzeichnung, legt aber keine dauerhafte Pfadregel fest. Eine spätere erneute Kennzeichnung oder `restorecon` kann diese vorübergehende Änderung ersetzen.

Wenn ein Dienst einen nicht standardmäßigen Pfad verwendet, fügen Sie mit `semanage fcontext` eine dauerhafte Dateikontextzuordnung hinzu und führen Sie anschließend `restorecon` aus, um die Regel auf vorhandene Dateien anzuwenden. Die genauen Typnamen hängen von Richtlinie und Distribution ab. Prüfen Sie vor der Auswahl die Dokumentation der Distribution oder vorhandene Richtlinienzuordnungen. Verwenden Sie den engsten Pfadausdruck, der die Dienstdaten abdeckt. Ein breiter Ausdruck über `/srv` kann nicht zugehörige Inhalte neu kennzeichnen und neue Zugriffsprobleme verursachen.

| Administrative Aktion | Wirkung | Bleibt bei erneuter Kennzeichnung erhalten |
|---|---|---|
| `ls -Z` | Zeigt aktuelle Kennzeichnungen an | Keine Änderung |
| `restorecon` | Wendet die von der Richtlinie für einen Pfad erwartete Kennzeichnung an | Verwendet vorhandene Richtlinienregeln |
| `chcon` | Ändert eine aktuelle Kennzeichnung direkt | In der Regel nicht, eine erneute Kennzeichnung gemäß Richtlinie kann sie zurücksetzen |
| `semanage fcontext` dann `restorecon` | Fügt eine Pfadregel hinzu und wendet sie an | Ja, solange die lokale Richtlinienregel bestehen bleibt |

### Verweigerungen durch Richtlinien diagnostizieren

Beginnen Sie mit dem genauen Zeitpunkt des Dienstausfalls und prüfen Sie die Audit-Datensätze. Auf vielen Systemen werden SELinux-Verweigerungen im Audit-Protokoll erfasst; Werkzeuge und Speicherorte der Protokolle unterscheiden sich. Suchen Sie nach einem AVC-Datensatz mit Quellkontext, Zielkontext, Klasse und Berechtigung. Bestätigen Sie, dass die Verweigerung zur fehlgeschlagenen Anfrage gehört. Eine zeitnahe Verweigerung eines anderen Prozesses kann nicht damit zusammenhängen. Prüfen Sie auch die gewöhnlichen Zugriffsberechtigungen und die dienstspezifische Konfiguration. SELinux ist eine Ebene der Diagnose und kein Ersatz für die Prüfung von Eigentümerschaft, Pfaddurchlauf, Einhängeoptionen oder Anwendungsprotokollen.

Richtlinien-Bools schalten festgelegtes Richtlinienverhalten ein oder aus. Fragen Sie einen relevanten Bool ab, bevor Sie ihn ändern, und lesen Sie seine Beschreibung. Eine dauerhafte Bool-Änderung wirkt sich über die Lebensdauer des aktuellen Prozesses hinaus aus. Vermeiden Sie es, nicht zugehörige Bools versuchsweise umzuschalten. Erstellen und installieren Sie ebenso wenig eine lokale Allow-Regel, nur weil ein Audit-Werkzeug eine solche anbietet. Eine solche Regel kann mehr Verhalten zulassen als beabsichtigt. Bestätigen Sie zunächst, dass die versuchte Operation legitim ist und dass Kennzeichnungen oder dokumentierte Richtlinieneinstellungen nicht die eigentliche Ursache sind.

## Erwarteten Kontext für Webinhalte wiederherstellen

Der Administrator reproduziert den Fehler mit einer Testanfrage und prüft Dienst- und Audit-Protokoll auf denselben Zeitstempel. Der Dienst läuft in seiner erwarteten Domäne, aber der neue Inhaltspfad hat eine allgemeine Kennzeichnung. Das Team prüft den dokumentierten Web-Inhaltstyp der Distributionsrichtlinie und bestätigt, dass der Pfad für schreibgeschützte Websitedateien vorgesehen ist.

Auf einem System der RHEL-Familie, auf dem die erforderlichen Werkzeuge zur Richtlinienverwaltung installiert sind, kann die dauerhafte Zuordnung gezielt hinzugefügt werden. Das Beispiel verwendet einen standardmäßigen Web-Inhaltstyp; prüfen Sie diesen Typ anhand der Richtlinie und Dienstrolle des Zielsystems, bevor Sie ihn anwenden.

```sh
sudo semanage fcontext -a -t httpd_sys_content_t '/srv/records-site(/.*)?'
sudo restorecon -Rv /srv/records-site
ls -Zd /srv/records-site
ls -Z /srv/records-site/index.html
```

Der reguläre Ausdruck umfasst das Verzeichnis und dessen Unterverzeichnisse. `semanage fcontext` speichert die vorgesehene Zuordnung in der lokalen Dateikonfiguration. Anschließend ändert `restorecon` vorhandene Kennzeichnungen entsprechend der Richtliniendatenbank. Der Administrator prüft die resultierende Kennzeichnung und wiederholt die Anfrage. Wenn die Anwendung hochgeladene Daten schreiben muss, sollte dieses beschreibbare Verzeichnis gesondert beurteilt und nur einem Richtlinientyp zugewiesen werden, der für diesen Zweck vorgesehen ist. Kennzeichnen Sie nicht sämtliche Website-Inhalte als beschreibbar, nur damit ein einzelner Upload-Pfad funktioniert.

Wenn `semanage` meldet, dass bereits eine Regel vorhanden ist, fragen Sie die vorhandene Zuordnung ab, bevor Sie sie ändern. Verwenden Sie die passende Änderungs- oder Löschoperation erst, nachdem Sie die Zuständigkeit für diese Regel bestätigt haben. Eine lokale Regel kann Distributionsvorgaben überschreiben. Halten Sie daher fest, warum sie existiert, und nehmen Sie sie in die Konfigurationsverwaltung auf. Prüfen Sie den Dienstpfad nach einer Aktualisierung des Richtlinienpakets oder einer erneuten Kennzeichnung des Dateisystems erneut.

Wenn eine Verweigerung trotz der erwarteten Kennzeichnung bestehen bleibt, vergleichen Sie die AVC-Felder mit Prozess und Ziel. Bestätigen Sie, dass die angeforderte Operation zur dokumentierten Funktion des Dienstes gehört. Prüfen Sie, ob ein relevanter Bool für diese Funktion vorgesehen ist. Wenn keine dokumentierte Einstellung passt, geben Sie den Fall zur Richtlinienprüfung weiter und erarbeiten Sie gemeinsam mit dem Dienstverantwortlichen die kleinste Richtlinienänderung. Testen Sie sie auf einem Nichtproduktionshost. Prüfen Sie generierte Regeln Zeile für Zeile und entfernen Sie alle Berechtigungen, die die Anwendung nicht benötigt.

Ein sicherer Abschluss umfasst die Bestätigung, dass SELinux weiterhin im Enforcing-Modus läuft, die Zustandsprüfung der Anwendung erfolgreich ist, die Kennzeichnungen der vorgesehenen Regel entsprechen und die Änderung dokumentiert wurde. Zu den nützlichen Prüfungen zählen `getenforce`, `ausearch` auf Systemen mit Audit-Werkzeugen sowie Status und Anfrageprotokolle des Dienstes. Der genaue Protokollbefehl hängt von der Distribution ab. Ordnen Sie die Nachweise dem Wartungszeitfenster zu, damit eine alte Verweigerung nicht für eine neue gehalten wird.

Das Handbuch der SELinux-Userspace-Werkzeuge beschreibt passive Prüfungen mit `restorecon`. Lege die geprüfte Kontextregel auf dem Test-Host an und zeige vorab an, welche Labels eine rekursive Änderung betreffen würde. `-n` lässt die Labels unverändert. `-v` gibt die betroffenen Pfade aus. Vergleiche diese Vorschau vor dem Anwenden mit dem freigegebenen Verzeichnisbaum. Falls ein unerwartetes Upload- oder Protokollverzeichnis auftaucht, prüfe die betroffene lokale Regel und passe sie gezielt an. Überprüfe nach der Änderung eine zulässige Anfrage und die Audit-Einträge des entsprechenden Zeitfensters.

```console
$ sudo restorecon -nRv /srv/records-site
```

## Risiken bei Labels und Richtlinien

- **`chcon` als dauerhafte Lösung für einen benutzerdefinierten Pfad verwenden.** Eine erneute Kennzeichnung kann sie zurücksetzen. Definieren Sie eine dauerhafte Dateikontextzuordnung und wenden Sie sie mit `restorecon` an.
- **SELinux deaktivieren, wenn ein Dienst ausfällt.** Stellen Sie zunächst den Zusammenhang zwischen dem Fehler und einem AVC her und prüfen Sie Quell- und Zielkontexte. Lassen Sie die Durchsetzung aktiv, sofern eine genehmigte Diagnoseprozedur nichts anderes vorgibt.
- **Eine breite Kennzeichnung auf einen gesamten übergeordneten Verzeichnisbaum anwenden.** Beschränken Sie die Regel auf den tatsächlichen Inhaltspfad des Dienstes, um Änderungen an nicht zugehörigen Dateien zu vermeiden.
- **Jeden AVC als Richtlinienfehler behandeln.** Prüfen Sie Prozess, Ziel, Operation und Zeitstempel. Der verweigerte Zugriff kann unsicher oder nicht zugehörig sein.
- **Eine automatisch vorgeschlagene Allow-Regel ungeprüft installieren.** Bestätigen Sie das beabsichtigte Verhalten und beschränken Sie die Regel auf den genau erforderlichen Zugriff.
- **Unix-Berechtigungen ignorieren, weil SELinux aktiviert ist.** Sowohl die benutzerdefinierten Berechtigungen als auch die SELinux-Richtlinie müssen den Zugriff erlauben.

:::exam-lens Erwartete Labels und Belege für Ablehnungen
- Erklären, wie die SELinux-Richtlinie Zugriffsentscheidungen über Dateimodusbits hinaus ergänzt.
- Einen Kontext lesen und eine Prozessdomäne einem Objekttyp zuordnen.
- `restorecon` zum Wiederherstellen der von der Richtlinie definierten Kennzeichnungen und eine dauerhafte Dateikontextregel für einen benutzerdefinierten Pfad auswählen.
- Audit-Nachweise verwenden, um eine Verweigerung mit einer bestimmten Dienstoperation zu verknüpfen.
- Den Enforcing-Modus beibehalten und gezielt beschränkte Änderungen gegenüber breit angelegten Permissive-Behelfslösungen bevorzugen.
:::

## Label und Anfrage prüfen

- SELinux setzt die Richtlinie zusätzlich zu den gewöhnlichen Prüfungen von Eigentümerschaft und Modus durch.
- Die erwartete Kennzeichnung einer Datei hängt von der aktiven Richtlinie und deren Pfadregeln ab.
- Verwenden Sie `semanage fcontext` für eine dauerhafte Zuordnung eines benutzerdefinierten Pfads und anschließend `restorecon`, um sie anzuwenden.
- Diagnostizieren Sie AVC-Datensätze, bevor Sie Kennzeichnungen, Bools oder Richtlinien ändern.
- Halten Sie Änderungen gezielt, dokumentiert und mit dem Enforcing-Modus vereinbar.
