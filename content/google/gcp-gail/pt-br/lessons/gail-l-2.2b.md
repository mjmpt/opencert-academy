---
id: gail-l-2.2b
exam: gcp-gail
lang: pt-br
title: "Valor das soluções prontas de IA: usos por departamento, adoção e governança da implementação"
summary: "Veja como organizações usam Gemini Enterprise em diferentes áreas, acompanham a adoção com Analytics e Observability e governam a expansão empresarial."
---

## Cenário

Seis meses após licenciar o Gemini Enterprise, uma empresa de serviços financeiros faz uma revisão para renovar o orçamento. As lideranças de Marketing e Vendas elogiam o assistente por acelerar o planejamento de campanhas e a pesquisa de contas. As equipes de Finanças e Jurídico quase não acessam a ferramenta, pois se preocupam com conformidade e qualidade da pesquisa. Enquanto isso, o diretor de TI não consegue apresentar à liderança executiva métricas claras de uso ativo ou latência. Uma auditoria recente também apontou que dois departamentos conectaram ferramentas de parceiros sem limites claros de gastos. Antes de ampliar as licenças para toda a empresa, o comitê diretor quer entender os usos por departamento, os sinais mensuráveis de adoção e um modelo de governança que possa ser repetido.

## O que você precisa saber

### Casos de uso por departamento

Plataformas de IA prontas para uso geram valor quando atendem às tarefas cotidianas. O Gemini Enterprise organiza exemplos em nove áreas: **General**, **Finance**, **HR**, **Legal**, **Marketing**, **R&D**, **Sales**, **Software** e **Support**. Os funcionários usam o assistente, repositórios SaaS conectados, **Actions**, **Skills** e agentes da **Agent Gallery** para responder a perguntas, executar tarefas e aprimorar entregas:

- **Marketing.** As equipes geram mídia a partir de prompts, como imagens para uma campanha de café artesanal ou um vídeo curto no estilo documentário, com fotos de arquivo e narração, baseado em uma publicação do blog. Também resumem campanhas de melhor desempenho para criar ideias promocionais.
- **Sales.** As equipes de contas pesquisam fontes internas e externas antes de reuniões. Podem consultar o relatório de resultados de um cliente e gerar tópicos personalizados para a conversa com a pessoa responsável por Compras.
- **Finance.** Analistas anexam documentos extensos, como um relatório 10-K, para extrair destaques financeiros e riscos. Os funcionários também consultam dúvidas rotineiras, como tratar uma taxa por atraso em um relatório de despesas.
- **Operações gerais, RH, Jurídico e R&D.** As equipes localizam responsáveis e informações sobre projetos, como documentação de Go-To-Market ou projetos liderados por um colega. Também reservam salas e pesquisam decisões estratégicas, como comparar logística ou identificar parceiros. **Skills** selecionadas padronizam revisões recorrentes sem código.
- **Software e Support.** Repositórios do **Jira Cloud** e **ServiceNow** permitem pesquisar chamados, comentários, anexos e registros de trabalho. **Actions** também atualizam registros pela conversa, como chamados do Jira Cloud ou eventos do Google Calendar.

### Medição da adoção e da saúde operacional

Os patrocinadores precisam saber se os funcionários usam a plataforma e recebem respostas confiáveis. O Gemini Enterprise inclui dois recursos de medição:

- **Analytics.** Mostra tendências de uso, qualidade da pesquisa e engajamento em um painel interativo do console desenvolvido com **Looker**. As equipes podem exportar dados para acompanhar a relevância após conectar repositórios e a adoção em áreas como Finanças e Jurídico.
- **Observability.** Monitora em tempo real a pesquisa empresarial e os fluxos de agentes. Administradores e engenheiros inspecionam rastreamentos de execução, spans e **usage audit logs** para diagnosticar latência, verificar agentes com várias etapas e analisar a atividade do sistema.

