---
id: ghactions-l-031
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-6
lang: pt-br
title: Coloque a configuração no escopo mais restrito que seja útil
summary: Escolha o escopo de organização, repositório ou ambiente para segredos criptografados e variáveis não confidenciais e, em seguida, revise
  quem pode usá-los.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions
  checked: '2026-12-13'
  expect:
  - create secrets at the repository, environment, and organization levels
  - secrets are not passed to the runner when a workflow is triggered from a fork
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/variables
  title: Variables
  checked: '2026-12-13'
  expect:
  - non-sensitive configuration information
  - organization, repository, or environment level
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
Uma empresa de software executa fluxos de trabalho em 24 repositórios. Cada compilação precisa do mesmo URL do registro de pacotes, mas apenas dois repositórios de implantação devem receber a credencial de produção. O ambiente de preparação e o de produção também usam endpoints diferentes. A equipe da plataforma precisa definir um escopo que reduza a duplicação sem conceder a todos os repositórios acesso às credenciais de implantação.
:::

## O que você precisa saber

### Segredos e variáveis armazenam tipos diferentes de dados

Os segredos do GitHub Actions são destinados a valores confidenciais, como credenciais. O GitHub os armazena para que os fluxos de trabalho possam referenciá-los sem inserir o valor no código-fonte do fluxo de trabalho. Um segredo não é um armazenamento criptografado de arquivos para uso geral. Os fluxos de trabalho devem passá-lo somente à etapa que precisa dele e evitar imprimi-lo. O mascaramento ajuda a impedir a exibição acidental, mas não torna seguro um fluxo de trabalho inseguro. Uma etapa que pode ler uma credencial também pode enviá-la para outro lugar, portanto, as permissões e o código confiável continuam sendo importantes.

As variáveis de configuração destinam-se a valores não confidenciais, como um endpoint de pacote, uma região de implantação ou uma configuração de recurso. O GitHub disponibiliza variáveis de configuração personalizadas pelo contexto `vars`. É possível definir variáveis no escopo da organização, do repositório ou do ambiente. Por padrão, elas são exibidas sem mascaramento na saída da compilação. Se a cópia de um valor em um registro público puder causar danos, armazene-o como segredo.

Os dois sistemas podem ter nomes semelhantes, mas suas finalidades são diferentes. Uma variável comunica uma configuração. Um segredo protege uma credencial ou outro valor confidencial. Nenhum deles deve substituir as permissões do fluxo de trabalho. Um token de implantação deve ter somente as permissões necessárias e estar disponível apenas para o trabalho ou a etapa pertinente.

### O escopo controla a reutilização e a exposição

Um valor no nível da organização é útil quando vários repositórios precisam da mesma configuração. Os segredos da organização podem ser disponibilizados a todos os repositórios, a repositórios privados ou a repositórios selecionados, conforme a política da organização e as permissões de quem os chama. As variáveis da organização também podem seguir uma política de acesso por repositório. Uma configuração ampla reduz a administração repetida, mas aumenta o número de repositórios que podem usar o valor.

Um valor no nível do repositório pertence a um único repositório e fica disponível para os fluxos de trabalho nele. Use-o para uma credencial ou configuração específica do repositório que não precise ser compartilhada. O escopo do repositório limita o compartilhamento acidental pela organização, embora o valor ainda fique disponível aos fluxos de trabalho desse repositório, de acordo com as regras do GitHub.

Um valor no nível do ambiente pertence a um ambiente de implantação nomeado, como `staging` ou `production`. O trabalho do fluxo de trabalho deve declarar esse ambiente para usar seus segredos e variáveis. Isso permite associar configurações exclusivas de produção a um trabalho de implantação e usar proteções do ambiente, como revisores obrigatórios ou restrições de branches de implantação. O valor não substitui as configurações de proteção. Configure tanto o escopo quanto os controles do ambiente.

### Resolva as sobreposições deliberadamente

Se o mesmo nome de variável de configuração existir em vários níveis, prevalece o nível mais restrito. O escopo do repositório prevalece sobre o da organização. O escopo do ambiente prevalece sobre ambos quando o trabalho é executado nesse ambiente. Isso permite usar um padrão compartilhado com substituições específicas, mas também pode ocultar um valor desatualizado. Um revisor deve inspecionar o contexto efetivo do trabalho de destino em vez de presumir que o padrão da organização está em uso.

A seleção de segredos não é uma estratégia de contingência. Escolha o nível que corresponde ao limite de acesso pretendido. A política da organização determina quais repositórios podem acessar um segredo da organização. Os segredos do repositório estão vinculados ao repositório. Os segredos do ambiente estão vinculados a um ambiente declarado e sujeitos à disponibilidade e às proteções desse ambiente. Use nomes claros e remova valores antigos quando a credencial ou o modelo de implantação mudar.

| Escopo | Adequado para | Pergunta de revisão |
|---|---|---|
| Organização | Padrões não confidenciais compartilhados ou uma credencial compartilhada deliberadamente por vários repositórios | A visibilidade dos repositórios está limitada ao conjunto necessário? |
| Repositório | Um valor usado pelos fluxos de trabalho de um único repositório | Algum fluxo de trabalho neste repositório pode acessá-lo? |
| Ambiente | Valores específicos de implantação para preparação ou produção | O trabalho declara o ambiente protegido pretendido? |

