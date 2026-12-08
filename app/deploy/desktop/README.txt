OpenCert Academy: offline edition
=================================

Free training for real IT certifications, on your own computer.
Lessons, checkpoint quizzes and timed practice exams, in the languages the
vendors offer each exam in. No account, no email, no internet connection
needed. Your progress stays on this computer.

START
-----
Windows   Double-click OpenCertAcademy.exe.
macOS     Double-click "Start OpenCert Academy.command".
Linux     Run ./start.sh (or ./opencert-academy) in this folder.

Installed with the setup program (Windows), the disk image (macOS) or a
.deb/.rpm package (Linux)? Start "OpenCert Academy" from the Start menu,
Applications or Launchpad, or your desktop's application menu.

A small window opens and your web browser shows the site at
http://127.0.0.1:8642/ . Keep the window open while you study. Close it to
stop. Then choose or create a profile: one per person using this computer.

FIRST START ON WINDOWS AND MACOS
--------------------------------
This program is not signed with a paid code-signing certificate yet, so the
system warns you the first time:
- Windows SmartScreen: click "More info", then "Run anyway".
- macOS: right-click (or Control-click) "Start OpenCert Academy.command",
  choose Open, then Open again. If macOS still refuses, open Terminal in this
  folder and run:  xattr -dr com.apple.quarantine .
Check the download against SHA256SUMS on the release page if you want to be
sure the files are the ones we published.

WHERE YOUR PROGRESS IS SAVED
----------------------------
Windows   %APPDATA%\OpenCertAcademy
macOS     ~/Library/Application Support/OpenCertAcademy
Linux     ~/.config/OpenCertAcademy

Copy that folder to back up your progress or move it to another computer.
To keep progress on a USB stick instead, start the program with
  -data <folder>
for example: OpenCertAcademy.exe -data progress   (saves into .\progress)

Other options: -port <number> (default 8642), -no-browser.

UPDATING
--------
Download the new version and replace this folder. Your progress lives in the
data folder above, so it is kept.

PRIVACY
-------
The program listens only on 127.0.0.1, so other computers cannot reach it.
It makes no network calls of its own. Links to vendor documentation open in
your browser like any other link.

ABOUT THE CONTENT
-----------------
Lessons and questions are written from public vendor documentation and link to
their sources. Items marked as drafts are still waiting for expert review.
No exam dumps. OpenCert Academy is not affiliated with any certification
vendor; product names and trademarks belong to their owners.

Licenses: program AGPL-3.0 (LICENSE.txt), content CC BY-SA 4.0
(CONTENT-LICENSE.txt). Source: https://github.com/mjmpt/opencert-academy
