---
id: awsscs-l-039
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.3
lang: pt-br
title: Avaliar a conformidade dos recursos com o AWS Config
summary: Use regras do AWS Config e pacotes de conformidade para avaliar a configuração dos recursos em relação aos requisitos de segurança.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6, Security Foundations and Governance
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
  - Implement a secure and consistent deployment strategy for cloud resources
- url: https://docs.aws.amazon.com/config/latest/developerguide/evaluate-config.html
  title: Evaluating resources with AWS Config rules
  checked: '2026-12-13'
  expect:
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
- url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
  title: Conformance packs
  checked: '2026-12-13'
  expect:
  - conformance pack
  - AWS Config rules and remediation actions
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
Uma empresa regional de serviços de saúde recebe uma constatação de auditoria informando que vários buckets do S3 permitem acesso público. A equipe de segurança precisa de uma forma repetível de identificar os recursos afetados, distinguir violações atuais de evidências ausentes e demonstrar quando o controle foi aprovado. Uma planilha exportada uma vez por trimestre não permite determinar se um bucket foi alterado após a exportação.
:::

## O que você precisa saber

### Conformidade é um resultado de avaliação, não uma pontuação geral de segurança

O AWS Config registra itens de configuração para tipos de recursos compatíveis e os avalia em relação a regras. Uma regra expressa uma propriedade desejada, como exigir criptografia ou proibir acesso público de leitura. O resultado se aplica a um recurso e a uma regra específicos. `COMPLIANT` significa que a configuração avaliada atende à regra. `NON_COMPLIANT` significa que não atende. `NOT_APPLICABLE` significa que a regra não se aplica a esse recurso. `INSUFFICIENT_DATA` significa que o Config não consegue determinar o resultado com base nas informações disponíveis. Tratar os dois últimos estados como aprovações oculta lacunas de evidência.

Uma regra pode ser gerenciada pela AWS ou criada como regra personalizada. Regras gerenciadas expõem parâmetros definidos pela AWS. Regras personalizadas usam Lambda ou a linguagem de políticas Guard, dependendo do tipo de regra. Escolha a regra mais simples que represente o controle com precisão. Uma regra chamada `encrypted-volumes` não comprova que ela verifica a chave de criptografia exigida nem todos os tipos de volume. Leia o escopo, o acionador e os parâmetros antes de usar o resultado como evidência de auditoria.

### O momento da avaliação afeta o significado do resultado

Uma alteração de configuração pode acionar uma avaliação, e algumas regras podem ser executadas periodicamente. Uma avaliação periódica é útil para detectar recursos que não foram alterados, mas que ainda precisam ser verificados. A avaliação acionada por alterações pode responder mais rapidamente após a chegada de um item de configuração relevante. Nenhum desses mecanismos significa que o resultado é instantâneo. O registro e a avaliação levam tempo, e o responsável pelo controle deve definir um atraso aceitável para a evidência.

As regras do Config avaliam a configuração dos recursos. Elas não comprovam que um aplicativo se comporta com segurança, que uma pessoa seguiu um processo de aprovação ou que uma vulnerabilidade está ausente. Um resultado de regra em conformidade é evidência de uma propriedade declarada em um ponto específico do histórico de avaliação. Combine-o com outras evidências quando um requisito envolver identidade, comportamento em tempo de execução, classificação de dados ou processo operacional.

### O escopo faz parte do controle

Os tipos e o escopo de recursos de uma regra determinam o que ela avalia. Uma regra para buckets do S3 não diz nada sobre um tipo de recurso não registrado. Serviços regionais exigem atenção à Região da AWS. Um requisito para toda a organização pode precisar de uma regra implantada em cada conta e Região relevante, com os resultados agregados centralmente. A visão central só é tão completa quanto as contas de origem, as Regiões, a configuração de gravação e a configuração de agregação.

