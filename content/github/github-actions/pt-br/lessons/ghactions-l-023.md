---
id: ghactions-l-023
exam: github-actions
objective_ids:
- gha-actions-4
lang: pt-br
title: Comandos de workflow dentro de uma action
summary: Use a sintaxe de comandos de workflow e arquivos de ambiente para informar anotações, mascarar valores e transmitir outputs com segurança.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-workflows/workflow-commands-for-github-actions
  title: Workflow commands for GitHub Actions
  checked: '2026-12-13'
  expect:
  - add-mask
  - GITHUB_OUTPUT
- url: https://docs.github.com/en/actions/creating-actions/creating-a-composite-action
  title: Creating a composite action
  checked: '2026-12-13'
  expect:
  - GITHUB_OUTPUT
  - composite
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Uma equipe de plataforma mantém uma action composta que valida metadados de implantação. Um identificador de release malformado deve gerar uma anotação útil na execução de quem chama a action, enquanto um digest gerado deve estar disponível para uma etapa posterior. A action também lida com um valor de curta duração que não deve aparecer nos logs. A equipe precisa usar a interface de comandos do runner sem confundir texto de log, outputs de etapa e configurações persistentes de ambiente.
:::

## O que você precisa saber

### Comandos são um protocolo do runner

Os comandos de workflow do GitHub Actions permitem que uma etapa em execução se comunique com o runner. Muitos comandos são escritos na saída padrão em um formato definido, como `::warning::message`. O runner interpreta essa sintaxe ao processar a saída da etapa. Uma linha normal que não corresponde a um comando de workflow permanece como texto comum de log. Isso significa que as strings de comando são entradas operacionais para o runner, não formatação decorativa.

Um comando pode criar uma anotação de aviso ou erro, agrupar linhas de log relacionadas, adicionar um valor à lista de mascaramento ou alterar o estado do runner para etapas posteriores. Uma anotação pode incluir metadados de arquivo e linha para que um mantenedor encontre o código-fonte relevante. Não envie texto não confiável diretamente para a estrutura do comando. Quebras de linha ou delimitadores de comando em um valor podem alterar a forma como o runner o interpreta. Valide o valor, codifique-o ou escape-o conforme a documentação e mantenha os campos de controle do comando separados do conteúdo fornecido pelo usuário.

### Comandos na saída padrão e arquivos de ambiente

Os comandos de workflow escritos em stdout são convenientes para informar algo imediatamente. Os arquivos de ambiente oferecem uma interface mais clara para valores que persistem além do processo atual. O runner disponibiliza caminhos como `GITHUB_OUTPUT` e `GITHUB_ENV` para uma etapa. Escrever um nome e um valor no arquivo de output disponibiliza um output da etapa para expressões de workflow. Escrever um nome e um valor no arquivo de ambiente o disponibiliza como variável de ambiente para as etapas seguintes do job. O processo atual não recebe retroativamente uma variável de ambiente recém-escrita.

Esses mecanismos têm escopos diferentes. Um output de etapa é acessado pelo identificador da etapa e pode ser consumido por etapas ou jobs posteriores quando o workflow faz esse mapeamento explicitamente. Uma variável de ambiente é um estado compartilhado pelas etapas posteriores do mesmo job. Prefira um output quando o valor for um resultado que deve ficar visível no grafo do workflow. Prefira um arquivo de ambiente para configurações locais do job necessárias aos comandos seguintes. Nenhum dos mecanismos transfere dados automaticamente para outro job.

### O mascaramento controla os logs

O comando `add-mask` solicita que o runner oculte um valor quando ele aparecer em saídas de log posteriores. Ele não criptografa o valor, não restringe quais processos podem lê-lo nem o remove de arquivos e artefatos. Registre um valor sensível antes que qualquer comando possa imprimi-lo. Evite imprimir segredos e use o mecanismo de segredos do repositório ou do ambiente para credenciais. O mascaramento protege contra a divulgação acidental em logs, mas não substitui o controle de acesso.

Os valores de comandos de workflow também exigem cuidado quando podem conter quebras de linha. O GitHub documenta formatos baseados em delimitadores para valores multilinha em arquivos de ambiente. O delimitador não pode aparecer sozinho no valor. Para dados arbitrários, use um arquivo ou outra codificação em vez de depender de um delimitador presumido. Mantenha arquivos gerados fora dos artefatos, a menos que devam ser retidos.

### Limites de uma action composta

