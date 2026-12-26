---
id: ghf-l-021
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.5
lang: pt-br
title: Use github.dev para edições leves em repositórios
summary: Compare o editor no navegador com o Codespaces para decidir quando edições leves de arquivos não precisam de computação remota.
origin: ai-draft
sources:
- url: https://docs.github.com/en/codespaces/the-githubdev-web-based-editor
  title: Using VS Code for the Web from GitHub (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The editor doesn’t clone the repository
  - The editor doesn’t clone the repository
- url: https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
  title: What are GitHub Codespaces? (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - connect to your codespaces from your browser
  - A codespace is a development environment that's hosted in the cloud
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
Um gerente de lançamentos percebe um erro de digitação em um guia de implantação enquanto analisa uma solicitação de pull em um tablet. A correção é uma pequena edição em Markdown, e não é necessário executar uma compilação ou testes. O gerente quer preparar a alteração no navegador, mas precisa saber quando esse editor não é suficiente para um trabalho de desenvolvimento real.
:::

## O que você precisa saber

### Edição no navegador e computação remota resolvem problemas diferentes

Abrir um repositório em `github.dev` inicia o VS Code para a Web, um editor leve executado no navegador. Ele oferece navegação pelo repositório, edição de arquivos, realce de sintaxe, pesquisa e ações de controle de versão. O usuário pode abri-lo pressionando a tecla de ponto enquanto visualiza um repositório ou uma solicitação de pull, ou alterando o host na URL de `github.com` para `github.dev`.

O editor é executado na área restrita do navegador. Ele não clona o repositório em um diretório de trabalho local, e as edições permanecem no armazenamento local do navegador até serem confirmadas. Esse detalhe importa durante a resposta a incidentes ou ao trocar de dispositivo: o trabalho não confirmado no navegador não é uma alteração compartilhada durável. Faça confirmações regularmente e verifique se a confirmação aparece na ramificação pretendida.

O VS Code para a Web é adequado quando a tarefa envolve leitura, revisão ou uma pequena edição que não exige execução. Ele não oferece um terminal integrado nem computação associada. Um colaborador não pode usá-lo para executar um conjunto de testes local, compilar um aplicativo ou depurar um processo que exija dependências do projeto.

### O Codespaces adiciona uma máquina de desenvolvimento configurada

O GitHub Codespaces cria um ambiente hospedado na nuvem em uma máquina virtual com um contêiner de desenvolvimento. Esse ambiente tem capacidade de computação e um terminal onde o desenvolvedor pode compilar, executar e depurar um aplicativo. A configuração do contêiner de desenvolvimento de um repositório pode fornecer o ambiente de execução e as ferramentas esperados, embora o provisionamento possa levar alguns minutos.

As duas experiências podem conectar o usuário ao trabalho no repositório, mas têm propósitos diferentes. Um editor na Web é imediato e leve. O Codespaces fornece uma máquina de desenvolvimento remota. Escolha com base na necessidade de executar o trabalho, não no fato de o usuário estar usando um navegador. O Codespaces também está disponível pelo Visual Studio Code e pela CLI do GitHub, portanto não se restringe ao uso pelo navegador.

### O controle de versão continua sendo importante

O editor no navegador oferece uma exibição de Controle do Código-Fonte para preparar e confirmar edições. A documentação explica que o trabalho é salvo no armazenamento local do navegador até ser confirmado. Portanto, uma edição não equivale a uma solicitação de pull nem a uma confirmação enviada. Siga o processo de revisão do repositório e confira a ramificação e o destino antes de confirmar ou criar uma solicitação de pull.

Um ambiente de edição leve também tem limitações de extensões. Somente extensões compatíveis com a Web são exibidas e podem ser instaladas. Se um fluxo de trabalho depender de uma extensão que exija um processo nativo, compiladores personalizados ou serviços, use o Codespaces ou um ambiente de desenvolvimento local.

## Como funciona na prática

Para corrigir o erro de digitação no guia, o gerente de lançamentos abre a solicitação de pull no GitHub e pressiona `.`. O navegador abre o VS Code para a Web. O gerente edita o arquivo Markdown, inspeciona a diferença em Controle do Código-Fonte, prepara o arquivo, insere uma mensagem de confirmação e confirma na ramificação apropriada. Em seguida, o processo normal de revisão do repositório determina se a alteração será integrada.

Se a mesma alteração também modificar um exemplo de código e precisar passar por um formatador, o gerente deve usar o Codespaces ou um ambiente local. Um Codespace pode abrir o mesmo repositório e ramificação, fornecer um terminal e executar os comandos do projeto. Se o projeto tiver um contêiner de desenvolvimento, essa configuração poderá preparar as ferramentas esperadas. Isso fornece ao revisor evidências de que o código realmente é executado, e não apenas de que o texto parece correto.

## Comparação

| Recurso | VS Code para a Web em github.dev | GitHub Codespaces |
| --- | --- | --- |
| Inicialização | Abre rapidamente a partir de um repositório ou de uma solicitação de pull | Provisiona ou retoma um ambiente na nuvem |
| Computação | Sem computação associada | Máquina virtual e contêiner dedicados |
| Terminal e execução de código | Sem terminal integrado para executar o projeto | O terminal pode compilar, executar e depurar |
| Extensões | Subconjunto compatível com a Web | A maioria das extensões do Visual Studio Code Marketplace |
| Tarefa adequada | Revisão ou edição leve de arquivos | Desenvolvimento que exige ferramentas, execução ou depuração |

Antes de editar, identifique quais evidências a tarefa exige. Um erro de digitação na documentação pode exigir apenas uma diferença revisada. Em geral, uma correção de código precisa de resultados de testes obtidos em um ambiente capaz de executá-los. Isso evita confundir um editor conveniente com uma estação de trabalho de desenvolvimento completa.

### Proteja a alteração seguindo o fluxo de trabalho normal

O editor na Web reduz o esforço necessário para fazer uma pequena edição, mas os controles de colaboração do repositório continuam sendo importantes. O usuário deve inspecionar a diferença em busca de modificações não relacionadas, confirmar a ramificação e seguir qualquer revisão exigida para a solicitação de pull. Editar um arquivo em um editor não significa aprová-lo. Uma confirmação registra uma alteração, enquanto as regras de proteção de ramificação e de revisão determinam como ela avança em direção à ramificação padrão.

O armazenamento local do navegador é um local de trabalho temporário. Se o perfil do navegador for apagado, o dispositivo for substituído ou o usuário mudar para outro navegador, talvez as alterações não confirmadas não estejam disponíveis. O hábito seguro é confirmar o trabalho útil antes de sair da sessão. Para uma alteração maior, uma solicitação de pull oferece aos revisores um local durável para discutir as edições propostas e as verificações que devem ser aprovadas.

O editor na Web é útil para documentação, pequenas alterações de configuração e inspeção do código-fonte. Ele pode ser usado para editar mais de um arquivo, mas o tamanho da tarefa, por si só, não é o fator decisivo. A pergunta decisiva é se o trabalho exige ferramentas indisponíveis no navegador. Editar várias páginas Markdown pode continuar sendo uma tarefa leve. Alterar um programa e validar seu comportamento exige um terminal e um ambiente de execução, então use o Codespaces ou outra máquina de desenvolvimento.

Há uma forma prática de recuperação quando o editor escolhido não é o adequado. Preserve qualquer trabalho já confirmado e, em seguida, abra o mesmo repositório ou solicitação de pull no Codespaces para continuar com um terminal. Por outro lado, se o Codespace estiver indisponível ou demorar para ser provisionado, muitas vezes é possível preparar uma pequena edição que não exija execução no editor da Web. As ferramentas podem se complementar, desde que a ramificação e o histórico de confirmações permaneçam claros.

Uma lista prática de decisão pergunta: preciso executar código, usar um terminal, instalar uma extensão nativa ou depurar um processo? Se sim, escolha o Codespaces ou o desenvolvimento local. Se a tarefa envolver inspeção ou uma pequena edição, o github.dev geralmente é suficiente. Depois, verifique se o trabalho foi confirmado e revisado. Assim, a conveniência do editor fica separada do controle das alterações.

### Diagnóstico trabalhado: escolher o limite do editor conforme o trabalho

A tarefa do gerente de lançamento no tablet é uma pequena correção em Markdown e não requer compilação. github.dev atende a essa edição leve pelo navegador. Se a mesma alteração exigir executar a suíte de testes, examinar um banco de dados local ou usar uma cadeia de ferramentas de runtime, o editor no navegador, por si só, não oferece o ambiente completo de desenvolvimento do projeto. O gerente deve usar um codespace ou outro fluxo local compatível para esse trabalho, sem presumir que uma edição salva passou pela validação.

Antes de fazer commit, confirme o arquivo editado e revise o diff. Siga o processo de branch e pull request do repositório mesmo quando a alteração for pequena. Uma edição rápida no navegador reduz o esforço de configuração; ela não elimina revisão, verificações ou permissões do repositório. As orientações da equipe devem distinguir claramente conveniência de edição e necessidade de capacidade computacional.

:::predict Evidência: um gerente em um tablet precisa corrigir um erro de digitação em um guia de implantação; não é necessário compilar nem testar. Uma segunda solicitação pede que a mesma pessoa execute a suíte de integração de linha de comando do repositório. Qual limite de editor atende a cada tarefa?
Use github.dev para a pequena correção em Markdown, pois ela exige apenas edição leve no navegador. Use um codespace ou outro ambiente de desenvolvimento compatível para a suíte de integração, que requer o runtime do projeto e execução pela linha de comando. Revise e valide cada alteração conforme a política do repositório.
:::

:::warning Armadilhas comuns
- Escolher o github.dev para uma tarefa que exige um terminal. Use o Codespaces ou um ambiente local para executar código.
- Presumir que as edições no navegador são confirmadas automaticamente. Revise e confirme a diferença.
- Fechar a aba antes de confirmar. O armazenamento local do navegador não substitui uma confirmação salva no repositório.
- Esperar que todas as extensões de desktop funcionem no navegador. Verifique se a extensão oferece suporte à execução na Web.
- Tratar um Codespace apenas como um editor. Ele também fornece computação remota e um terminal.
:::

:::exam-lens Foco no exame
- Selecione o github.dev para edições leves e navegação por repositórios.
- Selecione o Codespaces quando a tarefa exigir terminal, computação, compilação, execução ou depuração.
- Reconheça que o trabalho no navegador fica armazenado localmente até ser confirmado.
- Compare a velocidade de inicialização e o suporte a extensões com a capacidade de computação disponível no Codespaces.
:::

## Resumo

- O github.dev é o VS Code para a Web, um editor leve no navegador.
- Ele não fornece computação associada nem um terminal para o projeto.
- O trabalho não confirmado permanece no armazenamento local do navegador até ser confirmado.
- O Codespaces fornece uma máquina virtual remota e um contêiner de desenvolvimento.
- Escolha o ambiente de acordo com a necessidade de executar, testar ou depurar código.
