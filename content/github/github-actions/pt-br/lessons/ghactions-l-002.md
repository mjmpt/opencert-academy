---
exam: github-actions
lang: pt-br
id: ghactions-l-002
title: Passar entradas tipadas e segredos para fluxos de trabalho reutilizáveis
summary: Defina entradas de dispatch e contratos de fluxos de trabalho reutilizáveis que mantenham explícitas a configuração
  de lançamento e as credenciais.
---

## Cenário

Uma empresa de software tem seis repositórios de produtos que lançam o mesmo formato de pacote assinado. Cada repositório precisa de um fluxo de trabalho de lançamento manual, mas a equipe de segurança quer manter as etapas de assinatura em um fluxo de trabalho central. O fluxo chamador deve passar um canal de lançamento e uma credencial de assinatura sem copiar a implementação para cada repositório. Um lançamento com falha deve ser rastreável aos valores selecionados pelo chamador e ao contrato do fluxo de trabalho chamado.

## O que você precisa saber

### Entradas manuais são uma interface de usuário

Um fluxo de trabalho pode declarar entradas `workflow_dispatch` para que uma pessoa ou operador de automação as forneça em tempo de execução. A definição da entrada pode especificar uma descrição, se é obrigatória, um valor padrão e um tipo. Entradas do tipo choice restringem a interface de usuário aos valores listados. Booleanos e números expressam dados não textuais com mais precisão do que uma string sem validação. As entradas ajudam a explicar a operação pretendida, mas não comprovam que o chamador está autorizado a realizá-la.

Quando um fluxo de trabalho iniciado manualmente é executado, ele expõe as entradas pelo contexto `inputs`. Para manter a compatibilidade com versões anteriores, o contexto `github.event.inputs` também existe, mas os valores booleanos nesse contexto mais antigo são representados como strings. Prefira o contexto `inputs` quando o tipo declarado for relevante. Valide os valores no ponto em que afetam uma implantação, um caminho de arquivo ou um comando. Não insira diretamente uma entrada de texto livre na sintaxe do shell.

### Um fluxo de trabalho reutilizável tem um contrato

Um fluxo de trabalho reutilizável é um arquivo YAML de fluxo de trabalho que declara `workflow_call` em `on`. Ele fica diretamente em `.github/workflows`; subdiretórios não são compatíveis com arquivos de fluxo de trabalho reutilizáveis. O fluxo de trabalho chamado declara as entradas e os segredos que aceita. As entradas têm tipos e podem ser marcadas como obrigatórias. O chamador o invoca como um job com `uses`, em vez de chamá-lo como uma etapa.

O chamador passa a configuração comum por `with`. Ele passa segredos por `secrets`, seja nomeando cada segredo ou, em contextos de organização ou empresa compatíveis, usando `inherit`. A passagem por nome torna a interface explícita e ajuda um revisor a ver quais credenciais atravessam o limite entre fluxos de trabalho. Um segredo omitido pelo chamador pode ser resolvido como um valor vazio, portanto tanto a declaração de obrigatoriedade quanto a validação em tempo de execução são importantes. A declaração `required` verifica se um valor foi passado; ela não garante que o segredo armazenado esteja preenchido.

Um fluxo de trabalho reutilizável pode usar segredos de ambiente definindo um ambiente em um job do fluxo de trabalho chamado. O chamador não pode anexar a palavra-chave `environment` ao job que chama o fluxo de trabalho reutilizável. Isso importa quando um ambiente fornece um segredo com o mesmo nome de um segredo de organização ou repositório: o valor do ambiente tem precedência no job que seleciona esse ambiente. Mantenha visível no fluxo de trabalho chamado qual ambiente é responsável pelo segredo para que os revisores entendam quais regras de proteção se aplicam.

Os segredos só devem ser passados ao fluxo de trabalho que precisa deles. Evite `secrets: inherit` quando uma pequena interface nomeada for suficiente. A herança é conveniente para fluxos de trabalho rigorosamente controlados dentro de uma organização, mas torna menos óbvio no ponto de chamada quais credenciais estão disponíveis. Um fluxo de trabalho reutilizável reaproveita código, mas não cria automaticamente um limite de confiança. Qualquer pessoa autorizada a modificar o fluxo de trabalho chamado pode afetar como suas entradas e seus segredos são usados.

| Dados | Declarar no fluxo de trabalho chamado | Passar do chamador | Uso típico |
|---|---|---|---|
| Entrada de string | `type: string` | `with` | Canal de lançamento ou nome do artefato |
| Entrada booleana | `type: boolean` | `with` | Habilitar uma verificação opcional controlada |
| Entrada numérica | `type: number` | `with` | Contagem limitada de tentativas ou componente da versão |
| Segredo | Em `workflow_call.secrets` | `secrets` | Token de assinatura ou credencial de implantação |
| Segredo de ambiente | Selecionar ambiente no job chamado | Passar somente se o chamador for responsável pelo valor | Credencial regida pelas regras do ambiente |

### Mantenha os contratos estáveis

Trate a declaração do fluxo de trabalho reutilizável como uma API. Dê às entradas nomes que descrevam seu significado, documente os valores permitidos e evite usar uma entrada para comportamentos não relacionados. Alterações em entradas obrigatórias podem interromper todos os chamadores. Quando um contrato mudar, pesquise nos repositórios dependentes, atualize os chamadores de forma deliberada e considere um período de compatibilidade. Fixe um fluxo de trabalho reutilizável remoto em uma referência estável adequada ao seu processo de controle de alterações. Uma referência a uma ramificação que muda pode alterar o comportamento sem que o chamador seja editado.

