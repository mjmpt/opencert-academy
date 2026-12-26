---
id: ghc-l-6.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.2
lang: es
title: Solución de problemas con sugerencias, exclusiones de contenido y red
summary: Diagnostique y resuelva la ausencia de sugerencias de GitHub Copilot, exclusiones de contenido inesperadas, clientes obsoletos, errores
  de proxy TLS y bloqueos de firewall.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-common-issues
  title: Troubleshooting common issues with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - diagonal line through it
  - older clients cannot communicate
  - status page
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-network-errors
  title: Troubleshooting network errors for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot-proxy.githubusercontent.com/_ping
  - api.githubcopilot.com/_ping
  - --verbose
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-firewall-settings
  title: Troubleshooting firewall settings for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - firewall
  - allowlist
  - urls, ports, and protocols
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
El lunes por la mañana llegan tres tickets de soporte urgentes a su mesa de ayuda de plataforma: el Desarrollador A no ve completaciones en línea dentro de `config/billing.ts` mientras que los archivos Python de otro repositorio funcionan bien; el Desarrollador B no logra que Copilot Chat ni las completaciones se conecten tras la VPN corporativa; el Desarrollador C actualizó las exclusiones de contenido del repositorio hace veinte minutos, pero un compañero sigue recibiendo completaciones en un archivo excluido. Usted necesita un manual sistemático de solución de problemas para sugerencias, exclusiones de contenido y conectividad de red corporativa.
:::

## Lo que necesita saber

### Diagnóstico de sugerencias ausentes y problemas del cliente

Cuando las sugerencias en línea o Copilot Chat no aparecen, compruebe los problemas en orden desde el estado local del cliente hasta la disponibilidad del servicio:

1. **Página de estado de GitHub (GitHub Status)**: Antes de cambiar ajustes locales, consulte la página de estado de GitHub para detectar incidentes activos que afecten a GitHub Copilot o a modelos de IA específicos.
2. **Versión de la extensión y del IDE**: GitHub actualiza con frecuencia las extensiones de Copilot. **Los clientes antiguos no pueden comunicarse con los servidores de GitHub Copilot**, por lo que debe verificar siempre que la extensión esté actualizada a la última versión estable en cada estación de trabajo.
3. **Deshabilitación global o por lenguaje**: Revise el icono de la barra de estado inferior. Si las completaciones se deshabilitaron globalmente o para el lenguaje actual (como Markdown o YAML), vuelva a habilitarlas desde el menú del icono de estado.
4. **Inicio de sesión de cuenta o GHE.com**: Confirme que el usuario ha iniciado sesión en la cuenta que posee la licencia de Copilot (y para Enterprise Managed Users en `*.ghe.com`, confirme que los ajustes de punto de conexión empresarial se actualizaron antes de iniciar sesión).
5. **Restricciones de política de la organización**: Si Chat o el modo Agente faltan mientras las completaciones en línea funcionan, compruebe si una política de organización o empresa deshabilitó esa funcionalidad o superficie del IDE.

### Solución de problemas de exclusiones de contenido

Los comportamientos inesperados de exclusión se dividen en dos casos opuestos:

- **Las sugerencias se detuvieron en ciertos archivos (bloqueo inesperado)**: Observe el icono de estado de Copilot en el IDE. Si el icono tiene una **línea diagonal que lo atraviesa**, una regla de exclusión de contenido coincide con el archivo actual (o aplica una regla de contexto abierto). Pase el cursor sobre el icono para leer la información sobre herramientas que indica si la exclusión la activó una regla de **repositorio** o de **organización**. Recuerde que los archivos excluidos tampoco pueden informar sugerencias en otros archivos.
- **No se aplican las exclusiones de contenido (el archivo sigue recibiendo sugerencias)**:
  1. Verifique el **alcance**: Las exclusiones a nivel de repositorio aplican *únicamente* a repositorios propiedad de la organización con Copilot habilitado, no a repositorios personales. Las exclusiones a nivel de organización aplican solo a usuarios que tengan una licencia de esa organización.
  2. Compruebe la **compatibilidad del cliente**: Editores como Vim/Neovim y Azure Data Studio no aplican exclusiones de contenido, y las versiones antiguas de la extensión pueden ignorar reglas nuevas de exclusión.
  3. Compruebe la **sintaxis de patrones y la propagación**: Verifique la sintaxis de ruta `fnmatch` sin distinción entre mayúsculas y minúsculas (por ejemplo `"/dir/**"` en lugar de un patrón relativo no intencionado) y conceda tiempo de propagación o reinicie la sesión del IDE.

### Resolución de errores de proxy, firewall y certificados TLS

Las VPN corporativas, los proxies HTTP, los firewalls con inspección TLS y los filtros DNS interrumpen con frecuencia el tráfico de Copilot. GitHub documenta puntos de conexión de diagnóstico exactos para aislar las completaciones frente a la conectividad de Chat y agentes:

