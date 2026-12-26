---
id: dbde-l-031
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-2
lang: pt-br
title: Rastreie os privilégios do Unity Catalog pela hierarquia
summary: Revise os controles de segurança do Unity Catalog para o objetivo de governança selecionado.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/access-control/permissions-concepts
  title: Unity Catalog permissions model concepts
  checked: '2026-12-13'
  expect:
  - Privilege inheritance is a key feature of the Unity Catalog permissions model
  - These inheritance rules apply whether you assign a privilege manually
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/manage-privileges/
  title: Manage privileges in Unity Catalog
  checked: '2026-12-13'
  expect:
  - This page explains how to grant, revoke, and inspect privileges
  - Privileges can be granted by any of the following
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
Uma rede regional de saúde tem 40 tabelas do Unity Catalog com dados de operações de pacientes. A auditoria constatou que analistas podem consultar um novo esquema porque uma concessão ampla no catálogo foi adicionada meses antes. A equipe da plataforma precisa explicar quem pode conceder acesso, como os privilégios se propagam para novas tabelas e como remover uma concessão indevida sem afetar acessos não relacionados.
:::

## O que você precisa saber

### A árvore de objetos e o acesso herdado

O Unity Catalog organiza os objetos protegíveis de dados em uma hierarquia: metastore, catálogo, esquema e, em seguida, tabelas, exibições, volumes e funções. Um privilégio concedido em um catálogo se aplica aos seus esquemas e aos objetos filhos compatíveis. Um privilégio concedido em um esquema se aplica aos objetos filhos. Essas concessões abrangem os filhos existentes e os futuros. Essa herança é útil para um grupo com uma responsabilidade estável em todo um domínio, mas é perigosa quando o escopo do objeto pai ultrapassa os limites do negócio.

Uma concessão no metastore é diferente. A maioria dos privilégios do metastore controla ações com escopo de metastore e não se propaga para objetos de dados. `READ METADATA` é uma exceção documentada. Não tire conclusões apenas com base na palavra “pai”. Confirme o tipo de objeto protegível e a semântica do privilégio antes de prever o acesso efetivo.

O acesso aos dados geralmente exige privilégios de navegação e privilégios sobre os objetos. `USE CATALOG` e `USE SCHEMA` permitem que uma entidade principal use os contêineres. Por si só, eles não concedem `SELECT`. Um leitor também precisa de `SELECT` na tabela, na exibição ou em um objeto ancestral no qual esse privilégio seja herdado. Por exemplo, um `SELECT` herdado no catálogo ainda exige os privilégios de uso necessários no caminho até a tabela. `BROWSE` permite descobrir metadados sem acesso aos dados, portanto não substitui `SELECT`.

### Conceder, revogar, propriedade e gerenciamento

Use `GRANT` para adicionar um privilégio a uma entidade principal e `REVOKE` para remover essa concessão. `SHOW GRANTS` ajuda a inspecionar as concessões registradas em um objeto protegível. Revogar uma concessão em um nível não significa que todas as outras vias de acesso desapareceram. O usuário pode receber o mesmo privilégio por meio de um grupo, outro objeto ancestral, propriedade ou uma política. Verifique o acesso efetivo por todos os caminhos relevantes antes de encerrar uma constatação da auditoria.

Os proprietários dos objetos podem gerenciar seus objetos e conceder privilégios. Um usuário com `MANAGE` pode gerenciar privilégios e propriedade sem ser o proprietário, mas `MANAGE` não é, por si só, um privilégio de leitura de dados. O proprietário de um catálogo ou esquema pode gerenciar objetos filhos, mas a propriedade não faz dessa pessoa o proprietário de cada filho. Essa distinção é importante na resposta a incidentes: uma equipe de plataforma pode administrar um objeto filho sem se tornar silenciosamente seu proprietário comercial.

`ALL PRIVILEGES` é amplo e deve ser tratado como uma decisão explícita de risco. Ele não inclui todos os recursos especiais. Os privilégios compostos e os privilégios dos objetos filhos são concedidos e revogados de forma independente. Remover um privilégio composto não apaga um privilégio de objeto filho que alguém concedeu separadamente. Quando as permissões parecerem surpreendentes, inspecione as concessões específicas em vez de presumir que um privilégio do objeto pai é a única origem.

### DENY e controles explícitos de políticas

O Unity Catalog também documenta as políticas ABAC DENY como Beta. Uma negação se aplica às entidades principais e aos objetos protegíveis correspondentes e tem precedência sobre uma concessão do mesmo privilégio, inclusive o acesso herdado. Esse é um mecanismo de política distinto, não uma forma de interpretar `REVOKE`. Uma revogação remove uma concessão em um escopo; uma negação é uma regra explícita que bloqueia o acesso correspondente. Como DENY é um recurso em versão prévia, confirme sua disponibilidade e a aprovação de governança antes de depender dele em produção.

