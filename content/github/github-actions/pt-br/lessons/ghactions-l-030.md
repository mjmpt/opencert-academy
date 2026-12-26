---
id: ghactions-l-030
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-5
lang: pt-br
title: Torne previsíveis as toolchains de runners hospedados
summary: Inspecione a imagem exata do runner usada, fixe as versões das ferramentas importantes, instale o software ausente durante a execução
  e reserve imagens personalizadas para runners maiores.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/runners/github-hosted-runners
  title: GitHub-hosted runners
  checked: '2026-12-13'
  expect:
  - The software tools included in our GitHub-owned images are updated weekly
  - Workflow logs include a link to the preinstalled tools on the exact runner
  - You can also install additional software on GitHub-hosted runners
- url: https://github.com/actions/runner-images/blob/main/README.md
  title: GitHub Actions Runner Images README
  checked: '2026-12-13'
  expect:
  - These labels point towards the newest stable OS version available
  - users can specify a specific OS version in the yaml file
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
Uma empresa financeira vê sua suíte de integração Linux passar na segunda-feira e falhar na quinta-feira devido a uma incompatibilidade de compilador. O workflow usa uma imagem hospedada pelo GitHub e depende do compilador que estiver pré-instalado. O gerente de lançamento precisa encontrar a imagem realmente usada, estabilizar a toolchain necessária e decidir se uma imagem personalizada se justifica.
:::

## O que você precisa saber

### Imagens hospedadas são ambientes mantidos

Um runner hospedado pelo GitHub fornece a um job uma máquina virtual com sistema operacional, aplicativo do runner, ferramentas, pacotes e configurações. O GitHub mantém e atualiza esses ambientes. Há imagens padrão disponíveis para Ubuntu Linux, Windows e macOS. O inventário de software delas não é um contrato permanente para cada versão pré-instalada: o GitHub atualiza semanalmente as ferramentas nas imagens que mantém, e rótulos de imagem como `ubuntu-latest` podem migrar para uma imagem mais recente e estável do sistema operacional ao longo do tempo.

Isso explica por que “estava instalado no mês passado” é uma evidência fraca durante uma falha. A compilação exata da imagem importa. Em uma execução do workflow, expanda `Set up job`, depois `Runner Image` e abra o link `Included Software`. Esse registro identifica as ferramentas no runner que executou aquele job. O repositório runner-images documenta o conteúdo das imagens e os anúncios, mas sua branch principal pode refletir uma implantação posterior à execução específica. Use o registro da imagem da execução ao diagnosticar uma compilação específica.

### Instalação durante a execução versus pré-instalação

Em muitos workflows, instalar ou selecionar uma versão no job é a maneira mais clara de tornar a intenção explícita. As actions de configuração podem selecionar versões de ferramentas e aceitar parâmetros. Um gerenciador de pacotes ou uma etapa de instalação direta e verificada pode adicionar um utilitário ausente. A instalação durante a execução é simples de manter e funciona em imagens padrão, mas consome tempo do job e depende da rede e da fonte do pacote. A seleção de versão deve ser explícita quando a reprodutibilidade importa. Não presuma que o nome de um pacote do sistema ou sua versão padrão permaneça estável entre gerações de imagens.

Um workflow pode explicitar o rótulo do sistema operacional e solicitar separadamente uma versão da ferramenta. São controles diferentes. Um rótulo de sistema operacional restringe a família de imagens do sistema operacional; ele não congela todos os pacotes dessa imagem. Uma action de configuração de ferramenta pode selecionar o runtime da linguagem, mas não necessariamente fixa o compilador, a biblioteca do sistema ou todos os utilitários transitivos. Registre os dois tipos de requisito quando ambos afetarem a compilação.

O log do job deve mostrar as versões selecionadas antes do início da compilação. Por exemplo:

```yaml
jobs:
  test:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '22.14.0'
      - run: node --version
      - run: npm ci
      - run: npm test
```

Este exemplo ilustra a seleção explícita. Em um repositório de produção, siga a política de fixação de actions adotada, incluindo qualquer SHA de commit completo exigido. `npm ci` usa o arquivo de lock para instalar a árvore de dependências; selecionar Node não substitui o bloqueio de dependências. Mantenha no log a saída das versões das ferramentas para que um operador possa comparar uma execução bem-sucedida com uma que falhou.

### Imagens personalizadas trocam o trabalho de configuração pela gestão da imagem

