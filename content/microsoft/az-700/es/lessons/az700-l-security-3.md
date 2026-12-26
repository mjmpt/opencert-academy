---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: es
title: Diseño y configuración de directivas de WAF de Azure
summary: Ubica las directivas de WAF en el punto de cumplimiento HTTP correcto, ajusta las reglas administradas y personalizadas, y pasa de la
  detección a la prevención con evidencia de los registros.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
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
Una empresa minorista ofrece una tienda pública mediante Azure Front Door y una aplicación regional de pedidos detrás de Application Gateway. Una revisión de seguridad exige protecciones administradas contra ataques web comunes, pero el equipo de aplicaciones tiene parámetros de consulta personalizados que pueden generar falsos positivos. El equipo debe elegir la ubicación adecuada del WAF, ajustar de forma segura el comportamiento de las directivas y asociarlas al agente de escucha o punto de conexión previsto.
:::

## Lo que necesitas saber

### Qué evalúa un WAF

Un firewall de aplicaciones web inspecciona las solicitudes HTTP en busca de patrones asociados con ataques en la capa de aplicación. Las directivas de WAF de Azure contienen el modo operativo, los conjuntos de reglas administradas, las reglas personalizadas y las exclusiones. Las reglas administradas proporcionan lógica de detección mantenida por el proveedor para amenazas comunes. Las reglas personalizadas expresan condiciones específicas de la aplicación, como restricciones de direcciones IP de origen o atributos de solicitudes. Las exclusiones impiden que determinadas reglas administradas inspeccionen componentes seleccionados de la solicitud cuando un falso positivo confirmado afecta al tráfico legítimo.

Una exclusión es una excepción limitada, no una forma de desactivar la protección de manera global. Identifica la regla, la variable de coincidencia y el selector exactos que producen el falso positivo. Confirma que la aplicación realmente necesita la entrada excluida. Mantén la excepción dentro del ámbito de la directiva aplicable más pequeño y registra por qué existe. Las exclusiones amplias pueden ocultar contenido malicioso en campos que aún necesitan inspección.

### Ubicación en Front Door y Application Gateway

Azure Front Door es un servicio perimetral global adecuado para aplicaciones expuestas a Internet que necesitan entrada HTTP global y distribución perimetral. La directiva de WAF se asocia a recursos de Front Door, como un dominio o un punto de conexión de ruta, según el ámbito de la directiva. Application Gateway es un servicio regional de entrega de aplicaciones, y su WAF protege el tráfico que pasa por esa puerta de enlace. Su directiva de WAF se puede asociar en el ámbito de la puerta de enlace, el agente de escucha o una regla basada en rutas. El ámbito determina qué solicitudes heredan la directiva.

Elige la ubicación del WAF que corresponda a la ruta real de las solicitudes. Si los usuarios entran por Front Door y luego llegan a un origen de Application Gateway, ambos servicios pueden formar parte de la ruta, pero cada directiva protege el tráfico en su propio punto de cumplimiento. No trates una directiva de WAF como un filtro de red independiente que protege un back-end al que los usuarios pueden llegar por otra ruta sin protección. Restringe las rutas alternativas cuando la arquitectura requiera inspección.

### Modos de detección y prevención

El modo de detección evalúa las solicitudes y registra las coincidencias sin bloquearlas. Úsalo durante los ajustes iniciales o al investigar un posible falso positivo. No proporciona protección activa. El modo de prevención aplica la acción configurada a las solicitudes que coinciden, lo que suele incluir el bloqueo y el registro. Planifica una transición controlada: observa el tráfico real, revisa los registros, ajusta solo las exclusiones o configuraciones de reglas justificadas y luego habilita la prevención con supervisión y un plan de reversión.

No deduzcas que una directiva protege el tráfico solo porque existe. La directiva debe estar habilitada, asociada al ámbito de recursos correcto y situada en la ruta del tráfico. Confirma la configuración de diagnóstico y revisa el destino correcto de los registros de WAF. Una directiva en modo de detección puede informar de coincidencias que parecen ataques y, aun así, permitir que la solicitud llegue a la aplicación. Este comportamiento es útil durante los ajustes, pero no cumple un requisito de bloquear esas solicitudes.

