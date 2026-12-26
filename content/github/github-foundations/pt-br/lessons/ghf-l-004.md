---
id: ghf-l-004
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.4
lang: pt-br
title: Escolha o limite de conta do GitHub adequado à equipe
summary: Compare contas de usuário, organização e empresa para definir o nível correto de identidade, propriedade compartilhada e administração.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/learning-about-github/types-of-github-accounts
  title: Types of GitHub accounts
  checked: '2026-12-13'
  expect:
  - Every person who uses GitHub signs in to a user account
  - an enterprise account allows central management of multiple organizations
- url: https://docs.github.com/en/get-started/learning-about-github/githubs-plans
  title: GitHub's plans
  checked: '2026-12-13'
  expect:
  - GitHub Enterprise includes two deployment options
  - GitHub Free for organizations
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
Uma empresa regional de engenharia tem oito grupos de produtos, cada um com seus próprios repositórios, responsáveis e processo de lançamento. O diretor de segurança precisa de políticas e faturamento centralizados entre esses grupos, enquanto os desenvolvedores precisam que suas contribuições individuais sejam atribuídas corretamente. O administrador da plataforma precisa identificar quais tipos de conta oferecem cada limite antes de mover os repositórios.
:::

## O que você precisa saber


### A pessoa é representada por uma conta de usuário

Cada pessoa entra em uma conta de usuário. Ações como abrir uma issue ou revisar uma pull request são atribuídas à conta dessa pessoa. Uma conta de usuário pode ser proprietária direta de repositórios e outros recursos, e uma pessoa também pode participar de várias organizações. Essa distinção é importante durante auditorias: uma organização não é um login compartilhado, e seus membros não entram como se fossem a organização.

### Uma organização agrupa pessoas e trabalho compartilhado

Uma organização é proprietária de repositórios, pacotes e projetos de uma equipe. Os membros recebem funções que concedem diferentes níveis de acesso. As equipes podem representar grupos como engenharia de plataforma ou documentação e simplificar o gerenciamento de acesso. Os proprietários da organização administram as configurações e o acesso da organização. Assim, um repositório pode pertencer a um limite duradouro de equipe mesmo quando seus colaboradores mudam.

### Uma conta corporativa coordena organizações

Uma conta corporativa é uma camada administrativa para várias organizações. Ela oferece um local central para que administradores corporativos gerenciem políticas e faturamento em todas essas organizações. Ela não substitui as organizações como proprietárias de seus repositórios. Esse modelo é adequado a uma empresa com unidades de negócios separadas que precisam de autonomia dentro de diretrizes gerenciadas centralmente.

### Cloud e Server são opções de implantação

O GitHub Enterprise Cloud é hospedado pelo GitHub. O GitHub Enterprise Server é auto-hospedado pelo cliente. Os recursos Enterprise incluem controles mais abrangentes de segurança, conformidade, autenticação e implantação. O conjunto exato de recursos e a configuração dependem do plano e da implantação. Avalie primeiro os requisitos de gerenciamento e, em seguida, confirme os detalhes atuais do plano em vez de presumir que todo tipo de conta inclui todos os recursos.

### Contas pessoais e contas de usuário gerenciadas são diferentes

Uma conta pessoal é criada pela própria pessoa. Uma conta Enterprise Managed User é provisionada para a pessoa por uma empresa e é regida pelos controles corporativos. O GitHub documenta restrições para contas de usuário gerenciadas, incluindo a impossibilidade de criar conteúdo público ou contribuir fora da empresa. Uma empresa que escolher usuários gerenciados deve considerar esses limites antes de convidar colaboradores externos.

## Como funciona na prática

A empresa deve mapear identidade, propriedade e controle separadamente. Um desenvolvedor entra com uma conta de usuário pessoal ou gerenciada. Os repositórios de uma divisão ficam na organização dessa divisão. A conta corporativa coordena as políticas e o faturamento entre organizações. A tabela a seguir registra o mapeamento planejado antes da migração:

| Requisito | Limite da conta | Pergunta de validação |
|---|---|---|
| Atribuir revisões a uma pessoa | Conta de usuário | Cada membro da equipe usa seu próprio login? |
| Manter juntos os repositórios da equipe | Organização | Quais responsáveis mantêm o acesso e as configurações? |
| Definir políticas entre divisões | Conta corporativa | Quais políticas são regidas centralmente? |
| Executar o GitHub na infraestrutura do cliente | Enterprise Server | Quem aplica correções, opera e faz backup da implantação? |

Faça um inventário da propriedade atual dos repositórios e dos proprietários das organizações antes de qualquer transferência. Identifique colaboradores externos e integrações que dependam dos nomes ou identificadores atuais das organizações. Teste a configuração de destino com uma organização não crítica, verifique o login e o acesso e, em seguida, documente a sequência de migração. Para usuários gerenciados, teste tarefas representativas, como contribuir para um repositório público externo, pois essas contas têm restrições documentadas. Consulte os detalhes do plano para os recursos necessários, pois eles mudam com o tempo. Não escolha um tipo de conta apenas porque o nome de um produto contém “Enterprise”; alinhe o plano de controle ao requisito.

Uma análise de acesso útil começa com um mapa de quem é proprietário de cada recurso e de quem pode administrá-lo. Registre a organização proprietária de cada repositório, seus proprietários e todas as equipes que concedem acesso. Em seguida, identifique quais controles devem ser consistentes entre as divisões e quais permanecem locais. A conta corporativa é relevante para a primeira categoria, enquanto as funções da organização e as permissões do repositório administram o trabalho delegado. Essa separação evita um erro comum de projeto: a centralização não significa que todo administrador corporativo deva realizar o trabalho rotineiro de revisão em cada repositório. Mantenha as contribuições do dia a dia vinculadas a contas humanas identificadas pelo nome, para que os registros de auditoria identifiquem a pessoa responsável. Quando um contratado sair, remova ou altere a associação e as credenciais dessa pessoa em vez de mudar uma senha compartilhada. Em uma implantação de usuários gerenciados, defina também como o ciclo de vida da conta será tratado pelo processo de identidade corporativa. Essas são implicações operacionais do modelo de contas, não motivos para usar uma organização como se fosse uma pessoa.

Por exemplo, um proprietário da organização pode resolver um problema de associação sem pedir a um desenvolvedor que compartilhe credenciais. Administradores corporativos podem definir diretrizes entre organizações e preservar o trabalho delegado nos repositórios.



## Comparação

Uma empresa de engenharia cresceu por meio de aquisições. Cada divisão já tem uma organização com proprietários de repositórios e mantenedores locais. Durante uma análise de acesso, a equipe de segurança descobre que o faturamento e várias políticas são administrados separadamente. Uma proposta sugere converter cada organização em uma identidade de usuário compartilhada. Isso confundiria a atribuição e o uso de contas individuais, além de não criar a camada de gerenciamento central pretendida. O melhor projeto preserva as contas pessoais de usuário para as pessoas, mantém as organizações como proprietárias dos recursos das divisões e usa uma conta corporativa para coordenar as organizações. Antes de adotar usuários gerenciados, a empresa deve verificar se as restrições a contribuições públicas são compatíveis com suas equipes de código aberto.

| Tipo de conta | Objetivo principal | Proprietário ou administrador típico | Exemplo de uso |
|---|---|---|---|
| Usuário | Identidade da pessoa e atribuição de atividades | Pessoa, ou empresa no caso de usuários gerenciados | Desenvolvedor revisa uma pull request |
| Organização | Limite de recursos compartilhados e colaboração | Proprietários da organização | Equipe de produto é proprietária dos repositórios |
| Conta corporativa | Gerenciamento centralizado entre organizações | Administradores corporativos | Empresa aplica políticas entre organizações |
| Enterprise Server | Implantação Enterprise auto-hospedada | Administradores do cliente | Empresa opera a infraestrutura do GitHub |
| Enterprise Cloud | Implantação Enterprise hospedada pelo GitHub | Administradores do GitHub e do cliente | Organização usa controles corporativos hospedados |

