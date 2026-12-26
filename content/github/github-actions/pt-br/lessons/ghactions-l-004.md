---
id: ghactions-l-004
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-4
lang: pt-br
title: Comandos de workflow e escopo do ambiente
summary: Passe valores calculados com segurança entre etapas e jobs usando arquivos de ambiente, outputs e artefatos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.needs
  - if conditional
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions
  checked: '2026-12-13'
  expect:
  - GITHUB_ENV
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
Uma empresa de logística tem um workflow que cria uma imagem de contêiner e executa um teste de integração. O teste descobre a tag da imagem com base no commit atual, mas a etapa seguinte imprime um valor vazio. Uma segunda etapa do workflow precisa de um trecho de notas de versão gerado. O administrador precisa distinguir uma variável de shell local à etapa de um valor passado intencionalmente para trabalhos posteriores e decidir se o valor pertence a um único job ou a vários jobs.
:::

## O que você precisa saber

### Escopos de ambiente

O GitHub Actions oferece suporte a mapeamentos `env` de workflow, job e etapa. Uma variável no nível do workflow fica disponível em todo o workflow, uma variável no nível do job se aplica a esse job e uma variável no nível da etapa se aplica somente enquanto essa etapa é executada. Quando os nomes se sobrepõem, prevalece o escopo aplicável mais específico. Isso permite que um job substitua um valor padrão geral e que uma etapa restrinja ainda mais um valor.

O contexto `env` permite que expressões leiam variáveis personalizadas em campos de workflow compatíveis. Quando uma etapa é executada em um runner, o shell usa a sintaxe de ambiente da plataforma: `$NAME` no Bash e `$env:NAME` no PowerShell. Esses são ambientes de avaliação separados. Uma variável do runner não pode ser usada em um `if` no nível do job porque o runner ainda não foi iniciado quando o GitHub decide se deve despachar esse job. Use um contexto disponível para a condição, como `vars` ou um output do job, quando a orquestração precisar de um valor.

Nem todas as variáveis de ambiente padrão fornecidas pelo GitHub estão disponíveis por meio do contexto `env`, pois elas não são definidas pela chave `env` do workflow. O contexto `github` expõe metadados do evento e do repositório para uso em expressões. Em comandos de shell, muitas variáveis padrão estão disponíveis diretamente no ambiente do runner. Escolha a interface documentada para o campo que está sendo preenchido, em vez de presumir que contextos e variáveis de processo são intercambiáveis.

### Comandos de workflow e arquivos de ambiente

Os comandos de workflow permitem que uma ação em execução ou uma etapa de shell se comunique com o runner. O GitHub usa arquivos de ambiente para várias dessas operações. Gravar um nome e um valor no caminho indicado por `GITHUB_ENV` disponibiliza essa variável de ambiente para as etapas seguintes do mesmo job. A etapa que grava a entrada não recebe o novo valor por esse mecanismo; se precisar do valor imediatamente, deverá usar a variável atual do shell.

Uma etapa produtora típica em Bash pode acrescentar uma linha ao arquivo indicado por `GITHUB_ENV`, e uma etapa posterior lê o valor exportado. O caminho do arquivo é fornecido pelo runner. Não fixe um caminho temporário presumido do runner. Da mesma forma, use a sintaxe apropriada do PowerShell quando o workflow for executado no Windows. O mecanismo foi projetado para etapas posteriores do job, não como meio de transporte entre jobs.

Outputs têm outra finalidade. Uma etapa com um `id` pode definir um output, e um job pode expor um output derivado dessa etapa. Em seguida, um job posterior pode acessá-lo pelo contexto `needs`, desde que declare o produtor em `needs`. Outputs são adequados para valores pequenos, como uma tag de imagem calculada ou um destino de implantação. Para um arquivo, diretório ou relatório de teste grande, use artefatos. Esses mecanismos comunicam tipos de dados diferentes e não devem ser confundidos.

### O escopo também é um limite de segurança

Uma variável de ambiente não é automaticamente um segredo. Um valor colocado em um mapeamento simples `env` pode aparecer nos logs se um comando o imprimir. Armazene credenciais nos GitHub Secrets e exponha-as somente à etapa ou ao job que precisar delas. Evite passar um segredo por um output ou gravá-lo em um artefato. Restrinja o escopo de valores confidenciais de curta duração e evite comandos de depuração que exibam todo o ambiente.

