---
id: awsscs-l-019
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: pt-br
title: Crie imagens de computação reforçadas e atribua funções às cargas de trabalho
summary: Estabeleça uma linha de base reproduzível para imagens e separe as permissões de máquina, tarefa e execução.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot security controls for compute workloads
  - Design and implement hardened Amazon EC2 AMIs and container images
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-security.html
  title: Security in Amazon EC2
  checked: '2026-12-13'
  expect:
  - Managing the guest operating system and software deployed to the guest operating system
  - Configuring the IAM roles that are attached to the instance
- url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html
  title: IAM roles for tasks
  checked: '2026-12-13'
  expect:
  - task role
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
Uma empresa regional de pagamentos tem três equipes que iniciam instâncias do EC2 usando imagens mantidas manualmente. Uma imagem contém um agente de diagnóstico antigo e uma chave SSH compartilhada. A equipe de segurança precisa de uma linha de base controlada e de um limite claro de permissões para as aplicações.
:::

## O que você precisa saber

### Trate uma imagem como uma versão controlada

Uma imagem de máquina é um ponto de partida, não uma prova de que uma carga de trabalho em execução continua segura. Uma Amazon Machine Image (AMI) do EC2 empacota o sistema operacional e o software instalado usados para iniciar instâncias. Uma imagem de contêiner empacota o sistema de arquivos de uma aplicação e suas dependências. Ambas precisam de um responsável, uma versão, um registro de revisão e um processo para recriação quando uma dependência ou imagem base muda.

Uma linha de base reforçada remove pacotes e serviços desnecessários, aplica configurações aprovadas e evita credenciais incorporadas à imagem. Ela deve incluir os agentes necessários para gerenciamento e monitoramento, mas cada agente deve ter uma finalidade definida. Remover um pacote sem entender suas dependências pode interromper a aplicação de patches ou a telemetria. Mantenha o processo de criação da imagem reproduzível para que um revisor possa rastrear o que foi incluído em uma versão.

O EC2 Image Builder automatiza a criação, distribuição e manutenção de imagens. O Systems Manager pode gerenciar instâncias após a inicialização. Essas ferramentas resolvem problemas relacionados, mas diferentes. O Image Builder cria um artefato inicial conhecido. O gerenciamento da frota observa e altera os nós implantados. Um bom processo usa ambos: cria e testa uma imagem, implanta-a gradualmente e, em seguida, acompanha a frota ativa em busca de desvios e do status de aplicação de patches.

Os controles de imagens de contêiner também precisam de um pipeline. Fixe as imagens base em versões revisadas, minimize as ferramentas incluídas e verifique o artefato resultante. Uma tag como `latest` é mutável e, por isso, é um identificador de auditoria inadequado. Registre o resumo imutável da imagem associado à implantação. Uma imagem pequena não é automaticamente segura, mas geralmente reduz os pacotes desnecessários e o volume que precisa ser revisado.

### Separe as identidades por finalidade

Um perfil de instância do EC2 fornece credenciais temporárias de função ao software em uma instância. Uma carga de trabalho deve obter credenciais da função atribuída a ela, em vez de usar uma chave de acesso colocada em uma imagem, arquivo de ambiente ou dados de usuário. A política da função deve conceder apenas as ações e os recursos necessários à aplicação. Uma frota de aplicações sem relação entre si não deve compartilhar uma função abrangente apenas por ser conveniente anexá-la.

Os serviços de contêiner distinguem a função da tarefa da função de execução da tarefa. A função da tarefa concede permissões ao código executado no contêiner. A função de execução concede permissões usadas pelo serviço de contêiner ou agente para iniciar a tarefa, como buscar uma imagem e enviar os logs configurados. Se o código da aplicação puder usar uma função de execução com permissões extras, o limite do serviço terá sido confundido. Mantenha as funções separadas e examine as políticas de confiança e de permissões de ambas.

As funções do Lambda também têm uma função de execução. A função recebe permissões dessa função enquanto está em execução. A identidade de implantação e a identidade da função são entidades principais separadas. Conceder permissões abrangentes a um desenvolvedor não substitui uma função de execução com escopo adequado, e restringir a função do desenvolvedor não restringe automaticamente a função.

