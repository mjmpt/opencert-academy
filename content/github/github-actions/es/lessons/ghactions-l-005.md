---
id: ghactions-l-005
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-5
lang: es
title: Contenedores de servicio como dependencias de prueba
summary: Configure contenedores de servicio, puertos, comprobaciones de disponibilidad y opciones para proporcionar a cada trabajo del flujo de
  trabajo una dependencia desechable y confiable.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-containerized-services/about-service-containers
  title: About service containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - connect databases, web services, memory caches, and other tools to your workflow
  - Steps in a job can communicate with all service containers that are part of the same job
- url: https://docs.github.com/en/actions/using-containerized-services/creating-postgresql-service-containers
  title: Creating PostgreSQL service containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - port 5432
  - health-cmd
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
Un equipo de facturación trasladó las pruebas de integración de la computadora portátil de un desarrollador a GitHub Actions. Las pruebas esperan PostgreSQL con una base de datos, un nombre de usuario y una contraseña conocidos. En algunas ejecuciones, el proceso de prueba se inicia antes de que PostgreSQL acepte conexiones, por lo que la primera conexión falla y el conjunto de pruebas informa de un defecto engañoso en la aplicación. Actualmente, el flujo de trabajo instala PostgreSQL directamente en el ejecutor, lo que deja datos obsoletos y diferencias de versión entre trabajos. El equipo quiere una base de datos nueva para cada trabajo y una forma clara de expresar su comportamiento de red e inicio. Esta lección establece ese límite entre trabajos y muestra cómo diagnosticar fallos sin debilitar las pruebas de la aplicación.
:::

## Lo que necesita saber

### Un servicio pertenece a un trabajo

Un contenedor de servicio es un contenedor dependiente que GitHub Actions inicia para un trabajo. Entre sus usos habituales están proporcionar una base de datos, una caché o un servicio de mensajería para pruebas de integración. Su ciclo de vida está ligado al trabajo, por lo que un trabajo posterior no puede reutilizarlo ni reutilizar sus datos. Declare los servicios bajo `jobs.<job_id>.services` con una clave YAML como `postgres`. Cuando el trabajo se ejecuta directamente en el ejecutor, los pasos usan esa clave como nombre de host del servicio.

La dirección de red depende de dónde se ejecute el proceso del trabajo. Para un trabajo que se ejecuta en la máquina del ejecutor, publique un puerto del servicio con una asignación `ports`. El ejecutor se conecta mediante `localhost` y el puerto de host asignado. Para un trabajo en contenedor, los contenedores del trabajo y del servicio comparten una red, y la etiqueta del servicio es un nombre de host DNS. El trabajo puede conectarse a `postgres:5432` sin publicar el puerto en el host del ejecutor. Confundir el puerto interno del servicio con el puerto de host provoca fallos de conexión.

### Puertos y configuración

El campo `ports` asigna un puerto del contenedor de servicio a un puerto de host disponible o a uno especificado. Una asignación sencilla como `5432:5432` hace que el puerto de PostgreSQL esté disponible en el mismo puerto del ejecutor. Una asignación escrita como `5432` solicita que la plataforma asigne un puerto de host, lo cual resulta útil cuando los puertos de host fijos podrían entrar en conflicto. En un trabajo ejecutado en el ejecutor, lea el puerto asignado mediante el contexto `job.services.<service_id>.ports` y páselo al proceso de prueba. El contenedor de servicio sigue escuchando en su puerto interno; la asignación cambia la forma en que el host accede a él.

Los valores de `env` del servicio configuran el proceso del contenedor. Son distintos de las variables de entorno de los pasos. En PostgreSQL, el punto de entrada de la imagen usa variables de inicialización, como los valores de la base de datos y el usuario. No trate esa configuración como un almacén de secretos: los archivos del flujo de trabajo y los registros pueden exponer valores literales, y las credenciales efímeras de prueba nunca deben ser credenciales de producción. Proporcione a las pruebas de integración una identidad de base de datos desechable con solo los permisos que requieran. Si la prueba necesita un secreto, use el mecanismo de secretos del repositorio o del entorno y evite imprimirlo.

### Comprobaciones de disponibilidad y estado

