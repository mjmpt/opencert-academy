---
id: awsscs-l-021
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: es
title: Administración segura de cargas de trabajo y barreras de protección para aplicaciones
summary: Elimine la administración entrante rutinaria y aplique protecciones por capas a las cargas de trabajo en tiempo de ejecución y de IA
  generativa.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Configure secure administrative access to compute resources
  - Implement protections and guardrails for generative AI applications
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager.html
  title: AWS Systems Manager Session Manager
  checked: '2026-12-13'
  expect:
  - Session Manager provides secure node management without the need to open inbound ports, maintain bastion hosts, or manage SSH keys.
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-security.html
  title: Security in AWS Lambda
  checked: '2026-12-13'
  expect:
  - security, governance, and compliance for AWS Lambda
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
Un equipo de análisis sanitario tiene operadores que se conectan a hosts de EC2 mediante un bastión compartido y claves SSH de larga duración. El mismo equipo está incorporando un asistente de IA generativa que puede recuperar procedimientos internos. La revisión de seguridad exige una administración auditable y controles contra entradas y salidas inseguras del modelo.
:::

## Lo que necesita saber

### Prefiera rutas administrativas gestionadas

El acceso administrativo es un control de seguridad de las cargas de trabajo porque un canal de mantenimiento puede convertirse en una vía de acceso a los datos o al control del sistema operativo. Systems Manager Session Manager proporciona acceso interactivo a los nodos gestionados sin abrir puertos entrantes, mantener hosts bastión ni administrar claves SSH. Utiliza permisos de Systems Manager y conectividad del agente. Los administradores siguen necesitando autorizaciones de alcance limitado, y el nodo debe cumplir los requisitos previos de Systems Manager.

Session Manager no se convierte automáticamente en una solución de auditoría por el simple hecho de evitar SSH. Configure el registro de sesiones y los controles de acceso para cumplir los requisitos de evidencia de la organización. Restrinja quién puede iniciar sesiones, qué instancias puede seleccionar y qué documentos de sesión puede usar. Considere si los usuarios pueden ejecutar comandos con privilegios después de conectarse. Una conexión restringida aún puede dar acceso amplio al host si la cuenta del sistema operativo tiene muchos privilegios.

EC2 Instance Connect ofrece otra ruta administrativa mediante flujos de conexión compatibles. Compare el requisito operativo y el entorno admitido. Si el requisito es el acceso interactivo centralizado sin puertos de administración entrantes y con registros de sesión gestionados, Session Manager es una opción adecuada. Si un equipo utiliza una ruta SSH compatible, Instance Connect puede proporcionar la entrega temporal de claves públicas para la conexión. En cualquiera de los casos, proteja la identidad que inicia la conexión y registre la sesión cuando sea necesario.

Un diseño de acceso seguro incluye procedimientos de emergencia, aprobación y revocación. Pruebe el procedimiento antes de que se produzca una interrupción. Confirme que los operadores puedan acceder a los nodos correctos y que los usuarios comunes no puedan hacerlo. Elimine la ruta del bastión solo después de validar la ruta de acceso gestionada y la supervisión.

### Proteja el perímetro de la carga de trabajo

El aislamiento en tiempo de ejecución, el mínimo privilegio, la accesibilidad de red y la observabilidad son factores importantes. La seguridad de EC2 depende en parte de la configuración del sistema operativo invitado y de los permisos del rol asociado. Los permisos de las tareas de contenedor deben mantenerse separados de los permisos de ejecución del servicio. El código de Lambda se ejecuta con su rol de ejecución, por lo que las rutas de código y las dependencias deben revisarse junto con el rol. No confíe en un único control perimetral para proteger un proceso comprometido.

En las aplicaciones sin servidor, revise los orígenes de eventos y los permisos de las funciones. Las políticas basadas en recursos pueden permitir que otros principales o servicios invoquen una función. Una conexión a una red privada puede controlar la conectividad con recursos privados, pero por sí sola no hace que sea segura la política de invocación pública de una función. Revise quién puede invocarla, qué puede llamar la función, qué datos gestiona y qué se registra.