Expressões e interpolação de shell também têm limites de confiança diferentes. Se uma entrada não confiável for inserida diretamente em um script `run`, ela poderá se tornar sintaxe de shell. Prefira passar valores por uma variável de ambiente e citá-los com segurança no script. Um comando de workflow que grava conteúdo dinâmico em um arquivo de ambiente também precisa considerar delimitadores e quebras de linha; um valor multilinha exige o formato de delimitador documentado e um delimitador que não possa ocorrer no valor.

## Como funciona na prática

O criador da imagem calcula uma tag com base no SHA do commit. Uma variável de shell fica disponível dentro da etapa atual, mas um processo de outra etapa não pode herdá-la apenas porque ambas estão no mesmo job. O criador grava o valor em `GITHUB_ENV`, e a etapa seguinte o recebe. Se um job posterior precisar da tag, defina um output de etapa e, em seguida, um output de job.

```yaml
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - name: Calculate image tag
        run: |
          image_tag="${GITHUB_SHA::12}"
          echo "IMAGE_TAG=$image_tag" >> "$GITHUB_ENV"

      - name: Run integration test
        env:
          REGISTRY: ghcr.io/example
        run: ./scripts/test-image.sh "$REGISTRY:$IMAGE_TAG"
```

Aqui, a tag fica disponível para a segunda etapa, não retroativamente para a primeira. `GITHUB_SHA` é uma variável fornecida pelo runner, e o script usa a sintaxe do Bash porque o exemplo é executado no Ubuntu. Se o workflow usar PowerShell, a sintaxe de ambiente será diferente. Restrinja os valores gerados aos consumidores que precisam deles, em vez de promover todo valor temporário ao escopo do workflow.

Para uso entre jobs, o projeto muda. A etapa produtora precisa de um `id`; ela grava um output usando o mecanismo documentado para outputs. O job associa esse output da etapa a um output nomeado do job. Um job dependente pode lê-lo com `needs.build.outputs.image_tag`. Essa é uma transferência de metadados. Se o consumidor precisar inspecionar o próprio arquivo de imagem, publique ou envie a imagem para um registro ou transfira o arquivo relevante como artefato.

Antes de mesclar, valide o caminho do valor de ponta a ponta. Identifique quem o cria, qual processo o possui, seu escopo e se é um valor escalar ou um arquivo. Em seguida, confira a sintaxe exata do shell do runner. Um echo bem-sucedido não prova que o job seguinte consegue acessar o valor, e um valor presente no contexto de expressões do Actions pode não ser uma variável de shell, a menos que seja mapeado explicitamente.

### Escolher um método de comunicação

| Necessidade | Mecanismo | Alcance |
|---|---|---|
| Configuração estática | Mapeamento `env` | Workflow, job ou etapa, conforme o posicionamento |
| Valor calculado para etapas posteriores | `GITHUB_ENV` | Etapas seguintes no mesmo job |
| Valor pequeno de um job para outro | Output de etapa associado a um output de job | Jobs dependentes por meio de `needs` |
| Arquivo ou diretório entre jobs | Envio e download de artefato | Jobs que o transferem explicitamente |

### Rastreie um valor do produtor ao consumidor

Quando um valor aparece vazio, identifique primeiro onde ele é criado e qual processo precisa dele. Uma variável Bash como `image_tag` pertence ao processo de shell que a calculou. Uma etapa posterior é outro processo, portanto a variável não é herdada automaticamente só porque as etapas estão no mesmo job. Gravar o valor no arquivo `GITHUB_ENV` fornecido pelo runner o disponibiliza para as etapas seguintes desse job. A etapa que grava o valor ainda pode usar a variável atual, mas não deve esperar que a entrada no arquivo de ambiente altere retroativamente o próprio ambiente.

Um job posterior é outro limite. Use uma saída de etapa identificada e mapeie-a como saída do job quando o consumidor precisar de um valor pequeno, como uma tag. Declare o produtor em `needs` no consumidor para explicitar a ordem e o acesso. Se o consumidor precisar dos bytes da imagem, de um relatório ou de outro arquivo, transfira o artefato ou use um registro de imagens. Uma saída escalar é metadado, não transporte de arquivos.

Mantenha a confiança e a sensibilidade do valor na mesma revisão. Uma tag derivada do commit é um dado; se o valor vier de um evento ou entrada de dispatch, passe-o por uma variável de ambiente mapeada e use aspas no código de shell em vez de interpolá-lo no texto do script. Não grave credenciais em `GITHUB_ENV`, saídas de job ou artefatos. Registre produtor, consumidor, escopo e tipo para que outra pessoa responsável pela manutenção possa diagnosticar um valor vazio sem despejar o ambiente do runner.