Iniciar un contenedor no significa necesariamente que su servicio esté listo para aceptar conexiones de la aplicación. Es posible que una base de datos todavía esté inicializando su directorio de datos o aplicando la configuración de inicio. El patrón documentado por GitHub para PostgreSQL usa opciones del contenedor para una comprobación de estado, incluidos un comando, un intervalo, un tiempo de espera y un número de reintentos. El entorno de ejecución del contenedor informa del estado de salud, y el trabajo puede esperar a que el servicio esté disponible antes de ejecutar el paso dependiente. La comprobación de estado debe probar la condición que realmente importa. Una comprobación que solo verifica la existencia del proceso puede aprobarse mientras la base de datos todavía rechaza conexiones.

El tiempo de espera para la disponibilidad debe ser limitado. Muy pocos reintentos crean fallos intermitentes en ejecutores más lentos; una espera ilimitada desperdicia tiempo cuando una imagen está mal configurada. Use la sonda compatible con la imagen y permita el tiempo de inicialización esperado; luego, genere un error claro si el servicio nunca está disponible. Las comprobaciones de estado no demuestran que las migraciones, los permisos o los datos de prueba sean correctos, así que conserve esas verificaciones en la configuración de las pruebas.

### Opciones del contenedor y aislamiento

El campo `options` proporciona opciones adicionales de creación de Docker para un servicio. GitHub documenta su uso para configurar comprobaciones de estado. Use opciones con un propósito claro y válidas para el entorno de ejecución del contenedor. Una opción del contenedor no sustituye la imagen, el entorno, la asignación de puertos ni la declaración de volúmenes del servicio. Evite agregar indicadores que dependan del host sin una necesidad documentada, porque los entornos de los ejecutores alojados pueden variar y algunos indicadores reducen el aislamiento.

Los servicios son dependencias desechables de un trabajo. Una instancia limpia facilita la reproducción e impide que una ejecución herede filas de otra. Cargue los datos de prueba en la configuración del flujo de trabajo o de las pruebas en vez de depender de datos manuales del ejecutor. Los pasos de un mismo trabajo pueden compartir el servicio; un trabajo dependiente tiene su propio contexto de ejecución y debe definir su propio servicio.

### Compare los patrones de conexión

| Diseño del trabajo | El proceso de prueba se conecta a | Asignación de puertos | Cuándo resulta útil |
|---|---|---|---|
| El trabajo se ejecuta en la máquina del ejecutor | `localhost:<host-port>` | Publique el puerto del servicio | Las herramientas de prueba existentes se ejecutan directamente en el ejecutor |
| El trabajo se ejecuta en un contenedor | `<service-label>:<container-port>` | Por lo general, no se necesita para el tráfico entre el trabajo y el servicio | Las herramientas y dependencias de prueba están juntas en contenedores |
| Servicio sin sonda de disponibilidad | La dirección puede resolverse antes de que el servicio acepte conexiones | Depende del diseño del trabajo | Solo es apropiado cuando existe otra barrera de disponibilidad confiable |

## Cómo funciona en la práctica

El equipo ejecuta las pruebas directamente en un ejecutor Ubuntu. PostgreSQL escucha en el puerto 5432 dentro de su contenedor de servicio, y el flujo de trabajo lo asigna al puerto 5432 del ejecutor. La comprobación de estado ejecuta `pg_isready` en el servidor local. Los valores siguientes son credenciales desechables para pruebas. La aplicación recibe la información de conexión mediante variables de entorno de los pasos, en lugar de incluirla en el código fuente de las pruebas.

```yaml
jobs:
  integration:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_DB: app_test
          POSTGRES_USER: app_test
          POSTGRES_PASSWORD: local_test_only
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U app_test -d app_test"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    steps:
      - uses: actions/checkout@v4
      - name: Run integration tests
        env:
          DB_HOST: localhost
          DB_PORT: ${{ job.services.postgres.ports[5432] }}
          DB_NAME: app_test
          DB_USER: app_test
          DB_PASSWORD: local_test_only
        run: ./scripts/integration-tests.sh
```