Uma action composta executa sua própria sequência de etapas, mas essas etapas são executadas como parte do job de quem chama a action. A action pode definir outputs por meio dos metadados e do output de uma etapa. Em seguida, quem chama a action referencia o output da etapa da action usando o contexto normal `steps`. Esse caminho explícito torna o fluxo de dados fácil de revisar. Se uma action emitir um valor somente por meio de `GITHUB_ENV`, quem a chama poderá vê-lo nas etapas posteriores do job, mas a interface da action será menos evidente e mais difícil de reutilizar com segurança.

Uma action reutilizável deve documentar os outputs que fornece, o formato deles e se os valores podem conter dados sensíveis. Ela não deve transformar silenciosamente uma validação malsucedida em um output que pareça bem-sucedido. Use um status de saída diferente de zero para uma falha que deve interromper a action e uma anotação quando uma pessoa precisar de contexto. Esses sinais têm finalidades distintas: o status controla a execução, enquanto a anotação explica o problema.

## Como funciona na prática

Suponha que uma action composta receba um rótulo de release validado, calcule um digest e emita um aviso quando um changelog opcional estiver ausente. Os metadados declaram um output e o mapeiam para o output de uma etapa interna:

```yaml
name: Validate release metadata
description: Check release inputs and expose a digest
inputs:
  release-label:
    description: Validated release label
    required: true
outputs:
  digest:
    description: SHA-256 digest for the validated metadata
    value: ${{ steps.check.outputs.digest }}
runs:
  using: composite
  steps:
    - id: check
      shell: bash
      env:
        RELEASE_LABEL: ${{ inputs.release-label }}
      run: |
        if [[ ! "$RELEASE_LABEL" =~ ^[A-Za-z0-9._-]+$ ]]; then
          echo "::error title=Invalid release label::Use letters, digits, dot, underscore, or hyphen."
          exit 1
        fi
        digest="$(printf '%s' "$RELEASE_LABEL" | sha256sum | cut -d' ' -f1)"
        printf 'digest=%s\n' "$digest" >> "$GITHUB_OUTPUT"
        echo "::notice title=Metadata checked::Release label passed validation."
```

Quem chama a action a usa como uma etapa normal e pode ler o output declarado:

```yaml
- id: metadata
  uses: ./.github/actions/validate-release
  with:
    release-label: ${{ github.ref_name }}
- name: Record digest
  run: printf 'Validated digest: %s\n' "$DIGEST"
  env:
    DIGEST: ${{ steps.metadata.outputs.digest }}
```

A entrada chega ao shell por meio de uma variável de ambiente, em vez de ser interpolada no código-fonte do shell. A validação restringe os caracteres aceitos antes de usar o rótulo. O valor do output é gerado por um comando de digest e, em seguida, acrescentado ao caminho de output fornecido pelo runner. Os metadados da action mapeiam o resultado da etapa interna para o output público da action. Quem chama a action pode usar esse valor em uma etapa posterior, mas um job separado precisaria de um mapeamento de output do job.

Se a action encontrar uma credencial, deve evitar incluí-la em uma anotação ou string de comando. Registrar uma máscara antes de qualquer diagnóstico possível pode reduzir a divulgação acidental, mas o melhor projeto mantém o valor completamente fora dos logs. Trate as mensagens de anotação como dados de execução visíveis ao usuário. Inclua contexto operacional suficiente para corrigir o problema sem expor tokens, URLs privadas ou cargas úteis.

Uma falha deve ser deliberada. No exemplo, uma entrada inválida emite uma anotação de erro e termina com status 1. O runner registra uma etapa com falha, e as etapas posteriores seguem suas regras condicionais normais. Uma anotação de aviso, por si só, não faz a execução falhar. Por outro lado, terminar com erro sem explicação pode deixar o mantenedor diante de uma falha sem contexto. Combine o sinal de controle adequado com um contexto de diagnóstico conciso.

### Escolher um método de comunicação

| Necessidade | Mecanismo | Escopo e cuidado |
|---|---|---|
| Explicar um problema recuperável | Anotação `::warning::` | Visível nos logs e nas anotações; sanitize o texto inserido |
| Interromper uma operação inválida | Saída do processo diferente de zero, opcionalmente `::error::` | Controla o resultado da etapa; a anotação de erro fornece contexto |
| Retornar um resultado de uma etapa | `GITHUB_OUTPUT` | Output explícito da etapa; mapeie-o para uso posterior em outro job |
| Configurar etapas posteriores neste job | `GITHUB_ENV` | Aplica-se às etapas seguintes, não ao processo atual |
| Reduzir a exposição acidental em logs | `::add-mask::` | Oculta nos logs, mas não protege arquivos ou processos |