Um projeto de privilégio mínimo atribui tarefas comuns a grupos, em vez de contas individuais. Conceda o acesso amplo pretendido no objeto pai mais restrito que corresponda à função. Faça exceções pontuais no objeto filho específico. Limite as responsabilidades de propriedade e gerenciamento de permissões a operadores confiáveis. Revise as permissões herdadas ao adicionar esquemas ou tabelas, pois esses novos objetos filhos podem ficar imediatamente sujeitos às concessões existentes no objeto pai.

### Tabela de decisões

| Necessidade | Controle apropriado | O que verificar |
|---|---|---|
| Analistas leem todas as tabelas de um domínio | `SELECT` em um catálogo ou esquema com escopo definido intencionalmente, além dos privilégios de uso | Os objetos filhos futuros herdam o acesso pretendido |
| Uma equipe descobre os conjuntos de dados disponíveis | `BROWSE` no catálogo | A descoberta de metadados não expõe as linhas das tabelas |
| Um serviço lê uma tabela | `SELECT` diretamente na tabela e o uso necessário dos contêineres | Não há concessão mais ampla por grupo ou objeto ancestral |
| Remover uma concessão acidental | `REVOKE` no objeto protegível em que a concessão foi feita | Os caminhos por grupo, herança, propriedade e política continuam sendo verificados |
| Bloquear uma classe de objetos identificada por tags | Política ABAC DENY aprovada quando compatível | Disponibilidade Beta, escopo e tags correspondentes |

## Como funciona na prática

Uma equipe de análise hospitalar deve ler apenas o esquema curado. Um administrador revisa as concessões atuais antes de fazer uma alteração:

```sql
SHOW GRANTS ON CATALOG clinical;
SHOW GRANTS ON SCHEMA clinical.curated;
SHOW GRANTS ON TABLE clinical.curated.daily_census;
```

Suponha que `analyst-readers` tenha `SELECT` em todo o catálogo, enquanto sua função pretendida se limita ao esquema curado. O administrador remove a concessão ampla no catálogo e cria o conjunto menor de concessões. Os privilégios de contêiner permitem a navegação; o privilégio do esquema fornece a permissão de leitura de dados aos objetos descendentes.

```sql
REVOKE SELECT ON CATALOG clinical FROM `analyst-readers`;
GRANT USE CATALOG ON CATALOG clinical TO `analyst-readers`;
GRANT USE SCHEMA ON SCHEMA clinical.curated TO `analyst-readers`;
GRANT SELECT ON SCHEMA clinical.curated TO `analyst-readers`;
```

A sintaxe da entidade principal usa crases no nome do grupo. Os comandos exigem um concedente autorizado, como o proprietário do objeto, um usuário com `MANAGE`, um proprietário de contêiner elegível ou um administrador do metastore. Um engenheiro de dados que pode consultar o esquema não está automaticamente autorizado a alterar suas concessões.

Depois de aplicar a alteração, inspecione as concessões novamente e teste com um integrante representativo do grupo usando uma consulta somente de leitura. Inclua na validação uma tabela criada após a concessão. Isso verifica o comportamento herdado no qual o projeto se baseia. Verifique um esquema restrito como controle negativo. Se o integrante ainda conseguir ver dados ali, inspecione a participação em grupos, as concessões diretas, as concessões nos objetos ancestrais e a propriedade antes de concluir que a revogação falhou.

Mantenha o registro da alteração específico: número do tíquete, entidade principal, escopo do objeto, concessão anterior, nova concessão, aprovador e resultado da validação. Se a solicitação passar de um esquema para vários, prefira uma concessão deliberada no objeto pai a uma série de concessões de tabela copiadas manualmente. Por outro lado, se apenas um objeto for necessário, evite usar uma concessão no catálogo só porque é mais rápido de digitar.

Uma saída bem-sucedida de `SHOW GRANTS` nem sempre é uma resposta completa para quem a executa. A visibilidade depende das permissões, e o comportamento de `INFORMATION_SCHEMA` para usuários com `MANAGE` tem limitações documentadas. Use o comando SQL compatível ou o Catalog Explorer com uma identidade de auditoria apropriada quando a tarefa for inspecionar todas as concessões. Nunca amplie o acesso apenas para fazer uma consulta de inspeção funcionar.