As imagens personalizadas hospedadas pelo GitHub permitem que uma organização prepare uma imagem de VM com ferramentas, patches e dependências aprovados. De acordo com a documentação atual, imagens personalizadas são compatíveis somente com runners maiores. Elas podem fornecer uma base consistente e reduzir o tempo de configuração repetida, mas a organização passa a ser responsável pela criação da imagem, validação, seleção de versões e decisões de implantação. Uma imagem precisa de um processo de aplicação de patches e de uma forma de identificar qual revisão da imagem foi usada por um job.

Use uma imagem personalizada quando um ambiente estável e pré-configurado resolver um problema operacional recorrente e a equipe puder manter o ciclo de vida da imagem. Não crie uma apenas para evitar uma etapa curta de configuração. Se uma ferramenta estiver ausente de uma imagem padrão, primeiro decida se a instalação durante a execução é aceitável. Para uma configuração demorada, repetida em muitos jobs, ou para configurações necessárias no nível do sistema, uma imagem personalizada pode ser adequada. O software pré-instalado nos runners hospedados padrão e as imagens personalizadas para runners maiores são recursos distintos.

| Abordagem | Mais adequada para | Custo ou limitação |
|---|---|---|
| Ferramenta pré-instalada | Ferramentas comuns já presentes na imagem selecionada | As versões e o conteúdo da imagem podem mudar |
| Etapa de configuração durante a execução | Versão explícita de linguagem ou ferramenta por job | Acrescenta tempo de configuração e depende das fontes de instalação |
| Imagem personalizada | Ambiente repetido e controlado no nível da máquina | Exige governança da imagem e runners maiores |

## Como funciona na prática

O gerente de lançamento começa pela execução que falhou, abre o job e expande `Set up job`, seguido de `Runner Image`. O link para o software incluído mostra a versão do compilador presente naquela máquina. O gerente compara essa informação com uma execução bem-sucedida e confirma que o workflow não selecionava explicitamente um compilador. Isso identifica uma configuração padrão pré-instalada que pode ter mudado como causa plausível, em vez de presumir que uma alteração no código-fonte introduziu a regressão.

Em seguida, a equipe registra a versão mínima compatível do compilador e adiciona uma etapa de instalação ou configuração que a selecione. Se o compilador for fornecido por meio de um gerenciador de pacotes, a equipe verifica se a fonte do pacote oferece uma versão fixa e se o comando se comporta de maneira consistente na imagem Ubuntu selecionada. Se não houver uma etapa de configuração compatível adequada, o workflow pode instalar uma versão conhecida do fornecedor oficial e verificar o download antes da execução. Credenciais ou checksums não devem ser copiados de uma fonte não confiável.

O workflow também altera `ubuntu-latest` para uma imagem Ubuntu específica e compatível durante o período de estabilização. Isso reduz a exposição à migração de um rótulo de sistema operacional, enquanto a seleção explícita do compilador controla a dependência principal da compilação. A equipe adiciona uma etapa que imprime as versões antes da compilação, faz commit do arquivo de lock e executa o mesmo job em uma pull request. Agora, o log registra a família do sistema operacional, a versão do compilador e o resultado da instalação das dependências. O responsável pela manutenção agenda uma revisão posterior para migrar deliberadamente para uma imagem mais recente do sistema operacional, em vez de deixar a versão fixada indefinidamente.

Um segundo serviço tem 40 jobs paralelos, cada um levando vários minutos para configurar um SDK licenciado e certificados do sistema. A equipe estima o tempo de configuração e o compara com o esforço de manutenção da imagem. Como a configuração é repetida e ocorre no nível do sistema, a equipe avalia uma imagem personalizada em um runner maior. Define um processo de controle de versões e aplicação de patches da imagem, testa uma imagem candidata com jobs representativos e registra seu identificador na documentação de operações do workflow. Se apenas um job precisasse de um pequeno utilitário de linha de comando, a instalação durante a execução continuaria sendo mais simples.

Para uma falha sem causa aparente, mantenha evidências suficientes para reproduzi-la: revisão do workflow, rótulo do runner, registro exato do software incluído na imagem, versões das actions de configuração e versões das ferramentas impressas. Compare duas execuções campo a campo. O README atual do repositório runner-images pode explicar a política geral, mas não deve substituir o link da imagem da execução exata. Se houver um aviso de migração, verifique se o sistema operacional mudou; se for o mesmo sistema operacional, inspecione em seguida a configuração das ferramentas e o arquivo de lock das dependências.

:::predict Evidência: a execução de segunda-feira usou `ubuntu-24.04` e o link de software incluído lista o compilador 13; a execução de quinta-feira usou o mesmo rótulo de sistema operacional, mas lista o compilador 14, enquanto o workflow não tem uma etapa de configuração do compilador. O que a equipe deve estabilizar primeiro?
Resposta: selecione e imprima uma versão de compilador compatível de forma explícita no workflow e depois compare o registro exato da imagem e os logs de build. Fixar somente o sistema operacional não fixa as ferramentas pré-instaladas.
:::

