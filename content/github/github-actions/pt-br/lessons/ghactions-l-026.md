---
id: ghactions-l-026
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-1
lang: pt-br
title: Governança de fluxos de trabalho compartilhados em uma organização
summary: Defina a política da organização e o acesso ao repositório para que a automação compartilhada possa ser reutilizada dentro de limites
  explícitos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization
  title: Disabling or limiting GitHub Actions for your organization
  checked: '2026-12-13'
  expect:
  - You can enable, disable, and limit GitHub Actions for an organization
  - organization owners can enable, disable, and limit GitHub Actions
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/share-with-your-organization
  title: Sharing actions and workflows with your organization
  checked: '2026-12-13'
  expect:
  - You can share an action or reusable workflow with your organization without publishing the action or workflow publicly
  - To grant access to other private repositories in the organization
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
Uma organização de software para a área de saúde mantém fluxos de trabalho de implantação em um repositório privado da plataforma. As equipes de produto precisam chamar o fluxo de trabalho aprovado, enquanto a equipe de segurança exige uma lista restrita de ações externas. Uma equipe relata que sua chamada falha, embora o arquivo do fluxo de trabalho seja válido. O administrador da plataforma precisa distinguir a política da organização da configuração de compartilhamento do repositório privado do fluxo de trabalho.
:::

## O que você precisa saber

### A política da organização define o limite geral

Os proprietários da organização podem habilitar, desabilitar ou limitar o GitHub Actions para uma organização. No nível das configurações da organização, os administradores podem escolher se todos os repositórios podem executar o Actions e quais ações ou fluxos de trabalho reutilizáveis os chamadores podem usar. Uma política restritiva pode permitir apenas componentes locais ou componentes da organização, ou permitir componentes externos selecionados. Essa configuração determina qual automação pode ser executada entre os repositórios.

A política se aplica independentemente de um arquivo de fluxo de trabalho específico estar acessível. Por exemplo, uma organização pode permitir apenas ações de propriedade de `acme`, mas um fluxo de trabalho em um repositório privado ainda pode estar indisponível para um chamador até que a política de acesso do repositório seja configurada. Da mesma forma, compartilhar um fluxo de trabalho privado não substitui uma política da organização que o bloqueia. Diagnostique as duas camadas em vez de alterar repetidamente o YAML do chamador.

As configurações da organização podem estar sujeitas à política da empresa. Se um controle estiver indisponível ou as alterações não entrarem em vigor, verifique se uma regra de nível superior da empresa governa a organização. A página de nível do repositório também informa que uma política da organização ou da empresa pode substituir as escolhas locais. Os administradores devem registrar o nível em que a política efetiva está definida e encaminhar uma exceção solicitada ao responsável por ela.

### Componentes privados precisam de uma concessão de acesso

Uma ação ou um fluxo de trabalho reutilizável pode estar em um repositório privado e ser compartilhado sem tornar esse repositório público. Seu proprietário abre as configurações de Actions do repositório e define a opção Access para permitir o acesso de outros repositórios privados da organização. Essa decisão de acesso é separada da política da organização sobre ações permitidas. O fluxo de trabalho chamado também precisa ser referenciado de uma forma compatível pelo chamador.

O GitHub alerta que colaboradores externos nos repositórios chamadores podem acessar indiretamente um repositório privado compartilhado por meio das execuções de fluxos de trabalho. Eles podem visualizar os registros quando esses componentes privados são usados. O GitHub fornece ao executor um token de instalação com escopo limitado para que ele possa baixar o componente. O token tem acesso de leitura a esse repositório e expira automaticamente após uma hora. Portanto, o compartilhamento não equivale a conceder a todos os chamadores direitos de navegação direta, mas os registros e a execução dos fluxos de trabalho ainda criam um caminho de acesso relevante.

Antes de habilitar o acesso, identifique os repositórios chamadores e seus colaboradores. Evite colocar valores confidenciais na saída de ações, nos registros ou nas mensagens de erro. Revise o que o fluxo de trabalho compartilhado baixa, carrega e imprime. Use um repositório dedicado para automação compartilhada quando seu limite de acesso for diferente do código-fonte do aplicativo. Remova o acesso quando o fluxo de trabalho for desativado ou quando o chamador não precisar mais dele.

