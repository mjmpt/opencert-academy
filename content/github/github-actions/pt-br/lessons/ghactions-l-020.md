---
id: ghactions-l-020
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-1
lang: pt-br
title: Selecione um tipo de ação personalizada para o trabalho
summary: Compare ações JavaScript, de contêiner Docker e compostas pelas necessidades de runtime e empacotamento.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/custom-actions
  title: About custom actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Docker container, JavaScript, and composite actions
  - metadata file to define the inputs, outputs, and runs configuration
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - metadata file that uses YAML syntax
  - runs configuration for your action
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-composite-action
  title: Creating a composite action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - series of workflow job steps into a single action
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
Uma equipe de software tem três repositórios que repetem as mesmas verificações das notas de versão. Uma verificação precisa apenas de comandos do shell já presentes no executor. Uma segunda exige uma biblioteca específica do sistema, enquanto uma terceira chama APIs do GitHub e precisa ser executada em Linux, macOS e Windows. O engenheiro da plataforma deve escolher tipos de ação que empacotem cada requisito adequadamente, sem tratar cada etapa repetida como se fosse o mesmo problema de implementação.
:::

## O que você precisa saber

### Uma ação é uma tarefa reutilizável

Uma ação é uma tarefa individual que um fluxo de trabalho pode combinar com outras etapas para concluir um trabalho. Uma ação personalizada pode interagir com um repositório, usar APIs do GitHub ou chamar outra API disponível. Ela pode definir entradas, saídas e variáveis de ambiente. O arquivo de metadados da ação declara como o GitHub deve invocá-la, e seu nome de arquivo é `action.yml` ou `action.yaml`; o GitHub documenta `action.yml` como a grafia preferida.

Há três tipos de ação personalizada que você deve reconhecer: JavaScript, contêiner Docker e composta. Selecione conforme o limite de runtime necessário para o trabalho. Uma ação composta reúne várias etapas do fluxo de trabalho em uma única chamada de ação. JavaScript executa código diretamente no executor. Uma ação Docker empacota código com um ambiente de contêiner e é limitada a executores Linux. Essas distinções afetam a portabilidade, as dependências e a sobrecarga de execução.

### Ações compostas empacotam etapas

Uma ação composta é útil quando uma equipe quer empacotar várias etapas existentes do fluxo de trabalho, como configurar uma ferramenta local, executar uma verificação e escrever um resumo. Ela reduz a repetição de YAML, mantendo o trabalho como uma sequência de etapas executadas pelo executor. Ela não fornece uma imagem de sistema operacional separada. O executor ainda precisa ter as ferramentas exigidas por essas etapas, ou a ação precisa instalá-las.

Os metadados de uma ação composta usam `runs.using: composite`, com etapas individuais abaixo de `runs.steps`. As entradas podem ser lidas por meio do contexto `inputs` na ação composta. Não presuma que uma ação composta recebe automaticamente a mesma convenção de variável de ambiente `INPUT_<NAME>` que ações JavaScript ou Docker. A referência de metadados destaca essa distinção.

### Ações JavaScript são executadas no executor

Ações JavaScript separam o código da ação do ambiente do fluxo de trabalho e são executadas diretamente no executor. O GitHub as documenta como mais rápidas que ações de contêiner Docker porque evitam a latência de criação e recuperação de contêineres. Para garantir compatibilidade com executores hospedados pelo GitHub em Ubuntu, Windows e macOS, o JavaScript empacotado deve ser puro e não deve depender da presença de binários adicionais.

Os metadados `runs` especificam um runtime Node e o ponto de entrada empacotado, por exemplo, `using: node24` e `main: dist/index.js` no tutorial atual. Adapte o runtime e o empacotamento ao ambiente compatível com a ação. Se a tarefa depender de um programa nativo que talvez não esteja instalado em todas as imagens de destino, escolher o tipo JavaScript não fará essa dependência aparecer.

### Ações Docker empacotam um ambiente

Uma ação de contêiner Docker é adequada quando a tarefa precisa de um sistema operacional, dependências, ferramentas ou código controlados, empacotados em uma imagem. Isso pode tornar o ambiente de execução mais consistente para quem consome a ação. A contrapartida é a latência de criação e recuperação do contêiner, que torna ações Docker mais lentas que ações JavaScript na comparação da documentação.

Ações de contêiner Docker são executadas somente em executores Linux. Um executor auto-hospedado precisa usar Linux e ter o Docker instalado. Essa é uma restrição rígida da plataforma, não apenas uma preferência de desempenho. Um fluxo de trabalho com uma matriz que inclua Windows ou macOS não pode executar uma ação Docker em todas as variantes; a equipe precisa alterar a matriz, selecionar outro tipo ou dividir o trabalho específico de cada plataforma.

