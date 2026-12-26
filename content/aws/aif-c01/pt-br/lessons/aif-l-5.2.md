---
id: aif-l-5.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-5.2
lang: pt-br
title: 'Governança e conformidade para IA: serviços da AWS, governança de dados e processos de governança'
summary: Os serviços da AWS que ajudam em governança e conformidade (AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail, AWS Trusted Advisor),
  as estratégias de governança de dados para IA e como conduzir revisões de governança com frameworks como a Generative AI Security Scoping Matrix.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
  title: What is AWS Config?
  checked: 2026-11-24
  expect:
  - aws config
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: What is Amazon Inspector?
  checked: 2026-11-24
  expect:
  - inspector
  - vulnerability
- url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
  title: What is AWS Artifact?
  checked: 2026-11-24
  expect:
  - artifact
  - compliance
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
  title: What is AWS CloudTrail?
  checked: 2026-11-24
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
  title: AWS Trusted Advisor
  checked: 2026-11-24
  expect:
  - trusted advisor
- url: https://aws.amazon.com/ai/generative-ai/security/scoping-matrix/
  title: Generative AI Security Scoping Matrix (AWS)
  checked: 2026-11-24
  expect:
  - scoping matrix
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
  title: AIF-C01 exam guide, Domain 5 (AWS)
  checked: 2026-11-24
  expect:
  - generative ai security scoping matrix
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
Uma seguradora europeia tem onze projetos de IA em andamento, desde um chatbot para funcionários que usa um aplicativo público de IA generativa até um modelo personalizado de detecção de fraude e um sumarizador de sinistros com fine-tuning no Amazon Bedrock. A nova diretora de conformidade não encontra uma lista central desses sistemas, nem um processo de revisão comum, nem evidências consistentes para os auditores. O conselho pede a ela um programa de governança de IA em um trimestre: quais projetos carregam quais riscos, o que cada um precisa comprovar, com que frequência são revisados e quais serviços da AWS vão produzir as evidências.
:::

## O que você precisa saber

### Serviços da AWS para governança e conformidade

| Serviço | O que faz | Uso na governança de IA |
|---|---|---|
| AWS Config | Registra as configurações e as alterações dos recursos e as avalia contra regras | Comprovar que os buckets com dados de treinamento continuam criptografados e privados; detectar desvios das configurações aprovadas |
| Amazon Inspector | Gestão automatizada de vulnerabilidades para EC2, imagens de contêiner e funções Lambda | Encontrar pacotes vulneráveis nos contêineres e nas funções que executam as aplicações de IA |
| AWS Artifact | Portal de autoatendimento com relatórios de conformidade e acordos da AWS | Baixar relatórios de auditoria da AWS (como os relatórios SOC e ISO) para os seus auditores |
| AWS CloudTrail | Registra a atividade de API nas suas contas | Quem invocou qual modelo, alterou um guardrail ou iniciou um job de treinamento |
| AWS Trusted Advisor | Verifica as suas contas contra boas práticas de segurança, custo, desempenho e tolerância a falhas | Sinalizar acesso aberto, MFA ausente, recursos ociosos |

O AWS Audit Manager também pode coletar evidências continuamente e mapeá-las para frameworks de conformidade.

### Estratégias de governança de dados

- **Ciclo de vida dos dados**: defina como os dados são criados, usados, arquivados e excluídos, incluindo dados de treinamento, prompts, saídas e embeddings.
- **Registro de logs**: registre os acessos e as interações com os modelos (CloudTrail, registro de invocação de modelos) em armazenamento protegido.
- **Residência**: mantenha os dados nas Regiões exigidas pela lei ou pelo contrato; verifique para onde a inferência pode ser roteada.
- **Monitoramento**: acompanhe continuamente as configurações, os acessos e o comportamento dos modelos.
- **Observação**: revise padrões de uso, saídas e incidentes para identificar novos riscos.
- **Retenção**: guarde dados e logs apenas pelo tempo necessário e exigido, e depois exclua-os.

### Processos de governança