- **Prueba del punto de conexión de completaciones en línea**: `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` (espera HTTP `200`).
- **Prueba del punto de conexión de Copilot Chat**: `curl --verbose https://api.githubcopilot.com/_ping` (espera HTTP `200`).
- **Prueba a través de un proxy HTTP**: Añada `-x http://YOUR-PROXY-URL:PORT -i -L` a `curl --verbose` para verificar el enrutamiento y la autenticación del proxy.
- **Diagnóstico de revocación de certificados y CA corporativa**: Si `curl` falla con un error de certificado o de revocación y solo tiene éxito al probar con `--insecure`, la estación de trabajo o el IDE carece del certificado de CA raíz o intermedio del proxy corporativo en su almacén de confianza. **No deje `--insecure` ni las comprobaciones SSL deshabilitadas en producción**; en su lugar, instale el certificado de CA de la organización en el almacén de confianza del sistema operativo, Node e IDE, y verifique que las listas de permitidos del firewall corporativo autoricen las URL, puertos (HTTPS `443`) y protocolos necesarios de GitHub Copilot.

| Síntoma | Causa más probable | Comando de diagnóstico o comprobación en UI | Resolución |
| --- | --- | --- | --- |
| El icono de estado tiene barra diagonal | El archivo coincidió con exclusión de contenido de repo u org | Pase el cursor sobre el icono para ver el tooltip | Esperado si es confidencial; si no, ajuste el patrón `fnmatch` en GitHub |
| Exclusiones ignoradas en el repo | Repo personal, IDE no compatible (Neovim) o glob erróneo | Revise propietario del repo, matriz de IDE y patrón `fnmatch` | Mueva el repo a la org, use IDE compatible, corrija sintaxis de ruta |
| La extensión falla al conectar en IDE antiguo | Versión obsoleta de la extensión Copilot | Revise versión en Extensiones / Plugins del IDE | Actualice el IDE y la extensión/plugin de GitHub Copilot |
| Fallan completaciones en VPN o proxy | `copilot-proxy.githubusercontent.com` bloqueado o auth de proxy | `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` | Permita URL/puertos en lista o configure proxy HTTP `-x` en el IDE |
| Falla Chat mientras completaciones funcionan (o error TLS) | `api.githubcopilot.com` bloqueado o CA de proxy no confiable | `curl --verbose https://api.githubcopilot.com/_ping` | Permita el punto de conexión de chat e instale el certificado CA raíz corporativo |

## Cómo funciona en la práctica

Recorra los tres tickets de la mesa de ayuda aplicando una secuencia de diagnóstico repetible.

Para el **Desarrollador A** (sin completaciones en `config/billing.ts`):

1. Pida al Desarrollador A que observe el icono de la barra de estado inferior en VS Code o JetBrains.
2. Informa de una **barra diagonal** sobre el icono de Copilot; al pasar el cursor muestra `Excluded by organization policy: *.ts` o `*/config/**`.
3. Confirme con el propietario de la organización si `config/billing.ts` pertenece a la lista de exclusión. Si `config/billing.ts` contiene enrutamiento de aplicación no confidencial mientras `config/billing-keys.json` almacena secretos, acote la regla `fnmatch` de organización o repositorio de `"/config/**"` a `"/config/*-keys*"`.

Para el **Desarrollador B** (sin conexión tras la VPN corporativa):

```sh
# 1. Test direct reachability to completions and chat ping endpoints
curl --verbose https://copilot-proxy.githubusercontent.com/_ping
curl --verbose https://api.githubcopilot.com/_ping

# 2. Test via the corporate HTTP proxy
curl --verbose -x http://proxy.corp.example.com:8080 -i -L https://copilot-proxy.githubusercontent.com/_ping
```

Si `curl` informa `unable to get local issuer certificate` o un fallo de revocación de certificado:

1. Pruebe una vez de forma temporal con `--insecure` estrictamente para confirmar que el fallo es por inspección TLS y no por un bloqueo de firewall.
2. Exporte el archivo `.pem` de la CA raíz del proxy corporativo y regístrelo en el almacén de confianza del sistema operativo del desarrollador (y `NODE_EXTRA_CA_CERTS` si lo requieren las extensiones basadas en Node o Copilot CLI); luego vuelva a ejecutar `curl --verbose` *sin* `--insecure` hasta que devuelva `HTTP/2 200`.
3. Recopile los registros de diagnóstico del IDE (**Output > GitHub Copilot** en VS Code o **Help > Show Log** en JetBrains) si hace falta escalar a redes corporativas o al soporte de GitHub.

Para el **Desarrollador C** (la exclusión no aplica): compruebe que el repositorio sea propiedad de la organización con Copilot habilitado (no un fork personal), verifique que el desarrollador esté usando un IDE compatible (no Neovim), inspeccione la sintaxis de la regla `fnmatch` y recargue la ventana del IDE.

### Diagnóstico guiado: aislar el endpoint que falla

Trata los dos endpoints ping documentados como pruebas separadas. En el escenario de soporte, los complementos en línea funcionan, pero Chat no. Una respuesta correcta de copilot-proxy.githubusercontent.com/_ping demuestra que se puede acceder a ese endpoint probado; no demuestra que api.githubcopilot.com/_ping sea accesible a través del mismo proxy, la misma lista de permitidos o la misma ruta TLS. Registra por separado el estado de cada comando y el error del certificado, junto con la hora y el contexto de red, antes de pedir a redes que cambie una regla.

