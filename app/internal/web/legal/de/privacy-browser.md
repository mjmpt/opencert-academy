# Datenschutzerklärung: Browser-Ausgabe

Version 2026-12-26. Diese Erklärung gilt für die Browser-Ausgabe von OpenCert Academy, also die Version der Website, die in Ihrem Browser läuft und Ihren Fortschritt auf Ihrem eigenen Gerät speichert.

> **Kurz gesagt.**
>
> - Es gibt **kein Konto** und keine Anmeldung. Ein frei gewählter Spitzname bleibt in diesem Browser.
> - Ihr **Fortschritt bleibt in Ihrem Browser**, auf Ihrem Gerät. Er wird nie an uns gesendet, und wir können ihn nicht sehen.
> - **Keine Werbung, keine Analyse, kein Tracking, keine Cookies, keine Skripte von Dritten.**
> - Die Website wird auf **GitHub Pages** gehostet. Wie jeder Webhoster erhält GitHub Ihre IP-Adresse, wenn Ihr Browser eine Seite lädt (Abschnitt 4).
> - Sie können Ihren Fortschritt jederzeit selbst auf der Seite Mein Fortschritt **sichern, übertragen und löschen**.

## 1. Wer die Website betreibt

OpenCert Academy ist ein Open-Source-Projekt. Die Website besteht aus einfachen Dateien, die aus dem Projekt-Repository auf GitHub veröffentlicht werden. Dahinter stehen kein eigener Server, keine Datenbank und kein Kontosystem.

## 2. Was auf Ihrem Gerät bleibt

Die Website speichert einige Einträge im Speicher Ihres Browsers. Sie bleiben auf Ihrem Gerät und werden nie an uns oder an andere gesendet.

| Eintrag | Inhalt | Speicherdauer |
|---|---|---|
| `oca:progress` | Lektionen, die Sie als erledigt markiert haben, Ihre Übungsprüfungen (gezeigte Fragen, Ihre Antworten, Punktzahl, Daten), der zuletzt bearbeitete Kurs und wann Sie zuletzt eine Sicherungsdatei gespeichert haben. Lernpläne, Lernpfade, bisherige Wiederholungen, abgeschlossene Übungen und Projekte, Lesezeichen und Notizen | Bis Sie ihn löschen |
| `oca:labs` | Kennungen der abgeschlossenen Übungen und Abschlussdaten | Bis Sie sie löschen |
| `oca:sim:<id>` | Ihr Stand in einer nicht beendeten Übungsprüfung, damit beim Neuladen nichts verloren geht | Bis Sie die Prüfung beenden, höchstens 2 Tage |
| `oca:nickname`, `oca:rail` | Optionaler Spitzname und Darstellung der Seitenleiste | Bis Sie sie löschen |
| `oca:theme`, `oca:lang` | Die gewählte Darstellung und Sprache | Bis Sie sie löschen |
| `oca:persist` | Ob der Browser zugestimmt hat, den Speicher der Website dauerhaft zu behalten | Bis Sie ihn löschen |
| `oca:risk` | Dass der Hinweis zum Speicher in diesem Tab schon angezeigt wurde | Bis Sie den Tab schließen |
| `oca-pages`, `oca-assets` | Kopien von Seiten, Fragendateien, Schriften und Bildern, damit die Website und die offline gespeicherten Kurse ohne Internet öffnen | Bis Sie sie löschen oder die Website sie durch neuere Kopien ersetzt |

Die Website bittet Ihren Browser, diesen Speicher dauerhaft zu behalten („persistenter Speicher“). Ihr Browser entscheidet darüber und kann ihn trotzdem löschen, zum Beispiel in einem privaten Fenster oder wenn Sie Ihre Browserdaten löschen.

## 3. Die Sicherungsdatei

Auf der Seite Mein Fortschritt können Sie Ihren Fortschritt in einer Datei (`opencert-progress-<datum>.json`) speichern und in einem anderen Browser oder auf einem anderen Gerät wieder laden. Ihr Browser erstellt die Datei und speichert sie dort, wo Sie es wählen. Sie wird nie hochgeladen. Wer die Datei hat, kann Ihren Fortschritt lesen. Bewahren Sie sie also wie jede andere persönliche Datei auf.