Combinar **Analytics** (adoção e qualidade) com **Observability** (latência, etapas e auditoria) ajuda a explicar a baixa adoção. Uma queda no engajamento pode indicar conectores ausentes, ferramentas lentas ou permissões incorretas.

### Governança da implementação por função, dados e gastos

Uma implementação separa responsabilidades em três funções documentadas: **Administrators** (implantam a plataforma, configuram segurança, atribuem licenças e conectam fontes), **App users** (pesquisam, colaboram e executam agentes nos aplicativos Web e móveis) e **Developers** (autenticam-se por código e integram APIs REST e RPC).

A governança eficaz da implementação abrange quatro pilares:

| Pilar de governança | Controle do Gemini Enterprise | Objetivo para os negócios |
|---|---|---|
| Identidade e permissões | **IAM**, **Workforce Identity Federation (SSO)** e **ACLs** dos sistemas de origem | Aplicar pesquisa com reconhecimento de permissões e respostas fundamentadas para que os funcionários vejam apenas dados autorizados |
| Proteção e residência de dados | Garantia de que prompts e dados de clientes não serão usados para treinamento, **VPC Service Controls**, **CMEK**, **data residency** (`us`, `eu`, `global`), **Access Transparency** e **Cloud Audit Logs** | Atender obrigações legais, de privacidade e conformidade em diferentes regiões e equipes reguladas |
| Escopo de recursos e funções | Seleção de edição (**Business**, **Standard**, **Plus**, **Pay-as-you-go**, **Frontline**) | Restringir usuários Frontline a agentes provisionados pelo administrador, sem envio de Skills personalizadas, ou evitar a sobrecarga do IAM na nuvem com o SaaS Business |
| Governança de modelos e gastos | Cotas de armazenamento compartilhadas, **monthly spend limit**, alternância de **pay-as-you-go usage above quota**, aprovação administrativa para modelos de parceiros e agentes do **Marketplace** | Evitar excedentes inesperados quando as equipes habilitam ferramentas de desenvolvimento com IA ou modelos de parceiros externos |

Observe como os modelos de parceiros são tratados pela governança: os créditos mensais incluídos nas licenças aplicam-se estritamente aos modelos Gemini próprios do Google. Quando um administrador habilita modelos de parceiros, como os modelos Anthropic Claude, nas configurações de ferramentas de desenvolvimento com IA, o uso desses parceiros é cobrado no modelo pay-as-you-go. Nas edições baseadas em licença, isso exige que a opção de uso acima da cota esteja habilitada e continua limitado pelo **monthly spend limit** do projeto. Da mesma forma, usuários que navegam pelos agentes de parceiros externos na **Agent Gallery** precisam clicar em **Request access** para que um administrador analise a solicitação antes de esses agentes aparecerem em **From your organization**.

## Como funciona na prática

O comitê diretor adota um plano de governança e adoção de 90 dias para envolver as áreas de Finanças e Jurídico e fornecer métricas claras à liderança:

```text
90-DAY GEMINI ENTERPRISE ROLLOUT & GOVERNANCE PLAN

Phase 1: Security & Spend Baseline (Weeks 1 to 2)
  * Verify SSO via Workforce Identity Federation and confirm SharePoint/Jira ACL sync.
  * Enforce data residency (us or eu), CMEK, and Cloud Audit Logs for Finance and Legal.
  * Set a project monthly spend limit and require admin review for Marketplace agents.

Phase 2: Targeted Departmental Onboarding (Weeks 3 to 6)
  * Finance: enable PDF upload analysis for 10-K reviews and publish standardized Skills.
  * Legal: connect approved policy data stores and verify citations on every answer.
  * Frontline staff: assign Frontline seats with pre-approved agents provisioned by IT.

Phase 3: Measure & Tune (Weeks 7 to 12)
  * Review Looker-powered Analytics weekly for usage trends and search quality by team.
  * Inspect Observability traces, spans, and usage audit logs for slow connector steps.
  * Report adoption and search quality gains at the next quarterly budget review.
```

