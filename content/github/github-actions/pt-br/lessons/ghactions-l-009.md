---
id: ghactions-l-009
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-9
lang: pt-br
title: Editando fluxos de trabalho com ferramentas cientes do esquema
summary: Use o preenchimento automático do editor e a validação de YAML para detectar erros na estrutura do fluxo de trabalho antes de enviar
  as alterações.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow
  expect:
  - workflow editor
  - GitHub Marketplace sidebar
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  expect:
  - workflow syntax
  - A workflow is a configurable automated process made up of one or more jobs
  checked: '2026-12-13'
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
Uma empresa de software médico transferiu seu fluxo de trabalho de lançamento para `.github/workflows/release.yml`. Um desenvolvedor adiciona uma etapa de implantação, mas uma chave escrita incorretamente e um bloco `with` aninhado de forma errada fazem com que a configuração pretendida seja ignorada ou rejeitada. O engenheiro de plataforma precisa de um processo de revisão que detecte erros de estrutura antes da execução de um lançamento e ainda verifique o comportamento no GitHub.
:::

## O que você precisa saber

### Os arquivos de fluxo de trabalho têm uma estrutura definida

O GitHub Actions lê arquivos de fluxo de trabalho YAML em `.github/workflows`. A sintaxe do fluxo de trabalho define as chaves de nível superior aceitas, as definições de eventos, os trabalhos, os executores, as etapas, as condições, as permissões e as entradas das ações. A análise de YAML apenas comprova que a indentação e a sintaxe dos valores escalares formam um documento YAML. Ela não comprova que `on` seja um gatilho compatível, que `runs-on` pertença a um trabalho ou que uma ação aceite determinada entrada.

Considere a validação como um processo em camadas. Um analisador de YAML detecta YAML malformado. Um editor ciente do esquema pode oferecer preenchimento automático e sinalizar chaves que não correspondem ao esquema do fluxo de trabalho. O editor de fluxos de trabalho do GitHub oferece recursos convenientes que consideram o produto, incluindo a descoberta de ações na barra lateral do Marketplace. Em seguida, o GitHub valida o fluxo de trabalho ao processar o repositório. Uma verificação bem-sucedida no editor é um retorno útil, não uma prova de que o trabalho será executado com êxito usando permissões, segredos, software do executor ou dados do evento reais.

### Use as sugestões do editor como orientação, não como autoridade

Na interface web do GitHub, abrir um arquivo de fluxo de trabalho para edição disponibiliza recursos de edição de fluxos de trabalho. A barra lateral do Marketplace permite que o autor pesquise ações e consulte a sintaxe de instalação. A listagem da ação e seus metadados descrevem entradas e saídas. Uma etapa de ação sugerida é um ponto de partida: verifique o repositório, o mantenedor, a referência da versão, as permissões e as entradas necessárias antes de adotá-la.

Um editor local pode oferecer suporte à linguagem YAML e preenchimento automático do esquema de fluxos de trabalho quando configurado para GitHub Actions. O esquema ajuda a identificar erros estruturais comuns e sugere chaves válidas. O preenchimento automático pode depender do contexto. Por exemplo, `permissions` no escopo do fluxo de trabalho tem um alcance diferente das permissões definidas para um único trabalho. Uma dica de ferramenta pode descrever a estrutura de uma entrada, mas não pode comprovar que a ação é confiável ou que a versão selecionada é segura.

### Separe a validade da sintaxe da correção operacional

Um fluxo de trabalho pode ser válido e ainda assim não atender ao tíquete. `pull_request` pode ser executado para um conjunto de alterações diferente de `push`. Uma etapa pode usar uma ação válida, mas solicitar uma permissão desnecessária para o token. Uma expressão pode fazer referência a um contexto que não está disponível para aquele evento. Um trabalho pode ser aprovado em um executor hospedado, mas falhar em um executor autohospedado com software diferente. Após a validação estrutural, revise o evento pretendido, a identidade de execução, as permissões, o executor, as referências das ações e o fluxo de dados.

Use os logs de execução para esclarecer comportamentos que as sugestões estáticas não conseguem determinar. Confirme qual arquivo de fluxo de trabalho foi executado, qual evento o acionou, quais trabalhos foram ignorados e qual etapa falhou. Em caso de erro de sintaxe, volte à anotação no arquivo ou à mensagem de validação e compare a estrutura de aninhamento afetada com a referência de sintaxe do fluxo de trabalho. Não corrija um fluxo de trabalho válido adicionando chaves de um documento YAML não relacionado ou de um arquivo de metadados de ação.

### Comparação entre fontes de validação