```oca-lab
{
  "id": "ghactions-l-030-toolchain-evidence",
  "type": "branch",
  "title": "Escolha uma cadeia de ferramentas de runner reproduzível",
  "prompt": "Use os registros sintéticos de execução para identificar a entrada que mudou e escolher uma correção proporcional.",
  "start": "runs",
  "nodes": {
    "runs": {
      "prompt": "Duas execuções Linux usam a mesma revisão de código e `ubuntu-24.04`. O registro da imagem lista o compilador 13 na execução aprovada e o compilador 14 na execução com falha. O workflow depende do compilador pré-instalado. Qual é a próxima etapa mais adequada?",
      "choices": [
        {
          "label": "Alterar o workflow para `ubuntu-latest` e presumir que o compilador voltará à versão 13.",
          "verdict": "avoid",
          "outcome": "A cadeia de ferramentas continua implícita e pode mudar novamente.",
          "explain": "Um rótulo de sistema operacional móvel não seleciona uma versão de compilador."
        },
        {
          "label": "Adicionar uma seleção explícita de compilador compatível e uma etapa que imprime a versão; depois reexecutar a mesma revisão.",
          "verdict": "best",
          "outcome": "A variável principal fica visível e controlada para a comparação.",
          "explain": "As evidências apontam para uma ferramenta pré-instalada que mudou, enquanto o rótulo do sistema operacional permaneceu igual.",
          "next": "setup-cost"
        }
      ]
    },
    "setup-cost": {
      "prompt": "Uma frota separada de 40 jobs repete seis minutos de configuração de SDK licenciado e certificados do sistema. A pessoa responsável pode manter patches e releases da imagem. Qual opção corresponde às evidências?",
      "choices": [
        {
          "label": "Criar uma imagem personalizada para cada workflow que instala um pequeno utilitário de linha de comando.",
          "verdict": "avoid",
          "outcome": "A governança de imagem acrescenta custo sem resolver uma necessidade repetida da máquina.",
          "explain": "Uma etapa curta de configuração em runtime costuma ser mais simples para um único utilitário."
        },
        {
          "label": "Avaliar uma imagem personalizada com versão em um runner maior, incluindo o processo de correção e a validação em um job representativo.",
          "verdict": "best",
          "outcome": "A configuração repetida no nível da máquina pode ser avaliada considerando os custos explícitos de propriedade da imagem.",
          "explain": "A carga de trabalho é repetida e no nível do sistema, e há uma pessoa responsável disponível para manter a imagem."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar `-latest` como uma imagem congelada.** Ele identifica a imagem mais recente e estável do sistema operacional e pode migrar. Fixe uma versão do sistema operacional quando for necessário controlar uma migração.
- **Presumir que fixar o sistema operacional congela os pacotes.** Isso restringe a família de imagens, enquanto as ferramentas na imagem continuam recebendo atualizações. Selecione explicitamente as versões das ferramentas críticas.
- **Ler somente o README atual do repositório.** Ele pode descrever uma implantação posterior. Use o registro `Included Software` da execução para o diagnóstico forense.
- **Instalar uma ferramenta sem registrar sua versão.** Imprima a versão selecionada e verifique a fonte de instalação para que falhas posteriores possam ser comparadas.
- **Criar uma imagem personalizada sem um responsável.** As imagens exigem aplicação de patches e gestão do ciclo de vida. Defina um responsável e um processo de validação antes de adotá-la amplamente.
:::

:::exam-lens Foco do exame
- Localize as evidências exatas do software pré-instalado em uma execução de workflow.
- Explique por que as imagens de runners hospedados e os rótulos `-latest` podem mudar.
- Escolha a instalação durante a execução para um requisito pequeno ou específico do job.
- Reconheça que imagens personalizadas exigem runners maiores e um processo de manutenção da imagem.
:::

## Resumo

- As imagens hospedadas pelo GitHub incluem ferramentas, mas o GitHub atualiza o conteúdo delas ao longo do tempo.
- A seção da imagem na execução do workflow fornece evidências sobre a máquina que o executou.
- Fixe as versões das ferramentas importantes e imprima-as nos logs para facilitar diagnósticos reproduzíveis.
- Um rótulo de versão do sistema operacional não congela todos os pacotes instalados.
- Imagens personalizadas podem padronizar a configuração, mas exigem governança e estão disponíveis com runners maiores.