Die Datei enthält Ihre Lesezeichen und Notizen. Ihr Spitzname und Ihre Antworten in einer laufenden Übungsprüfung bleiben im ursprünglichen Browser.

## 4. Hosting: GitHub Pages

Die Website wird über GitHub Pages ausgeliefert, einen Dienst der GitHub, Inc. Wenn Ihr Browser eine Seite anfordert, erhält GitHub die Anfrage, einschließlich Ihrer IP-Adresse und der User-Agent-Angabe Ihres Browsers. GitHub gibt an, die IP-Adressen der Besucher von GitHub-Pages-Websites aus Sicherheitsgründen zu protokollieren. GitHub verarbeitet diese Daten nach seiner eigenen Datenschutzerklärung (docs.github.com, „GitHub General Privacy Statement“). Wir erhalten diese Protokolle nicht und nutzen keinen Analysedienst, weder von GitHub noch von anderen.

Der Service Worker, der die Offline-Nutzung ermöglicht, liest nur Dateien dieser Website. Die Website lädt nichts von anderen Domains: Schriften, Bilder und Skripte kommen alle von derselben Adresse.

## 5. Links und Problemmeldungen

Lektionen verlinken auf die Dokumentation der Hersteller (zum Beispiel Seiten von Microsoft, AWS oder Cisco). Diese Websites haben eigene Datenschutzerklärungen.

Die Links „Problem melden“ öffnen ein neues Issue im Projekt-Repository auf GitHub, in dem die Frage oder Lektion schon eingetragen ist. Es wird nichts gesendet, bis Sie das Issue selbst abschicken, angemeldet mit Ihrem eigenen GitHub-Konto. Issues sind öffentlich: Geben Sie dort keine persönlichen Daten an. Dort gilt die Datenschutzerklärung von GitHub.

## 6. Daten, die wir nicht erheben

Wir erheben und speichern keine personenbezogenen Daten über Sie. Das heißt: kein Konto, keine E-Mail-Adresse, keine IP-Adresse, keine Nutzungsstatistik, keine Cookies und kein Fingerprinting. Wir verkaufen keine Daten, zeigen keine Werbung und nutzen Ihre Daten nicht zum Training von KI-Modellen.

## 7. Ihre Möglichkeiten und Rechte

Da wir keine personenbezogenen Daten über Sie haben, gibt es nichts, was wir Ihnen herausgeben, berichtigen oder löschen könnten. Alles, was die Website speichert, liegt auf Ihrem Gerät und unter Ihrer Kontrolle:

- **Ansehen und übertragen**: Speichern Sie auf der Seite Mein Fortschritt eine Sicherungsdatei.
- **Löschen**: Nutzen Sie „Fortschritt löschen“ auf der Seite Mein Fortschritt, oder löschen Sie die Daten der Website in den Einstellungen Ihres Browsers.
- **Behalten**: Speichern Sie regelmäßig eine Sicherungsdatei. Wenn Sie Ihre Browserdaten löschen, ist Ihr Fortschritt ohne Sicherung endgültig weg.

Zu Daten, die GitHub über Ihren Besuch hat, wenden Sie sich an GitHub, wie in dessen Datenschutzerklärung beschrieben. Sie können sich außerdem jederzeit an Ihre Datenschutzaufsichtsbehörde wenden.

## 8. Kinder

Die Kurse bereiten auf berufliche IT-Zertifizierungen vor. Die Website erhebt von niemandem Daten, unabhängig vom Alter.

## 9. Änderungen dieser Erklärung

Wenn die Browser-Ausgabe Daten auf neue Weise verarbeitet, passen wir diese Erklärung vorher an. Die Version oben zeigt, welche Erklärung gilt.

## 10. Fragen

Stellen Sie Fragen zu dieser Erklärung im Projekt-Repository auf GitHub (der Link „Problem melden“ unten auf jeder Seite). Issues sind öffentlich, geben Sie also keine persönlichen Daten an.
