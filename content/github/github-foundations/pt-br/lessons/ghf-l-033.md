---
id: ghf-l-033
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.3
lang: pt-br
title: Acompanhar as pessoas e organizações por trás dos projetos
summary: Identifique como acompanhar usuários e organizações do GitHub revela atividades públicas e pode ajudar na descoberta contínua de projetos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/exploring-projects-on-github/following-people
  title: Following people
  checked: '2026-12-13'
  expect:
  - receive notifications about their activity
  - public activity on your personal dashboard
- url: https://docs.github.com/en/get-started/exploring-projects-on-github/following-organizations
  title: Following organizations
  checked: '2026-12-13'
  expect:
  - public activity on your personal dashboard
  - currently in public preview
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
Um grupo municipal de TI depende de um kit de ferramentas de acessibilidade de código aberto e de um projeto de registro nativo da nuvem. A equipe precisa de uma maneira simples de perceber atividades públicas de mantenedores e organizações em que confia. Também quer evitar confundir um feed de atualizações com um canal formal de suporte ou de alertas de segurança.
:::

## O que você precisa saber

### O que acontece ao acompanhar
Acompanhar uma pessoa no GitHub permite que um usuário receba notificações sobre as atividades dessa pessoa e descubra projetos nas comunidades dela. O GitHub documenta que as atividades públicas de usuários acompanhados aparecem no painel pessoal de quem os acompanha. Se alguém que o usuário acompanha marcar um repositório público com estrela, o GitHub poderá recomendar esse repositório ao usuário. Portanto, acompanhar é um recurso de descoberta e conscientização, não uma maneira de acessar trabalho privado nem de receber todos os eventos de todos os repositórios.

Acompanhar uma organização pode revelar as atividades públicas dela no painel de quem a acompanha. A documentação do GitHub descreve atividades como novas discussões, patrocínios e repositórios. O recurso de acompanhar organizações está marcado como prévia pública na documentação, o que significa que sua disponibilidade ou seu comportamento podem mudar. As equipes devem confirmar a interface atual antes de criar um procedimento que precise durar muito tempo com base nesse recurso.

Uma relação de acompanhamento é pessoal para o usuário conectado. Ela não inscreve uma empresa inteira, não altera permissões de repositório nem cria uma relação administrativa. Também não torna a pessoa acompanhada responsável por uma solicitação. Se a equipe precisar de uma notificação confiável para um evento específico de repositório, deverá usar as configurações de notificações do repositório ou o processo de monitoramento aprovado pela organização.

### Acompanhar como sinal de descoberta
Acompanhar mantenedores selecionados pode ajudar um aluno a ver os projetos e as comunidades que eles discutem ou para os quais contribuem. Acompanhar uma organização pode oferecer uma visão dos repositórios públicos e das atividades da comunidade dela. Um usuário pode deixar de acompanhar uma conta se as atividades deixarem de ser úteis. Uma lista de contas acompanhadas fácil de gerenciar deve refletir interesses específicos de aprendizado ou operacionais, em vez de todas as contas encontradas.

Os feeds de atividades são seletivos e contextuais. Um painel pode ajudar o usuário a perceber atualizações públicas relevantes, mas não deve ser tratado como um registro de auditoria completo. Antes de agir com base em uma atualização, os usuários devem acessar o repositório ou o perfil para obter contexto. Marcar com estrela, acompanhar ou receber uma recomendação não constitui uma análise de segurança. Um projeto pode estar ativo e ainda assim não atender aos requisitos da organização de licença, suporte ou risco.

### Curadoria pessoal e uso organizacional
Um membro da equipe pode manter uma lista pessoal de contas acompanhadas para aprendizado. Uma equipe de plataforma pode compartilhar uma lista escrita de organizações de origem para monitorar, mas o feed pessoal de cada membro continua sendo uma experiência separada. Para garantir continuidade, registre os projetos importantes em um inventário de dependências pertencente à equipe e defina quem analisa versões e avisos de segurança. Esse inventário é mais duradouro do que depender do painel de um único funcionário.

