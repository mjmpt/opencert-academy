---
id: ghf-l-020
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.4
lang: pt-br
title: Torne os Codespaces reproduzíveis com contêineres de desenvolvimento
summary: Use a configuração de contêiner de desenvolvimento para manter toolchains e etapas de configuração consistentes quando os colaboradores
  criarem Codespaces.
origin: ai-draft
sources:
- url: https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
  title: What are GitHub Codespaces? (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A codespace is a development environment that's hosted in the cloud
  - Each codespace you create is hosted by GitHub in a Docker container
- url: https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/adding-a-dev-container-configuration/introduction-to-dev-containers
  title: Introduction to dev containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - the default dev container configuration is used
  - If you don’t define a configuration in the repository then GitHub Codespaces uses a default configuration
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
Uma equipe de produto mantém um serviço desenvolvido em Node.js, com um banco de dados local e um conjunto de testes de linha de comando. Os novos contratados passam o primeiro dia resolvendo incompatibilidades entre runtimes e ferramentas ausentes. O proprietário do repositório quer que os colaboradores comecem em um ambiente na nuvem que contenha os requisitos do projeto de forma consistente.
:::

## O que você precisa saber

### Um codespace é um ambiente de desenvolvimento hospedado

O GitHub Codespaces fornece um ambiente de desenvolvimento hospedado na nuvem. Um codespace é executado em um contêiner Docker em uma máquina virtual. Os desenvolvedores podem se conectar por um navegador, pelo Visual Studio Code ou pelo GitHub CLI, enquanto o contêiner de desenvolvimento apresenta um ambiente Linux. Isso fornece ao colaborador recursos computacionais e um terminal sem exigir que o projeto seja executado no próprio computador.

Um codespace pode ser criado a partir de uma ramificação ou confirmação de um repositório, ou de um modelo. Essa flexibilidade atende tanto a projetos reais quanto a experimentos temporários. O ambiente na nuvem é separado do laptop do usuário, portanto, a escolha do editor local não determina o sistema operacional dentro do contêiner. Os desenvolvedores ainda precisam de autorização e acesso de rede adequado para usar o repositório e quaisquer serviços exigidos pelo projeto.

### A configuração de contêiner de desenvolvimento define um ambiente compartilhado

Um contêiner de desenvolvimento é um contêiner Docker configurado para fornecer um ambiente de desenvolvimento. A configuração do repositório pode definir ferramentas e runtimes para os Codespaces criados a partir desse repositório. O local habitual é um diretório `.devcontainer`, com `devcontainer.json` como arquivo de configuração principal. Esse arquivo pode fazer referência a um Dockerfile ou especificar uma imagem diretamente.

Um repositório sem configuração própria de contêiner de desenvolvimento usa uma configuração padrão que contém ferramentas comuns. Isso pode ser suficiente para um projeto simples, mas não garante que o runtime exato ou as dependências exigidas por um aplicativo específico estejam disponíveis. Uma configuração específica do projeto explicita as necessidades compartilhadas. Ela pode incluir frameworks, ferramentas, extensões e encaminhamento de portas necessários, enquanto preferências pessoais, como temas, geralmente devem ficar nas configurações de personalização do usuário.

Os repositórios podem oferecer mais de uma configuração quando trabalhos diferentes exigem ambientes distintos. Por exemplo, um serviço de backend e um site de documentação podem precisar de toolchains diferentes. Quando há várias configurações disponíveis, o usuário escolhe uma ao criar o codespace. Cada codespace usa uma configuração selecionada, em vez de combinar automaticamente todas as configurações.

### As alterações precisam ser aplicadas

Uma alteração na configuração não modifica automaticamente um ambiente já em execução. Depois de editar a configuração, o colaborador aplica a alteração reconstruindo o contêiner. A reconstrução fornece ao codespace um ambiente baseado na configuração atualizada. Isso é importante ao investigar se um pacote está ausente porque o arquivo foi alterado, mas o contêiner em execução nunca foi reconstruído.

Um contêiner de desenvolvimento melhora a repetibilidade, mas não substitui o gerenciamento de dependências nem a administração segura. As equipes ainda precisam fixar as dependências de forma adequada, revisar os scripts de configuração, proteger credenciais e decidir de que acesso à rede o ambiente precisa. A configuração como código pode padronizar o desenvolvimento; por si só, ela não comprova que o software instalado é confiável nem que a produção corresponde ao ambiente de desenvolvimento.

## Como funciona na prática

A equipe adiciona uma configuração ao repositório. Um exemplo mínimo seleciona uma imagem existente de contêiner de desenvolvimento e um recurso de configuração do projeto. A imagem exata deve corresponder ao projeto e às políticas de imagem configuradas pela organização.

```json
{
  "name": "Service development",
  "image": "mcr.microsoft.com/devcontainers/javascript-node:1-20"
}
```

O proprietário do repositório confirma a configuração em `.devcontainer/devcontainer.json`. Em seguida, um colega abre o repositório e cria um codespace. O GitHub compila o ambiente selecionado em sua máquina virtual hospedada. Se o proprietário alterar a imagem ou adicionar ferramentas do projeto mais tarde, ele confirma a revisão, e o usuário reconstrói o contêiner para aplicá-la.

Para uma configuração mais complexa, `devcontainer.json` pode fazer referência a um Dockerfile no mesmo diretório. O Dockerfile pode instalar pacotes de sistema ou copiar scripts de configuração do repositório. Mantenha essa configuração compreensível: cada etapa adicional de instalação pode aumentar o tempo de inicialização e adicionar outra dependência à cadeia de suprimentos. Revise as alterações como código e teste a configuração em um codespace limpo, em vez de confiar apenas no ambiente já personalizado de um mantenedor.

## Comparação

| Abordagem | O que oferece | Mais adequado para |
| --- | --- | --- |
| Configuração padrão | Ferramentas comuns em um ambiente geral | Exploração rápida ou projeto com requisitos comuns |
| Contêiner de desenvolvimento do repositório | Ferramentas e runtime específicos do projeto | Integração consistente e fluxos de trabalho compartilhados do projeto |
| Dotfiles pessoais ou Settings Sync | Preferências individuais de shell e editor | Personalização entre os ambientes de um usuário |

O administrador deve manter os requisitos da equipe na configuração do repositório e deixar os aliases ou temas pessoais a cargo de cada desenvolvedor. Essa divisão mantém o projeto utilizável por colaboradores com preferências diferentes.

### Mantenha a configuração segura e fácil de manter

A definição de um ambiente de desenvolvimento faz parte da cadeia de suprimentos de software do repositório. Os colaboradores podem executar comandos durante a criação da imagem ou a inicialização do contêiner. Revise Dockerfiles, recursos, scripts de ciclo de vida e imagens referenciadas com o mesmo cuidado aplicado a outras alterações executáveis do repositório. Use apenas elementos de configuração que a equipe compreenda e dos quais precise. Uma configuração mais curta e explícita é mais fácil de solucionar do que uma coleção de trechos de instalação sem revisão.

O proprietário do repositório deve documentar as opções de configuração compatíveis. Se o projeto tiver um serviço de banco de dados, informe como o colaborador o inicia e se é seguro usar dados de exemplo. Não coloque credenciais de produção em um arquivo de contêiner de desenvolvimento. A configuração confirmada em um repositório pode ficar visível para qualquer pessoa com acesso de leitura; portanto, use o gerenciamento de segredos aprovado para credenciais e contas de teste.

A reprodutibilidade também depende do estado das dependências externas. Uma configuração que instala a versão mais recente de uma ferramenta em cada compilação pode se comportar de maneira diferente no próximo mês. Quando a estabilidade for importante, especifique uma versão adequada e atualize-a por meio de revisão. Essa é uma prática geral de manutenção; a propriedade exata e a sintaxe da versão dependem da imagem e da ferramenta utilizadas.

Quando um codespace não iniciar, diagnostique a sequência de compilação em vez de alterar repetidamente configurações sem relação com o problema. Inspecione a configuração selecionada, a imagem ou o Dockerfile referenciado e qualquer saída da compilação. Confirme se os arquivos necessários existem nos caminhos indicados na configuração. Se o repositório oferecer várias configurações, verifique se o colaborador selecionou a pretendida para a tarefa.

Uma inicialização bem-sucedida do codespace também não é um teste de implantação em produção. A finalidade do contêiner é o desenvolvimento. Ele pode ter permissões, pontos de acesso de serviços e dados diferentes dos da produção. Mantenha a validação de implantação nos processos reais de CI e lançamento do projeto. Esse limite ajuda a evitar a crença equivocada de que um ambiente de desenvolvimento pode usar credenciais de produção com segurança ou validar todas as condições operacionais.

### Diagnóstico trabalhado: distinguir uma ferramenta ausente de uma configuração não aplicada

Uma pessoa recém-contratada informa que a configuração de dev container do repositório especifica o ambiente Node.js e as ferramentas do projeto, mas o codespace em execução ainda tem o runtime antigo. Confira a configuração selecionada e se o container foi reconstruído depois da alteração. Editar devcontainer.json não modifica um ambiente existente no local. Se a configuração apontar para uma imagem ou Dockerfile sem a ferramenta solicitada, examine essa referência e a saída da compilação em vez de alterar temas do editor ou configurações pessoais sem relação.

Trate comandos de configuração e imagens referenciadas como entradas executáveis da cadeia de fornecimento. Revise-os, evite credenciais de produção e teste a configuração em um codespace limpo. Uma inicialização bem-sucedida prova que o ambiente pode ser criado, mas não que ele corresponda à produção ou valide uma implantação. Mantenha a CI responsável pelas verificações de compilação e lançamento.

:::predict Evidência: devcontainer.json foi atualizado para incluir uma ferramenta necessária, mas um codespace existente ainda informa que ela está ausente. O arquivo especifica a configuração pretendida e a imagem existe. O que o colaborador deve fazer antes de alterar o Dockerfile?
Reconstrua o codespace existente para aplicar a configuração atualizada e depois confirme a configuração selecionada. Se a ferramenta continuar ausente após a reconstrução, examine a imagem referenciada ou as etapas de configuração e a saída da compilação. Não trate um ambiente não reconstruído como prova de que a nova configuração falhou.
:::

```oca-lab
{
  "id": "ghf-020-rebuild-devcontainer",
  "type": "branch",
  "title": "Aplicar uma alteração de dev container com segurança",
  "prompt": "Caso sintético de integração: a configuração de dev container de um repositório foi alterada para adicionar uma ferramenta de runtime necessária. Um codespace existente ainda informa que a ferramenta está ausente, e a imagem referenciada está disponível. Escolha a próxima verificação e depois confirme o resultado.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O que a pessoa recém-contratada deve fazer antes de alterar o Dockerfile?",
      "choices": [
        {
          "label": "Adicione outra ferramenta sem relação e reinicie o editor.",
          "verdict": "avoid",
          "outcome": "Reiniciar o editor não aplica a alteração do container do repositório, e a configuração da ferramenta ainda não foi testada.",
          "explain": "Verifique se o ambiente existente aplicou a configuração registrada."
        },
        {
          "label": "Confirme a configuração selecionada e reconstrua o codespace existente.",
          "verdict": "best",
          "outcome": "A reconstrução aplica a configuração atualizada ao codespace em execução.",
          "explain": "Editar o arquivo de configuração não modifica um ambiente existente.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A reconstrução termina. Que evidências o responsável deve coletar antes de fechar a issue de integração?",
      "choices": [
        {
          "label": "Trate uma inicialização bem-sucedida como prova de que a produção corresponde ao codespace.",
          "verdict": "avoid",
          "outcome": "O codespace é um ambiente de desenvolvimento, com permissões, serviços e dados potencialmente diferentes.",
          "explain": "Mantenha a validação de CI e de lançamento como verificações separadas."
        },
        {
          "label": "Confirme que a ferramenta necessária está disponível no ambiente reconstruído e teste em um codespace limpo.",
          "verdict": "best",
          "outcome": "Isso verifica o ambiente configurado para um novo colaborador em vez de depender de um container personalizado.",
          "explain": "Se a ferramenta continuar ausente, revise a imagem e as etapas de configuração."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Presumir que um codespace é um contêiner local. Ele é hospedado pelo GitHub em uma máquina virtual.
- Presumir que a imagem padrão tem todas as dependências do projeto. Descreva os requisitos compartilhados na configuração do repositório.
- Editar `devcontainer.json` e continuar no ambiente antigo. Reconstrua o contêiner para aplicar a alteração na configuração.
- Colocar temas e aliases pessoais na configuração compartilhada da equipe. Use dotfiles ou configurações do editor para preferências pessoais.
- Adicionar scripts de instalação sem revisão. Trate a configuração de instalação como código executável e revise suas fontes e efeitos.
:::

:::exam-lens Foco do exame
- Descreva o Codespaces como ambientes de desenvolvimento hospedados na nuvem.
- Reconheça que os arquivos de contêiner de desenvolvimento do repositório fornecem uma configuração repetível do projeto.
- Localize a configuração principal em `.devcontainer/devcontainer.json`.
- Diferencie os requisitos compartilhados do projeto da personalização pessoal do editor.
- Entenda que alterações na configuração podem exigir a reconstrução do contêiner.
:::

## Resumo

- Um codespace é executado em um contêiner em uma máquina virtual hospedada.
- A configuração do repositório adapta o ambiente para os colaboradores do projeto.
- `devcontainer.json` é o arquivo de configuração principal.
- As configurações padrão permitem inícios rápidos quando o repositório não tem uma configuração própria.
- Reconstrua após alterações na configuração e revise os scripts de instalação.
