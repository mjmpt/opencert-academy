---
id: cissp-l-5.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.1
lang: es
title: Controlar el acceso físico y lógico a los activos
summary: Control de acceso a la información, los sistemas, los dispositivos, las instalaciones y las aplicaciones, basado en sujetos y objetos,
  desde la identificación hasta la rendición de cuentas, el mínimo privilegio y un único ciclo de vida de identidades para el acceso físico y
  lógico.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/access_control
  title: Access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - access control
- url: https://csrc.nist.gov/glossary/term/physical_access_control
  title: Physical access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - physical access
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
Una auditoría interna en una empresa de logística revisa cómo se gestionan las bajas. Elige diez contratistas que se fueron en el último trimestre. En siete de ellos, la cuenta de VPN se desactivó a tiempo. Pero cuatro de los diez siguen teniendo credenciales de acceso que funcionan para el centro de datos, y dos todavía pueden iniciar sesión en la aplicación de gestión de almacén, que usa sus propias cuentas locales. El sistema de credenciales depende de instalaciones, la VPN de TI y la aplicación del equipo de almacén. Ninguno de ellos compara sus listas. El plan de respuesta del CISO tiene que cubrir el acceso a todo tipo de activos y vincularlo a un único ciclo de vida de identidades, para que "baja" signifique lo mismo en todos los sistemas.
:::

## Lo que necesita saber
### Sujetos, objetos y acceso

El control de acceso decide si un **sujeto** puede realizar una acción sobre un **objeto**. Un sujeto es una entidad activa: una persona, un proceso, un dispositivo o un servicio. Un objeto es un recurso pasivo: un archivo, una tabla de base de datos, un servidor, una función de una aplicación o una sala. La acción puede ser leer, escribir, ejecutar, borrar, abrir o entrar. NIST define el control de acceso como el proceso de conceder o denegar solicitudes específicas para obtener y usar información y servicios relacionados, y para entrar en instalaciones físicas concretas. Esa definición ya cubre los dos ámbitos: el lógico y el físico.

### La cadena del control de acceso

Cada decisión de acceso se apoya en cuatro pasos, a menudo abreviados como **IAAA**:

| Paso | Pregunta | Ejemplos |
|---|---|---|
| Identificación | ¿Quién dice ser? | Nombre de usuario, número de credencial, asunto del certificado |
| Autenticación | ¿Puede demostrarlo? | Contraseña más app de autenticación, credencial más PIN, huella dactilar |
| Autorización | ¿Qué puede hacer? | Pertenencia a un grupo, rol, nivel de acceso a una puerta |
| Rendición de cuentas | ¿Podemos rastrear lo que usted hizo? | Registros, pistas de auditoría, grabaciones de cámara |

La rendición de cuentas depende de identidades únicas. Las cuentas compartidas y las credenciales compartidas rompen la cadena, porque una entrada de registro ya no apunta a una sola persona.

### Tipos de activos y sus controles

El examen agrupa los activos en cinco tipos. Cada uno necesita control de acceso, pero los mecanismos cambian.

- **Información**: permisos de archivos y carpetas, concesiones en bases de datos, seguridad a nivel de fila, cifrado con claves controladas, gestión de derechos digitales que acompaña al documento, y etiquetas que determinan las reglas de manejo.
- **Sistemas**: inicios de sesión en servidores, consolas de nube, hipervisores y dispositivos de red; control de los derechos de administrador local; gestión de accesos privilegiados (PAM) para los administradores.
- **Dispositivos**: autenticación del propio dispositivo con certificados o 802.1X, gestión de dispositivos móviles (MDM) que exige cifrado y bloqueo de pantalla, seguridad de puertos en los conmutadores y control de los medios extraíbles.
- **Instalaciones**: credenciales, PIN, biometría, guardias, registro de visitantes, reglas de acompañamiento y esclusas de control de acceso para las salas sensibles.
- **Aplicaciones**: roles y permisos dentro de la aplicación, claves de API y tokens, tiempos de espera de sesión y protección de las funciones de administración.

### Mínimo privilegio y necesidad de conocer