| Tipo de ação | Empacotamento e execução | Restrição de plataforma | Adequada para |
|---|---|---|---|
| Composta | Várias etapas do fluxo de trabalho são executadas no executor | Usa a plataforma e as ferramentas instaladas no executor | Reutilizar comandos existentes e etapas de configuração |
| JavaScript | JavaScript empacotado é executado diretamente no executor | JavaScript puro é compatível com Ubuntu, Windows e macOS hospedados | Lógica de API com poucas suposições sobre binários externos |
| Contêiner Docker | Código e dependências são executados em um contêiner | Executores Linux; executores auto-hospedados precisam do Docker | Um ambiente controlado de sistema operacional e dependências |

### Os metadados descrevem a interface

Os três tipos exigem metadados da ação em YAML. O arquivo dá nome à ação e a descreve. Entradas opcionais descrevem os valores que a ação espera em runtime. Saídas descrevem valores que um fluxo de trabalho pode consumir. A seção `runs` identifica o modelo de execução e o ponto de entrada ou as etapas. Muitas vezes, basta ler esses metadados para identificar o tipo da ação antes de examinar os arquivos de implementação.

Uma entrada marcada como `required: true` é um metadado para usuários e ferramentas, mas o GitHub não retorna automaticamente um erro simplesmente porque a entrada foi omitida. Talvez a implementação da ação precise validar a entrada. Isso é importante ao criar ações reutilizáveis seguras: defina metadados úteis, mas também gere um erro claro quando um valor obrigatório estiver ausente ou malformado.

## Como funciona na prática

A verificação das notas de versão consiste em três comandos que já funcionam nos executores hospedados da equipe. O engenheiro cria um diretório para a ação composta com um arquivo `action.yml` e coloca os comandos em `runs.steps`. Em seguida, o fluxo de trabalho que consome a ação chama a ação local por meio de `uses: ./.github/actions/release-check`. A interface pode aceitar uma entrada de diretório por meio do contexto `inputs`, enquanto as etapas individuais continuam sendo executadas no executor selecionado.

O anotador de APIs é implementado como uma ação JavaScript. Seus metadados declaram o runtime Node e um ponto de entrada `dist/index.js` empacotado. O processo de compilação precisa incluir as dependências na saída empacotada, se a ação precisar delas. Para oferecer suporte aos três sistemas operacionais hospedados, o código evita presumir que um comando externo não empacotado esteja instalado. Assim, uma matriz de testes pode exercitar a ação em Ubuntu, Windows e macOS.

O verificador de bibliotecas do sistema exige um pacote de distribuição Linux que não está disponível de forma consistente nas imagens dos executores. A equipe empacota a biblioteca e o verificador em uma ação Docker. Os metadados apontam para o Dockerfile, que instala a dependência e define o ponto de entrada. O fluxo de trabalho executa essa ação somente no trabalho Linux. A equipe aceita o tempo adicional de inicialização do contêiner em troca de um ambiente explícito.

Uma ação composta resumida ilustra a estrutura dos metadados:

```yaml
name: Release note check
description: Validate release notes with runner tools
runs:
  using: composite
  steps:
    - name: Check release notes
      shell: bash
      run: ./scripts/check-release-notes.sh
```

Antes de compartilhar a ação, o engenheiro revisa o limite entre quem a chama e sua implementação. As entradas devem ser documentadas, as saídas devem ter nomes estáveis e a ação não deve presumir acesso a segredos de que não precisa. Para uma ação composta, especifique um shell para cada etapa `run`. Para JavaScript ou Docker, verifique se os campos `runs` apontam para o arquivo empacotado ou a definição do contêiner presente no repositório.

A referência do fluxo de trabalho usa um caminho local quando a ação está no mesmo repositório ou uma referência de proprietário/repositório quando ela é publicada separadamente. Quem consome a ação deve saber se está invocando um conjunto de etapas do fluxo de trabalho ou código executado em um ambiente de runtime. Ao investigar uma execução com falha, inspecione primeiro o tipo da ação e os metadados e, depois, o ponto de entrada, o Dockerfile ou as etapas compostas pertinentes.

### Diagnóstico guiado: associar o pacote ao limite de runtime

As três verificações de release notes do cenário têm limites diferentes. Reutilizar comandos de shell existentes no runner selecionado é adequado para uma composite action; o chamador continua fornecendo o runner e a composite executa as etapas nele. Uma verificação de biblioteca de sistema que precisa de um ambiente Linux empacotado é adequada para uma action de contêiner Docker, mas ela não cobre variantes da matriz Windows ou macOS. Um anotador de API destinado aos três sistemas operacionais hospedados é adequado para uma action JavaScript quando o código empacotado não depende da presença de binários adicionais.