Acompanhar também é diferente de marcar com estrela. Acompanhar uma pessoa ou organização revela as atividades dessa conta. Marcar um repositório ou tópico com estrela o salva e pode ajudar a descobrir trabalhos relacionados. Os usuários podem combinar as duas ações: acompanhar mantenedores para ver as atividades e marcar repositórios com estrela para revisitá-los. Cada ação ajuda na descoberta; nenhuma substitui inscrições em issues, um processo de vulnerabilidades ou a aprovação interna.

## Como funciona na prática

O líder da equipe identifica duas contas de mantenedores e uma organização associada ao software usado pela equipe. Cada engenheiro analisa os perfis e confirma que são as contas pretendidas. Na página do perfil, o engenheiro seleciona Acompanhar. Para a organização, o engenheiro acessa a página dela e usa o controle Acompanhar se o recurso estiver disponível para a conta.

Em seguida, a equipe diferencia o feed pessoal dos controles operacionais. Um engenheiro marca o repositório do kit de ferramentas com estrela como lembrete para avaliá-lo durante a próxima revisão da plataforma. O responsável pela dependência se inscreve nas notificações relevantes do repositório usando os controles de notificação do próprio repositório. Um processo interno separado verifica os avisos de segurança do fabricante e valida as novas versões antes da implantação.

Uma breve nota de revisão pode registrar o objetivo sem transformar o acompanhamento em política:

```text
Account: upstream-tooling
Follow reason: observe public project announcements
Repository to assess: accessibility-toolkit
Operational owner: Web Platform
Release review: dependency update process
Security monitoring: approved advisory workflow
```

Quando o painel exibe um novo repositório ou uma discussão, o engenheiro abre a página original e verifica a data, o autor e a relevância. Se o item tratar de um recurso planejado, o engenheiro poderá ler a discussão e decidir se participa. Se parecer tratar de uma vulnerabilidade, o engenheiro a verificará por meio das informações oficiais de avisos ou versões do projeto e do processo de segurança da organização. O feed serve de estímulo para investigar, não como evidência conclusiva.

## Comparação

| Recurso | O que revela ou armazena | Uso típico |
|---|---|---|
| Acompanhar uma pessoa | Atividades públicas e descoberta de projetos relacionados | Acompanhar o trabalho público de um mantenedor |
| Acompanhar uma organização | Atividades públicas da organização em um painel pessoal | Perceber repositórios e atividades da comunidade |
| Marcar um repositório com estrela | Repositório ou tópico salvo | Revisitar trabalhos e descobrir projetos relacionados |
| Notificações do repositório | Eventos de repositórios selecionados | Acompanhar trabalhos relevantes para um projeto específico |
| Inventário interno de dependências | Registro pertencente à equipe e responsabilidade pela revisão | Gerenciar decisões operacionais e de segurança |

:::predict Evidência: uma pessoa engenheira segue o mantenedor de um kit de ferramentas de acessibilidade e vê uma publicação pública no painel, enquanto a equipe precisa de um alerta confiável para um lançamento de segurança do repositório. O que o feed comprova e onde a equipe deve definir o alerta?
Resposta: o feed oferece conhecimento seletivo de atividade pública, não um registro completo de eventos nem um alerta formal de segurança. Use as configurações de notificação do repositório ou o processo de monitoramento aprovado e registre o projeto no inventário de dependências da equipe.
:::