Pacotes de conformidade agrupam regras e ações de correção opcionais em um pacote implantável. Eles podem fornecer uma linha de base consistente entre contas e Regiões. Ainda é necessário verificar a aplicabilidade e os parâmetros de cada regra incluída. Um pacote implantado com sucesso ainda pode informar não conformidade, conter recursos fora do escopo ou não ter dados porque um gravador não está capturando os tipos de recursos necessários.

### Separe a detecção da correção

Uma regra informa se uma configuração corresponde a um requisito. A correção é uma ação separada, que pode ser manual ou automatizada. A correção automática pode ser adequada para uma configuração reversível e definida de forma restrita. Também pode interromper uma carga de trabalho se alterar um recurso sem compreender sua finalidade. Para controles de alto impacto, comece com notificações e um responsável documentado. Para constatações determinísticas e de baixo risco, teste a correção em uma conta que não seja de produção e mantenha o registro da alteração.

Uma regra também pode ser avaliada nos modos de detecção ou proativo, quando compatíveis. A avaliação de detecção usa recursos registrados para identificar configurações atuais. A avaliação proativa verifica uma configuração de recurso proposta antes da implantação, quando o serviço e a regra pertinentes oferecem suporte a esse fluxo de trabalho. Não presuma que todas as regras gerenciadas oferecem suporte à avaliação proativa. Escolha o modo com base no ponto de controle e confirme os tipos de recursos compatíveis.

## Como funciona na prática

A equipe de segurança define um requisito: os buckets do S3 não devem permitir acesso público de leitura. Primeiro, ela verifica se o AWS Config está registrando o tipo de recurso pertinente em cada conta e Região dentro do escopo. Em seguida, implanta uma regra gerenciada adequada, com parâmetros revisados de acordo com a definição de acesso público da organização. O identificador exato da regra e as opções de parâmetros devem ser verificados na referência atual de regras do Config antes da implantação.

A sequência operacional é:

1. Defina o escopo de contas e Regiões com base no requisito de auditoria.
2. Confirme se o AWS Config está habilitado e registrando os tipos de recursos exigidos pela regra.
3. Selecione uma regra gerenciada ou uma regra personalizada testada cuja lógica corresponda à declaração do controle.
4. Configure todos os parâmetros da regra e documente seu significado.
5. Aguarde a avaliação e, em seguida, inspecione a conformidade por regra e recurso.
6. Investigue os recursos `NON_COMPLIANT` e resolva separadamente as constatações `INSUFFICIENT_DATA`.
7. Registre o horário da avaliação, a versão ou os parâmetros da regra, os identificadores dos recursos afetados, o responsável e as evidências de correção.
8. Faça uma nova avaliação após a alteração e mantenha o novo resultado.

Um pacote de conformidade pode agrupar controles relacionados, como armazenamento criptografado, exposição de rede aprovada e registro em log obrigatório. A implantação deve ter controle de versão ou ser registrada de outra forma para que os revisores possam associar um resultado à linha de base que o produziu. Se o pacote mudar, registre a data da alteração e determine se as evidências anteriores continuam comparáveis. Comparar apenas as contagens pode induzir ao erro quando regras, parâmetros ou escopo mudaram entre períodos.

| Abordagem de avaliação | Útil quando | Questão sobre as evidências |
|---|---|---|
| Regra gerenciada do Config | Uma regra integrada expressa a propriedade exigida | Os parâmetros e o escopo de recursos correspondem ao controle? |
| Regra personalizada do Lambda | O controle precisa de uma lógica que as regras gerenciadas não oferecem | O código foi testado, é mantido e segue o princípio do menor privilégio? |
| Regra baseada em Guard | Uma expressão no estilo de política é adequada à configuração do recurso | Os tipos de recursos compatíveis e o modo de avaliação foram confirmados? |
| Pacote de conformidade | Vários controles precisam de implantação consistente | Quais contas, Regiões, versões de regras e parâmetros estão incluídos? |
| Revisão manual | As evidências dependem de contexto indisponível para uma regra | Quem realizou a revisão e quais artefatos a comprovam? |

