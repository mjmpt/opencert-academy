---
id: awsscs-l-020
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: pt-br
title: Encontrar vulnerabilidades de computação e gerenciar a conformidade de patches
summary: Combine descobertas de imagens e de execução com a implantação controlada de patches e evidências de conformidade relevantes.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Scan compute resources for known vulnerabilities
  - Deploy patches across compute resources to maintain secure and compliant environments
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-scanning.html
  title: Scan images for software vulnerabilities in Amazon ECR
  checked: '2026-12-13'
  expect:
  - Amazon ECR integrates with Amazon Inspector to provide automated, continuous scanning of your repositories
  - 'Basic scanning provides the following:'
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - automates the process of patching managed nodes
  - patch compliance data represents a point-in-time snapshot
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Uma empresa de mídia encontra uma falha crítica em uma biblioteca usada em uma imagem por vários serviços. A mesma conta tem instâncias EC2 mais antigas sem atualizações do sistema operacional. A equipe de resposta precisa identificar a exposição, aplicar patches com segurança e mostrar quais sistemas continuam em risco.
:::

## O que você precisa saber

### Diferenciar descobertas de artefatos das descobertas de execução

Um processo de vulnerabilidade deve abranger o que está prestes a ser implantado e o que já está em execução. A verificação do registro de contêineres identifica componentes vulneráveis em imagens armazenadas. A verificação básica do Amazon ECR cobre vulnerabilidades do sistema operacional. A verificação avançada se integra ao Amazon Inspector e cobre vulnerabilidades em pacotes do sistema operacional e de linguagens de programação. A verificação avançada pode ocorrer no envio ou continuamente, para que novas informações sobre vulnerabilidades possam atualizar as descobertas após a publicação de uma imagem.

Uma descoberta no registro não comprova que uma carga de trabalho em execução seja explorável. Ela confirma que um artefato contém um pacote vulnerável conhecido e deve ser avaliado antes de ser promovido. Por outro lado, uma imagem aprovada em uma verificação no mês passado pode se tornar relevante quando uma nova vulnerabilidade é divulgada. A verificação contínua ajuda a identificar essa mudança de contexto. Imagens arquivadas não podem ser verificadas até serem restauradas, portanto, a organização deve entender como as políticas de ciclo de vida das imagens afetam as evidências.

O Amazon Inspector pode descobrir vulnerabilidades em recursos de computação compatíveis, incluindo instâncias EC2, imagens de contêiner e funções do Lambda. O escopo da avaliação depende da habilitação do serviço, da cobertura dos recursos e do método de descoberta compatível. O monitoramento de execução do GuardDuty trata de comportamentos suspeitos durante a execução. Esses sinais respondem a perguntas diferentes: um verificador de vulnerabilidades relata pontos fracos conhecidos; a detecção em execução identifica atividades que podem indicar comprometimento. Um não substitui o outro.

Priorize as descobertas com base na explorabilidade, exposição, criticidade para os negócios e controles compensatórios. Um problema grave em uma biblioteca usada por um serviço exposto à internet pode exigir tratamento mais rápido do que o mesmo pacote em um ambiente de compilação isolado. Preserve o identificador da descoberta, o artefato ou recurso afetado, o responsável, a decisão e as evidências de correção. Um rótulo de gravidade, por si só, não constitui um plano de resposta completo.

### Definir o significado de conformidade de patches

O Systems Manager Patch Manager aplica atualizações aos nós gerenciados de acordo com uma linha de base de patches ou uma lista de substituição de instalação. Uma linha de base define quais patches são aprovados, possivelmente por classificação, gravidade, inclusão ou rejeição explícita e prazo de aprovação. Portanto, a conformidade reflete a política escolhida pela organização. Um nó em conformidade com uma linha de base tem os patches aprovados por ela, mas isso não comprova que o nó seja seguro em todos os aspectos.

Uma verificação informa quais patches estão ausentes sem instalá-los. Uma operação de verificação e instalação aplica os patches ausentes que atendem às regras da linha de base. Essa diferença é útil para o controle de mudanças. As equipes podem primeiro verificar, avaliar o impacto e a janela de manutenção e, em seguida, instalar por meio de uma operação aprovada. Em uma emergência crítica, a organização pode optar por um processo acelerado mais restrito, mas deve registrar o escopo, os testes e as considerações de reversão.

O Patch Manager não testa os patches antes de disponibilizá-los. Ele também não realiza atualizações de versão principal do sistema operacional. Uma migração de versão principal exige um plano, uma validação e uma abordagem de implantação separados. A automação de patches não deve ser confundida com testes de compatibilidade de aplicações.

Os relatórios de conformidade de patches são instantâneos da operação bem-sucedida mais recente. Verifique o horário da captura antes de apresentar um painel como atual. Um resultado verde de uma verificação antiga pode não incluir instâncias iniciadas depois dela ou sistemas que pararam de relatar dados. A cobertura e a atualidade fazem parte das evidências.

### Fechar o ciclo, da descoberta à correção verificada

Um fluxo de trabalho de vulnerabilidades deve conectar o verificador ao responsável pelo sistema e ao pipeline de implantação. Para um contêiner, recrie a imagem com uma imagem base ou dependência corrigida, verifique o novo artefato e implante seu digest. Para o EC2, teste o patch em um ambiente representativo e, em seguida, aplique-o em um cronograma controlado. Depois, confirme que o recurso informa a versão esperada e que o verificador não relata mais o componente afetado.

