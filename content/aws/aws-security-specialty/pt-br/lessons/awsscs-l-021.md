---
id: awsscs-l-021
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: pt-br
title: Administração segura de workloads e proteções para aplicações
summary: Remova a administração de entrada rotineira e aplique proteções em camadas a workloads em tempo de execução e de IA generativa.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Configure secure administrative access to compute resources
  - Implement protections and guardrails for generative AI applications
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager.html
  title: AWS Systems Manager Session Manager
  checked: '2026-12-13'
  expect:
  - Session Manager provides secure node management without the need to open inbound ports, maintain bastion hosts, or manage SSH keys.
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-security.html
  title: Security in AWS Lambda
  checked: '2026-12-13'
  expect:
  - security, governance, and compliance for AWS Lambda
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
Uma equipe de análise de dados de saúde tem operadores que se conectam a hosts EC2 por meio de um bastion compartilhado e chaves SSH de longa duração. A mesma equipe está adicionando um assistente de IA generativa que pode recuperar procedimentos operacionais internos. A análise de segurança exige administração auditável e controles contra entradas e saídas inseguras do modelo.
:::

## O que você precisa saber

### Prefira caminhos administrativos gerenciados

O acesso administrativo é um controle de segurança de workload, pois um canal de manutenção pode se tornar uma rota para dados ou para o controle do sistema operacional. O Systems Manager Session Manager fornece acesso interativo a nós gerenciados sem abrir portas de entrada, manter hosts bastion ou gerenciar chaves SSH. Ele usa permissões do Systems Manager e conectividade do agente. Os administradores ainda precisam de autorização com escopo restrito, e o nó deve atender aos pré-requisitos do Systems Manager.

O Session Manager não é automaticamente uma solução de auditoria só por evitar SSH. Configure o registro de sessões e os controles de acesso para atender aos requisitos de evidências da organização. Restrinja quem pode iniciar sessões, quais instâncias pode selecionar como destino e quais documentos de sessão pode usar. Considere se os usuários podem executar comandos privilegiados após a conexão. Uma conexão restrita ainda pode resultar em amplo acesso ao host se a conta do sistema operacional tiver muitos privilégios.

O EC2 Instance Connect oferece outro caminho administrativo por meio de fluxos de conexão compatíveis. Compare os requisitos operacionais e o ambiente compatível. Se o requisito for acesso interativo centralizado, sem portas de administração de entrada e com registros de sessão gerenciados, o Session Manager é uma ótima opção. Se uma equipe usa um caminho SSH compatível, o Instance Connect pode fornecer temporariamente uma chave pública para a conexão. Em ambos os casos, proteja a identidade que inicia a conexão e registre a sessão quando necessário.

Um projeto de acesso seguro inclui procedimentos de emergência, aprovação e revogação. Teste o procedimento antes de uma interrupção. Confirme que os operadores conseguem acessar os nós corretos e que os usuários comuns não conseguem. Remova o caminho pelo bastion somente depois de validar o caminho de acesso gerenciado e o monitoramento.

### Proteja os limites do workload

Isolamento em tempo de execução, privilégio mínimo, acessibilidade pela rede e observabilidade são fatores importantes. A segurança do EC2 depende, em parte, da configuração do sistema operacional convidado e das permissões da função anexada. As permissões das tarefas de contêiner devem permanecer separadas das permissões de execução do serviço. O código do Lambda é executado com sua função de execução, portanto, os caminhos de código e as dependências devem ser analisados junto com a função. Não confie em um único controle de perímetro para proteger um processo comprometido.

Em aplicações sem servidor, analise as fontes de eventos e as permissões das funções. As políticas baseadas em recursos podem permitir que outros principais ou serviços invoquem uma função. Uma conexão de rede privada pode controlar a conectividade com recursos privados, mas por si só não torna segura a política de invocação pública de uma função. Analise quem pode invocar, o que a função pode chamar, quais dados ela trata e o que é registrado.

### Aplique controles em camadas a aplicações de IA generativa

Uma aplicação de IA generativa introduz caminhos de entrada e saída que podem atravessar limites de confiança. A injeção de prompt pode fazer com que um modelo trate conteúdo não confiável como instruções. Informações confidenciais podem aparecer no contexto recuperado ou na saída do modelo. O uso inseguro de ferramentas pode permitir que um modelo inicie ações além da autoridade do usuário. Esses são riscos de projeto da aplicação, portanto, escolher o modelo não é suficiente para resolvê-los.

Comece com um modelo de ameaças: identifique usuários, endpoints de modelo, fontes recuperadas, ferramentas, segredos e sistemas subsequentes. Limite os dados que cada usuário pode recuperar e as ações disponíveis para cada ferramenta. Separe a recuperação somente para leitura das operações que alteram o estado. Exija autorização explícita e validação no código convencional da aplicação antes de executar uma chamada sensível a uma ferramenta. Trate a saída do modelo como entrada não confiável quando ela for usada em um comando, consulta, URL ou decisão de política.

Use controles de entrada e saída adequados à aplicação, como filtragem, classificação, fundamentação e revisão de ações sensíveis. Mantenha as instruções do sistema separadas do conteúdo do usuário, mas não presuma que a redação do prompt seja um limite de segurança. Registre metadados suficientes das solicitações e decisões das ferramentas para investigar abusos, minimizando a retenção de prompts e respostas confidenciais. Teste casos adversariais e modos de falha à medida que a aplicação muda.

As orientações da OWASP para aplicações de modelos de linguagem grandes são uma taxonomia útil de ameaças, mas o controle deve corresponder à arquitetura específica. Um sistema de recuperação precisa de controle de acesso aos documentos recuperados, e não apenas de um prompt que peça ao modelo para respeitar o acesso. Um assistente habilitado para ferramentas precisa de autorização no lado do servidor para cada ação de ferramenta, e não apenas de um limite de confiança do modelo.