- **Políticas**: regras escritas sobre o uso aceitável de IA, os modelos e provedores aprovados, as classes de dados permitidas e os requisitos de supervisão humana.
- **Cadência de revisão**: com que frequência cada sistema é revisado, de acordo com o risco; por exemplo, trimestral para alto risco, anual para baixo risco, e a cada mudança importante.
- **Estratégias de revisão**: revisão técnica (segurança, resultados de avaliação), revisão de negócio (se ainda atende aos objetivos), revisão jurídica e ética (equidade, propriedade intelectual, privacidade).
- **Frameworks de governança**: formas estruturadas de classificar e avaliar sistemas de IA. A prova cita a **Generative AI Security Scoping Matrix** da AWS.
- **Padrões de transparência**: model cards, avisos aos usuários de que há IA em uso, políticas publicadas.
- **Requisitos de treinamento da equipe**: quem constrói ou usa IA precisa ser treinado nas políticas, nos riscos e nas suas responsabilidades.

### A Generative AI Security Scoping Matrix

A matriz classifica o uso de IA generativa pelo quanto da solução você controla, desde usar o aplicativo de outra pessoa até construir o seu próprio modelo. Quanto mais você controla, mais trabalho de segurança e de governança você carrega.

| Escopo | Descrição | Exemplo |
|---|---|---|
| 1 Aplicativo de consumo | Usar um serviço público de IA generativa | Funcionários usam um chatbot público |
| 2 Aplicativo corporativo | Usar um aplicativo de negócio de terceiros com recursos de IA generativa | Ferramenta SaaS com IA embutida |
| 3 Modelos pré-treinados | Construir a sua aplicação sobre um FM existente por API | Aplicação que chama um FM no Amazon Bedrock |
| 4 Modelos com fine-tuning | Personalizar um FM com os seus dados | Sumarizador de sinistros com fine-tuning |
| 5 Modelos treinados por você | Treinar o seu próprio modelo do zero | Modelo treinado somente com os seus dados |

Para os escopos 1 e 2, a governança se concentra na política de uso, nos dados que você compartilha e nos termos do fornecedor. Para os escopos 3 a 5, você também assume a segurança da aplicação, a proteção dos dados, a personalização do modelo, a avaliação e mais partes da operação.

## Como funciona na prática

A diretora de conformidade monta o programa de governança de IA.

```text
Programa de governança de IA (documento ao conselho GOV-2026-04)

1. Inventário (todos os 11 sistemas) com nível da matriz de escopo, dono, classes de dados, faixa de risco
   ID   Sistema                     Escopo  Risco  Cadência de revisão
   A01  Chatbot público para equipe  1       Médio  6 meses + política de uso
   A04  CRM com rascunhos de e-mail por IA  2   Médio  6 meses + revisão do fornecedor
   A06  Perguntas e respostas de sinistros no Bedrock  3  Alto  Trimestral
   A07  Sumarizador com fine-tuning  4       Alto   Trimestral + a cada retreinamento
   A09  Modelo de fraude (SageMaker)  5       Alto   Trimestral + a cada retreinamento

2. Políticas: uso aceitável, lista de modelos aprovados, nenhum dado de cliente em ferramentas do escopo 1,
   revisão humana para decisões que afetem clientes

3. Evidências (por conta da AWS)
   Regras do AWS Config: criptografia do S3, nenhum bucket público, CloudTrail habilitado
   Trilha organizacional do CloudTrail -> conta de arquivo central de logs
   Registro de invocação de modelos do Bedrock para A06 e A07 (criptografado, retenção de 1 ano)
   Inspector em todos os contêineres e funções Lambda das aplicações de IA
   Verificações de segurança do Trusted Advisor revisadas mensalmente
   Relatórios do AWS Artifact fornecidos aos auditores externos

4. Governança de dados: somente Regiões da UE; retenção: prompts por 1 ano, dados de treinamento conforme
   contrato; procedimento de exclusão testado duas vezes por ano

5. Treinamento: toda a equipe de projetos de IA conclui o curso anual da política de IA
```

### Uma revisão trimestral do A07

O pacote de revisão contém: o model card e os resultados mais recentes da avaliação, a conformidade do Config para o bucket dos dados de treinamento, os registros do CloudTrail de quem alterou o modelo personalizado ou o guardrail, os achados do Inspector nos contêineres da aplicação (nenhum crítico em aberto), uma amostra das saídas revisadas por especialistas em sinistros e os incidentes desde a última revisão. O comitê aprova, aprova com ações ou suspende.