Nem toda correção consiste em atualizar um pacote. Um ponto fraco de configuração pode exigir mudanças nas configurações de inicialização, permissões de função, exposição de rede ou comportamento da aplicação. Registre os riscos aceitos com um responsável, uma data de expiração ou revisão e um controle compensatório. Não marque uma descoberta como resolvida apenas porque um tíquete foi encerrado.

## Como funciona na prática

A empresa de mídia usa a verificação avançada do ECR em seus repositórios de produção e a cobertura do Inspector para cargas de trabalho implantadas. Uma descoberta aponta para uma versão de biblioteca no digest atual de produção. O responsável pelo serviço recria a imagem com uma versão aprovada, executa testes, analisa os resultados da verificação e faz a implantação gradualmente. O registro da versão associa o digest à implantação para que os investigadores possam localizar as tarefas afetadas caso surja outro problema.

Para a frota EC2, primeiro verifique a cobertura dos nós gerenciados pelo Systems Manager. Agrupe os nós por aplicação, ambiente e janela de manutenção. Use uma linha de base que reflita as classificações e o prazo aprovados pela organização. Execute uma operação de verificação, analise as atualizações ausentes e instale-as em um grupo canário. Monitore a integridade do serviço antes de estender a implantação ao restante da frota.

Um registro operacional útil inclui a versão da linha de base, o horário da operação, o conjunto de destinos, os nós com falha, o comportamento de reinicialização e a validação após a mudança. Se um nó estiver inacessível, não considere a maioria bem-sucedida como conformidade total. Restabeleça a conectividade de gerenciamento ou documente uma exceção com um responsável e uma data de acompanhamento.

### Comparar controles de detecção e correção

| Controle | Detecta ou altera | Uso operacional |
| --- | --- | --- |
| Verificação básica do ECR | CVEs em pacotes do sistema operacional nas imagens | Verificação no envio ou verificações manuais |
| Verificação avançada do ECR | Vulnerabilidades em pacotes do sistema operacional e de linguagens | Descobertas contínuas ou verificação no envio |
| Amazon Inspector | Descobertas em recursos de computação compatíveis | Priorizar e acompanhar recursos implantados vulneráveis |
| Monitoramento de execução do GuardDuty | Atividade suspeita durante a execução | Investigar comportamentos que podem indicar comprometimento |
| Verificação do Patch Manager | Patches ausentes segundo uma linha de base | Avaliar a exposição sem instalar atualizações |
| Verificação e instalação do Patch Manager | Instala patches aprovados que estão ausentes | Corrigir nós gerenciados sob controles de mudança |

### Solucionar resultados desatualizados ou ausentes

Se não houver descobertas, verifique a habilitação do serviço, a cobertura de recursos compatíveis, a configuração de verificação do repositório e se o artefato está arquivado. Para o status dos patches, verifique se o nó é gerenciado, se a operação foi concluída com êxito e quando o instantâneo de conformidade foi capturado. A ausência de um resultado pode significar falta de cobertura, e não ausência de vulnerabilidades.

:::predict O resumo criptográfico da imagem de produção atual tem uma descoberta crítica de biblioteca, e vários nós EC2 mostram conformidade de aplicação de correções de uma operação antiga. Que evidências são necessárias antes de informar que a correção foi concluída?
Associe a descoberta ao resumo criptográfico implantado e aos serviços afetados, recrie e teste uma imagem aprovada, depois confirme a implantação do novo resumo criptográfico e os resultados atualizados da verificação. Para EC2, confira a cobertura dos nós gerenciados e o horário de cada instantâneo de conformidade, execute uma verificação atual em relação à linha de base aprovada e implante as correções por meio de um processo controlado de manutenção e implantação gradual. Verifique a versão real do pacote e a integridade do serviço após a mudança. Não declare a frota livre de problemas enquanto houver nós ausentes, inacessíveis ou representados apenas por dados de conformidade desatualizados.
:::

:::warning Erros comuns
- Tratar uma verificação de imagem bem-sucedida como aprovação permanente ignora vulnerabilidades divulgadas posteriormente. Use uma abordagem que atualize as descobertas após a publicação.
- Equiparar conformidade de patches à segurança geral ignora identidade, configuração e exposição. Mantenha esses controles em frentes de revisão separadas.
- Instalar imediatamente todas as atualizações disponíveis pode interromper cargas de trabalho. Use linhas de base, implantações canário e validação de integridade.
- Esperar que o Patch Manager execute uma atualização de versão principal do sistema operacional confunde aplicação de patches com migração. Planeje as atualizações como uma mudança separada.
- Encerrar uma exceção sem verificar o recurso real deixa a exposição sem solução. Confirme a versão corrigida ou mantenha uma decisão de risco documentada.
:::

:::exam-lens Foco no exame
- Escolha um tipo de verificação que cubra as classes de pacotes e o momento necessários.
- Diferencie descobertas de vulnerabilidades conhecidas de comportamentos suspeitos durante a execução.
- Use linhas de base de patches para definir a conformidade e entenda seus limites.
- Selecione somente verificação ou verificação e instalação de acordo com o requisito da mudança.
- Verifique a cobertura de gerenciamento e a atualidade das descobertas antes de concluir que a frota está livre de vulnerabilidades.
:::

## Resumo

- Verifique os artefatos antes da implantação e reavalie-os à medida que os dados de vulnerabilidade mudarem.
- Use a detecção em execução para investigar comportamentos, não como substituta da verificação de vulnerabilidades.
- A conformidade de patches é definida pela linha de base aprovada e pela operação bem-sucedida mais recente.
- A automação de patches não testa mudanças nem realiza atualizações de versão principal do sistema operacional.
- Verifique a correção no recurso efetivamente implantado e preserve as evidências.