### Aplique controles por capas a las aplicaciones de IA generativa

Una aplicación de IA generativa incorpora rutas de entrada y salida que pueden cruzar límites de confianza. La inyección de instrucciones puede hacer que un modelo trate contenido no confiable como instrucciones. Puede aparecer información confidencial en el contexto recuperado o en la salida del modelo. El uso inseguro de herramientas puede permitir que un modelo inicie acciones que excedan la autoridad del usuario. Estos son riesgos del diseño de la aplicación, por lo que la selección del modelo por sí sola no los resuelve.

Empiece con un modelo de amenazas: identifique a los usuarios, los puntos de conexión del modelo, las fuentes recuperadas, las herramientas, los secretos y los sistemas posteriores. Limite los datos que cada usuario puede recuperar y las acciones disponibles para cada herramienta. Separe la recuperación de solo lectura de las operaciones que modifican el estado. Exija autorización explícita y validación en el código convencional de la aplicación antes de ejecutar una llamada a una herramienta confidencial. Trate la salida del modelo como entrada no confiable cuando se utilice en un comando, una consulta, una URL o una decisión de política.

Utilice controles de entrada y salida adecuados para la aplicación, como filtrado, clasificación, fundamentación y revisión de acciones confidenciales. Mantenga las instrucciones del sistema separadas del contenido del usuario, pero no dé por sentado que la redacción de las instrucciones constituye un límite de seguridad. Registre suficientes metadatos de solicitudes y decisiones sobre herramientas para investigar abusos, y minimice la conservación de instrucciones y respuestas confidenciales. Pruebe casos adversariales y modos de fallo a medida que cambie la aplicación.

La guía de OWASP para aplicaciones de modelos de lenguaje grandes es una taxonomía de amenazas útil, pero el control debe corresponder a la arquitectura específica. Un sistema de recuperación necesita controles de acceso a los documentos recuperados, no solo una instrucción al modelo para que respete los permisos. Un asistente con herramientas necesita autorización del lado del servidor para cada acción de una herramienta, no solo un umbral de confianza del modelo.

## Cómo funciona en la práctica

El equipo de análisis primero inventaría sus nodos EC2 y confirma que estén gestionados por Systems Manager. Asigna a los operadores un rol que permite sesiones únicamente con instancias de producción aprobadas, configura los registros de sesión en el destino requerido y genera alertas sobre sesiones con privilegios. El equipo prueba la ruta con un operador común y una identidad de emergencia. Después deshabilita el acceso SSH entrante desde el bastión compartido, una vez confirmados los procedimientos de recuperación.

Para el asistente, el equipo limita la recuperación a los documentos a los que puede acceder el usuario solicitante. El modelo puede proponer una consulta para un informe, pero no puede enviar SQL arbitrario. El código de la aplicación convierte las solicitudes aprobadas en plantillas de consulta con parámetros y aplica la autorización del usuario antes de ejecutarlas. Si el modelo propone una llamada a una herramienta no admitida, la aplicación la rechaza y registra el motivo. Esto evita que una instrucción persuasiva otorgue nuevas facultades al modelo.

Antes del lanzamiento, el personal de seguridad prueba la inyección de instrucciones directa e indirecta, los intentos de recuperar registros de otro departamento, los argumentos de herramientas mal formados y las solicitudes para revelar credenciales. Confirma que no se incluyan secretos en las instrucciones, que los registros cumplan la política de conservación de datos y que las acciones confidenciales requieran la aprobación de una persona. Las pruebas se repiten después de cambiar los permisos de las herramientas o las fuentes de recuperación.

### Compare las opciones de acceso administrativo

