---
id: cissp-l-5.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.4
lang: es
title: Implementar y gestionar mecanismos de autorización
summary: Cómo funcionan RBAC, el control de acceso basado en reglas, MAC, DAC, ABAC y el control de acceso basado en riesgo, dónde encaja cada
  uno y cómo gestionar la autorización a gran escala sin que los roles se multipliquen.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/162/upd2/final
  title: SP 800-162, Guide to Attribute Based Access Control (NIST)
  checked: 2026-11-25
  expect:
  - attribute based access control
- url: https://csrc.nist.gov/glossary/term/role_based_access_control
  title: Role-based access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - role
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
Una empresa de trading con 2.000 empleados descubre que su modelo de roles ha crecido hasta 4.000 roles. Cada excepción se convirtió en un rol nuevo: "Trader UE con lectura de investigación de Asia", "Trader UE con lectura de investigación de Asia, temporal". Las revisiones de acceso tardan meses, los responsables aprueban sin leer y los auditores no pueden saber quién puede hacer qué. Al mismo tiempo, la empresa quiere comprobaciones adicionales para las operaciones de alto valor que se realizan desde ubicaciones inusuales. El responsable de identidad debe proponer un modelo que mantenga roles para los casos habituales, resuelva los casos excepcionales sin crear roles nuevos y se adapte al riesgo en tiempo real.
:::

## Lo que necesita saber
### La autorización en una frase

La autorización decide qué puede hacer un sujeto autenticado con un objeto. El **modelo de control de acceso** define quién toma esa decisión y en qué se basa. Detrás de cada modelo hay un concepto de **monitor de referencia**: un mecanismo que siempre se invoca, resistente a manipulaciones, y que comprueba cada acceso frente a la política.

### Control de acceso discrecional

En **DAC**, el propietario de un objeto decide quién puede acceder a él. Los sistemas de archivos que permiten a un usuario compartir una carpeta con sus compañeros son el ejemplo clásico de DAC, implementado con listas de control de acceso (ACL). DAC es flexible y familiar, pero difícil de controlar a gran escala: los propietarios comparten demasiado, y el malware que se ejecuta como usuario hereda los derechos de ese usuario.

### Control de acceso obligatorio

En **MAC**, una autoridad central asigna **etiquetas** a los objetos (clasificación, como Confidencial o Secreto, más compartimentos) y **autorizaciones** a los sujetos. El sistema compara ambas cosas, y los usuarios no pueden cambiar las etiquetas ni compartir acceso por su cuenta. MAC es adecuado para entornos con clasificación estricta, como sistemas militares y algunos sistemas gubernamentales, y es la base de modelos como Bell-LaPadula. Es sólido, pero rígido y pesado de administrar.

### Control de acceso basado en roles

En **RBAC**, los permisos se asignan a roles que reflejan funciones laborales, y los usuarios se asignan a roles. Cuando alguien cambia de puesto, cambia de rol. RBAC funciona bien donde los puestos son estables y parecidos. Admite la **separación de funciones** mediante reglas que impiden que un mismo usuario tenga roles en conflicto. Su debilidad es la **proliferación de roles**: si cada excepción se convierte en un rol, el modelo se vuelve inmanejable, como en el escenario.

### Control de acceso basado en reglas

El **control de acceso basado en reglas** aplica reglas globales a todos los sujetos, con independencia de su identidad, por ejemplo las reglas de cortafuegos, "no se permite iniciar sesión fuera de 06:00 a 22:00" o "se bloquean las subidas de más de 100 MB". Las reglas suelen complementar a otros modelos.

### Control de acceso basado en atributos

**ABAC**, descrito en NIST SP 800-162, decide según los atributos del **sujeto** (departamento, autorización, formación), del **objeto** (clasificación, propietario, región), de la **acción** (leer, aprobar) y del **entorno** (hora, ubicación, estado del dispositivo). Una política puede decir: "Los analistas de la UE pueden leer informes de investigación de la UE desde dispositivos gestionados durante el horario laboral". ABAC gestiona condiciones detalladas y cambiantes sin crear roles nuevos. Necesita datos de atributos de calidad y un motor de políticas: un **punto de decisión de políticas (PDP)** que evalúa la política y un **punto de aplicación de políticas (PEP)** que aplica el resultado.

### Control de acceso basado en riesgo

El control de acceso **basado en riesgo** (o adaptativo) añade a la decisión una puntuación de riesgo en tiempo real, basada en señales como un dispositivo nuevo, una ubicación inusual, desplazamientos imposibles, inteligencia sobre amenazas o el valor de la transacción. El resultado puede ser permitir, denegar o exigir una **autenticación de paso adicional**.

### Comparación

| Modelo | Quién decide | Base | Fortaleza | Debilidad | Uso típico |
|---|---|---|---|---|---|
| DAC | Propietario del objeto | ACL definidas por el propietario | Flexible | Difícil de controlar; el malware hereda los derechos | Carpetas compartidas, datos personales |
| MAC | Autoridad central | Etiquetas y autorizaciones | Sólido, coherente | Rígido, administración pesada | Sistemas clasificados |
| RBAC | Administradores | Roles laborales | Escala con puestos estables; SoD | Proliferación de roles | Aplicaciones empresariales |
| Basado en reglas | Administradores | Reglas globales | Simple, uniforme | No considera la identidad | Cortafuegos, límites horarios |
| ABAC | Autores de políticas | Atributos y política | Detallado, dinámico | Necesita atributos de calidad | Centrado en datos, nube |
| Basado en riesgo | Política más motor de riesgo | Señales de riesgo en tiempo real | Se adapta a las amenazas | Ajuste, falsos positivos | Inicio de sesión y transacciones |