### Conjuntos de reglas administradas y reglas personalizadas

Los conjuntos de reglas administradas y sus versiones disponibles dependen del producto y el nivel del WAF. Consulta la documentación actual del producto antes de elegir un conjunto de reglas. Un conjunto de reglas más reciente puede mejorar la cobertura, pero también puede cambiar las coincidencias y aumentar los falsos positivos. Prueba los cambios en el conjunto de reglas en modo de detección, examina los registros y prueba el comportamiento representativo de la aplicación antes de pasar a la prevención.

Las reglas administradas y las personalizadas tienen propósitos distintos. Las reglas administradas detectan patrones de ataque conocidos en los componentes de las solicitudes. Las reglas personalizadas codifican políticas locales, como permitir un rango conocido de un socio o bloquear un método no permitido. Su orden de evaluación y acción son importantes. Una regla personalizada de permiso puede afectar a la aplicación de inspecciones posteriores, según el producto y la semántica de la regla. Consulta la documentación específica de las reglas de Front Door o Application Gateway en lugar de suponer que una regla con la misma etiqueta se comporta igual en ambos productos.

### Comparación de decisiones sobre directivas

| Necesidad | WAF de Front Door | WAF de Application Gateway |
| --- | --- | --- |
| Proteger un punto de entrada HTTP global | Asocia la directiva al ámbito de Front Door que recibe el dominio o la ruta | No es el punto de cumplimiento perimetral global |
| Proteger un agente de escucha de puerta de enlace regional | Puede inspeccionar antes en el perímetro, pero no sustituye al ámbito de la puerta de enlace | Asocia la directiva a la puerta de enlace, al agente de escucha o al ámbito de ruta según sea necesario |
| Observar posibles falsos positivos | El modo de detección registra las coincidencias y permite las solicitudes | El modo de detección registra las coincidencias y permite las solicitudes |
| Bloquear solicitudes coincidentes | El modo de prevención aplica las acciones configuradas | El modo de prevención aplica las acciones configuradas |
| Eximir un campo de solicitud confirmado | Configura una exclusión limitada en la directiva | Configura una exclusión limitada en la directiva |

## Cómo funciona en la práctica

El equipo de la tienda empieza con una directiva de WAF de Front Door en modo de detección. La API de pedidos detrás de Application Gateway tiene su propia directiva porque el agente de escucha regional también es un punto de entrada directo para el tráfico aprobado de socios. El equipo de seguridad identifica un argumento de consulta llamado `searchText` que activa una regla administrada debido a un formato de consulta heredado documentado.

Usa el portal para crear la directiva para el producto correcto, selecciona un conjunto de reglas administradas adecuado y compatible con el nivel implementado, y empieza en modo de detección. Asocia la directiva de Front Door al dominio o la ruta de Front Door previstos. Para Application Gateway, selecciona la puerta de enlace, el agente de escucha o la regla de ruta que realmente gestiona la solicitud. Evita aplicar una directiva en el ámbito del agente de escucha a un host no relacionado con requisitos distintos.

Un ciclo de ajuste seguro es el siguiente:

1. Envía el tráfico normal de la tienda y de la API a través del punto de cumplimiento del WAF. Comprueba que no se pueda acceder al origen por una ruta pública no prevista.
2. Habilita los registros de diagnóstico y registra la hora, la ruta de solicitud, la regla coincidente, la acción y el ámbito de la directiva para cada evento informado.
3. Reproduce la solicitud legítima en un entorno de prueba y confirma qué componente preciso de la solicitud activó la coincidencia.
4. Agrega una exclusión limitada solo para la variable y el selector exactos, y únicamente si la aplicación lo requiere. No eximas toda la cadena de consulta para silenciar una sola coincidencia.
5. Vuelve a probar tanto la solicitud legítima como solicitudes representativas que parezcan ataques. Una prueba que solo confirme la solicitud de negocio puede pasar por alto una excepción demasiado amplia.
6. Cambia al modo de prevención cuando los responsables acepten la evidencia de los registros y las exclusiones. Supervisa las solicitudes bloqueadas y conserva un procedimiento de reversión.