Para Developer A, la barra diagonal y la descripción emergente son evidencia más sólida de una exclusión que la mera ausencia de sugerencias. Confirma si la regla indicada debe aplicarse a esa ruta y si el archivo está dentro de su alcance. Para Developer C, distingue la propagación o el soporte del cliente de un patrón que no coincide: verifica la propiedad del repositorio, que el editor sea compatible, el patrón de ruta y la versión de la extensión, y vuelve a cargar el editor antes de cambiar la exclusión. Estas comprobaciones evitan quitar un control solo para que vuelvan a aparecer los complementos de una persona.

Si una solicitud detallada falla la validación del certificado y solo funciona al desactivarla, usa ese resultado para identificar y escalar un problema de cadena de confianza. No dejes el modo inseguro ni strict-SSL desactivado como solución. Pide al administrador de red responsable la CA corporativa aprobada y confirma que el sistema operativo, el IDE o el componente basado en Node correspondiente confía en ella; luego repite las pruebas de los endpoints con la validación normal. Al compartir registros en un ticket, evita incluir credenciales y tokens.

:::predict Evidencia: Developer B obtiene HTTP 200 de copilot-proxy.githubusercontent.com/_ping, pero api.githubcopilot.com/_ping informa de un emisor no confiable y solo funciona al comprobar el certificado de forma insegura. ¿Qué demuestra esto y cuál es el siguiente paso seguro?
Demuestra que se puede acceder al endpoint probado de complementos y que Chat tiene un problema de confianza del certificado en esta ruta. No demuestra que sea seguro desactivar la verificación. Pide al personal de redes que corrija la configuración aprobada de confianza de la CA y luego vuelve a probar el endpoint de Chat con la validación del certificado habilitada.
:::

:::warning Errores comunes
- **Deshabilitar la verificación SSL de forma permanente (`--insecure` o `http.proxyStrictSSL: false`)**: Dejar desactivada la validación TLS expone tokens OAuth y código fuente propietario a interceptación; instale siempre en su lugar el certificado de CA adecuado.
- **Probar únicamente la conectividad a `github.com` al diagnosticar Copilot**: Copilot utiliza puntos de conexión dedicados (`copilot-proxy.githubusercontent.com` y `api.githubcopilot.com`); que `github.com` funcione no demuestra que las listas de permitidos del firewall cubran Copilot.
- **Esperar que las exclusiones de contenido funcionen en un fork personal de un repositorio de organización**: Hacer un fork de un repositorio de organización a un espacio de nombres personal elimina las exclusiones de contenido a nivel de repositorio.
- **Olvidar actualizar extensiones antiguas del IDE antes de depurar**: Las compilaciones obsoletas de extensiones pierden compatibilidad de protocolo con el servidor y provocan errores de conexión engañosos.
- **Confundir la deshabilitación de completaciones por lenguaje con las exclusiones de contenido**: La deshabilitación por lenguaje apaga las completaciones para un lenguaje (por ejemplo, todos los archivos `.md`) sin mostrar la barra diagonal ni el tooltip de exclusión de contenido.
:::

:::exam-lens Enfoque del examen
- Reconozca la **barra diagonal** en el icono de estado de Copilot en el IDE y su tooltip como el indicador de una **exclusión de contenido** activa.
- Sepa por qué las **exclusiones de contenido** podrían no aplicarse (repositorio personal en lugar de repositorio propiedad de la organización, cliente no compatible como Vim/Neovim, patrón `fnmatch` erróneo, extensión desactualizada).
- Recuerde los puntos de conexión de diagnóstico **`https://copilot-proxy.githubusercontent.com/_ping`** (completaciones) y **`https://api.githubcopilot.com/_ping`** (Chat), y cómo `curl --verbose` con indicadores `-x` de proxy aísla problemas de firewall, proxy y certificados TLS.
- Conozca los pasos iniciales de triaje para sugerencias ausentes: página de GitHub Status, actualización de extensiones obsoletas, comprobación de interruptores por lenguaje y verificación de políticas de organización.
:::

## Resumen

- La ausencia de sugerencias de Copilot suele deberse a incidentes del servicio GitHub, extensiones de IDE desactualizadas, interruptores por lenguaje o políticas de organización.
- Una exclusión de contenido activa muestra una línea diagonal sobre el icono de estado del IDE con un tooltip que nombra la regla que la aplica.
- Las exclusiones de contenido no aplican a repositorios personales ni a editores no compatibles como Vim/Neovim, y requieren patrones `fnmatch` válidos sin distinción entre mayúsculas y minúsculas.
- Diagnostique problemas de proxy corporativo, firewall e inspección TLS usando `curl --verbose` contra `copilot-proxy.githubusercontent.com/_ping` y `api.githubcopilot.com/_ping`, además de los registros de diagnóstico del IDE.