### Gestionar la autorización

Sea cual sea el modelo, la gestión necesita: propietarios claros de roles y políticas, aprobación documentada de los accesos, revisiones periódicas, comprobaciones de separación de funciones para combinaciones peligrosas y registro de las decisiones de autorización en las acciones de alto valor.

## Cómo funciona en la práctica

### El diseño híbrido de la empresa de trading

```text
Capa 1: RBAC para el caso habitual
  ~120 roles de negocio (Trader UE, Trader Asia, Analista de riesgo, Liquidación de operaciones)
  propiedad de los responsables de negocio, revisados cada trimestre, reglas de SoD
  entre Trader y Liquidación

Capa 2: ABAC para las excepciones
  Política: subject.department = Trading AND subject.region = object.region
            OR subject.research_entitlement CONTAINS object.region
  Derechos de investigación concedidos por persona con fecha de fin, sin roles nuevos

Capa 3: comprobaciones basadas en riesgo para operaciones de alto valor
  IF trade.value > umbral AND (device.unmanaged OR location.unusual)
     THEN exigir autenticación de paso adicional con llave de seguridad
  IF se detecta un desplazamiento imposible THEN bloquear y alertar
```

Los 4.000 roles se reducen a unos 120. Las excepciones se convierten en atributos con fecha de fin. Las operaciones de riesgo reciben comprobaciones adicionales sin ralentizar las normales.

### Una decisión de política paso a paso

1. Un trader solicita abrir un informe de investigación de Asia.
2. El punto de aplicación (el portal de investigación) consulta al punto de decisión.
3. El punto de decisión lee los atributos del trader, la región del informe y el estado del dispositivo.
4. La política lo permite porque el trader tiene un derecho activo de investigación de Asia y un dispositivo gestionado.
5. La decisión se registra junto con los atributos utilizados.

:::predict Una persona operadora de bolsa tiene un derecho de acceso vigente a informes regionales de investigación, pero la solicitud de acceso procede de un dispositivo no administrado. La política permite el acceso basándose únicamente en ese derecho. ¿Qué debería cambiar la persona responsable de la política?
Exija tanto un derecho de acceso válido como un estado de dispositivo aceptable para este informe sensible. La política debe evaluar el sujeto, el objeto, la acción y los atributos pertinentes del entorno; luego debe denegar la solicitud o exigir una verificación adicional si el dispositivo no está administrado. El derecho debe tener una persona responsable, una justificación de negocio y una fecha de vencimiento. El registro de decisión debe guardar los atributos y la versión de la política utilizados, sin incluir valores sensibles innecesarios. Antes del despliegue, la persona responsable debe probar un caso permitido y otro denegado con identidades representativas. Revise esos resultados con la persona responsable de los datos de investigación, porque la política técnica no puede decidir si un derecho de negocio es apropiado. Un rol amplio puede servir para el acceso habitual, pero una excepción no debe eludir silenciosamente la condición del dispositivo. Si una necesidad de negocio exige acceso desde un dispositivo no administrado, documente la excepción y añada un control compensatorio, como acceso de solo lectura o un entorno de trabajo administrado y aprobado. Vuelva a revisar la excepción cuando venza, en lugar de renovarla por defecto.
:::

:::warning Errores comunes
- **Crear un rol para cada excepción.** Lleva a la proliferación de roles; use atributos para las excepciones.
- **Usar DAC para datos sensibles.** Los propietarios comparten en exceso y el malware hereda los derechos.
- **Desplegar ABAC con malos datos de atributos.** Los atributos erróneos dan decisiones erróneas.
- **Ignorar la separación de funciones en el diseño de roles.** Los roles en conflicto en una sola persona facilitan el fraude.
- **Crear reglas basadas en riesgo tan estrictas que los usuarios buscan atajos.** Ajústelas con datos reales.
- **No revisar nunca las políticas.** Los roles y las reglas se alejan del negocio.
:::

:::exam-lens Enfoque del examen
- Identifique los modelos DAC, MAC, RBAC, basado en reglas, ABAC y basado en riesgo a partir de una descripción.
- Elija un modelo para un escenario y explique las compensaciones.
- Explique la proliferación de roles y cómo ABAC la reduce.
- Describa los puntos de decisión y de aplicación de políticas.
- Aplique la separación de funciones en el diseño de la autorización.
:::

## Resumen

- DAC permite que los propietarios decidan; MAC aplica etiquetas y autorizaciones de forma centralizada.
- RBAC asocia permisos a roles laborales y admite la separación de funciones.
- Los controles basados en reglas aplican reglas globales a todos.
- ABAC evalúa atributos del sujeto, del objeto, de la acción y del entorno para decisiones detalladas.
- El control basado en riesgo se adapta a señales en tiempo real y puede exigir autenticación de paso adicional.
- Combine modelos: roles para el caso habitual, atributos para las excepciones y riesgo para las acciones de alto valor.
