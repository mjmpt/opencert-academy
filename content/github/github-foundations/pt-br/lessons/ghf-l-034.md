---
id: ghf-l-034
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.4
lang: pt-br
title: GitHub Marketplace como ponto controlado de extensão
summary: O Marketplace ajuda as equipes a descobrir extensões do GitHub.
origin: ai-draft
sources:
- url: https://docs.github.com/en/apps/github-marketplace/github-marketplace-overview/about-github-marketplace-for-apps
  title: About GitHub Marketplace for apps
  checked: '2026-12-13'
  expect:
  - GitHub Marketplace connects you to developers who want to extend and improve their GitHub workflows
- url: https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-github-marketplace-for-your-organizations
  title: Installing a GitHub App from GitHub Marketplace for your organizations
  checked: '2026-12-13'
  expect:
  - During the installation process, GitHub will tell you which permissions the GitHub App requested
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
Uma equipe de operações de software quer uma integração de verificação de código do GitHub Marketplace. A liderança de segurança pergunta a quais repositórios ela pode ter acesso e quem aprova a instalação. A equipe precisa entender o Marketplace como uma forma de descobrir ferramentas e o fluxo de instalação como uma decisão de acesso.
:::

## O que você precisa saber

### Objetivo do Marketplace

O GitHub Marketplace é um catálogo onde desenvolvedores podem descobrir extensões para fluxos de trabalho do GitHub. As listagens de aplicativos incluem GitHub Apps e aplicativos OAuth, enquanto Actions são componentes reutilizáveis de automação. Uma listagem do Marketplace ajuda a equipe a encontrar uma ferramenta e analisar sua descrição, seu fabricante e os detalhes de configuração. Ela não certifica que a ferramenta seja adequada para todas as organizações. O comprador continua responsável por avaliar o fabricante, o acesso solicitado, o tratamento de dados, o suporte e a conformidade com as políticas. Uma listagem é um canal de descoberta e distribuição, não substitui a análise técnica.

### Aplicativos e Actions

Um GitHub App se integra ao GitHub por meio de uma instalação em uma conta ou organização. A instalação concede ao aplicativo as permissões exibidas durante a configuração e pode limitar o acesso aos repositórios. Um aplicativo OAuth segue um modelo de autorização que permite que ele aja em nome de um usuário dentro dos escopos concedidos. Uma GitHub Action é um código usado na automação de fluxos de trabalho, geralmente referenciado em um arquivo de fluxo de trabalho. Todos esses produtos podem estender o trabalho no GitHub, mas sua configuração, identidade e permissões diferem. Uma equipe que procura uma etapa de fluxo de trabalho pode avaliar uma Action; um serviço que reage a eventos do repositório pode ser um GitHub App.

### O Marketplace não substitui a governança

As políticas da organização determinam quem pode instalar ou aprovar ferramentas. Uma pessoa que pode consultar uma listagem talvez não tenha permissão para instalá-la. Em uma instalação na organização, quem instala seleciona uma conta, analisa preços e termos, se aplicável, escolhe todos os repositórios ou um subconjunto, quando essa opção é oferecida, e verifica as permissões solicitadas. Um aplicativo pode solicitar permissões da organização além das permissões do repositório. Analise o conjunto completo de permissões e o uso pretendido antes de aprovar. Conceda acesso somente aos repositórios necessários para o caso de uso quando o fluxo de instalação oferecer essa opção.

### Análise operacional

Trate uma integração como uma dependência com um responsável. Identifique quais eventos ela recebe, quais dados pode ler, quais alterações pode fazer e como seu acesso será removido. Verifique se o fabricante documenta a retenção de dados e o tratamento de incidentes. Defina uma data de renovação ou de análise periódica para planos pagos e permissões. Se a integração não for mais necessária, desinstale-a e verifique se as credenciais ou os webhooks associados foram desativados. A descoberta pelo Marketplace facilita a comparação, mas não conduz o processo de mudanças da organização.

### Adequação e limites

O Marketplace é útil quando uma equipe quer encontrar uma extensão mantida com um caminho documentado de integração ao GitHub. Ele pode reduzir o trabalho necessário para descobrir ferramentas, comparar opções de configuração e gerenciar algumas compras. Não garante segurança, compatibilidade, disponibilidade ou suporte do fabricante. Os recursos podem mudar e os planos podem ser diferentes. A decisão relevante é se a função da ferramenta e o acesso solicitado correspondem a uma necessidade documentada. Prefira uma integração com escopo restrito e um responsável pelo serviço identificado a uma instalação ampla por conveniência.

## Como funciona na prática

Um engenheiro de segurança recebe a solicitação de instalar um aplicativo de revisão de código para um projeto piloto. A solicitação cita três repositórios, mas a tela de instalação oferece acesso a todos os repositórios ou a um subconjunto selecionado. O engenheiro registra o responsável pelo negócio e, em seguida, compara as permissões de leitura e gravação solicitadas pelo aplicativo com a tarefa do piloto. Se o aplicativo só precisa relatar descobertas, uma permissão de gravação sem relação com esses relatórios exige uma explicação antes da aprovação.

O operador abre a listagem, lê as informações do fabricante e os detalhes de configuração, escolhe a conta da organização e analisa as permissões solicitadas. O operador seleciona somente os repositórios do piloto, quando essa opção está disponível. Em seguida, a equipe registra o responsável pela instalação e a data da análise. Depois do piloto, o responsável verifica se a integração continua necessária e remove o acesso se o teste for encerrado. Esse fluxo transforma a descoberta pelo Marketplace em uma decisão controlada de instalação.

