---
id: ghactions-l-022
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-3
lang: pt-br
title: Crie um contrato de ação com metadados e uma estrutura de arquivos clara
summary: Defina os metadados da ação, as entradas, as saídas e os arquivos de execução para que os chamadores possam usar um contrato estável.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - action metadata files use YAML syntax
  - the metadata filename must be either action.yml or action.yaml
  - Specifies whether this is a JavaScript action, a composite action, or a Docker container action
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-javascript-action
  title: Creating a JavaScript action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Create a new file named action.yml
  - basic components needed to create and use a packaged JavaScript action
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
Uma equipe de plataforma copiou uma etapa de rótulo de compilação para seis repositórios. Cada cópia aceita um nome de entrada diferente, e um repositório aponta para um arquivo JavaScript que não está incluído na versão. A equipe quer uma ação reutilizável, com uma estrutura de diretórios clara e uma interface que os chamadores possam entender e manter.
:::

## O que você precisa saber

### Os metadados são o contrato de entrada da ação

Uma ação personalizada precisa de um arquivo de metadados chamado `action.yml` ou `action.yaml`. O GitHub prefere `action.yml`. O arquivo fornece um nome e uma descrição para a ação, declara entradas e saídas opcionais e identifica como a ação é executada. Ele não é um arquivo de workflow. Um workflow chama a ação por meio de uma etapa, enquanto os metadados descrevem a implementação da ação que essa etapa invoca.

A seção `runs` determina o tipo de implementação e os detalhes da execução. Uma ação JavaScript especifica um runtime, como `node24`, e um arquivo `main`. Uma ação composta usa `using: composite` e lista etapas. Uma ação Docker descreve sua imagem ou seu Dockerfile e ponto de entrada. Os metadados e os arquivos de implementação devem estar de acordo. Alterar o tipo de runtime não é uma edição cosmética. Isso altera os arquivos e a configuração de runtime necessários para a ação.

Os metadados fazem parte do contrato com o chamador. Os IDs das entradas devem ser exclusivos no mapa de entradas e usar caracteres de identificador aceitos. Use IDs estáveis e descritivos em letras minúsculas, como `working-directory` ou `report-path`. Forneça uma descrição útil para cada entrada. Use `required` para comunicar o contrato esperado do chamador e `default` quando houver um valor padrão seguro. Não invente um valor padrão apenas para ocultar uma configuração ausente. Ainda assim, a implementação da ação deve validar qualquer valor necessário para o comportamento correto.

Nas ações JavaScript, as entradas declaradas ficam disponíveis pelo mecanismo de entrada documentado. As ações compostas não recebem automaticamente as mesmas variáveis de ambiente `INPUT_<NAME>`. Suas etapas podem ler as entradas pelo contexto `inputs`. Essa distinção importa ao adaptar uma ação de um tipo de implementação para outro. Um chamador pode passar uma chave `with` sintaticamente válida enquanto a implementação lê outro mecanismo ou identificador, deixando o valor vazio.

### As saídas descrevem valores que uma etapa posterior pode consumir

Uma ação pode expor saídas para etapas subsequentes. As ações JavaScript e Docker podem declarar IDs e descrições de saídas nos metadados. As ações compostas mapeiam um valor de saída para uma saída de etapa usando uma expressão. Em seguida, o chamador faz referência ao ID da etapa da ação e ao ID da saída, por exemplo, `steps.label.outputs.short-name`. Os nomes devem coincidir nos metadados, na implementação e no workflow.

Mantenha as saídas pequenas e úteis. Exponha uma tag gerada, o caminho de um relatório ou um valor de decisão quando etapas posteriores do workflow precisarem deles. Não use saídas para transferir arquivos grandes de compilação. Artefatos são feitos para arquivos; saídas são feitas para valores. Uma declaração de saída documenta o contrato, mas a implementação ainda precisa definir o valor correspondente em tempo de execução.