### Avalie o limite, não apenas o nome da política

Uma função só é útil quando sua relação de confiança permite que o serviço ou a entidade principal pretendida a assuma. Em seguida, sua política de permissões restringe o que a identidade que assumiu a função pode fazer. Revise ambas. No EC2, verifique qual perfil de instância está anexado e se os processos do usuário podem acessar os metadados da instância. Para contêineres, verifique qual função está associada a cada definição de tarefa e o que o código da tarefa pode chamar.

Quando uma carga de trabalho abrange várias contas, use um projeto explícito de confiança entre contas e uma política de recursos quando o serviço exigir uma. Evite copiar chaves de longa duração para a carga de trabalho para contornar a assunção de funções. As credenciais fornecidas por mecanismos de função compatíveis são rotacionadas automaticamente, enquanto uma chave estática permanece válida até que alguém a substitua ou revogue.

## Como funciona na prática

A equipe de pagamentos cria um pipeline revisado de imagens do EC2. Ele inicia uma instância de compilação temporária a partir de uma imagem base aprovada, aplica um conjunto definido de patches, instala apenas os pré-requisitos de monitoramento e da aplicação, executa validações e publica uma AMI com versão em contas designadas. As instâncias de produção são iniciadas a partir da versão aprovada e usam uma função limitada à leitura de um caminho de configuração específico e à gravação em uma fila da aplicação.

Uma revisão pode fazer quatro perguntas concretas: Qual imagem de origem foi usada? Quais pacotes foram alterados? Quais testes foram aprovados? Em quais contas e Regiões a imagem foi distribuída? Armazene os resultados da compilação e as evidências de aprovação junto com o registro da versão. Se a compilação não passar na validação, não marque a imagem como elegível para produção.

No ECS, defina funções separadas na definição da tarefa. A função de execução permite que o agente do serviço obtenha a imagem e publique logs. A função da tarefa concede à aplicação apenas as permissões de negócio necessárias. Por exemplo, um processador de faturas pode ler um prefixo específico de objetos criptografados e gravar registros de status, sem ter permissão para alterar o IAM ou administrar seu cluster.

Uma verificação de implantação deve comparar os ARNs das funções na definição da tarefa com a lista de funções aprovadas. Também deve verificar se a referência da imagem é um resumo aprovado, e não uma tag mutável. Após a implantação, examine a configuração real da tarefa e o comportamento da aplicação. Um modelo correto pode ser substituído por uma alteração manual posterior ou por outro caminho de implantação.

### Compare os controles de imagem e de função

| Controle | Finalidade principal | Evidências para revisão |
| --- | --- | --- |
| Pipeline do EC2 Image Builder | Produz uma AMI consistente | Origem, componentes, testes, versão, destinos de distribuição |
| Controles de frota do Systems Manager | Gerencia nós iniciados | Inventário, associações, status de patches e conformidade |
| Função da tarefa do ECS | Autoriza o código da aplicação | Relação de confiança e permissões com escopo restrito |
| Função de execução do ECS | Habilita integrações de inicialização do serviço | Permissões para buscar imagens e para o registro de logs configurado |
| Função de execução do Lambda | Autoriza o código da função | Mapeamento entre função e função de execução e escopo dos recursos |

### Valide uma alteração de privilégio mínimo

Quando uma aplicação informar acesso negado, não resolva o incidente anexando uma política de administrador. Identifique a ação da API, o recurso e a identidade chamadora nos logs. Confirme qual função o processo realmente assumiu. Em seguida, ajuste a declaração restrita da política e teste o caminho da aplicação. Se o acesso continuar negado, examine a política de confiança, o limite de permissões, a política da organização e a política de recursos antes de ampliar o conjunto de ações.

