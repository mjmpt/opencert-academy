---
id: aif-l-5.2
exam: aif-c01
lang: pt-br
title: "Governança e conformidade para IA: serviços da AWS, governança de dados e processos de governança"
summary: "Os serviços da AWS que ajudam em governança e conformidade (AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail, AWS Trusted Advisor), as estratégias de governança de dados para IA e como conduzir revisões de governança com frameworks como a Generative AI Security Scoping Matrix."
---

## Cenário

Uma seguradora europeia tem onze projetos de IA em andamento, desde um chatbot para funcionários que usa um aplicativo público de IA generativa até um modelo personalizado de detecção de fraude e um sumarizador de sinistros com fine-tuning no Amazon Bedrock. A nova diretora de conformidade não encontra uma lista central desses sistemas, nem um processo de revisão comum, nem evidências consistentes para os auditores. O conselho pede a ela um programa de governança de IA em um trimestre: quais projetos carregam quais riscos, o que cada um precisa comprovar, com que frequência são revisados e quais serviços da AWS vão produzir as evidências.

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

## Armadilhas comuns

- **Não ter inventário.** Você não consegue governar sistemas de IA que não conhece, incluindo o uso de ferramentas públicas pela equipe.
- **Um único processo de revisão para todos.** Ajuste o esforço ao risco e ao nível de escopo.
- **Confundir Artifact com CloudTrail.** O Artifact fornece os relatórios de conformidade da AWS; o CloudTrail registra a sua própria atividade de API.
- **Confundir Config com Inspector.** O Config acompanha a conformidade das configurações dos recursos; o Inspector encontra vulnerabilidades de software.
- **Logs sem regras de retenção.** Guarde o que a política e a lei exigem, proteja e exclua no prazo.

## Foco do exame

- Associe AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail e AWS Trusted Advisor às necessidades de governança.
- Descreva as estratégias de governança de dados: ciclo de vida, registro de logs, residência, monitoramento, observação e retenção.
- Descreva os processos de governança: políticas, cadência de revisão, estratégias de revisão, frameworks, padrões de transparência e treinamento.
- Use a Generative AI Security Scoping Matrix para situar uma solução e as responsabilidades decorrentes.

## Resumo

- O Config comprova a conformidade das configurações, o Inspector encontra vulnerabilidades, o Artifact fornece os relatórios da AWS, o CloudTrail registra a atividade e o Trusted Advisor verifica boas práticas.
- A governança de dados cobre ciclo de vida, registro de logs, residência, monitoramento e retenção.
- Um programa de governança precisa de inventário, políticas, cadência de revisão baseada em risco e equipe treinada.
- A Scoping Matrix vai de aplicativos de consumo a modelos treinados por você; controlar mais significa assumir mais responsabilidade.
- Evidências dos serviços da AWS tornam as revisões e as auditorias repetíveis.
