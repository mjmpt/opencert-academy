---
id: ghf-l-036
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.6
lang: pt-br
title: Escolha um caminho de colaboração que preserve o contexto
summary: Pesquisa, Explorar, tópicos e arquivos README ajudam as pessoas a descobrir repositórios.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository
  checked: '2026-12-13'
  expect:
  - same directory structure, branches, and files
- url: https://docs.github.com/en/pull-requests/reference/forks
  title: Forks
  checked: '2026-12-13'
  expect:
  - A branch is part of one repository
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
Um grupo de engenharia de dados quer que outras equipes testem uma biblioteca, iniciem projetos semelhantes e contribuam com correções para o repositório upstream. O proprietário do repositório precisa escolher entre descoberta, um template e um fork. Essa escolha afeta como as equipes encontram o trabalho e como suas alterações se relacionam com o repositório de origem.
:::

## O que você precisa saber

### Repositórios que podem ser descobertos

O GitHub oferece recursos para descobrir repositórios por meio de Explorar, pesquisa, tópicos, estrelas e seguindo pessoas ou organizações. A pesquisa é útil quando um usuário tem um assunto específico em mente; Explorar permite uma navegação mais ampla. Os tópicos classificam repositórios por tecnologia ou finalidade. Um arquivo README explica o que o projeto faz e como começar. A descoberta não concede acesso: uma pessoa pode encontrar um repositório e ainda assim não ter permissão para lê-lo. Visibilidade e acesso continuam sendo decisões separadas.

### Templates para uma estrutura inicial

Um repositório de template fornece uma cópia inicial de arquivos e da estrutura de diretórios para um novo repositório. Um administrador pode marcar um repositório existente como template. As pessoas com acesso podem gerar um repositório a partir dele e escolher se querem incluir outras branches. Um template é útil para padronizar a estrutura de serviços, arquivos de políticas ou fluxos de trabalho de exemplo. Um repositório gerado é um novo ponto de partida, não uma branch de contribuição contínua. O histórico do Git entre o template e o repositório gerado não tem relação, portanto, pull requests não podem ser mescladas entre eles.

### Forks para contribuições

Um fork é um repositório separado conectado a um repositório upstream. Ele tem suas próprias branches e espaço de colaboração, mantendo uma relação útil para propor alterações ao upstream. Um fork é adequado quando um colaborador não tem acesso direto de gravação ou precisa de um espaço de trabalho independente. Uma branch, por outro lado, permanece dentro do mesmo repositório e compartilha suas configurações e seu espaço de colaboração. As políticas de fork podem restringir onde os forks são criados. Analise cuidadosamente a visibilidade e o comportamento da rede, especialmente em repositórios privados ou confidenciais.

### Escolha conforme a relação pretendida

Escolha um template quando o objetivo for criar vários projetos independentes com uma estrutura comum. Escolha um fork quando o objetivo for modificar um projeto existente e oferecer alterações de volta ao repositório upstream. Use uma branch quando um colaborador autorizado estiver trabalhando diretamente no mesmo repositório. Melhore a descoberta quando as pessoas não conseguirem localizar um projeto útil. Essas opções resolvem problemas diferentes de coordenação; primeiro, pergunte se o novo trabalho deve herdar uma estrutura inicial, contribuir para o upstream ou compartilhar o mesmo repositório.

### Reutilização segura

Antes de criar um template ou fork, revise as configurações incluídas, os segredos, os dados de exemplo e o licenciamento. Um template pode propagar padrões obsoletos para muitos projetos. Dependendo da visibilidade e da política, um fork pode expor o histórico do repositório ao seu proprietário e a outros repositórios da rede. Documente os responsáveis pela manutenção e as expectativas de atualização. Para trabalhos internos, confirme as regras de visibilidade e de criação de forks da empresa. A colaboração deve ampliar a participação sem aumentar involuntariamente o acesso a informações confidenciais.

## Como funciona na prática

Uma equipe de serviços pesquisa um cliente de registro em log existente e encontra um repositório com um README útil e um tópico correspondente. Antes de adotá-lo, ela analisa a licença, a manutenção recente e as instruções do projeto. Para um novo serviço que precise do mesmo layout de diretórios padrão, ela gera um repositório a partir do template aprovado. Para corrigir o cliente compartilhado, um colaborador cria uma branch se tiver autorização ou trabalha em um fork e propõe um pull request ao repositório upstream.

O responsável pela manutenção identifica o proprietário e a data de revisão do template para que projetos futuros não herdem configurações desatualizadas. O repositório do cliente documenta o caminho para contribuições. A equipe verifica a visibilidade do repositório e a política de forks antes de começar o trabalho. Assim, a criação de projetos independentes fica distinta das contribuições para o upstream.

| Necessidade | Recurso adequado do GitHub | Relação com a origem |
|---|---|---|
| Iniciar um projeto independente | Template | Novo repositório com histórico sem relação |
| Propor alterações ao upstream | Fork | Repositório separado conectado ao upstream |
| Coordenar trabalho autorizado | Branch | Mesmo repositório |

### Sinais de descoberta e avaliação

