---
id: awsscs-l-024
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: es
title: Asegure las rutas híbridas y reduzca la conectividad innecesaria
summary: Seleccione controles de conectividad privada y segmentación para entornos híbridos y, después, identifique y elimine las rutas que no
  sean necesarias.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design secure connectivity between hybrid and multi-cloud networks
  - Identify unnecessary network access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC?
  checked: '2026-12-13'
  expect:
  - Use a transit gateway
  - which acts as a central hub
  - Connect your VPCs to your on-premises networks using AWS Virtual Private Network
- url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
  title: What is AWS Site-to-Site VPN?
  checked: '2026-12-13'
  expect:
  - AWS Site-to-Site VPN
- url: https://docs.aws.amazon.com/vpc/latest/network-access-analyzer/what-is-network-access-analyzer.html
  title: What is Network Access Analyzer?
  checked: '2026-12-13'
  expect:
  - identify potential network paths that do not meet your specified requirements
- url: https://docs.aws.amazon.com/verified-access/latest/ug/what-is-verified-access.html
  title: What is AWS Verified Access?
  checked: '2026-12-13'
  expect:
  - you can provide secure access to your applications without requiring the use of a virtual private network (VPN)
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
Un fabricante conecta la red de su planta a AWS para una aplicación de telemetría de producción. Se está agregando un segundo entorno en la nube para análisis, y el diseño de VPN original permite que varias redes de oficina amplias accedan a la VPC. El equipo de operaciones de seguridad necesita conectividad resiliente y, al mismo tiempo, limitar qué usuarios y cargas de trabajo pueden llegar a cada aplicación.
:::

## Lo que necesita saber

### Elija la conectividad según los requisitos de red

AWS Site-to-Site VPN proporciona una conexión IPsec entre una VPC o red y una red externa. Puede ser adecuada para obtener conectividad cifrada a través de internet y se puede implementar con varios túneles para lograr disponibilidad. AWS Direct Connect proporciona una conexión de red dedicada desde una ubicación hasta AWS. Suele utilizarse para obtener conectividad privada constante o satisfacer requisitos de mayor rendimiento, considerando por separado los requisitos de cifrado. Direct Connect no es un firewall ni define a qué aplicaciones puede acceder una red conectada.

Transit Gateway actúa como concentrador central para enrutar tráfico entre las VPC y las conexiones locales. Un concentrador puede reducir la cantidad de conexiones punto a punto, pero también concentra las decisiones de enrutamiento. Las asociaciones y propagaciones de las tablas de rutas deben reflejar las zonas de confianza. Evite anunciar todas las redes a todas las conexiones de forma predeterminada. Los rangos de direcciones superpuestos complican el enrutamiento y deben resolverse o traducirse deliberadamente antes de conectar los entornos.

MAC Security (MACsec) protege los enlaces Ethernet punto a punto compatibles en la capa de enlace de datos. Es pertinente para ciertas conexiones de Direct Connect en las que el servicio y la ubicación física lo admiten. No reemplaza el filtrado de la capa IP, las comprobaciones de identidad ni la autorización de aplicaciones. Elija el tipo de conexión según los requisitos de disponibilidad, rendimiento, latencia, cifrado y operación; después, agregue controles en el límite de la carga de trabajo.

### Separe la conectividad de red del acceso de los usuarios

Una VPN establece conectividad de red. Eso no significa automáticamente que todas las personas de la red conectada deban acceder a todas las aplicaciones. AWS Verified Access proporciona acceso a aplicaciones sin requerir una conexión VPN tradicional, mediante la evaluación de las políticas de acceso configuradas y del contexto de identidad y dispositivo. Es adecuado para casos de acceso a aplicaciones en los que el contexto del usuario y del dispositivo debe influir en la autorización. No es un reemplazo general de rutas para todos los protocolos de carga de trabajo.

Las rutas entre cargas de trabajo siguen necesitando controles de red. Un servicio del centro de datos puede llamar a una API en AWS, mientras que un trabajador de AWS puede necesitar una ruta distinta de regreso a una base de datos de la planta. Defina claramente la dirección y quién inicia la conexión. Use grupos de seguridad y segmentación de red para restringir los flujos de servicio permitidos. Para el acceso de usuarios, use un patrón de acceso basado en identidad cuando corresponda y, después, asegúrese de que las rutas de red no creen una vía alternativa más amplia.

### Encuentre y elimine las rutas que excedan los requisitos

Network Access Analyzer ayuda a identificar las rutas de red hacia y desde los recursos, según los ámbitos de acceso especificados. Úselo para comprobar si se puede acceder a un recurso desde una puerta de enlace de internet, una red determinada u otro límite definido. Los hallazgos de conectividad de red de Amazon Inspector pueden identificar rutas de exposición asociadas a recursos compatibles. Estos hallazgos sirven como datos para la investigación, no como prueba automática de que sea posible aprovechar una aplicación vulnerable.