## Como funciona na prática

A equipe de análise de dados primeiro faz um inventário de seus nós EC2 e confirma que eles são gerenciados pelo Systems Manager. Ela atribui aos operadores uma função que permite sessões somente em instâncias de produção aprovadas, configura os registros de sessão no destino exigido e gera alertas para sessões privilegiadas. A equipe testa o caminho com um operador comum e uma identidade de emergência. Em seguida, desativa o SSH de entrada do bastion compartilhado após confirmar os procedimentos de recuperação.

Para o assistente, a equipe limita a recuperação aos documentos que o usuário solicitante pode acessar. O modelo pode propor uma consulta de relatório, mas não pode enviar SQL arbitrário. O código da aplicação mapeia solicitações aprovadas para modelos de consulta parametrizados e aplica a autorização do usuário antes da execução. Se o modelo propuser uma chamada de ferramenta não compatível, a aplicação a rejeita e registra o motivo. Isso impede que um prompt convincente conceda nova autoridade ao modelo.

Antes do lançamento, a equipe de segurança testa injeção de prompt direta e indireta, tentativas de recuperar registros de outro departamento, argumentos de ferramenta malformados e solicitações para expor credenciais. A equipe confirma que os segredos não são incluídos nos prompts, que os registros seguem a política de retenção de dados e que ações sensíveis exigem uma etapa de aprovação humana. Os testes são repetidos após alterações nas permissões das ferramentas ou nas fontes de recuperação.

### Compare opções de acesso administrativo

| Método | Padrão de acesso | Principais questões da análise |
| --- | --- | --- |
| Bastion com SSH | Caminho de entrada por um host gerenciado | Ciclo de vida das chaves, exposição de entrada, fortalecimento do host, registros de sessão |
| Systems Manager Session Manager | Sessão interativa gerenciada sem portas de entrada | Status de gerenciamento do nó, seleção de destino pelo IAM, registro de sessões, privilégios do sistema operacional |
| EC2 Instance Connect | Fluxo de trabalho SSH compatível com fornecimento temporário de chave | Autorização do principal, caminho de rede, compatibilidade do host, evidências da conexão |
| Chaves SSH diretas de longa duração | Credenciais persistentes em um caminho de entrada | Armazenamento de chaves, rotação, escopo, exposição e lacunas de auditoria |

### Faça os controles falharem de forma segura

O tempo limite de um serviço de modelo não deve fazer com que a aplicação ignore a autorização. Uma falha do filtro de conteúdo não deve expor silenciosamente dados sem restrições. Uma falha no registro deve acionar o tratamento definido pela aplicação para operações sensíveis. Defina esses comportamentos explicitamente e exercite-os nos testes. A alternativa mais segura pode ser permitir uma operação de leitura de baixo risco e bloquear alterações de estado, mas essa decisão deve fazer parte do projeto de risco do sistema.

:::predict Verificação de evidências: A equipe de análise pode restringir o Session Manager às instâncias EC2 aprovadas e registrar as sessões, enquanto o assistente recupera apenas os procedimentos operacionais autorizados pelo usuário. O que a revisão de segurança deve verificar antes de remover o bastion?
Verifique a conectividade dos nós gerenciados, as permissões de sessão e do sistema operacional com privilégio mínimo, a entrega dos registros e o acesso de emergência testado. Para o assistente, confirme a autorização de recuperação e a validação no servidor de cada ação da ferramenta. A formulação do prompt, por si só, não impõe nenhum desses limites.
:::

:::warning Armadilhas comuns
- Remover um bastion antes de validar a conectividade do Systems Manager pode deixar os responsáveis pela resposta sem acesso. Teste primeiro os caminhos comuns e de emergência.
- Tratar o acesso à sessão como inofensivo ignora as permissões do sistema operacional concedidas após o login. Restrinja tanto a conexão quanto os privilégios no host.
- Presumir que uma conexão com uma VPC bloqueia a invocação pública confunde a saída de rede com a autorização da função. Analise as políticas de invocação separadamente.
- Confiar nas instruções do prompt para impedir o vazamento de dados deixa dados recuperados e ferramentas expostos. Aplique o controle de acesso nos serviços da aplicação.
- Executar diretamente comandos ou consultas gerados transforma saídas não confiáveis em autoridade. Valide argumentos estruturados e use operações com escopo restrito.
- Registrar prompts completos por padrão pode preservar dados confidenciais sem necessidade. Defina o valor para investigação e os limites de retenção.
:::

:::exam-lens Foco do exame
- Escolha um acesso administrativo gerenciado que reduza os caminhos de entrada expostos e ofereça suporte à auditoria.
- Identifique os pré-requisitos de IAM e dos nós para uma sessão administrativa.
- Analise a identidade em tempo de execução e os limites de invocação dos serviços de computação.
- Reconheça os riscos de injeção de prompt, autoridade excessiva das ferramentas e divulgação de dados confidenciais.
- Aplique autorização e validação no lado do servidor às ações iniciadas pelo modelo.
:::

## Resumo

- Os canais administrativos precisam de privilégio mínimo, evidências de auditoria e procedimentos de recuperação testados.
- O Session Manager pode eliminar a necessidade de SSH de entrada quando os nós e as identidades estiverem configurados para isso.
- As funções em tempo de execução e as políticas de invocação continuam sendo importantes para workloads sem servidor.
- As proteções para IA generativa devem aplicar limites de dados e ações fora do prompt do modelo.
- Valide o comportamento em caso de falha e repita os testes quando as fontes de dados ou ferramentas mudarem.