Não escolha JavaScript apenas porque é descrito como mais rápido. Se uma action depende de um programa nativo que não está instalado de forma consistente em todas as imagens de destino, selecionar JavaScript não instala esse programa. Da mesma forma, não escolha Docker para uma matriz multiplataforma quando a restrição de plataforma da lição limita actions Docker a runners Linux. Valide os metadados e o ponto de entrada real do pacote para o tipo escolhido.

:::predict Evidência: a equipe repete três etapas de shell que já funcionam nos runners, precisa de uma biblioteca de sistema disponível apenas em uma imagem Linux empacotada e tem um anotador de API que deve executar em Ubuntu, Windows e macOS sem pressupor binários extras. Que tipo de action atende a cada requisito?
Use uma composite action para as etapas repetidas do runner, uma action de contêiner Docker para a biblioteca de sistema no Linux e uma action JavaScript para o anotador de API multiplataforma. O chamador ainda seleciona o runner da composite; Docker não cobre as variantes Windows e macOS; JavaScript é adequado porque o anotador evita dependências de binários adicionais.
:::

```oca-lab
{
  "id": "gha-020-action-type-selection",
  "type": "branch",
  "title": "Escolha um tipo de action para cada necessidade de runtime",
  "prompt": "Evidências sintéticas da equipe: comandos de shell repetidos já funcionam em cada runner selecionado; outra verificação precisa de uma biblioteca de sistema empacotada em um ambiente Linux; um anotador de API deve executar em Ubuntu, Windows e macOS sem pressupor binários adicionais. Escolha um tipo para as etapas repetidas e depois para a lógica de API multiplataforma.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Qual tipo atende à sequência de shell repetida que deve executar no runner escolhido pelo chamador?",
      "choices": [
        {
          "label": "Uma action Docker, porque toda action reutilizável precisa de seu próprio ambiente.",
          "verdict": "avoid",
          "outcome": "Docker acrescenta um limite de contêiner e, nesta lição, fica restrito a runners Linux.",
          "explain": "Não acrescente uma imagem de sistema operacional quando as ferramentas existentes no runner já atendem à necessidade."
        },
        {
          "label": "Uma composite action que agrupa as etapas existentes do workflow.",
          "verdict": "best",
          "outcome": "A composite agrupa as etapas enquanto o job externo continua selecionando o runner.",
          "explain": "Use uma composite quando a unidade reutilizável for uma sequência de etapas do runner.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Qual tipo atende ao anotador de API em Ubuntu, Windows e macOS sem pressupor binários adicionais?",
      "choices": [
        {
          "label": "Uma action JavaScript com código JavaScript empacotado.",
          "verdict": "best",
          "outcome": "As restrições fornecidas correspondem ao uso multiplataforma documentado para JavaScript.",
          "explain": "Confirme que o pacote de runtime contém o que a action importa."
        },
        {
          "label": "Uma action de contêiner Docker em cada variante da matriz.",
          "verdict": "avoid",
          "outcome": "Actions Docker executam somente em runners Linux e não atendem às variantes Windows e macOS.",
          "explain": "Respeite a restrição de plataforma ao escolher o tipo de action."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Escolher Docker para um trabalho multiplataforma.** Ações de contêiner Docker exigem executores Linux, portanto, limite-as ao Linux ou use outro design.
- **Presumir que uma ação composta fornece uma imagem.** Ela empacota etapas, que continuam dependendo das ferramentas do executor.
- **Depender de binários externos em JavaScript portátil.** Use JavaScript puro ou restrinja e provisione explicitamente o ambiente de runtime.
- **Tratar `required: true` como validação em runtime.** Verifique as entradas no código da ação e retorne um erro claro para valores inválidos.
- **Apontar os metadados para um ponto de entrada não empacotado.** Confirme se o arquivo principal declarado existe na ação empacotada.
:::

:::exam-lens Foco do exame
- Identifique ações JavaScript, de contêiner Docker e compostas pelos metadados `runs`.
- Escolha ações compostas para agrupar etapas do fluxo de trabalho executadas no executor host.
- Escolha JavaScript para código empacotado que deve ser executado diretamente nas plataformas hospedadas compatíveis.
- Considere a restrição de Linux ao selecionar ações de contêiner Docker.
- Explique como o YAML de metadados define entradas, saídas e configurações de execução.
:::

## Resumo

- Ações personalizadas tornam uma tarefa reutilizável e declaram sua interface por meio de um arquivo YAML de metadados da ação.
- Ações compostas combinam etapas, mas não empacotam um ambiente de sistema operacional separado.
- Ações JavaScript são executadas diretamente no executor e devem evitar suposições sobre binários incompatíveis para garantir a portabilidade.
- Ações Docker empacotam dependências, mas exigem executores Linux e acrescentam sobrecarga de inicialização do contêiner.
- Selecione o tipo de ação de acordo com as dependências, as plataformas de destino e o limite de runtime necessário.