:::predict Evidência: uma composite action precisa devolver um digest gerado a uma etapa posterior, sinalizar um rótulo de release malformado e lidar com um valor sensível de curta duração sem expô-lo nos logs. Quais mecanismos do runner têm o escopo correto?
Resposta: valide e rejeite o rótulo malformado, grave o digest em `GITHUB_OUTPUT` e mantenha o valor sensível fora dos logs; `add-mask` pode reduzir a divulgação acidental nos logs, mas não é controle de acesso.
:::

```oca-lab
{
  "id": "ghactions-l-023-workflow-command-safety",
  "type": "branch",
  "title": "Retorne resultados da action sem expor dados de controle",
  "prompt": "Use metadados de release sintéticos e evidências dos logs. Separe o status da action, o transporte da saída e o tratamento do segredo.",
  "start": "label",
  "nodes": {
    "label": {
      "prompt": "A action recebe `release-label` contendo uma quebra de linha seguida de texto parecido com um comando de workflow. O valor não é um rótulo de release válido. O que a action deve fazer?",
      "choices": [
        {
          "label": "Gravar o valor bruto na saída padrão dentro de uma anotação e continuar.",
          "verdict": "avoid",
          "outcome": "O valor pode afetar a interpretação de comandos pelo runner e a operação inválida continua.",
          "explain": "Validar e codificar o conteúdo do comando com segurança antes de enviá-lo ao runner."
        },
        {
          "label": "Validar o rótulo conforme o formato permitido, emitir uma anotação de erro concisa com texto seguro e encerrar com status diferente de zero antes de usar o valor.",
          "verdict": "best",
          "outcome": "A entrada inválida falha deliberadamente sem se tornar sintaxe de comando do runner.",
          "explain": "Texto não confiável não deve ser inserido diretamente em um comando de workflow.",
          "next": "digest"
        }
      ]
    },
    "digest": {
      "prompt": "Para um rótulo válido, uma etapa posterior do chamador precisa do digest gerado, e a action recebe uma credencial por pouco tempo. Qual tratamento é adequado?",
      "choices": [
        {
          "label": "Imprimir a credencial uma vez, registrar uma máscara depois e colocar o digest em `GITHUB_ENV` para qualquer job futuro.",
          "verdict": "avoid",
          "outcome": "A credencial talvez já tenha sido exposta e o arquivo de ambiente não transfere dados entre jobs.",
          "explain": "Registrar uma máscara depois não protege uma saída anterior; use saídas para resultados explícitos."
        },
        {
          "label": "Gravar o digest em `GITHUB_OUTPUT`, manter a credencial fora dos logs e usar `add-mask` apenas como proteção adicional contra divulgação acidental.",
          "verdict": "best",
          "outcome": "O resultado é uma saída explícita da action e a credencial não é registrada intencionalmente.",
          "explain": "A máscara oculta saídas posteriores nos logs, mas não protege arquivos ou processos."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tratar um aviso como uma falha.** Uma anotação comunica a gravidade a uma pessoa; use o status de saída do processo para fazer a etapa falhar.
- **Escrever em `GITHUB_ENV` e esperar que o shell atual mude.** O runner aplica a configuração às etapas posteriores. Defina uma variável do shell diretamente quando o mesmo processo precisar dela.
- **Presumir que um output passa automaticamente entre jobs.** Mapeie o output da etapa nos outputs do job e consuma-o por meio de `needs`.
- **Imprimir um segredo e depender do mascaramento.** Evite a divulgação desde a origem. O mascaramento é apenas uma proteção para logs e tem limitações de ordem e formato.
- **Inserir uma entrada no código-fonte do shell.** Passe valores por variáveis de ambiente, valide-os e coloque as expansões entre aspas.
- **Usar um delimitador multilinha fixo para conteúdo arbitrário.** O delimitador pode coincidir com os dados. Escolha um delimitador seguro ou use uma abordagem baseada em arquivo.
:::

:::exam-lens Foco do exame
- Diferencie comandos de workflow em stdout da comunicação por arquivos de ambiente.
- Explique o escopo dos outputs de etapa e das variáveis de ambiente.
- Escolha uma anotação e um status de saída que correspondam ao resultado operacional.
- Descreva o que o mascaramento faz e por que ele não substitui a proteção de segredos.
- Identifique construções inseguras de comandos que envolvam valores não confiáveis.
:::

## Resumo

- Os comandos de workflow são interpretados pelo runner enquanto ele processa a saída da etapa.
- `GITHUB_OUTPUT` expõe um resultado explícito da etapa; `GITHUB_ENV` configura as etapas posteriores.
- Os metadados de uma action composta podem publicar o output de uma etapa como uma interface estável para quem chama a action.
- As anotações explicam os resultados, enquanto o status de saída controla o sucesso ou a falha.
- O mascaramento reduz a exposição acidental em logs, mas não protege o valor subjacente.
