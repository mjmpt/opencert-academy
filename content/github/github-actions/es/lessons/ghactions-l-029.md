---
exam: github-actions
lang: es
id: ghactions-l-029
title: Grupos de ejecutores como límite de acceso
summary: Limite los grupos de ejecutores a los repositorios aprobados y use el estado y los registros de los ejecutores para
  aislar problemas de programación, conectividad y servicio.
---

## Escenario

Una empresa de software médico mantiene un conjunto de ejecutores autohospedados que puede acceder a una red de pruebas con registros sintéticos de pacientes. El flujo de trabajo de un repositorio nuevo permanece en cola, mientras un desarrollador solicita agregar todos los repositorios al grupo por conveniencia. El equipo de la plataforma debe conceder únicamente el acceso necesario y, después, distinguir una denegación de política de un ejecutor no disponible.

## Lo que necesita saber

### Los grupos combinan máquinas con políticas

Un ejecutor autohospedado es una máquina registrada en GitHub Actions. Un grupo de ejecutores establece un límite administrativo alrededor de los ejecutores registrados y define qué repositorios y, en algunas configuraciones, qué flujos de trabajo pueden usarlos. Un grupo no instala ni repara la aplicación del ejecutor. Tampoco concede a un flujo de trabajo permiso para acceder a secretos arbitrarios del repositorio. Trate el límite de ejecución del ejecutor y los permisos del token del flujo de trabajo como controles independientes.

Las organizaciones tienen un grupo de ejecutores predeterminado. Un ejecutor registrado sin un grupo explícito se incorpora a ese grupo predeterminado, por lo que los procedimientos de incorporación deben verificar el grupo después del registro. Los administradores pueden crear un grupo personalizado, aplicar una política de acceso a repositorios y trasladar ejecutores a él. Si una empresa comparte un grupo con una organización, ambos niveles de acceso deben permitir esa ruta. Es posible que una política de la empresa hacia la organización bloquee un repositorio que no puede ver el grupo, incluso si un administrador del repositorio modificó el archivo YAML local del flujo de trabajo.

La política más restrictiva suele ser una lista de repositorios seleccionados. Úsela cuando solo los repositorios de implementación o integración deban acceder a un ejecutor especializado. Una política para todos los repositorios es más fácil de mantener, pero amplía el conjunto de flujos de trabajo que pueden ejecutarse en las máquinas. Revise el modelo de confianza antes de ampliar esa lista. GitHub advierte específicamente que los flujos de trabajo de bifurcaciones de repositorios públicos pueden ejecutar código no confiable en infraestructura autohospedada. Una máquina con acceso a sistemas internos convierte esa preocupación en un problema operativo, no teórico.

### Diagnostique el síntoma en la capa correcta

Un trabajo en cola que especifica una etiqueta de autohospedado puede indicar que ningún ejecutor en línea tiene todas las etiquetas solicitadas, que el grupo no es accesible para el repositorio o que todos los ejecutores coincidentes están ocupados. Las etiquetas son criterios de coincidencia. La expresión `runs-on` debe coincidir con el sistema operativo y las etiquetas personalizadas del ejecutor. El acceso al grupo es un filtro independiente. Un trabajo que se acepta y comienza antes de fallar es un caso distinto de uno que permanece en cola.

La página de configuración de los ejecutores muestra los nombres, las etiquetas y el estado de los ejecutores registrados. Inactivo significa que está conectado y disponible. Activo significa que está ejecutando un trabajo. Sin conexión significa que el ejecutor no está conectado a GitHub. Si una máquina está sin conexión, compruebe si el host está encendido, si el servicio del ejecutor está en ejecución y si funciona la comunicación de red con GitHub. Si un trabajo comienza y luego falla, use el registro del trabajo para encontrar el paso que falla. No deduzca que hay un problema con la política del grupo a partir de un fallo en una prueba de la aplicación.

### El ciclo de vida del grupo tiene restricciones operativas

Puede registrar un ejecutor en un grupo con nombre mediante el parámetro `--runnergroup` del script de configuración, o trasladar un ejecutor existente desde la configuración. Si el nombre del grupo está mal escrito o no existe, el registro falla. Antes de quitar un grupo, traslade o quite sus ejecutores. Cambiar el nombre de un grupo modifica su nombre administrativo; después de ese cambio, compruebe que el flujo de trabajo se dirija al ejecutor correcto y que la política de acceso sea la adecuada.

| Síntoma | Capa probable que se debe inspeccionar | Evidencia útil |
|---|---|---|
| El trabajo espera un ejecutor coincidente | Etiquetas, disponibilidad, política de acceso del grupo a repositorios | Detalles del trabajo en cola y lista de ejecutores |
| El ejecutor aparece sin conexión | Servicio del host o ruta de red | Estado del ejecutor, registros del servicio, comprobación de conectividad |
| El trabajo comienza y un comando finaliza con un código distinto de cero | Flujo de trabajo o paso de la aplicación | Registro del trabajo y salida del comando |
| El registro del ejecutor rechaza el grupo | Nombre del grupo o ámbito de registro | Salida del comando de configuración y ajustes del grupo |

