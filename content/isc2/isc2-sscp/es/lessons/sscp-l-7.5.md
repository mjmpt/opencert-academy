---
id: sscp-l-7.5
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-7.5
lang: es
title: Entornos virtuales seguros y plataformas de contenedores
summary: Los hipervisores deben aislar inquilinos mientras hosts, imágenes y redes necesitan reforzado. La proliferación de máquinas virtuales
  y la exposición de instantáneas crean rutas ocultas de ataque y de datos. La seguridad de contenedores añade procedencia de imágenes, límites
  de ejecución y separación del orquestador. Los planos de gestión de la virtualización son activos críticos que exigen autenticación fuerte.
  Los controles de ciclo de vida cubren aprobación de imágenes, parcheo, migración y eliminación verificada.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/125/b/final
  title: NIST SP 800-125B, Secure Virtual Network Configuration for VM Protection (NIST)
  checked: 2026-12-10
  expect:
  - Secure Virtual Network Configuration for Virtual Machine (VM) Protection
- url: https://csrc.nist.gov/pubs/sp/800/190/final
  title: NIST SP 800-190, Application Container Security Guide (NIST)
  checked: 2026-12-10
  expect:
  - Application Container Security Guide
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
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
Un estudio de diseño ejecuta proyectos de clientes en máquinas virtuales en un host, guarda años de instantáneas en una carpeta compartida, y permite que las construcciones de contenedores descarguen imágenes públicas sin revisión. Una cliente pregunta si los datos del proyecto están aislados de otras clientes, y la persona líder del estudio no puede explicar el acceso a instantáneas ni los orígenes de las imágenes. Esta lección cubre la seguridad de la virtualización desde el aislamiento del hipervisor hasta las cadenas de suministro de contenedores, para que la infraestructura compartida gane confianza mediante controles y no mediante diagramas.
:::

## Lo que necesita saber

### Reforzado del hipervisor y del host

La virtualización separa cargas con un hipervisor que controla el acceso al hardware de los invitados. El host y el hipervisor se convierten en raíces de confianza: parchéalos con prontitud, restringe las interfaces de gestión a redes protegidas, autentica con fuerza a las administraciones, minimiza los servicios del host, y cifra discos del host y copias que contienen muchos invitados. El aislamiento de invitados depende de una emulación correcta de dispositivos, límites de recursos y correcciones del hipervisor para vulnerabilidades de escape, de modo que las versiones de hipervisor sin soporte son riesgos a nivel organizativo. Los clústeres de gestión y los servidores de copia que manejan cada invitado merecen aislamiento de zona como los controladores de dominio. Los controles de disponibilidad como clústeres y migración necesitan canales autenticados que los atacantes no puedan abusar para mover cargas maliciosamente. Los enunciados de examen sobre un invitado que alcanza la gestión del host u otros inquilinos apuntan a fallos de reforzado del host y del plano de gestión. Trate la capa de virtualización como infraestructura crítica compartida por cada inquilino que aloja.

### Ciclo de vida de máquinas virtuales e instantáneas

Las máquinas virtuales se multiplican en silencio. Las plantillas deben ser imágenes doradas aprobadas, con líneas base y parches, clonadas con nombre y responsable registrados. El control de proliferación descubre máquinas apagadas que guardan datos y credenciales obsoletas. Las instantáneas capturan estados de disco y a veces de memoria, lo que las convierte en copias sensibles que necesitan cifrado, control de acceso, límites de retención y evidencia de eliminación. Clonar instantáneas puede clonar secretos y confianza obsoleta, de modo que el uso de instantáneas de producción necesita cuidado. Las redes de invitados necesitan la misma disciplina de zonas que las redes físicas, con conmutadores virtuales y grupos de puertos mapeados a niveles de confianza y segmentos privados aislados de las interfaces de gestión. El tráfico de migración que porta contenidos de memoria necesita canales cifrados autenticados entre hosts. La eliminación debe retirar discos, instantáneas, registros y copias según los deberes de datos. Las respuestas de examen deben inventariar invitados, gobernar imágenes e instantáneas como copias de datos, y segmentar las redes virtuales por confianza. Las máquinas invisibles siguen siendo activos con superficie de ataque.

### Seguridad de imagen y ejecución de contenedores