:::predict Um usuário consegue consultar `clinical.curated`, mas não consegue ler tabelas criadas depois de uma concessão ao grupo. `SHOW GRANTS` confirma `USE SCHEMA` e `SELECT ON SCHEMA` para `analyst-readers`; um esquema restrito continua inacessível. O que deve ser verificado em seguida?
Verifique se o usuário é membro efetivo de `analyst-readers` e teste uma tabela recém-criada com um membro representativo. Se o acesso ainda divergir, inspecione concessões diretas, concessões herdadas e propriedade. O esquema restrito é um controle negativo útil. Não amplie os privilégios do catálogo apenas para facilitar a inspeção das concessões.
:::

```oca-lab
{
  "id": "dbde-031-schema-grant-branch",
  "type": "branch",
  "title": "Verifique o acesso herdado ao esquema",
  "start": "grant",
  "nodes": {
    "grant": {
      "prompt": "`analyst-readers` tem `USE SCHEMA` e `SELECT ON SCHEMA` em `clinical.curated`, mas um membro relata que não acessa uma tabela criada recentemente. Que evidência deve ser verificada primeiro?",
      "choices": [
        {
          "label": "Conceda ao grupo `SELECT ON CATALOG` para que ele alcance todas as tabelas com mais facilidade.",
          "verdict": "avoid",
          "outcome": "O acesso se expande para além do esquema solicitado",
          "explain": "O problema relatado se limita a uma tabela nova em um esquema. Uma concessão para todo o catálogo é ampla demais e não diagnostica a associação ao grupo nem o acesso ao objeto específico."
        },
        {
          "label": "Verifique a associação efetiva ao grupo e teste a nova tabela com um membro representativo; se necessário, inspecione as concessões diretas e herdadas.",
          "verdict": "best",
          "outcome": "O teste verifica o acesso herdado ao objeto afetado",
          "explain": "As concessões existentes no esquema devem ser avaliadas com a identidade efetiva do usuário e a nova tabela. Um esquema restrito pode servir como controle negativo.",
          "next": "control"
        }
      ]
    },
    "control": {
      "prompt": "O mesmo membro consegue ler a tabela nova, mas não consegue ler um esquema restrito. O que deve constar no registro da alteração e qual é a próxima ação?",
      "choices": [
        {
          "label": "Registre a identidade, o escopo do esquema, as concessões, o aprovador e o resultado do teste; mantenha o esquema restrito inalterado.",
          "verdict": "best",
          "outcome": "O acesso solicitado foi verificado sem ampliar a fronteira",
          "explain": "O controle negativo confirma que a concessão não alcançou o esquema restrito de forma involuntária. Preserve as evidências e evite alterações de privilégios sem relação com o pedido."
        },
        {
          "label": "Adicione uma concessão direta ao esquema restrito para que os dois testes tenham o mesmo resultado.",
          "verdict": "avoid",
          "outcome": "O controle negativo se transforma em ampliação de acesso não autorizada",
          "explain": "Resultados diferentes são esperados quando os limites dos esquemas diferem. Não altere o esquema restrito sem um pedido separado e aprovado."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tratar `USE CATALOG` como permissão de leitura.** Ele permite usar o contêiner. Conceda o privilégio do objeto separadamente.
- **Presumir que uma concessão no metastore se propaga para as tabelas.** A maioria dos privilégios do metastore se aplica a operações específicas. Verifique a lista de exceções.
- **Revogar apenas a concessão visível na tabela.** Uma concessão no objeto pai ou no grupo ainda pode fornecer acesso. Rastreie todos os caminhos.
- **Tratar `MANAGE` como `SELECT`.** Ele administra permissões; não concede automaticamente acesso aos dados.
- **Esperar que a propriedade seja herdada.** Os proprietários podem gerenciar objetos filhos, mas não se tornam proprietários deles.
- **Usar `ALL PRIVILEGES` por conveniência.** Conceda as operações específicas necessárias e revise os limites dos privilégios especiais.
:::

:::exam-lens Foco do exame
- Rastreie os privilégios de catálogo e esquema até os objetos filhos existentes e futuros.
- Diferencie privilégios de uso de privilégios de dados, como `SELECT`.
- Identifique quem pode conceder ou revogar privilégios em um objeto protegível.
- Explique por que uma revogação bem-sucedida pode deixar intacto outro caminho de acesso.
- Diferencie concessões comuns de uma política DENY e reconheça seu status Beta.
:::

## Resumo

- As concessões no catálogo são herdadas pelos objetos de dados descendentes, e as concessões no esquema são herdadas pelos objetos filhos.
- As concessões no metastore geralmente se limitam a operações do metastore; `READ METADATA` é um caso especial.
- O acesso aos dados exige o privilégio pertinente sobre o objeto e os privilégios de uso necessários dos contêineres.
- Proprietários e usuários com `MANAGE` administram o acesso, mas essas funções são distintas das concessões de leitura de dados.
- Após uma alteração, audite o acesso efetivo por grupos, objetos ancestrais, propriedade e políticas.
