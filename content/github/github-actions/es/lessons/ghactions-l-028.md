---
id: ghactions-l-028
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-3
lang: es
title: Diseño de listas de permitidas de IP y rutas de red para ejecutores
summary: Adapte las redes de los ejecutores a los requisitos de direcciones de origen y al acceso a recursos privados
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/runners/larger-runners
  title: Larger runners reference
  checked: '2026-12-13'
  expect:
  - By default, larger runners receive a dynamic IP address that changes for each job run
- url: https://docs.github.com/en/actions/concepts/runners/private-networking
  title: Private networking with GitHub-hosted runners
  checked: '2026-12-13'
  expect:
  - You can connect GitHub-hosted runners to resources on a private network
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
Un equipo de servicios financieros permite que GitHub Actions implemente en una API de pruebas alojada por un proveedor. El proveedor solo acepta tráfico procedente de direcciones de origen aprobadas. Primero, el equipo agrega los rangos de IP publicados de GitHub Actions y luego descubre que la lista es extensa y cambia con el tiempo. El ingeniero de redes debe seleccionar un diseño de red sostenible para los ejecutores y verificar que la lista de permitidas proteja la dirección de tráfico prevista.
:::

## Lo que necesita saber

### Aclare qué lado tiene la lista de permitidas

Una lista de permitidas de IP puede proteger distintos recursos. Una lista de permitidas empresarial en GitHub restringe qué direcciones de cliente pueden acceder a la empresa de GitHub. Una lista de permitidas del firewall de un proveedor externo controla qué orígenes pueden acceder a ese proveedor. Una política de red privada controla el acceso a los servicios internos. Son controles distintos y requieren direcciones diferentes.

Para que un ejecutor autohospedado se comunique con GitHub mediante una lista de permitidas de IP empresarial, la organización debe permitir la dirección o el rango público de salida del ejecutor. Si GitHub Actions debe acceder a una API externa que tiene su propia lista de permitidas, esa API debe permitir el origen de salida del ejecutor. Por defecto, la dirección de origen de un ejecutor alojado en GitHub no es una identidad estable por repositorio. Primero, trace la dirección de la conexión, identifique quién administra el firewall y determine qué dirección observa realmente el servicio receptor.

### Rangos de direcciones de ejecutores alojados estándar

GitHub publica los rangos que usan sus servicios, incluidos los rangos de Actions mediante la clave `actions` de la respuesta `GET /meta` de la API REST. El conjunto es amplio y se actualiza periódicamente. No es una lista de direcciones dedicada a un repositorio o una organización. Agregar todos los rangos publicados de Actions a la lista de permitidas de un recurso interno puede permitir cargas de trabajo no relacionadas dentro de esos rangos, lo que debilita la restricción prevista. Los trabajos alojados de Linux que cumplen los requisitos también pueden usar un grupo de cómputo multinube, por lo que una política que presupone salida solo desde Azure puede fallar.

Por estos motivos, GitHub no recomienda usar el rango completo de ejecutores alojados estándar como lista de permitidas para recursos internos. Si tiene un requisito estricto de dirección de origen, considere un ejecutor autohospedado con salida controlada o un ejecutor de mayor tamaño apto configurado con un rango de IP estático. Antes de elegir, compruebe el plan actual y la compatibilidad con el sistema operativo. La compatibilidad con IP estática se aplica a ejecutores de mayor tamaño en configuraciones compatibles. Los ejecutores de mayor tamaño de macOS no admiten direcciones IP estáticas.

### IP estáticas y grupos de ejecutores de mayor tamaño

Se puede asignar a un ejecutor de mayor tamaño un rango de IP pública estática para usarlo en reglas de firewall. El rango se asocia a un grupo de ejecutores. El grupo puede escalar para ejecutar trabajos simultáneos, y sus trabajos comparten el rango asignado. Configure el firewall receptor para permitir ese rango y luego restrinja qué repositorios pueden acceder al grupo. Una dirección de origen estable es útil, pero no autentica un trabajo ni demuestra que su código sea confiable. Limite el acceso al repositorio y conceda al flujo de trabajo solo los permisos necesarios para los secretos y los tokens.

Las direcciones estáticas tienen límites de disponibilidad y configuración. GitHub documenta un límite en la cantidad de grupos de ejecutores con IP estática, y los rangos sin uso pueden eliminarse después de un período prolongado. Antes de diseñar una flota grande, compruebe los límites actuales en la referencia de ejecutores. No copie en una regla de firewall un rango de un ticket antiguo sin comprobar la configuración del ejecutor que lo administra. Si se elimina o reconfigura el ejecutor, valide la dirección y actualice el firewall mediante un cambio revisado.

