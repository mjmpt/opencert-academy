---
id: ghactions-l-017
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-5
lang: pt-br
title: Escolha modelos de fluxo de trabalho para configurar repositórios de forma repetível
summary: Selecione modelos de fluxo de trabalho da organização, fluxos de trabalho iniciais públicos ou fluxos de trabalho reutilizáveis conforme
  as equipes precisem de uma cópia, um ponto de partida ou uma execução mantida centralmente.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/create-workflow-templates
  title: Creating workflow templates for your organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - create a new repository named .github
  - workflow-templates
- url: https://docs.github.com/en/actions/how-tos/write-workflows/use-workflow-templates
  title: Using workflow templates (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Choose a workflow
  - Click Configure
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - on must include workflow_call
  - directly within a job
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
Um grupo de software tem 35 repositórios, e as novas equipes omitem repetidamente as mesmas configurações de teste e permissões ao criar fluxos de trabalho. A equipe de plataforma quer que uma configuração inicial aprovada apareça no fluxo de configuração do Actions. Ela também quer que a lógica de compilação compartilhada receba correções de bugs depois que as equipes a adotarem.
:::

## O que você precisa saber

### Os modelos resolvem o problema da primeira execução

Um modelo de fluxo de trabalho ajuda alguém a criar um arquivo de fluxo de trabalho em um repositório. Ele é um ponto de partida copiado para o repositório de destino. Após a criação, o destino é dono da própria cópia. Editar o modelo original posteriormente não reescreve silenciosamente os fluxos de trabalho já copiados por outros repositórios. Isso torna os modelos úteis para configurações padrão e orientação na configuração, mas não para impor centralmente mudanças futuras.

O GitHub fornece modelos públicos de fluxos de trabalho iniciais para linguagens e tarefas comuns. Um proprietário de repositório pode selecionar um fluxo de trabalho sugerido na interface do Actions, inspecionar os comentários e ajustar o gatilho, as permissões, as etapas de compilação e os segredos antes de confirmar as alterações. Esses modelos são aceleradores úteis. Ainda precisam ser revisados, pois um modelo não pode conhecer o destino de implantação, a política de branches ou os nomes de segredos de cada repositório.

As organizações podem fornecer seus próprios modelos por meio de um repositório chamado `.github` e de um diretório `workflow-templates`. Cada modelo é um arquivo de fluxo de trabalho acompanhado de um arquivo de metadados que descreve sua apresentação. O modelo da organização aparece como opção para repositórios com visibilidade compatível. Um repositório `.github` público disponibiliza os modelos para todos os tipos de repositório. Um repositório interno fica disponível para repositórios internos e privados. Um repositório privado de modelos fica disponível apenas para repositórios privados. Portanto, a visibilidade privada ou interna exige conceder acesso de leitura aos usuários ou equipes pretendidos.

O arquivo de fluxo de trabalho é a configuração que pode ser copiada. Os metadados fornecem seu nome de exibição, descrição e categoria. Use `$default-branch` quando o fluxo de trabalho deve seguir a branch padrão do destino. O GitHub substitui o marcador de posição ao criar o arquivo.

### Os fluxos de trabalho reutilizáveis resolvem o problema da execução compartilhada

Um fluxo de trabalho reutilizável é um fluxo de trabalho chamado por outro fluxo de trabalho. Ele permanece no local de origem e é executado como parte da execução do chamador. Uma correção no fluxo de trabalho compartilhado pode beneficiar os chamadores depois que eles usam uma referência que aponta para a nova revisão. O chamador não recebe uma cópia independente de todas as etapas.

O arquivo chamado deve estar em `.github/workflows` e declarar `workflow_call` em `on`. O chamador o invoca em um trabalho usando a chave `uses`. Esse posicionamento é importante: um fluxo de trabalho reutilizável é uma unidade no nível do trabalho, não uma ação usada em uma etapa. Entradas e segredos atravessam essa fronteira pela interface do fluxo de trabalho reutilizável. Declarar entradas tipadas torna o contrato visível e permite que o fluxo de trabalho chamado rejeite dados obrigatórios ausentes.

Por exemplo, um fluxo de trabalho central pode compilar e testar um serviço enquanto cada repositório fornece uma versão de runtime. O arquivo central controla a sequência de trabalhos. O chamador controla seu gatilho e fornece a entrada. Se forem necessárias credenciais, passe apenas o segredo necessário ou use a herança documentada quando houver suporte. Um modelo copiado que faz referência a um segredo ainda exige que o repositório de destino o defina.

### Combine o componente com o limite da mudança

Escolha um modelo de fluxo de trabalho quando quiser facilitar a instalação de um fluxo de trabalho inicial por um repositório. Escolha um fluxo de trabalho reutilizável quando as equipes devem executar trabalhos compartilhados a partir de uma única definição mantida. Uma ação composta é outra unidade reutilizável: ela reúne uma sequência de etapas e é invocada dentro de um trabalho como uma etapa. Ela não controla o trabalho completo do chamador, a seleção do executor nem o grafo de dependências no nível do trabalho.

Esse limite afeta a manutenção. As equipes podem personalizar cópias de modelos, mas elas podem divergir. Um fluxo de trabalho reutilizável mantém a execução centralizada, enquanto os chamadores dependem de sua interface e referência. Uma ação composta é adequada para etapas repetíveis, como configurar uma ferramenta, enquanto cada chamador mantém a estrutura do próprio trabalho.

| Necessidade | Componente adequado | O que o repositório recebe ou invoca |
|---|---|---|
| Oferecer um fluxo de trabalho inicial recomendado no seletor do Actions | Modelo de fluxo de trabalho da organização ou do GitHub | Um novo arquivo de fluxo de trabalho copiado para esse repositório |
| Manter centralmente uma sequência de trabalhos compartilhada | Fluxo de trabalho reutilizável | Um trabalho que chama um arquivo de fluxo de trabalho por meio de `uses` |
| Reutilizar uma sequência curta de etapas em diferentes trabalhos | Ação composta | Uma etapa que aponta para um diretório ou repositório de ações |

## Como funciona na prática

A equipe de plataforma quer que cada serviço comece com um fluxo de trabalho de teste, mas quer que a validação de implantação continue mantida centralmente. Ela cria um modelo de fluxo de trabalho da organização para CI básico e, em seguida, publica um fluxo de trabalho reutilizável em um repositório controlado de automação para verificações de implantação.

O repositório de modelos da organização tem esta estrutura:

```text
.github/
└── workflow-templates/
    ├── service-ci.yml
    └── service-ci.properties.json
```

O arquivo de fluxo de trabalho pode incluir um gatilho padrão seguro e um comando de teste. O arquivo de metadados fornece ao seletor um título e uma descrição úteis. Os comandos exatos de compilação devem ser revisados para as linguagens aceitas pela organização. O modelo não deve conter uma credencial de produção nem presumir que exista um segredo. Seus comentários podem informar aos responsáveis pela manutenção do repositório quais valores configurar.

A organização usa um marcador de posição de branch para que o exemplo siga a branch padrão de cada destino:

```yaml
name: Service CI
on:
  push:
    branches: [$default-branch]
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: make test
```

Quando um responsável pela manutenção seleciona o modelo, o GitHub cria um arquivo de fluxo de trabalho nesse repositório. Essa pessoa verifica se o projeto usa `make test`, revisa as permissões e o comportamento do gatilho e confirma o arquivo. As cópias existentes precisam de atualizações deliberadas, a menos que o projeto passe a chamar a automação compartilhada.

Para a validação de implantação, a equipe mantém um fluxo de trabalho reutilizável separado:

```yaml
name: Deployment checks
on:
  workflow_call:
    inputs:
      target:
        required: true
        type: string
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/validate-deployment "$TARGET"
        env:
          TARGET: ${{ inputs.target }}
```

Um serviço o chama no nível do trabalho:

```yaml
jobs:
  deployment-checks:
    uses: example-org/automation/.github/workflows/deployment-checks.yml@v1
    with:
      target: staging
```

A referência mostrada é um exemplo de tag de lançamento. Para uma dependência sensível à segurança, revise as orientações do GitHub sobre uso seguro e considere fixar um fluxo de trabalho externo em um SHA de commit completo. Quando um chamador usa um caminho relativo no mesmo repositório, ele usa o fluxo de trabalho do mesmo commit que o chamador. O responsável pela manutenção também deve verificar as permissões efetivas do chamador e os requisitos do fluxo de trabalho reutilizável antes de mesclar.

Durante a implementação, faça um inventário dos repositórios por finalidade e visibilidade. Mantenha o catálogo de modelos objetivo, use metadados claros e teste o fluxo de trabalho copiado em um repositório descartável. Teste separadamente o fluxo de trabalho reutilizável com chamadores representativos e entradas opcionais ausentes. Uma instalação bem-sucedida comprova que um arquivo foi criado, não que ele seja adequado para todos os projetos.

### Diagnóstico guiado: diferenciar uma cópia inicial de uma execução compartilhada

Um repositório novo seleciona o workflow inicial da equipe de plataforma, altera o comando de teste e envia o arquivo. Uma correção posterior no template original não atualiza a cópia desse repositório. Se a equipe precisa de uma sequência de validação de implantação mantida centralmente, alterar o template inicial não é o limite de manutenção correto. Coloque os jobs compartilhados em um workflow reutilizável e faça os chamadores usarem sua interface documentada. Mantenha o template para ajudar um repositório novo a criar seu workflow inicial.

Antes de mover a lógica, identifique o que deve continuar local. O chamador ainda controla o gatilho e fornece entradas declaradas ou segredos obrigatórios. O workflow chamado controla sua sequência de jobs. Ao alterar o arquivo central, revise a revisão referenciada e a interface porque os chamadores dependem desse contrato. Uma composite action é mais adequada para uma sequência repetida de etapas dentro do job do chamador, não para controlar centralmente a sequência completa de jobs.

:::predict Evidência: os repositórios copiaram um workflow inicial e depois personalizaram seus comandos de teste. Agora a equipe de plataforma quer que um job de validação de implantação receba correções centralmente. A equipe deve atualizar o template original? Qual limite reutilizável atende ao requisito?
Não. Atualizar o template não reescreve as cópias já enviadas pelos repositórios. Mantenha o template para a configuração inicial e mova a sequência compartilhada de jobs de implantação para um workflow reutilizável chamado no nível do job. Documente suas entradas e seus segredos e faça cada chamador referenciar a revisão desejada.
:::

:::warning Armadilhas comuns
- **Esperar que uma edição do modelo atualize cópias antigas.** Um modelo cria um fluxo de trabalho no destino. Use um fluxo de trabalho reutilizável quando correções centrais futuras precisarem ser executadas pelos chamadores.
- **Colocar um fluxo de trabalho reutilizável em um diretório workflows aninhado.** Os arquivos de fluxos de trabalho reutilizáveis devem ficar diretamente em `.github/workflows`; subdiretórios nesse local não são aceitos.
- **Chamar um fluxo de trabalho como uma etapa.** Coloque a referência `uses` do fluxo de trabalho reutilizável em um trabalho, pois ela representa um fluxo de trabalho de trabalho, não uma etapa de ação.
- **Confundir um fluxo de trabalho inicial com um fluxo de trabalho reutilizável.** Fluxos de trabalho iniciais servem de base para um novo arquivo, enquanto fluxos de trabalho reutilizáveis são invocados durante a execução.
- **Presumir que a visibilidade do repositório de modelos concede acesso em todos os lugares.** Verifique a compatibilidade de visibilidade documentada e as permissões de leitura para modelos privados ou internos.
- **Deixar ocultas as suposições específicas do modelo.** Revise nomes de branches, rótulos de executores, comandos, segredos e permissões após configurar o arquivo copiado.
:::

:::exam-lens Foco do exame
- Decida se uma equipe precisa de um ponto de partida copiado ou de execução compartilhada.
- Identifique o repositório `.github` e o diretório `workflow-templates` usados para modelos da organização.
- Reconheça o par formado pelo fluxo de trabalho e pelo arquivo de metadados de um modelo da organização.
- Explique quando o marcador de posição `$default-branch` é útil.
- Diferencie a visibilidade do modelo das regras de acesso de uma referência a um fluxo de trabalho reutilizável.
:::

## Resumo

- Os modelos de fluxo de trabalho ajudam os usuários a adicionar um arquivo de fluxo de trabalho inicial pela experiência de configuração do Actions.
- Os modelos da organização ficam em um diretório `.github/workflow-templates` e incluem metadados.
- Mudanças nos modelos não alteram automaticamente cópias já confirmadas em outros repositórios.
- Os fluxos de trabalho reutilizáveis centralizam a execução no nível do trabalho e declaram `workflow_call`.
- Ações compostas reúnem etapas reutilizáveis, não trabalhos completos do chamador.
- Inspecione comandos, permissões, gatilhos, entradas e suposições sobre segredos antes da adoção.