### Fluxos de trabalho reutilizáveis e ações resolvem problemas diferentes de reutilização

Um fluxo de trabalho reutilizável empacota a orquestração no nível do trabalho. Um chamador o invoca a partir de um trabalho com `uses`, e o fluxo de trabalho chamado pode definir trabalhos, permissões e seleção de executor, sujeito às regras de fluxos de trabalho. Uma ação personalizada empacota o comportamento no nível da etapa. Um trabalho chama a ação em uma etapa individual. Escolha o componente cujo limite corresponda ao código compartilhado. Um modelo de repositório, por sua vez, oferece às equipes uma cópia inicial que elas podem alterar de forma independente. Ele não permanece atualizado centralmente como um componente compartilhado.

Os fluxos de trabalho reutilizáveis são arquivos em `.github/workflows` no repositório chamado. O repositório precisa disponibilizar o fluxo de trabalho ao chamador, de acordo com suas regras de visibilidade e acesso. Repositórios privados precisam de uma política de acesso explícita. A organização do chamador precisa permitir o uso desse componente. Um modelo não invoca outro fluxo de trabalho durante a execução, e compartilhar um repositório não torna qualquer fluxo de trabalho reutilizável, a menos que a declaração do fluxo de trabalho ofereça suporte a chamadas.

### Políticas restritas e manutenção

Permitir apenas ações selecionadas reduz o conjunto de códigos de terceiros que os fluxos de trabalho podem executar. Uma política pode permitir ações de proprietários específicos ou de repositórios individuais e impor requisitos de referência, como fixar o SHA completo do commit. O aumento das restrições da política pode bloquear fluxos de trabalho que funcionavam anteriormente, portanto, inventarie as dependências e teste repositórios representativos antes de aplicar a política. Mantenha um processo de exceção para uma dependência justificada e remova periodicamente as entradas que nenhum fluxo de trabalho utiliza.

O acesso a fluxos de trabalho reutilizáveis deve seguir o mesmo princípio de acesso mínimo. Conceda acesso ao limite pretendido da organização ou da empresa e, em seguida, verifique a lista de chamadores. As restrições no nível da organização e o compartilhamento no nível do repositório se complementam. Uma lista de permissões da organização define quais componentes podem ser usados. A configuração Access do repositório chamado define quais outros repositórios podem recuperar seu conteúdo privado.

| Controle | Responsável ou local | Pergunta respondida |
|---|---|---|
| Política do Actions da organização | Configurações da organização, Actions, Geral | Quais ações e fluxos de trabalho reutilizáveis podem ser executados? |
| Configuração Access do repositório privado | Configurações do repositório chamado, Actions, Geral | Quais repositórios podem acessar este componente privado? |
| Referência do fluxo de trabalho chamador | Arquivo do fluxo de trabalho chamador | Qual componente e ref este trabalho invoca? |
| Política da empresa | Configurações da empresa | A organização ou o repositório pode restringir ou alterar a regra herdada? |

## Como funciona na prática

A equipe da plataforma publica `.github/workflows/deploy.yml` em um repositório privado `acme/automation`. Um repositório de produto o chama a partir de um trabalho:

```yaml
jobs:
  deploy:
    uses: acme/automation/.github/workflows/deploy.yml@v3
    with:
      environment_name: staging
```

A referência identifica o proprietário, o repositório, o caminho do fluxo de trabalho e a ref. O repositório chamado precisa conceder acesso aos repositórios privados relevantes. A política da organização também precisa permitir esse fluxo de trabalho reutilizável. A equipe da plataforma documenta o contrato de entradas e mantém a ref `v3` de acordo com seu processo de lançamento.

Em caso de falha, o administrador verifica nesta ordem. Primeiro, inspecione a mensagem da execução e confirme que o Actions está habilitado para o chamador. Segundo, inspecione a política efetiva da organização ou da empresa para o fluxo de trabalho reutilizável. Terceiro, inspecione as configurações Actions, Geral e a seção Access do repositório chamado. Quarto, verifique o caminho do fluxo de trabalho, a ref e a sintaxe da chamada. Essa sequência separa falhas de autorização de uma referência malformada ou de um erro no fluxo de trabalho.

