---
id: awsscs-l-012
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.1
lang: pt-br
title: Exercite e valide o plano de resposta
summary: Use exercícios e verificações mensuráveis para identificar lacunas na comunicação, no acesso e nos procedimentos de resposta.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: Incident Response'
  checked: '2026-12-13'
  expect:
  - Recommend procedures to test and validate the effectiveness of an incident response plan
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: AWS Well-Architected Security Pillar
  checked: '2026-12-13'
  expect:
  - The phases should serve as guidance when you respond
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/aspects-of-aws-incident-response.html
  title: AWS official technical documentation
  checked: '2026-12-13'
  expect:
  - Post-incident activity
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
Uma plataforma de varejo tem um plano de resposta por escrito e um manual de quarentena, mas nenhum dos dois foi exercitado desde que um novo serviço de pagamento foi transferido para uma conta separada. Durante uma auditoria, os responsáveis pela resposta descobrem que o manual usa uma tag de recurso desatualizada e que a equipe da aplicação não tem um contato de recuperação. O gerente de segurança precisa de um programa de exercícios que revele essas falhas sem interromper o tráfego dos clientes.
:::

## O que você precisa saber

### Os exercícios testam todo o sistema de resposta

Um plano de resposta a incidentes só é eficaz se as pessoas puderem segui-lo com os processos e a tecnologia disponíveis. Discussões de mesa testam decisões, responsabilidades e comunicação. Simulações técnicas testam caminhos de alertas, acessos, ferramentas e comportamento dos sistemas. Um exercício controlado pode revelar dependências ocultas que uma revisão de documentos não identifica. O objetivo do exame da AWS inclui explicitamente recomendar procedimentos para testar e validar a eficácia do plano.

Escolha um escopo de exercício que corresponda à questão que está sendo testada. Uma discussão de mesa pode perguntar como as equipes responderiam a uma credencial comprometida em uma conta de desenvolvimento. Um dia de testes técnicos pode criar uma descoberta de teste inofensiva e confirmar que ela chega à fila de plantão. Um experimento controlado de injeção de falhas pode testar o comportamento de resiliência, mas não constitui automaticamente um exercício de resposta a incidentes de segurança. Defina o objetivo de aprendizagem e relacione a atividade aos procedimentos de resposta antes de selecionar uma ferramenta.

### Defina limites de segurança

Um exercício útil é controlado, autorizado e observável. Defina as contas, Regiões, recursos, participantes, condições de início e parada e a autoridade para abortar. Use um ambiente que não seja de produção quando o objetivo puder ser testado nele. Se um exercício em produção for necessário, selecione uma ação de baixo risco e combine um caminho de reversão com o proprietário do serviço. Não gere malware real nem exponha credenciais de produção para simular uma ameaça.

O AWS Fault Injection Service pode executar experimentos controlados que injetam falhas em workloads da AWS para ajudar a revelar pontos fracos. Ele foi projetado para experimentos com alvos e condições definidos. Não substitui a prática de resposta humana a incidentes, e um experimento não deve ser usado para causar danos sem controle. O Resilience Hub pode ajudar a avaliar a resiliência de aplicações em relação a metas e fornecer recomendações. Esses serviços tratam de testes e avaliações de resiliência; o plano de resposta ainda precisa de um exercício com a equipe que verifique decisões, acessos, escalonamento e tratamento de evidências.

### Defina resultados mensuráveis

Antes do exercício, registre as observações esperadas. Exemplos: o evento aparece na fila central, a conta correta é identificada, o responsável pelo plantão confirma o recebimento dentro da meta interna, o investigador consegue recuperar os logs necessários e o comandante do incidente entra em contato com o proprietário do workload. Use metas internas em vez de inventar tempos de resposta universais da AWS. Registre os tempos reais e as dependências ausentes.

Um exercício deve testar tanto os caminhos de sucesso quanto os de falha. Um alerta simulado pode não chegar à conta central. Um responsável pela resposta pode ter acesso de leitura, mas não a permissão necessária para executar a etapa de contenção aprovada. O proprietário de uma aplicação pode estar indisponível. Essas são descobertas valiosas. O facilitador deve manter a atividade dentro do escopo e interrompê-la se surgir um problema real no serviço.

