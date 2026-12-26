---
id: cissp-l-8.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.2
lang: es
title: Controles de seguridad en los ecosistemas de desarrollo de software
summary: 'Proteger todo el ecosistema de desarrollo: lenguajes y bibliotecas, conjuntos de herramientas y IDE, entornos de ejecución, pipelines
  de CI/CD, gestión del código fuente y repositorios, integración con SOAR y pruebas de seguridad de aplicaciones como SAST, DAST, SCA e IAST.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/204/d/final
  title: SP 800-204D, Software Supply Chain Security in DevSecOps CI/CD Pipelines (NIST)
  checked: 2026-11-25
  expect:
  - software supply chain
- url: https://owasp.org/www-community/Source_Code_Analysis_Tools
  title: Source Code Analysis Tools (OWASP)
  checked: 2026-11-25
  expect:
  - source code analysis
- url: https://csrc.nist.gov/glossary/term/software_composition_analysis
  title: Software composition analysis (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - composition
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
Una empresa de software descubre que un atacante obtuvo acceso a su servidor de compilación a través de una cuenta de prueba olvidada, insertó unas cuantas líneas en el script de compilación y distribuyó a los clientes una actualización con una puerta trasera. El código de la aplicación estaba limpio; el pipeline no lo estaba. Un mes después, roban el portátil de un desarrollador que tenía un repositorio clonado y claves de nube guardadas. El CISO concluye que asegurar la aplicación no basta. Hay que proteger todo el ecosistema que la produce, desde el editor del portátil de un desarrollador hasta el despliegue en producción, porque los atacantes van al punto más débil.
:::

## Lo que necesita saber
### El ecosistema de desarrollo

El ecosistema incluye todo lo que se usa para escribir, compilar, probar y entregar software: lenguajes de programación y sus ecosistemas de paquetes, bibliotecas y frameworks, herramientas de desarrollo e IDE, repositorios de código fuente, sistemas de compilación y CI/CD, repositorios de artefactos, entornos de ejecución y las integraciones entre todos ellos. NIST SP 800-204D se centra en proteger los pipelines de CI/CD como parte de la **cadena de suministro de software**.

### Lenguajes y bibliotecas

- Elija lenguajes y frameworks con buenas funciones de seguridad, como la seguridad de memoria, la codificación de salida integrada y el acceso seguro a las bases de datos.
- La mayor parte del código de una aplicación moderna procede de **bibliotecas de terceros**. El **análisis de composición de software (SCA)** identifica los componentes de código abierto, sus vulnerabilidades conocidas y sus licencias.
- Fije las versiones de las dependencias, use fuentes de paquetes de confianza, vigile el typosquatting y la confusión de dependencias (dependency confusion), y mantenga los componentes actualizados.

### Conjuntos de herramientas e IDE

Los equipos de los desarrolladores y los IDE contienen código fuente y, a menudo, credenciales. Controles: equipos gestionados y cifrados; complementos y extensiones de IDE revisados; secretos fuera de los archivos locales; ganchos previos a la confirmación (pre-commit hooks) que buscan secretos; y analizadores de seguridad en el IDE que dan retroalimentación temprana.

### Gestión del código fuente y repositorios

Los repositorios son activos de alto valor. Controles:

- autenticación sólida con MFA para todos los usuarios, y acceso con mínimo privilegio por repositorio;
- **protección de ramas**: sin subidas directas a las ramas principales; revisiones obligatorias y comprobaciones superadas antes de fusionar;
- **confirmaciones firmadas** cuando sea práctico, para demostrar quién hizo un cambio;
- escaneo de secretos para encontrar credenciales en el código y en el historial;
- registros de auditoría de los accesos y de los cambios.

### Pipelines de CI/CD

El pipeline compila, prueba y despliega el código de forma automática, a menudo con credenciales potentes. Controles:

- endurecer y parchear los servidores de compilación; usar entornos de compilación efímeros siempre que sea posible;
- credenciales de vida corta y con mínimo privilegio para los trabajos del pipeline, guardadas en un gestor de secretos;
- la configuración del pipeline almacenada como código y revisada como el código de la aplicación;
- etapas separadas de compilación, prueba y producción, con aprobaciones para producción;
- **firma de artefactos** y verificación, de modo que solo se desplieguen los artefactos compilados por el pipeline de confianza;
- registros de procedencia (provenance) que muestran qué código fuente y qué pasos produjeron cada artefacto.

### Entornos de ejecución

Los contenedores, las máquinas virtuales, las plataformas sin servidor y los entornos de ejecución de lenguajes necesitan imágenes base endurecidas, paquetes mínimos, escaneo de vulnerabilidades, ejecución con mínimo privilegio y protección en tiempo de ejecución. Las herramientas de **autoprotección de aplicaciones en tiempo de ejecución (RASP)** pueden detectar y bloquear ataques desde dentro de la aplicación en ejecución.

### SOAR y automatización de la seguridad

Las herramientas de orquestación, automatización y respuesta de seguridad (SOAR) pueden conectarse con el ecosistema de desarrollo: por ejemplo, abrir tickets en el gestor de incidencias de los desarrolladores cuando los escáneres encuentran problemas, revocar automáticamente las claves filtradas o bloquear un despliegue cuando se anuncia una vulnerabilidad crítica en un componente.

### Pruebas de seguridad de aplicaciones

| Tipo de herramienta | Cómo funciona | Fortalezas | Límites |
|---|---|---|---|
| SAST (estático) | Analiza el código fuente o binario sin ejecutarlo | Temprano, cubre todas las rutas de código | Falsos positivos; no detecta problemas de ejecución ni de configuración |
| DAST (dinámico) | Prueba la aplicación en ejecución desde fuera | Encuentra problemas de ejecución y de configuración | Necesita una aplicación en marcha; visibilidad limitada del código |
| IAST (interactivo) | Un agente dentro de la aplicación en ejecución observa el código durante las pruebas | Preciso, menos falsos positivos | Necesita instrumentación y buena cobertura de pruebas |
| SCA | Inventaría los componentes de terceros y sus vulnerabilidades conocidas | Cubre la mayor parte del código moderno | Solo vulnerabilidades conocidas |
| Escaneo de secretos | Encuentra credenciales en el código y en el historial | Evita una causa habitual de brechas | Necesita rotación rápida cuando se encuentra algo |

La página de herramientas de análisis de código fuente de OWASP enumera muchas herramientas SAST y cómo evaluarlas. Ninguna herramienta lo cubre todo; combínelas en el pipeline.

### Secretos e integridad de la compilación

Dos problemas causan muchos incidentes reales en los ecosistemas de desarrollo. El primero son los secretos en el lugar equivocado: claves de API en el código fuente, contraseñas en variables del pipeline visibles para todos los trabajos, o tokens en las imágenes de contenedor. La solución es un gestor de secretos que inyecte credenciales de vida corta en tiempo de ejecución, más un escaneo de confirmaciones e imágenes que bloquee una subida cuando aparece un patrón de clave. El segundo es la integridad de la compilación. Si un atacante puede modificar el servidor de compilación, cada publicación queda comprometida aunque el código fuente parezca limpio. Los agentes de compilación aislados y efímeros, los artefactos firmados y una procedencia registrada para cada compilación permiten al equipo de publicación demostrar que lo que se distribuye procede de código revisado.

## Cómo funciona en la práctica

### Los controles del ecosistema de la empresa tras los incidentes

```text
Repositorios: SSO + MFA resistente al phishing; protección de ramas con 2 revisores para
              main; confirmaciones firmadas en las ramas de publicación; escaneo de secretos al subir
Desarrolladores: portátiles gestionados con cifrado de disco; sin claves de nube de larga duración en
              los portátiles (tokens de vida corta mediante SSO); lista aprobada de extensiones de IDE
Pipeline:     servidores de compilación reconstruidos desde el código cada semana; cuentas de prueba
              eliminadas; los trabajos usan credenciales de vida corta de la bóveda; los cambios en la
              configuración del pipeline necesitan revisión; los pasos de compilación generan artefactos
              firmados con procedencia
Pruebas:      SAST + SCA + escaneo de secretos en cada solicitud de incorporación de cambios; DAST cada
              noche en staging; los hallazgos críticos bloquean la fusión salvo aprobación de seguridad
Despliegue:   producción solo acepta artefactos firmados por el pipeline de publicación
Automatización: SOAR revoca cualquier clave encontrada por el escaneo de secretos y abre un ticket
```

### Cómo fallaría ahora el ataque original

La cuenta de prueba olvidada ya no existe, los servidores de compilación se reconstruyen con frecuencia y cualquier cambio en el script de compilación necesita una solicitud de incorporación de cambios revisada. Aunque un atacante alterara una compilación, producción rechazaría los artefactos sin una firma válida y sin una procedencia válida.

:::predict Un registro de compilación contiene el valor de una credencial después de un fallo de la canalización. ¿Cuál es la respuesta inmediata?
Restrinja el acceso al registro expuesto, revoque o cambie la credencial mediante el proceso aprobado para secretos e investigue dónde se usó. Elimine el valor de los registros conservados cuando la política lo permita, corrija la canalización para evitar futuras divulgaciones y documente el incidente. Ocultar el valor en pantalla no lo vuelve seguro.
:::

Un ecosistema de desarrollo debe facilitar el camino confiable y hacer visible el camino riesgoso. La empresa puede definir qué repositorios, agentes de compilación y almacenes de artefactos están aprobados, y asignar personas responsables de mantener esos límites. Los permisos de los repositorios deben corresponder a las funciones laborales, y los cambios en las definiciones de canalización deben revisarse porque esos archivos controlan cómo se compila y publica el software. Los registros de compilación necesitan suficiente detalle para solucionar problemas e investigar, pero no deben incluir valores secretos. Un artefacto publicado debe poder rastrearse hasta su revisión de origen y su proceso de compilación, para que el personal de operaciones identifique qué está en ejecución. Las pruebas de seguridad deben ubicarse en etapas útiles de la canalización, con un tratamiento claro para los hallazgos que bloquean una publicación o requieren una excepción autorizada. La supervisión en ejecución sigue siendo necesaria, ya que las comprobaciones estáticas satisfactorias no permiten establecer cómo se comporta una aplicación en producción. Revise el ecosistema cuando cambien un equipo, una herramienta o el modelo de despliegue. Así se vincula la productividad de desarrollo con controles repetibles y se ofrece al personal de respuesta un registro confiable de la cadena de suministro de software.

:::warning Errores comunes
- **Proteger la aplicación pero no el pipeline.** Los atacantes van a los sistemas de compilación para llegar a todos los clientes.
- **Secretos de larga duración en el código y en los pipelines.** Use gestores de secretos y credenciales de vida corta.
- **Actualizaciones de dependencias sin revisar.** Los paquetes maliciosos o vulnerables entran en silencio.
- **Confiar en una sola herramienta de pruebas.** SAST, DAST, SCA e IAST encuentran problemas distintos.
- **Subidas directas a main.** La protección de ramas y las revisiones impiden los cambios de una sola persona.
- **Ignorar los equipos de los desarrolladores y los complementos de IDE.** Contienen código y credenciales.
:::

:::exam-lens Enfoque del examen
- Identifique las partes del ecosistema de desarrollo y sus principales riesgos.
- Elija controles para repositorios, pipelines de CI/CD, bibliotecas y entornos de ejecución.
- Compare SAST, DAST, IAST y SCA.
- Explique la firma de artefactos, la procedencia y la seguridad de la cadena de suministro de software.
- Describa cómo la automatización de la seguridad y SOAR pueden apoyar el desarrollo.
:::

## Resumen

- Todo el ecosistema, no solo el código, forma parte de la superficie de ataque.
- SCA gestiona los componentes de terceros; fíjelos, actualícelos y obténgalos con cuidado.
- Los repositorios necesitan MFA, protección de ramas, revisiones y escaneo de secretos.
- Los pipelines necesitan endurecimiento, credenciales de vida corta, configuración revisada y artefactos firmados.
- Los entornos de ejecución necesitan imágenes endurecidas y mínimo privilegio.
- Combine SAST, DAST, IAST, SCA y el escaneo de secretos; automatice las respuestas siempre que sea posible.
