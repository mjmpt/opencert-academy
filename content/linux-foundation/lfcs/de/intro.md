---
exam: lfcs
lang: de
domain_names:
  lfcs-operations-deployment: "Betrieb und Bereitstellung"
  lfcs-networking: "Netzwerke"
  lfcs-storage: "Speicher"
  lfcs-essential-commands: "Grundlegende Befehle"
  lfcs-users-and-groups: "Benutzer und Gruppen"
level: Mittelstufe
summary: Linux-Dienste, Netzwerke, Speicher und Benutzerzugriff über die Befehlszeile verwalten.
audience: Linux-Administratoren, die sich auf LFCS vorbereiten und eine Shell verwenden sowie ein laufendes System untersuchen
  können.
goal: Einen Ausfall eines Linux-Dienstes diagnostizieren, eine gezielte Korrektur anwenden und überprüfen, ob sie den erwarteten
  Neustart oder Systemstart übersteht.
topics:
- Prozesse, Diensteeinheiten, Kernelparameter und Bereitstellungen
- Netzwerkadressen, Routen, Namensauflösung und Paketfilterung
- Speichergeräte, Dateisysteme, Einbindungen und Kapazität
- Shell-Befehle, Protokolle und Leistungsdiagnose
- Benutzerkonten, Gruppen, Berechtigungen und Ressourcenlimits
sources:
- url: https://training.linuxfoundation.org/certification/linux-foundation-certified-sysadmin-lfcs/
  title: Linux Foundation Certified System Administrator (LFCS)
  checked: '2026-12-13'
  expect:
  - Operations Deployment
- url: https://docs.linuxfoundation.org/tc-docs/certification/instructions-lfcs-and-lfce
  title: LFCS and LFCE exam instructions
  checked: '2026-12-13'
  expect:
  - performance-based
---

Ein LFCS-Administrator arbeitet direkt über die Linux-Befehlszeile, um Systeme verfügbar zu halten, Störungen zu beheben und kontrollierte Änderungen vorzunehmen. Der Prüfungsplan umfasst fünf Bereiche: Betriebsbereitstellung, Netzwerke, Speicher, grundlegende Befehle sowie Benutzer und Gruppen. Dieser Kurs behandelt den gesamten Prüfungsplan einschließlich Paket- und Dienstverwaltung, Netzwerkkonfiguration und Fehlerbehebung, Dateisystemen und Swap, Git und Leistungstools, Kontoverwaltung, Ressourcenlimits, Zugriffssteuerungslisten und LDAP-gestützter Identität.

Die Lektionen verwenden praxisnahe Wartungssituationen, etwa einen Dienst, der nach einer Änderung ausfällt, einen Host, der die Netzwerkverbindung verliert, ein Dateisystem, das sich während einer Bereitstellung füllt, oder einen Benutzer, dem unerwartet der Zugriff verweigert wird. Bearbeiten Sie jede Aufgabe, indem Sie den aktuellen Zustand festhalten, eine eng begrenzte Änderung vornehmen und das System anschließend überprüfen. Befehle können sich je nach Distribution unterscheiden. Prüfen Sie daher das Zielsystem und die dort installierten Werkzeuge, bevor Sie ein Verfahren anwenden. Üben Sie in einer entbehrlichen virtuellen Maschine oder einer anderen kontrollierten Umgebung, insbesondere bevor Sie Boot-, Speicher-, Identitäts- oder Netzwerkeinstellungen ändern.