| Necessidade | Recurso do GitHub adequado | Relação com a origem |
|---|---|---|
| Encontrar uma extensão | Listagem do Marketplace | Canal de descoberta e configuração |
| Automatizar uma etapa do fluxo de trabalho | GitHub Action | Referenciada pela configuração do fluxo de trabalho |
| Integrar um serviço externo | GitHub App | Instalado com permissões analisadas |

### Marketplace como contexto de aquisição

O Marketplace também pode inserir a compra e a configuração em um fluxo de trabalho conhecido. Uma listagem pode oferecer um plano gratuito ou pago, e uma compra pode estar associada a uma conta. A equipe deve identificar se uma instalação proposta cria uma dependência recorrente ou um compromisso financeiro. O responsável técnico e o responsável pelo orçamento podem ser pessoas diferentes. Registre ambas as responsabilidades antes que um projeto piloto se torne uma integração de produção. O catálogo é útil para comparar as extensões disponíveis, mas não determina o limite de aquisição nem a cadeia de aprovação da organização.

Quem faz a análise também deve distinguir o proprietário da listagem da organização que instala o aplicativo. O fabricante mantém o produto. A organização que instala escolhe o contexto da conta, o escopo dos repositórios e o acesso concedido. Se o fabricante alterar o produto ou os requisitos de permissão, a organização precisa de uma forma de reavaliar a decisão. Um breve registro de inventário pode incluir a listagem, o responsável pela instalação, os repositórios, a finalidade aprovada e a data da análise. Isso facilita o planejamento de futuras remoções ou mudanças de escopo.

### Exemplo de análise de permissões

Suponha que um assistente de pull requests solicite permissão para ler código e escrever comentários em pull requests. Essas permissões podem corresponder ao fornecimento de comentários de revisão em linha. Se também solicitar acesso aos membros da organização ou à administração do repositório, quem faz a análise deve perguntar qual função do produto exige esses recursos. A resposta deve ser específica e documentada. Se a explicação não corresponder à permissão solicitada, pause o processo e procure uma configuração mais restrita ou uma ferramenta alternativa. O entusiasmo de um usuário por um recurso não comprova que o acesso amplo seja necessário.

Algumas integrações solicitam acesso a todos os repositórios porque isso simplifica a configuração. A conveniência deve ser ponderada em relação à exposição. Uma instalação limitada a repositórios selecionados pode reduzir o raio de impacto se um aplicativo for configurado incorretamente ou comprometido. Comece com um repositório piloto, verifique o comportamento esperado e amplie o acesso somente depois que o responsável tiver evidências de que o acesso adicional é necessário. Este é um controle administrativo geral, não uma afirmação de que todos os aplicativos oferecem todas as opções de escopo.

### O contexto da conta é importante

Uma instalação pessoal não é equivalente a uma instalação na organização. O destino da instalação determina quais repositórios e configurações da conta estão no escopo. Em uma organização, uma pessoa pode precisar de autoridade adequada na organização para instalar o aplicativo. As políticas de cobrança e aprovação também podem diferir do uso pessoal. Verifique o seletor de conta antes de concluir a configuração. Um aplicativo correto instalado na conta errada ainda pode criar um problema de acesso ou cobrança.

Para um aplicativo OAuth, a etapa de autorização concede ao aplicativo a capacidade de agir em nome do usuário dentro dos escopos solicitados. Um aplicativo pode ser instalado sem ser autorizado e pode ser autorizado sem estar instalado. Mantenha essa distinção clara ao investigar uma solicitação de integração. Pergunte de quais recursos a integração precisa e se ela está operando como uma instalação ou como um usuário. Isso evita que a equipe trate todas as telas de configuração do Marketplace como se usassem o mesmo modelo de permissões.

:::predict Evidência: um assistente de pull request proposto precisa ler código e escrever comentários de revisão, mas sua página também solicita acesso a membros da organização e administração de repositórios sem necessidade declarada pelo produto. O piloto cobre três repositórios. Qual é a decisão de instalação adequada?
Resposta: pause para verificar o publicador e solicite uma justificativa específica ou uma configuração de permissões mais restrita; depois limite a instalação aprovada aos três repositórios piloto, se houver suporte. Não confunda presença no Marketplace com certificação de segurança.
:::

:::warning Erros comuns
- **Presumir que uma listagem garante segurança.** Analise o fabricante e as permissões antes da instalação.
- **Conceder acesso a todos os repositórios por padrão.** Limite o acesso à tarefa sempre que possível.
- **Confundir instalação com autorização do usuário.** Analise cada etapa de acesso separadamente.
- **Deixar uma integração sem responsável.** Designe uma equipe e uma data de análise.
:::

:::exam-lens Foco do exame
- Identificar o Marketplace como um catálogo de GitHub Apps e Actions.
- Distinguir a instalação do aplicativo da autorização.
- Avaliar o escopo dos repositórios e as permissões solicitadas.
:::

## Resumo

- O Marketplace ajuda as equipes a descobrir extensões do GitHub.
- As listagens não substituem a análise de segurança e de políticas.
- O escopo e as permissões da instalação devem corresponder à tarefa.
- Designe um responsável para analisar o acesso contínuo.