Los contenedores empaquetan aplicaciones con bibliotecas del sistema operativo dentro de imágenes, se ejecutan con rapidez a escala, y comparten un kernel del host. La seguridad de imágenes empieza con registros confiables, imágenes base curadas, escaneo de vulnerabilidades, procedencia firmada donde se apoye, y procesos de reconstrucción que sustituyen defectos conocidos en lugar de superponer esperanza. La seguridad de ejecución limita privilegios, retira capacidades innecesarias, aplica sistemas de archivos de solo lectura donde sea factible, restringe montajes del host, y vincula cuotas de recursos. Los secretos pertenecen a almacenes dedicados inyectados en tiempo de ejecución, nunca incorporados en imágenes copiadas por registros. Los orquestadores añaden planos de control para programación, redes de servicios y política, cuyo acceso administrativo rivaliza en sensibilidad con la gestión de hipervisores. Las políticas de red segmentan servicios más allá de la localidad de pods. Los enunciados de examen sobre imágenes públicas descargadas a ciegas o contenedores ejecutándose como root apuntan a fallos de procedencia y privilegio. Asegure la cadena de suministro que entra en la plataforma y la autoridad de ejecución concedida tras el inicio.

### Operaciones, monitorización y eliminación

Las plataformas virtuales necesitan monitorización operativa ajustada a sus capas. Los registros del hipervisor anotan acciones administrativas, migraciones y creación de invitados. La telemetría del invitado sigue siendo responsabilidad de las personas propietarias de las cargas de trabajo, coordinada mediante estándares de inscripción de la plataforma. Las alertas de abuso de recursos atrapan invitados al estilo de minería de criptomonedas y contenedores desbocados. Los trabajos de copia para invitados e imágenes necesitan la misma protección inmutable que los sistemas físicos, probada mediante restauraciones que incluyan el estado de configuración. Los flujos de eliminación retiran tokens de acceso, imágenes de registro ya no aprobadas, instantáneas y volúmenes huérfanos, con registros conservados durante periodos de auditoría. La planificación de capacidad evita que los fallos por vecino ruidoso se conviertan en incidentes de seguridad donde los inquilinos inanicionan hosts compartidos. Las respuestas de examen deben unificar la propiedad del ciclo de vida entre equipos de plataforma, invitado e imagen. La seguridad de la infraestructura compartida falla en capas sin dueño entre equipos, justo donde instantáneas e imágenes base envejecen en silencio.

## Cómo funciona en la práctica

El estudio gobierna ahora invitados, instantáneas e imágenes explícitamente. El extracto siguiente muestra las reglas de plataforma adoptadas por capa.

```text
Extracto de plataforma virtual, estudio de diseño
Capa de hipervisor:
  Hosts actualizados durante ventanas de cambio; interfaces de administración solo en la red administrativa
  El inicio de sesión de administrador requiere un factor respaldado por hardware; las sesiones se registran centralmente
Capa de invitados:
  Solo imágenes de plantilla aprobadas para proyectos de clientes; se registran el responsable y la clase de datos
  Instantáneas de producción cifradas, acceso por rol identificado y eliminación después de 14 días salvo retención
  Las pruebas huérfanas apagadas se revisan mensualmente; se eliminan los invitados sin propietario mediante decisión del responsable
Capa de contenedor:
  Imágenes base extraídas del registro interno seleccionado después del análisis y la aprobación
  Los contenedores se ejecutan sin privilegios de root por defecto; la política deniega los montajes de host
  Los secretos se inyectan desde la bóveda durante la ejecución; nunca se almacenan en las imágenes
Los canales de migración y copia de seguridad usan cifrado autenticado entre hosts y almacenamiento de respaldo
```

Cada capa ganó una persona responsable y una regla. El aislamiento de la gestión del host protege a cada inquilino a la vez, la gobernanza de plantillas e instantáneas impide que las copias de datos se multipliquen invisiblemente, y la curación del registro más los límites de ejecución aseguran los contenedores antes y después del inicio. El estudio puede responder ahora a preguntas de aislamiento de clientes con registros en lugar de optimismo de arquitectura. Para el examen, separe los deberes de hipervisor, invitado, instantánea, imagen y orquestador, y después aplique el control de ciclo de vida en cada capa. La virtualización cambia dónde se ejecutan los sistemas. Multiplica las copias, rutas y planos de gestión que la propiedad debe cubrir. Las reuniones de revisión deben recorrer una carga de trabajo por cada capa en orden, desde la imagen de registro o plantilla hasta la ejecución del invitado o contenedor y después el manejo de instantáneas y copias. Las brechas suelen aparecer entre equipos en lugar de dentro de una sola tecnología. Registrar la persona responsable de cada capa en el registro de la carga de trabajo evita el hallazgo habitual donde el personal de plataforma supone que las personas propietarias de invitados parchean plantillas mientras las personas propietarias de invitados suponen que la plataforma es dueña de todo bajo su aplicación. Ese único registro responde a las preguntas de aislamiento de clientes más rápido que cualquier diagrama dibujado de memoria.