:::predict Uma AMI mantida manualmente contém uma chave SSH compartilhada, e uma função de processamento de faturas recebeu uma função usada por aplicações sem relação. O que a próxima versão deve alterar?
Crie uma imagem revisada sem a chave compartilhada, remova e troque a credencial exposta, e publique uma AMI com versão identificada somente depois que as verificações de compilação forem aprovadas. Atribua à função de processamento de faturas uma função de instância dedicada, limitada às ações necessárias de configuração e fila. Verifique a relação de confiança e as permissões da função, depois inspecione uma instância iniciada para confirmar que o perfil pretendido está associado. Para trabalho em contêineres, mantenha as permissões da aplicação na função da tarefa e as permissões de inicialização do serviço na função de execução. Registre a versão da imagem e o mapeamento de funções junto à implantação.
:::

```oca-lab
{
  "id": "awsscs-019-image-role-branch",
  "type": "branch",
  "title": "Corrigir a identidade da imagem e da carga de trabalho",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Uma chave SSH compartilhada está incorporada a uma AMI, e uma função de processamento de faturas compartilha uma função ampla. O que deve constar no plano de correção?",
      "choices": [
        {
          "label": "Mantenha a AMI e adicione uma política de administrador à função de processamento.",
          "verdict": "avoid",
          "outcome": "A credencial permanece em todas as cópias da imagem e o acesso em execução se amplia.",
          "explain": "Uma permissão ampla não corrige a origem da imagem nem as credenciais expostas."
        },
        {
          "label": "Remova e troque a chave, recrie a imagem e limite o escopo de uma função dedicada ao processamento.",
          "verdict": "best",
          "outcome": "Novas inicializações evitam credenciais herdadas e permissões sem relação.",
          "explain": "O conteúdo da imagem e a identidade em execução são controles distintos e ambos precisam de correção.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A imagem recriada passou nas verificações. O que deve validar o limite da implantação?",
      "choices": [
        {
          "label": "Inicie uma instância de teste e confirme a versão aprovada da imagem e a função associada.",
          "verdict": "best",
          "outcome": "O artefato implantado e a identidade em execução correspondem à versão revisada.",
          "explain": "Inspecionar a inicialização real detecta divergências em relação ao modelo."
        },
        {
          "label": "Confie na verificação da imagem como prova de que a função está correta.",
          "verdict": "avoid",
          "outcome": "A verificação do artefato não valida as permissões de execução associadas.",
          "explain": "Verifique a origem da imagem e a atribuição da função de forma independente."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Incorporar uma chave de desenvolvedor a uma imagem cria uma credencial herdada por todas as cópias. Remova-a, faça sua rotação e use uma função anexada.
- Tratar uma verificação de imagem como uma revisão de segurança completa deixa passar configurações inseguras e permissões excessivas em tempo de execução. Revise a compilação e a identidade separadamente.
- Dar ao código do contêiner a função de execução pode expor permissões de inicialização à aplicação. Use a função da tarefa para o código e a função de execução para as operações do serviço.
- Reutilizar uma função em cargas de trabalho sem relação entre si dificulta a contenção de incidentes. Separe as funções por aplicação e finalidade.
- Presumir que uma imagem em conformidade garante instâncias em conformidade ignora as alterações após a inicialização. Monitore a frota ativa e recrie as imagens a partir de uma linha de base limpa.
:::

:::exam-lens Foco no exame
- Selecione processos para imagens de AMI reforçadas ou imagens de contêiner que possam ser repetidos e validados.
- Diferencie um perfil de instância do EC2 das permissões da função do IAM que ele fornece.
- Diferencie as permissões da tarefa do ECS das permissões de execução.
- Identifique a entidade principal usada pelo código da aplicação antes de alterar uma política.
- Combine a procedência da imagem com a visibilidade da frota em tempo de execução.
:::

## Resumo

- As imagens fornecem um ponto de partida revisado, enquanto os controles de frota gerenciam os sistemas implantados.
- Crie imagens de forma reproduzível e mantenha credenciais fora dos artefatos.
- Atribua credenciais temporárias de função às cargas de trabalho em vez de usar chaves estáticas.
- Separe as permissões da aplicação das permissões de inicialização do serviço.
- Verifique a confiança e as permissões da função e, em seguida, observe a carga de trabalho em execução.