| Ferramenta ou fonte | Retorno útil | O que não pode comprovar por si só |
|---|---|---|
| Analisador de YAML | Gramática YAML e indentação | Chaves específicas do GitHub ou comportamento em tempo de execução |
| Editor ciente do esquema | Chaves e preenchimento automático adequados à estrutura do fluxo de trabalho | Confiabilidade da ação, disponibilidade de segredos ou sucesso em tempo de execução |
| Editor de fluxos de trabalho do GitHub | Edição do repositório e descoberta no Marketplace | Que as ações sugeridas atendam à política de segurança local |
| Execução do GitHub | Evento, executor, permissões e resultados das etapas reais | Que o fluxo de trabalho esteja bem projetado para eventos futuros |

## Como funciona na prática

Um engenheiro de lançamentos começa com um fluxo de trabalho pequeno e valida a estrutura de aninhamento antes de confirmar as alterações. `permissions` é limitado intencionalmente ao trabalho que publica um pacote. O editor pode sugerir chaves depois que o autor digita `jobs`, `steps` ou `uses`; a página oficial de sintaxe continua sendo a fonte do comportamento exato.

```yaml
name: Package
on:
  workflow_dispatch:
jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - name: Check out source
        uses: actions/checkout@v6
      - name: Build package
        run: ./scripts/build.sh
```

O autor verifica se cada etapa está dentro do trabalho, se o executor está atribuído ao trabalho e se o gatilho é intencional. No editor do GitHub, é possível procurar uma ação e consultar sua sintaxe de instalação. Ao selecionar uma ação, o autor verifica as entradas `with` aceitas nos metadados ou na documentação, em vez de presumir que um item de preenchimento automático equivale a uma revisão de segurança.

Na revisão da solicitação de pull, a equipe verifica se `workflow_dispatch` é o gate de lançamento correto, se é necessária aprovação humana ou um ambiente protegido e se `contents: read` é suficiente para as etapas apresentadas. Após a mesclagem, o operador inicia uma execução controlada e verifica o resumo e os logs da execução. Uma anotação de validação vermelha aponta um problema no arquivo; uma etapa com falha aponta um comportamento em tempo de execução. Essa distinção evita que a equipe tente alterações aleatórias na indentação quando o problema real é uma permissão ausente ou um segredo indisponível.

Em caso de aviso do editor, primeiro identifique sua origem. Um diagnóstico de YAML diz respeito à estrutura YAML. Um diagnóstico de esquema diz respeito à estrutura de uma chave ou valor. Uma mensagem de validação do GitHub pode refletir as regras atuais do GitHub para fluxos de trabalho. Um linter pode impor convenções locais que vão além dos requisitos mínimos do GitHub. Registre no repositório quais verificações são obrigatórias para que os colaboradores não tratem uma extensão opcional de um editor como o único gate.

### Uma sequência prática de revisão

Para cada alteração, compare o retorno do editor com a localização no arquivo e o comportamento pretendido. Se um diagnóstico aparecer em um trabalho, verifique as chaves do trabalho e a indentação antes de alterar expressões. Se o editor oferecer um valor, confirme que ele é válido para aquela chave específica. Um rótulo de executor, um nome de evento, uma referência de ação e uma entrada de ação são tipos diferentes de valores, embora cada um apareça como um valor escalar YAML.

Mantenha a solicitação de pull pequena o suficiente para ser revisada. Uma alteração de fluxo de trabalho deve identificar seu evento, os trabalhos, as permissões e quaisquer ações introduzidas. Assim, os revisores podem comparar a estrutura do esquema com o efeito na segurança. Por exemplo, adicionar uma ação de implantação pode exigir um ambiente e uma permissão para o token, enquanto alterar um comando de teste pode não exigir nenhum dos dois. O editor não consegue determinar se essa permissão é adequada ao processo de implantação do repositório.

Quando o GitHub exibir uma anotação, registre o caminho do arquivo e a linha antes de editar. Verifique se houve desvio na indentação ao mover uma etapa ou um trabalho inteiro. Em seguida, inspecione as chaves adjacentes: o YAML pode ser analisado mesmo que um bloco esteja no lugar errado, interpretando-o como um mapeamento diferente do pretendido. Reabra o diff após a correção. A revisão final deve examinar a estrutura resultante, e não apenas confirmar que a mensagem de erro desapareceu.

Para manter a consistência da equipe, documente as verificações obrigatórias no guia de contribuição. Um repositório pode executar um linter ou validador de fluxos de trabalho na integração contínua, enquanto os autores usam o preenchimento automático do editor durante a elaboração. Essas verificações se complementam. O resultado da integração contínua fornece aos revisores evidências reproduzíveis da revisão enviada, e o editor encurta o ciclo de retorno enquanto o autor digita. Nenhuma delas elimina a necessidade de examinar os resultados reais da execução após uma alteração que afete o comportamento em tempo de execução.