### Comparación

| Capa | Activo crítico | Control que gana confianza |
| --- | --- | --- |
| Hipervisor y host | Raíz de aislamiento de inquilinos | Parcheo, aislamiento de red de administración y autenticación fuerte |
| Máquinas invitadas | Cargas y datos de clientes | Plantillas aprobadas, responsables de inventario y redes por zona |
| Instantáneas y clones | Copias de discos, memoria y secretos | Cifrado, límites de retención y evidencia de eliminación |
| Imágenes de contenedor | Cadena de suministro de aplicaciones | Registro curado, escaneo y comprobaciones de procedencia |
| Ejecución de contenedores | Ejecución privilegiada en kernels compartidos | Privilegio mínimo, sin root por defecto y restricciones de montaje |

Las afirmaciones de aislamiento necesitan evidencia capa por capa. Gestione hosts, invitados, instantáneas, imágenes y autoridad de ejecución como activos separados con responsable.

:::predict Una imagen de contenedor pasó la revisión al compilarse. El despliegue en ejecución ahora usa un resumen de imagen distinto con la misma etiqueta. ¿Qué artefacto debe verificar el responsable del lanzamiento?
Compare el resumen desplegado con el artefacto aprobado y su registro de validación. Una etiqueta reutilizable puede identificar compilaciones diferentes con el tiempo. Pause la promoción hasta tener en cuenta la imagen específica en ejecución y luego verifique por separado la configuración de despliegue aprobada.
:::

```oca-lab
{
  "id": "sscp-7.5-review",
  "type": "branch",
  "title": "Verifique un registro de despliegue",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El registro del lanzamiento indica el resumen A. El entorno de ejecución informa el resumen B con la misma etiqueta. ¿Cuál es el siguiente paso de revisión?",
      "choices": [
        {
          "label": "Aplique automáticamente la aprobación de A.",
          "verdict": "avoid",
          "outcome": "La compilación B no tiene una revisión confirmada.",
          "explain": "El resultado registrado corresponde a otro resumen."
        },
        {
          "label": "Concilie el resumen desplegado con los registros de compilación y aprobación.",
          "verdict": "best",
          "outcome": "El equipo puede identificar la compilación real.",
          "explain": "Una etiqueta compartida no establece la identidad del artefacto.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Se restableció el resumen aprobado, pero ahora la carga de trabajo tiene un montaje de host inesperado. ¿Qué queda pendiente?",
      "choices": [
        {
          "label": "Cierre la revisión porque la imagen ahora coincide.",
          "verdict": "avoid",
          "outcome": "El acceso adicional sigue sin explicación.",
          "explain": "La identidad de la imagen no permite establecer toda la configuración del entorno de ejecución."
        },
        {
          "label": "Revise la especificación del entorno de ejecución y corrija el montaje no aprobado mediante el control de cambios.",
          "verdict": "best",
          "outcome": "La revisión abarca el acceso durante la ejecución, además de la identidad de la imagen.",
          "explain": "Se puede proporcionar un montaje al iniciar una carga de trabajo."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Exponer la gestión del hipervisor a redes generales de usuarios o invitados.
- Mantener para siempre máquinas virtuales apagadas sin dueño e instantáneas antiguas.
- Descargar imágenes públicas de contenedores a producción sin escaneo ni aprobación.
- Ejecutar contenedores como root con montajes amplios del host por defecto.
- Incorporar secretos en imágenes y clonarlas por registros e instantáneas.
:::

:::exam-lens Enfoque del examen
- Refuerce y parchee hipervisores con planos de gestión aislados y fuertemente autenticados.
- Gobierne plantillas de invitados, propiedad, redes y proliferación mediante registros de inventario.
- Proteja instantáneas y clones como copias cifradas de datos con retención y eliminación.
- Cure imágenes de contenedores mediante registros confiables, escaneo y procedencia.
- Limite privilegio de ejecución de contenedores, montajes, manejo de secretos y recursos.
:::

## Resumen

- Los hipervisores deben aislar inquilinos mientras hosts, imágenes y redes necesitan reforzado.
- La proliferación de máquinas virtuales y la exposición de instantáneas crean rutas ocultas de ataque y de datos.
- La seguridad de contenedores añade procedencia de imágenes, límites de ejecución y separación del orquestador.
- Los planos de gestión de la virtualización son activos críticos que exigen autenticación fuerte.
- Los controles de ciclo de vida cubren aprobación de imágenes, parcheo, migración y eliminación verificada.
