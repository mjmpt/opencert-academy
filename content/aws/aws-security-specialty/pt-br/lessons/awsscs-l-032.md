---
id: awsscs-l-032
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.2
lang: pt-br
title: Governar chaves do KMS que protegem dados armazenados
summary: Separe a administração de chaves do uso criptográfico e preserve o acesso durante a rotação e a recuperação.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policy-default.html
  title: Default key policy
  checked: '2026-12-13'
  expect:
  - If you don't provide one, AWS KMS creates one for you.
  - key administrators have permissions to manage the KMS key
  - key users to use the KMS key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/iam-policies.html
  title: Using IAM policies with AWS KMS
  checked: '2026-12-13'
  expect:
  - the key policy for the KMS key must give the account permission to use IAM policies
  - IAM groups are not valid principals in a key policy
- url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
  title: Rotate AWS KMS keys
  checked: '2026-12-13'
  expect:
  - enabling automatic key rotation
  - change your applications or aliases to use the new KMS keys
- url: https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html
  title: Delete an AWS KMS key
  checked: '2026-12-13'
  expect:
  - data becomes unrecoverable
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
Uma empresa financeira está migrando exportações do S3 e backups de banco de dados para chaves do KMS gerenciadas pelo cliente. Durante a revisão, a equipe de segurança descobre que um engenheiro pode tanto reescrever políticas de chaves quanto descriptografar todos os conjuntos de dados. A equipe precisa separar as responsabilidades operacionais e estabelecer um ciclo de vida seguro para as chaves que protegem backups retidos.
:::

## O que você precisa saber

### A política da chave é o ponto de partida

Toda chave do KMS tem uma política de chave. As políticas do IAM são opcionais, mas não concedem acesso automaticamente a uma chave. A política da chave deve nomear os principais que podem usar a chave ou permitir que a conta delegue o acesso por meio de políticas do IAM. Se uma equipe adicionar uma política de permissão do IAM, mas a política da chave não permitir essa delegação, a permissão talvez não tenha efeito. Uma negação explícita ainda pode bloquear o acesso.

Uma política de chave do KMS é uma política de recurso associada à chave. Ela determina quem pode administrá-la e quem pode usá-la. Uma instrução de principal da conta da AWS geralmente permite a delegação de políticas do IAM e ajuda a manter a chave administrável. Isso não significa que todas as identidades da conta possam realizar operações criptográficas automaticamente. A identidade ainda precisa de uma concessão de permissão aplicável, e outros controles de política podem restringir a solicitação.

### Separe a administração do uso

Os administradores de chaves precisam gerenciar o estado da chave, as tags, os aliases e a política. Os usuários de chaves precisam das operações criptográficas exigidas pela carga de trabalho. São tarefas diferentes. Uma pessoa que pode alterar a política da chave pode conceder permissões de uso a si mesma. Por isso, a administração continua sendo um privilégio de alto impacto, mesmo quando o administrador não pode chamar diretamente a operação de descriptografia segundo a política atual.

Para aplicações, prefira funções do IAM com credenciais temporárias. Uma função pode representar uma carga de trabalho de serviço ou um caminho de acesso para funcionários federados. Grupos do IAM não são principais válidos em uma política de chave do KMS. Quando o acesso deve ser determinado pela associação a grupos, habilite a delegação de políticas do IAM na política da chave e associe a política de identidade ao grupo. Para serviços integrados da AWS, verifique se o serviço precisa de permissões de concessão para associar recursos persistentes. Uma concessão é um mecanismo separado que pode permitir o uso limitado da chave por um serviço sem editar a política da chave para cada recurso.

### A rotação altera o material da chave, não o modelo de acesso

A rotação automática cria novo material criptográfico para chaves gerenciadas pelo cliente elegíveis, preservando a chave lógica do KMS. O texto cifrado existente continua podendo ser descriptografado porque o KMS mantém o material anterior para descriptografia. A rotação não corrige permissões excessivamente amplas na política, não remove o acesso de principais antigos e não criptografa novamente todos os objetos de dados com outra chave do KMS. Se o requisito for alterar a identidade da chave ou seu limite de propriedade, crie uma nova chave e atualize as aplicações ou os aliases. Em seguida, use os procedimentos de criptografia novamente ou de migração específicos do serviço.

