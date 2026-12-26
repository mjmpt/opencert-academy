---
id: awsscs-l-017
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: pt-br
title: Opere regras de borda com registro em log e alterações controladas
summary: Use logs, métricas e ações de regras em etapas do AWS WAF para solucionar problemas de segurança de borda sem perder evidências ou disponibilidade.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/logging.html
  title: Logging AWS WAF protection pack traffic
  checked: '2026-12-13'
  expect:
  - detailed information about traffic that is analyzed by your web ACL
  - CloudWatch Logs log group
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
  title: Testing and tuning your AWS WAF protections
  checked: '2026-12-13'
  expect:
  - test and tune it in a staging or testing environment
  - count mode with your production traffic
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - propagation time can be from a few seconds to a number of minutes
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
Um serviço de agendamento de consultas médicas colocou sua API pública atrás do CloudFront e associou uma ACL da web do AWS WAF. Após ativar um grupo de regras gerenciadas, parte dos clientes móveis recebe respostas 403 intermitentes, enquanto a origem informa respostas bem-sucedidas para muitas outras chamadas. O engenheiro de segurança de plantão precisa de evidências que relacionem a decisão na borda a uma regra, uma solicitação e à versão afetada antes de alterar a aplicação das regras.
:::

## O que você precisa saber

### Evidências dos logs do WAF

O registro em log do AWS WAF pode fornecer informações detalhadas sobre o tráfego analisado por uma ACL da web. Os registros incluem quando o WAF recebeu uma solicitação, detalhes da solicitação e as regras que corresponderam. Os destinos incluem um grupo de logs do Amazon CloudWatch Logs, um bucket do Amazon S3 ou um fluxo de entrega do Amazon Data Firehose. Escolha o destino de acordo com a forma como a equipe pesquisa, retém e encaminha os dados de segurança. Um pipeline central de análise pode favorecer um fluxo ou bucket, enquanto consultas operacionais imediatas podem favorecer o CloudWatch Logs.

O registro em log e a amostragem de solicitações são caminhos de coleta separados. A configuração de registro em log do WAF afeta os logs do WAF, e a redação de campos para o registro em log não controla automaticamente a amostragem de solicitações nem a coleta do Security Lake. As configurações de proteção de dados controlam exclusões ou mascaramento nos mecanismos de coleta pertinentes. Antes de ativar a coleta, identifique os campos sensíveis das solicitações, a política de acesso, a retenção e as cópias posteriores. Um destino de logs com permissões amplas pode expor tokens, dados pessoais ou identificadores de sessão mesmo quando o aplicativo está protegido de outras formas.

### Diagnosticar uma solicitação bloqueada

Comece com um horário visível para o cliente, nome do host, caminho, método e identificador da solicitação, se disponível. Correlacione essas evidências com os logs do WAF e do CloudFront e, em seguida, examine a regra terminante e o grupo de regras correspondente. Compare a solicitação com uma solicitação bem-sucedida conhecida da mesma versão do cliente. Procure diferenças nos cabeçalhos, na estrutura do corpo, na codificação ou no tamanho da solicitação. Uma resposta 403, por si só, não identifica se foi produzida pelo WAF, pela origem ou por outra camada.

Métricas e solicitações amostradas ajudam a identificar tendências, mas não substituem logs completos. A amostragem oferece uma visão das solicitações avaliadas. Os logs dão suporte a investigações detalhadas quando estão ativados e são entregues. Se uma equipe ativa o registro em log após um incidente, as solicitações anteriores não são reconstruídas pela configuração posterior. Crie uma linha de base antes de alterar a aplicação das regras e preserve o período necessário para a resposta a incidentes.

### Ajustar e implantar uma correção

A AWS recomenda validar as alterações em preparação ou teste e, em seguida, usar o modo de contagem com tráfego de produção antes de ativá-las. O modo de contagem é útil para estimar o impacto, mas não prova que todos os fluxos de trabalho dos usuários estão seguros. Execute fluxos representativos e compare as correspondências contabilizadas com o comportamento do aplicativo. Se um grupo de regras gerenciadas sinalizar uma solicitação legítima, investigue a regra exata e o componente da solicitação. Escolha uma exclusão restrita ou uma condição de redução de escopo e repita a validação.