Encontrar um repositório é apenas o primeiro passo. Leia o README, examine a licença e a atividade recente e identifique os responsáveis pela manutenção antes de confiar nele. Os resultados da pesquisa e os tópicos ajudam a restringir as opções, enquanto as estrelas permitem salvar itens para consultar depois. Seguir uma organização ou pessoa pode mostrar atividades de grupos cujo trabalho seja relevante. Esses sinais ajudam na exploração, mas nenhum deles garante qualidade, segurança ou compatibilidade. A equipe deve avaliar se o repositório atende às suas necessidades técnicas e de suporte.

Se um repositório não puder ser descoberto, melhore sua descrição e documentação antes de duplicar o código. Use tópicos relevantes que descrevam a tecnologia ou a finalidade do projeto. Explique a versão atual e o caminho para contribuições. Uma organização também pode documentar onde ficam os projetos comuns. Os mecanismos de descoberta ajudam as pessoas a encontrar repositórios aos quais já têm acesso; eles não substituem as regras de visibilidade. Se um colega vir um resultado da pesquisa, mas não conseguir abri-lo, o proprietário do repositório deve revisar as permissões em vez de presumir que a pesquisa está com defeito.

### Templates preservam um padrão inicial

Templates são adequados quando as equipes devem começar com os mesmos arquivos, mas depois manter históricos de projeto separados. Por exemplo, uma empresa pode oferecer um template de serviço com uma estrutura de documentação aprovada, arquivos de fluxo de trabalho e convenções de propriedade do código. Um template não deve conter segredos específicos de um ambiente nem valores que todos os adotantes precisem se lembrar de substituir. Deixe as substituições necessárias evidentes e valide o projeto gerado em um ambiente seguro.

Um template não é um gerenciador de pacotes e não mantém automaticamente os repositórios gerados sincronizados com alterações posteriores do template. Se uma estrutura compartilhada mudar, os responsáveis pelos repositórios existentes talvez precisem de um processo deliberado de atualização. Por isso, use templates para convenções iniciais estáveis e pacotes ou fluxos de trabalho reutilizáveis para componentes que devam receber atualizações contínuas. Escolher o mecanismo correto evita presumir que a geração a partir de um template cria um vínculo ativo.

### Forks preservam uma relação com o upstream

Um fork oferece ao colaborador um repositório separado, mantendo uma conexão com o projeto upstream. O colaborador pode fazer alterações sem acesso direto de gravação ao repositório de origem e propô-las para revisão. Um fork tem suas próprias configurações e seu espaço de colaboração. Uma branch é diferente porque existe dentro do mesmo repositório e segue as configurações dele. A escolha depende das permissões e do nível de isolamento desejado.

O comportamento dos forks tem implicações de segurança. As políticas podem restringir se e onde um repositório pode ser bifurcado. Forks públicos são públicos, e as redes de repositórios compartilham dados do Git. O comportamento de forks privados depende da visibilidade do repositório upstream, das regras da organização e da associação à organização. Antes de permitir forks para trabalhos confidenciais, confirme quem pode acessar o fork e como as alterações de acesso serão tratadas. Não presuma que excluir um fork apaga todas as cópias dos dados do Git de uma rede.

### Uma sequência simples de decisão

Primeiro, pergunte se o objetivo é encontrar um projeto existente, iniciar um projeto separado ou contribuir com uma alteração para o upstream. Use a pesquisa, Explorar e os tópicos para descobrir projetos. Use um template para um projeto independente com um layout padrão. Use um fork quando a contribuição precisar de um repositório separado conectado ao upstream. Use uma branch para trabalho autorizado no mesmo repositório. Depois, verifique a política de acesso, a visibilidade e a propriedade. Essa sequência vincula a escolha da ferramenta à relação de colaboração, em vez de escolher um recurso por hábito.

:::predict Evidência: engenheiros precisam tanto de um esqueleto para um novo serviço quanto de uma correção para uma biblioteca compartilhada; uma equipe tem autorização para escrever no repositório da biblioteca, enquanto outra não tem. Qual mecanismo de colaboração atende a cada tarefa?
Resposta: gere um novo repositório a partir do modelo para o serviço independente e use uma branch no repositório da biblioteca compartilhada quando houver autorização ou um fork para propor a correção upstream quando não houver acesso direto de escrita.
:::

:::warning Armadilhas comuns
- **Usar um template para contribuir com o upstream.** Use um fork ou uma branch.
- **Usar um fork como estrutura inicial de projeto.** Templates fornecem arquivos iniciais reutilizáveis.
- **Presumir que a descoberta concede acesso ao repositório.** Verifique a visibilidade e as permissões.
- **Copiar padrões desatualizados para templates.** Revise periodicamente o conteúdo e a propriedade.
:::

:::exam-lens Foco no exame
- Diferencie um template de um fork e de uma branch.
- Escolha recursos de descoberta para encontrar projetos.
- Considere a visibilidade e as políticas ao reutilizar repositórios.
:::

## Resumo

- Pesquisa, Explorar, tópicos e arquivos README ajudam as pessoas a descobrir repositórios.
- Templates criam pontos de partida independentes.
- Forks permitem trabalhar em conexão com um repositório upstream.
- Branches mantêm o trabalho autorizado no mesmo repositório.