### A estrutura de diretórios depende de como a ação é consumida

Um repositório publicado como ação JavaScript geralmente contém `action.yml`, código-fonte, um pacote de distribuição, arquivos de pacote, testes e um README. Os metadados apontam para o arquivo compilado, geralmente em `dist/`. O diretório do código-fonte é útil para quem mantém o projeto, mas o GitHub precisa receber o arquivo de runtime empacotado no caminho referenciado. Agrupar as dependências no arquivo de distribuição evita presumir que o usuário final instalará pacotes durante o workflow.

Uma ação local pode ficar em um diretório do repositório, como `.github/actions/create-label`. Depois de fazer checkout do repositório, o chamador faz referência a esse caminho com `uses: ./.github/actions/create-label`. A pasta deve conter os metadados e os arquivos exigidos pela implementação. Se o checkout não tiver sido feito ou o caminho estiver incorreto, o GitHub não poderá carregar a ação local. Uma ação remota é chamada usando seu repositório e sua referência. A versão publicada precisa conter os mesmos metadados e arquivos de runtime na referência selecionada.

Use um README para explicar a finalidade, as entradas, as saídas, as variáveis de ambiente, os segredos e um exemplo de invocação. Ele não substitui os metadados legíveis por máquina. Mantenha o exemplo de acordo com o contrato real.

### A reutilização deve preservar um comportamento previsível

Evite suposições ocultas sobre o diretório de trabalho do chamador, as ferramentas, o sistema operacional ou a estrutura do repositório. Documente as suposições ou detecte-as. Defina se os caminhos de entrada são relativos ao workspace ou à pasta da ação e valide os valores restritos.

Dê às saídas nomes que indiquem o resultado, não a variável interna. A interface deve continuar válida após uma refatoração de JavaScript para uma implementação composta, desde que os chamadores não dependam de detalhes da implementação. Por outro lado, não alegue compatibilidade se a nova implementação alterar o comportamento padrão, a interpretação das entradas ou o significado das saídas. As alterações de versão devem ser avaliadas em relação aos chamadores existentes.

## Como funciona na prática

A equipe de plataforma cria `.github/actions/build-label` como uma ação composta local porque o trabalho consiste em duas etapas de shell que já estão disponíveis no executor. O chamador faz checkout do código-fonte, invoca a ação e lê uma saída em uma etapa posterior. O diretório da ação inclui `action.yml`, um README e quaisquer arquivos de script referenciados por suas etapas. Cada comando de execução especifica um shell, e os caminhos dos scripts são resolvidos a partir do diretório da ação ou de um caminho explícito para a ação.

Um contrato de metadados simplificado é:

```yaml
name: Build label
description: Create a short label from a release name
inputs:
  release-name:
    description: Release name to normalize
    required: true
outputs:
  short-label:
    description: Normalized label for later steps
    value: ${{ steps.normalize.outputs.label }}
runs:
  using: composite
  steps:
    - id: normalize
      shell: bash
      env:
        RELEASE_NAME: ${{ inputs.release-name }}
      run: echo "label=${RELEASE_NAME}" >> "$GITHUB_OUTPUT"
```

Este exemplo demonstra o mapeamento. Uma ação de produção também validaria a entrada e codificaria os valores de saída com segurança para o formato gravado em `GITHUB_OUTPUT`. Passar valores por uma variável de ambiente evita inserir uma expressão diretamente no código-fonte do shell. O workflow invoca a ação com `uses: ./.github/actions/build-label`, atribui um ID, como `label`, e passa `release-name` em `with`. Uma etapa subsequente lê `steps.label.outputs.short-label`.

Antes de substituir as cópias, a equipe padroniza os identificadores e atualiza em conjunto os metadados, a implementação, o README e as chamadas de exemplo. Um workflow de teste verifica um valor válido, um valor malformado e a saída recebida por uma etapa posterior.

