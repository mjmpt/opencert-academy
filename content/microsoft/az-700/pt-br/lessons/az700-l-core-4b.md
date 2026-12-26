---
id: az700-l-core-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: pt-br
title: Aplique proteção contra DDoS e avalie as constatações de segurança de rede
summary: Verifique o escopo da proteção contra DDoS e diferencie a telemetria de ataques das recomendações de postura do Defender for Cloud e
  dos caminhos de ataque modelados.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
  title: Azure DDoS Protection overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides enhanced DDoS mitigation features to defend against DDoS attacks
- url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/secure-score-security-controls
  title: Secure score and security controls (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - The secure score aggregates security findings into a single score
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
Um serviço público de venda de ingressos recebe um grande volume de tráfego de entrada durante um evento agendado. A equipe de rede precisa confirmar se a proteção contra DDoS está configurada, onde consultar a telemetria de ataques e como priorizar constatações separadas do Defender for Cloud sobre recursos de rede expostos. O gerente de segurança quer evidências que diferenciem a mitigação de ataques das recomendações de postura.
:::

## O que você precisa saber

### A proteção contra DDoS é um controle de disponibilidade

O Azure DDoS Protection ajuda a proteger recursos públicos em redes virtuais contra ataques distribuídos de negação de serviço. O DDoS Network Protection é associado a uma rede virtual e protege os recursos de IP público elegíveis nessa rede. O plano de proteção e a associação à rede precisam fazer parte do projeto. A existência de um endpoint público, por si só, não demonstra que a proteção pretendida está ativa.

A proteção contra DDoS se concentra na disponibilidade durante ataques à camada de rede. Ela não é um firewall de aplicativo, um controle de identidade nem substitui um projeto seguro de aplicativo. Um firewall de aplicativo Web aborda ameaças da camada de aplicativo HTTP por meio de suas próprias políticas e regras. Os grupos de segurança de rede filtram o tráfego de acordo com as regras configuradas. Esses serviços atuam em diferentes camadas de ameaças e podem ser usados em conjunto.

Quando a proteção está habilitada, o Azure monitora padrões de tráfego e aplica a mitigação quando detecta um ataque. Os operadores devem saber qual rede virtual e quais recursos de IP público estão no escopo, como consultar a telemetria de ataques e os relatórios de mitigação, e quem recebe os alertas. Um exercício de simulação deve validar os contatos de incidentes e as etapas de resposta da equipe de aplicativos. Não confunda um plano configurado com um processo de resposta a incidentes testado.

### Interprete as constatações do Defender for Cloud como evidências de postura

O Microsoft Defender for Cloud fornece recomendações e contexto de postura de segurança em recursos de nuvem. O Secure Score resume a postura em relação a recomendações e controles de segurança. Uma recomendação relacionada à rede aponta uma lacuna de configuração ou uma oportunidade de melhoria. Ela não significa que esteja ocorrendo um ataque DDoS ativo. Priorize uma recomendação considerando a exposição, a criticidade para os negócios, a explorabilidade e o impacto da correção; depois, atribua um responsável e uma data de conclusão.

A análise de caminhos de ataque identifica caminhos que podem permitir que um invasor alcance um recurso de alto valor, combinando condições de segurança relevantes. O caminho ajuda as equipes a entender como um problema de configuração contribui para o risco. Revise os nós e as arestas, valide se os recursos e as relações estão atualizados e identifique a correção específica que interrompe o caminho. Um caminho de ataque é resultado de uma análise de risco, não uma evidência de que um invasor percorreu esse caminho.

O Cloud Security Explorer permite que as equipes de segurança consultem e investiguem a postura de segurança na nuvem e as relações entre recursos. Use-o para identificar recursos que correspondam a uma questão de risco, como ativos expostos publicamente que estejam conectados a dados confidenciais. Ele complementa as recomendações e os caminhos de ataque ao permitir a descoberta e a investigação de recursos. Valide o escopo, a seleção da assinatura e as permissões antes de interpretar um resultado vazio como prova de que nenhum recurso está exposto.

### Mantenha os sinais operacionais separados

A telemetria de DDoS responde se a proteção detectou ou mitigou um ataque e como o recurso protegido se comportou. As recomendações do Defender respondem se a configuração de um recurso atende a um controle de segurança ou a uma prática recomendada. Os caminhos de ataque mostram uma rota modelada por condições que podem aumentar o risco. O Cloud Security Explorer permite consultar relações de postura. Essas são perspectivas de segurança relacionadas, mas suas evidências e ações de resposta são diferentes.

Um fluxo operacional sólido vincula cada constatação ao responsável pelo controle. A equipe de operações de rede é responsável pelo escopo da proteção, pela telemetria e pela resposta de disponibilidade. A equipe de segurança na nuvem é responsável pela triagem da postura e pela priorização de riscos. O responsável pelo aplicativo valida o impacto para os usuários e a recuperação. Cada equipe deve usar registros de data e hora, identificadores de recursos e referências de incidentes para correlacionar evidências, sem tratar uma alteração na pontuação como um alerta de indisponibilidade.

## Como funciona na prática

Antes do lançamento da venda de ingressos, a empresa faz o inventário dos recursos de IP público que atendem ao aplicativo. O engenheiro de rede verifica se a VNet relevante está associada à configuração pretendida do DDoS Network Protection e se os recursos de IP público estão no escopo. A equipe confirma o acesso às visualizações de monitoramento e testa o fluxo de alertas com uma notificação que não seja de produção. O runbook do evento identifica as pessoas que examinarão a telemetria de ataques e se comunicarão com a equipe de aplicativos.

Durante um evento de tráfego, o operador verifica os dados de monitoramento de DDoS e os sinais de integridade do serviço para os recursos protegidos. Se houver registro de mitigação, o registro do incidente inclui o IP público afetado, os horários de início e término, o impacto observado e os detalhes da mitigação. Os logs do aplicativo e a telemetria própria do WAF ajudam a determinar se as solicitações legítimas também foram afetadas. A proteção contra DDoS de rede não explica todas as respostas 5xx nem toda lentidão do aplicativo.

Em uma revisão separada de postura, o Defender for Cloud exibe uma recomendação de rede para um endpoint de gerenciamento exposto de forma mais ampla do que o necessário. O responsável pela revisão verifica o escopo, o proprietário e o caminho de correção. Um caminho de ataque conecta esse endpoint a uma carga de trabalho confidencial por meio de uma relação de identidade ou de rede. A equipe remove a exposição desnecessária, valida que o caminho não está mais presente e registra o status da recomendação. A correção deve ser testada quanto ao impacto operacional antes de ser implantada em produção.

Para uma pesquisa mais ampla, um analista de segurança consulta o Cloud Security Explorer em busca de recursos que correspondam a uma condição de exposição definida. O analista registra os critérios da consulta e o escopo da assinatura e, em seguida, valida resultados representativos em relação à configuração do recurso. Assim, evita tirar conclusões excessivas com base em uma consulta que omitiu uma assinatura ou usou uma condição restrita demais.

| Fonte de evidência | O que pode comprovar | Responsável pela resposta |
| --- | --- | --- |
| Monitoramento de DDoS e relatórios de mitigação | Atividade de proteção e recurso público afetado durante um evento | Operações de rede |
| Secure Score do Defender for Cloud | Recomendações de postura e status dos controles de segurança | Segurança na nuvem e responsável pelo recurso |
| Análise de caminhos de ataque | Um caminho modelado que aumenta o risco para um recurso | Arquitetura de segurança e responsáveis ao longo do caminho |
| Cloud Security Explorer | Recursos e relações que correspondem a uma consulta de investigação | Analista de segurança na nuvem |
| Logs do WAF | Inspeção de solicitações na camada de aplicativo e resultados das regras | Segurança de aplicativos |

:::predict Um IP público de aplicação pertence a uma VNet associada ao DDoS Network Protection, mas o Defender for Cloud também mostra uma recomendação e um caminho de ataque até uma carga de trabalho sensível. Isso comprova um ataque ativo? O que cada equipe deve verificar?
Não. A evidência de um evento ativo na camada de rede vem da telemetria de monitoramento e mitigação de DDoS. A recomendação descreve uma lacuna de postura, enquanto o caminho de ataque modela condições conectadas que poderiam aumentar o risco. A equipe de operações de rede deve confirmar o escopo da VNet protegida e do recurso público e examinar a telemetria do período do incidente. A equipe de segurança na nuvem deve validar a recomendação, os nós do caminho, as relações entre recursos e o escopo da assinatura, e então atribuir uma correção direcionada. A pessoa responsável pela aplicação deve correlacionar o impacto no serviço com os logs da aplicação e do WAF. Uma descoberta de postura pode exigir correção rápida mesmo sem ataque ativo, mas não deve ser apresentada como prova de comprometimento. Após uma alteração de configuração controlada, confirme se o caminho modelado desapareceu e se o serviço continua saudável.
:::
```oca-lab
{
  "id": "az700-core4b-risk-triage-v1",
  "type": "branch",
  "title": "Triar evidências de risco de rede",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Um caminho de ataque do Defender for Cloud nomeia um endpoint público de gerenciamento e uma carga de trabalho sensível. O que verificar antes de chamar isso de incidente?",
      "choices": [
        {
          "label": "Declarar comprometimento apenas com base no resultado do caminho.",
          "verdict": "avoid",
          "outcome": "A alegação de incidente não tem suporte de evidência de execução.",
          "explain": "Uma relação modelada não prova que um invasor a utilizou."
        },
        {
          "label": "Validar os recursos atuais, as relações e o escopo da assinatura.",
          "verdict": "best",
          "outcome": "A equipe saberá se o caminho modelado ainda se aplica.",
          "explain": "A análise de caminho de ataque modela condições de risco e não comprova que alguém percorreu o caminho.",
          "next": "signal"
        }
      ]
    },
    "signal": {
      "prompt": "O caminho foi confirmado e o serviço relata um pico de tráfego. Que evidência as operações de rede devem usar para avaliar a atividade de mitigação de DDoS?",
      "choices": [
        {
          "label": "Revisar a telemetria de monitoramento e mitigação de DDoS para o IP público protegido e o período em questão.",
          "verdict": "best",
          "outcome": "A equipe pode avaliar a atividade de proteção e o impacto nos recursos.",
          "explain": "A telemetria de DDoS informa a detecção e mitigação na camada de rede para os recursos no escopo."
        },
        {
          "label": "Usar o Secure Score como sinal de ataque em tempo real.",
          "verdict": "avoid",
          "outcome": "A evidência de postura está sendo confundida com telemetria de execução.",
          "explain": "O Secure Score resume recomendações e o estado dos controles."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Tratar a proteção contra DDoS como um firewall de aplicativo Web. Eles atuam em diferentes camadas de tráfego e geram sinais diferentes.
- Presumir que todos os IPs públicos da assinatura estão protegidos. Verifique a associação à VNet e o escopo dos recursos.
- Interpretar uma recomendação do Defender como evidência de um ataque ativo. Ela relata a postura, não o tráfego de ataques em tempo real.
- Tratar um caminho de ataque como prova de comprometimento. Ele modela relações de risco e requer validação e correção.
- Interpretar um Secure Score mais alto como prova de que um serviço está íntegro. Postura e disponibilidade em tempo de execução são medidas diferentes.
- Confiar em um resultado vazio do Cloud Security Explorer sem verificar o escopo da consulta e as permissões.
:::

:::exam-lens Foco no exame
- Selecione o DDoS Network Protection para proteger a disponibilidade na camada de rede dos recursos públicos incluídos no escopo.
- Diferencie a mitigação de DDoS da inspeção do WAF e da filtragem dos NSGs.
- Interprete o Secure Score e as recomendações como evidências de postura.
- Use a análise de caminhos de ataque para entender condições de risco interligadas, não para afirmar que houve comprometimento.
- Use o Cloud Security Explorer para consultar relações entre recursos e verificar o escopo da pesquisa.
:::

## Resumo

- A proteção contra DDoS atua contra ataques à disponibilidade na camada de rede dos recursos incluídos no escopo.
- WAF, NSGs e proteção contra DDoS abrangem controles e evidências diferentes.
- As recomendações e o Secure Score do Defender for Cloud descrevem a postura de segurança.
- Os caminhos de ataque modelam relações de risco e orientam correções direcionadas.
- O Cloud Security Explorer permite investigar recursos e suas relações dentro de um escopo definido.
