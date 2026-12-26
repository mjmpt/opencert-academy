---
id: ghactions-l-011
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-11
lang: pt-br
title: Mover resultados de compilação com segurança entre jobs do workflow
summary: Escolha outputs para valores pequenos e artifacts para arquivos, depois consuma cada um pela fronteira correta de job ou etapa.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/store-and-share-data
  title: Store and share data with workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use artifacts to share data between jobs in a workflow
  - Passing data between jobs in a workflow
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - output values used by other actions
  - GITHUB_OUTPUT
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
Uma empresa de software compila uma ferramenta de linha de comando em cada pull request. O job de teste calcula um rótulo de versão e produz um pacote, enquanto um job de publicação posterior precisa de ambos. O workflow atual tenta ler um arquivo diretamente do runner anterior e falha porque cada job recebe um ambiente de runner separado.
:::

## O que você precisa saber

### Três fronteiras diferentes

Uma etapa é executada dentro de um job em um runner. O processo dela pode criar arquivos que etapas posteriores do mesmo job conseguem ver. Uma etapa posterior também pode receber um output nomeado pequeno de uma etapa anterior, desde que a etapa produtora grave esse valor no arquivo fornecido pelo runner `GITHUB_OUTPUT` e o workflow o mapeie para um output da etapa. As etapas não compartilham variáveis de shell automaticamente. Um novo processo de shell não herda variáveis que existiam apenas em um processo anterior.

Os jobs são fronteiras mais fortes. O GitHub agenda jobs de forma independente, muitas vezes em máquinas diferentes. Um arquivo no workspace de um job não fica automaticamente disponível em outro job. Para uma string pequena, declare um output de etapa e exponha-o como um output de job. Um job dependente pode então lê-lo pelo contexto `needs`. Para arquivos como pacotes compilados, relatórios de teste ou capturas de tela, carregue um artifact e baixe-o no job consumidor. O artifact fica armazenado para a execução do workflow e pode ser recuperado por outro job.

Esses mecanismos atendem a formatos de dados diferentes. Outputs são convenientes para metadados curtos: uma versão, uma decisão booleana ou o nome de uma imagem gerada. Artifacts armazenam conteúdo de arquivos e árvores de diretórios. Não tente transferir um pacote grande por meio de uma string de output. Não espere que o download de um artifact crie um valor nomeado de expressão sem uma etapa explícita que leia o arquivo e defina um output.

### Output de etapa e output de job

Dentro de uma etapa, acrescente uma linha `name=value` ao arquivo indicado por `GITHUB_OUTPUT`. O runner lê esse arquivo depois da etapa e expõe o valor no contexto `outputs` da etapa quando ela tem um `id`. Uma etapa posterior no mesmo job pode referenciá-lo como `steps.<id>.outputs.<name>`. Para cruzar a fronteira de um job, o job produtor precisa mapear um output de etapa em `jobs.<job_id>.outputs`. Um job consumidor precisa depender desse produtor com `needs` e, em seguida, usar `needs.<job_id>.outputs.<name>`.

A dependência do job faz duas coisas: ordena os jobs e disponibiliza ao consumidor os outputs declarados pelo produtor. Ela não copia arquivos. Um output é um valor de string. Trate-o como dado, não como código de shell. Se um valor for inserido em um comando de shell, coloque-o entre aspas e valide-o para esse uso. Nunca coloque credenciais ou outros valores sensíveis em um output de job apenas porque a sintaxe permite. Outputs podem aparecer nos metadados do workflow e nos logs.

### Artifacts e retenção

Artifacts são arquivos carregados associados a uma execução de workflow. Um job posterior pode baixá-los, inclusive após mudar de máquina de runner. Use nomes descritivos para os artifacts quando uma execução contiver vários arquivos. Use caminhos explícitos para que a etapa de upload não capture acidentalmente conteúdo não relacionado do workspace. Baixe em um diretório conhecido e inspecione a estrutura resultante antes de usar os arquivos. Um glob ou diretório pode preservar uma estrutura importante para um comando de empacotamento.

Artifacts são úteis para passar um produto de compilação a um job de implantação, reter saídas de diagnóstico e compartilhar relatórios de teste. Eles não substituem um cache. Um artifact é uma saída do workflow que um job ou pessoa posterior pode consumir. Um cache acelera o trabalho ao reutilizar dados entre execuções quando uma chave corresponde. Se a compilação tiver de publicar exatamente o que os testes validaram, carregue o pacote testado como artifact e implante esse artifact. Uma nova compilação independente no job de publicação pode produzir um arquivo diferente.