Una directiva de Application Gateway se puede crear mediante el portal o con recursos ARM/Bicep. Una declaración de recursos simplificada muestra el concepto de asociación. Los valores de producción, como el tipo y la versión del conjunto de reglas, deben coincidir con los valores admitidos actualmente para la puerta de enlace implementada.

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

Este recurso de directiva aún necesita una configuración de reglas administradas y una asociación al ámbito previsto de Application Gateway. Revisa la versión de la API y el esquema en la documentación actual de Microsoft antes de implementarlo. Una declaración de directiva incompleta no es una configuración de WAF lista para producción.

Cuando se bloquee una solicitud tras cambiar al modo de prevención, correlaciona la solicitud del cliente con el registro del WAF y la regla coincidente. Si el evento es legítimo, identifica el cambio de ajuste seguro más limitado. Si es malicioso, conserva el bloqueo y usa el registro como evidencia del incidente. Comprueba por separado la respuesta de la aplicación, ya que un 403 también puede proceder de la autorización de la aplicación o de otro proxy.

### Revisión guiada del ajuste de WAF

Mantengan precisa la evidencia de cada solicitud: producto, agente de escucha o ruta, origen, marca de tiempo, ruta de solicitud, regla coincidente, acción y componente indicado en el registro. Front Door y Application Gateway pueden inspeccionar una misma solicitud, así que identifiquen qué punto de aplicación generó el evento. Una respuesta correcta en el perímetro no demuestra que una puerta de enlace regional haya aceptado la misma solicitud. La exclusión de una directiva tampoco se aplica a otra.

