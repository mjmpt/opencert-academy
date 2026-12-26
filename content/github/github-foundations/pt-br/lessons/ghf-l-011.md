---
id: ghf-l-011
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.4
lang: pt-br
title: Leia os sinais de atividade e visibilidade do repositório
summary: Interpretando dados de atividade do repositório.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/viewing-activity-and-data-for-your-repository/about-repository-graphs
  title: About repository graphs (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Repository graphs help you view and analyze data for your repository.
- url: https://docs.github.com/en/repositories/viewing-activity-and-data-for-your-repository/viewing-traffic-to-a-repository
  title: Viewing repository traffic (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Anyone with push access to a repository can view its traffic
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
Uma equipe de plataforma está decidindo se deve adotar um repositório público de utilitários e se os mantenedores estão respondendo a defeitos. Um gerente vê um alto número de estrelas e presume que o projeto é mantido ativamente. Antes de tomar uma decisão de suporte, a equipe precisa separar popularidade, tráfego, atividade de contribuição e sinais de dependência.
:::

## O que você precisa saber

### Os gráficos do repositório respondem a perguntas diferentes

Os gráficos do repositório apresentam dados sobre o tráfego, os projetos dependentes, os colaboradores, os commits, os forks e a rede do repositório. Essas visualizações ajudam um mantenedor a entender quem usa um projeto e como a atividade muda. Elas são evidências para investigação, não uma única pontuação de integridade. Um gráfico de commits pode mostrar contribuições, enquanto uma visualização de tráfego pode mostrar visitas ou clones. Nenhum dos dois comprova que uma versão é segura ou que um problema receberá uma resposta em tempo hábil.

A disponibilidade depende da visibilidade do repositório e do plano. O GitHub documenta os gráficos Pulse, Contributors, Traffic, Commits, Code frequency e Network como disponíveis somente para repositórios públicos no GitHub Free. Outros gráficos de repositório estão disponíveis em todos os repositórios. O GitHub Pro, Team e Enterprise Cloud oferecem todos os gráficos de repositório para repositórios públicos e privados. Confirme o acesso na organização em questão antes de prometer um painel a uma parte interessada.

Alguns dados sobre colaboradores, commits e frequência de código só estão disponíveis quando um repositório tem menos de 10.000 commits. Esse limite importa ao interpretar um gráfico ausente. A ausência de uma visualização não é necessariamente evidência de ausência de atividade. Ela pode refletir o tamanho do repositório, a visibilidade, o plano ou as permissões.

### As métricas são sinais, não conclusões

Uma estrela é uma expressão simples de interesse. Ela não mostra que quem marcou o repositório com estrela implantou o software, revisou o código ou oferecerá suporte a ele. A contagem de forks pode indicar cópia ou experimentação, mas os forks podem estar desatualizados. Os dados de tráfego e de clones fornecem uma janela limitada dos padrões de acesso; não identificam todos os usos posteriores. O volume de commits informa algo sobre as alterações no repositório, mas uma contagem alta pode incluir atualizações geradas ou manutenção de rotina.

Use vários sinais e relacione cada um à decisão. Para adoção operacional, analise versões recentes, problemas abertos e fechados, padrões de resposta, avisos de segurança e a política de suporte documentada do projeto. Os gráficos do repositório podem indicar onde procurar. Eles não substituem uma análise de risco nem a confirmação direta de um mantenedor.

### Insights e painéis têm significados distintos

A palavra “insights” pode se referir genericamente aos dados do repositório, enquanto o GitHub também documenta uma experiência de Repository Insights para repositórios pertencentes a organizações. Essa experiência mostra a atividade de pull requests e os resultados das revisões de código do Copilot, ajudando a identificar lacunas na cobertura de revisão e oportunidades para melhorar as práticas de revisão. Os pré-requisitos e requisitos de acesso são diferentes dos aplicáveis à disponibilidade geral dos gráficos. Verifique o recurso específico em vez de presumir que todos os repositórios têm o mesmo painel.

Um painel de métricas pode incluir visualizações definidas pela organização. O objetivo do exame menciona painéis de métricas e insights de dependências junto com a visibilidade do repositório. Considere-os formas de examinar sinais sobre uso, contribuições e dependências. Um insight de dependência pode ajudar uma equipe a identificar quais softwares dependem de determinado componente ou quais pacotes ele usa, mas não comprova que uma dependência foi aprovada, corrigida ou é segura. Consulte o escopo e a definição dos dados do painel específico.

### Compare antes de interpretar

| Sinal ou visualização | O que pode ajudar a responder | O que não pode estabelecer por si só |
|---|---|---|
| Tráfego | As pessoas visitam ou clonam o repositório? | Quem implantou o código ou por quê |
| Colaboradores e commits | Quem contribuiu e quando as alterações foram incorporadas | Qualidade, profundidade da revisão ou suporte futuro |
| Forks e rede | Como as cópias do repositório se relacionam | Se as cópias continuam atualizadas |
| Estrelas | Há interesse visível? | Adoção em produção ou integridade do projeto |
| Dados de dependências | Quais pacotes ou projetos se conectam ao repositório | Se um componente atende à política |
| Insights de pull requests | Onde a atividade ou a cobertura de revisão pode exigir atenção | Se todas as alterações estão corretas |

## Como funciona na prática

A equipe do gerente avalia `edge-probe`, uma ferramenta pública usada para testar endpoints de rede. O gerente apresenta 2.000 estrelas como prova de confiabilidade. O engenheiro de plataforma abre a guia **Insights** do repositório e primeiro verifica quais visualizações estão disponíveis. Ele analisa o tráfego, os colaboradores, os commits, os forks e o gráfico de rede, em vez de tratar um único número como resultado.

Em seguida, a equipe define a decisão: pode depender dessa ferramenta durante uma interrupção regional? O engenheiro verifica se os commits recentes representam manutenção significativa, analisa as notas de versão e os padrões de resposta a problemas e verifica se as vulnerabilidades relatadas têm um caminho para correção. O tráfego pode indicar interesse atual, mas não comprova que a versão exata da equipe tem suporte. Uma rede de forks pode revelar trabalhos relacionados, mas a equipe precisa identificar qual cópia é a fonte oficial.

A equipe registra observações com datas e links para as fontes. Por exemplo, “o tráfego aumentou após a versão de abril” é uma observação delimitada. “O projeto é confiável porque o tráfego é alto” é uma conclusão sem respaldo. Se um gráfico desejado não estiver disponível, o engenheiro verifica a visibilidade do repositório, o plano, as permissões e a condição documentada de disponibilidade para menos de 10.000 commits antes de abrir uma questão sobre o produto.

Para um repositório pertencente a uma organização, a equipe verifica separadamente se o recurso Repository Insights está habilitado e se os pré-requisitos de acesso foram atendidos. A atividade de pull requests e os resultados das revisões de código do Copilot podem ajudar a equipe a encontrar lacunas na cobertura de revisão. Eles não medem a taxa de incidentes em produção. O painel deve estar vinculado a uma melhoria de processo específica, como designar revisores para caminhos de código sem responsável.

### Uma nota prática sobre evidências

Uma nota de avaliação útil distingue dados observados, interpretação e acompanhamento. Registre o período e a visualização usados. Evite comparar uma janela curta de tráfego com um ano de histórico de commits como se fossem equivalentes. Se um projeto tiver pouco tráfego, mas uma base estável de usuários internos, evidências diretas de responsabilidade podem ser mais relevantes. Se houver muitas estrelas, mas as versões e respostas tiverem parado, a popularidade não deve ocultar o risco de manutenção.

O mesmo método se aplica a um repositório interno. Um painel pode identificar uma queda repentina nas contribuições ou um acúmulo de revisões. Pergunte o que mudou, quem é responsável pelo fluxo de trabalho e quais registros podem confirmar a causa. As métricas são úteis quando levam a uma pergunta verificável. Elas se tornam enganosas quando uma equipe combina vários sinais diferentes em uma única classificação sem explicar as definições.

:::predict O repositório recebeu o dobro de commits este mês, mas a fila de suporte ainda contém os mesmos incidentes não resolvidos. O mantenedor pode informar que a velocidade de resolução dobrou?
Não. A contagem de commits descreve atividade. Compare o tempo entre a entrada do incidente e sua resolução verificada para incidentes semelhantes em períodos equivalentes. Vários commits podem contribuir para uma única correção.
:::

:::warning Erros comuns
- **Tratar estrelas como adoção ou qualidade.** Use também evidências de atividade, suporte, versões e segurança.
- **Presumir que todos os gráficos existem em todos os repositórios.** Verifique a visibilidade, o plano, as permissões e os limites documentados.
- **Interpretar dados ausentes como atividade zero.** Confirme se o gráfico está disponível para esse repositório.
- **Tratar todas as páginas Insights como o mesmo recurso.** Diferencie os gráficos gerais de Repository Insights da organização.
- **Usar métricas sem período ou definição.** Registre o escopo e o período antes de comparar.
:::

:::exam-lens Foco no exame
- Relacione os dados de tráfego, colaboradores, commits, forks e rede às perguntas que podem responder.
- Reconheça as restrições de visibilidade do repositório e do plano para a disponibilidade dos gráficos.
- Explique por que estrelas e métricas de atividade são indicadores, não provas da qualidade do projeto.
- Diferencie os gráficos gerais do repositório de Repository Insights da organização.
:::

## Resumo

- Os gráficos do repositório ajudam a analisar tráfego, contribuições, commits, forks e dependências.
- A disponibilidade depende da visibilidade, do plano e, às vezes, do tamanho do repositório.
- Métricas de popularidade não comprovam suporte, segurança ou adoção em produção.
- Use vários sinais e registre o escopo deles antes de tomar uma decisão.
- Repository Insights tem requisitos de acesso próprios e informações sobre revisão de pull requests.
