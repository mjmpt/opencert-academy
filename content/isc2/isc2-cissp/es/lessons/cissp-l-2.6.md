---
id: cissp-l-2.6
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.6
lang: es
title: Determinar los controles de seguridad de datos y los requisitos de cumplimiento
summary: Estados de los datos, alcance y adaptación, selección de estándares y métodos de protección como DRM, DLP y CASB.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/tailoring
  title: Tailoring (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - tailoring
- url: https://csrc.nist.gov/glossary/term/data_loss_prevention
  title: Data loss prevention (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - data loss
- url: https://csrc.nist.gov/glossary/term/digital_rights_management
  title: Digital rights management (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - rights
- url: https://www.pcisecuritystandards.org/
  title: PCI Security Standards Council
  checked: 2026-11-23
  expect:
  - pci
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Una empresa de telemedicina gestiona videoconsultas con pacientes, recetas, facturación y analítica. Opera en tres países, acepta pagos con tarjeta, usa una plataforma de análisis en la nube y comparte datos anonimizados con un socio investigador. Llegan auditores, y el equipo de producto quiere lanzar una nueva función que guarda las notas de la consulta en un campo de texto libre. El responsable de seguridad debe decidir qué controles se aplican a qué datos, comprobar que las decisiones cumplen las necesidades de cumplimiento y explicar a los ingenieros por qué algunos datos reciben una protección más fuerte que otros.
:::

## Lo que necesita saber
### Los controles siguen a los datos y a las obligaciones

Los controles de seguridad de datos se eligen a partir de tres entradas.

1. **Clasificación y valor** de los datos (de las lecciones anteriores).
2. **Obligaciones legales, regulatorias y contractuales** vinculadas a ese tipo de datos.
3. **Evaluación de riesgos** de las amenazas y del estado de los datos (en reposo, en tránsito, en uso).

El objetivo es aplicar los controles adecuados en el lugar correcto a un coste razonable, y poder mostrar evidencias a los auditores.

### Alcance y adaptación

Los marcos vienen con un catálogo amplio de controles. Las organizaciones no los aplican a ciegas.

- **Alcance (scoping)**: decidir qué sistemas y datos entran en el alcance de un estándar concreto. PCI DSS se aplica al entorno de datos de titulares de tarjetas, así que la segmentación reduce el alcance y el esfuerzo.
- **Adaptación (tailoring)**: ajustar la línea base de controles al contexto de la organización, eliminando, añadiendo o modificando controles, con una justificación documentada.
- **Controles compensatorios**: alternativas que cumplen la finalidad de un requisito cuando el control indicado no se puede aplicar.
- **Herencia de controles**: un sistema depende de controles que proporciona una plataforma o un proveedor, como la seguridad física de un centro de datos en la nube. Documente quién aporta qué, usando un modelo de responsabilidad compartida.

### Estándares y líneas base

| Fuente | Uso típico |
|---|---|
| PCI DSS | Seguridad de los datos de tarjetas de pago, aplicada mediante los contratos con las marcas de tarjetas |
| Regla de seguridad de HIPAA | Protección de la información electrónica de salud protegida en EE. UU. |
| RGPD y otras leyes de privacidad | Seguridad y responsabilidad sobre los datos personales |
| ISO/IEC 27001 y 27002 | Sistema de gestión y catálogo de controles |
| NIST SP 800-53 y SP 800-171 | Controles para sistemas federales y para proteger la información controlada no clasificada en los sistemas de contratistas |
| Normas sectoriales | Financieras, energéticas, de telecomunicaciones y otras |

### Controles técnicos según el estado de los datos

| Estado | Controles |
|---|---|
| En reposo | Cifrado completo del disco o de la base de datos, cifrado a nivel de archivo para campos sensibles, gestión de claves separada de los datos, control de acceso, protección de las copias de seguridad |
| En tránsito | TLS para web y API, VPN, transferencia segura de archivos, autenticación mutua, cifrado del correo cuando sea necesario |
| En uso | Autenticación sólida, acceso basado en roles, enmascaramiento de campos en las interfaces de usuario, controles de aplicación, enclaves seguros para el tratamiento de datos muy sensibles |

La gestión de claves forma parte de la seguridad de datos. El cifrado solo es tan fuerte como la protección de las claves, su rotación, su copia de seguridad y su destrucción.

### Prevención de pérdida de datos y gestión de derechos

- **Prevención de pérdida de datos (DLP)** inspecciona los datos en movimiento, en reposo y en los endpoints, y bloquea o avisa ante infracciones de política, como números de tarjeta en el correo.
- **Gestión digital de derechos (DRM) o gestión de derechos de información** asocia derechos de uso a un archivo para que la protección vaya con él: sin impresión, sin reenvío, con fecha de caducidad.
- **Agentes de seguridad de acceso a la nube (CASB)** y las herramientas de postura de seguridad en la nube supervisan los datos de SaaS y de la nube.
- **La monitorización de actividad de bases de datos** vigila las consultas sobre almacenes sensibles.

### Ingeniería de la privacidad

Diseñe los sistemas para que la privacidad esté integrada: recoja menos, separe los identificadores del contenido, defina las finalidades, ofrezca a las personas vías de acceso y de borrado, y lleve registros de tratamiento. Las evaluaciones de impacto en la privacidad (evaluaciones de impacto en la protección de datos) se realizan para los tratamientos nuevos de alto riesgo.

### Evidencias y cumplimiento

Los controles solo importan si puede demostrarlos. Recoja evidencias de forma continua: exportaciones de configuración, registros de revisiones de acceso, resultados de escaneos, registros de formación y aprobaciones de políticas. Relacione cada control con el requisito que cumple, para que un solo control pueda servir a varios estándares. Las auditorías internas y las revisiones de preparación encuentran los huecos antes que los auditores externos.

### Terceros e intercambio

Los datos compartidos con socios necesitan un contrato que defina la finalidad, los requisitos de seguridad, la devolución o el borrado y los derechos de auditoría. Para la analítica y la investigación, aplique la desidentificación y compruebe el riesgo de reidentificación.

## Cómo funciona en la práctica

### Construir un mapa de controles para la empresa de telemedicina

| Tipo de dato | Obligaciones | Controles clave | Evidencia |
|---|---|---|---|
| Historiales de salud de pacientes | Ley de privacidad sanitaria, datos de categoría especial del RGPD | Cifrado de campos, acceso basado en roles con registro de acceso de emergencia (break-glass), registros de auditoría, límites de retención | Revisión de accesos, muestras de registros, EIPD |
| Datos de tarjetas de pago | PCI DSS | Tokenización mediante el proveedor de pagos, segmentación de red, sin almacenar datos de tarjetas | Diagrama de alcance, certificado del proveedor |
| Flujos de videosesiones | Ley de privacidad, contrato | TLS con cifrados fuertes, sin grabación por defecto, pantalla de consentimiento | Exportación de configuración, registros de consentimiento |
| Extracciones analíticas | Ley de privacidad, acuerdo de investigación | Desidentificación, supresión de celdas pequeñas, espacio de trabajo restringido | Informe de prueba de reidentificación |
| Notas de consulta (texto libre nuevo) | Ley de privacidad sanitaria | Clasificar como dato sensible de salud, cifrar el campo, escaneo DLP de identificadores, acceso solo para el clínico que atiende | Registro de revisión de diseño |

### Reducir el alcance de PCI

En lugar de manejar números de tarjeta, la empresa redirige el pago a la página alojada por el proveedor y recibe un token. El entorno de datos de titulares de tarjetas se reduce al proveedor. La empresa mantiene sus deberes: gestionar la integridad de la redirección, conservar en archivo el certificado de cumplimiento del proveedor y revisarlo cada año.

### Un registro de adaptación

```
Línea base:    Conjunto de tipo moderado de NIST SP 800-53, adaptado al riesgo de la empresa
Control:       Bloqueo de sesión tras 15 min de inactividad
Adaptación:    Estaciones clínicas: 30 min con cierre de sesión por tarjeta de proximidad
Justificación: Seguridad del paciente, estaciones compartidas en las salas de tratamiento
Compensatorio: Cierre automático por tarjeta cuando el clínico se marcha,
               filtros de privacidad de pantalla, monitorización de sesiones inactivas
Aprobado por:  CISO y responsable clínico; revisión 2027-06
```

### Recoger evidencias

Cree un calendario de evidencias recurrentes: revisiones de accesos trimestrales, escaneos de vulnerabilidades mensuales, prueba de penetración anual y certificaciones de formación. Guarde los registros en un repositorio controlado, etiquetados con el ID del control.

:::predict Evidencia: Un equipo de finanzas quiere enviar archivos de nómina a un nuevo servicio alojado, pero la evaluación del proveedor está incompleta y el destino no figura en la lista aprobada. ¿Qué decisión de control corresponde?
Bloquear la transferencia de nómina hasta que el destino supere la evaluación del proveedor y el propietario de los datos apruebe su propósito y tratamiento. Comprobar el acceso, la conservación, la eliminación, las responsabilidades de cifrado y las condiciones para incidentes. Si finanzas debe avanzar entretanto, usar un servicio ya aprobado y registrar esa decisión temporal. La urgencia no autoriza un destino que no está en la lista.
:::

### Ejemplo resuelto: Aplicar la decisión

Pausar la transferencia e identificar al propietario de los datos, la clasificación, el destino y el propósito empresarial. El equipo de seguridad debe evaluar el servicio según los requisitos de la organización antes de aprobar el movimiento de datos. Una declaración de política por sí sola no basta: el flujo de trabajo necesita una regla de destino aplicable, un propietario y una vía de revisión para excepciones legítimas. Un control de prevención de pérdida de datos puede alertar o bloquear una transferencia, pero la alerta debe llegar al personal que puede decidir a tiempo. El equipo debe verificar qué almacena el servicio, quién puede acceder, cómo gestiona el proveedor la eliminación y qué evidencia respalda sus compromisos. Si se aprueba el servicio, documentar los campos permitidos, los roles de acceso, la conservación, las responsabilidades de cifrado y los contactos para incidentes. Probar la regla con una muestra inocua que no contenga información de nómina. Confirmar que el destino aprobado funciona y que el destino no aprobado se bloquea o se deriva para revisión según lo previsto. Guardar el resultado de la prueba junto con el registro del control. Si la necesidad empresarial es urgente, usar un canal ya aprobado y registrar la decisión operativa temporal. No tratar la urgencia como autorización para eludir al propietario de los datos.

:::warning Errores comunes
- **Aplicar todos los controles en todas partes.** El alcance y la adaptación ahorran dinero y concentran la atención.
- **Tratar el cumplimiento como seguridad.** Cumplir un estándar fija un mínimo, no una protección completa.
- **Gestión débil de claves.** Los datos cifrados con claves expuestas no están protegidos.
- **Olvidar la responsabilidad compartida.** Los proveedores de nube protegen su parte, y el cliente protege la configuración y los datos.
- **Sin evidencias.** Un control no demostrado cuenta como ausente en una auditoría.
- **Compartir datos sin condiciones contractuales.** La responsabilidad y los deberes legales siguen siendo suyos.
:::

:::exam-lens Enfoque del examen
- Elija controles según el tipo de dato, su estado y la obligación, no según un producto preferido.
- Comprende el alcance, la adaptación, los controles compensatorios y la herencia.
- Relacione DLP, DRM, tokenización y cifrado con los escenarios.
- Reconoce qué estándares se aplican a qué tipos de datos.
- Elija respuestas que aporten evidencias y que usen bien la gestión de claves.
:::

## Resumen

- Los controles se eligen a partir de la clasificación, las obligaciones legales y el riesgo.
- Limite el alcance, adapte con razones documentadas y use controles compensatorios cuando haga falta.
- Proteja los datos en reposo, en tránsito y en uso, con una gestión de claves rigurosa.
- DLP, la gestión de derechos y la monitorización abordan la fuga y el uso indebido.
- Un solo control puede servir a varios estándares si se relaciona y se documenta con evidencias.
- Los contratos y la desidentificación regulan lo que sale de la organización.