El modo de detección puede ayudar al responsable a observar coincidencias durante el ajuste, pero no las bloquea. El modo de prevención puede bloquear una solicitud legítima si una regla administrada interpreta como sospechoso un campo específico de la aplicación. Reproduzcan la solicitud en un entorno de prueba, determinen si la aplicación necesita ese campo y limiten cualquier excepción al selector y la directiva más específicos. Después, prueben una solicitud normal de negocio y otra representativa de un ataque. Revisen el resultado con los responsables de la aplicación y de seguridad antes de promover el cambio de directiva. Si la evidencia no confirma un falso positivo, mantengan la protección e investiguen el comportamiento de la aplicación.
:::predict Una directiva WAF de Application Gateway en modo de prevención bloquea un webhook de un socio, mientras que las solicitudes de Front Door a la tienda siguen funcionando. El registro del WAF indica una regla administrada y un campo específico de la solicitud. ¿Qué debería verificar el operador antes de cambiar la directiva?
Confirmen que la solicitud haya entrado por el agente de escucha previsto de Application Gateway, inspeccionen la regla y el campo coincidentes, y reproduzcan el webhook legítimo en un entorno controlado. Si la aplicación necesita ese campo, consideren únicamente una exclusión acotada para la variable y el selector confirmados. Después, vuelvan a probar solicitudes legítimas y representativas de ataques. Mantengan separada la evidencia de Front Door porque las directivas protegen distintos puntos de aplicación. No deshabiliten el conjunto de reglas administradas de forma global para restaurar una sola solicitud.
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "Ajustar un falso positivo del WAF sin debilitar la directiva",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "En modo de detección, el registro del WAF de Application Gateway muestra una coincidencia de regla administrada con `searchText` en un webhook válido de un socio. ¿Qué debería hacer el responsable de la directiva antes de habilitar el modo de prevención?",
      "choices": [
        {
          "label": "Reproducir la solicitud válida, confirmar que el campo es necesario y probar una exclusión acotada junto con solicitudes representativas de ataques.",
          "verdict": "best",
          "outcome": "El responsable puede ajustar el conflicto confirmado con la aplicación y comprobar que los patrones maliciosos sigan siendo detectables.",
          "explain": "Las exclusiones deben apuntar a la variable y el selector confirmados más específicos. Validen tanto el tráfico de negocio como entradas representativas de ataques antes de cambiar la aplicación de reglas.",
          "next": "second"
        },
        {
          "label": "Deshabilitar el conjunto de reglas administradas porque coincidió con una solicitud válida.",
          "verdict": "avoid",
          "outcome": "El cambio elimina protecciones más amplias sin demostrar que todo el tráfico coincidente sea seguro.",
          "explain": "Un solo falso positivo no justifica deshabilitar detecciones administradas que no guardan relación. Reproduzcan la solicitud e identifiquen primero la regla y la variable exactas."
        }
      ]
    },
    "second": {
      "prompt": "La exclusión ya se probó. ¿Qué hay que comprobar antes de afirmar que el WAF protege la tienda y la ruta del socio?",
      "choices": [
        {
          "label": "Confiar en el nombre del recurso de la directiva y en una respuesta correcta de la tienda como prueba de ambas rutas.",
          "verdict": "avoid",
          "outcome": "La ruta del socio podría seguir sin protección aunque la solicitud a la tienda funcione.",
          "explain": "La existencia de una directiva no demuestra que esté asociada ni que aplique a todas las rutas. Validen el alcance de cada producto y la evidencia de las solicitudes correspondientes."
        },
        {
          "label": "Verifiquen la asociación de la directiva en los alcances reales de Front Door y Application Gateway. Después, confirmen que ninguna ruta directa alternativa al origen eluda la inspección.",
          "verdict": "best",
          "outcome": "La revisión comprueba que cada ruta de solicitud llegue a la directiva prevista para su punto de aplicación.",
          "explain": "Una directiva WAF solo protege el tráfico que llega a su alcance asociado. Comprueben la ruta y el agente de escucha reales, y prueben cualquier ruta alternativa al origen."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Dejar una directiva de producción en modo de detección.** La detección informa de las coincidencias, pero las permite. Pasa al modo de prevención cuando terminen los ajustes y el requisito de bloqueo esté vigente.
- **Crear una directiva sin asociarla.** Verifica el ámbito de la directiva en el punto de conexión real de Front Door o en el agente de escucha y la ruta de Application Gateway.
- **Suponer que la directiva perimetral protege el acceso directo al origen.** Revisa las rutas públicas alternativas y cierra las que eludan el punto de cumplimiento previsto.
- **Agregar una exclusión amplia para un falso positivo.** Exime solo el componente exacto de la solicitud y la regla que se hayan validado.
- **Copiar una elección de conjunto de reglas entre productos sin comprobar la compatibilidad.** Confirma el nivel, el producto y la versión actual del conjunto de reglas.
- **Tratar una solicitud bloqueada como prueba de que la bloqueó el WAF.** Correlaciona las marcas de tiempo, la directiva, la regla y los registros de diagnóstico antes de cambiar la configuración.
:::

:::exam-lens Enfoque del examen
- Elige la ubicación del WAF de Front Door o Application Gateway según la arquitectura del tráfico.
- Distingue el modo de detección del modo de prevención e indica el efecto en las solicitudes.
- Configura una directiva con reglas administradas, reglas personalizadas y exclusiones de ámbito limitado.
- Elige un ámbito de asociación adecuado para dominios, puertas de enlace, agentes de escucha o rutas.
- Diagnostica un falso positivo mediante los registros del WAF antes de ajustar la directiva.
:::

## Resumen

- Las directivas de WAF contienen el modo, las reglas y las exclusiones.
- El modo de detección observa y registra. El modo de prevención aplica las acciones configuradas.
- Front Door y Application Gateway protegen distintos puntos de una ruta HTTP.
- El ámbito de asociación de la directiva determina qué solicitudes reciben protección.
- Ajusta los falsos positivos con evidencia y exclusiones limitadas.
- Confirma que las rutas de acceso directo al origen no eludan el WAF previsto.