As alterações em ACLs da web e recursos relacionados podem levar de segundos a minutos para se propagar, com diferenças temporárias entre locais. Durante uma implantação, mantenha a configuração anterior conhecida como correta e defina o gatilho para reversão. Se o comportamento variar por região geográfica ou persistir após uma alteração, considere a propagação e o comportamento do cache, mas use logs e identificadores de solicitação em vez de presumir que um deles seja a causa. A reversão é outra atualização de configuração e também exige verificação.

### Proteger o caminho dos logs

Os logs devem dar suporte à investigação sem se tornarem uma segunda fonte de exposição de dados. Restrinja as permissões de gravação ao serviço de entrega e as permissões de leitura às funções de analista aprovadas. Use uma retenção alinhada à resposta a incidentes e à política da organização. Evite inserir registros brutos de log em chamados ou conversas quando contiverem valores sensíveis. Quando houver redação ou proteção de dados, verifique o comportamento no caminho real de coleta. Revise também o acesso a exportações e sistemas de análise, pois os dados podem sair do destino original.

| Fonte de evidências | Uso | Limitação a lembrar |
|---|---|---|
| Logs do WAF | Detalhes da solicitação e regras correspondentes quando o registro em log está ativado | Não recria eventos anteriores ao início do registro em log |
| Amostragem de solicitações | Visão rápida de solicitações avaliadas selecionadas | A amostragem não é um histórico completo de eventos |
| Logs do CloudFront | Contexto das solicitações do visualizador e da distribuição | Por si só, não explica a avaliação da regra do WAF |
| Logs do aplicativo | Resultado do manipulador e erros no nível do aplicativo | Solicitações bloqueadas antes de chegar à origem podem estar ausentes |

## Como funciona na prática

O engenheiro de plantão abre o incidente com três exemplos: uma solicitação com falha e duas solicitações bem-sucedidas da mesma versão móvel. Ele normaliza os horários para UTC e registra o nome do host da distribuição, o caminho, o método e os identificadores das solicitações. No destino de registro em log do WAF, localiza os registros correspondentes e identifica uma regra gerenciada terminante. As solicitações com falha incluem uma ordem e um padrão de valores de cabeçalho que a regra trata de forma diferente. Os logs do aplicativo não mostram uma solicitação correspondente, o que é compatível com a decisão na borda ter ocorrido antes do processamento na origem.

O engenheiro verifica se a regra está no modo de contagem ou bloqueio e confirma que a ACL está associada à distribuição pretendida. Ele compara o mesmo tráfego em preparação e, após análise, adiciona uma exclusão restrita para a regra identificada e o caminho específico da API. Ele não exclui o grupo gerenciado inteiro. Com a regra ajustada no modo de contagem, a equipe reproduz fluxos de trabalho sintéticos aprovados e monitora as contagens em produção durante um período representativo de tráfego.

Depois que as evidências mostram que o falso positivo está contido, a equipe ativa a ação pretendida em uma janela de alteração. Monitora os logs do WAF, as respostas do CloudFront, as taxas de erro do aplicativo e os relatos de clientes. Mantém pronta a definição antiga da ACL para reversão e considera o atraso de propagação. O registro do incidente inclui a regra correspondente, amostras de solicitações com valores sensíveis removidos, a revisão da configuração e o horário em que o comportamento foi confirmado na borda.

Para operações recorrentes, crie um alarme em torno de uma métrica significativa, como um aumento inesperado de solicitações bloqueadas, mas associe-o a um manual operacional que indique os logs e os caminhos afetados. Um aumento súbito pode ser um ataque, um defeito em uma versão do cliente ou a implantação de uma regra. A resposta deve classificar essas causas antes de ampliar as condições de permissão. Os limites dos alertas devem refletir o tráfego normal do serviço e um objetivo de resposta acordado.