| Método | Patrón de acceso | Principales preguntas de revisión |
| --- | --- | --- |
| Bastión con SSH | Ruta entrante a través de un host gestionado | Ciclo de vida de las claves, exposición de entrada, protección del host, registros de sesión |
| Systems Manager Session Manager | Sesión interactiva gestionada sin puertos entrantes | Estado de administración del nodo, selección mediante IAM, registro de sesiones, privilegios del sistema operativo |
| EC2 Instance Connect | Flujo SSH compatible con entrega temporal de claves | Autorización del principal, ruta de red, compatibilidad del host, evidencia de conexión |
| Claves SSH directas de larga duración | Credenciales persistentes en una ruta entrante | Almacenamiento de claves, rotación, alcance, exposición y deficiencias de auditoría |

### Haga que los controles fallen de forma segura

Un tiempo de espera del servicio de modelos no debe hacer que la aplicación omita la autorización. Una interrupción del filtro de contenido no debe exponer silenciosamente datos sin restricciones. Una interrupción del registro debe activar el comportamiento definido por la aplicación para las operaciones confidenciales. Defina explícitamente estos comportamientos y póngalos a prueba. La alternativa más segura puede ser permitir una operación de lectura de bajo riesgo y bloquear los cambios de estado, pero esa decisión debe derivarse del diseño de riesgos del sistema.

:::predict Verificación de evidencia: El equipo de análisis puede restringir Session Manager a instancias EC2 aprobadas y registrar las sesiones, mientras el asistente recupera únicamente los procedimientos operativos autorizados por los usuarios. ¿Qué debe verificar la revisión de seguridad antes de retirar el bastion?
Verifique la conectividad de los nodos administrados, los permisos de sesión y del sistema operativo con privilegios mínimos, la entrega de registros y el acceso de emergencia probado. Para el asistente, confirme la autorización de recuperación y la validación en el servidor de cada acción de herramienta; la redacción de las instrucciones por sí sola no puede imponer ninguno de esos límites.
:::

:::warning Errores comunes
- Eliminar un bastión antes de validar la conectividad de Systems Manager puede dejar sin acceso a quienes deben responder a incidentes. Pruebe primero las rutas comunes y de emergencia.
- Considerar inocuo el acceso a una sesión ignora los permisos del sistema operativo concedidos después del inicio de sesión. Restrinja tanto la conexión como los privilegios del host.
- Suponer que una conexión a una VPC bloquea la invocación pública confunde la salida de red con la autorización de la función. Revise las políticas de invocación de forma independiente.
- Confiar en las instrucciones de las instrucciones para evitar fugas de datos deja expuestos los datos recuperados y las herramientas. Aplique los controles de acceso en los servicios de la aplicación.
- Ejecutar directamente comandos o consultas generados convierte una salida no confiable en autoridad. Valide los argumentos estructurados y utilice operaciones restringidas.
- Registrar todas las instrucciones completas de forma predeterminada puede conservar datos confidenciales innecesariamente. Defina el valor para las investigaciones y los límites de conservación.
:::

:::exam-lens Enfoque del examen
- Elija un acceso administrativo gestionado que reduzca las rutas entrantes expuestas y facilite la auditoría.
- Identifique los requisitos previos de IAM y del nodo para una sesión administrativa.
- Revise la identidad en tiempo de ejecución y los límites de invocación de los servicios de cómputo.
- Reconozca los riesgos de inyección de instrucciones, autoridad excesiva de las herramientas y divulgación de datos confidenciales.
- Aplique autorización y validación del lado del servidor a las acciones iniciadas por el modelo.
:::

## Resumen

- Los canales administrativos necesitan mínimo privilegio, evidencia de auditoría y procedimientos de recuperación probados.
- Session Manager puede eliminar la necesidad de SSH entrante cuando los nodos y las identidades están configurados para ello.
- Los roles en tiempo de ejecución y las políticas de invocación siguen siendo importantes para las cargas de trabajo sin servidor.
- Las barreras de protección de la IA generativa deben aplicar los límites de datos y acciones fuera de las instrucciones del modelo.
- Valide el comportamiento ante fallos y vuelva a probar cuando cambien las fuentes de datos o las herramientas.