Se a equipe converter a ação composta para JavaScript posteriormente, os nomes públicos de entrada e saída `with` poderão permanecer estáveis. Os metadados alteram a seção `runs` para um runtime Node compatível e apontam `main` para um arquivo de entrada agrupado. O código JavaScript lê a entrada declarada e grava sua saída por meio do toolkit Actions ou dos comandos de workflow documentados. O pacote de distribuição e os pacotes necessários devem estar incluídos na referência do repositório. O README deve indicar quaisquer novas suposições de runtime ou plataforma.

| Parte do contrato | Metadados ou localização | Interação do chamador |
|---|---|---|
| Nome de exibição e descrição | `name`, `description` | Identifica a ação nos registros do job |
| Entrada | `inputs.<id>` | Passada pelo mapa `with` da etapa |
| Saída | `outputs.<id>` e implementação | Lida usando o ID da etapa da ação |
| Tipo de implementação | `runs.using` | Determina o modelo de execução da ação |
| Arquivo de entrada JavaScript | `runs.main` | Deve existir na referência selecionada da ação |
| Etapas compostas | `runs.steps` | Executadas como uma única etapa em um job |
| Orientações para pessoas | `README.md` | Explicam o uso, o comportamento e as suposições |

:::predict Evidência: seis repositórios chamam a mesma action de rótulo de build, mas uma cópia usa um ID de entrada diferente e outra aponta `runs.main` para um arquivo ausente na referência de release selecionada. O que deve ser corrigido antes da migração dos chamadores?
Resposta: padronize os IDs públicos de entradas e saídas, garanta que o arquivo de entrada dos metadados e os arquivos do runtime empacotado existam na referência selecionada e atualize o README e os chamadores para o mesmo contrato.
:::

:::warning Armadilhas comuns
- **Tratar `action.yml` como um workflow.** Um workflow define jobs e gatilhos. Os metadados da ação definem entradas, saídas e a implementação da ação.
- **Apontar os metadados para código-fonte que não foi incluído.** Confirme se o arquivo de entrada exato existe na referência selecionada, incluindo pacotes gerados.
- **Presumir que as entradas compostas se tornam variáveis de ambiente automaticamente.** Leia-as pelo contexto `inputs` ou mapeie-as explicitamente em `env` para uma etapa.
- **Declarar uma saída sem defini-la.** Verifique se a implementação grava a saída e se o chamador usa o ID correspondente.
- **Tornar todas as entradas obrigatórias sem validação.** Os metadados comunicam a intenção, enquanto o código deve apresentar um erro útil quando os dados obrigatórios estiverem ausentes.
- **Documentar uma interface diferente no README.** Mantenha os exemplos sincronizados com os IDs e os valores padrão dos metadados.
:::

:::exam-lens Foco no exame
- Identifique o nome de arquivo obrigatório dos metadados e a finalidade de `name`, `description`, `inputs`, `outputs` e `runs`.
- Relacione os metadados JavaScript ao runtime e ao arquivo de entrada `main`.
- Diferencie a estrutura de metadados das ações compostas daquela de uma ação JavaScript.
- Acompanhe um identificador de entrada ou saída desde uma chamada de workflow até a implementação.
- Escolha uma estrutura de diretórios e um layout de pacote adequados para uma ação local ou publicada.
:::

## Resumo

- `action.yml` é o contrato de metadados de uma ação personalizada, não uma definição de workflow.
- A declaração `runs` identifica o tipo de implementação e os arquivos de runtime necessários.
- Os IDs de entrada, os IDs de saída, o código de implementação e as referências do chamador devem estar de acordo.
- As ações compostas usam o contexto `inputs` e mapeiam as saídas compostas a partir das saídas de etapas.
- Empacote os arquivos indicados pelos metadados na referência exata da ação usada pelos chamadores.
- Mantenha os exemplos do README alinhados ao contrato legível por máquina.