### Redes privadas y direcciones dinámicas

Los ejecutores alojados de mayor tamaño de GitHub pueden usar redes privadas de Azure para conectarse con recursos de una red virtual configurada. Esto proporciona control de políticas de red y acceso privado sin exponer el servicio privado a Internet pública. El ejecutor recibe una dirección de la configuración de subred de Azure. GitHub documenta que las redes privadas de Azure para ejecutores alojados no admiten direcciones IP estáticas para ejecutores de mayor tamaño. Por lo tanto, un flujo de trabajo que requiera una dirección fija de salida pública no debe asumir que la inserción en una VNET la proporciona.

Las redes privadas resuelven las necesidades de acceso y segmentación. No hacen que todo el tráfico sea privado automáticamente ni eliminan la necesidad de restricciones de grupos de ejecutores o comprobaciones de identidad. Defina la subred, las rutas, el DNS y las reglas de salida con el equipo de redes. Confirme que los puntos de conexión propiedad de GitHub que requiere el ejecutor sigan siendo accesibles. Confirme también que el trabajo solo tenga acceso a los recursos internos que necesita.

### Control de salida de ejecutores autohospedados

Un ejecutor autohospedado puede usar una puerta de enlace NAT fija o un proxy bajo su control. Esto proporciona una dirección estable a una API externa, siempre que la ruta de red esté diseñada para que toda la salida del ejecutor use esa puerta de enlace. Configure reglas de salida para la comunicación con GitHub y las dependencias de compilación necesarias. Evite abrir un acceso entrante amplio al ejecutor. Normalmente, un ejecutor inicia conexiones con GitHub, y suelen ser preferibles reglas de firewall entrantes restrictivas.

Una sola dirección de salida puede simplificar la lista de permitidas de un proveedor, pero se convierte en un punto de congestión compartido. Supervísela, planifique la redundancia y distinga las cargas de trabajo que necesitan esa ruta. No dirija código de solicitudes de incorporación de cambios no confiables a través de una red que pueda acceder a sistemas confidenciales. Use grupos de ejecutores, segmentos de red y credenciales separados para implementaciones y compilaciones rutinarias.

### Tabla de comparación

| Requisito | Patrón adecuado | Comportamiento de la dirección | Consideración principal |
| --- | --- | --- | --- |
| Acceder a un servicio público sin exigir un origen fijo | Ejecutor alojado estándar | Rangos compartidos y cambiantes | No trate los rangos amplios como un límite de identidad estrecho |
| El proveedor necesita un origen público estable | Ejecutor de mayor tamaño con IP estática o ejecutor autohospedado detrás de NAT controlada | Rango configurado estable o salida NAT | Limite el acceso al repositorio y mantenga la regla de firewall |
| Acceder a recursos privados de Azure | Ejecutor de mayor tamaño con redes privadas de Azure | Dirección de la VNET configurada, dinámica | Planifique la subred, las rutas, el DNS, la política de salida y el acceso al grupo |
| Limitar los clientes que pueden acceder a GitHub Enterprise | Lista de permitidas de IP empresarial más salida permitida del ejecutor | Origen público observado del ejecutor | Esto protege el tráfico entrante a GitHub, no a un servicio de terceros |

## Cómo funciona en la práctica

El equipo tiene dos políticas de red independientes: GitHub Enterprise solo permite que direcciones corporativas y de ejecutores accedan a GitHub, mientras que el proveedor de pruebas solo acepta solicitudes del rango de salida de CI. El equipo aprovisiona un grupo de ejecutores de mayor tamaño de Linux compatible con IP estática, registra el rango asignado y pide al proveedor que lo permita. Si la política de acceso a GitHub lo requiere, la lista de permitidas empresarial se actualiza por separado con las direcciones de salida del ejecutor.

Luego se concede al repositorio acceso al grupo de ejecutores. El flujo de trabajo se dirige al ejecutor indicado y usa un entorno protegido para la implementación:

```yaml
name: Deploy staging
on:
  workflow_dispatch:

permissions:
  contents: read

jobs:
  deploy:
    runs-on: [self-hosted, linux, staging-egress]
    environment: staging
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@v4
      - name: Request deployment identity
        run: ./scripts/deploy-staging.sh
```

