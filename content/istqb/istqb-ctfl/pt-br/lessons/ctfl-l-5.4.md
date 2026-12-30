---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: pt-br
title: "Gerenciamento de configuração para testware e fluxos de gerenciamento de defeitos"
summary: "Use baselines de gerenciamento de configuração, controle de versão e rastreabilidade para manter o testware consistente e escreva relatórios de defeito completos e reproduzíveis gerenciados por um fluxo claro de triagem."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Glossário do NIST CSRC: Gerenciamento de configuração"
    checked: '2026-12-30'
    expect: ["configuration management", "control"]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Glossário do NIST CSRC: Rastreabilidade"
    checked: '2026-12-30'
    expect: ["traceability", "requirements"]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: Sobre controle de versão"
    checked: '2026-12-30'
    expect: ["version control", "revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Falha fantasma em um portal hospitalar de resultados laboratoriais
Uma testadora de integração executa um pacote de regressão na build `v4.2.1-rc3` e observa que os relatórios em PDF perdem a coluna de valores de referência. Ela abre um chamado rápido dizendo "PDF quebrado, alta prioridade", sem ID da build, versão do navegador, ID do pedido ou passos para reproduzir. O desenvolvedor designado baixa a branch `main` mais recente (`v4.2.2-dev`), abre o PDF de outro paciente, vê a coluna intacta e marca o chamado como "Não reproduzível". Dois dias depois, o hospital rejeita a versão candidata ao lançamento após médicos relatarem a coluna ausente em dados semelhantes aos de produção. Tanto o **gerenciamento de configuração** quanto o **gerenciamento de defeitos** falharam no mesmo incidente.
:::

## Como o gerenciamento de configuração apoia o teste

O **gerenciamento de configuração (CM)** fornece a disciplina para identificar, controlar e rastrear produtos de trabalho ao longo do desenvolvimento e do teste (FL-5.4.1, K2). Em testes, esses produtos controlados são chamados de **itens de configuração** e incluem planos de teste, estratégias de teste, condições de teste, casos de teste, scripts de teste, conjuntos de dados de teste, resultados, logs, relatórios e os componentes de software sob teste (frequentemente chamados de **itens de teste**).

Ativos complexos, como um ambiente completo de homologação, também são rastreados como itens de configuração compostos: o CM registra cada componente dentro do ambiente (versão do banco de dados, digest da imagem de contêiner, nível de patch do sistema operacional, configuração de feature flags, versão de serviços simulados), suas versões exatas e como se relacionam.

Quando um item de configuração é revisado e formalmente aprovado para teste, ele se torna uma **baseline**. A partir desse ponto, qualquer alteração precisa passar por um processo controlado de mudança em vez de edições informais e silenciosas. Como o CM registra cada transição de uma baseline para a seguinte, a equipe consegue **reverter para uma baseline anterior** sempre que necessário para reproduzir um resultado de teste antigo, confirmar uma regressão ou atender a uma auditoria regulatória externa.

Para apoiar o teste com eficácia, o CM estabelece três garantias:

- **Identificação única e controle de versão:** Todo item de configuração (incluindo cada item de teste dentro do software sob teste) recebe um ID único e um número de versão, e todas as modificações ficam sob controle de versão.
- **Rastreamento de alterações e mapeamento de relacionamentos:** O CM registra quais versões mudaram, por quê, por quem e como os artefatos se conectam (por exemplo, o requisito `REQ-214` aponta para o caso de teste `TC-089`, executado contra o serviço `pdf-renderer:4.2.1-rc3` usando a fixture `lab-panel-v2.json`). Isso garante **rastreabilidade** contínua em todo o processo de teste.
- **Referenciamento inequívoco dentro do testware:** Casos de teste, logs de teste e relatórios de defeito apontam para versões e IDs exatos, e não para rótulos vagos como "última homologação" ou "a planilha que o João enviou semana passada".

Em pipelines modernos de DevOps, o CM automatizado integra-se diretamente à integração contínua, entrega contínua e implantação contínua: commits no Git marcam o código da aplicação junto aos scripts de teste automatizados, registros de contêiner fixam digests imutáveis de imagens e templates de infraestrutura como código recriam ambientes efêmeros idênticos sob demanda.

:::predict Uma testadora atualiza um script de regressão automatizado para acompanhar um botão de checkout redesenhado em uma branch de funcionalidade, mas executa o novo script contra uma branch de lançamento mais antiga que ainda usa o layout anterior. Todos os testes falham. Qual garantia de CM foi quebrada?
**Alinhamento de versões e referenciamento inequívoco entre itens de configuração.** Os scripts de teste e o item de teste (branch de lançamento da aplicação) devem ser versionados juntos ou fixados em baselines correspondentes para que a revisão correta do testware seja executada contra a build compatível do software.
:::

## Fluxo de gerenciamento de defeitos da descoberta ao encerramento

Como descobrir defeitos é um objetivo central do teste, as equipes precisam de um **processo de gerenciamento de defeitos** compartilhado e seguido por todas as partes interessadas (FL-5.5.1, K3). Observe uma precisão importante na terminologia do CTFL: quando um testador registra pela primeira vez uma observação inesperada, trata-se estritamente de uma **anomalia** (a ISO/IEC/IEEE 29119-3 chama relatórios de defeito de *relatórios de incidente*). Durante a triagem e a investigação, a anomalia pode se confirmar como um defeito real de código ou revelar-se um falso positivo causado por dados de teste ruins, falha de ambiente, mal-entendido do usuário ou solicitação de mudança não aprovada.

Anomalias podem ser reportadas em qualquer fase do SDLC, e as equipes devem idealmente tratar **achados de teste estático** (como alertas de análise estática ou defeitos de revisão) por meio de um fluxo comparável para que nada passe despercebido.

No mínimo, um processo de gerenciamento de defeitos define:

1. **Regras de classificação** (severidade, prioridade, componente afetado, categoria de causa raiz).
2. **Um fluxo de ciclo de vida** que conduz cada relatório com clareza da descoberta ao encerramento:
   - **Registro (Novo/Aberto):** Documentar a anomalia com detalhes e evidências suficientes para reprodução.
   - **Análise e classificação:** Reproduzir o comportamento, eliminar duplicados ou falsos positivos, atribuir severidade e prioridade e vincular requisitos ou itens de risco afetados.
   - **Decisão de resposta:** Escolher entre corrigir agora, adiar para um lançamento posterior, marcar como duplicado, rejeitar (não é defeito ou funciona conforme projetado) ou converter em solicitação de mudança.
   - **Correção e teste de confirmação:** O desenvolvedor resolve o defeito; o testador executa teste de confirmação (reteste) na build corrigida e testes de regressão nas áreas impactadas.
   - **Encerramento (ou reabertura):** Encerrar se o teste de confirmação passar; reabrir com novas evidências se a falha persistir.

Relatórios de defeito bem conduzidos atendem a **três objetivos distintos**:

- Fornecer a desenvolvedores e engenheiros evidências precisas suficientes para diagnosticar e resolver o problema rapidamente.
- Oferecer dados objetivos para acompanhar a qualidade do produto de trabalho (contagens em aberto, tendências de severidade, densidade de defeitos).
- Revelar padrões que impulsionam a **melhoria de processos** em desenvolvimento e teste (por exemplo, erros recorrentes de configuração indicando falta de automação de CM ou requisitos ambíguos).

## Anatomia de um relatório de defeito completo

Comparar um chamado vago a um relatório de defeito completo de teste dinâmico do CTFL v4.0 mostra por que a completude reduz drasticamente o tempo de triagem:

| Campo do relatório de defeito | Propósito | Exemplo no portal laboratorial |
|---|---|---|
| **Identificador único** | Rastreia o relatório sem ambiguidade entre ferramentas, commits e notas de versão (geralmente gerado automaticamente) | `DEF-4812` |
| **Título (resumo)** | Descrição concisa em uma linha combinando componente, condição e falha | `Relatório PDF omite coluna de valores de referência para painéis químicos com >12 analitos` |
| **Data, organização emissora, autor e papel** | Estabelece responsabilidade e trilha de auditoria (geralmente preenchido automaticamente) | `2026-12-28`, QA de TI Clínica, Maya Chen (Testadora de Integração) |
| **Objeto de teste e ambiente de teste** | Versão ou build exata sob teste mais SO, navegador, banco, flags de configuração e hardware | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 no Windows 11, cluster de homologação `eu-west-2` |
| **Contexto do defeito** | Caso de teste, atividade de teste, fase do SDLC, técnica, checklist ou dados sintéticos usados | Teste de integração de sistema, `TC-PDF-014` (BVA >12 linhas), fixture sintética `chem-panel-15.json` |
| **Descrição e evidências de reprodução** | Passos numerados para reproduzir mais logs, dumps de banco, capturas de tela ou gravações anexadas | 1. Acessar como `clinician_qa` 2. Abrir pedido `ORD-9021` 3. Clicar em Exportar PDF. Anexos: `def4812-missing-col.png`, `renderer-err.log` |
| **Resultados esperados versus obtidos** | Elimina dúvidas sobre por que a observação caracteriza uma falha | **Esperado:** Coluna de referência aparece na página 1 e continua corretamente na página 2. **Obtido:** Cabeçalho e valores desaparecem quando há mais de 12 linhas. |
| **Severidade (impacto)** | Grau de impacto negativo sobre partes interessadas, operações ou requisitos | `Alta` (médicos podem interpretar mal exames fora da faixa sem consulta manual) |
| **Prioridade (urgência de correção)** | Urgência de negócio e cronograma para resolver o defeito | `Urgente / P1` (bloqueia a versão candidata de entrada em produção do hospital) |
| **Status** | Estado atual no fluxo do ciclo de vida | `Aberto` (depois `Aguardando correção`, `Aguardando teste de confirmação`, `Reaberto`, `Encerrado`, `Adiado`, `Duplicado` ou `Rejeitado`) |
| **Referências** | Links para casos de teste, requisitos, itens de risco ou defeitos relacionados | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning Não confunda severidade com prioridade
**Severidade** mede o *impacto* técnico ou sobre as partes interessadas do defeito; **prioridade** mede *com que rapidez* a equipe deve corrigi-lo. Um erro ortográfico em um rodapé interno de administração tem **baixa severidade e baixa prioridade**, enquanto um erro no nome da empresa na página de abertura regulatória de um lançamento pode ter **baixa severidade técnica, mas alta prioridade de negócio**. Por outro lado, uma falha que ocorre apenas em um script obsoleto de migração de um único cliente pode ter **alta severidade, mas baixa prioridade**.
:::

## Cenário interativo: completude e triagem de relatório de defeito

Percorra o incidente do portal hospitalar de exames laboratoriais e decida como fazer o relatório avançar sem perder tempo nem mascarar um defeito bloqueante de lançamento.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Completude de relatório de defeito e fluxo de triagem",
  "prompt": "Uma testadora enviou um chamado de poucas palavras ('PDF quebrado, alta prioridade') e um desenvolvedor em uma branch mais recente respondeu 'Não reproduzível'. Conduza a triagem corretamente.",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "Como líder de triagem analisando o chamado incompleto, qual é sua melhor ação imediata?",
      "choices": [
        {
          "label": "Fechar o chamado como Rejeitado imediatamente para não piorar a métrica de bugs abertos",
          "verdict": "avoid",
          "outcome": "Defeito clínico potencialmente grave descartado em silêncio",
          "explain": "Fechar uma anomalia não investigada apenas para manter métricas limpas esconde riscos reais. Campos ausentes indicam necessidade de mais evidências, e não rejeição prematura."
        },
        {
          "label": "Solicitar os campos ausentes de CM e reprodução: ID exato de build e ambiente, fixture de dados de teste, passos numerados, resultados esperados versus obtidos e logs ou capturas de tela",
          "next": "retest",
          "verdict": "best",
          "outcome": "Evidências reproduzíveis coletadas na baseline exata",
          "explain": "Uma boa triagem mantém as anomalias visíveis enquanto reúne referências inequívocas de versão (`pdf-renderer:4.2.1-rc3`), dados de teste (`chem-panel-15.json`), comportamento esperado versus obtido e logs para que desenvolvedores reproduzam exatamente a mesma falha."
        },
        {
          "label": "Atribuir o chamado a todos os desenvolvedores de back-end ao mesmo tempo e elevar a prioridade para P0 sem reproduzir",
          "verdict": "avoid",
          "outcome": "Desgaste de várias equipes sem nenhum detalhe acionável",
          "explain": "Escalar a prioridade sem ID de build, passos ou logs desperdiça tempo de engenharia em equipes que sequer conseguem confirmar se compartilham a mesma baseline com falha."
        }
      ]
    },
    "retest": {
      "prompt": "Os desenvolvedores acessaram a baseline `pdf-renderer:4.2.1-rc3`, reproduziram o erro usando `chem-panel-15.json` e integraram a correção em `4.2.1-rc4`. O que move o relatório de defeito para Encerrado?",
      "choices": [
        {
          "label": "Mover o relatório diretamente para Encerrado assim que o desenvolvedor integrar o pull request",
          "verdict": "avoid",
          "outcome": "Verificação de confirmação e regressão ignorada",
          "explain": "Integrar código não confirma que o defeito foi resolvido em um item de teste compilado. O relatório deve ir para 'Aguardando teste de confirmação' até que o teste valide a correção no ambiente alvo."
        },
        {
          "label": "Definir o status como 'Aguardando teste de confirmação', reexecutar `TC-PDF-014` mais testes de regressão de PDF relacionados em `4.2.1-rc4` e encerrar somente quando os resultados esperados passarem",
          "verdict": "best",
          "outcome": "Encerramento verificado com rastreabilidade preservada",
          "explain": "Executar o teste de confirmação na baseline corrigida exata comprova que a falha original desapareceu, o teste de regressão protege layouts vizinhos e o registro da build aprovada preserva a rastreabilidade completa de CM antes do encerramento."
        }
      ]
    }
  }
}
```

:::exam-lens O que o CTFL v4.0 espera nas Seções 5.4 e 5.5
Em **gerenciamento de configuração (5.4)**, fique atento a palavras-chave como **item de configuração**, **baseline** (item aprovado modificável apenas via controle de mudanças), **reverter para reproduzir** e **rastreabilidade**. Em **gerenciamento de defeitos (5.5, K3)**, espere cenários práticos pedindo para identificar campos essenciais *ausentes* em um rascunho de relatório de defeito (build e ambiente, esperado versus obtido, passos para reproduzir, severidade versus prioridade, logs ou capturas de tela, ou referências) ou escolher o próximo status correto no ciclo de vida (nunca encerrar antes de o teste de confirmação passar e manter triagem consistente entre teste dinâmico e estático).
:::