### Análise guiada de governança para um sistema de IA em mudança

Um inventário de governança é um registro de controle em uso, não um catálogo de nomes de projetos. Atribua a cada sistema de IA um identificador estável, um responsável que preste contas, a finalidade comercial, o modelo e o provedor, as classes de dados, a população de usuários, a conta e a região de implantação e o nível atual de escopo. Registre se o sistema usa uma ferramenta pública voltada ao consumidor, um aplicativo de terceiros, uma API de modelo existente, um modelo ajustado ou um modelo treinado pela organização. O inventário também deve mostrar quais sistemas afetam clientes, quais usam dados pessoais ou regulamentados e quais dependem de revisão humana. Um projeto cujo escopo muda deve ser reavaliado, em vez de herdar a aprovação antiga só porque o nome do endpoint permaneceu igual.

Associe as fontes de evidência às perguntas que elas respondem. AWS Config pode registrar configurações e avaliar regras, como criptografia de armazenamento e acesso público. Inspector informa vulnerabilidades de software em recursos computacionais e imagens compatíveis. CloudTrail registra a atividade de API da conta, incluindo alterações de modelos e proteções quando essas chamadas são registradas. Artifact fornece relatórios de conformidade e contratos da AWS para análise do auditor; não é o registro da atividade de API do próprio cliente. Trusted Advisor destaca questões selecionadas de boas práticas, como acesso e recursos ociosos. Audit Manager pode ajudar a coletar evidências continuamente e mapeá-las para uma estrutura de controle. Esses serviços não substituem um responsável que decide se uma constatação é pertinente e a encerra com comprovação.

A governança de dados acompanha todo o ciclo de vida dos dados. Identifique quais registros de origem, prompts, saídas, embeddings e logs são criados, quem pode usá-los, onde ficam e quando devem ser arquivados ou excluídos. Defina a retenção antes de coletar mais dados do que a empresa precisa. Verifique se os locais de inferência e armazenamento atendem aos requisitos contratuais e legais. Restrinja o acesso a cada classe e preserve os logs em um local protegido. Uma regra de retenção deve poder ser testada: documente o processo de exclusão, verifique se ele alcança cópias ou dados derivados quando aplicável e mantenha evidências de que o procedimento foi executado. Não retenha prompts indefinidamente só porque talvez ajudem em uma avaliação futura do modelo.

O esforço de revisão deve acompanhar o risco e as mudanças. Um sistema de alto impacto que afeta clientes ou usa informações confidenciais precisa de um responsável, uma revisão programada e uma revisão após mudanças relevantes, como novos dados, novo treinamento do modelo, uma nova ferramenta ou um novo grupo de usuários. A revisão técnica pode examinar configurações, acesso, avaliações, constatações de vulnerabilidade e registros de incidentes. A revisão comercial verifica se o sistema ainda atende à finalidade aprovada. A revisão jurídica e ética considera equidade, privacidade, licenciamento e o aviso ou recurso oferecido às pessoas afetadas. Os registros de treinamento mostram se os funcionários conhecem os usos permitidos e como comunicar uma preocupação.

A Generative AI Security Scoping Matrix ajuda as equipes a identificar quanto da solução está sob sua responsabilidade. Um chatbot público pode ter um perfil de responsabilidade diferente do de um aplicativo que usa uma API de modelo pré-treinado. O ajuste fino amplia o controle sobre os dados de treinamento e a personalização do modelo; treinar um modelo do zero acrescenta ainda mais responsabilidade. O rótulo de escopo deve levar a uma lista de controles e evidências, e não se tornar, por si só, uma pontuação de risco. Registre qual parte controla cada camada e onde o cliente deve implementar proteções. Para aplicativos externos, revise os termos do provedor e os dados que os funcionários podem compartilhar. Para um sistema personalizado, inclua proteção de dados, segurança do aplicativo, avaliação, monitoramento e responsabilidade operacional no plano de revisão.