```oca-lab
{
  "id": "ghf-l-033-follow-vs-monitor",
  "type": "branch",
  "title": "Usar descoberta pessoal sem perder alertas operacionais",
  "prompt": "Use as evidências sintéticas do painel e do lançamento para distinguir conhecimento geral de monitoramento confiável.",
  "start": "dashboard-signal",
  "nodes": {
    "dashboard-signal": {
      "prompt": "Uma pessoa da equipe segue o mantenedor de um kit de ferramentas de acessibilidade e vê um item de atividade pública no painel. A equipe pergunta se isso prova que todo lançamento de segurança será percebido. Qual é a interpretação correta?",
      "choices": [
        {
          "label": "Trate o item do painel como prova de que a empresa está inscrita em todos os eventos de segurança desse projeto.",
          "verdict": "avoid",
          "outcome": "A equipe confunde um feed pessoal com um controle de monitoramento de toda a organização.",
          "explain": "Seguir alguém pertence ao usuário conectado e não é um fluxo completo de eventos."
        },
        {
          "label": "Trate isso como conhecimento pessoal seletivo, abra o repositório para obter contexto e não considere o feed um canal completo de auditoria ou alertas.",
          "verdict": "best",
          "outcome": "A equipe usa o painel para descoberta sem criar expectativas operacionais irreais.",
          "explain": "Seguir pode mostrar atividade pública, mas não entrega todos os eventos do repositório.",
          "next": "reliable-alert"
        }
      ]
    },
    "reliable-alert": {
      "prompt": "A dependência é importante para os negócios, e a equipe precisa revisar lançamentos de segurança com confiabilidade mesmo quando a pessoa está ausente. O que deve estabelecer?",
      "choices": [
        {
          "label": "Inclua o projeto em um inventário de dependências mantido pela equipe, nomeie um revisor de lançamentos e use notificações do repositório ou o processo de monitoramento aprovado para os eventos necessários.",
          "verdict": "best",
          "outcome": "A responsabilidade e os alertas continuam mesmo que o painel de uma pessoa mude.",
          "explain": "O inventário e o processo aprovado oferecem continuidade além da curadoria pessoal."
        },
        {
          "label": "Peça ao mantenedor que publique toda atualização de segurança e use o painel da pessoa seguida como único registro.",
          "verdict": "avoid",
          "outcome": "A equipe depende de um feed pessoal seletivo e de uma obrigação do mantenedor que não foi acordada.",
          "explain": "Seguir alguém não cria compromisso de serviço nem garante notificações completas."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tratar um feed pessoal como uma inscrição da empresa.** A relação de acompanhamento de cada usuário é pessoal; documente separadamente as responsabilidades da equipe.
- **Presumir que todos os eventos do projeto serão exibidos.** Use notificações do repositório e monitoramento formal para os sinais necessários.
- **Tratar recomendações como endossos.** Avalie licença, segurança, manutenção e adequação de forma independente.
- **Confundir acompanhamento com marcação com estrela.** Acompanhar diz respeito às atividades da conta; estrelas salvam repositórios ou tópicos.
- **Confiar em um recurso de prévia como se fosse um controle fixo.** Consulte a documentação atual, pois o comportamento da prévia pode mudar.
:::

:::exam-lens Foco no exame
- Explique como acompanhar pessoas revela atividades públicas e ajuda na descoberta de projetos.
- Identifique as atividades de organizações que podem aparecer em um painel pessoal.
- Diferencie acompanhar usuários e organizações de marcar repositórios com estrela.
- Reconheça que acompanhar não concede acesso nem substitui notificações do repositório e o monitoramento formal.

### Gerenciamento de sinais e atenção
Uma lista útil de contas acompanhadas é seletiva. Se um engenheiro acompanhar dezenas de contas sem um interesse claro, ficará mais difícil analisar as atividades do painel. A equipe pode remover periodicamente contas que não estejam mais relacionadas aos objetivos de aprendizado ou às dependências mantidas. Isso é curadoria pessoal, não uma revisão de acesso: deixar de acompanhar não remove permissões de repositório, revoga tokens nem altera a participação na organização.

Para garantir continuidade operacional, registre o projeto de origem específico e a função da equipe responsável por analisar as alterações. O feed de atividades da conta pode ajudar essa pessoa a perceber um anúncio, mas outra pessoa deve conseguir dar continuidade ao trabalho com base no inventário de dependências e no processo de monitoramento estabelecido. Essa divisão mantém a descoberta conveniente e deixa as responsabilidades de resposta necessárias nos sistemas que a equipe realmente controla.
:::

## Resumo

- Acompanhar pessoas revela as atividades públicas delas e pode apresentar projetos de suas comunidades.
- Acompanhar organizações pode revelar as atividades organizacionais públicas em um painel pessoal.
- Estrelas salvam repositórios e tópicos para descoberta posterior.
- Listas de contas acompanhadas são ferramentas pessoais de descoberta, não canais completos de auditoria ou de alertas de segurança.
- As equipes devem manter as responsabilidades operacionais e as notificações necessárias em processos duradouros.
