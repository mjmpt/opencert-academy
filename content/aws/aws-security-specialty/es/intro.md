---
exam: aws-security-specialty
lang: es
domain_names:
  awsscs-detect: "Detección"
  awsscs-incident: "Respuesta a incidentes"
  awsscs-infra: "Seguridad de la infraestructura"
  awsscs-iam: "Gestión de identidades y accesos"
  awsscs-data: "Protección de datos"
  awsscs-governance: "Fundamentos de seguridad y gobernanza"
level: Especialidad
summary: Planifique y opere los controles de seguridad de AWS para la detección, la respuesta a incidentes, la infraestructura,
  la identidad, la protección de datos y la gobernanza.
audience: Ingenieros de seguridad y administradores de la nube que se preparan para AWS Certified Security Specialty (SCS-C03).
goal: Seleccione, implemente y solucione problemas de los controles de seguridad de AWS en los seis dominios del examen, desde
  la supervisión y la respuesta hasta la infraestructura, la identidad, la protección de datos y la gobernanza.
topics:
- Detección, registro, supervisión y alertas en todas las cuentas y regiones
- Planificación, pruebas, investigación, contención y recuperación de la respuesta a incidentes
- Seguridad de la infraestructura para servicios de borde, cargas de trabajo de cómputo y redes
- Autenticación, autorización, credenciales temporales y privilegio mínimo
- Cifrado, integridad de datos, retención, copias de seguridad, secretos y administración de claves
- Gobernanza centralizada de cuentas, implementación segura y evaluación del cumplimiento
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Design and implement monitoring and alerting solutions
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot security controls for network edge services
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain4.html
  title: 'Content Domain 4: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot authentication strategies
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: 'Content Domain 6: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Develop a strategy to centrally deploy and manage AWS accounts
---

El curso sigue el esquema completo de AWS Certified Security Specialty SCS-C03. Abarca la detección y el registro, la respuesta a incidentes, la seguridad de la infraestructura, la administración de identidades y accesos, la protección de datos, y los fundamentos y la gobernanza de la seguridad. Las lecciones relacionan las tareas oficiales con decisiones operativas, como validar la telemetría, contener una carga de trabajo afectada, seleccionar controles de acceso, proteger claves y secretos, y evaluar el cumplimiento de los recursos.

Use las preguntas de práctica para aplicar esas decisiones a escenarios de cuentas, cargas de trabajo e incidentes. Consulte la documentación de AWS citada para conocer el comportamiento y los límites de los servicios, y valide los cambios en un entorno que no sea de producción antes de aplicarlos en producción.