Compare las rutas observadas o modeladas con el inventario de flujos aprobado. Puede existir una ruta de acceso a través de una ruta de red, una conexión de emparejamiento, una puerta de enlace de tránsito, una puerta de enlace de internet, un balanceador de carga o un grupo de seguridad. La ruta podría ser intencional pero no estar documentada, o podría estar obsoleta. Determine quién es el responsable y cuál es la necesidad del negocio antes de eliminarla. Un control que elimine una ruta de emergencia válida sin un reemplazo operativo puede causar una interrupción.

### Diseñe la segmentación en entornos híbridos

Cree un diagrama de zonas de confianza que muestre las redes locales, las VPC en la nube, los servicios compartidos y los proveedores externos. Asigne a cada conexión un propósito, un rango de origen, un rango de destino, un protocolo, un responsable y una fecha de revisión. Mantenga separados el tráfico de administración, producción, desarrollo y socios. Un concentrador de enrutamiento compartido no debe borrar esos límites. Use tablas de rutas o conexiones separadas cuando sea necesario y evite la propagación amplia de rutas que genere conectividad transitiva accidental.

Los controles híbridos requieren probar ambas direcciones de enrutamiento y el comportamiento ante fallos. Un túnel o enlace redundante solo ayuda si las rutas convergen según lo previsto y la red remota tiene una ruta de retorno. Pruebe la conmutación por error durante una ventana controlada. Verifique por separado el comportamiento del DNS, ya que la resolución de nombres puede dirigir a los clientes a un punto de conexión inaccesible o no previsto. Supervise el estado de los túneles y el estado de la aplicación, teniendo en cuenta que un túnel activo no demuestra que se pueda acceder a un servicio específico.

| Necesidad | Control candidato | Pregunta de seguridad |
|---|---|---|
| Conectividad cifrada a través de una red IP | Site-to-Site VPN | ¿Qué CIDR y rutas se intercambian y cómo se prueba la conmutación por error? |
| Enlace dedicado a AWS | Direct Connect | ¿Qué controles de cifrado y filtrado protegen el tráfico? |
| Muchas VPC y conexiones externas | Transit Gateway | ¿Qué tabla de rutas expone cada conexión a qué redes? |
| Acceso de usuarios a aplicaciones seleccionadas | Verified Access | ¿Qué contexto de identidad y dispositivo concede la sesión de la aplicación? |
| Analizar rutas de red no deseadas | Network Access Analyzer | ¿Qué ruta modelada incumple el inventario de flujos aprobado? |

## Cómo funciona en la práctica

El fabricante comienza con un requisito de conectividad: los controladores de la planta envían telemetría a un servicio de ingesta de AWS, mientras que solo un grupo de operaciones designado puede acceder a un portal de mantenimiento. La red de la planta no debe iniciar sesiones hacia la VPC de análisis. Antes de elegir una conexión, los ingenieros documentan los CIDR separados, los puertos de aplicación, los responsables y la dirección de los datos.

Para la ruta de la planta a AWS, el equipo de arquitectura compara Site-to-Site VPN con Direct Connect. El sitio existente ya cuenta con conectividad redundante a internet y un ancho de banda moderado, por lo que se selecciona VPN para la conexión enrutada privada inicial. Se utilizan dos túneles y solo se enruta el rango de origen de telemetría de la planta a las subredes de ingesta. El equipo de destino se asegura de que las respuestas regresen por la conexión prevista. Cuando el rendimiento o un transporte privado predecible se conviertan en requisitos, el equipo podrá evaluar Direct Connect y documentar por separado los controles de cifrado y filtrado.

La nueva VPC de análisis se conecta a un Transit Gateway. El equipo de redes la coloca en una tabla de rutas que recibe únicamente la ruta al servicio de datos compartido que necesita. No asocia la conexión de análisis con la tabla de rutas de la planta. Un grupo de seguridad en la interfaz de ingesta acepta conexiones al puerto de escucha de telemetría únicamente desde el rango de origen de la planta. Otro grupo de aplicaciones controla las llamadas desde el nivel de ingesta hacia análisis. Esto crea una aplicación de controles por capas: la visibilidad de las rutas limita las vías de acceso y los grupos de seguridad restringen las cargas de trabajo que pueden utilizarlas.

Una revisión trimestral usa Network Access Analyzer con ámbitos que representan los límites externos e internos aprobados. Un resultado muestra que una instancia de pruebas heredada puede recibir tráfico de una puerta de enlace de internet porque la ruta de su subred y el grupo de seguridad permiten una vía de acceso. El responsable de la instancia confirma que las pruebas terminaron hace meses. El equipo elimina la ruta pública y comprueba que el analizador ya no la informa. Otro hallazgo corresponde a un balanceador de carga público aprobado, que se documenta como una excepción con un responsable y una fecha de revisión, en lugar de eliminarlo sin comprobarlo.

