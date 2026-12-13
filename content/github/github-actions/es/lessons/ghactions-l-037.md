---
exam: github-actions
lang: es
id: ghactions-l-037
title: Federar una identidad de implementación con OIDC
summary: Reemplace una credencial de nube almacenada por un token de corta duración emitido después de que se confíe en una
  identidad de GitHub Actions restringida.
---

## Escenario

Una empresa de medios implementa una imagen de contenedor desde su rama `release` en una cuenta de producción en la nube. Actualmente, el flujo de trabajo lee una clave de acceso estática a la nube de los secretos del repositorio, y el equipo de plataforma debe rotarla después de cada cambio de contratista. La revisión de seguridad solicita autenticación federada que solo confíe en el repositorio y el contexto de implementación previstos.

## Lo que necesita saber

### Intercambio de identidad en lugar de una clave almacenada

OpenID Connect (OIDC) permite que un flujo de trabajo solicite a GitHub un token de identidad firmado y lo presente a un proveedor de identidad externo. El lado de la nube valida el token y, cuando se cumplen las condiciones de confianza, emite un token de acceso a la nube de corta duración. El flujo de trabajo usa ese token de acceso para la implementación. Esto elimina la necesidad de guardar una credencial de nube de larga duración en los secretos de GitHub, pero no elimina la necesidad de autorizar cuidadosamente el flujo de trabajo.

El intercambio implica dos decisiones de confianza. GitHub emite un token para una ejecución de flujo de trabajo específica. El proveedor de nube decide si el emisor, la audiencia y el sujeto del token, u otras declaraciones, satisfacen la política configurada. Considere la política de nube como el límite efectivo. Un permiso de flujo de trabajo que permite solicitar un token no concede por sí mismo permiso para modificar un recurso de nube.

### Permisos del flujo de trabajo y confianza del proveedor

El flujo de trabajo o el trabajo que solicita un token OIDC debe tener `id-token: write`. Ese permiso permite que el trabajo solicite el token. No es un permiso general de escritura en la nube ni cambia los permisos del repositorio `GITHUB_TOKEN`. Configure los demás permisos por separado, con el conjunto mínimo que necesite el trabajo. Una implementación que extrae el código fuente también puede necesitar `contents: read`.

El proveedor de nube debe estar configurado para confiar en el emisor OIDC de GitHub y emitir credenciales solo cuando se cumplan las condiciones de las declaraciones. Se requiere al menos una condición para impedir que los repositorios no confiables obtengan acceso. Según el diseño del flujo de trabajo y las condiciones admitidas por el proveedor, un sujeto puede identificar un repositorio y una rama, o un entorno protegido. Un comodín amplio puede incluir accidentalmente bifurcaciones u otras ramas. Haga coincidir las declaraciones que representan el límite de implementación previsto y pruebe tanto los casos permitidos como los denegados.

Las declaraciones y los formatos de sujeto pueden cambiar a medida que evoluciona GitHub. La referencia actual de OIDC documenta declaraciones estándar como `iss`, `aud` y `sub`, y menciona formatos de sujeto inmutables más recientes para algunos repositorios. Copiar una cadena de sujeto antigua en una nueva política de confianza sin comprobar el formato real del repositorio puede hacer que falle una implementación válida. Por el contrario, una condición demasiado amplia puede autorizar silenciosamente más flujos de trabajo de los previstos. Use la referencia actual y la guía de configuración específica del proveedor de nube que utilice.

### Entornos y flujos de trabajo reutilizables

Un entorno de GitHub puede añadir restricciones de rama o etiqueta y reglas de aprobación a una implementación. Si la política de confianza de la nube se basa en una declaración de entorno, el flujo de trabajo debe hacer referencia a ese entorno, y sus reglas de protección deben corresponder al proceso de cambios. La aprobación del entorno y la confianza OIDC son controles separados: uno determina si un trabajo de implementación continúa en GitHub, mientras que el otro determina si el proveedor externo acepta el token de identidad.

Los flujos de trabajo reutilizables pueden centralizar la lógica de implementación, pero el permiso del token debe concederse en el contexto adecuado del llamador o del trabajo. Los flujos de trabajo reutilizables externos tienen consideraciones adicionales sobre permisos que GitHub documenta. Mantenga las condiciones de confianza alineadas con la identidad real del flujo de trabajo, incluidos los detalles del flujo de trabajo reutilizable cuando corresponda. Un flujo de trabajo de implementación no debe obtener acceso a producción solo porque otro flujo de trabajo utilice el mismo archivo reutilizable.

### Comparación de opciones de credenciales

| Método | Duración y manejo de la credencial | Control principal que debe revisar |
|---|---|---|
| Clave de nube de larga duración en un secreto | Almacenada hasta que se rote o revoque | Acceso al secreto, rotación y exposición accidental |
| Token OIDC intercambiado por acceso a la nube | El token de identidad y la credencial intercambiada están vinculados a la ejecución o son de corta duración, según el comportamiento del proveedor | Condiciones de las declaraciones, audiencia, alcance y permisos del rol de nube |
| Cuenta de servicio compartida amplia | A menudo se reutiliza entre repositorios o trabajos | Gran radio de impacto y límites de propiedad difíciles de definir |