Em vez de tentar adivinhar se a implementação está gerando valor, a equipe de TI agora associa diretamente o fluxo de trabalho de cada departamento a repositórios de dados com permissões verificadas, limites de cobrança definidos e tendências de uso apoiadas pelo Looker.

## Erros comuns

- **Medir o valor apenas pelo número de licenças compradas.** Distribuir licenças não garante que as pessoas usem a ferramenta. Use o painel **Analytics**, desenvolvido com Looker, para acompanhar tendências de uso, engajamento dos usuários finais e qualidade da pesquisa ao longo do tempo.
- **Conectar fontes de dados sem verificar a sincronização de ACLs.** A pesquisa empresarial ampla não passa por uma revisão de segurança se as permissões não forem aplicadas. Use SSO e ACLs dos sistemas de origem para que as respostas fundamentadas respeitem as permissões dos documentos.
- **Habilitar modelos de parceiros sem definir controles de gastos.** Os créditos incluídos nas licenças cobrem apenas modelos Gemini próprios. Habilitar modelos de parceiros gera cobrança pay-as-you-go e exige monitoramento do **monthly spend limit** do projeto.
- **Ignorar a latência do agente durante o feedback do piloto.** Quando os usuários deixam de usar um agente, confira os rastreamentos, spans de rastreamento e usage audit logs de **Observability** para localizar etapas lentas ou com falha antes de culpar o modelo subjacente.
- **Dar a todos os funcionários direitos completos para criar agentes no primeiro dia.** Use as edições e os fluxos de aprovação administrativa, incluindo as restrições de **Frontline** e as solicitações de acesso ao **Marketplace**, para implementar agentes avaliados com segurança antes de ampliar a personalização.

## Foco no exame

- Saiba que o Gemini Enterprise oferece exemplos de uso para **General**, **Finance**, **HR**, **Legal**, **Marketing**, **R&D**, **Sales**, **Software** e **Support**, incluindo pesquisa, criação de mídia multimodal, análise de documentos, **Skills** e **Actions**.
- Conheça os dois pilares de medição integrados ao Gemini Enterprise: **Analytics** (painel do Looker para tendências de uso, qualidade da pesquisa e engajamento) e **Observability** (rastreamentos de execução, spans e usage audit logs).
- Entenda os controles de governança da implementação: **Administrators**, **App users** e **Developers**, **SSO**, **IAM**, ACLs dos sistemas de origem, **VPC Service Controls**, **CMEK**, **data residency**, **Access Transparency**, **Cloud Audit Logs** e limites mensais de gastos.
- Reconheça que os créditos incluídos nas licenças se aplicam a modelos Gemini próprios, enquanto o uso de modelos de parceiros nas ferramentas de desenvolvimento com IA exige cobrança pay-as-you-go.

## Resumo

- Os fluxos de trabalho prontos do **Gemini Enterprise** geram valor imediato em **General**, **Finance**, **HR**, **Legal**, **Marketing**, **R&D**, **Sales**, **Software** e **Support**, combinando pesquisa, geração de conteúdo, **Actions** e **Skills**.
- **Analytics** acompanha tendências de uso, qualidade da pesquisa e engajamento em um painel desenvolvido com Looker. **Observability** apresenta rastreamentos, spans de rastreamento e usage audit logs para mostrar a saúde operacional.
- A governança da implementação depende de **Workforce Identity Federation (SSO)**, **IAM** e ACLs dos sistemas de origem para manter as respostas empresariais cientes das permissões.
- Os controles de segurança empresarial incluem **VPC Service Controls**, **CMEK**, **data residency**, **Access Transparency**, **Cloud Audit Logs** e a garantia de que os dados dos clientes não serão usados para treinar modelos de base.
- Níveis claros de licença, aprovação administrativa para agentes do **Marketplace** e **monthly spend limits** mantêm os custos previsíveis durante a expansão da adoção.