:::predict A regra de acesso público do S3 informa NON_COMPLIANT para dois buckets e INSUFFICIENT_DATA para um terceiro. O que o relatório de auditoria deve dizer?
Informe duas violações avaliadas e uma lacuna de evidência não resolvida. Não classifique o terceiro bucket como compatível até que o registro e a avaliação produzam evidências utilizáveis.
:::

```oca-lab
{
  "id": "awsscs-039-config-evidence-branch",
  "type": "branch",
  "title": "Resolva as evidências de conformidade",
  "start": "status",
  "nodes": {
    "status": {
      "prompt": "A regra de acesso público encontra dois buckets fora de conformidade e um com dados insuficientes. Como o analista deve classificar os resultados?",
      "choices": [
        {
          "label": "Conte os três como compatíveis até que um responsável responda.",
          "verdict": "avoid",
          "outcome": "O relatório oculta tanto as violações quanto a falta de evidências.",
          "explain": "A ausência de avaliação não permite aprovar a conformidade."
        },
        {
          "label": "Acompanhe separadamente duas violações e uma lacuna de evidência.",
          "verdict": "best",
          "outcome": "O relatório mantém distintos os estados avaliados e desconhecidos.",
          "explain": "Dados insuficientes não comprovam uma configuração compatível.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "A configuração do gravador é corrigida para o bucket desconhecido. O que encerra a lacuna de evidência?",
      "choices": [
        {
          "label": "Aguarde a avaliação e registre o status e o horário.",
          "verdict": "best",
          "outcome": "O relatório usa um resultado concreto da avaliação.",
          "explain": "A evidência exige a avaliação da regra depois que o registro estiver disponível."
        },
        {
          "label": "Reutilize o status da planilha do trimestre anterior.",
          "verdict": "avoid",
          "outcome": "O estado atual do recurso continua sem verificação.",
          "explain": "Uma exportação desatualizada não comprova a configuração mais recente."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar `INSUFFICIENT_DATA` como conforme.** Resolva a ausência de registro ou de evidências de avaliação e informe a lacuna até que exista um resultado.
- **Presumir que uma regra abrange todas as contas e Regiões.** Verifique o escopo da implantação e do registro em relação ao inventário de controles.
- **Usar o nome de uma regra como prova de seu comportamento.** Inspecione sua lógica, seus parâmetros, os tipos de recursos e o acionador.
- **Alterar automaticamente recursos de produção na primeira detecção.** Teste a ação e avalie o impacto na carga de trabalho antes de habilitar a correção automática.
- **Comparar porcentagens de conformidade entre linhas de base alteradas.** Registre o escopo e as versões das regras para que os relatórios de tendências usem populações comparáveis.
:::

:::exam-lens Foco no exame
- Selecione o AWS Config quando um requisito exigir a avaliação de configurações de recursos registrados em relação a regras.
- Diferencie o resultado de uma regra de uma avaliação geral de segurança ou da comprovação do comportamento de um aplicativo.
- Reconheça o significado dos resultados conforme, não conforme, não aplicável e dados insuficientes.
- Use pacotes de conformidade para agrupar e implantar regras relacionadas do Config de forma consistente.
- Separe a avaliação da correção e considere o escopo, as Regiões e o atraso das evidências.
:::

## Resumo

- As regras do AWS Config avaliam a configuração dos recursos em relação a requisitos definidos.
- Cada resultado pertence a uma regra, a um recurso e a um contexto de avaliação.
- Evidência ausente não é aprovação; investigue dados insuficientes e recursos fora do escopo.
- Pacotes de conformidade ajudam a implantar controles relacionados de forma consistente entre ambientes.
- A correção é separada da avaliação e exige uma análise de impacto.
- Preserve o escopo, os parâmetros, os horários, os responsáveis e os resultados posteriores como evidências de auditoria.