Planeje a rotação com o serviço que usa a chave. Alguns serviços armazenam um identificador de chave no recurso, enquanto as aplicações podem localizar uma chave por meio de um alias. Confirme qual identificador está configurado, se o serviço é compatível com o modo de rotação e como os backups antigos serão restaurados. Mantenha as chaves antigas disponíveis enquanto houver texto cifrado retido que dependa delas.

### A exclusão é uma decisão sobre retenção de dados

A exclusão de uma chave do KMS é irreversível após o término do período de espera. Os dados criptografados com essa chave não poderão ser descriptografados quando o material da chave desaparecer. Antes de programar a exclusão, identifique todos os recursos, snapshots, backups, exportações e arquivos que possam depender da chave. Inclua cópias em outras contas ou regiões e registros retidos por requisitos legais ou comerciais. Desabilitar uma chave é uma forma reversível de testar o impacto, mas ainda pode interromper aplicações e operações de recuperação.

Use um responsável documentado e um revisor independente para solicitações de exclusão. Um caminho de acesso emergencial deve restaurar o acesso à administração da chave sem conceder aos operadores rotineiros amplo acesso permanente. Mantenha evidências da busca por dependências e do teste de recuperação junto à solicitação de alteração. Uma chave que parece não estar em uso nas métricas atuais ainda pode proteger um backup restaurado raramente.

### Compare os mecanismos de política

| Mecanismo | O que controla | Uso comum |
|---|---|---|
| Política da chave | Acesso ao recurso da chave do KMS | Definir administradores, usuários da chave ou delegação da conta |
| Política do IAM | Permissões associadas a uma identidade | Atribuir permissões de uso a funções ou grupos quando a política da chave permite a delegação |
| Concessão | Permissões específicas da chave delegadas a um principal | Permitir que um serviço integrado da AWS use uma chave para um recurso |
| Política de endpoint da VPC | Solicitações feitas por meio de um endpoint específico do KMS | Restringir quais principais ou chaves podem ser usados por esse caminho de rede |

## Como funciona na prática

A empresa financeira cria uma chave gerenciada pelo cliente para uma classe de dados de produção. A função da plataforma de segurança administra a política da chave e as configurações de rotação. A função da carga de trabalho de exportação recebe apenas as operações de chave de dados e descriptografia necessárias para sua integração com o S3. Uma função de recuperação separada pode restaurar backups durante um incidente. A equipe não inclui usuários humanos nomeados do IAM na política da chave nem concede à aplicação ações de atualização de política.

O revisor examina a política em duas etapas. Primeiro, confirma que a organização mantém um caminho controlado para gerenciar a chave e que a delegação do IAM é intencional. Depois, verifica cada usuário da chave em relação a um serviço ou tarefa operacional. Para uma integração com o S3, a função precisa de permissões do S3 e também de permissões do KMS. Se a integração usar concessões, as ações relacionadas a concessões são restringidas a solicitações de recursos da AWS. O revisor confirma que nenhuma carga de trabalho sem relação pode usar a mesma chave apenas por compartilhar uma função abrangente.

Em seguida, a equipe testa a recuperação. Um backup controlado é restaurado em uma conta de não produção usando a função de recuperação e o caminho de acesso à chave previstos. O teste registra o identificador do objeto ou snapshot, a função usada e o resultado. Uma simulação de política ou revisão estática não substitui uma restauração no nível do serviço, pois o serviço pode exigir tanto as próprias permissões quanto uma concessão do KMS.

Ao planejar uma nova chave, a equipe registra as expectativas de rotação e as dependências de retenção. Se a rotação do material da chave existente atender à política, ela habilita a configuração de rotação compatível e verifica seu status. Se o objetivo for estabelecer um novo limite para a chave, a equipe cria uma chave de destino, permite que a função de migração use as chaves de origem e de destino conforme necessário e copia ou restaura os dados por meio do serviço. A configuração do recurso só é atualizada depois que a nova cópia é verificada.

Antes de excluir uma chave, o responsável pelos dados pesquisa referências no inventário, nos catálogos de backup e na configuração da infraestrutura. O responsável verifica se os backups retidos devem continuar recuperáveis. A equipe pode desabilitar a chave durante um período de observação controlado, mas somente com um caminho de cancelamento testado e monitoramento. Se algum dado de produção ou retido ficar inacessível, o responsável habilita a chave novamente e resolve a dependência. A programação da exclusão só é aprovada depois que o registro de dependências e a obrigação de restauração forem encerrados.

### Lista de verificação da revisão