OIDC no hace que un rol de nube tenga automáticamente los mínimos privilegios necesarios. El rol del proveedor aún necesita permisos limitados para la implementación real. Un token de corta duración todavía puede causar daños durante su vigencia si su rol puede modificar recursos no relacionados.

OIDC elimina la necesidad de guardar una clave de nube de larga duración en GitHub, pero no elimina la necesidad de diseñar la autorización. GitHub emite un token de identidad firmado para un trabajo del flujo de trabajo, y el proveedor de nube comprueba sus declaraciones frente a una configuración de confianza antes de conceder acceso a la nube. Configure esa confianza para identificar el repositorio previsto y, cuando corresponda, la rama, el entorno o el flujo de trabajo reutilizable. Evite una regla que acepte todos los repositorios de una organización si solo se prevé un proyecto de implementación. El flujo de trabajo también necesita permiso para solicitar un token de ID, y el trabajo debe recibir el rol de nube mínimo que admita su tarea. Revise las declaraciones del token que espera el proveedor y asegúrese de que el sujeto del flujo de trabajo coincida con ellas. Para producción, vincule el trabajo a un entorno protegido y mantenga la política del proveedor alineada con el mismo límite de implementación. Un intercambio de token satisfactorio demuestra que se cumplieron las condiciones de identidad, pero no demuestra por sí solo que los permisos de nube del trabajo tengan un alcance limitado.

## Cómo funciona en la práctica

Primero, el equipo de plataforma crea una entrada de proveedor de identidad de nube para el emisor de GitHub y, luego, crea un rol cuya política de confianza coincida con el repositorio y el contexto de publicación. La sintaxis varía según el proveedor, así que no copie ejemplos de AWS, Azure o Google de uno a otro. El flujo de trabajo solicita un token OIDC y una acción de inicio de sesión del proveedor lo intercambia por credenciales de nube. El siguiente fragmento muestra la estructura de permisos del lado de GitHub; la acción del proveedor y sus entradas deben seguir la guía oficial de ese proveedor.

```yaml
name: deploy
on:
  push:
    branches: [release]
permissions:
  contents: read
jobs:
  production:
    environment: production
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@FULL_COMMIT_SHA
      - name: Exchange GitHub identity for cloud access
        uses: PROVIDER/OIDC-ACTION@FULL_COMMIT_SHA
```

Las referencias de marcador de posición son intencionales: seleccione la acción mantenida por el proveedor y verifíquela, y fíjela según la política de seguridad de acciones. Configure la política de confianza externa para que coincida con el repositorio previsto y con la declaración de publicación o de entorno. Conceda al rol de nube resultante solo las operaciones de implementación que requiera este trabajo. Evite añadir permisos no relacionados en el ámbito del flujo de trabajo cuando solo un trabajo necesita OIDC.

Para el despliegue, pruebe una ejecución desde el contexto de publicación permitido y verifique que el registro de auditoría del proveedor muestre el sujeto y el rol esperados. Después, pruebe una ejecución desde una rama o un repositorio no confiable y confirme que el proveedor deniegue el intercambio. Compruebe que el trabajo no pueda obtener credenciales de producción antes de la aprobación del entorno, si la aprobación forma parte del diseño. Documente los valores de las declaraciones y el límite del rol para que las transferencias o los cambios de nombre del repositorio, o los cambios de formato de las declaraciones, activen una revisión deliberada.

## Errores comunes

- **Tratar `id-token: write` como autorización de nube.** Solo habilita la solicitud del token de GitHub. La política de confianza y los permisos del rol del proveedor determinan la autorización.
- **Dejar demasiado amplia la condición del proveedor.** Una condición que coincida con todas las ramas o todos los repositorios puede autorizar flujos de trabajo imprevistos. Restrinja las declaraciones de identidad al límite de implementación.
- **Reutilizar un valor de sujeto copiado sin verificarlo.** Confirme el formato actual de las declaraciones del repositorio y la sintaxis de coincidencia del proveedor.
- **Asignar el permiso a un ámbito innecesariamente amplio.** Conceda acceso al token OIDC al trabajo de implementación que lo necesite y especifique explícitamente los demás permisos requeridos.
- **Suponer que OIDC reemplaza el principio de mínimos privilegios.** Limite estrictamente el alcance del rol de nube y revise sus permisos por separado de la duración del token.
- **Omitir las pruebas negativas.** Verifique que una rama, un entorno o un repositorio no autorizado no pueda intercambiar un token.

## Enfoque del examen

- Distinga el permiso para solicitar un token de GitHub de la autorización de nube.
- Identifique la función de las condiciones de confianza del proveedor sobre las declaraciones del token.
- Elija la federación OIDC cuando un flujo de trabajo necesite acceso a la nube sin una credencial almacenada de larga duración.
- Reconozca que la protección del entorno, la confianza de identidad y los permisos del rol de nube son controles separados.

## Resumen

- OIDC permite que GitHub Actions intercambie la identidad de una ejecución por acceso externo de corta duración.
- El flujo de trabajo que realiza la solicitud necesita `id-token: write`, que no concede acceso a los recursos de nube.
- El proveedor de nube debe validar el emisor y las condiciones de las declaraciones antes de emitir credenciales.
- Restrinja tanto la identidad del flujo de trabajo de confianza como el rol de nube resultante.
- Pruebe una implementación permitida y una identidad denegada antes de confiar en la política.