:::predict Três equipes precisam de um único responsável compartilhado pelo projeto, mesmo que o mantenedor atual saia. Cada colaborador precisa de uma identidade individual. Qual conta deve ser proprietária dos repositórios?
Use uma organização para a propriedade compartilhada e conceda acesso aos colaboradores por meio das próprias contas. Mantenha as identidades individuais separadas para que uma saída altere a associação sem transferir a propriedade do projeto.
:::

```oca-lab
{
  "id": "ghf-004-review",
  "type": "branch",
  "title": "Planejar a propriedade para uma segunda equipe",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Um novo projeto precisa durar mais que seu primeiro mantenedor. Duas equipes vão gerenciá-lo em conjunto. Onde devem criá-lo?",
      "choices": [
        {
          "label": "Crie o repositório na organização compartilhada.",
          "verdict": "best",
          "outcome": "A propriedade permanece com o grupo.",
          "explain": "As equipes podem gerenciar o acesso sem depender do repositório pessoal de um funcionário.",
          "next": "second"
        },
        {
          "label": "Use o repositório pessoal do primeiro mantenedor e compartilhe a senha.",
          "verdict": "avoid",
          "outcome": "O projeto passa a depender de uma credencial pessoal compartilhada.",
          "explain": "Essa configuração oculta ações individuais e complica desligamentos."
        }
      ]
    },
    "second": {
      "prompt": "Uma pessoa contratada termina o trabalho. Os demais colaboradores precisam continuar. O que o responsável deve revisar?",
      "choices": [
        {
          "label": "Revise o acesso direto e o acesso por equipes da pessoa contratada e remova as permissões que não são mais necessárias.",
          "verdict": "best",
          "outcome": "A revisão se limita à pessoa que está saindo.",
          "explain": "Contas individuais permitem alterar o acesso sem substituir o projeto."
        },
        {
          "label": "Mova o repositório para a conta pessoal do próximo mantenedor.",
          "verdict": "avoid",
          "outcome": "A mudança cria outra dependência de propriedade individual.",
          "explain": "Uma mudança de pessoal não exige abandonar a propriedade compartilhada."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Tratar uma organização como um login. As pessoas entram com suas próprias contas de usuário, e suas ações continuam atribuídas a essas contas.
- Usar uma conta corporativa como proprietária do repositório. As organizações são proprietárias dos repositórios das equipes; a conta corporativa gerencia várias organizações centralmente.
- Presumir que usuários gerenciados funcionam como contas pessoais. Confirme se são necessárias contribuições externas e publicação de conteúdo público.
- Presumir que todo recurso Enterprise está disponível em todos os planos. Consulte a documentação atual do plano e da implantação.
- Conceder a função de proprietário da organização a todos os líderes de equipe. Use funções e equipes da organização para conceder apenas o acesso administrativo necessário.
:::

:::exam-lens Foco do exame
- Diferenciar as responsabilidades das contas de usuário, organização e empresa.
- Escolher uma organização quando uma equipe precisar de propriedade compartilhada e gerenciamento de acesso.
- Reconhecer contas corporativas como a camada de gerenciamento central de várias organizações.
- Comparar Enterprise Cloud e Enterprise Server no nível de implantação.
- Identificar por que as restrições de usuários gerenciados afetam a colaboração externa.
:::

## Resumo

- Uma conta de usuário identifica uma pessoa e atribui as ações dela.
- Organizações são proprietárias de repositórios compartilhados e coordenam os membros por meio de funções e equipes.
- Contas corporativas gerenciam centralmente políticas e faturamento entre organizações.
- Enterprise Cloud é hospedado; Enterprise Server é auto-hospedado.
- As restrições de contas de usuário gerenciadas devem ser verificadas em relação às necessidades de colaboração.