Um comitê de governança deve conseguir acompanhar uma constatação desde a identificação até o encerramento. Anexe o identificador do sistema, o requisito, a evidência observada, o responsável, o prazo, a decisão, a correção e o resultado da verificação. Uma constatação que permaneça aberta deve explicar por que foi aceita temporariamente e quando a exceção expira. O status agregado pode ajudar a liderança a definir prioridades, mas a quantidade exibida em um painel não comprova a correção. Examine uma amostra dos registros subjacentes e verifique se as evidências estão atuais, vinculadas à conta e ao sistema corretos e protegidas contra alterações não autorizadas. Isso mantém o programa de governança útil entre auditorias formais, em vez de transformá-lo em um exercício documental trimestral.

As evidências de revisão devem ser úteis na operação e proporcionais ao risco. Defina qual sinal inicia uma investigação, quem pode aprovar uma exceção temporária e como a equipe confirma que uma mudança funcionou. Uma constatação crítica do Inspector pode exigir mais urgência que um pacote de baixa gravidade em uma imagem que não seja de produção, mas ambas precisam de um responsável e de uma decisão registrada. A conformidade do Config pode mostrar que um bucket continua privado, enquanto uma revisão de acesso separada determina se as entidades autorizadas são apropriadas. CloudTrail fornece contexto da atividade, mas a equipe precisa saber como correlacioná-lo com o inventário do sistema e o chamado de mudança. Monte um conjunto de revisão com evidências atuais, verifique manualmente os controles importantes e registre as premissas não resolvidas. Se uma classe de dados, um provedor ou um grupo de usuários mudar, reabra a decisão de governança em vez de esperar pela próxima revisão prevista no calendário.

:::predict Um resumidor de solicitações de indenização foi aprovado como um aplicativo que usa uma API de modelo pré-treinado. Agora a equipe o ajusta com registros de solicitações de clientes e faz novo treinamento mensal, mas o inventário ainda registra o escopo anterior e uma revisão anual. O que o responsável por conformidade deve alterar antes de aprovar a próxima versão?
Atualize o inventário e a avaliação de escopo para refletir o modelo ajustado, os dados dos clientes e o processo de novo treinamento. Reavalie o acesso, o ciclo de vida dos dados, a residência, a retenção, as avaliações e os responsáveis pelo treinamento e pela implantação. Defina uma periodicidade de revisão baseada em risco que inclua cada novo treinamento ou mudança relevante e colete evidências atuais dos controles AWS pertinentes. Não considere que a aprovação anterior do aplicativo abrange os novos dados e a personalização.
:::

:::warning Armadilhas comuns
- **Não ter inventário.** Você não consegue governar sistemas de IA que não conhece, incluindo o uso de ferramentas públicas pela equipe.
- **Um único processo de revisão para todos.** Ajuste o esforço ao risco e ao nível de escopo.
- **Confundir Artifact com CloudTrail.** O Artifact fornece os relatórios de conformidade da AWS; o CloudTrail registra a sua própria atividade de API.
- **Confundir Config com Inspector.** O Config acompanha a conformidade das configurações dos recursos; o Inspector encontra vulnerabilidades de software.
- **Logs sem regras de retenção.** Guarde o que a política e a lei exigem, proteja e exclua no prazo.
:::

:::exam-lens Foco do exame
- Associe AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail e AWS Trusted Advisor às necessidades de governança.
- Descreva as estratégias de governança de dados: ciclo de vida, registro de logs, residência, monitoramento, observação e retenção.
- Descreva os processos de governança: políticas, cadência de revisão, estratégias de revisão, frameworks, padrões de transparência e treinamento.
- Use a Generative AI Security Scoping Matrix para situar uma solução e as responsabilidades decorrentes.
:::

## Resumo

- O Config comprova a conformidade das configurações, o Inspector encontra vulnerabilidades, o Artifact fornece os relatórios da AWS, o CloudTrail registra a atividade e o Trusted Advisor verifica boas práticas.
- A governança de dados cobre ciclo de vida, registro de logs, residência, monitoramento e retenção.
- Um programa de governança precisa de inventário, políticas, cadência de revisão baseada em risco e equipe treinada.
- A Scoping Matrix vai de aplicativos de consumo a modelos treinados por você; controlar mais significa assumir mais responsabilidade.
- Evidências dos serviços da AWS tornam as revisões e as auditorias repetíveis.