Durante una conmutación por error planificada del túnel, el equipo de operaciones comprueba el estado del túnel, la selección de rutas y una solicitud sintética desde la planta hasta el punto de conexión de ingesta. El responsable de la aplicación confirma que llegan los registros. El equipo también verifica que la VPC de análisis aún no pueda iniciar una conexión con los controladores de la planta. Las pruebas positivas y negativas se incluyen en la evidencia del cambio. Esto permite detectar una propagación accidental de rutas que una métrica sencilla de «túnel activo» no revelaría.



:::predict Verificación de evidencia: Se puede acceder a un servicio de un socio mediante una ruta híbrida amplia, aunque la carga de trabajo necesita un solo endpoint de servicio administrado. ¿Cómo debe reducir el equipo la exposición?
Documente el origen, el destino, el protocolo y la autorización del servicio requeridos; luego use un endpoint privado adecuado o una ruta de PrivateLink cuando sea compatible. Inspeccione las rutas y los límites de seguridad para detectar accesos amplios que permanezcan, y use Network Access Analyzer para identificar rutas que incumplan el requisito declarado.
:::

```oca-lab
{
  "id": "awsscs-024-private-path",
  "type": "branch",
  "title": "Revisar una ruta híbrida a un servicio",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una carga de trabajo necesita un servicio administrado compatible, pero su ruta híbrida permite un alcance de red amplio. ¿Cuál es la revisión de diseño preferida?",
      "choices": [
        {
          "label": "Conservar la ruta híbrida amplia porque la aplicación ya llega al servicio.",
          "verdict": "avoid",
          "outcome": "La carga de trabajo mantiene el acceso a destinos ajenos.",
          "explain": "Una solicitud que funciona demuestra conectividad. La revisión también debe evaluar el alcance de la ruta."
        },
        {
          "label": "Evaluar una ruta compatible con endpoint privado y limitar las rutas y la autorización al servicio requerido.",
          "verdict": "best",
          "outcome": "El diseño reduce el alcance de red y mantiene las comprobaciones de autorización del servicio.",
          "explain": "La conectividad privada puede reducir la exposición, pero no concede acceso al servicio por sí sola.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Network Access Analyzer identifica una ruta no deseada desde una subred del socio. ¿Qué debe hacer la persona responsable?",
      "choices": [
        {
          "label": "Confirmar que la ruta queda fuera del requisito, ajustar la ruta o el límite responsable y volver a ejecutar el análisis.",
          "verdict": "best",
          "outcome": "La corrección se vincula con la ruta y luego se vuelve a confirmar el requisito.",
          "explain": "Un hallazgo es una ruta potencial que debe evaluarse, y volver a ejecutar el análisis comprueba el diseño revisado."
        },
        {
          "label": "Descartar la ruta inesperada porque los registros de flujo recientes no muestran tráfico coincidente.",
          "verdict": "avoid",
          "outcome": "La subred del socio aún conserva una ruta posible.",
          "explain": "Un hallazgo de configuración describe un alcance potencial. La falta de tráfico observado en una muestra no lo resuelve."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Tratar VPN o Direct Connect como controles de autorización. Use rutas y filtros de carga de trabajo para restringir los flujos de red.
- Suponer que un enlace dedicado proporciona cifrado automáticamente. Compruebe los requisitos del servicio y del enlace seleccionados.
- Anunciar todas las rutas a través de un concentrador de tránsito. Limite la visibilidad de las rutas a las necesidades de comunicación documentadas.
- Usar una alerta de túnel activo como única prueba de estado. Verifique un flujo de aplicación real y la ruta de retorno prevista.
- Eliminar una ruta indicada por un hallazgo del analizador sin confirmar quién es el responsable. Primero valide el requisito del negocio y la ruta de reemplazo.
- Confundir el acceso de usuarios a aplicaciones con las comunicaciones de red entre cargas de trabajo. Cuando corresponda, use acceso basado en identidad para las sesiones de usuario y mantenga controles separados para las cargas de trabajo.
:::

:::exam-lens Enfoque del examen
- Seleccione VPN, Direct Connect y Transit Gateway según la topología y los requisitos de conexión.
- Reconozca MACsec como protección del enlace con un alcance limitado, no como una política de aplicación.
- Distinga la conectividad de red de la autorización de usuarios para acceder a una aplicación.
- Use el análisis de conectividad para identificar rutas que incumplan un diseño de acceso aprobado.
- Segmente las rutas híbridas y verifique tanto la conmutación por error como los flujos prohibidos.
:::

## Resumen

- Los servicios de conectividad crean rutas; no definen todas las acciones permitidas en cada aplicación.
- El enrutamiento de tránsito debe preservar los límites de confianza mediante tablas de rutas deliberadas.
- Verified Access aborda las decisiones de acceso de los usuarios a las aplicaciones, mientras que los flujos entre cargas de trabajo requieren controles propios.
- Las herramientas de análisis de conectividad ayudan a revelar rutas que deben revisarse según la intención del negocio.
- Valide el flujo de ida, el enrutamiento de retorno, la conmutación por error y los casos negativos.