### Transforme as descobertas em mudanças

Encerre o exercício com uma breve sessão de avaliação. Separe observações de suposições e identifique causas-raiz, como uma lista de contatos sem manutenção, uma relação de confiança de função ausente, uma regra de evento com falha ou uma autoridade de aprovação pouco clara. Atribua cada ação a um responsável e a uma data de conclusão. Teste novamente as correções relevantes. Um plano exercitado uma vez não fica validado permanentemente; mudanças organizacionais e técnicas podem invalidar suas premissas.

## Como funciona na prática

A plataforma de varejo escolhe uma discussão de mesa e uma verificação técnica limitada. A discussão de mesa aborda uma credencial exposta em um pipeline de implantação de teste. Os participantes incluem o comandante do incidente, a equipe de segurança em nuvem, o proprietário do serviço de pagamento, operações e comunicações. O facilitador apresenta os fatos gradualmente: uma chamada de API incomum, uma segunda conta afetada e uma dependência de uma função compartilhada de implantação. Os participantes devem declarar o que sabem, o que precisam preservar e quem pode autorizar a contenção.

A verificação técnica usa um evento sintético em uma conta que não é de produção. A equipe confirma que o evento chega à fila central, inclui os identificadores da conta e do recurso e aciona a rotação correta. O responsável pela resposta assume a função aprovada somente para leitura, localiza os logs relevantes e abre o manual previamente aprovado. Nenhuma operação destrutiva é executada. O líder do exercício registra o tempo decorrido e qualquer acesso negado, enquanto o proprietário do serviço confirma que o recurso de teste pode ser restaurado.

Um documento de planejamento do teste pode usar uma lista compacta:

```text
Objetivo: verificar o encaminhamento entre detecção e resposta e o acesso às evidências
Escopo: conta não produtiva, uma carga de teste identificada por tag, uma Região
Início: facilitador emite o evento sintético
Critérios de aprovação: evento encaminhado, responsável identificado, acesso ao log confirmado
Parar se houver impacto real ao cliente, violação de escopo ou alteração inesperada de recurso
Evidência: horários, ID do evento, resultado de acesso, registro da decisão
Acompanhamento: responsável designado e prazo para cada lacuna
```

Após a execução, a equipe descobre que o alerta chegou à fila correta, mas a notificação foi enviada a um ex-funcionário. A assunção da função funcionou, enquanto a consulta ao log de teste falhou porque a nova conta não foi incluída na política de acesso ao arquivo. O facilitador registra esses pontos como descobertas separadas. O proprietário da plataforma atualiza a rotação; a equipe de registro central atualiza e revisa a política. Uma segunda verificação confirma as duas mudanças. O teste não exigiu uma violação real nem uma concessão ampla de permissões para encontrar pontos fracos relevantes.

Se a equipe usar o Fault Injection Service, ela definirá separadamente os alvos, as ações, as condições de parada e o monitoramento do experimento. O experimento pode testar se uma aplicação atende às expectativas de resiliência sob uma falha controlada. Ele não deve ser descrito como prova de que os investigadores de segurança conseguem classificar uma descoberta, preservar evidências ou coordenar um incidente. A organização pode agendar as duas atividades porque elas respondem a perguntas diferentes.

### Compare os tipos de exercício

| Exercício | Evidência mais forte | Limitação típica |
|---|---|---|
| Revisão de documentos | Completude do plano e referências atuais | Não comprova que uma pessoa consegue executá-lo |
| Discussão de mesa | Decisões, funções, escalonamento, comunicação | Não comprova que permissões ou integrações funcionam |
| Simulação de alerta sintético | Roteamento, confirmação de recebimento, acesso a logs, ferramentas | Não reproduz toda a pressão de um incidente real |
| Experimento controlado de falha | Comportamento do workload sob uma falha definida | Não valida, por si só, os procedimentos de investigação de segurança |