Um proprietário da organização pode acessar Configurações, Actions, Geral e, em seguida, Políticas para ver os componentes permitidos pela organização. Se uma empresa permitir apenas ações próprias, mas precisar de uma ação de um fabricante, o proprietário poderá adicionar uma exceção restrita após a revisão. Habilitar todas as ações públicas apenas para corrigir uma dependência ausente amplia desnecessariamente o limite de confiança. Se a política da empresa substituir a configuração, encaminhe a alteração ao responsável pela política da empresa em vez de editar cada repositório.

O proprietário do repositório da plataforma concede acesso apenas à organização pretendida. Antes de salvar, ele verifica se colaboradores externos nos repositórios chamadores podem visualizar registros de execuções que usam o componente compartilhado. Os responsáveis pela manutenção garantem que segredos não sejam exibidos e evitam retornar caminhos internos confidenciais na saída. A equipe testa a partir de um chamador privado representativo e verifica nos registros da execução se aparece o fluxo de trabalho de origem esperado.

Quando o componente não for mais necessário, remova sua concessão de acesso e atualize os chamadores para usar uma alternativa mantida. Em seguida, revise as entradas da política da organização para encontrar regras obsoletas da lista de permissões. Mantenha um registro breve do repositório, do caminho do componente, da ref compatível, da equipe responsável e da data da revisão. Isso torna auditorias e respostas a incidentes posteriores mais diretas.

:::predict Evidência: a política da organização permite apenas actions de propriedade da organização, uma action de fornecedor revisada é necessária e um repositório privado de action compartilhada deve atender somente a dois repositórios internos. O que os administradores devem alterar?
Resposta: adicione uma exceção de fornecedor com escopo restrito após a revisão e conceda acesso ao componente privado somente à organização ou aos repositórios pretendidos, usando as configurações de acesso compatíveis.
:::

:::warning Armadilhas comuns
- **Alterar apenas o arquivo do chamador.** Uma linha `uses` válida não pode ignorar a política da organização ou da empresa. Inspecione as configurações efetivas antes de editar referências.
- **Presumir que privado significa inacessível aos chamadores.** Uma concessão de acesso permite a recuperação, e colaboradores externos podem ver os registros das execuções. Revise o caminho de visibilidade indireta.
- **Conceder acesso a um limite mais amplo do que o necessário.** Compartilhe com a organização ou empresa pretendida e valide os chamadores.
- **Permitir todas as ações públicas para resolver uma única dependência bloqueada.** Use uma entrada restrita da lista de permissões, após revisão, quando a política permitir.
- **Confundir um modelo com um fluxo de trabalho reutilizável.** Os modelos criam cópias independentes; os fluxos de trabalho reutilizáveis são chamados durante uma execução e permanecem mantidos centralmente.
- **Ignorar substituições da empresa.** Os controles da organização podem estar sujeitos a restrições em um nível superior. Identifique o responsável efetivo antes de tentar uma exceção local.
:::

:::exam-lens Foco no exame
- Distinguir a política de ações da organização do acesso de compartilhamento de componentes privados.
- Identificar qual configuração do repositório concede a outros repositórios acesso ao fluxo de trabalho privado.
- Explicar como a política da empresa pode restringir as configurações da organização.
- Escolher entre um fluxo de trabalho reutilizável, uma ação personalizada e um modelo de repositório com base no limite de reutilização.
- Considerar os registros dos fluxos de trabalho e o acesso de download com escopo limitado ao compartilhar automação privada.
:::

## Resumo

- A política da organização controla quais ações e fluxos de trabalho reutilizáveis podem ser executados.
- Um componente privado compartilhado também precisa de uma concessão Access em seu próprio repositório.
- As configurações da empresa podem substituir ou restringir as escolhas da organização.
- O compartilhamento de fluxos de trabalho privados cria um caminho indireto por meio de executores e registros, que precisa ser revisado.
- Modelos, fluxos de trabalho reutilizáveis e ações têm comportamentos diferentes em tempo de execução e manutenção.