Escolha o escopo identificando o menor grupo de fluxos de trabalho que precisa do valor. Um segredo da organização pode dar suporte à automação compartilhada, mas a ampla disponibilidade aumenta o número de repositórios e mantenedores que precisam ser incluídos na revisão de confiança. Um segredo do repositório é adequado quando um único repositório é responsável pela integração. Um segredo do ambiente pertence a um limite de implantação e pode ser retido até que as regras de proteção desse ambiente sejam atendidas. As variáveis armazenam configurações não confidenciais, como um endpoint de serviço ou uma região de implantação; não devem ser usadas para ocultar credenciais. Quando existem valores com o mesmo nome em vários escopos, deixe clara a precedência pretendida no fluxo de trabalho e evite sobreposições acidentais. Use nomes descritivos e remova entradas que não tenham mais consumidores ativos. Para uma auditoria, registre o responsável, a finalidade, o escopo e o processo de rotação ou revisão. Isso permite reduzir o acesso quando houver mudanças em um repositório, equipe ou responsabilidade de implantação.

## Como funciona na prática

Para o URL do pacote, a equipe da plataforma define uma variável da organização chamada `PACKAGE_REGISTRY_URL` e a limita aos repositórios que compilam pacotes. Cada repositório pode herdar o valor comum. Se um repositório usar um endpoint de migração, a variável do repositório com o mesmo nome substituirá o valor compartilhado nesse repositório.

A credencial de produção é diferente. A equipe cria um ambiente `production` em cada repositório de implantação, configura suas regras de proteção e adiciona um segredo de ambiente `PROD_PUBLISH_TOKEN`. O trabalho de implantação especifica o ambiente. O trabalho de compilação não. Isso torna a credencial indisponível para etapas de compilação sem relação com a implantação e dá à implantação de produção seu próprio limite de aprovação.

```yaml
name: Publish
on:
  workflow_dispatch:

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - run: echo "Building package for ${{ vars.PACKAGE_REGISTRY_URL }}"

  publish:
    needs: build
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Publish approved package
        env:
          REGISTRY_URL: ${{ vars.PACKAGE_REGISTRY_URL }}
          PUBLISH_TOKEN: ${{ secrets.PROD_PUBLISH_TOKEN }}
        run: ./scripts/publish.sh
```

O exemplo passa valores por variáveis de ambiente da etapa, em vez de inseri-los em uma cadeia de comando. O código-fonte do fluxo de trabalho mostra qual etapa recebe o token. Ainda assim, o script de publicação deve evitar registrar o token, e o repositório deve restringir quem pode alterar esse script ou fluxo de trabalho. Uma solicitação de pull pública não deve poder alterar o caminho de implantação confiável e obter um segredo de produção.

Antes da implementação, faça um inventário de cada repositório e ambiente que consome cada nome. Confirme se a visibilidade da organização foi configurada adequadamente, se as substituições no repositório são intencionais e se o trabalho de produção declara `environment: production`. Execute uma implantação de preparação e inspecione o registro do fluxo de trabalho para identificar qualquer exibição acidental de credenciais. Faça a rotação de qualquer credencial que já tenha aparecido em registros ou no histórico do código-fonte.

:::predict Evidência: `PACKAGE_REGISTRY_URL` é uma variável da organização limitada a repositórios de pacotes, mas um repositório de migração tem um valor no nível do repositório com o mesmo nome; o log do job mostra o endpoint de migração. Qual valor o operador deve esperar e o que deve ser documentado?
Resposta: nesse repositório, o valor do nível do repositório tem precedência. Documente a substituição pretendida, a pessoa responsável e o escopo; verifique o contexto efetivo antes de alterar o padrão da organização.
:::

:::warning Erros comuns
- **Colocar uma credencial em uma variável.** Em geral, as variáveis ficam visíveis na saída. Armazene valores confidenciais como segredos e restrinja as etapas que os recebem.
- **Compartilhar um segredo da organização com todos os repositórios por padrão.** Escolha o acesso a repositórios selecionados quando apenas um subconjunto precisar da credencial.
- **Supor que um segredo do ambiente está disponível para todos os trabalhos.** O trabalho deve ter como destino o ambiente, e as regras de proteção dele podem controlar o acesso.
- **Criar a mesma variável em vários escopos sem documentar a precedência.** O valor mais restrito pode substituir o padrão compartilhado. Remova substituições não intencionais.
- **Tratar um segredo mascarado como se fosse inofensivo quando exposto.** O mascaramento não impede que um fluxo de trabalho transmita um valor ou o codifique em outro formato.
- **Usar um segredo para resolver um problema de autorização.** Um segredo fornece um valor. As permissões do fluxo de trabalho e do token ainda determinam quais ações são autorizadas.
:::

:::exam-lens Foco no exame
- Escolha o escopo da organização para reutilização controlada entre repositórios.
- Diferencie variáveis de configuração não confidenciais de segredos confidenciais.
- Selecione o escopo do repositório quando um valor pertencer a um único repositório.
- Selecione o escopo do ambiente para valores específicos de implantação e vincule o trabalho ao ambiente.
- Avalie as políticas de acesso da organização aos repositórios e a precedência das variáveis.
:::

## Resumo

- Use segredos para valores confidenciais e variáveis para configurações não confidenciais.
- O escopo da organização pode centralizar valores, mas exige uma política deliberada de acesso aos repositórios.
- O escopo do repositório restringe um valor a um único repositório.
- O escopo do ambiente vincula valores de implantação a um ambiente nomeado e às respectivas proteções.
- Uma variável de configuração em um escopo mais restrito substitui um valor com o mesmo nome em um escopo mais amplo.
- Limite os trabalhos que recebem credenciais e revise o código que pode usá-las.