A retenção de artifacts pode ser definida durante o upload e também está sujeita às configurações de retenção do repositório ou da organização. Escolha uma duração que corresponda à necessidade operacional e à política. Resultados de teste de curta duração podem não precisar da mesma retenção que um pacote de lançamento. Não presuma que um artifact de workflow seja um sistema de arquivamento ou que persista para sempre. Um asset de lançamento ou um repositório externo de pacotes pode ser um local de distribuição de longo prazo mais apropriado.

### Arquivos de ambiente

O GitHub fornece caminhos de arquivos do runner, como `GITHUB_OUTPUT` para os outputs de uma etapa e `GITHUB_ENV` para variáveis de ambiente usadas por etapas posteriores. Gravar um valor em `GITHUB_ENV` não altera o ambiente do processo atual. Isso atualiza o ambiente para etapas posteriores nesse job. Nenhum desses arquivos cria, por si só, um estado compartilhado entre jobs. Para comunicação entre jobs, mapeie um output ou transfira um artifact.

Para valores multilinha, o formato de arquivo de ambiente aceita uma forma com delimitador. O delimitador não pode aparecer sozinho em uma linha do valor. Para dados arbitrários, gravar um arquivo e carregá-lo é mais seguro do que criar um output multilinha frágil. Um valor de um pull request não confiável não deve ser tratado como comando nem interpolado diretamente em um script.

## Como funciona na prática

Um workflow de lançamento pode calcular uma versão em um job de preparação e, em seguida, compilar um pacote e enviar tanto o pacote quanto a versão a um job de publicação. Este exemplo compacto mostra o mapeamento de output e a transferência de artifact. As referências a actions em produção devem seguir a política de fixação de versões do repositório.

```yaml
jobs:
  prepare:
    runs-on: ubuntu-latest
    outputs:
      release_label: ${{ steps.label.outputs.release_label }}
    steps:
      - id: label
        run: echo "release_label=2.4.0" >> "$GITHUB_OUTPUT"

  build:
    needs: prepare
    runs-on: ubuntu-latest
    steps:
      - run: mkdir -p dist && printf 'package data\n' > dist/tool.txt
      - uses: actions/upload-artifact@v4
        with:
          name: cli-package
          path: dist/tool.txt

  publish:
    needs: [prepare, build]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: cli-package
          path: dist
      - name: Show inputs
        run: printf 'Publishing %s from %s\n' '${{ needs.prepare.outputs.release_label }}' 'dist/tool.txt'
```

O job de preparação declara um output e mapeia para ele o output nomeado da etapa. O job de compilação carrega um arquivo; ele não precisa ser o mesmo job que calcula o rótulo. O job de publicação aguarda os dois jobs. Ele recupera o artifact pelo nome e lê o rótulo de `needs.prepare.outputs`. Isso deixa explícitos o grafo de dependências e a transferência de dados. Em um lançamento real, verifique o artifact e o rótulo de acordo com a política de lançamento antes de publicar.

Para dados que devem permanecer dentro de um job, um output costuma ser mais simples do que criar e carregar um artifact. Por exemplo, uma etapa de teste pode calcular uma string booleana, e uma etapa posterior pode executar condicionalmente o upload de um relatório. A etapa produtora precisa de um `id` para que a etapa posterior possa acessar seu output. Se o valor for gerado a partir de uma entrada controlada pelo usuário, valide-o antes de usá-lo como caminho, opção ou argumento de comando.

| Requisito | Mecanismo | Escopo e conteúdo típico |
|---|---|---|
| Passar uma string de versão entre jobs | Output de job | Metadados pequenos expostos por meio de `needs` |
| Passar um arquivo compactado compilado para implantação | Artifact | Arquivos associados à execução do workflow |
| Disponibilizar uma variável para etapas posteriores | `GITHUB_ENV` | Ambiente local do job para etapas posteriores |
| Reutilizar dependências entre execuções separadas | Cache | Dados de desempenho selecionados por uma chave de cache |

:::predict Evidência: a etapa `label` grava `release_label=2.4.0` em `GITHUB_OUTPUT`, o job `prepare` mapeia `steps.label.outputs.release_label` e `publish` declara `needs: [prepare, build]`. O que transporta o rótulo e o que transporta o arquivo de pacote?
Resposta: a saída de job declarada transporta o rótulo pequeno por `needs.prepare.outputs.release_label`. O artefato enviado transporta o arquivo do pacote e precisa ser baixado pelo job consumidor.
:::