:::predict Clientes móveis recebem respostas 403 intermitentes depois que um grupo de regras gerenciadas foi habilitado, enquanto algumas chamadas à origem têm sucesso. Que evidências a pessoa engenheira de plantão deve coletar antes de alterar a regra?
Correlacione o horário e o caminho de uma solicitação com falha nos registros do WAF, do CloudFront e da aplicação, depois examine no WAF a regra e a ação que encerraram a avaliação. Compare solicitações dos clientes afetados com as bem-sucedidas e anote a versão, os cabeçalhos e o formato da solicitação sem coletar dados pessoais desnecessários. Se as evidências apontarem para um falso positivo, use uma restrição de escopo ou uma exceção específica e teste em modo de contagem antes de aplicar o bloqueio. Mantenha o grupo de regras habilitado para o restante do tráfego, registre a alteração e confirme o fluxo móvel e os sinais de segurança após a implantação.
:::

```oca-lab
{
  "id": "awsscs-017-waf-branch",
  "type": "branch",
  "title": "Investigar rejeições intermitentes na borda",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Clientes móveis relatam respostas 403 intermitentes após uma alteração no grupo de regras gerenciadas. O que a pessoa engenheira deve inspecionar primeiro?",
      "choices": [
        {
          "label": "Correlacione uma solicitação com falha nas evidências do WAF, do CloudFront e da aplicação.",
          "verdict": "best",
          "outcome": "É possível identificar a camada de rejeição e a regra que encerrou a avaliação.",
          "explain": "Um código de status, por si só, não identifica qual camada rejeitou a solicitação.",
          "next": "second"
        },
        {
          "label": "Desabilite toda a ACL web com base no relato do 403.",
          "verdict": "avoid",
          "outcome": "Todas as proteções de borda são removidas sem identificar a condição correspondente.",
          "explain": "Use evidências da solicitação para isolar a regra e o tráfego afetado."
        }
      ]
    },
    "second": {
      "prompt": "Os registros mostram que uma regra corresponde incorretamente ao formato de uma solicitação móvel. Qual é o ajuste controlado?",
      "choices": [
        {
          "label": "Substitua o grupo de regras gerenciadas por uma ACL vazia.",
          "verdict": "avoid",
          "outcome": "A alteração remove proteções sem relação com o problema e não atinge a causa.",
          "explain": "Limite a alteração ao falso positivo comprovado pelas evidências."
        },
        {
          "label": "Adicione uma exceção específica, teste em modo de contagem e depois valide o fluxo móvel.",
          "verdict": "best",
          "outcome": "O falso positivo é tratado enquanto as outras proteções permanecem ativas.",
          "explain": "Uma alteração delimitada pode ser revisada antes de ser aplicada e verificada após a versão."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Usar uma resposta 403 como diagnóstico.** Correlacione evidências do WAF, do CloudFront e do aplicativo para localizar a camada que rejeitou a solicitação.
- **Tratar amostras como histórico completo.** Ative e proteja um destino de registro em log adequado para investigações que exijam registros detalhados.
- **Alterar um grupo amplo de regras para corrigir um endpoint.** Direcione a correção à correspondência específica e repita os testes em rotas não relacionadas.
- **Esquecer a exposição de dados nos logs.** Restrinja o acesso, a retenção, as exportações e os campos sensíveis em todos os destinos.
- **Presumir que a reversão é instantânea.** Observe os locais de borda afetados após a propagação da configuração de reversão.
- **Criar alertas sem um caminho de resposta.** Associe métricas a consultas de logs, responsáveis e um manual operacional prático.
:::

:::exam-lens Foco no exame
- Selecione o registro em log do WAF quando os investigadores precisarem de detalhes das solicitações e das regras correspondentes.
- Diferencie as configurações de registro em log, amostragem e coleta do Security Lake.
- Rastreie uma solicitação bloqueada do visualizador, passando pelo WAF, até a origem.
- Use o modo de contagem, exceções restritas e validação representativa para solucionar falsos positivos.
- Inclua propagação, reversão e dados sensíveis nos logs no planejamento das alterações.
:::

## Resumo

- Os logs do WAF podem registrar detalhes das solicitações e regras correspondentes nos destinos compatíveis.
- A amostragem, o registro em log e a coleta do Security Lake têm controles distintos.
- Correlacione as evidências da borda e da origem antes de alterar uma regra.
- Prepare as alterações em etapas, avalie a produção no modo de contagem e, depois, ative a aplicação das regras de forma deliberada.
- Proteja os logs e verifique o comportamento após a propagação da configuração.