:::predict Evidência: a primeira etapa do Ubuntu calcula `image_tag` a partir de `GITHUB_SHA` e o acrescenta a `GITHUB_ENV`; uma etapa posterior no mesmo job o lê, mas um job separado também precisa da tag. Qual mecanismo de transporte é necessário em cada limite?
Resposta: `GITHUB_ENV` disponibiliza o valor para as etapas seguintes do mesmo job; para o job separado, exponha uma saída de etapa como saída do job e declare o produtor em `needs`.
:::

```oca-lab
{
  "id": "ghactions-l-004-value-scope",
  "type": "branch",
  "title": "Transferir com segurança uma tag de imagem calculada",
  "prompt": "Use as evidências sintéticas do produtor e do consumidor. Escolha um mecanismo compatível com o tipo e o escopo do valor.",
  "start": "steps",
  "nodes": {
    "steps": {
      "prompt": "Uma etapa Bash calcula `image_tag` e o grava em `GITHUB_ENV`; a etapa seguinte no mesmo job o vê. Um job separado também precisa da tag. Qual é o design correto entre jobs?",
      "choices": [
        {
          "label": "Mapeie uma saída de etapa identificada como saída do job e declare o produtor em `needs` no job consumidor.",
          "verdict": "best",
          "outcome": "O pequeno valor escalar cruza o limite do job como metadado declarado.",
          "explain": "`GITHUB_ENV` alcança etapas posteriores no mesmo job, não outro job.",
          "next": "type"
        },
        {
          "label": "Presuma que o ambiente do runner é compartilhado por todos os jobs do workflow.",
          "verdict": "avoid",
          "outcome": "O job separado não pode depender do processo do runner produtor.",
          "explain": "Os jobs usam contextos de execução separados nos runners."
        }
      ]
    },
    "type": {
      "prompt": "Agora outro consumidor precisa dos bytes do arquivo de imagem, não apenas da string da tag. Qual mecanismo deve transportar esse valor?",
      "choices": [
        {
          "label": "Coloque os bytes do arquivo em uma saída de job e trate-os como a tag.",
          "verdict": "avoid",
          "outcome": "Uma saída de metadados está sendo usada para o tipo de dado errado.",
          "explain": "Use artefatos ou um registro quando outro job precisar do conteúdo do arquivo."
        },
        {
          "label": "Publique ou transfira a imagem por meio de um registro ou mecanismo de artefatos e faça o consumidor recuperá-la explicitamente.",
          "verdict": "best",
          "outcome": "O conteúdo do arquivo é transferido por um mecanismo destinado a artefatos.",
          "explain": "Saídas de job servem para valores pequenos, não para transportar arquivos ou diretórios."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Esperar que uma atribuição de shell persista entre etapas.** Cada etapa é executada em seu próprio processo. Grave o valor em `GITHUB_ENV` para as etapas posteriores desse job.
- **Esperar que `GITHUB_ENV` atravesse os limites entre jobs.** Isso não acontece. Publique um output de job para um valor pequeno ou um artefato para arquivos.
- **Usar `$NAME` no PowerShell.** O PowerShell lê variáveis de ambiente com `$env:NAME`; use a sintaxe correspondente ao shell do runner.
- **Usar variáveis do runner em expressões de orquestração.** Uma condição de job é avaliada antes da inicialização do runner. Use um contexto compatível ou um output de job.
- **Tratar uma variável de ambiente simples como armazenamento protegido de segredos.** Use o contexto Secrets para credenciais e limite onde elas são expostas.
:::

:::exam-lens Foco do exame
- Compare os escopos de ambiente de workflow, job e etapa e sua precedência.
- Explique por que um valor gravado por meio de `GITHUB_ENV` aparece somente nas etapas seguintes desse job.
- Escolha outputs de etapa e de job para valores pequenos entre jobs.
- Diferencie outputs de artefatos quando os dados forem um arquivo.
- Reconheça o limite entre a avaliação de expressões do GitHub e a expansão do shell.
:::

## Resumo

- O escopo de `env` depende de onde o mapeamento aparece, e valores mais restritos têm precedência.
- Variáveis de shell do runner e contextos do Actions são avaliados em etapas diferentes.
- `GITHUB_ENV` passa valores às etapas seguintes de um job.
- Outputs transportam valores pequenos entre dependências de jobs declaradas; artefatos transportam arquivos.
- Credenciais devem ficar em secrets e ser expostas somente ao trabalho que precisa delas.