Trate cada entrada declarada como parte de uma interface com versão. Dê a ela um nome claro, tipo, descrição, indicação de obrigatoriedade e um valor padrão conservador quando for seguro omiti-la. Entradas booleanas e do tipo choice reduzem a ambiguidade em comparação com uma string irrestrita, mas não substituem a validação no fluxo de trabalho que as consome. Um chamador pode passar um valor sintaticamente válido que ainda seja inseguro para o destino da implantação. As entradas de fluxos de trabalho reutilizáveis são declaradas em `workflow_call`; os chamadores as fornecem por `with`. Os segredos usam um mapeamento separado e só devem ser passados quando o fluxo de trabalho chamado precisar deles. Evite encaminhar todo o contexto de segredos sem revisar o contrato. Se uma alteração no fluxo de trabalho renomear uma entrada ou mudar seu significado, atualize todos os chamadores em conjunto ou introduza uma transição compatível. Durante a revisão, compare a declaração, os valores do chamador e as permissões do job que os recebe para manter a interface compreensível e limitada.

## Como funciona na prática

O fluxo de trabalho de lançamento aceita um canal restrito e chama um fluxo de trabalho central. O arquivo central declara a entrada e o segredo de que precisa. Em produção, o chamador deve passar um segredo armazenado no escopo adequado do repositório ou da organização, enquanto o job de implantação chamado seleciona o ambiente protegido.

```yaml
name: Release package
on:
  workflow_dispatch:
    inputs:
      channel:
        description: Release channel
        required: true
        type: choice
        options: [candidate, stable]
jobs:
  publish:
    uses: acme/automation/.github/workflows/publish.yml@v2
    with:
      channel: ${{ inputs.channel }}
    secrets:
      signing_key: ${{ secrets.PACKAGE_SIGNING_KEY }}
```

O fluxo de trabalho chamado poderia declarar:

```yaml
name: Publish package
on:
  workflow_call:
    inputs:
      channel:
        required: true
        type: string
    secrets:
      signing_key:
        required: true
jobs:
  sign:
    runs-on: ubuntu-latest
    environment: package-production
    steps:
      - name: Validate release channel
        env:
          CHANNEL: ${{ inputs.channel }}
        run: |
          case "$CHANNEL" in
            candidate|stable) ;;
            *) echo "Unsupported channel" >&2; exit 1 ;;
          esac
      - name: Sign release
        env:
          SIGNING_KEY: ${{ secrets.signing_key }}
        run: ./scripts/sign-and-publish.sh
```

O fluxo de trabalho chamado valida o canal novamente porque pode haver outros chamadores além deste ponto de entrada manual. O segredo chega à etapa de assinatura por meio de uma variável de ambiente, em vez de ser inserido em uma string de comando. O ambiente do job chamado aplica suas regras de proteção e seus valores com escopo de ambiente. Em um fluxo de integração real, o programa de assinatura deve evitar imprimir o segredo e consumi-lo por um mecanismo seguro compatível.

Antes de habilitar o fluxo de trabalho, revise o acesso aos dois repositórios e à referência remota. Confirme se o fluxo de trabalho reutilizável está disponível na versão selecionada e se o chamador tem permissão para usá-lo segundo a política da organização. Verifique se o segredo obrigatório existe no escopo pretendido. Execute um teste fora de produção com uma credencial inofensiva e inspecione os logs para identificar exposição acidental de valores. O exemplo mostra uma tag de versão por clareza; um controle mais rigoroso da cadeia de suprimentos pode fixar a referência em um SHA de commit completo.

Quando um chamador falhar, diagnostique seu contrato nesta ordem. Verifique se o arquivo chamado declara `workflow_call`, se `uses` aponta para o caminho e a referência corretos do repositório e se cada entrada obrigatória tem o tipo declarado. Em seguida, verifique se os segredos foram passados com os nomes esperados. Por fim, inspecione as permissões do job e a proteção do ambiente. Essa sequência separa problemas de sintaxe de valores ausentes e bloqueios de política.

## Armadilhas comuns

- **Chamar um fluxo de trabalho reutilizável como uma etapa.** Ele é invocado como um job com `uses` e aceita `with` e `secrets` no nível do job.
- **Passar todos os segredos por hábito.** Nomeie somente as credenciais exigidas pelo fluxo de trabalho, a menos que a herança seja justificada e controlada.
- **Supor que `required: true` garante um segredo não vazio.** Ele verifica a declaração no limite da chamada, não o valor no armazenamento de segredos.
- **Interpolar uma entrada de texto livre em uma linha do shell.** Valide os valores permitidos e passe os dados por variáveis de ambiente entre aspas.
- **Colocar o arquivo reutilizável em um diretório aninhado.** Armazene-o diretamente em `.github/workflows`.

## Foco no exame

- Identifique os lados de declaração e invocação de um fluxo de trabalho reutilizável.
- Associe os tipos de entrada e passe valores com `with`.
- Passe segredos de forma deliberada e explique o efeito dos segredos herdados.
- Reconheça que a proteção do ambiente pertence a um job do fluxo de trabalho chamado.
- Rastreie falhas até uma declaração ausente, incompatibilidade de tipos, segredo ausente ou regra de proteção.

## Resumo

- `workflow_dispatch` apresenta entradas fornecidas pelo operador para uma execução manual.
- Um fluxo de trabalho reutilizável declara `workflow_call` e é invocado como um job.
- Entradas e segredos têm contratos separados e são passados com palavras-chave diferentes.
- Declarações de segredos obrigatórios não comprovam que o valor armazenado esteja preenchido.
- Valide as entradas, minimize a exposição de credenciais e revise a confiabilidade da referência chamada.