Primero, confirme que el trabajo se ejecuta en el ejecutor. Así, `localhost` es el host correcto para el proceso de prueba. La expresión lee el puerto de host asignado para el puerto del contenedor de servicio, por lo que el ejemplo sigue siendo compatible con un puerto de host asignado si se cambia la asignación. Segundo, inicie las pruebas solo después de que el servicio alcance el estado saludable. Tercero, permita que la aplicación realice sus comprobaciones habituales de conexión y esquema. Si el inicio falla, inspeccione los registros y el estado de salud del contenedor de servicio antes de cambiar la lógica de reintentos de la aplicación. Los rechazos reiterados de conexión suelen señalar un problema de disponibilidad o de selección de dirección; un rechazo de autenticación sugiere valores de entorno o comportamiento de inicialización; una tabla ausente apunta a la configuración de los datos de prueba o de las migraciones.

Si el trabajo de prueba usa `container: node:22` en su lugar, cambie el host de conexión a `postgres` y el puerto a `5432`. La etiqueta del servicio es el nombre de red dentro de la red compartida del trabajo. Para esta ruta no es necesario publicar un puerto de host. No use `localhost` desde dentro del contenedor del trabajo para acceder al contenedor independiente de PostgreSQL: localhost hace referencia al propio contenedor del trabajo.

Para revisar un fallo, registre el paso que falló, el host y el puerto de conexión, el estado de salud y si la ejecución inicializó el esquema. Evite reemplazar una sonda de disponibilidad por una espera fija prolongada. Mantenga deterministas los datos de prueba y créelos en cada trabajo. Si las pruebas se ejecutan en paralelo, gestione de forma segura los datos de prueba de la base de datos o asigne esquemas distintos a las pruebas.

:::predict Evidencia: el job de integración se ejecuta directamente en `ubuntu-latest`, PostgreSQL escucha en el puerto de container 5432 y el health check todavía no ha pasado cuando la primera prueba se conecta a `localhost`. ¿Qué se debe verificar antes de cambiar la lógica de reintento de la aplicación?
Respuesta: verifica el estado de salud del servicio y la asignación del puerto del host, y luego espera a que el job esté listo; un job basado en runner usa `localhost` y el puerto host asignado, mientras que un job de container usaría la etiqueta del servicio y el puerto de container.
:::

:::warning Errores comunes
- **Usar `localhost` en un trabajo en contenedor.** Use la etiqueta del servicio y su puerto interno en la red compartida.
- **Suponer que el contenedor está listo en cuanto se inicia.** Agregue una sonda de estado significativa y conserve las comprobaciones de conexión de la aplicación.
- **Asignar el lado equivocado de un par de puertos.** Distinga el puerto del contenedor de servicio del puerto de host del ejecutor.
- **Usar credenciales de producción para las pruebas.** Cree identidades desechables y mantenga los secretos fuera de los registros y del código fuente.
- **Depender del estado de un trabajo anterior.** Inicialice los datos y el esquema en cada trabajo que declare el servicio.
- **Tratar una comprobación de estado como una validación completa de la aplicación.** Verifique la autenticación, las migraciones y los datos de prueba en el proceso de prueba.
:::

:::exam-lens Enfoque del examen
- Seleccione un contenedor de servicio para una base de datos u otra dependencia del trabajo.
- Determine cuándo el trabajo usa una etiqueta de servicio y cuándo usa `localhost`.
- Interprete los puertos del contenedor y del host en una asignación de puertos.
- Agregue una comprobación de estado que espere a que haya disponibilidad significativa.
- Separe la configuración del entorno del servicio de la configuración de los pasos.
:::

## Resumen

- Un contenedor de servicio proporciona una dependencia con alcance de trabajo, como PostgreSQL.
- Los trabajos basados en el ejecutor acceden a los puertos de servicio publicados mediante localhost; los trabajos en contenedores usan la etiqueta del servicio.
- Las sondas de disponibilidad resuelven los problemas de tiempo de inicio, mientras que las pruebas siguen validando el comportamiento de la aplicación.
- Las opciones, el entorno y los puertos del contenedor resuelven necesidades de configuración distintas.
- Inicialice los datos de prueba en cada trabajo y use credenciales destinadas únicamente a las pruebas.