Para cada chave, registre sua finalidade, conta proprietária, região, função administradora, funções de usuário, serviços integrados, configuração de rotação, procedimento de recuperação e responsável pela exclusão. Revise as alterações na política da chave como alterações de privilégios de identidade. Mantenha a administração da chave e o acesso aos dados em funções separadas quando o modelo operacional permitir. Verifique as permissões novamente após uma migração de carga de trabalho, pois concessões de chave obsoletas podem preservar o acesso por mais tempo do que o previsto.

:::predict A revisão financeira constata que um engenheiro pode editar uma política de chave KMS e descriptografar todos os backups retidos. Qual controle o responsável deve priorizar?
Separe a administração da política do uso da chave, restrinja ambas as permissões a funções e conjuntos de dados aprovados e mantenha um caminho de recuperação testado para o acesso aos backups.
:::

```oca-lab
{
  "id": "awsscs-032-kms-duty-branch",
  "type": "branch",
  "title": "Separe as responsabilidades pelas chaves",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A empresa financeira constata que um engenheiro pode alterar a política da chave e descriptografar todos os conjuntos de backup. O que a revisão de acesso deve recomendar?",
      "choices": [
        {
          "label": "Separe as alterações da política da chave do uso aprovado dos backups.",
          "verdict": "best",
          "outcome": "Nenhuma função rotineira deve controlar tanto a delegação quanto o acesso ao texto sem formatação.",
          "explain": "Separe as responsabilidades e limite o uso da chave à função de backup e à chave necessária.",
          "next": "rollout"
        },
        {
          "label": "Mantenha a função combinada e registre cada uso em um chamado.",
          "verdict": "avoid",
          "outcome": "O caminho de acesso amplo continua disponível entre as revisões.",
          "explain": "Um chamado não reduz a autoridade permanente sobre a política e a descriptografia."
        }
      ]
    },
    "rollout": {
      "prompt": "Um backup retido precisa ser restaurado durante um teste de recuperação agendado. O que o responsável deve verificar primeiro?",
      "choices": [
        {
          "label": "Conceda permissão de descriptografia a toda a equipe financeira para o teste.",
          "verdict": "avoid",
          "outcome": "O teste amplia o acesso para além da carga de trabalho de recuperação.",
          "explain": "Use a função de restauração identificada e não elimine nenhum limite ampliando o acesso."
        },
        {
          "label": "Confirme que a função de restauração pode usar a chave e que o responsável pela política pode revisar as alterações.",
          "verdict": "best",
          "outcome": "O acesso de recuperação é testado com administração de chaves sob responsabilidade definida.",
          "explain": "O fluxo de restauração precisa de uso autorizado da chave sem combinar responsabilidades."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Presumir que uma permissão do IAM é suficiente.** Confirme se a política da chave permite a delegação do IAM ou nomeia diretamente o principal.
- **Tratar administradores e usuários como a mesma função.** Administradores de políticas podem delegar o uso, portanto controle rigorosamente as alterações de política.
- **Colocar um grupo do IAM na política da chave.** Use um principal de função válido ou a delegação do IAM com uma política associada ao grupo.
- **Equiparar rotação à criptografia novamente com uma nova chave.** A rotação do material e a migração para uma nova chave do KMS atendem a requisitos diferentes.
- **Excluir uma chave após verificar apenas os recursos ativos.** Snapshots e backups retidos ainda podem precisar dela por anos.
:::

:::exam-lens Foco no exame
- Determine se uma falha de acesso decorre da política da chave, da política de identidade, de uma concessão ou da política de endpoint.
- Diferencie permissões de administração da chave das permissões de uso criptográfico.
- Escolha a delegação do IAM ou um principal de função quando a associação à equipe mudar com frequência.
- Explique por que a rotação não elimina a necessidade de reter o material da chave para textos cifrados antigos.
- Avalie a exclusão de chaves considerando as dependências de backup e recuperação.
:::

## Resumo

- Toda chave do KMS tem uma política de chave, e a permissão do IAM depende do que essa política permite.
- Administradores de chaves podem alterar o acesso e devem ser tratados como operadores privilegiados.
- Usuários de chaves precisam de permissões criptográficas restritas e de quaisquer concessões específicas do serviço.
- A rotação do material é diferente da migração de dados para uma nova chave do KMS.
- Textos cifrados retidos continuam dependendo da respectiva chave, inclusive em cópias de backup e arquivo.
- Verifique a recuperação e as dependências antes de desabilitar uma chave ou programar sua exclusão.