:::predict Evidência: o parser YAML aceita um workflow, mas o editor sinaliza `with` na mesma indentação que `uses`; o histórico de execução não tem uma nova tentativa. Qual verificação deve orientar a primeira correção e que evidências seriam necessárias para diagnosticar o comportamento do runner?
Resposta: use o esquema do workflow ou a validação do GitHub para corrigir o aninhamento da entrada da action. Não há comportamento do runner a inspecionar até uma execução começar; depois disso, use o evento, o job e os logs das etapas para diagnosticar a execução.
:::

```oca-lab
{
  "id": "ghactions-l-009-editor-validation",
  "type": "branch",
  "title": "Separe a estrutura do workflow do comportamento da execução",
  "prompt": "Uma alteração sintética de release passa pela análise YAML, mas gera um diagnóstico no editor sobre a estrutura do workflow. Siga as evidências antes de alterar o workflow.",
  "trademark": "Exercício de aprendizado ilustrativo do GitHub Actions com evidências sintéticas da equipe.",
  "start": "diagnostic",
  "nodes": {
    "diagnostic": {
      "prompt": "O diagnóstico marca `with` ao lado de `uses`, em vez de aninhá-lo sob a etapa. Não há execução registrada para esta revisão. O que a pessoa revisora deve inspecionar primeiro?",
      "choices": [
        {
          "label": "Inspecione o esquema do workflow e o aninhamento ao redor da etapa da action; depois compare a estrutura corrigida com a referência de sintaxe.",
          "verdict": "best",
          "outcome": "A revisão corrige o erro de estrutura específico do produto antes de esperar por um log do runner.",
          "explain": "Analisar YAML não valida as chaves de workflow do GitHub nem sua posição.",
          "next": "run-evidence"
        },
        {
          "label": "Alterar o rótulo do runner porque não há uma execução registrada para o workflow.",
          "verdict": "avoid",
          "outcome": "A alteração visa à execução antes de haver evidências de que um job foi encaminhado.",
          "explain": "Uma execução ausente e uma etapa do runner com falha são estados diferentes; primeiro resolva o diagnóstico de validação do workflow."
        }
      ]
    },
    "run-evidence": {
      "prompt": "Depois de corrigir o aninhamento, o GitHub registra uma execução e a etapa de build falha com uma mensagem sobre ferramenta ausente. Que evidências agora respondem à questão operacional?",
      "choices": [
        {
          "label": "Use o evento da execução, o runner selecionado e o log da etapa com falha para comparar o requisito da ferramenta com o ambiente do runner.",
          "verdict": "best",
          "outcome": "A investigação passa da estrutura estática para o ambiente que realmente executou a etapa.",
          "explain": "Um log de execução pode mostrar qual etapa começou e o que o runner informou."
        },
        {
          "label": "Continue editando a indentação do YAML até a ferramenta aparecer no runner.",
          "verdict": "avoid",
          "outcome": "Uma alteração estrutural não comprova nem instala o software ausente no runner.",
          "explain": "Depois que a execução começar, use as evidências da execução para distinguir problemas de esquema de requisitos de runtime."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tratar uma análise de YAML aprovada como validação do fluxo de trabalho.** Verifique as chaves específicas do GitHub com um esquema de fluxo de trabalho ou a validação do GitHub.
- **Presumir que o preenchimento automático comprova a existência de uma entrada de ação.** Confirme os metadados da ação e a revisão fixada.
- **Copiar a sintaxe do Marketplace sem revisão.** Inspecione o repositório de origem e a política local antes de adicionar a etapa.
- **Confundir um aviso de esquema com uma falha em tempo de execução.** Use o log de execução para identificar se a execução foi iniciada.
- **Conceder permissões amplas a todo o fluxo de trabalho por causa de uma única etapa.** Quando possível, defina a permissão restrita no escopo do trabalho.
:::

:::exam-lens Foco do exame
- Diferencie a análise de YAML da validação ciente do fluxo de trabalho.
- Identifique como o editor de fluxos de trabalho do GitHub e a barra lateral do Marketplace ajudam a criar um fluxo de trabalho.
- Use metadados e referências de sintaxe para confirmar chaves sugeridas e entradas de ações.
- Reconheça que a validação estática não testa o comportamento do executor nem a disponibilidade de segredos.
:::

## Resumo

- Os arquivos de fluxo de trabalho do GitHub Actions usam um esquema YAML específico do produto.
- O preenchimento automático do editor ajuda com a estrutura, mas não avalia a confiabilidade nem os resultados em tempo de execução.
- Use os metadados das ações e as referências de sintaxe do fluxo de trabalho para verificar detalhes.
- Após a validação, confirme o comportamento real no resumo e nos logs da execução.