Este flujo de trabajo ilustrativo usa una etiqueta de autohospedado; un ejecutor de mayor tamaño configurado se selecciona mediante la etiqueta o el grupo de ejecutores asignado, según la configuración de la organización. En producción, fije las acciones en SHA de confirmaciones revisadas y configure, según corresponda, los revisores obligatorios del entorno y la política de confianza de OIDC. La lista de permitidas controla el acceso a la red, mientras que el entorno y la política de identidad controlan quién puede implementar. Estos controles resuelven problemas distintos.

Valide la ruta desde el trabajo hasta el destino. Revise la configuración del ejecutor para confirmar el grupo seleccionado y su rango estático asignado. Compruebe los registros del firewall en el límite del proveedor y confirme la dirección de origen observada. Realice una prueba de conexión controlada a un punto de conexión de estado que no modifique datos. Luego ejecute la implementación mediante el entorno protegido y verifique el registro de auditoría del destino. Si falla el acceso, compruebe, en este orden, la resolución de DNS, la selección de rutas, la configuración del proxy, las reglas de firewall de salida y la lista de permitidas receptora. Una conexión correcta con GitHub no demuestra que el punto de conexión del proveedor acepte la misma ruta de salida.

Si el equipo usa en cambio ejecutores alojados estándar, puede recuperar los rangos actuales de Actions del punto de conexión de metadatos de la API REST para tenerlos presentes en las operaciones. Como los rangos son compartidos y se actualizan periódicamente, un proceso de sincronización automatizado debe gestionar las adiciones y eliminaciones de forma segura. Aun así, es posible que un rango compartido amplio no satisfaga un requisito de identidad de carga de trabajo específica. Un rango dedicado de ejecutores con IP estática o una salida controlada de ejecutores autohospedados suele ser más adecuado para listas de permitidas estrictas de proveedores.

Para la inserción en una VNET de Azure, planifique la subred para la concurrencia máxima de trabajos y el margen de direcciones necesario. Conecte el grupo de ejecutores a la configuración de red prevista y luego verifique el DNS privado y las rutas al destino. No agregue una regla de IP pública estática permitida como sustituto del enrutamiento privado. El modelo documentado de GitHub utiliza políticas de red de VNET y direcciones dinámicas para esta configuración.

:::predict Evidencia: el firewall de un proveedor exige una dirección pública de origen estable, pero los rangos estándar de GitHub-hosted Actions se comparten y cambian con el tiempo; el destino es staging público. ¿Qué diseño de red y verificación encajan con el requisito?
Respuesta: usa un larger runner elegible con un rango estático configurado o un runner self-hosted detrás de NAT controlado, restringe el acceso al grupo de runners y confirma en los logs del firewall del proveedor la dirección de origen observada.
:::

:::warning Errores comunes
- Confundir una lista de permitidas de IP de GitHub Enterprise con una lista de permitidas del firewall de un proveedor. Antes de cambiar cualquiera de las reglas, identifique quién recibe la conexión.
- Tratar los rangos `actions` de `GET /meta` como dedicados a un repositorio. Los rangos son compartidos y pueden cambiar.
- Suponer que todos los trabajos alojados de Linux se originan en Azure. Los trabajos multinube aptos pueden usar otro proveedor de nube.
- Suponer que las redes privadas VNET de Azure proporcionan una IP pública estática. GitHub documenta direcciones dinámicas para ese modo.
- Creer que una dirección de origen estática autentica el código del flujo de trabajo. Restrinja el acceso al grupo de ejecutores y proteja la identidad de implementación por separado.
- Abrir puertos entrantes para que funcione un ejecutor. Diagnostique los puntos de conexión de salida necesarios y restrinja el tráfico entrante.
:::

:::exam-lens Enfoque del examen
- Distinga las listas de permitidas de salida de origen de las reglas que restringen el acceso al propio GitHub.
- Elija rangos estáticos de ejecutores de mayor tamaño o salida controlada de ejecutores autohospedados cuando se requiera un origen estable.
- Reconozca que los rangos de IP de ejecutores alojados estándar son amplios, compartidos y cambiantes.
- Elija redes privadas cuando el requisito sea el acceso a recursos privados y la segmentación.
- Combine los controles de red con los permisos de grupos de ejecutores, entornos y tokens.
:::

## Resumen

- Trace la dirección de la conexión antes de seleccionar una lista de permitidas de IP.
- Los rangos de ejecutores alojados estándar son compartidos, amplios y están sujetos a actualizaciones.
- Los ejecutores de mayor tamaño pueden proporcionar rangos de IP estática en configuraciones compatibles.
- Las redes privadas de Azure usan direcciones dinámicas y proporcionan acceso a redes privadas.
- La salida estable permite reglas de red más específicas, pero no reemplaza la autorización del repositorio ni la identidad del trabajo.