El **mínimo privilegio** significa que un sujeto recibe solo los permisos necesarios para su tarea, y solo durante el tiempo que los necesita. La **necesidad de conocer** añade una dimensión de datos: incluso alguien con la autorización o el rol adecuados solo ve la información que necesita para el trabajo actual. Ambos principios se aplican a las puertas tanto como a los archivos: una persona de limpieza necesita acceder a las oficinas por la noche, pero no a la sala de servidores.

### El acceso físico y lógico convergen

Cada vez más organizaciones alimentan una única fuente de identidad, normalmente a partir de los registros de RR. HH., tanto los sistemas de TI como el sistema de acceso físico. Cuando termina el registro de RR. HH., se acaban a la vez la credencial y las cuentas. Algunas usan una sola credencial para ambas cosas, como una tarjeta inteligente que abre puertas e inicia sesión en las estaciones de trabajo. La convergencia también mejora la detección: un inicio de sesión en la VPN desde el extranjero de una persona que había fichado en la oficina diez minutos antes es una alerta muy fuerte.

### Administración centralizada y descentralizada

| Modelo | Cómo funciona | Ventaja | Riesgo |
|---|---|---|---|
| Centralizado | Un equipo o un sistema gestiona el acceso a muchos recursos | Coherencia, revocación rápida, auditoría clara | Cuello de botella; punto único de fallo |
| Descentralizado | Cada propietario de sistema gestiona su propio acceso | Conocimiento local, rapidez | Incoherencia, cuentas huérfanas |
| Híbrido | Identidad central, decisiones de permisos locales por parte de los propietarios | Equilibrio entre ambos | Necesita responsabilidades claras |

El escenario de la auditoría muestra el riesgo del modelo descentralizado: tres equipos, tres listas y ningún evento único de baja.

## Cómo funciona en la práctica

### El plan del CISO

```text
1. Fuente autorizada: el sistema de RR. HH. alimenta la plataforma de identidad
   para los empleados; el sistema de gestión de proveedores la alimenta para
   los contratistas (con fechas de fin).
2. Destinos conectados: directorio y SSO, VPN, sistema de credenciales, app
   de almacén (pasada a SSO; cuentas locales eliminadas salvo una cuenta de
   emergencia).
3. Evento de baja: fecha de fin del contrato o despido en RR. HH. desactiva
   la identidad -> todas las cuentas y credenciales conectadas se desactivan
   en una hora.
4. Conciliación mensual: comparar los titulares de credenciales y las cuentas
   de la app con la plataforma de identidad; toda cuenta sin propietario se
   desactiva.
5. Registro: eventos de credenciales e inicios de sesión enviados al SIEM;
   alerta por accesos posteriores a la fecha de baja y por combinaciones
   imposibles de credencial y acceso remoto.
```

### Asignar cada tipo de activo a su propietario del control

| Tipo de activo | Ejemplo | Control | Propietario |
|---|---|---|---|
| Información | Carpeta de contratos de clientes | Permisos por grupo según roles | Propietario de los datos (director comercial) |
| Sistemas | Servidores del almacén | PAM con cuentas de administrador nominales | Operaciones de TI |
| Dispositivos | Escáneres de mano | Certificados de dispositivo, MDM | Equipo de TI para usuarios finales |
| Instalaciones | Centro de datos | Credencial más PIN, esclusa | Seguridad de instalaciones |
| Aplicaciones | Gestión de almacén | Roles de SSO, sin usuarios locales | Propietario de la aplicación |

:::predict Los registros de RR. HH. indican que un supervisor de almacén se fue ayer, pero el sistema de credenciales y la aplicación del almacén todavía muestran acceso activo. ¿Qué debería hacer primero el equipo de identidad?
Trate el registro de RR. HH. como el evento autoritativo de baja y desactive de inmediato la identidad central de la persona. Revoque las sesiones activas y desactive las cuentas conectadas, incluida la aplicación del almacén y la credencial de acceso físico. Conserve los registros necesarios para una auditoría y siga el proceso de retención de evidencia de la organización. Después, concilie los sistemas conectados para averiguar por qué no se completó el flujo habitual. El registro del incidente debe incluir la hora del evento, los sistemas revisados, las medidas tomadas, los operadores responsables y cualquier acceso observado después de la baja. No resuelva la discrepancia borrando todos los registros ni suponiendo que el lector de credenciales está actualizado. La plataforma de identidad puede coordinar la revocación, pero hay que confirmar el resultado en cada destino porque los conectores pueden fallar o puede haber cuentas locales. Asigne una persona responsable y una fecha límite para corregir la conexión fallida y luego pruebe el proceso de baja con una identidad de prueba aprobada. Una prueba satisfactoria debe demostrar tanto la desactivación oportuna como un resultado rastreable en cada sistema conectado.
:::