## Cómo funciona en la práctica

El responsable de la plataforma recibe una solicitud de un ejecutor que pueda acceder a una subred de integración aislada. El repositorio es `octo-org/payments-deploy`; los repositorios de compilación general no deben tener acceso a este ejecutor. Primero, el responsable crea un grupo de ejecutores de la organización llamado `integration-network`. En Configuración de la organización, abre Actions y luego Grupos de ejecutores, crea el grupo y establece el acceso a repositorios como repositorios seleccionados. Selecciona únicamente el repositorio de implementación y guarda la política. Si el grupo de ejecutores está administrado por la empresa, el propietario de la empresa también permite que la organización use el grupo y verifica allí el ámbito del repositorio.

A continuación, el administrador del host registra la máquina en ese grupo mediante un token de registro de corta duración obtenido siguiendo el proceso documentado:

```bash
./config.sh --url https://github.com/octo-org --token TOKEN --runnergroup integration-network
```

El marcador de posición del token no es un valor que deba confirmar en el repositorio ni compartir. El propietario de la organización comprueba el grupo y las etiquetas del ejecutor en Configuración. Un flujo de trabajo puede dirigirse a etiquetas como `self-hosted` y `linux`; no debe suponer que especificar una etiqueta evita la política del grupo. El equipo ejecuta un trabajo controlado desde el repositorio aprobado y confirma que se asigne a la máquina prevista.

Luego, un segundo repositorio informa que el mismo flujo de trabajo está en cola. Antes de cambiar el archivo YAML, el propietario comprueba la lista de repositorios de `integration-network`. El repositorio no está incluido, así que es normal que el trabajo esté en cola. El propietario confirma que el repositorio tiene una necesidad empresarial aprobada, lo agrega a la lista seleccionada y pide a quien hizo la solicitud que vuelva a intentarlo. Si la solicitud no se aprueba, el grupo sigue siendo restrictivo y el trabajo se dirige a un conjunto general de ejecutores sin acceso a la red de integración.

Otro día, el trabajo aprobado permanece en cola aunque el repositorio esté incluido en la lista. El propietario comprueba las etiquetas de los ejecutores y observa que la única máquina tiene la etiqueta personalizada solicitada, pero está sin conexión. La respuesta es inspeccionar el host del ejecutor, su servicio y su ruta de red, no agregar más repositorios al grupo. Si el estado es inactivo y el trabajo sigue esperando, compare todos los requisitos de `runs-on` con las etiquetas registradas y verifique que el grupo esté disponible en el nivel de organización del repositorio. Anote en el ticket del incidente el estado observado y el cambio realizado.

## Errores comunes

- **Tratar las etiquetas como controles de acceso.** Las etiquetas seleccionan ejecutores compatibles, mientras que las políticas del grupo limitan qué repositorios o flujos de trabajo pueden usarlos. Compruebe ambos aspectos.
- **Dejar ejecutores sensibles en el grupo predeterminado.** El registro puede colocar un ejecutor en el grupo predeterminado si no se especifica ningún grupo. Revise su ubicación durante la incorporación.
- **Conceder acceso a todos los repositorios para vaciar la cola rápidamente.** Primero identifique el repositorio necesario y revise el límite de confianza del código. El acceso amplio aumenta la cantidad de personas que pueden ejecutar código de flujo de trabajo en la máquina.
- **Depurar el código del flujo de trabajo mientras el ejecutor está sin conexión.** Confirme el estado y la conectividad del servicio antes de interpretar un trabajo que nunca comenzó.
- **Eliminar un grupo antes de vaciarlo.** Primero traslade o quite los ejecutores registrados y, después, elimine el grupo vacío.

## Enfoque del examen

- Distinga la política de acceso a repositorios del grupo de ejecutores de las etiquetas del ejecutor y los permisos del flujo de trabajo.
- Determine si un trabajo en cola apunta a un problema de acceso al grupo, coincidencia de etiquetas o disponibilidad del ejecutor.
- Use el estado del ejecutor y el registro del trabajo para diferenciar los fallos de conectividad de los fallos en los pasos.
- Elija una política restrictiva de repositorios seleccionados para un conjunto de ejecutores sensibles.

## Resumen

- Los grupos de ejecutores agrupan máquinas registradas con una política de acceso.
- Las políticas aplicables de la organización y la empresa deben permitir el acceso del repositorio.
- Las etiquetas hacen coincidir un trabajo con un ejecutor; no conceden acceso al repositorio.
- Los estados inactivo, activo y sin conexión ayudan a localizar la capa del fallo.
- Revise la confianza antes de permitir que los flujos de trabajo de repositorios públicos se ejecuten en máquinas autohospedadas.
