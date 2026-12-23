---
id: cc-l-4.3
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-4.3
lang: es
title: 'Seguridad en la nube: modelos de servicio y de despliegue, responsabilidad compartida y riesgos comunes'
summary: La definición de computación en la nube de NIST (características esenciales, modelos de servicio y de despliegue), quién protege qué según el modelo de responsabilidad compartida, y los riesgos comunes de la nube (configuración incorrecta, identidad débil, exposición de datos, servicios de IA) con sus controles.
sources:
- url: https://csrc.nist.gov/pubs/sp/800/145/final
  title: SP 800-145, The NIST Definition of Cloud Computing (NIST)
  checked: 2026-12-23
  expect:
  - cloud computing
  - essential characteristics
- url: https://csrc.nist.gov/glossary/term/cloud_computing
  title: Cloud computing (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - cloud computing
- url: https://csrc.nist.gov/glossary/term/software_as_a_service
  title: Software as a service (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - software
---

:::brief Un bucket en la nube mal configurado expone archivos de clientes
Una agencia de viajes traslada su sistema de reservas, su correo y su almacenamiento de archivos a la nube a lo largo de seis meses. Luego, un investigador de seguridad le escribe: un bucket de almacenamiento con 80.000 escaneos de pasaportes está abierto a internet. El equipo de soporte del proveedor de nube responde que su plataforma es segura y que la configuración del bucket fue una elección del cliente. El director general de la agencia está confundido: "Pensé que el proveedor de nube se encargaba de la seguridad." Al nuevo responsable de seguridad se le pide explicar quién es responsable de qué, y evitar que vuelva a pasar.
:::

## Comparar modelos de servicio, despliegue y responsabilidad compartida

### Qué es la computación en la nube

NIST SP 800-145 define la **computación en la nube** como un modelo que permite el acceso a la red, bajo demanda y de forma cómoda, a un conjunto compartido de recursos de computación configurables que pueden aprovisionarse y liberarse rápidamente con un esfuerzo de gestión mínimo.

### Cinco características esenciales

1. **Autoservicio bajo demanda**: los clientes aprovisionan los recursos por sí mismos, sin interacción humana con el proveedor.
2. **Acceso amplio a la red**: los servicios están disponibles por la red desde muchos tipos de dispositivos.
3. **Agrupación de recursos**: el proveedor atiende a muchos clientes (**multiinquilino**) con recursos compartidos.
4. **Elasticidad rápida**: los recursos se escalan hacia arriba y hacia abajo con rapidez, a menudo de forma automática.
5. **Servicio medido**: el uso se mide, así que los clientes pagan por lo que usan.

### Modelos de servicio

- **Infraestructura como servicio (IaaS)**: el proveedor suministra máquinas virtuales, almacenamiento y redes. El cliente gestiona el sistema operativo, el middleware, las aplicaciones y los datos. Ejemplo: ejecutar sus propios servidores en máquinas virtuales de la nube.
- **Plataforma como servicio (PaaS)**: el proveedor gestiona la infraestructura y la plataforma (sistema operativo, entorno de ejecución, motor de base de datos). El cliente gestiona las aplicaciones y los datos. Ejemplo: una base de datos administrada o un servicio de alojamiento de aplicaciones.
- **Software como servicio (SaaS)**: el proveedor entrega una aplicación completa. El cliente gestiona sus datos, sus usuarios y su configuración. Ejemplo: correo electrónico y suites ofimáticas en línea.

### Modelos de despliegue

- **Nube pública**: servicios ofrecidos al público general por un proveedor, en infraestructura compartida.
- **Nube privada**: usada por una sola organización, en sus instalaciones o alojada.
- **Nube comunitaria**: compartida por organizaciones con requisitos comunes, como las agencias gubernamentales.
- **Nube híbrida**: combinación de dos o más de estos modelos, con datos y aplicaciones que se mueven entre ellos.
- **Multinube** (no es un modelo de NIST, pero es común): usar servicios de varios proveedores públicos.

### Responsabilidad compartida

En todos los modelos, la seguridad es **compartida** entre el proveedor y el cliente:

- El **proveedor** siempre es responsable de los centros de datos físicos, el hardware y la infraestructura central de la nube.
- El **cliente** siempre es responsable de sus **datos**, de sus **identidades y accesos** y de cómo **configura** los servicios que usa.
- Entre ambos, la responsabilidad cambia según el modelo: en IaaS el cliente aplica los parches del sistema operativo; en PaaS lo hace el proveedor; en SaaS el proveedor gestiona la aplicación completa.

El bucket abierto es responsabilidad del cliente: el proveedor construyó un servicio de almacenamiento seguro, pero el cliente eligió el acceso público.

### Riesgos comunes en la nube

- **Configuración incorrecta**: almacenamiento público, puertos de gestión abiertos, registros desactivados. Es una causa frecuente de exposición de datos en la nube.
- **Gestión de identidades y accesos débil**: sin MFA, roles demasiado amplios, claves de acceso filtradas en repositorios de código.
- **Interfaces y API inseguras**: API expuestas sin autenticación ni límites de solicitudes.
- **Exposición y residencia de datos**: datos almacenados en la región equivocada o compartidos con demasiadas personas.
- **Secuestro de cuentas**: las credenciales de administrador robadas dan control sobre todo.
- **Falta de visibilidad**: TI en la sombra y recursos desconocidos.
- **Dependencia de un proveedor y fallo del proveedor**: depender de la disponibilidad y de los términos de un solo proveedor.
- **Servicios de IA**: los datos enviados a servicios de IA en la nube pueden almacenarse o usarse más allá de lo que espera la organización; la inyección de instrucciones (prompt injection) puede hacer que las aplicaciones de IA filtren datos.

### Controles de seguridad en la nube

- **Gestión de identidades y accesos (IAM) sólida**: MFA, roles de mínimo privilegio, ninguna clave de larga duración, revisión periódica.
- **Cifrado** en reposo y en tránsito, con gestión de claves (claves administradas por el proveedor o por el cliente).
- **Líneas base de configuración segura** y herramientas de **gestión de la postura de seguridad en la nube (CSPM)** que detectan configuraciones incorrectas.
- **Registro y monitorización** de las acciones administrativas y del acceso a los datos.
- **Controles de red**: puntos finales privados, grupos de seguridad, sin acceso público por defecto.
- **Contratos y garantías**: acuerdos de nivel de servicio, condiciones de tratamiento de datos, informes de auditoría del proveedor (como certificados SOC 2 o ISO/IEC 27001), derecho a auditar y planes de salida.
- **Copias de seguridad** independientes de una sola cuenta o región.

### Planificar la salida de la nube

Los contratos deben indicar cómo se devuelven y se eliminan los datos si la organización deja al proveedor, para que la salida no se convierta en un riesgo de datos por sí misma.

```oca-walkthrough
{
  "id": "cc-l-4-3-shared-responsibility",
  "mode": "flow",
  "platform": "Cloud Security Model",
  "title": "Control cambiante en el modelo de responsabilidad compartida",
  "caption": "Al pasar de IaaS a SaaS, el proveedor gestiona más infraestructura mientras datos e identidad permanecen bajo el cliente.",
  "trademark": "Diagrama ilustrativo alineado con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "nodes": [
    {
      "id": "iaas",
      "label": "IaaS",
      "sub": "El cliente parchea SO y apps"
    },
    {
      "id": "paas",
      "label": "PaaS",
      "sub": "El proveedor gestiona SO"
    },
    {
      "id": "saas",
      "label": "SaaS",
      "sub": "El proveedor opera la app"
    },
    {
      "id": "cust",
      "label": "Siempre el cliente",
      "sub": "Datos, IAM y clasificación"
    }
  ],
  "steps": [
    {
      "label": "1. Alcance en IaaS",
      "note": "El proveedor asegura los hosts físicos; el cliente configura parches del SO, redes y aplicaciones.",
      "activeNodes": [
        "iaas"
      ]
    },
    {
      "label": "2. Alcance en PaaS",
      "note": "El proveedor mantiene SO y entorno de ejecución; el cliente protege código y configuración.",
      "activeNodes": [
        "paas"
      ]
    },
    {
      "label": "3. Alcance en SaaS",
      "note": "El proveedor opera la plataforma; el cliente gestiona inquilinos, roles y permisos.",
      "activeNodes": [
        "saas"
      ]
    },
    {
      "label": "4. Deber constante del cliente",
      "note": "En todo modelo, el cliente conserva la propiedad de datos, identidades y políticas de acceso.",
      "activeNodes": [
        "cust"
      ]
    }
  ]
}
```

## Verificar quién protege datos, identidad, sistema operativo y hardware

La respuesta del responsable de seguridad:

```text
Inmediato
  - Bloquear el acceso público al bucket; activar "bloquear acceso público" en toda la cuenta
  - Revisar los registros de acceso: quién descargó qué y cuándo (evaluación de la brecha)
  - Notificar al delegado de protección de datos para decidir sobre la notificación de la brecha
Mapa de responsabilidades (compartido con la dirección)
  Sistema de reservas (VM IaaS): la agencia aplica parches al SO, configura el cortafuegos, los datos y la IAM
  Correo (SaaS): el proveedor ejecuta la aplicación; la agencia gestiona usuarios, MFA y configuración de compartición
  Servicio administrado de almacenamiento de objetos: el proveedor opera la infraestructura; la agencia define el acceso
Controles continuos
  - MFA para todos los administradores de la nube; eliminar 14 claves de acceso sin uso
  - Herramienta CSPM: análisis diario, alertas por almacenamiento público o puertos abiertos
  - Cifrado en reposo con claves administradas por el cliente para los escaneos de pasaportes
  - Registro de todo acceso a datos en una cuenta de seguridad separada
  - Política de IA: ningún dato de pasaportes ni de clientes en herramientas públicas de IA
  - Revisar cada año el informe SOC 2 del proveedor
```

### Explicárselo al director

El responsable dibuja una tabla sencilla: filas del proveedor (edificios, hardware, software de plataforma) y filas de la agencia (datos, usuarios, configuración). El bucket abierto está en las filas de la agencia. El director entiende ahora que pasar a la nube trasladó el trabajo del hardware, pero no el deber de proteger los datos de los clientes.

### Evitar que se repita

La herramienta CSPM marca dos configuraciones riesgosas más en su primera semana: una base de datos con una dirección IP pública y el registro desactivado en una región. Ambas se corrigen en menos de un día.

Para cada servicio, documente la capa que gestiona el proveedor, la tarea del cliente, la persona responsable y la evidencia que se revisará. En almacenamiento administrado de objetos, el proveedor opera la infraestructura, pero el cliente controla identidades, permisos, acceso público, retención y clasificación. Antes de migrar datos reales, pruebe con un objeto no sensible: una identidad autorizada debe leerlo, una solicitud sin autenticar debe ser rechazada y el acceso debe aparecer en el registro de auditoría. Revise la consola o API y conserve una fecha de revisión; una afirmación general del proveedor no demuestra que la configuración del cliente sea segura. Si un bucket sensible queda expuesto, preserve los registros y avise a privacidad o respuesta a incidentes para evaluar el alcance, las obligaciones y las notificaciones. El registro también debe identificar el informe de garantía del proveedor y las pruebas de devolución y eliminación de datos al cerrar el contrato.

:::predict En una aplicación SaaS, ¿quién suele gestionar la clasificación de datos, permisos de usuario y políticas MFA?
El cliente sigue siendo responsable de sus datos, identidades y configuración de acceso incluso en SaaS.
:::

:::warning No asumir que el proveedor en la nube protege su configuración de datos
- **Creer que el proveedor se encarga de toda la seguridad.** Los datos, el acceso y la configuración son siempre responsabilidad del cliente.
- **Confundir los modelos de servicio.** En IaaS el cliente aplica los parches del SO; en PaaS y SaaS no.
- **Dejar configuraciones predeterminadas o públicas** en el almacenamiento y las bases de datos.
- **Guardar claves de acceso en el código.**
- **Ignorar los contratos y los planes de salida** al elegir un proveedor.
:::

:::exam-lens Asignar responsabilidades de seguridad entre IaaS, PaaS y SaaS
- Recordar las características esenciales de la computación en la nube según NIST.
- Distinguir IaaS, PaaS y SaaS, y los modelos de despliegue.
- Aplicar el modelo de responsabilidad compartida a un escenario.
- Identificar los riesgos comunes de la nube y los controles para cada uno.

Puntos clave:

- La computación en la nube es bajo demanda, accesible por red, agrupada, elástica y medida.
- IaaS, PaaS y SaaS trasladan cada vez más gestión al proveedor, en ese orden.
- Pública, privada, comunitaria e híbrida son los modelos de despliegue de NIST.
- Los clientes siempre son dueños de sus datos, sus identidades y su configuración.
- La configuración incorrecta y la gestión de identidades débil son los principales riesgos en la nube; CSPM, MFA, cifrado y registro los reducen.
:::