```oca-lab
{
  "id": "cissp-5-1-lifecycle-branch-v1",
  "type": "branch",
  "title": "Resolver una brecha en el ciclo de vida del acceso",
  "start": "disable",
  "nodes": {
    "disable": {
      "prompt": "RR. HH. confirma que una persona dejó la empresa, pero la aplicación del almacén todavía muestra una cuenta activa. ¿Qué debería hacer el equipo de identidad?",
      "choices": [
        {
          "label": "Desactivar la identidad central, revocar las sesiones y verificar que la cuenta de la aplicación esté desactivada.",
          "verdict": "best",
          "outcome": "El acceso queda contenido y el fallo del conector puede rastrearse.",
          "explain": "El evento autoritativo de baja debe activar la revocación en los destinos conectados.",
          "next": "repair"
        },
        {
          "label": "Esperar a la próxima revisión mensual de accesos.",
          "verdict": "avoid",
          "outcome": "La persona que dejó la empresa conserva el acceso mientras se espera la revisión.",
          "explain": "La revisión periódica no sustituye al procesamiento oportuno de las bajas."
        }
      ]
    },
    "repair": {
      "prompt": "El conector de la aplicación no pudo desactivar la cuenta. ¿Qué debería hacer el equipo después de contener el acceso manualmente?",
      "choices": [
        {
          "label": "Cerrar el ticket porque la identidad central está desactivada.",
          "verdict": "avoid",
          "outcome": "Una cuenta local de la aplicación podría seguir activa sin una persona responsable.",
          "explain": "El estado central no demuestra que todos los destinos hayan completado la revocación."
        },
        {
          "label": "Asignar una persona responsable, corregir el conector y probar el flujo de baja.",
          "verdict": "best",
          "outcome": "El fallo subyacente se corrige y se comprueba con evidencia.",
          "explain": "Una prueba controlada confirma el ciclo de vida en los sistemas conectados."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Gestionar el acceso físico y lógico en silos separados.** Las personas que se van conservan credenciales o cuentas; conecte ambos a una única fuente de identidad.
- **Permitir cuentas o credenciales compartidas.** Destruyen la rendición de cuentas.
- **Olvidar las cuentas locales de las aplicaciones.** Las aplicaciones fuera de SSO son donde se esconden las cuentas huérfanas.
- **Conceder acceso "por si acaso".** Los derechos excesivos violan el mínimo privilegio y crecen con el tiempo.
- **Ignorar las fechas de fin de los contratistas.** Los contratistas necesitan fechas de fin en el sistema de identidad para que el acceso caduque automáticamente.
- **Registrar sin revisar.** La rendición de cuentas requiere que alguien mire los registros y actúe en consecuencia.
:::

:::exam-lens Enfoque del examen
- Explique los sujetos, los objetos y la cadena de identificación, autenticación, autorización y rendición de cuentas.
- Elija controles de acceso para la información, los sistemas, los dispositivos, las instalaciones y las aplicaciones.
- Aplique el mínimo privilegio y la necesidad de conocer al acceso físico y lógico.
- Explique la ventaja de converger el acceso físico y lógico en un único ciclo de vida de identidades.
- Compare la administración de accesos centralizada y descentralizada.
:::

## Resumen

- El control de acceso regula cómo los sujetos actúan sobre los objetos, tanto en TI como en los espacios físicos.
- La identificación, la autenticación, la autorización y la rendición de cuentas forman una única cadena.
- Cada tipo de activo tiene sus propios mecanismos, pero se rige por los mismos principios.
- El mínimo privilegio y la necesidad de conocer limitan tanto los derechos como la exposición de los datos.
- Una única fuente autorizada de identidad debería gestionar las credenciales y las cuentas a la vez.
- Las identidades únicas y los registros revisados hacen que la rendición de cuentas sea real.