:::predict O serviço de pagamentos mudou de conta, o manual ainda seleciona a etiqueta antiga do recurso e não há contato de recuperação listado. O que o exercício deve revelar primeiro?
Antes de qualquer ação de contenção, o exercício deve verificar o limite da conta, a seleção do alvo e o caminho de escalonamento humano. Use um exercício de mesa ou uma simulação controlada com um recurso de teste inofensivo. Peça à pessoa operadora que identifique a conta e o recurso pretendidos, depois observe se a validação rejeita a etiqueta desatualizada e encaminha a falha a uma pessoa responsável disponível. Registre o tempo para detectar a divergência, quem pode aprovar uma correção e se a responsabilidade pela recuperação está clara. Atualize o manual e o mapa de contatos, depois repita o mesmo cenário para confirmar a correção. Uma revisão documental bem-sucedida, por si só, não demonstraria que a equipe de resposta consegue acessar a conta certa ou recuperar o serviço.
:::

```oca-lab
{
  "id": "awsscs-012-exercise-branch",
  "type": "branch",
  "title": "Exercício de migração de conta",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O serviço de pagamentos está em uma conta nova. O manual de quarentena ainda seleciona uma etiqueta antiga e falta o contato de recuperação. O que a liderança do exercício deve testar primeiro?",
      "choices": [
        {
          "label": "Confirme a conta, o alvo e o contato usando um recurso de teste inofensivo.",
          "verdict": "best",
          "outcome": "O alvo desatualizado e a lacuna no escalonamento ficam visíveis sem impacto aos clientes.",
          "explain": "Um exercício controlado verifica se o caminho documentado funciona na conta nova.",
          "next": "second"
        },
        {
          "label": "Execute o manual antigo em um recurso de produção para ver o que acontece.",
          "verdict": "avoid",
          "outcome": "Um recurso errado pode ser alterado e a responsabilidade pela recuperação continua desconhecida.",
          "explain": "A execução em produção não testa com segurança um alvo não validado."
        }
      ]
    },
    "second": {
      "prompt": "A equipe corrigiu a etiqueta e adicionou uma pessoa responsável pela recuperação. Qual é o melhor acompanhamento?",
      "choices": [
        {
          "label": "Feche o item de auditoria porque o documento foi editado.",
          "verdict": "avoid",
          "outcome": "O caminho real de acesso e recuperação continua sem teste.",
          "explain": "Uma atualização de texto não comprova prontidão operacional."
        },
        {
          "label": "Repita o cenário e verifique a rejeição do alvo, o escalonamento e a transferência da recuperação.",
          "verdict": "best",
          "outcome": "A equipe tem evidências de que o processo revisado funciona de ponta a ponta.",
          "explain": "A repetição do exercício valida as correções e registra resultados mensuráveis."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Testar somente o documento.** Confirme que as pessoas conseguem usar as ferramentas e os caminhos de acesso mencionados nele.
- **Executar um cenário de produção sem limites.** Defina o escopo, a autoridade para abortar e a recuperação antes de iniciar qualquer exercício com recursos reais.
- **Confundir resiliência com resposta a incidentes.** Os testes de falhas podem validar o comportamento da aplicação, mas deixar sem teste os fluxos de escalonamento e de evidências.
- **Declarar sucesso porque um alerta foi acionado.** Acompanhe o sinal por todas as etapas: atribuição, investigação, decisão, ação e verificação.
- **Encerrar as descobertas sem testar novamente.** Confirme que a função, o contato ou a integração corrigidos funcionam nas mesmas condições de teste.
:::

:::exam-lens Foco no exame
- Associe a discussão de mesa, a simulação técnica e o experimento de falha ao resultado que está sendo testado.
- Recomende escopo seguro, autorização, condições de parada e coleta de evidências.
- Meça as transferências de responsabilidade e os acessos segundo critérios definidos pela organização.
- Trate as lacunas encontradas após o exercício como melhorias atribuídas a responsáveis e que precisam ser verificadas.
:::

## Resumo

- Os exercícios validam pessoas, processos e tecnologia em conjunto.
- Escolha o tipo de exercício com base na capacidade específica do plano que está sendo testada.
- Defina com antecedência o escopo, os limites de segurança, os resultados esperados e as condições para abortar.
- Um alerta acionado é apenas o início do caminho de resposta, não a prova de prontidão.
- Atribua responsáveis pelas descobertas do exercício e teste novamente as correções importantes.
