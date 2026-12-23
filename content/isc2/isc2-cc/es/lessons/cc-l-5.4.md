---
id: cc-l-5.4
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-5.4
lang: es
title: 'Protección de activos: inventario, propiedad, seguridad física y manejo seguro'
summary: 'Cómo una organización protege sus activos: construir y mantener un inventario, asignar responsables, valorar y clasificar los activos, protegerlos físicamente (instalaciones, salas, dispositivos) y manejarlos de forma segura desde la compra hasta la baja.'
sources:
- url: https://csrc.nist.gov/glossary/term/asset
  title: Asset (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - asset
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-24
  expect:
  - cybersecurity framework
---

:::brief Discos retirados de servidores esperan una eliminación segura
Una consultora de ingeniería no puede responder la pregunta de auditoría de un cliente: "¿Cuántas laptops contienen los datos de nuestros proyectos, y dónde están?" Finanzas tiene una lista de compras, TI tiene un directorio de computadoras, y el área de instalaciones tiene otra lista separada de credenciales de acceso al edificio. Durante la auditoría, se encuentra una laptop en un taxi sin registro de a quién pertenecía, y la puerta de la sala de servidores está abierta sostenida por un extintor. El director general le pide al responsable de seguridad poner bajo control la protección de activos.
:::

## Proteger activos con inventario, propiedad, seguridad física y baja

### Qué es un activo

Un **activo** es cualquier cosa de valor para la organización: hardware (laptops, servidores, teléfonos, dispositivos de red), software y licencias, datos, recursos en la nube, instalaciones, personas e incluso la reputación. No se puede proteger lo que no se sabe que se tiene, así que la gestión de activos es la base de muchos otros controles. El Marco de Ciberseguridad de NIST ubica la gestión de activos al inicio de su función **Identificar**.

### Inventario de activos

Un **inventario** enumera los activos con sus datos clave:

- Identificador único (etiqueta de activo, número de serie).
- Tipo, modelo y configuración.
- **Responsable** (persona o equipo que rinde cuentas) y **usuario** (quien lo usa a diario).
- Ubicación (física o región de la nube).
- Clasificación de los datos que contiene y su criticidad.
- Estado (en almacén, en uso, en reparación, dado de baja) y fechas.

Los inventarios deben **automatizarse** cuando sea posible, usando herramientas de descubrimiento, gestión de endpoints y APIs de la nube, y **conciliarse** con regularidad con las compras y los escaneos de red. Los dispositivos desconocidos en la red, o la **TI en la sombra** como los servicios en la nube no aprobados, son un riesgo.

### Propiedad y valor

Cada activo necesita un **responsable** que decida su clasificación, apruebe el acceso y acepte los riesgos. Los activos se valoran según su importancia para el negocio (costo de reemplazo, impacto si se pierden o se exponen). El valor y la clasificación determinan cuánta protección recibe un activo.

### Seguridad física

Los controles físicos protegen los activos contra el robo, el daño y el acceso no autorizado.

- **Instalaciones y perímetro**: cercas, iluminación, portones, guardias, letreros (disuasivo).
- **Acceso al edificio**: lectores de credenciales, recepción, registro de visitantes y acompañamiento, **esclusas (mantraps)**, es decir, dos puertas en las que solo se abre una a la vez, para impedir el tailgating.
- **Áreas seguras**: salas de servidores y de archivos cerradas con acceso limitado a personas nombradas, entrada registrada, cámaras y alarmas en las puertas sostenidas abiertas.
- **Controles ambientales**: detección y supresión de incendios adecuada para equipos electrónicos, control de temperatura y humedad, sensores de inundación, UPS y generadores.
- **Seguridad de los dispositivos**: candados de cable, gabinetes cerrados, política de escritorio limpio, filtros de privacidad para pantalla, pantallas bloqueadas cuando no hay nadie.

La seguridad física también abarca la **seguridad de las personas**: primero está la vida, así que las puertas deben permitir la salida en emergencias (a prueba de fallos, *fail-safe*), mientras que algunas puertas de seguridad permanecen cerradas si se corta la energía (*fail-secure*).

### Manejo seguro a lo largo del ciclo de vida del activo

1. **Adquisición**: comprar a proveedores confiables, verificar la integridad y registrar en el inventario antes de usar.
2. **Despliegue**: configurar desde una línea base segura, cifrar, asignar responsable y usuario.
3. **Uso y mantenimiento**: parchear, monitorizar, dar seguimiento a las reparaciones. Los proveedores de reparación deben cumplir las reglas de manejo de datos; retirar o borrar las unidades si es necesario.
4. **Traslado**: registrar las transferencias entre personas y sitios; usar transporte seguro para los medios sensibles.
5. **Pérdida o robo**: reportar de inmediato; bloqueo o borrado remoto; evaluar la exposición de datos.
6. **Retiro**: sanitizar o destruir el almacenamiento, actualizar el inventario y conservar los certificados.

### Dispositivos móviles y trabajo remoto

Las laptops y los teléfonos salen del edificio. La **gestión de dispositivos móviles (MDM)** puede imponer cifrado, bloqueos de pantalla y actualizaciones, localizar los dispositivos y borrarlos a distancia. El personal debe saber cómo reportar rápido un dispositivo perdido.

### Manejo de medios

Los medios extraíbles (memorias USB, discos externos, cintas de respaldo) deben etiquetarse con su clasificación, cifrarse, guardarse de forma segura y registrarse cuando se mueven. Muchas organizaciones restringen o bloquean el almacenamiento USB mediante política y control técnico.

### Listas de activos críticos

No todos los activos son iguales. Las organizaciones mantienen una lista corta de **activos críticos**: los sistemas y datos cuya pérdida detendría el negocio o causaría un daño grave. Para la consultora podrían ser el servidor de archivos de proyectos, el servicio de correo y el sistema financiero. Los activos críticos reciben los controles más fuertes, los objetivos de recuperación más cortos en el análisis de impacto en el negocio y la primera atención en un incidente. La lista vincula la gestión de activos con la planificación de continuidad y la evaluación de riesgos.

### Cadena de suministro e integridad del hardware

Los activos pueden verse comprometidos antes de llegar. Comprar hardware y software a proveedores autorizados, comprobar que el empaque esté intacto y verificar las descargas de software con hashes o firmas publicados reduce el riesgo de dispositivos manipulados o de actualizaciones maliciosas.

### Activos de software y licencias

El software también es un activo. Llevar el registro del software instalado y de las licencias ayuda a encontrar programas no aprobados o sin soporte que ya no reciben actualizaciones de seguridad, y evita riesgos legales por copias sin licencia.

```oca-lab
{
  "id": "cc-l-5-4-asset-disposal",
  "type": "branch",
  "title": "Seleccionar una ruta segura de eliminación de almacenamiento",
  "prompt": "Finanzas retira tres discos cifrados que contuvieron registros confidenciales de nómina. Decida cómo gestionarlos.",
  "trademark": "Simulación en navegador alineada con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Los discos contienen datos confidenciales y no se reutilizarán. ¿Qué debe guiar la eliminación?",
      "choices": [
        {
          "label": "Seguir la política de clasificación con saneamiento aprobado o destrucción física y conservar constancia",
          "next": "inventory",
          "verdict": "best",
          "outcome": "Los datos quedan irrecuperables con registro auditable",
          "explain": "La fuerza de la eliminación debe coincidir con la sensibilidad de los datos y generar evidencia."
        },
        {
          "label": "Dar formato rápido y depositar los discos en el reciclaje estándar",
          "verdict": "avoid",
          "outcome": "Los registros confidenciales pueden seguir siendo recuperables",
          "explain": "Un formato estándar no sanea de forma segura los soportes sensibles."
        }
      ]
    },
    "inventory": {
      "prompt": "El proveedor entrega un certificado de destrucción. ¿Qué cierra el ciclo de vida del activo?",
      "choices": [
        {
          "label": "Actualizar el inventario de activos y adjuntar el certificado para retención de auditoría",
          "verdict": "best",
          "outcome": "La propiedad, el estado de baja y la evidencia quedan alineados",
          "explain": "Un inventario preciso demuestra que los activos retirados ya no están expuestos."
        },
        {
          "label": "Dejar los discos marcados como activos en la hoja de inventario",
          "verdict": "avoid",
          "outcome": "Los auditores no pueden conciliar activos físicos con registros",
          "explain": "El inventario debe reflejar el estado real hasta la desactivación final."
        }
      ]
    }
  }
}
```

## Ajustar el método de saneamiento a la sensibilidad y reutilización

El plan del responsable de seguridad:

```text
Inventario
  - Un solo registro de activos; la gestión de endpoints alimenta automáticamente las laptops
  - Etiquetas de activo en todo el hardware; conciliación mensual: compras vs. registro
    vs. dispositivos vistos en la red
  - Recursos en la nube listados mediante las APIs del proveedor; etiqueta de responsable obligatoria
Propiedad: cada activo tiene responsable + usuario; se anota la clasificación de los datos de proyectos
Física
  - Sala de servidores: acceso con credencial para 4 personas nombradas, registro de entradas, cámara,
    alarma en la puerta si se sostiene abierta más de 30 s (se quitó el extintor)
  - Registro en recepción, credenciales de visitante, acompañamiento; revisiones mensuales de escritorio limpio
Dispositivos
  - MDM en laptops y teléfonos: cifrado, PIN, borrado remoto, localización
  - Dispositivo perdido: reportarlo a TI en 1 hora; borrado remoto; ticket de incidente
Retiro: borrado certificado o trituración; certificado vinculado al registro del activo
```

### Responder al cliente

Dos meses después, el registro muestra 142 laptops, de las cuales 37 tienen sincronizada la carpeta del proyecto del cliente, con sus usuarios y las fechas de la última conexión. La laptop del taxi se identifica por su número de serie con un antiguo empleado; su disco estaba cifrado, así que el incidente se cierra como pérdida sin exposición de datos.

### Encontrar la TI en la sombra

La conciliación encuentra nueve dispositivos en la red que no están en el registro, entre ellos un NAS personal que un equipo compró para compartir archivos grandes. Se reemplaza por un recurso compartido aprobado y administrado.

:::predict ¿Por qué no basta vaciar la papelera del sistema operativo antes de donar un portátil retirado?
El borrado simple suele dejar los datos recuperables en el disco; antes de reutilizar o desechar hace falta saneamiento o destrucción segura.
:::

:::warning No desechar dispositivos retirados con un borrado simple de archivos
- **Listas separadas** en finanzas, TI e instalaciones que nunca coinciden.
- **Activos sin responsable.**
- **Olvidar los activos de nube y de software** en el inventario.
- **Controles digitales fuertes pero controles físicos débiles**, como puertas de sala de servidores abiertas.
- **Actualizar el inventario una sola vez al año.**
:::

:::exam-lens Elegir controles físicos y métodos de eliminación por activo
- Explicar por qué un inventario de activos es fundamental y qué registra.
- Describir la propiedad, la valoración y la clasificación de los activos.
- Describir los controles de seguridad física para instalaciones, salas y dispositivos.
- Describir el manejo seguro a lo largo del ciclo de vida del activo, incluidas la pérdida y la eliminación.

Puntos clave:

- Los activos incluyen hardware, software, datos, recursos en la nube, instalaciones y personas.
- Un inventario preciso, automatizado y conciliado sustenta los demás controles.
- Los responsables deciden la clasificación y aceptan el riesgo.
- Los controles físicos se superponen: perímetro, acceso, áreas seguras, entorno y dispositivos.
- Maneje los activos de forma segura desde la compra hasta la eliminación sanitizada.
:::
