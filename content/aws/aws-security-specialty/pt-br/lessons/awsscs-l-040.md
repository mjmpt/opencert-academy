---
id: awsscs-l-040
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.3
lang: pt-br
title: Agregar descobertas de conformidade em uma organização da AWS
summary: Centralize evidências de conformidade dos recursos preservando o escopo da conta, da região e da regra.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6, Security Foundations and Governance
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
- url: https://docs.aws.amazon.com/config/latest/developerguide/aggregate-data.html
  title: Aggregating AWS Config data
  checked: '2026-12-13'
  expect:
  - An aggregator is an AWS Config resource type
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
Uma empresa de manufatura tem contas separadas da AWS para produção, engenharia e segurança. A auditoria interna pergunta se os controles de criptografia obrigatórios são aprovados em todas as regiões de produção. Cada conta tem regras locais do AWS Config, mas as equipes das contas enviam planilhas diferentes, com registros de data e hora inconsistentes. A equipe de segurança precisa de uma visualização central que preserve a conta e a região de origem para que um responsável possa investigar cada descoberta.
:::

## O que você precisa saber

### A agregação centraliza a visibilidade

Um agregador do AWS Config coleta dados de configuração e conformidade de contas e regiões de origem em uma visualização central. Ele foi projetado para fornecer visibilidade no nível da organização ou em várias contas sem substituir o gravador do Config ou as regras da conta de origem. As contas de origem ainda precisam registrar os recursos relevantes e avaliar os controles. A agregação não corrige a ausência de registro, não cria uma regra em uma conta de origem nem torna conforme um recurso que não foi avaliado.

Um agregador pode usar uma configuração do AWS Organizations ou fontes explícitas de contas e regiões. A agregação baseada na organização depende da configuração das permissões e autorizações necessárias. Um administrador autorizado pode configurar um agregador da organização para contas-membro. Para fontes explícitas, a configuração central identifica as contas e regiões a incluir. Em ambos os modelos, confirme se a população de origem pretendida está representada e se as contas adicionadas recentemente são incluídas pelo método escolhido.

Os dados agregados são somente leitura no contexto do agregador. Para alterar uma regra de origem, um recurso ou uma configuração de remediação, aja na conta de origem com a autorização apropriada. Essa distinção permite o monitoramento centralizado, mantendo a responsabilidade operacional na conta da carga de trabalho. Um analista central pode identificar um controle com falha e encaminhá-lo à equipe responsável sem assumir silenciosamente o controle dos recursos dela.

### Preserve as dimensões ao gerar relatórios

O status de conformidade deve ser examinado junto com suas dimensões: regra, tipo de recurso, conta, região e horário. A contagem de recursos não conformes pode aumentar porque a organização adicionou contas ou habilitou o registro, mesmo que nenhuma carga de trabalho existente tenha ficado menos segura. Uma porcentagem pode melhorar quando uma população fora do escopo desaparece do denominador. Bons relatórios documentam a população e a definição do controle junto com a métrica.

A atualidade dos dados do agregador é importante. Os dados de origem precisam ser registrados e avaliados antes de aparecerem centralmente. Trate a visualização central como um ponto de coleta com um intervalo de propagação, não como uma transação global síncrona. Se um incidente de segurança exigir confirmação imediata, consulte ou inspecione a conta de origem pelo processo de resposta aprovado, além de revisar as descobertas agregadas.

Um painel central é útil para priorizar, mas não prova, por si só, que todas as contas estão cobertas. Compare a lista de fontes do agregador com o inventário oficial de contas. Verifique cada região obrigatória e o status de registro do Config. Valide uma amostra de descobertas nas contas de origem, especialmente após mudanças no processo de integração ou a implantação de uma regra.

### Combine a agregação com uma estratégia de implantação

Um programa de conformidade consistente tem responsabilidades distintas. Uma equipe de governança define o controle e suas exceções aceitas. Os responsáveis pela plataforma implantam regras ou pacotes de conformidade. As equipes das contas corrigem os recursos e mantêm evidências das alterações. A equipe de operações de segurança monitora descobertas e itens vencidos. A agregação do AWS Config fornece a visualização compartilhada das evidências, enquanto o Organizations e as ferramentas de implantação podem ajudar a estabelecer a cobertura. Esses mecanismos se complementam, mas resolvem problemas diferentes.

Um agregador da organização pode coletar dados de contas gerenciadas pelo AWS Organizations quando a configuração necessária estiver concluída. Um administrador delegado pode gerenciar centralmente serviços de segurança relevantes, sujeito à configuração específica do serviço. Não presuma que apenas habilitar uma organização ou atribuir um administrador delegado implantou todas as regras do Config. Verifique tanto o caminho de coleta quanto os controles de avaliação em cada ambiente de origem.

## Como funciona na prática

A empresa de manufatura define a população como as contas de produção nas regiões aprovadas. Ela compara essa lista com o AWS Organizations e seu inventário de contas. Em seguida, verifica o gravador do Config, a regra de criptografia e o fluxo de dados em uma conta-piloto. Depois que o piloto confirma que a conta e a região de origem esperadas aparecem no agregador central, a equipe amplia a implantação e valida a cobertura final.

Um fluxo de revisão pode ser organizado da seguinte forma:

1. Inventarie as contas de origem, as regiões obrigatórias e os tipos de recursos dentro do escopo.
2. Selecione a configuração de fontes baseada na organização ou explícita de acordo com a governança das contas e a responsabilidade operacional.
3. Configure o agregador na conta de segurança designada e conclua qualquer autorização necessária.
4. Confirme se cada conta de origem registra os itens de configuração relevantes e tem a regra pretendida implantada.
5. Inspecione a conformidade agregada por conta, região, regra e recurso; em seguida, compare a população incluída com o inventário.
6. Encaminhe cada descoberta acionável ao responsável pela conta de origem, incluindo o identificador do recurso e o horário da evidência.
7. Investigue resultados desconhecidos ou desatualizados na conta de origem antes de relatar aprovação ou violação.
8. Reconcile a cobertura após a criação ou o encerramento de contas, a expansão para outras regiões ou alterações na linha de base.

O responsável pela conta deve corrigir o recurso pelo processo normal de alterações. Em seguida, a equipe de segurança verifica se há um novo resultado de avaliação e confirma que ele foi propagado ao agregador. Se uma exceção for aprovada, documente seu responsável, escopo, justificativa, data de expiração ou revisão e qualquer controle compensatório. Não marque o recurso como conforme alterando um painel ou excluindo informalmente a conta.

| Visualização do relatório | Ponto forte | Limitação a considerar |
|---|---|---|
| Console do Config da conta de origem | Visualização direta das regras locais e da avaliação dos recursos | Exige acesso a cada conta e região |
| Agregador do Config | Comparação central entre contas e regiões | Depende do registro e da avaliação na origem, além da configuração da agregação |
| Descobertas centrais do Security Hub | Descobertas consolidadas de serviços de segurança integrados | As descobertas dependem de padrões, controles, integrações e dados de origem habilitados |
| Exportação para planilha | Fácil de anexar a um pacote fixo de auditoria | Pode ficar desatualizada e perder o contexto do escopo ou dos registros de data e hora |

Use a ferramenta cujas evidências correspondam ao requisito. Um agregador é adequado para dados do Config. O Security Hub organiza descobertas de serviços e padrões de segurança compatíveis. Eles podem se complementar, mas uma descoberta do Security Hub não substitui automaticamente o resultado de uma regra específica do AWS Config. Uma planilha pode preservar um pacote referente a um momento específico, desde que registre o horário da exportação, a população de origem, os identificadores das regras e os detalhes de status relevantes.

### Interprete exceções e cobertura incompleta

A ausência de uma conta pode ser mais grave do que um recurso visivelmente não conforme porque oculta o estado de uma carga de trabalho inteira. Acompanhe as exceções de cobertura separadamente das falhas de controle. Um relatório útil tem pelo menos três categorias: avaliado e conforme, avaliado e não conforme, e não avaliado ou indisponível. Os valores exatos de status devem permanecer visíveis quando o produto os expuser, em vez de serem reduzidos a uma única taxa de aprovação.

Quando uma conta de origem for inscrita recentemente, aguarde a configuração do gravador e a avaliação. Durante esse intervalo, informe que a integração está incompleta. Quando uma região não for usada, documente o motivo e a regra que determina se ela está excluída. Quando um tipo de recurso não for registrado, decida se ele é irrelevante para o controle ou se representa uma lacuna real. Essas decisões pertencem ao projeto do controle, não a interpretações improvisadas durante uma auditoria.

:::predict O agregador omite uma conta de produção que aparece no inventário da organização. O relatório central de criptografia pode afirmar cobertura total?
Não. Reconcilie a configuração da origem e a autorização, verifique a cobertura do gravador e da regra nessa conta e região e marque o relatório como incompleto até que os dados cheguem.
:::

:::warning Erros comuns
- **Presumir que o agregador implanta controles.** Verifique se cada conta de origem tem o gravador e a regra ou o pacote de conformidade pretendidos.
- **Tratar um painel central como cobertura completa.** Compare as contas e regiões de origem com o inventário oficial.
- **Encaminhar uma descoberta sem o contexto da origem.** Inclua conta, região, regra, identificador do recurso, status e horário da avaliação.
- **Informar uma taxa de aprovação sem seu denominador.** Declare a população e diferencie avaliações ausentes de resultados aprovados.
- **Alterar uma exceção somente no relatório.** Registre a aprovação formal e implemente o escopo aprovado no processo de controle da origem.
:::

:::exam-lens Foco do exame
- Explique como um agregador do AWS Config centraliza dados das contas e regiões de origem.
- Diferencie a coleta de dados da implantação e avaliação de regras.
- Identifique a necessidade de registro na origem, cobertura das regras e autorização.
- Avalie a conformidade de toda a organização considerando conta, região, regra e atualidade dos dados.
- Encaminhe a remediação ao responsável pelo recurso e verifique a avaliação resultante.
:::

## Resumo

- Os agregadores fornecem visibilidade central dos dados do AWS Config provenientes de contas e regiões de origem.
- A agregação não implanta regras nem compensa a ausência de registro na origem.
- A cobertura deve ser comparada com um inventário oficial.
- Preserve o status, a origem, o escopo e o registro de data e hora ao relatar a conformidade.
- Os responsáveis pelas cargas de trabalho corrigem os recursos de origem; as equipes centrais monitoram e verificam.
- Mantenha avaliações incompletas e exceções aprovadas separadas dos resultados conformes.