```oca-lab
{
  "id": "ghactions-l-011-boundary-transfer",
  "type": "branch",
  "title": "Escolha a transferência adequada para cada limite do workflow",
  "prompt": "Uma pipeline de build sintética precisa entregar um rótulo e um pacote testado a um job posterior. Associe cada tipo de dado a um mecanismo explícito.",
  "trademark": "Exercício de aprendizado ilustrativo do GitHub Actions com evidências sintéticas da equipe.",
  "start": "label",
  "nodes": {
    "label": {
      "prompt": "A etapa `prepare` tem `id: label` e grava `release_label=2.4.0` em `GITHUB_OUTPUT`. O job `publish` precisa dessa string. O que o workflow deve declarar?",
      "choices": [
        {
          "label": "Ler `steps.label.outputs.release_label` diretamente no job publish.",
          "verdict": "avoid",
          "outcome": "O consumidor referencia um contexto de etapa pertencente a outro job.",
          "explain": "O acesso entre jobs usa uma saída de job mapeada por meio do contexto `needs`."
        },
        {
          "label": "Mapear a saída da etapa como saída do job `prepare` e listar `prepare` em `needs` no consumidor.",
          "verdict": "best",
          "outcome": "O valor curto é exposto explicitamente através do limite entre jobs.",
          "explain": "Uma saída de etapa permanece no escopo do próprio job até que o job produtor a mapeie para um consumidor dependente.",
          "next": "package"
        }
      ]
    },
    "package": {
      "prompt": "O job build também produz `dist/cli.tar.gz`, que o job publish precisa implantar. Qual transferência corresponde ao conteúdo do arquivo?",
      "choices": [
        {
          "label": "Envie o pacote selecionado como artefato e depois baixe esse artefato nomeado no job publish.",
          "verdict": "best",
          "outcome": "O arquivo exato produzido naquela execução é transferido ao consumidor.",
          "explain": "Artefatos transportam arquivos entre jobs; saídas de job transportam valores de string pequenos."
        },
        {
          "label": "Gravar os bytes do arquivo como saída de job e interpolá-los no comando de publicação.",
          "verdict": "avoid",
          "outcome": "Um arquivo é forçado para um canal de metadados que não foi projetado para transportar seu conteúdo.",
          "explain": "Use um artefato para o pacote e reserve as saídas para valores como um rótulo de versão."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Presumir que o próximo job herda o workspace.** Os jobs podem ser executados em máquinas separadas. Carregue e baixe arquivos ao cruzar essa fronteira.
- **Gravar em `GITHUB_OUTPUT` sem um ID de etapa.** O runner registra os valores de output, mas o workflow não tem um nome de etapa conveniente para referenciá-los.
- **Declarar um output de etapa, mas não um output de job.** Um job posterior não pode usar o contexto de etapa de outro job. Mapeie-o no job produtor e declare a dependência.
- **Usar um output para um arquivo binário.** Outputs carregam strings. Carregue o pacote como artifact e passe apenas seu nome ou metadados relacionados como output.
- **Tratar `GITHUB_ENV` como armazenamento entre jobs.** Ele afeta etapas posteriores no próprio job. Um job dependente precisa de uma transferência explícita por output ou artifact.
- **Carregar um diretório amplo sem verificar seu conteúdo.** Diretórios de compilação podem conter arquivos temporários ou sensíveis. Selecione os caminhos pretendidos e defina a retenção deliberadamente.
:::

:::exam-lens Foco no exame
- Escolha um output de job para um valor pequeno necessário a outro job dependente.
- Escolha um artifact quando um workflow precisar transferir um ou mais arquivos entre jobs.
- Acompanhe o output da etapa produtora pelo mapeamento do output de job até `needs`.
- Diferencie o comportamento de arquivos de ambiente do armazenamento de artifacts e do cache.
:::

## Resumo

- As etapas compartilham um runner de job, mas jobs separados devem ser tratados como workspaces distintos.
- `GITHUB_OUTPUT` registra um output de etapa, e outputs de job expõem valores selecionados a jobs dependentes.
- Artifacts transportam arquivos entre jobs e permanecem associados a uma execução de workflow durante o período de retenção configurado.
- `GITHUB_ENV` atualiza etapas posteriores no mesmo job, não outros jobs.
- Deixe explícitos os caminhos de transferência, nomes de artifacts, sensibilidade dos dados e retenção.
